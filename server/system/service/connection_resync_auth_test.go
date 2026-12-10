package service

import (
	"encoding/json"
	"testing"

	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// installedBefore is the catalog connector as an instance installed it before
// the catalog changed param's placeholder: on the single auth and on every
// auth option that has it, the placeholder loses its label and is optional.
func installedBefore(t *testing.T, handle, param string) *types.Connection {
	t.Helper()

	fresh := loadCatalogConnector(t, handle)
	raw, err := json.Marshal(fresh)
	require.NoError(t, err)
	old := &types.Connection{}
	require.NoError(t, json.Unmarshal(raw, old))

	stale := func(a *types.ConnectionAuth) {
		tpl, ok := a.Params[param]
		if !ok {
			return
		}
		for i := range tpl.Placeholders {
			tpl.Placeholders[i].Label = ""
			tpl.Placeholders[i].Required = false
			tpl.Placeholders[i].Description = "Leave empty if not using DWD."
		}
		a.Params[param] = tpl
	}
	stale(&old.Service.Auth)
	for i := range old.Service.AuthOptions {
		stale(&old.Service.AuthOptions[i])
	}
	return old
}

func derivedParam(c *types.Connection, name string) (types.ConnectionDerivedParam, bool) {
	DeriveConnectionParams(c)
	for _, p := range c.DerivedParams {
		if p.Name == name {
			return p, true
		}
	}
	return types.ConnectionDerivedParam{}, false
}

// TL;DR: an Update gives an installed connector's sign-in field the label,
// description and required flag the catalog has for it.
func TestCatalogRefreshUpdatesAStoredSignInField(t *testing.T) {
	fresh := loadCatalogConnector(t, "gmail-v1")
	conn := installedBefore(t, "gmail-v1", "subject")

	before, ok := derivedParam(conn, "subject")
	require.True(t, ok)
	require.Equal(t, "Subject", before.Label)
	require.False(t, before.Required)

	require.NotEmpty(t, catalogChanges(conn, fresh), "the update is offered")
	require.True(t, applyCatalogRefresh(conn, fresh))

	after, ok := derivedParam(conn, "subject")
	require.True(t, ok)
	want, _ := derivedParam(fresh, "subject")
	require.Equal(t, want, after)
	require.Equal(t, "Impersonated User", after.Label)
	require.True(t, after.Required)

	require.Empty(t, catalogChanges(conn, fresh), "nothing is left to update")
}

// TL;DR: a connector whose auth options are the catalog's but whose single
// auth still holds an old field is offered an Update, and the Update fixes it.
func TestCatalogChangesSeeAStaleSingleAuth(t *testing.T) {
	fresh := loadCatalogConnector(t, "gmail-v1")
	conn := installedBefore(t, "gmail-v1", "subject")
	conn.Service.AuthOptions = fresh.Service.AuthOptions

	require.NotEmpty(t, catalogChanges(conn, fresh), "the update is offered")
	require.True(t, applyCatalogRefresh(conn, fresh))

	after, _ := derivedParam(conn, "subject")
	require.Equal(t, "Impersonated User", after.Label)
	require.True(t, after.Required)
}

// TL;DR: an Update leaves a connector's single sign-in as the catalog has it,
// whatever the stored one held.
func TestCatalogRefreshReplacesTheSingleSignIn(t *testing.T) {
	token := func(value, header string) types.ConnectionAuth {
		return types.ConnectionAuth{Method: "api_token", Params: map[string]types.ConnectionTemplate{
			"apiToken": {Value: value, HeaderName: header},
		}}
	}
	catalog := &types.Connection{Service: types.ConnectionService{Auth: token("{{apiToken}}", "Authorization")}}

	cases := []struct {
		name   string
		stored types.ConnectionAuth
		change string
	}{
		{"a value stored empty", token("", ""), "changed"},
		{"no sign-in stored", types.ConnectionAuth{}, "added"},
		{"a value edited by hand", token("Bearer {{apiToken}}", "X-Custom"), "changed"},
		{"a field the catalog dropped", types.ConnectionAuth{Method: "api_token", Params: map[string]types.ConnectionTemplate{
			"apiToken": {Value: "{{apiToken}}", HeaderName: "Authorization"},
			"account":  {Value: "{{account}}"},
		}}, "changed"},
		{"another method", types.ConnectionAuth{Method: "basic", Params: map[string]types.ConnectionTemplate{
			"username": {Value: "{{username}}"},
		}}, "changed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			conn := &types.Connection{Service: types.ConnectionService{Auth: tc.stored}}

			require.Equal(t, []types.ConnectionUpdateChange{{Change: tc.change, Part: "signIn"}}, catalogChanges(conn, catalog))
			require.True(t, applyCatalogRefresh(conn, catalog))
			require.Equal(t, catalog.Service.Auth, conn.Service.Auth)
			require.False(t, applyCatalogRefresh(conn, catalog), "a second update changes nothing")
		})
	}
}
