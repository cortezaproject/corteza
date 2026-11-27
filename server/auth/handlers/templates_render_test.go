package handlers

import (
	"bytes"
	"html/template"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/Masterminds/sprig"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

const (
	authTemplates = "../assets/templates"
	authLocale    = "../../../locale/en/human-server/auth"
)

func parseAuthTemplates(t *testing.T) *template.Template {
	tpl, err := template.New("").
		Funcs(sprig.FuncMap()).
		Funcs(template.FuncMap{
			"version":       func() string { return "test" },
			"buildtime":     func() string { return "test" },
			"links":         GetLinks,
			"initials":      Initials,
			"browserName":   BrowserName,
			"browserSystem": BrowserSystem,
			"language":      func() string { return "en" },
			"tr":            func(key string, pp ...interface{}) template.HTML { return template.HTML(key) },
		}).
		ParseGlob(authTemplates + "/*.html.tpl")
	require.NoError(t, err)

	return tpl
}

// TL;DR: every sign-in page renders in every scenario scenarios.yaml lists
// for it, as a whole HTML document in the light palette, and every page has a
// scenario.
func Test_authTemplatesRenderEveryScenario(t *testing.T) {
	tpl := parseAuthTemplates(t)

	templates, err := getScenes("../assets")
	require.NoError(t, err)

	covered := map[string]bool{}
	for _, dt := range templates {
		require.NotEmpty(t, dt.Scenes, dt.Template)
		covered[dt.Template+".html.tpl"] = true

		for _, scene := range dt.Scenes {
			var out bytes.Buffer
			name := dt.Template + " / " + scene.Name

			require.NoError(t, tpl.ExecuteTemplate(&out, dt.Template+".html.tpl", scene.Data), name)
			require.Contains(t, out.String(), "<main", name)
			require.Contains(t, out.String(), `<html data-color-mode="light"`, "%s: the pages are always light", name)
			require.True(t, strings.HasSuffix(strings.TrimSpace(out.String()), "</html>"), name)
		}
	}

	files, err := filepath.Glob(authTemplates + "/*.html.tpl")
	require.NoError(t, err)
	for _, f := range files {
		name := filepath.Base(f)
		if strings.HasPrefix(name, "inc_") || name == "template-dev.html.tpl" {
			continue
		}

		require.True(t, covered[name], "%s has no scenario in scenarios.yaml", name)
	}
}

// TL;DR: every text a sign-in page asks for exists in the English locale.
func Test_authTemplatesTranslationsExist(t *testing.T) {
	keys := regexp.MustCompile(`tr "([^"]+)"`)

	files, err := filepath.Glob(authTemplates + "/*.html.tpl")
	require.NoError(t, err)
	require.NotEmpty(t, files)

	locale := map[string]map[string]interface{}{}
	load := func(file string) map[string]interface{} {
		if doc, has := locale[file]; has {
			return doc
		}

		var body []byte
		for _, ext := range []string{".yaml", ".yml"} {
			if body, err = os.ReadFile(filepath.Join(authLocale, file+ext)); err == nil {
				break
			}
		}
		require.NoError(t, err, file)

		doc := map[string]interface{}{}
		require.NoError(t, yaml.Unmarshal(body, &doc), file)
		locale[file] = doc
		return doc
	}

	for _, f := range files {
		body, err := os.ReadFile(f)
		require.NoError(t, err)

		for _, m := range keys.FindAllStringSubmatch(string(body), -1) {
			parts := strings.Split(m[1], ".")

			var at interface{} = load(parts[0])
			for _, p := range parts[1:] {
				node, isMap := at.(map[string]interface{})
				require.True(t, isMap, "%s: %s", filepath.Base(f), m[1])
				at = node[p]
			}

			text, isText := at.(string)
			require.True(t, isText && text != "", "%s asks for %q, which the locale does not have", filepath.Base(f), m[1])
		}
	}
}
