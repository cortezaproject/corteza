package service

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/revisions"
	"github.com/crusttech/human/server/system/types"
)

type (
	// ProjectEventLogFilter narrows a version's event log; the zero value
	// lists everything.
	ProjectEventLogFilter struct {
		BeforeActionID uint64
		Limit          uint
		From, To       *time.Time
		// Stage keeps the entries shown in one of that stage's sections.
		Stage string
		// Failed keeps only what failed (true) or only what went through (false).
		Failed  *bool
		ActorID uint64
	}

	// ProjectEventLogEntry is one action recorded against a project version.
	ProjectEventLogEntry struct {
		ID          uint64              `json:"actionID,string"`
		Timestamp   time.Time           `json:"timestamp"`
		ActorID     uint64              `json:"actorID,string"`
		Resource    string              `json:"resource"`
		Action      string              `json:"action"`
		Description string              `json:"description"`
		Error       string              `json:"error,omitempty"`
		Delta       []*revisions.Change `json:"delta,omitempty"`
		// Area is where the console shows what the action was on, "<stage>"
		// or "<stage>.<section>"; empty when no section does.
		Area string `json:"area"`
	}

	// ProjectEventLogCounts are the event log's totals under a filter.
	ProjectEventLogCounts struct {
		Days   []*ProjectEventLogDay `json:"days"`
		Events uint                  `json:"events"`
		Errors uint                  `json:"errors"`
		// Actors are the people behind the events, the system (0) left out.
		Actors []string `json:"actors"`
	}

	ProjectEventLogDay struct {
		Day    string `json:"day"`
		Events uint   `json:"events"`
		Errors uint   `json:"errors"`
	}
)

const projectEventLogArea = "manage.eventLog"

// eventLogSections are, by kind the matrix places in no section, the
// sections showing it. Records are the application's data and read with its
// data layer.
var eventLogSections = map[string][]string{
	"corteza::compose:record":         {"build.dataLayer"},
	"corteza::compose:module":         {"build.dataLayer"},
	"corteza::compose:module-field":   {"build.dataLayer"},
	"corteza::compose:page":           {"build.pages"},
	"corteza::compose:page-layout":    {"build.pages"},
	"corteza::compose:chart":          {"build.pages"},
	"corteza::system:ai-conversation": {"build.agents"},
	"corteza::automation:trigger":     {"build.automations"},
	"corteza::system:application":     {"build.customApp"},
	"corteza::system:user":            {"build.users"},
}

// eventLogProjectSections are, by action on the project itself, the sections
// showing it: the change log's, and membership.
var eventLogProjectSections = func() map[string][]string {
	out := map[string][]string{
		"addMember":      {"setup.members"},
		"removeMember":   {"setup.members"},
		"updateRole":     {"setup.members"},
		"resetRole":      {"setup.members"},
		"setConnections": {"setup.connections"},
	}
	for action, areas := range changelogProjectSections {
		out[action] = areas
	}
	return out
}()

// eventKind is a's resource type with the "corteza::" prefix, which the log
// writes with or without.
func eventKind(resource string) string {
	kind, _, _ := strings.Cut(resource, "/")
	if !strings.HasPrefix(kind, "corteza::") {
		kind = "corteza::" + kind
	}
	return kind
}

// eventSections are the sections showing an action of kind; ok is false when
// none does and the action is read with the version.
func eventSections(kind, action string) (areas []string, ok bool) {
	if kind == types.ProjectResourceType {
		areas, ok = eventLogProjectSections[action]
		return
	}
	if areas, ok = types.ProjectResourceSections[kind]; ok {
		return
	}
	areas, ok = eventLogSections[kind]
	return
}

// eventArea is where the console shows an action: its first section, the
// project's own actions and its namespace's under Setup when no section holds
// them, and a request under Manage, as the log does not say which category it
// is of.
func eventArea(kind string, areas []string) string {
	switch {
	case kind == types.ProjectRequestResourceType:
		return types.ProjectStageManage
	case len(areas) > 0:
		return areas[0]
	case kind == types.ProjectResourceType, kind == "corteza::compose:namespace":
		return types.ProjectStageSetup
	}
	return ""
}

// eventLogTypes are the kinds the counts tell apart, without "corteza::":
// every kind a section gates and the project itself.
func eventLogTypes() []string {
	out := []string{strings.TrimPrefix(types.ProjectResourceType, "corteza::")}
	for _, m := range []map[string][]string{types.ProjectResourceSections, eventLogSections} {
		for kind := range m {
			out = append(out, strings.TrimPrefix(kind, "corteza::"))
		}
	}
	slices.Sort(out)
	return out
}

// eventPasses reports whether an action of kind belongs in the caller's view
// of the log under f: it is not a read, the caller reads the sections showing
// it, and it is in f's stage.
func eventPasses(ctx context.Context, projectID uint64, kind, action string, f ProjectEventLogFilter) (area string, ok bool) {
	if slices.Contains(changelogSkippedActions, action) {
		return "", false
	}
	areas, placed := eventSections(kind, action)
	if placed && !ReadsProjectSection(ctx, projectID, areas...) {
		return "", false
	}
	area = eventArea(kind, areas)
	if f.Stage != "" && area != f.Stage && !strings.HasPrefix(area, f.Stage+".") {
		return "", false
	}
	return area, true
}

