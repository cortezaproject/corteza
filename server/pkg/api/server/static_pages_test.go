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
	require.Contains(t, landing.Body.String(), `<a class="btn btn-primary btn-block" href="/auth">Sign in</a>`)

	missing := serve("api-404.html", http.StatusNotFound)
	require.Equal(t, http.StatusNotFound, missing.Code)
	require.Contains(t, missing.Body.String(), "Page not found")

	for _, page := range []string{landing.Body.String(), missing.Body.String()} {
		require.Contains(t, page, `href="/assets/brand/icon"`, "the favicon follows the theme")
		require.Contains(t, page, `src="/assets/brand/logo"`, "the logo follows the theme")
		require.Contains(t, page, `href="/assets/brand/theme.css"`, "the primary colour follows the theme")
		require.Contains(t, page, `href="/auth/assets/public/style.css"`, "the look is the sign-in pages' own")
		require.Contains(t, page, `/assets/release-background.webp`, "the photo behind the card is the sign-in pages' own")
	}
}

// TL;DR: while the server boots a browser gets a page with the logo inline,
// and anything else the plain line it always got.
func TestStartingPage(t *testing.T) {
	r := waitingRoutes(zap.NewNop(), options.HttpServerOpt{})

	get := func(accept string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		if accept != "" {
			req.Header.Set("Accept", accept)
		}
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}

	browser := get("text/html,application/xhtml+xml")
	require.Contains(t, browser.Header().Get("Content-Type"), "text/html")
	require.Contains(t, browser.Body.String(), "@Human is starting")
	require.Contains(t, browser.Body.String(), "<svg", "the logo is inline")
	require.NotContains(t, browser.Body.String(), "<!-- logo", "the logo is filled in")
	require.NotContains(t, browser.Body.String(), "prefers-color-scheme", "the page is always light")
	require.Equal(t, "15; url=/", browser.Header().Get("Refresh"))

	script := get("")
	require.Contains(t, script.Body.String(), "@Human server initializing")
	require.NotContains(t, script.Body.String(), "<html")
}
