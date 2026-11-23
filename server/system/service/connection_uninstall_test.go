package service

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// A connector a project still permits cannot be uninstalled: the refusal
// names the project, and the uninstall goes through once the permit is gone.
func TestConnection_UninstallRefusedWhileAProjectPermitsIt(t *testing.T) {
	ctx, s := newScenarioTestStore(t)

	svc := &connection{
		store:    s,
		services: &connectionServices{logger: zap.NewNop(), catalogUpdates: map[uint64]bool{}},
	}

	c := &types.Connection{ID: nextID(), Handle: "notion", CreatedAt: *now()}
	require.NoError(t, store.CreateConnection(ctx, s, c))

	p := &types.Project{ID: nextID(), Handle: "clinic", Meta: types.ProjectMeta{Short: "Clinic intake"}, CreatedAt: *now()}
	p.Config.ResourceManagement.Connections = []*types.ProjectPermittedConnection{permitFor(c)}
	require.NoError(t, store.CreateProject(ctx, s, p))

	err := svc.beforeDelete(ctx, c)
	require.Error(t, err)
	require.Contains(t, err.Error(), "Clinic intake")

	p.Config.ResourceManagement.Connections = nil
	require.NoError(t, store.UpdateProject(ctx, s, p))
	require.NoError(t, svc.beforeDelete(ctx, c))
}
