package service

import (
	"testing"

	"github.com/crusttech/human/server/system/service/appstore"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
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
