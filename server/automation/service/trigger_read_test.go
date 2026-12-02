package service

import (
	"context"
	sysTypes "github.com/crusttech/human/server/system/types"
	"testing"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type triggerReadAC struct{ readable, manageable map[uint64]bool }

func (triggerReadAC) CanSearchTriggers(context.Context) bool { return true }
func (a triggerReadAC) CanReadWorkflow(_ context.Context, wf *types.Workflow) bool {
	return a.readable[wf.ID]
}
func (a triggerReadAC) CanManageTriggersOnWorkflow(_ context.Context, wf *types.Workflow) bool {
	return a.manageable[wf.ID]
}
func (triggerReadAC) CanExecuteWorkflow(context.Context, *types.Workflow) bool { return true }
func (triggerReadAC) CanImpersonateUser(context.Context, *sysTypes.User) bool  { return true }

// A trigger is shown to whoever may read its workflow or manage its triggers:
// being allowed to list triggers does not open every trigger by ID, and the
// list holds only the triggers of such workflows.
func TestTriggerFindByIDNeedsTheWorkflowsRead(t *testing.T) {
	ctx := context.Background()
	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	open := &types.Workflow{ID: 9101, Handle: "open_wf", CreatedAt: *now()}
	closed := &types.Workflow{ID: 9102, Handle: "closed_wf", CreatedAt: *now()}
	require.NoError(t, store.CreateAutomationWorkflow(ctx, s, open, closed))

	onOpen := &types.Trigger{ID: 9103, WorkflowID: open.ID, EventType: "onManual", ResourceType: "system", Enabled: true, CreatedAt: *now()}
	onClosed := &types.Trigger{ID: 9104, WorkflowID: closed.ID, EventType: "onManual", ResourceType: "system", Enabled: true, CreatedAt: *now()}
	require.NoError(t, store.CreateAutomationTrigger(ctx, s, onOpen, onClosed))

	managed := &types.Workflow{ID: 9105, Handle: "managed_wf", CreatedAt: *now()}
	require.NoError(t, store.CreateAutomationWorkflow(ctx, s, managed))
	onManaged := &types.Trigger{ID: 9106, WorkflowID: managed.ID, EventType: "onManual", ResourceType: "system", Enabled: true, CreatedAt: *now()}
	require.NoError(t, store.CreateAutomationTrigger(ctx, s, onManaged))

	svc := &trigger{store: s, ac: triggerReadAC{
		readable:   map[uint64]bool{open.ID: true},
		manageable: map[uint64]bool{managed.ID: true},
	}}

	visible, err := svc.VisibleWorkflowIDs(ctx)
	require.NoError(t, err)
	require.ElementsMatch(t, []uint64{open.ID, managed.ID}, visible)

	got, err := svc.FindByID(ctx, onManaged.ID)
	require.NoError(t, err)
	require.Equal(t, onManaged.ID, got.ID)

	got, err = svc.FindByID(ctx, onOpen.ID)
	require.NoError(t, err)
	require.Equal(t, onOpen.ID, got.ID)

	got, err = svc.FindByID(ctx, onClosed.ID)
	require.Error(t, err)
	require.Nil(t, got)

	listed := func(f types.TriggerFilter) []uint64 {
		set, _, err := svc.Search(ctx, f)
		require.NoError(t, err)
		ids := make([]uint64, 0, len(set))
		for _, t := range set {
			ids = append(ids, t.ID)
		}
		return ids
	}

	require.ElementsMatch(t, []uint64{onOpen.ID, onManaged.ID}, listed(types.TriggerFilter{}))
	require.Empty(t, listed(types.TriggerFilter{WorkflowID: []string{"9102"}}))
	require.ElementsMatch(t, []uint64{onOpen.ID}, listed(types.TriggerFilter{WorkflowID: []string{"9101", "9102"}}))

	svc.ac = triggerReadAC{}
	require.Empty(t, listed(types.TriggerFilter{}))
}
