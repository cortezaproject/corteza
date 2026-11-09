package service

import (
	"context"
	"testing"
	"time"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/projectaccess"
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
		_, listErr := svc.McpSessions(ctx, rev.ID, 0, 0)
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
