package service

import (
	"context"
	"slices"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

type (
	// mcpHistory is the organisation's MCP history: every session, counted
	// from all its calls, for whoever reads the event log.
	mcpHistory struct {
		store     store.Storer
		actionlog actionlog.Recorder
		ac        mcpHistoryAccessController
	}

	mcpHistoryAccessController interface {
		CanReadActionLog(ctx context.Context) bool
	}

	// McpTraceSession is the MCP session an action-log trace belongs to.
	McpTraceSession struct {
		SessionID  uint64 `json:"sessionID,string"`
		TraceID    string `json:"traceID"`
		ClientName string `json:"clientName"`
	}
)

var DefaultMcpHistory *mcpHistory

func McpHistory() *mcpHistory {
	return &mcpHistory{store: DefaultStore, actionlog: DefaultActionlog, ac: DefaultAccessControl}
}

func (svc *mcpHistory) reads(ctx context.Context) error {
	if !svc.ac.CanReadActionLog(ctx) {
		return errors.Unauthorized("not allowed to read the MCP history")
	}
	return nil
}

// Sessions lists the organisation's MCP sessions f keeps, newest first.
func (svc *mcpHistory) Sessions(ctx context.Context, f McpHistoryFilter) ([]*McpSessionSummary, error) {
	if err := svc.reads(ctx); err != nil {
		return nil, err
	}
	f, err := f.searching(ctx, svc.store)
	if err != nil {
		return nil, err
	}
	ids, err := store.McpSessionIDs(ctx, svc.store, f.query(0))
	if err != nil || len(ids) == 0 {
		return []*McpSessionSummary{}, err
	}
	sessions, _, err := store.SearchMcpSessions(ctx, svc.store, types.McpSessionFilter{SessionID: ids})
	if err != nil {
		return nil, err
	}
	calls, _, err := store.SearchMcpToolCalls(ctx, svc.store, types.McpToolCallFilter{SessionID: ids})
	if err != nil {
		return nil, err
	}

	bySession := map[uint64]types.McpToolCallSet{}
	for _, c := range calls {
		bySession[c.SessionID] = append(bySession[c.SessionID], c)
	}
	byID := map[uint64]*types.McpSession{}
	for _, s := range sessions {
		byID[s.ID] = s
	}

	names := map[uint64]string{}
	out := make([]*McpSessionSummary, 0, len(ids))
	for _, sid := range ids {
		ses, ok := byID[sid]
		if !ok {
			continue
		}
		changes, err := svc.changes(ctx, ses.TraceID)
		if err != nil {
			return nil, err
		}
		sum, _ := mcpSummary(ses, bySession[sid], 0, len(changes))
		sum.Projects = svc.projectsOf(ctx, bySession[sid], names)
		out = append(out, sum)
	}
	return out, nil
}

// TraceSessions are the MCP sessions the given action-log traces belong to.
func (svc *mcpHistory) TraceSessions(ctx context.Context, traceIDs []string) ([]*McpTraceSession, error) {
	if err := svc.reads(ctx); err != nil {
		return nil, err
	}
	out := []*McpTraceSession{}
	if len(traceIDs) == 0 {
		return out, nil
	}
	set, _, err := store.SearchMcpSessions(ctx, svc.store, types.McpSessionFilter{TraceID: traceIDs})
	if err != nil {
		return nil, err
	}
	for _, s := range set {
		out = append(out, &McpTraceSession{SessionID: s.ID, TraceID: s.TraceID, ClientName: s.ClientName})
	}
	return out, nil
}

// Facets are what the organisation's MCP history filters offer.
func (svc *mcpHistory) Facets(ctx context.Context) (*McpHistoryFacets, error) {
	if err := svc.reads(ctx); err != nil {
		return nil, err
	}
	fc, err := store.McpSessionFacets(ctx, svc.store, types.McpSessionQuery{})
	if err != nil {
		return nil, err
	}
	out := &McpHistoryFacets{UserIDs: idStrings(fc.UserIDs), ClientNames: fc.ClientNames, Projects: []McpProjectRef{}}
	names := map[uint64]string{}
	for _, root := range fc.RootProjectIDs {
		out.Projects = append(out.Projects, McpProjectRef{ProjectID: root, Name: svc.projectName(ctx, root, names)})
	}
	return out, nil
}

// Session is one session with every call it made, each naming the project
// chain it went into, and what its trace changed.
func (svc *mcpHistory) Session(ctx context.Context, sessionID uint64) (*McpSessionDetail, error) {
	if err := svc.reads(ctx); err != nil {
		return nil, err
	}
	ses, err := store.LookupMcpSessionByID(ctx, svc.store, sessionID)
	if err != nil {
		return nil, errors.NotFound("MCP session not found")
	}
	calls, _, err := store.SearchMcpToolCalls(ctx, svc.store, types.McpToolCallFilter{SessionID: []uint64{sessionID}})
	if err != nil {
		return nil, err
	}
	changes, err := svc.changes(ctx, ses.TraceID)
	if err != nil {
		return nil, err
	}

	names := map[uint64]string{}
	sum, shown := mcpSummary(ses, calls, 0, len(changes))
	sum.Projects = svc.projectsOf(ctx, calls, names)

	out := &McpSessionDetail{
		McpSessionSummary: *sum,
		Scopes:            ses.Scopes,
		Transport:         ses.Transport,
		ServerName:        ses.ServerName,
		ServerVersion:     ses.ServerVersion,
		TraceID:           ses.TraceID,
		Calls:             make([]*McpCallView, 0, len(shown)),
		Changes:           changes,
	}
	for _, c := range shown {
		out.Calls = append(out.Calls, &McpCallView{
			CallID: c.ID, At: c.CreatedAt, Tool: c.Tool, Outcome: c.Outcome, ErrorCode: c.ErrorCode,
			Args: c.Args, Result: c.Result, Section: c.Sections, DurationMs: c.DurationMs,
			ProjectID: c.RootProjectID,
		})
	}
	out.AuthClient = authClientName(ctx, svc.store, ses.AuthClientID)
	return out, nil
}

// changes are what a session's trace recorded, reads left out, newest first.
func (svc *mcpHistory) changes(ctx context.Context, traceID string) ([]*ProjectEventLogEntry, error) {
	out := []*ProjectEventLogEntry{}
	if traceID == "" {
		return out, nil
	}
	set, _, err := svc.actionlog.Find(ctx, actionlog.Filter{TraceID: traceID, Limit: mcpChangesScan})
	if err != nil {
		return nil, err
	}
	for _, a := range set {
		if slices.Contains(changelogSkippedActions, a.Action) {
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
		})
	}
	return out, nil
}

