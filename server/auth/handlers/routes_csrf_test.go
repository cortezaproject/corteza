package handlers

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/cortezaproject/corteza/server/pkg/options"
	"github.com/gorilla/csrf"
	"github.com/stretchr/testify/require"
)

func TestCsrfProtect(t *testing.T) {
	const (
		fieldName  = "same-site-authenticity-token"
		cookieName = "same-site-authenticity-token"
	)

	var (
		handler = func(secure bool) http.Handler {
			return csrfProtect(options.AuthOpt{
				BaseURL:             "https://corteza.example.com/auth",
				CsrfSecret:          strings.Repeat("s", 32),
				CsrfFieldName:       fieldName,
				CsrfCookieName:      cookieName,
				SessionCookieSecure: secure,
			})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(csrf.Token(r)))
			}))
		}

		// fetches the form token and its cookie
		token = func(t *testing.T, h http.Handler, host string) (string, *http.Cookie) {
			req := httptest.NewRequest(http.MethodGet, "http://"+host+"/auth/login", nil)
			rsp := httptest.NewRecorder()
			h.ServeHTTP(rsp, req)
			require.Equal(t, http.StatusOK, rsp.Code)
			require.Len(t, rsp.Result().Cookies(), 1)
			return rsp.Body.String(), rsp.Result().Cookies()[0]
		}

		post = func(t *testing.T, secure bool, host, origin, referer string) int {
			h := handler(secure)
			tkn, cookie := token(t, h, host)

			req := httptest.NewRequest(http.MethodPost, "http://"+host+"/auth/login", strings.NewReader(url.Values{fieldName: {tkn}}.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.AddCookie(cookie)
			if origin != "" {
				req.Header.Set("Origin", origin)
			}
			if referer != "" {
				req.Header.Set("Referer", referer)
			}

			rsp := httptest.NewRecorder()
			h.ServeHTTP(rsp, req)
			return rsp.Code
		}
	)

	tests := []struct {
		name    string
		secure  bool
		host    string
		origin  string
		referer string
		code    int
	}{
		{"plain HTTP, same origin", false, "localhost:18080", "http://localhost:18080", "", http.StatusOK},
		{"plain HTTP, same origin referer", false, "localhost:18080", "", "http://localhost:18080/auth/login", http.StatusOK},
		{"plain HTTP, behind an HTTPS proxy", false, "corteza.example.com", "https://corteza.example.com", "", http.StatusOK},
		{"plain HTTP, cross origin", false, "localhost:18080", "http://evil.example.com", "", http.StatusForbidden},
		{"HTTPS, same origin", true, "corteza.example.com", "https://corteza.example.com", "", http.StatusOK},
		{"HTTPS, same origin referer", true, "corteza.example.com", "", "https://corteza.example.com/auth/login", http.StatusOK},
		{"HTTPS, proxy rewrites host", true, "server:80", "https://corteza.example.com", "", http.StatusOK},
		{"HTTPS, plain HTTP origin", true, "corteza.example.com", "http://corteza.example.com", "", http.StatusForbidden},
		{"HTTPS, plain HTTP origin, proxy rewrites host", true, "server:80", "http://corteza.example.com", "", http.StatusForbidden},
		{"HTTPS, cross origin", true, "corteza.example.com", "https://evil.example.com", "", http.StatusForbidden},
		{"HTTPS, cross origin referer", true, "corteza.example.com", "", "https://evil.example.com/form", http.StatusForbidden},
		{"HTTPS, plain HTTP referer", true, "corteza.example.com", "", "http://corteza.example.com/auth/login", http.StatusForbidden},
		{"HTTPS, no origin or referer", true, "corteza.example.com", "", "", http.StatusForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.code, post(t, tt.secure, tt.host, tt.origin, tt.referer))
		})
	}
}
