package service

import (
	"context"
	"testing"
	"time"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/projectaccess"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// historyReadAC answers only the project read the MCP history asks for.
type historyReadAC struct {
	projectAccessController
	reads bool
}

func (c historyReadAC) CanReadProject(context.Context, *types.Project) bool { return c.reads }

// TestProjectMcpHistory_NeedsTheSectionsRead — a project's MCP sessions are
// listed only to who reads the project version and, as a member, its MCP
// History section.
func TestProjectMcpHistory_NeedsTheSectionsRead(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	rev, _ := seedGovernanceRevision(t, s)

	reader, outsider, noSection := nextID(), nextID(), nextID()
	projectaccess.SetLookup(func(uint64) projectaccess.Access {
		return projectaccess.Access{
			Members:        []uint64{reader, noSection},
			SectionReaders: map[string][]uint64{"setup.history": {reader}},
		}
	})
	t.Cleanup(func() { projectaccess.SetLookup(nil) })

	as := func(id uint64) context.Context {
		return a.SetIdentityToContext(context.Background(), a.Authenticated(id))
	}
	reads := func(svc *project, ctx context.Context) bool {
		_, listErr := svc.McpSessions(ctx, rev.ID, McpHistoryFilter{})
		_, oneErr := svc.McpSession(ctx, rev.ID, nextID())
		if listErr != nil {
			require.ErrorIs(t, oneErr, ProjectErrNotAllowedToRead(), "a session is refused like the list")
		}
		return listErr == nil
	}

	readsProject := &project{store: s, ac: historyReadAC{reads: true}}
	require.True(t, reads(readsProject, as(reader)), "a member reading the section")
	require.True(t, reads(readsProject, as(outsider)), "a non-member whose permissions read the project")
	require.False(t, reads(readsProject, as(noSection)), "a member without the section")
	require.False(t, reads(&project{store: s, ac: historyReadAC{}}, as(outsider)), "no read on the project")
}

// A session sums up to what one project sees of it: a write applies it,
// otherwise a refusal denies it, otherwise a failure fails it.
func TestMcpSummary_Status(t *testing.T) {
	root, other := nextID(), nextID()
	call := func(root uint64, outcome string) *types.McpToolCall {
		return &types.McpToolCall{ID: nextID(), RootProjectID: root, Outcome: outcome, Tool: "t_" + outcome}
	}
	status := func(calls ...*types.McpToolCall) string {
		sum, _ := mcpSummary(&types.McpSession{}, calls, root, 0)
		return sum.Status
	}

	require.Equal(t, types.McpSessionReadOnly, status(call(root, types.McpCallRead), call(0, types.McpCallRead)))
	require.Equal(t, types.McpSessionApplied, status(call(root, types.McpCallDenied), call(root, types.McpCallWrite)))
	require.Equal(t, types.McpSessionDenied, status(call(root, types.McpCallFailed), call(root, types.McpCallDenied)))
	require.Equal(t, types.McpSessionFailed, status(call(root, types.McpCallRead), call(root, types.McpCallFailed)))
	require.Equal(t, types.McpSessionReadOnly, status(call(root, types.McpCallRead), call(other, types.McpCallWrite)),
		"a write into another project does not apply this one's session")
}

// eventLogAC answers only the event-log read the organisation's MCP history asks for.
type eventLogAC struct{ reads bool }

func (c eventLogAC) CanReadActionLog(context.Context) bool { return c.reads }

// TestMcpHistory_NeedsTheEventLogRead — the organisation's MCP history opens
// only to who reads the event log.
func TestMcpHistory_NeedsTheEventLogRead(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := a.SetIdentityToContext(context.Background(), a.Authenticated(nextID()))

	refused := &mcpHistory{store: s, ac: eventLogAC{}}
	_, err := refused.Sessions(ctx, McpHistoryFilter{})
	require.Error(t, err, "the list")
	_, err = refused.Facets(ctx)
	require.Error(t, err, "the filters")
	_, err = refused.Session(ctx, nextID())
	require.Error(t, err, "one session")
	_, err = refused.TraceSessions(ctx, []string{"t"})
	require.Error(t, err, "the sessions of traces")

	reader := &mcpHistory{store: s, ac: eventLogAC{reads: true}}
	_, err = reader.Sessions(ctx, McpHistoryFilter{})
	require.NoError(t, err)
	_, err = reader.Facets(ctx)
	require.NoError(t, err)
}

// TestMcpRecorder_ForgetsIdleSessions — the recorder lets go of a session no
// call used for an hour, and a later call carries on in the same session row.
func TestMcpRecorder_ForgetsIdleSessions(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	now := time.Now()
	r := McpRecorder(s, nil)
	r.now = func() time.Time { return now }
	ident := a.Authenticated(nextID())
	call := func(transport string) mcpkit.RecordedCall {
		return mcpkit.RecordedCall{Session: mcpkit.RecordedSession{ID: transport}, Started: now}
	}

	first, err := r.session(ctx, call("t-1"), ident)
	require.NoError(t, err)
	again, err := r.session(ctx, call("t-1"), ident)
	require.NoError(t, err)
	require.Equal(t, first.ID, again.ID)
	require.Len(t, r.sessions, 1)

	now = now.Add(2 * time.Hour)
	_, err = r.session(ctx, call("t-2"), ident)
	require.NoError(t, err)
	require.Len(t, r.sessions, 1, "the idle session is let go")

	later, err := r.session(ctx, call("t-1"), ident)
	require.NoError(t, err)
	require.Equal(t, first.ID, later.ID, "a later call finds the same session row")
}

// TestProjectEventLog_NamesTheMcpSession — an event an MCP session made names
// that session, for a caller who reads the project's MCP history only.
func TestProjectEventLog_NamesTheMcpSession(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	rev, _ := seedGovernanceRevision(t, s)
	ses := &types.McpSession{ID: nextID(), TransportSession: "t", UserID: nextID(), ClientName: "Claude Code", TraceID: "trace-mcp", CreatedAt: time.Now(), LastCallAt: time.Now()}
	require.NoError(t, store.CreateMcpSession(context.Background(), s, ses))

	reader, noSection := nextID(), nextID()
	projectaccess.SetLookup(func(uint64) projectaccess.Access {
		return projectaccess.Access{
			Members:        []uint64{reader, noSection},
			SectionReaders: map[string][]uint64{"setup.history": {reader}},
		}
	})
	t.Cleanup(func() { projectaccess.SetLookup(nil) })

	tag := func(id uint64) []*ProjectEventLogEntry {
		entries := []*ProjectEventLogEntry{{traceID: "trace-mcp"}, {traceID: "trace-ui"}, {}}
		ctx := a.SetIdentityToContext(context.Background(), a.Authenticated(id))
		require.NoError(t, (&project{store: s}).tagMcpSessions(ctx, rev, entries))
		return entries
	}

	got := tag(reader)
	require.NotNil(t, got[0].McpSession)
	require.Equal(t, ses.ID, got[0].McpSession.SessionID)
	require.Equal(t, "Claude Code", got[0].McpSession.ClientName)
	require.Nil(t, got[1].McpSession, "a trace no MCP session holds")
	require.Nil(t, got[2].McpSession, "an untraced event")

	require.Nil(t, tag(noSection)[0].McpSession, "a member without the MCP History section")
}
