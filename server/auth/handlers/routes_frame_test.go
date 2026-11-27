package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// TL;DR: every auth route answers with the frame policy, pages and endpoints
// alike, and with none when any site may frame them.
func TestAuthRoutesFramePolicy(t *testing.T) {
	serve := func(policy, path string) *httptest.ResponseRecorder {
		h := &AuthHandlers{Log: zap.NewNop(), FramePolicy: policy}
		h.Opt.DevelopmentMode = true

		r := chi.NewRouter()
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// The handlers under test are not wired to their services.
				defer func() { _ = recover() }()
				next.ServeHTTP(w, r)
			})
		})
		h.MountHttpRoutes(r)

		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec
	}

	l := GetLinks()
	paths := []string{
		l.Login, l.Signup, l.Profile, l.Security, l.Sessions, l.AuthorizedClients,
		l.RequestPasswordReset, l.Mfa, l.OAuth2AuthorizeClient, l.OAuth2Authorize,
		"/auth/dev",
	}

	for _, path := range paths {
		require.Equal(t,
			"frame-ancestors 'self'",
			serve("frame-ancestors 'self'", path).Header().Get("Content-Security-Policy"), path)

		require.Empty(t, serve("", path).Header().Get("Content-Security-Policy"), path)
	}

	listed := "frame-ancestors 'self' https://portal.example.com"
	require.Equal(t, listed, serve(listed, l.Login).Header().Get("Content-Security-Policy"))
}
