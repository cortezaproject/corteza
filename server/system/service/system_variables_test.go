package service

import (
	"os"
	"reflect"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/system/types"
)

func themed(primary string) *types.AppSettings {
	s := &types.AppSettings{}
	s.UI.Studio.Themes = append(s.UI.Studio.Themes,
		struct{ types.Theme }{types.Theme{ID: "dark", Values: `{"primary":"#000000"}`}},
		struct{ types.Theme }{types.Theme{ID: "light", Values: `{"primary":"` + primary + `"}`}},
	)
	return s
}

// TL;DR: the logo and icon resolve to absolute URLs a mail client can load,
// the built-in ones as PNG.
func TestSystemVariables_Branding(t *testing.T) {
	t.Setenv("DOMAIN", "h.test")

	s := &types.AppSettings{}
	require.Equal(t, "http://h.test/assets/logo.png", brandAssetURL(s, "main"))
	require.Equal(t, "http://h.test/assets/icon.png", brandAssetURL(s, "icon"))
	require.Equal(t, "http://h.test/assets/logo.png", brandAssetURL(nil, "main"))

	s.UI.MainLogo = "/assets/logo.svg"
	require.Equal(t, "http://h.test/assets/logo.png", brandAssetURL(s, "main"))

	s.UI.MainLogo = "attachment:42"
	require.Regexp(t, `^http://h\.test/(api/)?system/attachment/settings/42/original/ui\.main-logo$`, brandAssetURL(s, "main"))

	s.UI.IconLogo = "/custom/icon.png"
	require.Equal(t, "http://h.test/custom/icon.png", brandAssetURL(s, "icon"))

	s.UI.MainLogo = "https://cdn.example.com/logo.png"
	require.Equal(t, "https://cdn.example.com/logo.png", brandAssetURL(s, "main"))
}

// TL;DR: the primary colour is the light theme's, and anything that is not a
// hex colour falls back to the built-in one.
func TestSystemVariables_PrimaryColor(t *testing.T) {
	require.Equal(t, "#2563EB", primaryColor(themed("#2563EB")))
	require.Equal(t, systemDefaultPrimary, primaryColor(themed("red;background:url(x)")))
	require.Equal(t, systemDefaultPrimary, primaryColor(&types.AppSettings{}))
	require.Equal(t, systemDefaultPrimary, primaryColor(nil))
}

// TL;DR: .System always carries the current settings; the older flat names
// are filled only where the caller left them out.
func TestSystemVariables_Inject(t *testing.T) {
	s := themed("#0F766E")
	s.Auth.Mail.FromName = "Acme"
	s.SMTP.Servers = append(s.SMTP.Servers, types.SmtpServers{From: "smtp@acme.test"})

	vars := withSystemVariables(map[string]interface{}{"System": "spoofed", "SignatureName": "Mine"}, s)
	sv := vars["System"].(SystemVariables)
	require.Equal(t, "Acme", sv.Name)
	require.Equal(t, "smtp@acme.test", sv.Email, "the SMTP sender stands in for an unset auth sender")
	require.EqualValues(t, "#0F766E", sv.PrimaryColor)
	require.Equal(t, "Mine", vars["SignatureName"])
	require.Equal(t, "smtp@acme.test", vars["SignatureEmail"])
	require.NotNil(t, withSystemVariables(nil, nil)["System"])
}

// TL;DR: the template editor lists exactly the fields .System carries.
func TestSystemVariables_EditorListMatches(t *testing.T) {
	raw, err := os.ReadFile("../../../client/web/unify/src/sections/admin/components/Template/previewVariables.js")
	require.NoError(t, err)

	m := regexp.MustCompile(`SYSTEM_VARIABLES = \[([^\]]*)\]`).FindSubmatch(raw)
	require.NotNil(t, m, "previewVariables.js declares SYSTEM_VARIABLES")

	var listed []string
	for _, q := range regexp.MustCompile(`'(\w+)'`).FindAllSubmatch(m[1], -1) {
		listed = append(listed, string(q[1]))
	}

	var fields []string
	st := reflect.TypeOf(SystemVariables{})
	for i := 0; i < st.NumField(); i++ {
		fields = append(fields, st.Field(i).Name)
	}

	require.ElementsMatch(t, fields, listed)
}
