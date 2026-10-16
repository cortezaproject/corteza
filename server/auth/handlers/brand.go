package handlers

import (
	"fmt"
	"html/template"
	"math"
	"strconv"
	"strings"

	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

// brandLogos returns the URLs of the logo and the icon the auth pages show in
// a theme, following the webapp's theming settings. A dark slot left empty
// takes the light image.
func brandLogos(s *types.AppSettings, theme string) (logo, icon string) {
	if s == nil {
		s = &types.AppSettings{}
	}

	ui := s.WithDefaults().UI
	logo, logoKey := ui.MainLogo, "ui.main-logo"
	icon, iconKey := ui.IconLogo, "ui.icon-logo"

	if theme == "dark" {
		if v := strings.TrimSpace(ui.MainLogoDark); v != "" {
			logo, logoKey = v, "ui.main-logo-dark"
		}
		if v := strings.TrimSpace(ui.IconLogoDark); v != "" {
			icon, iconKey = v, "ui.icon-logo-dark"
		}
	}

	return brandAssetURL(logo, logoKey), brandAssetURL(icon, iconKey)
}

// brandAssetURL turns a logo setting into a URL: an uploaded image is served
// by the settings attachment endpoint, a path is served under the base path.
func brandAssetURL(value, key string) string {
	value = strings.TrimSpace(value)
	base := strings.TrimSuffix(BasePath, "/")

	switch {
	case strings.HasPrefix(value, "attachment:"):
		api := options.CleanBase(BasePath, ApiBasePath)
		return strings.TrimSuffix(api, "/") + "/system/attachment/settings/" + strings.TrimPrefix(value, "attachment:") + "/original/" + key

	case strings.HasPrefix(value, "/"):
		return base + value
	}

	return value
}

// brandStyle sets the auth pages' primary colour, its hover shade and the text
// on it from the theme's primary colour; empty leaves the stylesheet's. The
// dark theme takes the light one's where it sets none.
func brandStyle(s *types.AppSettings, theme string) template.CSS {
	hex := service.ThemePrimary(s, theme)
	if hex == "" && theme == "dark" {
		hex = service.ThemePrimary(s, "light")
	}

	r, g, b, ok := parseHex(hex)
	if !ok {
		return ""
	}

	// The hover shade darkens on the light theme and lightens on the dark one
	mix, toward := 0.08, 0.0
	if theme == "dark" {
		mix, toward = 0.15, 255
	}
	shade := func(c float64) int { return int(math.Round(c + (toward-c)*mix)) }

	contrast := "#fafafa"
	if 0.2126*r+0.7152*g+0.0722*b > 160 {
		contrast = "#18181b"
	}

	return template.CSS(fmt.Sprintf(
		"--auth-primary: #%02x%02x%02x; --auth-primary-hover: #%02x%02x%02x; --auth-primary-contrast: %s;",
		int(r), int(g), int(b), shade(r), shade(g), shade(b), contrast,
	))
}

// parseHex reads #rgb, #rgba, #rrggbb and #rrggbbaa, ignoring the alpha.
func parseHex(hex string) (r, g, b float64, ok bool) {
	h := strings.TrimPrefix(hex, "#")
	if len(h) == 3 || len(h) == 4 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	if len(h) != 6 && len(h) != 8 {
		return 0, 0, 0, false
	}

	v, err := strconv.ParseUint(h[:6], 16, 32)
	if err != nil {
		return 0, 0, 0, false
	}

	return float64(v >> 16 & 0xff), float64(v >> 8 & 0xff), float64(v & 0xff), true
}
