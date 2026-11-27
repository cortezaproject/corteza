package server

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TL;DR: text goes out gzipped to a client that accepts it; event streams,
// downloads, a part of a file and a client that did not ask go out as they are.
func TestCompressResponses(t *testing.T) {
	body := strings.Repeat(`{"label":"a translated label"}`, 200)

	serve := func(contentType string, header http.Header) *httptest.ResponseRecorder {
		h := compressResponses()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", contentType)
			_, _ = io.WriteString(w, body)
		}))

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		for k, v := range header {
			req.Header[k] = v
		}

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	accepts := http.Header{"Accept-Encoding": {"gzip, deflate, br"}}

	for _, contentType := range []string{
		"application/json",
		"application/json; charset=utf-8",
		"text/html; charset=utf-8",
		"text/javascript",
		"text/css",
		"image/svg+xml",
	} {
		rec := serve(contentType, accepts)
		require.Equal(t, "gzip", rec.Header().Get("Content-Encoding"), contentType)
		require.Contains(t, rec.Header().Get("Vary"), "Accept-Encoding", contentType)
		require.Less(t, rec.Body.Len(), len(body)/4, contentType)

		zr, err := gzip.NewReader(rec.Body)
		require.NoError(t, err, contentType)
		plain, err := io.ReadAll(zr)
		require.NoError(t, err, contentType)
		require.Equal(t, body, string(plain), contentType)
	}

	for _, contentType := range []string{
		"text/event-stream",
		"application/octet-stream",
		"application/pdf",
		"image/png",
	} {
		rec := serve(contentType, accepts)
		require.Empty(t, rec.Header().Get("Content-Encoding"), contentType)
		require.Equal(t, body, rec.Body.String(), contentType)
	}

	plain := serve("application/json", http.Header{})
	require.Empty(t, plain.Header().Get("Content-Encoding"))
	require.Equal(t, body, plain.Body.String())

	part := serve("text/javascript", http.Header{"Accept-Encoding": {"gzip"}, "Range": {"bytes=0-99"}})
	require.Empty(t, part.Header().Get("Content-Encoding"))
	require.Equal(t, body, part.Body.String())
}
