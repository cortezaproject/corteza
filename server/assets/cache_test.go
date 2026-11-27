package assets

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// TL;DR: an embedded asset is kept by the browser for a day, for a year when
// its address carries a version, never when it is missing, and a file served
// live from a directory is checked every time.
func TestCached(t *testing.T) {
	files := http.FileServer(http.FS(Files(zap.NewNop(), "")))

	get := func(h http.Handler, url string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
		return rec
	}

	plain := get(Cached(files, false), "/release-background.webp")
	require.Equal(t, http.StatusOK, plain.Code)
	require.Equal(t, "image/webp", plain.Header().Get("Content-Type"))
	require.Equal(t, "public, max-age=86400", plain.Header().Get("Cache-Control"))

	versioned := get(Cached(files, false), "/logo.svg?2026-11-27")
	require.Equal(t, "public, max-age=31536000, immutable", versioned.Header().Get("Cache-Control"))

	missing := get(Cached(files, false), "/no-such-file.png")
	require.Equal(t, http.StatusNotFound, missing.Code)
	require.Equal(t, "no-cache", missing.Header().Get("Cache-Control"))

	live := get(Cached(files, true), "/logo.svg")
	require.Equal(t, "no-cache", live.Header().Get("Cache-Control"))
}
