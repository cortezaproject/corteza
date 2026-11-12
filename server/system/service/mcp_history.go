package service

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/crusttech/human/server/pkg/actionlog"
	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/go-chi/jwtauth"
	"go.uber.org/zap"
)

// projectMcpHistoryArea is the section a project's MCP sessions are read in.
const projectMcpHistoryArea = "setup.history"

// mcpHistoryPage is how many sessions a page of the history holds by default.
const (
	mcpHistoryPage    = 30
	mcpHistoryMaxPage = 100
	// mcpChangesScan bounds how many actions of one session's trace are read.
	mcpChangesScan = 500
	// mcpSessionIdle is how long the recorder keeps an unused session in
	// memory; a later call finds its row in the store again.
	mcpSessionIdle = time.Hour
)

type (
	// mcpRecorder stores the tool calls MCP sessions make, one session row per
	// transport session and person, and runs each call in its session's trace.
	mcpRecorder struct {
		store store.Storer
		log   *zap.Logger
		now   func() time.Time

		mu       sync.Mutex
		sessions map[string]*recordedSession
		swept    time.Time
	}

	// recordedSession is a session row the recorder holds, and when a call
	// last used it.
	recordedSession struct {
		ses  *types.McpSession
		used time.Time
	}

	// McpHistoryFilter narrows an MCP history page: by the sessions' status,
	// the people who authorised them, their MCP clients, the chain roots they
	// called into (0 for calls naming no project) and when they started.
	McpHistoryFilter struct {
		Statuses    []string
		UserIDs     []uint64
		ClientNames []string
		ProjectIDs  []uint64
		From        *time.Time
		// Search keeps the sessions naming it in their MCP client or a tool,
		// or held by a person whose name, email or handle holds it.
		Search          string
		BeforeSessionID uint64
		Limit           uint

		searchUserIDs []uint64
	}

	// McpHistoryFacets are what an MCP history's filters offer: the people
	// and MCP clients of its sessions and, organisation-wide, the projects
	// they called into.
	McpHistoryFacets struct {
		UserIDs     []string        `json:"userIDs"`
		ClientNames []string        `json:"clientNames"`
		Projects    []McpProjectRef `json:"projects,omitempty"`
	}

	// McpProjectRef is a project chain a session called into, by its root;
	// projectID 0 with no name stands for calls naming no project.
	McpProjectRef struct {
		ProjectID uint64 `json:"projectID,string"`
		Name      string `json:"name"`
	}

	// McpSessionSummary is one MCP session as a project's history lists it:
	// counted from the calls into that project's chain and the calls that
	// named no project.
	McpSessionSummary struct {
		SessionID     uint64                    `json:"sessionID,string"`
		UserID        uint64                    `json:"userID,string"`
		Roles         []types.ProjectMemberRole `json:"roles"`
		ClientName    string                    `json:"clientName"`
		ClientVersion string                    `json:"clientVersion"`
		Status        string                    `json:"status"`
		Tools         []string                  `json:"tools"`
		CallCount     int                       `json:"callCount"`
		WriteCount    int                       `json:"writeCount"`
		ChangeCount   int                       `json:"changeCount"`
		// OtherCallCount is how many of the session's calls went to other projects.
		OtherCallCount int       `json:"otherCallCount"`
		Sections       []string  `json:"sections"`
		StartedAt      time.Time `json:"startedAt"`
		EndedAt        time.Time `json:"endedAt"`
		// Projects are the chains the session called into, organisation-wide.
		Projects []McpProjectRef `json:"projects,omitempty"`
	}

	// McpSessionDetail is one session with its calls, its changes and the
	// facts of its connection.
	McpSessionDetail struct {
		McpSessionSummary
		AuthClient    string `json:"authClient"`
		Scopes        string `json:"scopes"`
		Transport     string `json:"transport"`
		ServerName    string `json:"serverName"`
		ServerVersion string `json:"serverVersion"`
		TraceID       string `json:"traceID"`
		// LogProjectID is the version whose event log holds the session's
		// changes: the one its latest write named, else the one asked about.
		LogProjectID uint64                  `json:"logProjectID,string"`
		Calls        []*McpCallView          `json:"calls"`
		Changes      []*ProjectEventLogEntry `json:"changes"`
	}

	// McpCallView is one recorded tool call.
	McpCallView struct {
		CallID     uint64    `json:"callID,string"`
		At         time.Time `json:"at"`
		Tool       string    `json:"tool"`
		Outcome    string    `json:"outcome"`
		ErrorCode  string    `json:"errorCode,omitempty"`
		Args       string    `json:"args"`
		Result     string    `json:"result"`
		Section    string    `json:"section,omitempty"`
		DurationMs int       `json:"durationMs"`
		// ProjectID is the chain root the call went into, organisation-wide.
		ProjectID uint64 `json:"projectID,string,omitempty"`
	}
)

