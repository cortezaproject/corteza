package service

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/revisions"
	"github.com/crusttech/human/server/system/types"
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
	// Area is where the console shows what the change was on, as the event
	// log places it: "<stage>" or "<stage>.<section>", empty when no section does.
	Area string `json:"area"`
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

// changelogBranching is the copy made when a new draft is branched: the new
// draft records it once, as its own creation.
var changelogBranching = []string{"corteza::compose:namespace", "compose:namespace"}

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
	if a.Action == "clone" {
		for _, prefix := range changelogBranching {
			if strings.HasPrefix(a.Resource, prefix) {
				return false
			}
		}
	}
	return true
}

// changelogProjectSections are, by action on the project itself, the sections
// showing what it changed.
var changelogProjectSections = map[string][]string{
	"updateGates":             {"setup.gates"},
	"raiseGateRequest":        {"setup.gates"},
	"editGateRequest":         {"setup.gates"},
	"signGateRequest":         {"setup.gates"},
	"sendBackGateRequest":     {"setup.gates"},
	"createEndUser":           {"build.users"},
	"addEndUser":              {"build.users"},
	"removeEndUser":           {"build.users"},
	"savePrivacyNotice":       {"context.privacyNotice", "govern.privacyNotice"},
	"publishPrivacyNotice":    {"context.privacyNotice", "govern.privacyNotice"},
	"recordPrivacyAcceptance": {"build.users"},
}

// readsChange reports whether the caller reads the sections showing the kind
// a changed, or for the project itself the action; anything no section holds
// is read with the version. The log names a kind with or without "corteza::".
func readsChange(ctx context.Context, projectID uint64, a *actionlog.Action) bool {
	kind, _, _ := strings.Cut(a.Resource, "/")
	if !strings.HasPrefix(kind, "corteza::") {
		kind = "corteza::" + kind
	}
	areas, ok := types.ProjectResourceSections[kind]
	if !ok && kind == types.ProjectResourceType {
		areas, ok = changelogProjectSections[a.Action]
	}
	return !ok || ReadsProjectSection(ctx, projectID, areas...)
}

// changeArea is where the console shows a's change, as the event log places it.
func changeArea(a *actionlog.Action) string {
	kind, _, _ := strings.Cut(a.Resource, "/")
	if !strings.HasPrefix(kind, "corteza::") {
		kind = "corteza::" + kind
	}
	areas, _ := eventSections(kind, a.Action)
	return eventArea(kind, areas)
}

// repeats reports whether a is the entry just kept again: the same action on
// the same resource with the same change, recorded within seconds of it. Some
// writes record themselves twice.
func repeats(kept []*ProjectChangelogEntry, a *actionlog.Action) bool {
	if len(kept) == 0 {
		return false
	}
	last := kept[len(kept)-1]
	return last.Resource == a.Resource && last.Action == a.Action &&
		last.Description == a.Description && sameDelta(last.Delta, a.Delta) &&
		last.Timestamp.Sub(a.Timestamp).Abs() < 5*time.Second
}

func sameDelta(a, b []*revisions.Change) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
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
			if !changelogKeeps(a) || repeats(out, a) || !readsChange(ctx, p.ID, a) {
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
				Area:        changeArea(a),
			})
			if uint(len(out)) == limit {
				break
			}
		}
	}

	return out, nil
}
