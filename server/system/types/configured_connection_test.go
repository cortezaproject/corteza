package types

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func credentialProbe() ConfiguredConnection {
	return ConfiguredConnection{
		Connection: Connection{
			Service: ConnectionService{
				Auth: ConnectionAuth{Method: "apikey", Params: map[string]ConnectionTemplate{
					"header": {Value: "Bearer {{ apikey }}"},
				}},
				AuthOptions: []ConnectionAuth{{Method: "google_service_account", Params: map[string]ConnectionTemplate{
					"key": {Value: "{{serviceAccountJSON}}"},
				}}},
				Params: []ConnectionPlaceholder{
					{Name: "region", Type: "string"},
					{Name: "webhookSecret", Type: "Password"},
				},
			},
		},
		Config: ConfiguredConnectionConfig{Params: []ConfiguredConnectionParam{
			{Name: "apikey", Value: "sk-live-1"},
			{Name: "serviceAccountJSON", Value: `{"private_key":"k"}`},
			{Name: "webhookSecret", Value: "whs"},
			{Name: "region", Value: "eu"},
			{Name: "apikey2", Value: ""},
		}},
	}
}

func TestConfiguredConnectionCredentialParams(t *testing.T) {
	assert.Equal(t, map[string]bool{
		"apikey":             true,
		"serviceAccountJSON": true,
		"webhookSecret":      true,
	}, credentialProbe().CredentialParams())
}

// Credentials are write-only: a read leaves their values out and names them.
func TestConfiguredConnectionWithCredentialsMasked(t *testing.T) {
	cc := credentialProbe()
	masked, names := cc.WithCredentialsMasked()

	assert.ElementsMatch(t, []string{"apikey", "serviceAccountJSON", "webhookSecret"}, names)

	raw, _ := json.Marshal(masked)
	for _, secret := range []string{"sk-live-1", "private_key", "whs"} {
		assert.NotContains(t, string(raw), secret)
	}
	assert.Contains(t, string(raw), `"eu"`)

	// The original is not edited under its caller.
	assert.Equal(t, "sk-live-1", cc.Config.Params[0].Value)
}

// A credential sent back blank or left out keeps its stored value; one retyped
// replaces it.
func TestConfiguredConnectionKeepUnsentCredentials(t *testing.T) {
	stored := credentialProbe().Config.Params

	upd := credentialProbe()
	upd.Config.Params = []ConfiguredConnectionParam{
		{Name: "apikey", Value: ""},
		{Name: "serviceAccountJSON", Value: "new"},
		{Name: "region", Value: ""},
	}
	upd.KeepUnsentCredentials(stored)

	assert.Equal(t, []ConfiguredConnectionParam{
		{Name: "apikey", Value: "sk-live-1"},
		{Name: "serviceAccountJSON", Value: "new"},
		{Name: "region", Value: ""},
		{Name: "webhookSecret", Value: "whs"},
	}, upd.Config.Params)
}

// The action log keeps a connection's diff and old state without credentials.
func TestConfiguredConnectionDiffStateMasksCredentials(t *testing.T) {
	raw, _ := json.Marshal(credentialProbe().DiffState())
	assert.NotContains(t, string(raw), "sk-live-1")
	assert.NotContains(t, string(raw), "private_key")
	assert.Contains(t, string(raw), maskedCredential)
}
