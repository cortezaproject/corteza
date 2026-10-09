package service

import (
	"context"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/label"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service/appstore"
	"github.com/crusttech/human/server/system/types"
)

// oneEntryAppstore is an app store holding one connector.
type oneEntryAppstore struct{ entry appstore.Connection }

func (f oneEntryAppstore) ListPage(_ context.Context, page, _ int) ([]appstore.ConnectionSummary, error) {
	if page > 1 {
		return nil, nil
	}
	return []appstore.ConnectionSummary{{ID: f.entry.ID, Handle: f.entry.Handle, Short: f.entry.Meta.Short}}, nil
}
func (f oneEntryAppstore) GetConnection(context.Context, string) (*appstore.Connection, error) {
	e := f.entry
	return &e, nil
}
func (oneEntryAppstore) GetOAuthApp(context.Context, string) (*appstore.OAuthApp, error) {
	return nil, nil
}
func (oneEntryAppstore) ListOAuthApps(context.Context) ([]appstore.OAuthApp, error) { return nil, nil }

// systemOnlyConnectionAccess lets only the system user change connectors.
type systemOnlyConnectionAccess struct{}

func isSystemUser(ctx context.Context) bool {
	return a.GetIdentityFromContext(ctx).Identity() == a.ServiceUser().Identity()
}
func (systemOnlyConnectionAccess) CanSearchConnections(context.Context) bool { return true }
func (systemOnlyConnectionAccess) CanCreateConnection(ctx context.Context) bool {
	return isSystemUser(ctx)
}
func (systemOnlyConnectionAccess) CanReadConnection(context.Context, *types.Connection) bool {
	return true
}
func (systemOnlyConnectionAccess) CanUpdateConnection(ctx context.Context, _ *types.Connection) bool {
	return isSystemUser(ctx)
}
func (systemOnlyConnectionAccess) CanDeleteConnection(ctx context.Context, _ *types.Connection) bool {
	return isSystemUser(ctx)
}

// TL;DR: a project member who may not install connectors still installs the
// one their project picks, and an uninstalled one comes back as itself.
func TestConnection_InstallForProject(t *testing.T) {
	ctx, s := newScenarioTestStore(t)

	bypass := &types.Role{ID: nextID(), Handle: a.BypassRoleHandle}
	a.SetSystemUsers(types.UserSet{{ID: nextID(), Handle: a.ServiceUserHandle}}, types.RoleSet{bypass})

	catalogID := "cat-notion-" + strconv.FormatUint(nextID(), 10)
	svc := (&connection{
		store: s,
		ac:    systemOnlyConnectionAccess{},
		services: &connectionServices{
			logger:         zap.NewNop(),
			catalogUpdates: map[uint64]bool{},
		},
	}).WithCatalog(oneEntryAppstore{entry: appstore.Connection{
		ID: catalogID, Handle: catalogID, Meta: appstore.Meta{Short: "Notion"},
		Service: map[string]any{"baseURL": map[string]any{"value": "https://api.notion.example"}, "auth": map[string]any{"method": "apiKey"}},
	}})

	member := asUser(nextID())
	projectID := nextID()

	listed, err := svc.catalogConnectors(member)
	require.NoError(t, err)
	require.Len(t, listed, 1)
	require.Equal(t, catalogIDToSyntheticID(catalogID), listed[0].ID)

	c, err := svc.installForProject(member, catalogID, projectID)
	require.NoError(t, err, "installed as the system user")
	require.Equal(t, "active", c.Status)

	stored, err := store.LookupConnectionByID(ctx, s, c.ID)
	require.NoError(t, err)
	require.NoError(t, label.Load(ctx, s, stored))
	require.Equal(t, strconv.FormatUint(projectID, 10), stored.Labels[connectorInstalledByProjectLabel].Val)

	stored.DeletedAt = now()
	require.NoError(t, store.UpdateConnection(ctx, s, stored))

	again, err := svc.installForProject(member, catalogID, nextID())
	require.NoError(t, err)
	require.Equal(t, c.ID, again.ID, "an uninstalled connector comes back as the same one")
	require.Nil(t, again.DeletedAt)
}