var DefaultMcpRecorder *mcpRecorder

func McpRecorder(s store.Storer, log *zap.Logger) *mcpRecorder {
	return &mcpRecorder{store: s, log: log, now: time.Now, sessions: map[string]*recordedSession{}}
}

// Begin records nothing for a call with no transport session or no person
// behind it; the developer's own stdio server has neither.
func (r *mcpRecorder) Begin(ctx context.Context, call mcpkit.RecordedCall) (context.Context, func(mcpkit.CallOutcome)) {
	ident := a.GetIdentityFromContext(ctx)
	if call.Session.ID == "" || ident == nil || !ident.Valid() {
		return ctx, func(mcpkit.CallOutcome) {}
	}

	ses, err := r.session(ctx, call, ident)
	if err != nil {
		r.warn("could not record an MCP session", err)
		return ctx, func(mcpkit.CallOutcome) {}
	}

	return actionlog.WithTrace(ctx, ses.TraceID), func(out mcpkit.CallOutcome) {
		r.finish(context.WithoutCancel(ctx), ses, call, out)
	}
}

func (r *mcpRecorder) warn(msg string, err error) {
	if r.log != nil {
		r.log.Warn(msg, zap.Error(err))
	}
}

// session is the session row of call's transport session and person, made on
// its first call.
func (r *mcpRecorder) session(ctx context.Context, call mcpkit.RecordedCall, ident a.Identifiable) (*types.McpSession, error) {
	key := call.Session.ID + "/" + strconv.FormatUint(ident.Identity(), 10)

	r.mu.Lock()
	defer r.mu.Unlock()

	now := r.now()
	r.forgetIdle(now)
	if held, ok := r.sessions[key]; ok {
		held.used = now
		return held.ses, nil
	}

	set, _, err := store.SearchMcpSessions(ctx, r.store, types.McpSessionFilter{
		TransportSession: call.Session.ID,
		UserID:           ident.Identity(),
	})
	if err != nil {
		return nil, err
	}
	if len(set) > 0 {
		r.sessions[key] = &recordedSession{ses: set[0], used: now}
		return set[0], nil
	}

	ses := &types.McpSession{
		ID:               id.Next(),
		TransportSession: call.Session.ID,
		UserID:           ident.Identity(),
		ClientName:       call.Session.ClientName,
		ClientVersion:    call.Session.ClientVersion,
		Scopes:           tokenScopes(ctx),
		Transport:        call.Session.Transport,
		ServerName:       call.Session.ServerName,
		ServerVersion:    call.Session.ServerVersion,
		TraceID:          actionlog.NewTrace(),
		CreatedAt:        call.Started,
		LastCallAt:       call.Started,
	}
	if ci, ok := ident.(a.ClientIdentifiable); ok {
		ses.AuthClientID = ci.ClientID()
	}
	if err = store.CreateMcpSession(ctx, r.store, ses); err != nil {
		return nil, err
	}
	r.sessions[key] = &recordedSession{ses: ses, used: now}
	return ses, nil
}

// forgetIdle drops the sessions no call used for mcpSessionIdle, looking at
// most once a minute; r.mu is held.
func (r *mcpRecorder) forgetIdle(now time.Time) {
	if now.Sub(r.swept) < time.Minute {
		return
	}
	r.swept = now
	for key, held := range r.sessions {
		if now.Sub(held.used) > mcpSessionIdle {
			delete(r.sessions, key)
		}
	}
}