// readsEventLog loads the version the caller may read the event log of.
func (svc *project) readsEventLog(ctx context.Context, projectID uint64) (*types.Project, error) {
	p, err := loadProject(ctx, svc.store, projectID)
	if err != nil {
		return nil, err
	}
	if !svc.ac.CanReadProject(ctx, p) || !ReadsProjectSection(ctx, p.ID, projectEventLogArea) {
		return nil, ProjectErrNotAllowedToRead()
	}
	return p, nil
}

func (f ProjectEventLogFilter) actionlog(projectID uint64) actionlog.Filter {
	out := actionlog.Filter{
		ResourceRevisionID: projectID,
		FromTimestamp:      f.From,
		ToTimestamp:        f.To,
	}
	if f.ActorID != 0 {
		out.ActorID = []string{strconv.FormatUint(f.ActorID, 10)}
	}
	return out
}

// EventLog lists what was recorded against a version, newest first: up to
// f.Limit actions older than f.BeforeActionID, reads left out and failures
// kept, each only when the caller reads the sections showing it.
func (svc *project) EventLog(ctx context.Context, projectID uint64, f ProjectEventLogFilter) ([]*ProjectEventLogEntry, error) {
	p, err := svc.readsEventLog(ctx, projectID)
	if err != nil {
		return nil, err
	}

	limit := f.Limit
	if limit == 0 {
		limit = changelogPageSize
	}
	limit = min(limit, changelogMaxPage)

	out := make([]*ProjectEventLogEntry, 0, limit)
	af := f.actionlog(p.ID)
	before, scanned := f.BeforeActionID, 0
	for uint(len(out)) < limit && scanned < changelogScanLimit {
		af.BeforeActionID, af.Limit = before, limit*2
		set, _, err := svc.actionlog.Find(ctx, af)
		if err != nil {
			return nil, err
		}
		if len(set) == 0 {
			break
		}

		for _, a := range set {
			scanned++
			before = a.ID
			if f.Failed != nil && *f.Failed != (a.Error != "") {
				continue
			}
			area, ok := eventPasses(ctx, p.ID, eventKind(a.Resource), a.Action, f)
			if !ok {
				continue
			}
			out = append(out, &ProjectEventLogEntry{
				ID:          a.ID,
				Timestamp:   a.Timestamp,
				ActorID:     a.ActorID,
				Resource:    a.Resource,
				Action:      a.Action,
				Description: a.Description,
				Error:       a.Error,
				Delta:       a.Delta,
				Area:        area,
			})
			if uint(len(out)) == limit {
				break
			}
		}
	}

	return out, nil
}

// EventLogCounts totals the event log under f by day, the way EventLog
// filters it, from the action log's grouped report rather than its rows.
func (svc *project) EventLogCounts(ctx context.Context, projectID uint64, f ProjectEventLogFilter) (*ProjectEventLogCounts, error) {
	p, err := svc.readsEventLog(ctx, projectID)
	if err != nil {
		return nil, err
	}

	rows, err := svc.actionlog.Report(ctx, actionlog.ReportRequest{
		Dimensions:    []string{"day", "resourceType", "action", "actor"},
		Metrics:       []string{"count", "errors"},
		ResourceTypes: eventLogTypes(),
		Filter:        f.actionlog(p.ID),
	})
	if err != nil {
		return nil, err
	}

	var (
		out    = &ProjectEventLogCounts{Days: []*ProjectEventLogDay{}, Actors: []string{}}
		byDay  = map[string]*ProjectEventLogDay{}
		actors = map[string]bool{}
	)
	for _, r := range rows {
		kind, _ := r.Dimensions["resourceType"].(string)
		action, _ := r.Dimensions["action"].(string)
		if _, ok := eventPasses(ctx, p.ID, eventKind(kind), action, f); !ok {
			continue
		}

		events, errors := uint(r.Metrics["count"]), uint(r.Metrics["errors"])
		switch {
		case f.Failed == nil:
		case *f.Failed:
			events = errors
		default:
			events, errors = events-errors, 0
		}
		if events == 0 {
			continue
		}

		day, _ := r.Dimensions["day"].(string)
		d := byDay[day]
		if d == nil {
			d = &ProjectEventLogDay{Day: day}
			byDay[day] = d
			out.Days = append(out.Days, d)
		}
		d.Events += events
		d.Errors += errors
		out.Events += events
		out.Errors += errors

		if actor, _ := r.Dimensions["actor"].(string); actor != "" && actor != "0" && !actors[actor] {
			actors[actor] = true
			out.Actors = append(out.Actors, actor)
		}
	}

	slices.SortFunc(out.Days, func(a, b *ProjectEventLogDay) int { return strings.Compare(a.Day, b.Day) })
	slices.Sort(out.Actors)
	return out, nil
}
