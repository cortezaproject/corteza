package agentic

import (
	"context"
	"errors"
	"testing"

	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func settingsTools(t *testing.T) *callRegistrar {
	t.Helper()
	reg := &callRegistrar{handlers: map[string]server.ToolHandlerFunc{}, tools: map[string]mcp.Tool{}}
	SignupHandler(reg)
	EmailServerHandler(reg)
	return reg
}

// withSettings stands in for the settings service: what is in effect, what a
// read is refused with, and what was written.
func withSettings(t *testing.T, cs *sysTypes.AppSettings, refuse error) *sysTypes.SettingValueSet {
	t.Helper()
	written := &sysTypes.SettingValueSet{}
	origRead, origWrite, origCur := readSettings, writeSettings, currentSettings
	t.Cleanup(func() { readSettings, writeSettings, currentSettings = origRead, origWrite, origCur })
	readSettings = func(context.Context, string) (sysTypes.SettingValueSet, error) { return nil, refuse }
	writeSettings = func(_ context.Context, vv sysTypes.SettingValueSet) error {
		if refuse != nil {
			return refuse
		}
		*written = append(*written, vv...)
		return nil
	}
	currentSettings = func() *sysTypes.AppSettings { return cs }
	return written
}

func TestSignupLookup(t *testing.T) {
	cs := &sysTypes.AppSettings{}
	cs.Auth.Internal.Enabled = true
	cs.Auth.Internal.Signup.Enabled = true
	cs.Auth.Internal.Signup.EmailConfirmationRequired = true
	cs.Auth.External.Enabled = true
	cs.Auth.External.Providers = sysTypes.ExternalAuthProviderSet{
		{Handle: "google", Label: "Google", Enabled: true, Secret: "s3cret"},
		{Handle: "github", Enabled: false},
	}
	withSettings(t, cs, nil)
	reg := settingsTools(t)

	out, err := reg.call(t, "system_signup_lookup", map[string]any{})
	require.NoError(t, err)
	assert.Equal(t, true, out["signupOpen"])
	assert.Equal(t, true, out["emailConfirmationRequired"])
	assert.Equal(t, []any{"Google"}, out["externalSignIn"], "only the providers switched on")
	assert.Contains(t, out["url"], "/admin/system/settings")

	cs.Auth.Internal.Enabled = false
	out, err = reg.call(t, "system_signup_lookup", map[string]any{})
	require.NoError(t, err)
	assert.Equal(t, false, out["signupOpen"], "no password sign-in, no self sign-up")
}

func TestSignupLookupRefusedWithoutSettingsRead(t *testing.T) {
	withSettings(t, &sysTypes.AppSettings{}, errors.New("not allowed to read settings"))
	_, err := settingsTools(t).call(t, "system_signup_lookup", map[string]any{})
	assert.ErrorContains(t, err, "not allowed")
}

func TestSignupUpdate(t *testing.T) {
	written := withSettings(t, &sysTypes.AppSettings{}, nil)
	reg := settingsTools(t)

	_, err := reg.call(t, "system_signup_update", map[string]any{"signupOpen": false})
	require.NoError(t, err)
	require.Len(t, *written, 2)
	assert.Equal(t, signupOpenSetting, (*written)[0].Name)
	assert.False(t, (*written)[0].Bool())
	assert.Equal(t, signupDecidedSetting, (*written)[1].Name, "either answer settles the setup step")
	assert.True(t, (*written)[1].Bool())

	*written = nil
	_, err = reg.call(t, "system_signup_update", map[string]any{"emailConfirmationRequired": true})
	require.NoError(t, err)
	require.Len(t, *written, 1, "a field not sent keeps its value")
	assert.Equal(t, signupConfirmSetting, (*written)[0].Name)

	_, err = reg.call(t, "system_signup_update", map[string]any{})
	assert.Error(t, err, "nothing to change")
}

func TestSignupUpdateRefusedWithoutSettingsManage(t *testing.T) {
	withSettings(t, &sysTypes.AppSettings{}, errors.New("not allowed to manage settings"))
	_, err := settingsTools(t).call(t, "system_signup_update", map[string]any{"signupOpen": true})
	assert.ErrorContains(t, err, "not allowed")
}

// The mail server is shown without its password, and no tool sets one.
func TestEmailServerLookupNeverShowsThePassword(t *testing.T) {
	cs := &sysTypes.AppSettings{}
	cs.SMTP.Servers = []sysTypes.SmtpServers{{Host: "smtp.example.com", Port: 587, User: "mailer", Pass: "hunter2-secret", From: "noreply@example.com"}}
	withSettings(t, cs, nil)
	reg := settingsTools(t)

	h := reg.handlers["system_email_server_lookup"]
	res, err := h(context.Background(), mcp.CallToolRequest{})
	require.NoError(t, err)
	text := res.Content[0].(mcp.TextContent).Text
	assert.NotContains(t, text, "hunter2-secret")

	out, err := reg.call(t, "system_email_server_lookup", map[string]any{})
	require.NoError(t, err)
	assert.Equal(t, true, out["configured"])
	server := out["servers"].([]any)[0].(map[string]any)
	assert.Equal(t, "smtp.example.com", server["host"])
	assert.Equal(t, true, server["passwordSet"])
	assert.NotContains(t, server, "pass")
	assert.Contains(t, out["url"], "/admin/system/email")

	for name := range reg.tools {
		assert.NotContains(t, name, "email_server_update", "no tool writes a mail server")
	}

	cs.SMTP.Servers = nil
	out, err = reg.call(t, "system_email_server_lookup", map[string]any{})
	require.NoError(t, err)
	assert.Equal(t, false, out["configured"])
}
