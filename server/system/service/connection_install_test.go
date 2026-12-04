package service

import (
	"context"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/filter"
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

// creatorConnectionAccess lets only the listed people change connectors.
type creatorConnectionAccess struct{ creators map[uint64]bool }

func (c creatorConnectionAccess) creates(ctx context.Context) bool {
	return c.creators[a.GetIdentityFromContext(ctx).Identity()]
}
func (creatorConnectionAccess) CanSearchConnections(context.Context) bool { return true }
func (c creatorConnectionAccess) CanCreateConnection(ctx context.Context) bool {
	return c.creates(ctx)
}
func (creatorConnectionAccess) CanReadConnection(context.Context, *types.Connection) bool {
	return true
}
func (c creatorConnectionAccess) CanUpdateConnection(ctx context.Context, _ *types.Connection) bool {
	return c.creates(ctx)
}
func (c creatorConnectionAccess) CanDeleteConnection(ctx context.Context, _ *types.Connection) bool {
	return c.creates(ctx)
}

// TL;DR: installing the connector a project picks takes the person's own
// right to create connectors; without it nothing is installed, and an
// uninstalled one comes back as itself.
func TestConnection_InstallForProject(t *testing.T) {
	ctx, s := newScenarioTestStore(t)

	memberID, adminID := nextID(), nextID()
	catalogID := "cat-notion-" + strconv.FormatUint(nextID(), 10)
	svc := (&connection{
		store: s,
		ac:    creatorConnectionAccess{creators: map[uint64]bool{adminID: true}},
		services: &connectionServices{
			logger:         zap.NewNop(),
			catalogUpdates: map[uint64][]types.ConnectionUpdateChange{},
		},
	}).WithCatalog(oneEntryAppstore{entry: appstore.Connection{
		ID: catalogID, Handle: catalogID, Meta: appstore.Meta{Short: "Notion"},
		Service: map[string]any{"baseURL": map[string]any{"value": "https://api.notion.example"}, "auth": map[string]any{"method": "apiKey"}},
	}})

	member, admin := asUser(memberID), asUser(adminID)
	projectID := nextID()

	listed, err := svc.catalogConnectors(member)
	require.NoError(t, err)
	require.Len(t, listed, 1)
	require.Equal(t, catalogIDToSyntheticID(catalogID), listed[0].ID)

	require.False(t, svc.mayInstall(member))
	require.True(t, svc.mayInstall(admin))

	_, err = svc.installForProject(member, catalogID, projectID)
	require.Equal(t, "notAllowedToCreate", errType(err), "a member who may not create connectors installs nothing")
	none, _, err := store.SearchConnections(ctx, s, types.ConnectionFilter{Handle: catalogID, Deleted: filter.StateInclusive})
	require.NoError(t, err)
	require.Empty(t, none)

	c, err := svc.installForProject(admin, catalogID, projectID)
	require.NoError(t, err)
	require.Equal(t, "active", c.Status)
	require.Equal(t, adminID, c.CreatedBy, "installed as the person")

	stored, err := store.LookupConnectionByID(ctx, s, c.ID)
	require.NoError(t, err)
	require.NoError(t, label.Load(ctx, s, stored))
	require.Equal(t, strconv.FormatUint(projectID, 10), stored.Labels[connectorInstalledByProjectLabel].Val)

	stored.DeletedAt = now()
	require.NoError(t, store.UpdateConnection(ctx, s, stored))

	_, err = svc.installForProject(member, catalogID, nextID())
	require.Equal(t, "notAllowedToCreate", errType(err), "nor brings an uninstalled one back")

	again, err := svc.installForProject(admin, catalogID, nextID())
	require.NoError(t, err)
	require.Equal(t, c.ID, again.ID, "an uninstalled connector comes back as the same one")
	require.Nil(t, again.DeletedAt)
}
