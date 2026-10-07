package service

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type triggerReadAC struct{ readable map[uint64]bool }

func (triggerReadAC) CanSearchTriggers(context.Context) bool { return true }
func (a triggerReadAC) CanReadWorkflow(_ context.Context, wf *types.Workflow) bool {
	return a.readable[wf.ID]
}
func (triggerReadAC) CanManageTriggersOnWorkflow(context.Context, *types.Workflow) bool { return true }
func (triggerReadAC) CanExecuteWorkflow(context.Context, *types.Workflow) bool          { return true }

// A trigger is shown to whoever may read its workflow: being allowed to list
// triggers does not open every trigger by ID.
func TestTriggerFindByIDNeedsTheWorkflowsRead(t *testing.T) {
	ctx := context.Background()
	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	open := &types.Workflow{ID: 9101, Handle: "open_wf", CreatedAt: *now()}
	closed := &types.Workflow{ID: 9102, Handle: "closed_wf", CreatedAt: *now()}
	require.NoError(t, store.CreateAutomationWorkflow(ctx, s, open, closed))

	onOpen := &types.Trigger{ID: 9103, WorkflowID: open.ID, EventType: "onManual", ResourceType: "system", CreatedAt: *now()}
	onClosed := &types.Trigger{ID: 9104, WorkflowID: closed.ID, EventType: "onManual", ResourceType: "system", CreatedAt: *now()}
	require.NoError(t, store.CreateAutomationTrigger(ctx, s, onOpen, onClosed))

	svc := &trigger{store: s, ac: triggerReadAC{readable: map[uint64]bool{open.ID: true}}}

	got, err := svc.FindByID(ctx, onOpen.ID)
	require.NoError(t, err)
	require.Equal(t, onOpen.ID, got.ID)

	got, err = svc.FindByID(ctx, onClosed.ID)
	require.Error(t, err)
	require.Nil(t, got)
}
