package service

import (
	"encoding/json"
	htpl "html/template"
	"regexp"
	"strings"
	"sync"

	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/pkg/weburl"
	"github.com/crusttech/human/server/system/types"
)

type (
	// SystemVariables is what every rendered template reads as .System: the
	// instance's name and links and the light theme's branding, as currently
	// configured.
	SystemVariables struct {
		// Sender name of system emails
		Name string
		// Sender address of system emails
		Email string
		// Link to the webapp
		URL string
		// Absolute URLs of the light theme's logo and icon
		Logo htpl.URL
		Icon htpl.URL
		// The light theme's primary colour
		PrimaryColor htpl.CSS
	}
)

const (
	systemDefaultPrimary = "#E56B5B"
	systemDefaultName    = "@Human"
)

var (
	hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{3,8}$`)

	// apiBaseURL is the API's path prefix, read from the environment once
	apiBaseURL = sync.OnceValue(func() string { return options.HttpServer().ApiBaseUrl })
)

// withSystemVariables sets .System on a template's variables, replacing any
// given, and the older flat names the general email header and footer read
// where the caller has not set them.
func withSystemVariables(vars map[string]interface{}, s *types.AppSettings) map[string]interface{} {
	if vars == nil {
		vars = make(map[string]interface{})
	}

	sv := systemVariablesOf(s)
	vars["System"] = sv

	for k, v := range map[string]interface{}{
		"Logo":           sv.Logo,
		"BaseURL":        sv.URL,
		"SignatureName":  sv.Name,
		"SignatureEmail": sv.Email,
	} {
		if _, ok := vars[k]; !ok {
			vars[k] = v
		}
	}

	return vars
}

func systemVariablesOf(s *types.AppSettings) SystemVariables {
	sv := SystemVariables{
		Name:         systemDefaultName,
		URL:          weburl.Base(),
		Logo:         htpl.URL(BrandAssetURL(s, "main")),
		Icon:         htpl.URL(BrandAssetURL(s, "icon")),
		PrimaryColor: htpl.CSS(primaryColor(s)),
	}

	if s == nil {
		return sv
	}

	sv.Name = firstNonEmpty(s.Auth.Mail.FromName, systemDefaultName)
	sv.Email = s.Auth.Mail.FromAddress
	if sv.Email == "" && len(s.SMTP.Servers) > 0 {
		sv.Email = s.SMTP.Servers[0].From
	}

	return sv
}

// BrandAssetURL is the absolute URL of the theme's logo ("main"), its logo
// for dark backgrounds ("main-dark") or its icon ("icon"). The built-in logo
// and icon are linked as PNG, which mail clients render where they do not
// render SVG; the built-in dark logo is SVG, for browsers. A dark logo left
// unset is the light one, as in the webapp.
func BrandAssetURL(s *types.AppSettings, kind string) string {
	var value, key string
	if s != nil {
		switch kind {
		case "icon":
			value, key = s.UI.IconLogo, "ui.icon-logo"
		case "main-dark":
			value, key = s.UI.MainLogoDark, "ui.main-logo-dark"
			if strings.TrimSpace(value) == "" {
				value, key = s.UI.MainLogo, "ui.main-logo"
			}
		default:
			value, key = s.UI.MainLogo, "ui.main-logo"
		}
	}
	value = strings.TrimSpace(value)

	switch {
	case kind == "main-dark" && (value == "" || value == "/assets/logo.svg" || value == "/assets/logo-dark.svg"):
		return options.FullURL("assets", "logo-dark.svg")

	case value == "" || value == "/assets/logo.svg" || value == "/assets/icon.svg":
		if kind == "icon" {
			return options.FullURL("assets", "icon.png")
		}
		return options.FullURL("assets", "logo.png")

	case strings.HasPrefix(value, "attachment:"):
		id := strings.TrimPrefix(value, "attachment:")
		return options.FullURL(apiBaseURL(), "system/attachment/settings", id, "original", key)

	case strings.HasPrefix(value, "/"):
		return options.FullURL(value)
	}

	return value
}

// primaryColor is the light theme's primary colour.
func primaryColor(s *types.AppSettings) string {
	return firstNonEmpty(ThemePrimary(s, "light"), systemDefaultPrimary)
}

// ThemePrimary is the primary colour a theme ("light", "dark") sets, as a hex
// code; empty where the theme sets none or something that is not a colour.
func ThemePrimary(s *types.AppSettings, theme string) string {
	if s == nil {
		return ""
	}

	for _, t := range s.UI.Studio.Themes {
		if t.ID != theme {
			continue
		}

		var vv map[string]interface{}
		if json.Unmarshal([]byte(t.Values), &vv) != nil {
			return ""
		}
		if c, _ := vv["primary"].(string); hexColor.MatchString(c) {
			return c
		}
	}

	return ""
}
