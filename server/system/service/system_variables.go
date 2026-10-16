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
	systemDefaultName    = "Human"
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
		Logo:         htpl.URL(brandAssetURL(s, "main")),
		Icon:         htpl.URL(brandAssetURL(s, "icon")),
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

// brandAssetURL is the absolute URL of the light theme's logo ("main") or
// icon ("icon"). The built-in images are linked as PNG, which mail clients
// render where they do not render SVG.
func brandAssetURL(s *types.AppSettings, kind string) string {
	var value string
	if s != nil {
		value = s.UI.MainLogo
		if kind == "icon" {
			value = s.UI.IconLogo
		}
	}
	value = strings.TrimSpace(value)

	switch {
	case value == "" || value == "/assets/logo.svg" || value == "/assets/icon.svg":
		return options.FullURL("assets", kind2file(kind)+".png")

	case strings.HasPrefix(value, "attachment:"):
		id := strings.TrimPrefix(value, "attachment:")
		return options.FullURL(apiBaseURL(), "system/attachment/settings", id, "original", "ui."+kind+"-logo")

	case strings.HasPrefix(value, "/"):
		return options.FullURL(value)
	}

	return value
}

func kind2file(kind string) string {
	if kind == "icon" {
		return "icon"
	}
	return "logo"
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
