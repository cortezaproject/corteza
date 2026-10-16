package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/crusttech/human/server/pkg/options"
)

// TL;DR: the API landing page answers 200 and an unknown path 404, both
// with the page's HTML.
func TestStaticPagesStatus(t *testing.T) {
	serve := func(file string, status int) *httptest.ResponseRecorder {
		h := handleStaticPages(zap.NewNop(), options.HttpServerOpt{ApiEnabled: true}, options.AuthOpt{BaseURL: "/auth"}, file, status)
		rec := httptest.NewRecorder()
		h(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		return rec
	}

	landing := serve("api-landing.html", http.StatusOK)
	require.Equal(t, http.StatusOK, landing.Code)
	require.Contains(t, landing.Header().Get("Content-Type"), "text/html")
	require.Contains(t, landing.Body.String(), `<a class="btn btn-primary" href="/auth">Login</a>`)

	missing := serve("api-404.html", http.StatusNotFound)
	require.Equal(t, http.StatusNotFound, missing.Code)
	require.Contains(t, missing.Body.String(), "does not exist")

	for _, page := range []string{landing.Body.String(), missing.Body.String()} {
		require.Contains(t, page, `href="/assets/brand/icon"`, "the favicon follows the theme")
		require.Contains(t, page, `src="/assets/brand/logo"`, "the logo follows the theme")
		require.Contains(t, page, `href="/assets/brand/theme.css"`, "the primary colour follows the theme")
	}
}
