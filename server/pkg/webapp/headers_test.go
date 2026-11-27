package webapp

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/crusttech/human/server/pkg/options"
)

// A built web application: the two pages, a file named after its content and
// one that keeps its name across builds.
func builtWebapp(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	files := map[string]string{
		"index.html":              `<html><head><base href="/" /></head><body>shell</body></html>`,
		"public.html":             `<html><head><base href="/" /></head><body>public</body></html>`,
		"logo.svg":                `<svg xmlns="http://www.w3.org/2000/svg"/>`,
		"_assets/index-AbC123.js": `console.log(1)`,
	}
	for name, body := range files {
		full := filepath.Join(dir, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
		require.NoError(t, os.WriteFile(full, []byte(body), 0o644))
	}

	return dir
}

func serveWebapp(t *testing.T, opt options.HttpServerOpt) func(path string) *httptest.ResponseRecorder {
	t.Helper()

	opt.BaseUrl = "/"
	opt.WebappBaseUrl = "/"
	opt.WebappBaseDir = builtWebapp(t)

	r := chi.NewRouter()
	r.Route("/", MakeWebappServer(zap.NewNop(), opt, options.AuthOpt{}, options.DiscoveryOpt{}, options.SentryOpt{}))

	return func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		return rec
	}
}

// TL;DR: a file named after its content is cached for a year, the pages are
// never cached, and a file that keeps its name gets no lifetime at all.
func TestWebappCaching(t *testing.T) {
	get := serveWebapp(t, options.HttpServerOpt{})

	asset := get("/_assets/index-AbC123.js")
	require.Equal(t, 200, asset.Code)
	require.Equal(t, "console.log(1)", asset.Body.String())
	require.Equal(t, "public, max-age=31536000, immutable", asset.Header().Get("Cache-Control"))

	for _, page := range []string{"/", "/admin/system/users", "/p/some-key"} {
		require.Equal(t, "no-store", get(page).Header().Get("Cache-Control"), page)
	}

	require.Empty(t, get("/logo.svg").Header().Get("Cache-Control"))

}

// TL;DR: a hashed file an older build had is not found, and that answer is
// not cached; any other path that names no file is a screen of the webapp.
func TestWebappMissingHashedFile(t *testing.T) {
	get := serveWebapp(t, options.HttpServerOpt{})

	for _, path := range []string{"/_assets/index-Old999.js", "/_assets/style-Old999.css", "/_assets/chunks/view-Old999.js"} {
		gone := get(path)
		require.Equal(t, 404, gone.Code, path)
		require.Equal(t, "no-store", gone.Header().Get("Cache-Control"), path)
		require.NotContains(t, gone.Body.String(), "shell", path)
	}

	for _, path := range []string{"/compose/ns/crm", "/assets-of-mine", "/missing.js"} {
		screen := get(path)
		require.Equal(t, 200, screen.Code, path)
		require.Contains(t, screen.Body.String(), "shell", path)
	}
}

// TL;DR: both pages go out as HTML that is not to be guessed at and that only
// the web application's own origin may frame; files carry neither header.
func TestWebappPageHeaders(t *testing.T) {
	get := serveWebapp(t, options.HttpServerOpt{})

	for path, body := range map[string]string{"/": "shell", "/compose/ns/crm": "shell", "/p/some-key": "public"} {
		page := get(path)
		require.Equal(t, 200, page.Code, path)
		require.Contains(t, page.Body.String(), body, path)
		require.Equal(t, "text/html; charset=utf-8", page.Header().Get("Content-Type"), path)
		require.Equal(t, "nosniff", page.Header().Get("X-Content-Type-Options"), path)
		require.Equal(t, "frame-ancestors 'self'", page.Header().Get("Content-Security-Policy"), path)
	}

	asset := get("/_assets/index-AbC123.js")
	require.Empty(t, asset.Header().Get("X-Content-Type-Options"))
	require.Empty(t, asset.Header().Get("Content-Security-Policy"))
}

// TL;DR: HTTP_WEBAPP_FRAME_ANCESTORS adds origins to the frame policy, and *
// drops the policy.
func TestWebappFrameAncestorsSetting(t *testing.T) {
	listed := serveWebapp(t, options.HttpServerOpt{WebappFrameAncestors: "https://portal.example.com"})
	for _, path := range []string{"/", "/p/some-key"} {
		require.Equal(t,
			"frame-ancestors 'self' https://portal.example.com",
			listed(path).Header().Get("Content-Security-Policy"), path)
	}

	anyone := serveWebapp(t, options.HttpServerOpt{WebappFrameAncestors: "*"})
	for _, path := range []string{"/", "/p/some-key"} {
		page := anyone(path)
		require.Empty(t, page.Header().Get("Content-Security-Policy"), path)
		require.Equal(t, "nosniff", page.Header().Get("X-Content-Type-Options"), path)
	}
}
