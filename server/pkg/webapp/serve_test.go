package webapp

import (
	"net/http/httptest"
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
