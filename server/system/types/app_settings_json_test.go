package types

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// Every signed-in user reads the current settings: they say whether people
// sign in with a password, may sign up and reset it, sign in through SAML,
// and which second factors are offered and enforced, and leave the mail
// sender, TOTP issuer and SAML keys out.
func Test_settingsSignInPolicyIsReadable(t *testing.T) {
	var s AppSettings
	s.Auth.Internal.Enabled = true
	s.Auth.MultiFactor.TOTP.Enabled, s.Auth.MultiFactor.TOTP.Enforced = true, true
	s.Auth.MultiFactor.TOTP.Issuer = "Acme"
	s.Auth.MultiFactor.EmailOTP.Enabled, s.Auth.MultiFactor.EmailOTP.Expires = true, 60
	s.Auth.Mail.FromAddress = "noreply@acme.test"
	s.Auth.Internal.Signup.Enabled, s.Auth.Internal.Signup.EmailConfirmationRequired = true, true
	s.Auth.Internal.PasswordReset.Enabled = true
	s.Auth.Internal.SplitCredentialsCheck = true
	s.Auth.External.Saml.Enabled, s.Auth.External.Saml.Name = true, "Acme IdP"
	s.Auth.External.Saml.Cert, s.Auth.External.Saml.Key = "CERT-PEM", "KEY-PEM"

	raw, err := json.Marshal(s)
	require.NoError(t, err)
	var out struct {
		Auth map[string]json.RawMessage `json:"auth"`
	}
	require.NoError(t, json.Unmarshal(raw, &out))

	require.JSONEq(t, `{"emailOTP":{"enabled":true,"enforced":false,"expires":60},"totp":{"enabled":true,"enforced":true}}`, string(out.Auth["multiFactor"]))

	var internal struct {
		Enabled               bool `json:"enabled"`
		SplitCredentialsCheck bool `json:"splitCredentialsCheck"`
		Signup                struct {
			Enabled                   bool `json:"enabled"`
			EmailConfirmationRequired bool `json:"emailConfirmationRequired"`
		} `json:"signup"`
		PasswordReset struct {
			Enabled bool `json:"enabled"`
		} `json:"passwordReset"`
	}
	require.NoError(t, json.Unmarshal(out.Auth["internal"], &internal))
	require.True(t, internal.Enabled && internal.SplitCredentialsCheck)
	require.True(t, internal.Signup.Enabled && internal.Signup.EmailConfirmationRequired)
	require.True(t, internal.PasswordReset.Enabled)

	var external struct {
		Saml json.RawMessage `json:"saml"`
	}
	require.NoError(t, json.Unmarshal(out.Auth["external"], &external))
	require.JSONEq(t, `{"enabled":true,"name":"Acme IdP"}`, string(external.Saml))
	require.NotContains(t, string(raw), "PEM")
	require.NotContains(t, string(raw), `"Acme"`)
	require.NotContains(t, string(raw), "noreply@acme.test")
	require.NotContains(t, string(raw), "smtp")
}

// What the organisation declares of its encryption is kept under
// encryption.* and read by every signed-in user.
func Test_settingsEncryptionDeclarations(t *testing.T) {
	var s AppSettings
	vv := SettingValueSet{
		MakeSettingValue("encryption.backups", "Nightly, AES-256, kept 35 days"),
		MakeSettingValue("encryption.key-rotation", "Every 90 days"),
		MakeSettingValue("encryption.hsts", "max-age 31536000"),
	}
	require.NoError(t, DecodeKV(vv.KV(), &s))

	raw, err := json.Marshal(s)
	require.NoError(t, err)
	var out struct {
		Encryption map[string]string `json:"encryption"`
	}
	require.NoError(t, json.Unmarshal(raw, &out))
	require.Equal(t, "Nightly, AES-256, kept 35 days", out.Encryption["backups"])
	require.Equal(t, "Every 90 days", out.Encryption["keyRotation"])
	require.Equal(t, "max-age 31536000", out.Encryption["hsts"])
}