// tokenScopes are the scopes on the request's token, space-separated.
func tokenScopes(ctx context.Context) string {
	token, _, _ := jwtauth.FromContext(ctx)
	if token == nil {
		return ""
	}
	scope, _ := token.Get("scope")
	s, _ := scope.(string)
	return s
}

func (r *mcpRecorder) finish(ctx context.Context, ses *types.McpSession, call mcpkit.RecordedCall, out mcpkit.CallOutcome) {
	projectID := mcpCallProject(call.Args)
	row := &types.McpToolCall{
		ID:            id.Next(),
		SessionID:     ses.ID,
		Tool:          call.Tool,
		Risk:          string(call.Risk),
		Outcome:       out.Kind,
		ErrorCode:     out.ErrorCode,
		Args:          call.ArgsJSON,
		Result:        out.Result,
		ProjectID:     projectID,
		RootProjectID: rootProjectID(ctx, r.store, projectID),
		Sections:      McpToolSection(call.Tool),
		CreatedAt:     call.Started,
		DurationMs:    int(out.Duration / time.Millisecond),
	}
	if err := store.CreateMcpToolCall(ctx, r.store, row); err != nil {
		r.warn("could not record an MCP tool call", err)
		return
	}

	r.mu.Lock()
	ses.LastCallAt = call.Started.Add(out.Duration)
	upd := *ses
	r.mu.Unlock()
	if err := store.UpdateMcpSession(ctx, r.store, &upd); err != nil {
		r.warn("could not record an MCP session's last call", err)
	}
}

// mcpCallProject is the project version a call's arguments name: its
// projectID, else the project its namespaceID belongs to; 0 for neither.
func mcpCallProject(args map[string]any) uint64 {
	if id := argUint(args["projectID"]); id > 0 {
		return id
	}
	if id := argUint(args["namespaceID"]); id > 0 && defaultProjectAccess != nil {
		return defaultProjectAccess.namespaceProject(id)
	}
	return 0
}

func argUint(v any) uint64 {
	switch v := v.(type) {
	case string:
		n, _ := strconv.ParseUint(strings.TrimSpace(v), 10, 64)
		return n
	case float64:
		if v > 0 {
			return uint64(v)
		}
	}
	return 0
}

// readsMcpHistory loads the version the caller may read the MCP history of.
func (svc *project) readsMcpHistory(ctx context.Context, projectID uint64) (*types.Project, error) {
	p, err := loadProject(ctx, svc.store, projectID)
	if err != nil {
		return nil, err
	}
	if !svc.ac.CanReadProject(ctx, p) || !ReadsProjectSection(ctx, p.ID, projectMcpHistoryArea) {
		return nil, ProjectErrNotAllowedToRead()
	}
	return p, nil
}

// McpSessions lists the MCP sessions with a call into projectID's chain that
// f keeps, newest first.
func (svc *project) McpSessions(ctx context.Context, projectID uint64, f McpHistoryFilter) ([]*McpSessionSummary, error) {
	p, err := svc.readsMcpHistory(ctx, projectID)
	if err != nil {
		return nil, err
	}

	root := p.RootProjectID()
	f.ProjectIDs = nil
	if f, err = f.searching(ctx, svc.store); err != nil {
		return nil, err
	}
	ids, err := store.McpSessionIDs(ctx, svc.store, f.query(root))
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

	roles := map[uint64][]types.ProjectMemberRole{}
	out := make([]*McpSessionSummary, 0, len(ids))
	for _, sid := range ids {
		ses, ok := byID[sid]
		if !ok {
			continue
		}
		changes, err := svc.mcpChanges(ctx, p, ses.TraceID)
		if err != nil {
			return nil, err
		}
		sum, _ := mcpSummary(ses, bySession[sid], root, len(changes))
		if _, ok := roles[ses.UserID]; !ok {
			roles[ses.UserID] = svc.memberRoles(ctx, root, ses.UserID)
		}
		sum.Roles = roles[ses.UserID]
		out = append(out, sum)
	}
	return out, nil
}

// McpSessionFacets are what projectID's MCP history filters offer.
func (svc *project) McpSessionFacets(ctx context.Context, projectID uint64) (*McpHistoryFacets, error) {
	p, err := svc.readsMcpHistory(ctx, projectID)
	if err != nil {
		return nil, err
	}
	fc, err := store.McpSessionFacets(ctx, svc.store, types.McpSessionQuery{RootProjectID: p.RootProjectID()})
	if err != nil {
		return nil, err
	}
	return &McpHistoryFacets{UserIDs: idStrings(fc.UserIDs), ClientNames: fc.ClientNames}, nil
}

