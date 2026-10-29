package types

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// Every signed-in user reads the current settings: they say whether people
// sign in with a password and which second factors are offered and enforced,
// and leave the mail server, mail sender and TOTP issuer out.
func Test_settingsSignInPolicyIsReadable(t *testing.T) {
	var s AppSettings
	s.Auth.Internal.Enabled = true
	s.Auth.MultiFactor.TOTP.Enabled, s.Auth.MultiFactor.TOTP.Enforced = true, true
	s.Auth.MultiFactor.TOTP.Issuer = "Acme"
	s.Auth.MultiFactor.EmailOTP.Enabled, s.Auth.MultiFactor.EmailOTP.Expires = true, 60
	s.Auth.Mail.FromAddress = "noreply@acme.test"

	raw, err := json.Marshal(s)
	require.NoError(t, err)
	var out struct {
		Auth map[string]json.RawMessage `json:"auth"`
	}
	require.NoError(t, json.Unmarshal(raw, &out))

	require.JSONEq(t, `{"emailOTP":{"enabled":true,"enforced":false},"totp":{"enabled":true,"enforced":true}}`, string(out.Auth["multiFactor"]))
	require.Contains(t, string(out.Auth["internal"]), `"enabled":true`)
	require.NotContains(t, string(raw), "Acme")
	require.NotContains(t, string(raw), "noreply@acme.test")
	require.NotContains(t, string(raw), "smtp")
}
