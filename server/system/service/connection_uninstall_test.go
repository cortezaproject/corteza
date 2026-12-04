package service

import (
	"strings"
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
		services: &connectionServices{logger: zap.NewNop(), catalogUpdates: map[uint64][]types.ConnectionUpdateChange{}},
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

// A draft version permitting the connector blocks the uninstall as well as
// the live one, and a project is named once however many of its versions
// permit it.
func TestConnection_UninstallRefusedWhileADraftVersionPermitsIt(t *testing.T) {
	ctx, s := newScenarioTestStore(t)

	svc := &connection{
		store:    s,
		services: &connectionServices{logger: zap.NewNop(), catalogUpdates: map[uint64][]types.ConnectionUpdateChange{}},
	}

	c := &types.Connection{ID: nextID(), Handle: "airtable", CreatedAt: *now()}
	require.NoError(t, store.CreateConnection(ctx, s, c))

	live := &types.Project{ID: nextID(), Handle: "intake", Status: types.ProjectStatusActive, Meta: types.ProjectMeta{Short: "Patient intake"}, CreatedAt: *now()}
	require.NoError(t, store.CreateProject(ctx, s, live))
	draft := &types.Project{ID: nextID(), Handle: "intake-v2", ProjectID: live.ID, ParentRevisionID: live.ID, Status: types.ProjectStatusDraft, Meta: types.ProjectMeta{Short: "Patient intake"}, CreatedAt: *now()}
	draft.Config.ResourceManagement.Connections = []*types.ProjectPermittedConnection{permitFor(c)}
	require.NoError(t, store.CreateProject(ctx, s, draft))

	err := svc.beforeDelete(ctx, c)
	require.ErrorContains(t, err, "Patient intake")

	live.Config.ResourceManagement.Connections = []*types.ProjectPermittedConnection{permitFor(c)}
	require.NoError(t, store.UpdateProject(ctx, s, live))
	err = svc.beforeDelete(ctx, c)
	require.Error(t, err)
	require.Equal(t, 1, strings.Count(err.Error(), "Patient intake"), "a project is named once: %s", err)
}
