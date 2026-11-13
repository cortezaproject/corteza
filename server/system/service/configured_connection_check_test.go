package service

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/api/cred_registry"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// TL;DR: when a Google connection's credential cannot be loaded, Check names
// why — not the "credential not found" the token fetch says afterwards.
func TestConfiguredConnectionCheckNamesAMissingKey(t *testing.T) {
	ctx, s := newScenarioTestStore(t)

	reg, err := cred_registry.New(s, zap.NewNop())
	require.NoError(t, err)
	cred_registry.SetDefault(reg)
	t.Cleanup(func() { _ = reg.Close(); cred_registry.SetDefault(nil) })

	conn := &types.Connection{ID: nextID(), Handle: "sheets-check", Status: "active", Source: "catalog", CreatedAt: *now()}
	conn.Service.BaseURL = types.ConnectionTemplate{Value: "https://sheets.googleapis.com"}
	require.NoError(t, store.CreateConnection(ctx, s, conn))

	projectID := nextID()
	cc := &types.ConfiguredConnection{ID: nextID(), ProjectID: projectID, ConnectionID: conn.ID, Name: "sheets", CreatedAt: *now()}
	require.NoError(t, store.CreateConfiguredConnection(ctx, s, cc))

	svc := &configuredConnection{store: s, ac: builderConnectionAccess{builds: map[uint64]bool{projectID: true}}}
	res, err := svc.onCheck(context.Background(), nil, cc.ID)
	require.NoError(t, err)
	require.False(t, res.Auth.OK)
	require.Contains(t, res.Auth.Message, "no service account key")
}
