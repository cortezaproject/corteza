package service

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/revisions"
)

const requestTimelineMax = 200

type (
	// RequestTimeline is what happened to a request, newest first, as its own
	// action log entries tell it.
	RequestTimeline struct {
		Entries []RequestTimelineEntry `json:"entries"`

		// Users names everyone an entry refers to, its actor or an assignee it
		// set or cleared: their name, else their handle.
		Users map[string]string `json:"users"`

		// Truncated is set when Entries holds only the newest of more.
		Truncated bool `json:"truncated,omitempty"`
	}

	RequestTimelineEntry struct {
		ActionID string    `json:"actionID"`
		At       time.Time `json:"at"`

		// Event is created, updated, carriedOver, refired, personAdded,
		// personRemoved, slaWarned or slaEscalated.
		Event   string `json:"event"`
		ActorID string `json:"actorID,omitempty"`

		// Changes are the fields an update changed, old to new.
		Changes []*revisions.Change `json:"changes,omitempty"`

		// VersionID is the version a carry-over moved the request on to.
		VersionID string `json:"versionID,omitempty"`

		// The rule that fired again, its version, the firing and how many
		// events it was made of.
		RuleID        string `json:"ruleID,omitempty"`
		RuleVersionID string `json:"ruleVersionID,omitempty"`
		FiringID      string `json:"firingID,omitempty"`
		Events        int    `json:"events,omitempty"`

		// The collaborator or watcher added or taken off, and which they are.
		PersonID   string `json:"personID,omitempty"`
		PersonKind string `json:"personKind,omitempty"`

		// The clock a warning or an escalation was of (respond, resolve), and
		// who it told.
		Clock       string   `json:"clock,omitempty"`
		NotifiedIDs []string `json:"notifiedIDs,omitempty"`
	}
)

// requestTimelineEvents are the logged actions a timeline shows, by the event
// each is shown as.
var requestTimelineEvents = map[string]string{
	"create":    "created",
	"update":    "updated",
	"carryOver": "carriedOver",
	"refire":    "refired",

	"addPerson":    "personAdded",
	"removePerson": "personRemoved",

	"slaWarned":   "slaWarned",
	"slaBreached": "slaEscalated",
}

// requestTimelineClockKeys are the service level's bookkeeping, which follows
// from the changes a timeline shows.
var requestTimelineClockKeys = []string{
	"respondBy", "resolveBy", "respondedAt", "pausedAt", "slaWarnAt",
	"meta.slaPolicy", "meta.respondMins", "meta.resolveMins", "meta.slaTold",
}

// Timeline reads what was logged about the request to whoever may read it,
// whether or not they may read the action log.
func (svc *projectRequest) Timeline(ctx context.Context, ID uint64) (*RequestTimeline, error) {
	r, err := svc.FindByID(ctx, ID)
	if err != nil {
		return nil, err
	}

	notice := actionlog.Notice
	f := actionlog.Filter{Resource: r.RbacResource(), Severity: &notice, Limit: requestTimelineMax + 1}
	if f.Sorting, err = filter.NewSorting("timestamp DESC"); err != nil {
		return nil, err
	}
	set, _, err := svc.actionlog.Find(ctx, f)
	if err != nil {
		return nil, err
	}

	out := &RequestTimeline{Entries: []RequestTimelineEntry{}}
	users := map[uint64]bool{}
	for _, a := range set {
		event, ok := requestTimelineEvents[a.Action]
		if !ok || a.Error != "" {
			continue
		}
		if len(out.Entries) == requestTimelineMax {
			out.Truncated = true
			break
		}

		e := RequestTimelineEntry{ActionID: strconv.FormatUint(a.ID, 10), At: a.Timestamp, Event: event}
		if a.ActorID != 0 {
			e.ActorID = strconv.FormatUint(a.ActorID, 10)
			users[a.ActorID] = true
		}
		if event == "updated" {
			e.Changes = slices.DeleteFunc(slices.Clone(a.Delta), func(c *revisions.Change) bool {
				return slices.Contains(requestTimelineClockKeys, c.Key)
			})
			if len(e.Changes) == 0 && len(a.Delta) > 0 {
				continue
			}
			for _, c := range a.Delta {
				if c.Key == "assigneeID" || c.Key == "meta.advice.assigneeID" {
					markUserIDs(users, c.Old, c.New)
				}
			}
		}
		if event == "carriedOver" {
			if v, ok := a.Meta["version.ID"]; ok {
				e.VersionID = metaID(v)
			}
		}
		if event == "refired" {
			e.RuleID, e.RuleVersionID = metaID(a.Meta["ruleID"]), metaID(a.Meta["ruleVersionID"])
			e.FiringID, e.Events = metaID(a.Meta["firingID"]), metaInt(a.Meta["events"])
		}
		if event == "personAdded" || event == "personRemoved" {
			e.PersonID, e.PersonKind = metaID(a.Meta["personID"]), metaString(a.Meta, "personKind")
			markUserIDs(users, []any{e.PersonID})
		}
		if event == "slaWarned" || event == "slaEscalated" {
			e.Clock, e.NotifiedIDs = metaString(a.Meta, "slaClock"), metaIDList(a.Meta, "notifiedIDs")
			for _, id := range e.NotifiedIDs {
				markUserIDs(users, []any{id})
			}
		}
		out.Entries = append(out.Entries, e)
	}

	if out.Users, err = monitoringActorNames(ctx, svc.store, users); err != nil {
		return nil, err
	}
	return out, nil
}

// markUserIDs adds the user IDs among a change's values.
func markUserIDs(into map[uint64]bool, vv ...[]any) {
	for _, v := range vv {
		for _, x := range v {
			if id, _ := strconv.ParseUint(metaID(x), 10, 64); id != 0 {
				into[id] = true
			}
		}
	}
}

// metaID is an ID logged as a string, or kept as a number before it was
// stored, as a string.
// metaIDList is the comma-separated IDs under k, none when it is empty.
func metaIDList(m actionlog.Meta, k string) []string {
	out := []string{}
	for _, id := range strings.Split(metaString(m, k), ",") {
		if id != "" {
			out = append(out, id)
		}
	}
	return out
}

func metaID(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case uint64:
		return strconv.FormatUint(x, 10)
	}
	return ""
}

// metaInt is a count as logged, a string.
func metaInt(v any) int {
	n, _ := strconv.Atoi(metaID(v))
	return n
}