// projectsOf are the chains calls went into, in the order first called; the
// calls naming no project come as projectID 0.
func (svc *mcpHistory) projectsOf(ctx context.Context, calls types.McpToolCallSet, names map[uint64]string) []McpProjectRef {
	out := []McpProjectRef{}
	seen := map[uint64]bool{}
	sorted := slices.Clone(calls)
	slices.SortFunc(sorted, func(a, b *types.McpToolCall) int { return a.CreatedAt.Compare(b.CreatedAt) })
	for _, c := range sorted {
		if seen[c.RootProjectID] {
			continue
		}
		seen[c.RootProjectID] = true
		out = append(out, McpProjectRef{ProjectID: c.RootProjectID, Name: svc.projectName(ctx, c.RootProjectID, names)})
	}
	return out
}

// projectName is the name of a chain's root project, its namespace's; empty
// for 0 or a project gone since.
func (svc *mcpHistory) projectName(ctx context.Context, root uint64, names map[uint64]string) string {
	if root == 0 {
		return ""
	}
	if n, ok := names[root]; ok {
		return n
	}
	name := ""
	if p, err := store.LookupProjectByID(ctx, svc.store, root); err == nil {
		name = p.Handle
		if ns, err := store.LookupComposeNamespaceByID(ctx, svc.store, p.Config.NamespaceID); err == nil && ns.Name != "" {
			name = ns.Name
		}
	}
	names[root] = name
	return name
}

// authClientName is the auth client's name, else its handle; empty for none.
func authClientName(ctx context.Context, s store.AuthClients, id uint64) string {
	if id == 0 {
		return ""
	}
	ac, err := store.LookupAuthClientByID(ctx, s, id)
	if err != nil {
		return ""
	}
	if ac.Meta != nil && ac.Meta.Name != "" {
		return ac.Meta.Name
	}
	return ac.Handle
}
