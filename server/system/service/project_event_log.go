package service

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/revisions"
	"github.com/crusttech/human/server/store"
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
		// TraceID keeps the entries of one action-log trace.
		TraceID string
		// Search keeps the entries whose description, action, resource or
		// error holds it, or made by a person whose name, email or handle does.
		Search string

		searchActorIDs []string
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
		// SLA is what a service level warning or breach told, and of what.
		SLA *ProjectEventSLA `json:"sla,omitempty"`
		// McpSession is the MCP session that made the action, for a caller
		// who reads the project's MCP history.
		McpSession *ProjectEventMcpSession `json:"mcpSession,omitempty"`

		traceID string
	}

	// ProjectEventMcpSession is the MCP session behind an event: which
	// session, and the MCP client that held it.
	ProjectEventMcpSession struct {
		SessionID  uint64 `json:"sessionID,string"`
		ClientName string `json:"clientName"`
	}

	// ProjectEventSLA is a request's service level clock that was told of,
	// who was told (none when nobody was), and the request's title.
	ProjectEventSLA struct {
		Clock       string   `json:"clock"`
		NotifiedIDs []string `json:"notifiedIDs"`
		Request     string   `json:"request"`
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
	"corteza::compose:record":          {"build.dataLayer"},
	"corteza::compose:module":          {"build.dataLayer"},
	"corteza::compose:module-field":    {"build.dataLayer"},
	"corteza::compose:page":            {"build.pages"},
	"corteza::compose:page-layout":     {"build.pages"},
	"corteza::compose:chart":           {"build.pages"},
	"corteza::system:ai-conversation":  {"build.agents"},
	"corteza::automation:trigger":      {"build.automations"},
	"corteza::system:application":      {"build.customApp"},
	"corteza::system:user":             {"build.users"},
	"corteza::system:label-definition": {"setup.labels"},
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
		TraceID:            f.TraceID,
		Search:             f.Search,
		SearchActorIDs:     f.searchActorIDs,
	}
	if f.ActorID != 0 {
		out.ActorID = []string{strconv.FormatUint(f.ActorID, 10)}
	}
	return out
}

// eventSearching resolves the people f's search names, for the action log.
func (svc *project) eventSearching(ctx context.Context, f ProjectEventLogFilter) (ProjectEventLogFilter, error) {
	ids, err := usersNamed(ctx, svc.store, f.Search)
	f.searchActorIDs = make([]string, len(ids))
	for i, id := range ids {
		f.searchActorIDs[i] = strconv.FormatUint(id, 10)
	}
	return f, err
}

// EventLog lists what was recorded against a version, newest first: up to
// f.Limit actions older than f.BeforeActionID, reads left out and failures
// kept, each only when the caller reads the sections showing it.
func (svc *project) EventLog(ctx context.Context, projectID uint64, f ProjectEventLogFilter) ([]*ProjectEventLogEntry, error) {
	out, _, err := svc.EventLogPage(ctx, projectID, f)
	return out, err
}

// EventLogPage is EventLog with where to go on from: when the scan stopped
// before the page filled and older actions remain, next is the action to list
// older than; otherwise 0.
func (svc *project) EventLogPage(ctx context.Context, projectID uint64, f ProjectEventLogFilter) (_ []*ProjectEventLogEntry, next uint64, err error) {
	p, err := svc.readsEventLog(ctx, projectID)
	if err != nil {
		return nil, 0, err
	}
	if f, err = svc.eventSearching(ctx, f); err != nil {
		return nil, 0, err
	}

	limit := f.Limit
	if limit == 0 {
		limit = changelogPageSize
	}
	limit = min(limit, changelogMaxPage)

	out := make([]*ProjectEventLogEntry, 0, limit)
	af := f.actionlog(p.ID)
	before, scanned, more := f.BeforeActionID, 0, true
	for uint(len(out)) < limit && scanned < changelogScanLimit {
		af.BeforeActionID, af.Limit = before, limit*2
		set, _, err := svc.actionlog.Find(ctx, af)
		if err != nil {
			return nil, 0, err
		}
		more = uint(len(set)) == af.Limit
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
				SLA:         eventSLA(a),
				traceID:     a.TraceID,
			})
			if uint(len(out)) == limit {
				break
			}
		}
	}

	if uint(len(out)) < limit && more {
		next = before
	}
	return out, next, svc.tagMcpSessions(ctx, p, out)
}

// tagMcpSessions names the MCP session behind each entry whose trace is one,
// when the caller reads p's MCP history.
func (svc *project) tagMcpSessions(ctx context.Context, p *types.Project, entries []*ProjectEventLogEntry) error {
	if len(entries) == 0 || !ReadsProjectSection(ctx, p.ID, projectMcpHistoryArea) {
		return nil
	}
	traces := []string{}
	for _, e := range entries {
		if e.traceID != "" && !slices.Contains(traces, e.traceID) {
			traces = append(traces, e.traceID)
		}
	}
	if len(traces) == 0 {
		return nil
	}
	set, _, err := store.SearchMcpSessions(ctx, svc.store, types.McpSessionFilter{TraceID: traces})
	if err != nil {
		return err
	}
	byTrace := map[string]*ProjectEventMcpSession{}
	for _, ses := range set {
		byTrace[ses.TraceID] = &ProjectEventMcpSession{SessionID: ses.ID, ClientName: ses.ClientName}
	}
	for _, e := range entries {
		e.McpSession = byTrace[e.traceID]
	}
	return nil
}

