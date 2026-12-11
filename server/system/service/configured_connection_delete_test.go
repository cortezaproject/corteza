package service

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	automationService "github.com/crusttech/human/server/automation/service"
	atypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

// TL;DR: a deleted configured connection runs nothing. Example: a builder
// deletes the "Ops account" Google Tasks connection; a TAQ step still naming
// it fails with an error that names it and sends Google nothing, and the
// step's Configuration choices drop it at once.
func TestConfiguredConnection_DeletedRunsNothing(t *testing.T) {
	ctx, s := newScenarioTestStore(t)

	prevStore := DefaultStore
	DefaultStore = s
	t.Cleanup(func() { DefaultStore = prevStore })

	conn := loadCatalogConnector(t, "google-tasks-individual-v1")
	conn.ID = nextID()
	require.NoError(t, store.CreateConnection(ctx, s, conn))

	// A service account signs in from its own key, so nothing about the
	// credential stops a step that still holds the connection.
	ops := serviceAccountConnection(t, conn, "google_service_account", "robot@acme.iam.gserviceaccount.com", nil)
	ops.ID, ops.Name, ops.CreatedAt = nextID(), "Ops account", *now()
	sales := &types.ConfiguredConnection{ID: nextID(), ConnectionID: conn.ID, Name: "Sales account", Status: "active", Connection: *conn, CreatedAt: *now(),
		Config: types.ConfiguredConnectionConfig{AuthMethod: "oauth2_authorization_code"}}
	require.NoError(t, store.CreateConfiguredConnection(ctx, s, &ops))
	require.NoError(t, store.CreateConfiguredConnection(ctx, s, sales))

	g := newFakeGoogle(t)
	fakeSignIn(t, sales.ID)

	svc := &configuredConnection{
		store:    s,
		ac:       builderConnectionAccess{builds: map[uint64]bool{0: true}},
		services: &configuredConnectionServices{logger: zap.NewNop()},
	}

	lib := automationService.ConstructLibrary()
	prefix := fmt.Sprintf("conn_%d_", conn.ID)
	ref := prefix + "get-task-lists"
	t.Cleanup(func() {
		lib.RemoveFunctions(prefix)
		lib.RemoveTriggers(connectionWebhookResourceType(conn.ID))
	})
	svc.ReRegisterConnection(ctx, conn.ID)

	before, ok := lib.Function(ref)
	require.True(t, ok)
	require.ElementsMatch(t, []string{"Ops account", "Sales account"}, configurationChoices(before))
	require.NotEmpty(t, connectorTriggers(conn.ID))

	// run calls fn as a step does with configured connection ccID, and
	// returns the requests it sent Google.
	run := func(fn atypes.ConstructFunction, ccID uint64) ([]fakeRequest, error) {
		in, err := expr.NewVars(map[string]any{"configurationID": ccID})
		require.NoError(t, err)
		n := len(g.sent())
		_, err = fn.Handler(ctx, in)
		return g.sent()[n:], err
	}

	token := `{"access_token":"sa-token","token_type":"Bearer","expires_in":3600}`
	lists := `{"items":[{"id":"l-1","title":"Inbox"}]}`

	t.Run("runs while it exists", func(t *testing.T) {
		g.reply(200, token).reply(200, lists)
		sent, err := run(before, ops.ID)
		require.NoError(t, err)
		require.Len(t, sent, 2)
	})

	require.NoError(t, svc.DeleteByID(ctx, ops.ID))

	t.Run("a step registered before the delete refuses it and sends nothing", func(t *testing.T) {
		sent, err := run(before, ops.ID)
		require.Error(t, err)
		require.Equal(t, "unavailable", errType(err))
		require.Contains(t, err.Error(), "Ops account")
		require.Empty(t, sent, "nothing reaches the provider")
	})

	t.Run("its sibling still runs", func(t *testing.T) {
		g.reply(200, lists)
		sent, err := run(before, sales.ID)
		require.NoError(t, err)
		require.Len(t, sent, 1)
	})

	t.Run("the step no longer offers it", func(t *testing.T) {
		after, ok := lib.Function(ref)
		require.True(t, ok)
		require.Equal(t, []string{"Sales account"}, configurationChoices(after))

		sent, err := run(after, ops.ID)
		require.Equal(t, "unavailable", errType(err), "a step built after the delete names it by its ID")
		require.Contains(t, err.Error(), strconv.FormatUint(ops.ID, 10))
		require.Empty(t, sent)
	})

	t.Run("the connector's last connection takes its steps with it", func(t *testing.T) {
		require.NoError(t, svc.DeleteByID(ctx, sales.ID))
		_, ok := lib.Function(ref)
		require.False(t, ok)
		require.Empty(t, connectorTriggers(conn.ID))
	})
}

// connectorTriggers are the triggers connector connID has in the construct
// library.
func connectorTriggers(connID uint64) (out []atypes.ConstructTrigger) {
	for _, tr := range automationService.ConstructLibrary().Triggers() {
		if tr.ResourceType == connectionWebhookResourceType(connID) {
			out = append(out, tr)
		}
	}
	return out
}

// configurationChoices are the names a function's Configuration input offers.
func configurationChoices(fn atypes.ConstructFunction) (out []string) {
	for _, seg := range fn.Segments {
		for _, sec := range seg.Sections {
			for _, el := range sec.Elements {
				if el.Input.Argument != "configurationID" {
					continue
				}
				for _, o := range el.Input.Options {
					out = append(out, o.Label)
				}
			}
		}
	}
	return out
}
