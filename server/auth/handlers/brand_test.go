package handlers

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/system/types"
)

// TL;DR: the auth pages show the theme's logo and icon, the dark ones on the
// dark theme where set, and the built-in images otherwise.
func Test_brandLogos(t *testing.T) {
	prevBase, prevAPI := BasePath, ApiBasePath
	t.Cleanup(func() { BasePath, ApiBasePath = prevBase, prevAPI })
	BasePath, ApiBasePath = "/", "/api"

	logo, icon := brandLogos(nil, "light")
	require.Equal(t, "/assets/logo.svg", logo)
	require.Equal(t, "/assets/icon.svg", icon)

	logo, _ = brandLogos(&types.AppSettings{}, "dark")
	require.Equal(t, "/assets/logo-dark.svg", logo, "the built-in dark wordmark")

	s := &types.AppSettings{}
	s.UI.MainLogo = "attachment:42"
	s.UI.IconLogo = "attachment:43"
	s.UI.IconLogoDark = "attachment:44"

	logo, icon = brandLogos(s, "light")
	require.Equal(t, "/api/system/attachment/settings/42/original/ui.main-logo", logo)
	require.Equal(t, "/api/system/attachment/settings/43/original/ui.icon-logo", icon)

	logo, icon = brandLogos(s, "dark")
	require.Equal(t, "/api/system/attachment/settings/42/original/ui.main-logo", logo, "an uploaded logo serves the dark theme until a dark one exists")
	require.Equal(t, "/api/system/attachment/settings/44/original/ui.icon-logo-dark", icon)

	BasePath = "/human/"
	logo, _ = brandLogos(nil, "light")
	require.Equal(t, "/human/assets/logo.svg", logo)
	logo, _ = brandLogos(s, "light")
	require.Equal(t, "/human/api/system/attachment/settings/42/original/ui.main-logo", logo)
}

// TL;DR: the auth pages take the theme's primary colour with a hover shade
// and readable text on it; the dark theme falls back to the light colour.
func Test_brandStyle(t *testing.T) {
	themes := func(light, dark string) *types.AppSettings {
		s := &types.AppSettings{}
		s.UI.Studio.Themes = append(s.UI.Studio.Themes,
			struct{ types.Theme }{types.Theme{ID: "light", Values: `{"primary":"` + light + `"}`}},
			struct{ types.Theme }{types.Theme{ID: "dark", Values: `{"primary":"` + dark + `"}`}},
		)
		return s
	}

	require.Equal(t,
		"--auth-primary: #2563eb; --auth-primary-hover: #225bd8; --auth-primary-contrast: #fafafa;",
		string(brandStyle(themes("#2563EB", ""), "light")))

	require.Equal(t,
		"--auth-primary: #2563eb; --auth-primary-hover: #467aee; --auth-primary-contrast: #fafafa;",
		string(brandStyle(themes("#2563EB", ""), "dark")), "an unset dark primary takes the light one")

	require.Contains(t, string(brandStyle(themes("#2563EB", "#fde047"), "dark")),
		"--auth-primary: #fde047;", "the dark theme's own primary wins")
	require.Contains(t, string(brandStyle(themes("#fde047", ""), "light")),
		"--auth-primary-contrast: #18181b;", "dark text on a light primary")
	require.Contains(t, string(brandStyle(themes("#abc", ""), "light")), "--auth-primary: #aabbcc;")

	require.Empty(t, string(brandStyle(themes("red", ""), "light")), "not a colour leaves the stylesheet's")
	require.Empty(t, string(brandStyle(nil, "light")))
}
