package envoy

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/commands"
	systemTypes "github.com/crusttech/human/server/system/types"
)

// connectorHere puts a connector and a configured connection of it outside
// any project on this instance, under new IDs each time
func connectorHere(ctx context.Context, t *testing.T, connector, connection bool) (c *systemTypes.Connection, cc *systemTypes.ConfiguredConnection) {
	t.Helper()
	require.NoError(t, store.TruncateConnections(ctx, defaultStore))
	require.NoError(t, store.TruncateConfiguredConnections(ctx, defaultStore))
	now := time.Now()
	c = &systemTypes.Connection{ID: id.Next(), Handle: "warehouse-api", Status: "active", CreatedAt: now}
	if connector {
		require.NoError(t, store.CreateConnection(ctx, defaultStore, c))
	}
	cc = &systemTypes.ConfiguredConnection{ID: id.Next(), ConnectionID: c.ID, Name: "Warehouse", Status: "installed", CreatedAt: now}
	if connection {
		require.NoError(t, store.CreateConfiguredConnection(ctx, defaultStore, cc))
	}
	return
}

// A TAQ that runs a connector operation names the connector by handle and the
// configured connection by name, lists both as what the target must have,
// finds them there under their own IDs, and is refused by name without them
func TestTAQConnectorRefsRoundTrip(t *testing.T) {
	ctx := context.Background()
	req := require.New(t)
	cleanup(t)
	c, cc := connectorHere(ctx, t, true, true)

	ccID := strconv.FormatUint(cc.ID, 10)
	req.NoError(store.CreateAutomationNgAutomation(ctx, defaultStore, &automationTypes.NgAutomation{
		ID: id.Next(), Handle: "sync_stock", Enabled: true, CreatedAt: time.Now(),
		Meta: &automationTypes.NgAutomationMeta{Short: "Sync stock"},
		Steps: automationTypes.NgAutomationStepSet{
			{ID: id.Next(), Handle: "list", Kind: "function", Ref: "conn_" + strconv.FormatUint(c.ID, 10) + "_list", Arguments: []*automationTypes.Expr{
				{Target: "configurationID", Type: "ID", Value: ccID},
			}},
		},
	}))

	part, file := selectionExport(ctx, t, commands.ExportRequest{Select: []commands.ExportSelection{commands.ParseExportSelection("taq", "sync_stock")}})
	req.Equal([]string{"configured-connection Warehouse", "connection warehouse-api"}, items(part.Requires))
	req.Empty(part.Unportable)
	req.Contains(file, "conn_warehouse-api_list", "the connector is named by handle")
	req.Contains(file, "Warehouse", "the configured connection is named by name")
	req.NotContains(file, strconv.FormatUint(c.ID, 10))
	req.NotContains(file, ccID)

	t.Run("the target finds both under its own IDs", func(t *testing.T) {
		cleanup(t)
		c2, cc2 := connectorHere(ctx, t, true, true)
		require.NoError(t, promoCLIImport(ctx, t, file, commands.ImportOptions{}))
		got := taqOne(ctx, t, "sync_stock")
		require.Equal(t, "conn_"+strconv.FormatUint(c2.ID, 10)+"_list", got.Steps[0].Ref)
		require.Equal(t, strconv.FormatUint(cc2.ID, 10), argString(taqArg(got.Steps[0], "configurationID").Value))
	})

	t.Run("a target without the configured connection refuses it by name", func(t *testing.T) {
		cleanup(t)
		connectorHere(ctx, t, true, false)
		err := promoCLIImport(ctx, t, file, commands.ImportOptions{})
		require.ErrorContains(t, err, `TAQ "sync_stock"`)
		require.ErrorContains(t, err, "Warehouse")
		_, err = store.LookupAutomationNgAutomationByProjectIDHandle(ctx, defaultStore, 0, "sync_stock")
		require.ErrorIs(t, err, store.ErrNotFound, "nothing was written")
	})

	t.Run("a target without the connector refuses it by handle", func(t *testing.T) {
		cleanup(t)
		connectorHere(ctx, t, false, true)
		err := promoCLIImport(ctx, t, file, commands.ImportOptions{})
		require.ErrorContains(t, err, `TAQ "sync_stock"`)
		require.ErrorContains(t, err, "warehouse-api")
	})
}
