package webapp

import (
	"encoding/json"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/go-chi/chi/v5"
	sqlxtypes "github.com/jmoiron/sqlx/types"
	"github.com/stretchr/testify/require"
)

func Test_replaceBaseHrefPlaceholder(t *testing.T) {
	var (
		tcc = []struct {
			name string
			app  string
			base string
			body string
		}{
			{"unquoted condensed", "test-app", "", `... <base href=/> ... `},
			{"unquoted spacy", "test-app", "", `... <base href=/ > ... `},
			{"quoted spacy", "test-app", "", `... <base href="/" ... > `},
			{"preset", "test-app", "", `... <base href="/foo" > ... `},
			{"unquoted condensed", "test-app", "base", `... <base href=/> ... `},
			{"unquoted spacy", "test-app", "base", `... <base href=/ > ... `},
			{"quoted spacy", "test-app", "base", `... <base href="/" ... > `},
			{"preset", "test-app", "base", `... <base href="/foo" > ... `},
		}
	)

	for _, tc := range tcc {
		t.Run(tc.name, func(t *testing.T) {
			var (
				req   = require.New(t)
				fixed = string(replaceBaseHrefPlaceholder([]byte(tc.body), tc.app, tc.base))
			)

			req.NotContains(fixed, "Error!")
			req.Contains(fixed, "<base href=")
			req.Contains(fixed, tc.app)
		})

	}
}

func TestMountSiteAssets(t *testing.T) {
	req := require.New(t)

	current := &types.AppSettings{}
	req.NoError(types.SettingValueSet{{
		Name: types.CodeSnippetsSettingName,
		Value: sqlxtypes.JSONText(`[
			{"id":"1","name":"on","script":"<script>window.snippetOn = 1</script>","enabled":true},
			{"id":"2","name":"off","script":"<script>window.snippetOff = 1</script>","enabled":false}
		]`),
	}}.KV().Decode(current))

	prev := service.CurrentSettings
	service.CurrentSettings = current
	t.Cleanup(func() { service.CurrentSettings = prev })

	r := chi.NewRouter()
	MountSiteAssets(r, "/")

	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		return rec
	}

	js := get("/code-snippets.js")
	req.Equal(200, js.Code)
	req.Equal("text/javascript", js.Header().Get("Content-Type"))
	req.Contains(js.Body.String(), "window.snippetOn = 1")
	req.NotContains(js.Body.String(), "window.snippetOff")

	css := get("/custom.css")
	req.Equal(200, css.Code)
	req.Equal("text/css", css.Header().Get("Content-Type"))
}

func TestCodeSnippetsParsedApart(t *testing.T) {
	req := require.New(t)

	current := &types.AppSettings{}
	req.NoError(types.SettingValueSet{{
		Name: types.CodeSnippetsSettingName,
		Value: sqlxtypes.JSONText(`[
			{"id":"1","name":"unclosed","script":"<script>window.a=1","enabled":true},
			{"id":"2","name":"after","script":"<script>window.b=1</script>","enabled":true}
		]`),
	}}.KV().Decode(current))

	prev := service.CurrentSettings
	service.CurrentSettings = current
	t.Cleanup(func() { service.CurrentSettings = prev })

	r := chi.NewRouter()
	MountSiteAssets(r, "/")

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest("GET", "/code-snippets.js", nil))

	m := regexp.MustCompile(`const snippetScripts = (.*);`).FindStringSubmatch(rec.Body.String())
	req.Len(m, 2)

	var scripts []scriptAttrs
	req.NoError(json.Unmarshal([]byte(m[1]), &scripts))
	req.Equal([]scriptAttrs{{"content": "window.a=1"}, {"content": "window.b=1"}}, scripts)
}

func TestCodeSnippetsLoaderWaitsInOrder(t *testing.T) {
	req := require.New(t)

	prev := service.CurrentSettings
	service.CurrentSettings = &types.AppSettings{}
	t.Cleanup(func() { service.CurrentSettings = prev })

	r := chi.NewRouter()
	MountSiteAssets(r, "/")

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest("GET", "/code-snippets.js", nil))
	js := rec.Body.String()

	req.Contains(js, `const waits = "src" in s && !("async" in s) && runs(s);`)
	req.Contains(js, `el.addEventListener("load", () => add(i + 1), { once: true });`)
	req.Contains(js, `el.addEventListener("error", () => add(i + 1), { once: true });`)
	req.NotContains(js, "snippetScripts.forEach")
}