// EventLogCounts totals the event log under f by day, the way EventLog
// filters it, from the action log's grouped report rather than its rows.
func (svc *project) EventLogCounts(ctx context.Context, projectID uint64, f ProjectEventLogFilter) (*ProjectEventLogCounts, error) {
	p, err := svc.readsEventLog(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if f, err = svc.eventSearching(ctx, f); err != nil {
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

type (
	// ProjectEventChain is one event's chain of cause and effect as a version's
	// event log may show it.
	ProjectEventChain struct {
		Set []*ProjectEventChainEntry `json:"set"`
		// Traced is false for an event logged before events were linked to
		// their causes; Set then holds the event alone.
		Traced bool `json:"traced"`
		// Truncated says the chain held more than eventChainLimit events.
		Truncated bool `json:"truncated"`
	}

	// ProjectEventChainEntry is one event of a chain: in full when the caller's
	// view of the log holds it, otherwise only when it happened and what it
	// resulted from.
	ProjectEventChainEntry struct {
		ID             uint64    `json:"actionID,string"`
		ParentActionID uint64    `json:"parentActionID,string"`
		Timestamp      time.Time `json:"timestamp"`
		Hidden         bool      `json:"hidden,omitempty"`

		ActorID     uint64              `json:"actorID,string,omitempty"`
		Resource    string              `json:"resource,omitempty"`
		Action      string              `json:"action,omitempty"`
		Description string              `json:"description,omitempty"`
		Error       string              `json:"error,omitempty"`
		Severity    *actionlog.Severity `json:"severity,omitempty"`
		Area        string              `json:"area,omitempty"`
		SLA         *ProjectEventSLA    `json:"sla,omitempty"`
	}
)

// eventChainLimit is the store's ceiling on one page of a trace.
const eventChainLimit = 1000

// EventChain is the chain of cause and effect of one event of a version's
// event log: every event of its trace, reads left out and what they caused
// hung from their own cause, each in full only where the caller's view of the
// log holds it. An event the caller's log does not list is not found.
func (svc *project) EventChain(ctx context.Context, projectID, actionID uint64) (*ProjectEventChain, error) {
	p, err := svc.readsEventLog(ctx, projectID)
	if err != nil {
		return nil, err
	}

	set, _, err := svc.actionlog.Find(ctx, actionlog.Filter{
		ResourceRevisionID: p.ID,
		BeforeActionID:     actionID + 1,
		Limit:              1,
	})
	if err != nil {
		return nil, err
	}
	if len(set) == 0 || set[0].ID != actionID {
		return nil, ProjectErrNotFound()
	}
	ev := set[0]
	if _, ok := eventPasses(ctx, p.ID, eventKind(ev.Resource), ev.Action, ProjectEventLogFilter{}); !ok {
		return nil, ProjectErrNotFound()
	}

	if ev.TraceID == "" {
		return &ProjectEventChain{Set: []*ProjectEventChainEntry{chainEntry(ctx, p.ID, ev, 0)}}, nil
	}

	trace, _, err := svc.actionlog.Find(ctx, actionlog.Filter{TraceID: ev.TraceID, Limit: eventChainLimit})
	if err != nil {
		return nil, err
	}

	parentOf := make(map[uint64]uint64, len(trace))
	read := map[uint64]bool{}
	for _, a := range trace {
		parentOf[a.ID] = a.ParentActionID
		if a.ID != ev.ID && slices.Contains(changelogSkippedActions, a.Action) {
			read[a.ID] = true
		}
	}

	// cause is the nearest cause of id that is not a read
	cause := func(id uint64) uint64 {
		for range trace {
			if !read[id] {
				break
			}
			id = parentOf[id]
		}
		return id
	}

	out := &ProjectEventChain{
		Set:       make([]*ProjectEventChainEntry, 0, len(trace)),
		Traced:    true,
		Truncated: len(trace) >= eventChainLimit,
	}
	for _, a := range trace {
		if !read[a.ID] {
			out.Set = append(out.Set, chainEntry(ctx, p.ID, a, cause(a.ParentActionID)))
		}
	}
	return out, nil
}

// chainEntry is a in a chain read on version projectID, hung from parent.
func chainEntry(ctx context.Context, projectID uint64, a *actionlog.Action, parent uint64) *ProjectEventChainEntry {
	e := &ProjectEventChainEntry{ID: a.ID, ParentActionID: parent, Timestamp: a.Timestamp}

	area, ok := "", a.ResourceRevisionID == projectID
	if ok {
		area, ok = eventPasses(ctx, projectID, eventKind(a.Resource), a.Action, ProjectEventLogFilter{})
	}
	if !ok {
		e.Hidden = true
		return e
	}

	severity := a.Severity
	e.ActorID, e.Resource, e.Action = a.ActorID, a.Resource, a.Action
	e.Description, e.Error, e.Severity, e.Area = a.Description, a.Error, &severity, area
	e.SLA = eventSLA(a)
	return e
}

// eventSLA is a's service level detail when a is a request's warning or
// breach, nil otherwise.
func eventSLA(a *actionlog.Action) *ProjectEventSLA {
	if eventKind(a.Resource) != "corteza::system:project-request" ||
		(a.Action != "slaWarned" && a.Action != "slaBreached") {
		return nil
	}
	return &ProjectEventSLA{
		Clock:       metaString(a.Meta, "slaClock"),
		NotifiedIDs: metaIDList(a.Meta, "notifiedIDs"),
		Request:     metaString(a.Meta, "projectRequest.title"),
	}
}
