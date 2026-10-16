package app

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"

	authHandlers "github.com/crusttech/human/server/auth/handlers"
	"github.com/crusttech/human/server/system/types"
)

// TL;DR: the fixed brand addresses follow the current settings: the logo and
// icon redirect to the theme's images, the stylesheet carries its primary.
func TestBrandAssets(t *testing.T) {
	prevBase, prevAPI := authHandlers.BasePath, authHandlers.ApiBasePath
	t.Cleanup(func() { authHandlers.BasePath, authHandlers.ApiBasePath = prevBase, prevAPI })
	authHandlers.BasePath, authHandlers.ApiBasePath = "/", "/api"

	s := &types.AppSettings{}
	r := chi.NewRouter()
	mountBrandAssets(r, "/assets", func() *types.AppSettings { return s })

	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec
	}

	require.Equal(t, "/assets/logo.svg", get("/assets/brand/logo").Header().Get("Location"))
	require.Equal(t, "/assets/icon.svg", get("/assets/brand/icon").Header().Get("Location"))
	require.Empty(t, get("/assets/brand/theme.css").Body.String(), "no theme colour keeps the stylesheet's")

	s.UI.MainLogo = "attachment:42"
	s.UI.Studio.Themes = append(s.UI.Studio.Themes, struct{ types.Theme }{types.Theme{ID: "light", Values: `{"primary":"#2563EB"}`}})

	logo := get("/assets/brand/logo")
	require.Equal(t, http.StatusFound, logo.Code)
	require.Equal(t, "/api/system/attachment/settings/42/original/ui.main-logo", logo.Header().Get("Location"))
	require.Equal(t, "no-cache", logo.Header().Get("Cache-Control"))

	css := get("/assets/brand/theme.css")
	require.Contains(t, css.Header().Get("Content-Type"), "text/css")
	require.Contains(t, css.Body.String(), ":root { --auth-primary: #2563eb;")
}
