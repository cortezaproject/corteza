package options

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHttpServerOpt_GetCorsAllowedOrigins(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  []string
	}{
		{"default", "http://*,https://*", CorsAnyOrigin()},
		{"empty", "", CorsAnyOrigin()},
		{"whitespace and commas", " , ,", CorsAnyOrigin()},
		{"wildcard", "*", CorsAnyOrigin()},
		{"wildcard among origins", "https://a.example.com,*", CorsAnyOrigin()},
		{"single", "https://example.com", []string{"https://example.com"}},
		{"multiple", "https://a.example.com,https://*.b.example.com", []string{"https://a.example.com", "https://*.b.example.com"}},
		{"trimmed", " https://a.example.com/ , https://b.example.com ,", []string{"https://a.example.com", "https://b.example.com"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := HttpServerOpt{CorsAllowedOrigins: tt.value}
			require.Equal(t, tt.want, o.GetCorsAllowedOrigins())
		})
	}
}

func TestHttpServerOpt_CorsAllowedOriginsDefault(t *testing.T) {
	// make sure env is unset while restoring it after the test
	t.Setenv("HTTP_CORS_ALLOWED_ORIGINS", "")
	require.NoError(t, os.Unsetenv("HTTP_CORS_ALLOWED_ORIGINS"))

	require.Equal(t, CorsAnyOrigin(), HttpServer().GetCorsAllowedOrigins())
}

func TestHttpServerOpt_WebappFramePolicy(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  string
	}{
		{"default", "", "frame-ancestors 'self'"},
		{"whitespace and commas", " , ,", "frame-ancestors 'self'"},
		{"any origin", "*", ""},
		{"any origin among origins", "https://a.example.com,*", ""},
		{"single", "https://portal.example.com", "frame-ancestors 'self' https://portal.example.com"},
		{"multiple, trimmed", " https://a.example.com/ , https://*.b.example.com ,", "frame-ancestors 'self' https://a.example.com https://*.b.example.com"},
		{"one that would add a directive is left out", "https://a.example.com; script-src *,https://b.example.com", "frame-ancestors 'self' https://b.example.com"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := HttpServerOpt{WebappFrameAncestors: tt.value}
			require.Equal(t, tt.want, o.WebappFramePolicy())
		})
	}
}
