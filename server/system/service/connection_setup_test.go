package service

import (
	"strconv"
	"testing"

	"github.com/crusttech/human/server/system/service/appstore"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/crusttech/human/server/store"
)

// TL;DR: the app store's setup steps land on the connector, and one installed
// before they existed is flagged for an update and takes them on resync.
func TestCatalogSetupReachesTheConnector(t *testing.T) {
	entry := &appstore.Connection{
		ID: "planetcrust:sheets", Handle: "sheets", Meta: appstore.Meta{Short: "Sheets"},
		Setup: &appstore.Setup{Credentials: "1. Create a service account", Webhooks: "1. Verify the domain"},
	}

	fresh := catalogConnectionToLocal(entry)
	require.NotNil(t, fresh.Meta.Setup)
	require.Equal(t, "1. Create a service account", fresh.Meta.Setup.Credentials)
	require.Equal(t, "1. Verify the domain", fresh.Meta.Setup.Webhooks)

	installed := &types.Connection{Handle: "sheets"}
	require.True(t, catalogDiffers(installed, fresh), "setup steps the connector lacks are an update")
	require.True(t, applyCatalogRefresh(installed, fresh))
	require.Equal(t, fresh.Meta.Setup, installed.Meta.Setup)
	require.False(t, catalogDiffers(installed, fresh))

	require.Nil(t, catalogConnectionToLocal(&appstore.Connection{ID: "x", Handle: "x"}).Meta.Setup)
	require.Nil(t, catalogSetup(&appstore.Setup{}), "an empty setup is no setup")
}

// TL;DR: a connector read by its ID counts its connections, as one in a
// search does.
func TestConnectionFindByIDCountsItsConnections(t *testing.T) {
	ctx, s := newScenarioTestStore(t)

	svc := &connection{
		store: s,
		ac:    systemOnlyConnectionAccess{},
		services: &connectionServices{
			logger:         zap.NewNop(),
			catalogUpdates: map[uint64]bool{},
		},
	}

	c := &types.Connection{ID: nextID(), Handle: "counted-" + strconv.FormatUint(nextID(), 10), Source: "local", CreatedAt: *now()}
	require.NoError(t, store.CreateConnection(ctx, s, c))
	for _, name := range []string{"one", "two"} {
		require.NoError(t, store.CreateConfiguredConnection(ctx, s, &types.ConfiguredConnection{
			ID: nextID(), ConnectionID: c.ID, Name: name, Status: "draft", CreatedAt: *now(),
		}))
	}

	found, err := svc.FindByID(ctx, c.ID)
	require.NoError(t, err)
	require.Equal(t, 2, found.InstalledCount)
}
