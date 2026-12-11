package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/logger"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

// the address the event log and everything after the base middleware reads
func baseMiddlewareAddress(t *testing.T, trusted string, remote string, headers map[string]string) (remoteAddr, logged string) {
	id.Init(context.Background())
	tp, _ := api.ParseTrustedProxies(trusted)

	r := chi.NewRouter()
	r.Use(BaseMiddleware(false, logger.Default(), tp)...)
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		remoteAddr, logged = r.RemoteAddr, api.RemoteAddrFromContext(r.Context())
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = remote
	for h, v := range headers {
		req.Header.Set(h, v)
	}
	r.ServeHTTP(httptest.NewRecorder(), req)
	return
}

func TestBaseMiddlewareClientAddress(t *testing.T) {
	spoofed := map[string]string{
		"X-Real-IP":       "203.0.113.7",
		"True-Client-IP":  "10.66.66.66",
		"X-Forwarded-For": "10.66.66.67",
	}

	remoteAddr, logged := baseMiddlewareAddress(t, "", "203.0.113.7:5000", spoofed)
	require.Equal(t, "203.0.113.7:5000", remoteAddr, "no proxy named: the connection's own address")
	require.Equal(t, "203.0.113.7:5000", logged)

	remoteAddr, logged = baseMiddlewareAddress(t, "192.0.2.0/24", "192.0.2.10:5000", map[string]string{
		"True-Client-IP":  "10.66.66.66",
		"X-Forwarded-For": "10.66.66.67, 198.51.100.1",
	})
	require.Equal(t, "198.51.100.1", remoteAddr, "the named proxy's forwarded address, not the client's prepended one")
	require.Equal(t, "198.51.100.1", logged)
}

func TestTrustedProxiesStartupLine(t *testing.T) {
	core, logs := observer.New(zap.InfoLevel)
	require.Nil(t, trustedProxies(zap.New(core), ""))
	require.Equal(t, 1, logs.Len())
	require.Contains(t, logs.All()[0].Message, "set HTTP_TRUSTED_PROXIES")

	core, logs = observer.New(zap.InfoLevel)
	tp := trustedProxies(zap.New(core), "10.0.0.0/8, proxy.local, 192.0.2.10")
	require.Len(t, tp, 2)
	require.Equal(t, 2, logs.Len())
	require.Equal(t, zap.WarnLevel, logs.All()[0].Level, "an entry left out")
	require.Equal(t, []interface{}{"10.0.0.0/8", "192.0.2.10/32"}, logs.All()[1].ContextMap()["proxies"])
}

func TestClientAddressWarnsOnceOfAForwardedHeaderFromAnUnnamedPeer(t *testing.T) {
	core, logs := observer.New(zap.WarnLevel)
	h := api.ClientAddress(nil, zap.New(core))(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))

	for i := 0; i < 3; i++ {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "192.0.2.10:5000"
		h.ServeHTTP(httptest.NewRecorder(), req)
		req.Header.Set("X-Forwarded-For", "198.51.100.1")
		h.ServeHTTP(httptest.NewRecorder(), req)
	}

	require.Equal(t, 1, logs.Len())
	require.Equal(t, "192.0.2.10", logs.All()[0].ContextMap()["peer"])
}
