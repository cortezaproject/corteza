package service

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/revisions"
)

// ProjectChangelogEntry is one configuration change recorded against a
// project version.
type ProjectChangelogEntry struct {
	ID          uint64              `json:"actionID,string"`
	Timestamp   time.Time           `json:"timestamp"`
	ActorID     uint64              `json:"actorID,string"`
	Resource    string              `json:"resource"`
	Action      string              `json:"action"`
	Description string              `json:"description"`
	Delta       []*revisions.Change `json:"delta,omitempty"`
}

const (
	changelogPageSize = 50
	changelogMaxPage  = 200
	// How many action log rows one call reads at most while skipping what is
	// not a configuration change, so a version buried under record traffic
	// cannot make a page read the whole log.
	changelogScanLimit = 2000
)

// changelogSkippedActions are reads, listings and housekeeping: nothing in
// them changes a version's configuration.
var changelogSkippedActions = []string{"lookup", "search", "list", "read", "members", "searchMembers"}

// changelogData is the application's own data; the change log is about how
// the project is configured.
var changelogData = []string{"corteza::compose:record", "compose:record"}

// changelogKeeps reports whether an action belongs in a version's change log: it
// went through, and it changed configuration rather than read it or touched
// the application's records.
func changelogKeeps(a *actionlog.Action) bool {
	if a.Error != "" || slices.Contains(changelogSkippedActions, a.Action) {
		return false
	}
	for _, prefix := range changelogData {
		if strings.HasPrefix(a.Resource, prefix) {
			return false
		}
	}
	return true
}

// repeats reports whether a is the entry just kept again: the same action on
// the same resource, recorded within seconds of it. Some writes record
// themselves twice.
func repeats(kept []*ProjectChangelogEntry, a *actionlog.Action) bool {
	if len(kept) == 0 {
		return false
	}
	last := kept[len(kept)-1]
	return last.Resource == a.Resource && last.Action == a.Action &&
		last.Description == a.Description && last.Timestamp.Sub(a.Timestamp).Abs() < 5*time.Second
}

// Changelog lists the configuration changes recorded against a version,
// newest first: up to limit of them, older than beforeActionID when set.
// Anyone who may read the version may read its change log; the action log's
// own, global read permission is not asked for.
func (svc *project) Changelog(ctx context.Context, projectID, beforeActionID uint64, limit uint) ([]*ProjectChangelogEntry, error) {
	p, err := loadProject(ctx, svc.store, projectID)
	if err != nil {
		return nil, err
	}
	if !svc.ac.CanReadProject(ctx, p) {
		return nil, ProjectErrNotAllowedToRead()
	}

	if limit == 0 {
		limit = changelogPageSize
	}
	limit = min(limit, changelogMaxPage)

	out := make([]*ProjectChangelogEntry, 0, limit)
	before, scanned := beforeActionID, 0
	for uint(len(out)) < limit && scanned < changelogScanLimit {
		set, _, err := svc.actionlog.Find(ctx, actionlog.Filter{
			ResourceRevisionID: p.ID,
			BeforeActionID:     before,
			Limit:              limit * 2,
		})
		if err != nil {
			return nil, err
		}
		if len(set) == 0 {
			break
		}

		for _, a := range set {
			scanned++
			before = a.ID
			if !changelogKeeps(a) || repeats(out, a) {
				continue
			}
			out = append(out, &ProjectChangelogEntry{
				ID:          a.ID,
				Timestamp:   a.Timestamp,
				ActorID:     a.ActorID,
				Resource:    a.Resource,
				Action:      a.Action,
				Description: a.Description,
				Delta:       a.Delta,
			})
			if uint(len(out)) == limit {
				break
			}
		}
	}

	return out, nil
}
