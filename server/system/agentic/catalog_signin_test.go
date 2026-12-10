package agentic

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// catalogSnapshots are the app store's connectors as the operation harness
// keeps them.
func catalogSnapshots(t *testing.T) map[string]sysTypes.Connection {
	t.Helper()

	files, err := filepath.Glob(filepath.Join("..", "service", "testdata", "connectors", "*.json"))
	require.NoError(t, err)
	require.NotEmpty(t, files)

	out := make(map[string]sysTypes.Connection, len(files))
	for _, f := range files {
		raw, err := os.ReadFile(f)
		require.NoError(t, err)
		var c sysTypes.Connection
		require.NoError(t, json.Unmarshal(raw, &c), f)
		out[c.Handle] = c
	}
	return out
}

// TL;DR: a catalog connector signed in with its provider lacks nothing; a
// value only another sign-in uses belongs to that sign-in, not to the whole
// connection.
func TestCatalogConnectorSignedInLacksNothing(t *testing.T) {
	for handle, c := range catalogSnapshots(t) {
		for _, opt := range c.Service.AuthOptions {
			if opt.Method != authMethodOAuthCode {
				continue
			}
			cc := &sysTypes.ConfiguredConnection{Name: handle, Status: "draft", Connection: c,
				Config: sysTypes.ConfiguredConnectionConfig{AuthMethod: authMethodOAuthCode, CredentialID: 7}}
			assert.Empty(t, progressOf(cc).missing(), handle)
		}
	}
}

// TL;DR: a Calendar connection on a service account lacks its key and the
// user it acts as until both are entered.
func TestCatalogCalendarServiceAccountLacksKeyAndSubject(t *testing.T) {
	c, ok := catalogSnapshots(t)["google-calendar-individual-v3"]
	require.True(t, ok)

	cc := &sysTypes.ConfiguredConnection{Name: "Team calendar", Status: "draft", Connection: c,
		Config: sysTypes.ConfiguredConnectionConfig{AuthMethod: "oauth2_client_credentials"}}
	assert.Equal(t, []string{"serviceAccountJSON", "subject"}, progressOf(cc).missing())

	cc.Config.Params = []sysTypes.ConfiguredConnectionParam{
		{Scope: []string{"service", "auth"}, Name: "serviceAccountJSON", Value: "{}"},
		{Scope: []string{"service", "auth"}, Name: "subject", Value: "ana@acme.example"},
	}
	assert.Empty(t, progressOf(cc).missing())
}