// query is f as the store's query over root's chain, 0 for every session.
func (f McpHistoryFilter) query(root uint64) types.McpSessionQuery {
	limit := f.Limit
	if limit == 0 {
		limit = mcpHistoryPage
	}
	return types.McpSessionQuery{
		RootProjectID:   root,
		ProjectIDs:      f.ProjectIDs,
		UserIDs:         f.UserIDs,
		ClientNames:     f.ClientNames,
		From:            f.From,
		Statuses:        f.Statuses,
		Search:          f.Search,
		SearchUserIDs:   f.searchUserIDs,
		BeforeSessionID: f.BeforeSessionID,
		Limit:           min(limit, mcpHistoryMaxPage),
	}
}

// searching resolves the people f's search names, for its query.
func (f McpHistoryFilter) searching(ctx context.Context, s store.Users) (McpHistoryFilter, error) {
	ids, err := usersNamed(ctx, s, f.Search)
	f.searchUserIDs = ids
	return f, err
}

// usersNamed are the people whose name, email, username or handle holds q,
// suspended and deleted ones included; none for a blank q.
func usersNamed(ctx context.Context, s store.Users, q string) ([]uint64, error) {
	q = strings.TrimSpace(q)
	if q == "" {
		return nil, nil
	}
	set, _, err := store.SearchUsers(ctx, s, types.UserFilter{
		Query:     q,
		Suspended: filter.StateInclusive,
		Deleted:   filter.StateInclusive,
		Paging:    filter.Paging{Limit: usersNamedLimit},
	})
	if err != nil {
		return nil, err
	}
	out := make([]uint64, len(set))
	for i, u := range set {
		out[i] = u.ID
	}
	return out, nil
}

// usersNamedLimit caps the people one search names.
const usersNamedLimit = 500

// McpSessionCount is how many MCP sessions with a call into projectID's chain
// f keeps, its page left out.
func (svc *project) McpSessionCount(ctx context.Context, projectID uint64, f McpHistoryFilter) (uint, error) {
	p, err := svc.readsMcpHistory(ctx, projectID)
	if err != nil {
		return 0, err
	}
	f.ProjectIDs, f.BeforeSessionID = nil, 0
	if f, err = f.searching(ctx, svc.store); err != nil {
		return 0, err
	}
	q := f.query(p.RootProjectID())
	q.Limit = 0
	ids, err := store.McpSessionIDs(ctx, svc.store, q)
	return uint(len(ids)), err
}

// McpSession is one session as projectID's history shows it; not found when
// it made no call into projectID's chain.
func (svc *project) McpSession(ctx context.Context, projectID, sessionID uint64) (*McpSessionDetail, error) {
	p, err := svc.readsMcpHistory(ctx, projectID)
	if err != nil {
		return nil, err
	}
	root := p.RootProjectID()

	ses, err := store.LookupMcpSessionByID(ctx, svc.store, sessionID)
	if err != nil {
		return nil, ProjectErrNotFound()
	}
	calls, _, err := store.SearchMcpToolCalls(ctx, svc.store, types.McpToolCallFilter{SessionID: []uint64{sessionID}})
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(calls, func(c *types.McpToolCall) bool { return c.RootProjectID == root }) {
		return nil, ProjectErrNotFound()
	}

	changes, err := svc.mcpChanges(ctx, p, ses.TraceID)
	if err != nil {
		return nil, err
	}
	sum, shown := mcpSummary(ses, calls, root, len(changes))
	sum.Roles = svc.memberRoles(ctx, root, ses.UserID)

	out := &McpSessionDetail{
		McpSessionSummary: *sum,
		Scopes:            ses.Scopes,
		Transport:         ses.Transport,
		ServerName:        ses.ServerName,
		ServerVersion:     ses.ServerVersion,
		TraceID:           ses.TraceID,
		LogProjectID:      p.ID,
		Calls:             make([]*McpCallView, 0, len(shown)),
		Changes:           changes,
	}
	for _, c := range shown {
		out.Calls = append(out.Calls, &McpCallView{
			CallID: c.ID, At: c.CreatedAt, Tool: c.Tool, Outcome: c.Outcome, ErrorCode: c.ErrorCode,
			Args: c.Args, Result: c.Result, Section: c.Sections, DurationMs: c.DurationMs,
		})
		if c.Outcome == types.McpCallWrite && c.ProjectID != 0 && c.RootProjectID == root {
			out.LogProjectID = c.ProjectID
		}
	}
	out.AuthClient = authClientName(ctx, svc.store, ses.AuthClientID)
	return out, nil
}

