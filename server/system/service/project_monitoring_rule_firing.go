package service

import (
	"context"
	"sort"
	"time"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

type (
	// MonitoringEvidence is one firing of a rule, the events that completed
	// it and, when asked for, everything else the project logged around it.
	MonitoringEvidence struct {
		Firing *types.ProjectMonitoringRuleFiring `json:"firing"`

		// AiSystemID names the AI system of the rule's scenario, 0 for none.
		AiSystemID uint64 `json:"aiSystemID,string,omitempty"`
		AiSystem   string `json:"aiSystem,omitempty"`

		// Around holds the project's logged events within Minutes of the
		// firing, oldest first; Matched marks the rule's own.
		Around  []MonitoringEvidenceEvent `json:"around,omitempty"`
		Minutes uint                      `json:"minutes,omitempty"`

		// Truncated is set when Around holds only the first of more events.
		Truncated bool `json:"truncated,omitempty"`

		// Related is what the rule's AI system did around the firing, when
		// asked for.
		Related *MonitoringRelated `json:"related,omitempty"`

		// Actors names every actor the events mention, by user ID: their name,
		// else their handle.
		Actors map[string]string `json:"actors"`
	}

	MonitoringEvidenceEvent struct {
		types.ProjectMonitoringRuleFiringMatch
		Matched bool `json:"matched"`
	}
)

const (
	monitoringFiringsDefault = 50
	monitoringFiringsMax     = 200
	monitoringAroundMax      = 30
	monitoringAroundEvents   = 200
)

func (svc *projectMonitoringRule) Firings(ctx context.Context, ruleID uint64, limit uint) (types.ProjectMonitoringRuleFiringSet, error) {
	if _, err := svc.FindByID(ctx, ruleID); err != nil {
		return nil, err
	}

	switch {
	case limit == 0:
		limit = monitoringFiringsDefault
	case limit > monitoringFiringsMax:
		limit = monitoringFiringsMax
	}

	f := types.ProjectMonitoringRuleFiringFilter{RuleID: ruleID}
	f.Sort = filter.SortExprSet{{Column: "firedAt", Descending: true}}
	f.Limit = limit

	set, _, err := store.SearchProjectMonitoringRuleFirings(ctx, svc.store, f)
	return set, err
}

func (svc *projectMonitoringRule) Evidence(ctx context.Context, ruleID, firingID uint64, opt MonitoringEvidenceOptions) (*MonitoringEvidence, error) {
	r, err := svc.FindByID(ctx, ruleID)
	if err != nil {
		return nil, err
	}

	f, err := store.LookupProjectMonitoringRuleFiringByID(ctx, svc.store, firingID)
	if err != nil || f.RuleID != r.ID {
		return nil, ProjectMonitoringRuleErrFiringNotFound()
	}

	out := &MonitoringEvidence{Firing: f}
	sys, err := svc.ruleAiSystem(ctx, r)
	if err != nil {
		return nil, err
	}
	if sys != nil {
		out.AiSystemID, out.AiSystem = sys.ID, sys.Meta.Short
	}

	actors := map[uint64]bool{}
	for _, m := range f.Meta.Matches {
		actors[m.ActorID] = true
	}

	if around := min(opt.Around, monitoringAroundMax); around > 0 && svc.actionlog != nil {
		out.Minutes = around
		if out.Around, out.Truncated, err = svc.around(ctx, r, f, time.Duration(around)*time.Minute); err != nil {
			return nil, err
		}
		for _, e := range out.Around {
			actors[e.ActorID] = true
		}
	}

	if related := min(opt.Related, monitoringAroundMax); related > 0 && svc.actionlog != nil {
		if out.Related, err = svc.related(ctx, r, sys, f, time.Duration(related)*time.Minute, opt.Scope); err != nil {
			return nil, err
		}
		for _, e := range out.Related.System {
			actors[e.ActorID] = true
		}
		for _, run := range out.Related.Runs {
			for _, e := range run.Events {
				actors[e.ActorID] = true
			}
		}
	}

	if out.Actors, err = monitoringActorNames(ctx, svc.store, actors); err != nil {
		return nil, err
	}
	return out, nil
}

// around lists what the rule's project logged within d of the firing, its
// whole revision chain included, oldest first.
func (svc *projectMonitoringRule) around(ctx context.Context, r *types.ProjectMonitoringRule, f *types.ProjectMonitoringRuleFiring, d time.Duration) ([]MonitoringEvidenceEvent, bool, error) {
	from, to := f.FiredAt.Add(-d), f.FiredAt.Add(d)
	set, _, err := svc.actionlog.Find(ctx, actionlog.Filter{
		FromTimestamp: &from,
		ToTimestamp:   &to,
		RootProjectID: rootProjectID(ctx, svc.store, r.ProjectID),
		Limit:         monitoringAroundEvents + 1,
	})
	if err != nil {
		return nil, false, err
	}

	truncated := len(set) > monitoringAroundEvents
	if truncated {
		set = set[:monitoringAroundEvents]
	}

	matched := map[uint64]bool{}
	for _, m := range f.Meta.Matches {
		matched[m.ActionID] = true
	}

	out := make([]MonitoringEvidenceEvent, len(set))
	for i, a := range set {
		out[i] = MonitoringEvidenceEvent{ProjectMonitoringRuleFiringMatch: monitoringSnapshot(a, a.Timestamp), Matched: matched[a.ID]}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	return out, truncated, nil
}

// monitoringActorNames names the given users to someone who may not look users
// up: their name, else their handle, never their email.
func monitoringActorNames(ctx context.Context, s store.Users, ids map[uint64]bool) (map[string]string, error) {
	out := map[string]string{}
	var uids []string
	for u := range ids {
		if u != 0 {
			uids = append(uids, id.String(u))
		}
	}
	if len(uids) == 0 {
		return out, nil
	}

	uu, _, err := store.SearchUsers(ctx, s, types.UserFilter{
		UserID:    uids,
		Deleted:   filter.StateInclusive,
		Suspended: filter.StateInclusive,
	})
	if err != nil {
		return nil, err
	}
	for _, u := range uu {
		name := u.Name
		if name == "" {
			name = u.Handle
		}
		out[id.String(u.ID)] = name
	}
	return out, nil
}
