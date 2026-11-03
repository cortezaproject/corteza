package service

import (
	"context"
	"time"

	"github.com/crusttech/human/server/system/types"
)

// deskOverviewWindow is how far back the share of requests that met their
// service level reaches.
const deskOverviewWindow = 30 * 24 * time.Hour

// DeskQueueOverview is one queue's requests the caller reads: how many are
// open, unassigned, near breach and breached, and of those resolved in the
// window with a service level, how many met it.
type DeskQueueOverview struct {
	Open       int `json:"open"`
	Unassigned int `json:"unassigned"`
	NearBreach int `json:"nearBreach"`
	Breached   int `json:"breached"`
	Resolved   int `json:"resolved"`
	Met        int `json:"met"`
}

// DeskOverview counts, by queue, the live requests the caller reads at at.
// A request near breach has a running clock at its warning share and none
// past its deadline; one met its service level when it was resolved by its
// deadline and answered by its first response's.
func (svc *projectRequest) DeskOverview(ctx context.Context, at time.Time) (map[string]*DeskQueueOverview, error) {
	sla := slaSettings()
	out := map[string]*DeskQueueOverview{}
	for q := range types.ProjectRequestQueuePolicies {
		out[q] = &DeskQueueOverview{}
	}

	open, _, err := svc.Search(ctx, types.ProjectRequestFilter{Status: types.ProjectRequestOpenStatuses})
	if err != nil {
		return nil, err
	}
	for _, r := range open {
		o := out[r.Queue]
		if o == nil {
			continue
		}
		o.Open++
		if r.AssigneeID == 0 {
			o.Unassigned++
		}
		stages := r.SLAStages(at, sla)
		switch {
		case stages[types.SLAClockRespond] == types.SLABreached || stages[types.SLAClockResolve] == types.SLABreached:
			o.Breached++
		case len(stages) > 0:
			o.NearBreach++
		}
	}

	since := at.Add(-deskOverviewWindow)
	done, _, err := svc.Search(ctx, types.ProjectRequestFilter{
		Status:        []string{types.ProjectRequestStatusResolved, types.ProjectRequestStatusClosed},
		ResolvedAfter: &since,
	})
	if err != nil {
		return nil, err
	}
	for _, r := range done {
		o := out[r.Queue]
		if o == nil || r.ResolvedAt == nil || r.ResolveBy == nil {
			continue
		}
		o.Resolved++
		if metSLA(r) {
			o.Met++
		}
	}
	return out, nil
}

// metSLA reports whether a resolved request was resolved by its deadline and
// first answered by its first response's.
func metSLA(r *types.ProjectRequest) bool {
	if r.ResolvedAt.After(*r.ResolveBy) {
		return false
	}
	return r.RespondBy == nil || (r.RespondedAt != nil && !r.RespondedAt.After(*r.RespondBy))
}
