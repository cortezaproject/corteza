package service

import (
	"context"
	"strconv"
	"testing"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type sessionReadAC struct{ manageable map[uint64]bool }

func (sessionReadAC) CanSearchSessions(context.Context) bool { return false }
func (a sessionReadAC) CanManageSessionsOnWorkflow(_ context.Context, wf *types.Workflow) bool {
	return a.manageable[wf.ID]
}

// TL;DR: who manages a workflow's sessions reads its runs without session search.
// Example: a builder tested their audit workflow and system_project_workflow_executions
// refused it with "not allowed to search or list sessions".
func TestSessionReadByWorkflowManagers(t *testing.T) {
	ctx := context.Background()
	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	mine := &types.Workflow{ID: 9201, Handle: "mine_wf", CreatedAt: *now()}
	theirs := &types.Workflow{ID: 9202, Handle: "theirs_wf", CreatedAt: *now()}
	require.NoError(t, store.CreateAutomationWorkflow(ctx, s, mine, theirs))
	run := &types.Session{ID: 9203, WorkflowID: mine.ID, CreatedAt: *now()}
	other := &types.Session{ID: 9204, WorkflowID: theirs.ID, CreatedAt: *now()}
	require.NoError(t, store.CreateAutomationSession(ctx, s, run, other))

	svc := &session{store: s, ac: sessionReadAC{manageable: map[uint64]bool{mine.ID: true}}}
	ids := func(ww ...*types.Workflow) []string {
		out := []string{}
		for _, w := range ww {
			out = append(out, strconv.FormatUint(w.ID, 10))
		}
		return out
	}

	got, _, err := svc.Search(ctx, types.SessionFilter{WorkflowID: ids(mine)})
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, run.ID, got[0].ID)

	_, _, err = svc.Search(ctx, types.SessionFilter{WorkflowID: ids(mine, theirs)})
	require.Error(t, err, "a workflow they do not manage closes the search")
	_, _, err = svc.Search(ctx, types.SessionFilter{})
	require.Error(t, err, "a search naming no workflow still needs session search")

	res, err := svc.LookupByID(ctx, run.ID)
	require.NoError(t, err)
	require.Equal(t, run.ID, res.ID)
	_, err = svc.LookupByID(ctx, other.ID)
	require.Error(t, err)
}
