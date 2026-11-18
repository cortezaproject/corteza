package mcpkit

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
)

func TestCapBody(t *testing.T) {
	const max = 64

	var got []byte
	h := capBody(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}), max)

	serve := func(body io.Reader, length int64) int {
		got = nil
		req := httptest.NewRequest(http.MethodPost, "/", body)
		req.ContentLength = length
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}

	small := strings.Repeat("a", max)
	require.Equal(t, http.StatusOK, serve(strings.NewReader(small), int64(len(small))))
	require.Equal(t, small, string(got), "a body within the cap reaches the handler whole")

	big := bytes.Repeat([]byte("a"), max+1)
	require.Equal(t, http.StatusRequestEntityTooLarge, serve(bytes.NewReader(big), int64(len(big))))
	require.Nil(t, got, "a declared oversize body never reaches the handler")

	require.Equal(t, http.StatusRequestEntityTooLarge, serve(bytes.NewReader(big), -1))
	require.Nil(t, got, "an undeclared oversize body never reaches the handler")
}

func TestMountRoutesCapsTheBody(t *testing.T) {
	r := chi.NewRouter()
	uiTestServer(t).MountRoutes(r)

	big := bytes.Repeat([]byte("a"), MaxRequestBytes+1)
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(big))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	require.Equal(t, http.StatusRequestEntityTooLarge, rec.Code)
}