// mcpSummary sums up a session from its calls as the chain root sees them:
// the calls into it and those naming no project are shown, the rest only
// counted; root 0 shows every call. It returns the shown calls in the order
// they were made.
func mcpSummary(ses *types.McpSession, calls types.McpToolCallSet, root uint64, changes int) (*McpSessionSummary, types.McpToolCallSet) {
	slices.SortFunc(calls, func(a, b *types.McpToolCall) int { return a.CreatedAt.Compare(b.CreatedAt) })

	out := &McpSessionSummary{
		SessionID:     ses.ID,
		UserID:        ses.UserID,
		Roles:         []types.ProjectMemberRole{},
		ClientName:    ses.ClientName,
		ClientVersion: ses.ClientVersion,
		Tools:         []string{},
		Sections:      []string{},
		ChangeCount:   changes,
		StartedAt:     ses.CreatedAt,
		EndedAt:       ses.LastCallAt,
	}

	shown := make(types.McpToolCallSet, 0, len(calls))
	kinds := map[string]bool{}
	for _, c := range calls {
		if root != 0 && c.RootProjectID != 0 && c.RootProjectID != root {
			out.OtherCallCount++
			continue
		}
		shown = append(shown, c)
		kinds[c.Outcome] = true
		out.CallCount++
		if c.Outcome == types.McpCallWrite {
			out.WriteCount++
		}
		if !slices.Contains(out.Tools, c.Tool) {
			out.Tools = append(out.Tools, c.Tool)
		}
		if c.Sections != "" && !slices.Contains(out.Sections, c.Sections) {
			out.Sections = append(out.Sections, c.Sections)
		}
	}
	if len(shown) > 0 {
		out.StartedAt = shown[0].CreatedAt
		last := shown[len(shown)-1]
		out.EndedAt = last.CreatedAt.Add(time.Duration(last.DurationMs) * time.Millisecond)
	}

	switch {
	case kinds[types.McpCallWrite]:
		out.Status = types.McpSessionApplied
	case kinds[types.McpCallDenied]:
		out.Status = types.McpSessionDenied
	case kinds[types.McpCallFailed]:
		out.Status = types.McpSessionFailed
	default:
		out.Status = types.McpSessionReadOnly
	}
	return out, shown
}

// mcpChanges are the event-log entries of a session's trace in p's chain, as
// the caller's event log shows them, newest first.
func (svc *project) mcpChanges(ctx context.Context, p *types.Project, traceID string) ([]*ProjectEventLogEntry, error) {
	out := []*ProjectEventLogEntry{}
	if traceID == "" {
		return out, nil
	}
	set, _, err := svc.actionlog.Find(ctx, actionlog.Filter{
		TraceID:       traceID,
		RootProjectID: p.RootProjectID(),
		Limit:         mcpChangesScan,
	})
	if err != nil {
		return nil, err
	}
	for _, a := range set {
		area, ok := eventPasses(ctx, p.ID, eventKind(a.Resource), a.Action, ProjectEventLogFilter{})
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
	}
	return out, nil
}

// memberRoles are the project roles userID holds in the chain.
func (svc *project) memberRoles(ctx context.Context, root, userID uint64) []types.ProjectMemberRole {
	out := []types.ProjectMemberRole{}
	set, _, err := store.SearchProjectMembers(ctx, svc.store, types.ProjectMemberFilter{ProjectID: root, UserID: userID})
	if err != nil {
		return out
	}
	for _, m := range set {
		if !slices.Contains(out, m.Role) {
			out = append(out, m.Role)
		}
	}
	return out
}
