package service

import (
	"context"
	"strconv"
	"testing"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/api/cred_registry"
	"github.com/crusttech/human/server/store/adapters/api/drivers/google"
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

// TL;DR: each Google connector's check probes its own API, and a switched-off
// API fails the probe with Google's own message.
func TestConfiguredConnectionCheckProbesGoogleAPIs(t *testing.T) {
	const disabled = `{"error": {"code": 403, "message": "Google Tasks API has not been used in project 214125442889 before or it is disabled. Enable it by visiting https://console.developers.google.com/apis/api/tasks.googleapis.com/overview?project=214125442889 then retry.", "status": "PERMISSION_DENIED", "details": [{"@type": "type.googleapis.com/google.rpc.ErrorInfo", "reason": "SERVICE_DISABLED", "domain": "googleapis.com"}]}}`

	cases := []struct {
		handle, url string
		ok          int
	}{
		{"gmail-v1", "https://gmail.googleapis.com/gmail/v1/users/me/profile", 200},
		{"google-calendar-individual-v3", "https://www.googleapis.com/calendar/v3/calendars/primary", 200},
		{"google-drive-individual-v3", "https://www.googleapis.com/drive/v3/about?fields=user", 200},
		{"google-sheets-v4", "https://sheets.googleapis.com/v4/spreadsheets/human-check-probe", 404},
		{"google-tasks-individual-v1", "https://tasks.googleapis.com/tasks/v1/users/@me/lists?maxResults=1", 200},
	}

	for _, c := range cases {
		t.Run(c.handle, func(t *testing.T) {
			conn := loadCatalogConnector(t, c.handle)
			require.NotNil(t, conn.Service.Probe, "%s has no check probe", c.handle)

			reg, err := cred_registry.New(nil, zap.NewNop())
			require.NoError(t, err)
			require.NoError(t, reg.Store(cred_registry.NewBearerCredential(9001, "test-token"), nil))
			cred_registry.SetDefault(reg)
			t.Cleanup(func() { _ = reg.Close(); cred_registry.SetDefault(nil) })

			g := newFakeGoogle(t).
				reply(c.ok, `{"error": {"code": 404, "message": "Requested entity was not found."}}`).
				reply(403, disabled)
			svc := &configuredConnection{}
			runner := google.NewWrapper(conn.Service.BaseURL.Value, 9001)

			up := svc.checkProbe(context.Background(), runner, conn.Service.Probe)
			require.True(t, up.OK, up.Message)

			off := svc.checkProbe(context.Background(), runner, conn.Service.Probe)
			require.False(t, off.OK)
			require.Equal(t, "probe returned HTTP 403, expected "+strconv.Itoa(c.ok)+": Google Tasks API has not been used in project 214125442889 before or it is disabled. Enable it by visiting https://console.developers.google.com/apis/api/tasks.googleapis.com/overview?project=214125442889 then retry.", off.Message)

			sent := g.sent()
			require.Len(t, sent, 2)
			require.Equal(t, "GET", sent[0].Method)
			require.Equal(t, c.url, sent[0].URL)
		})
	}
}

// TL;DR: a failed probe says what the provider said, whatever shape its error
// body takes.
func TestProviderMessage(t *testing.T) {
	for body, want := range map[string]string{
		`{"error": {"message": "API disabled"}}`:                     "API disabled",
		`{"error": "invalid_grant", "error_description": "Expired"}`: "Expired",
		`{"error": "invalid_grant"}`:                                 "invalid_grant",
		`{"message": "Not found"}`:                                   "Not found",
		`{"items": []}`:                                              "",
		`<html>Not found</html>`:                                     "",
		``:                                                           "",
	} {
		require.Equal(t, want, providerMessage([]byte(body)), body)
	}
}
