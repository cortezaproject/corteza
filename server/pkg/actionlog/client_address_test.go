package actionlog

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crusttech/human/server/pkg/api"
	"github.com/stretchr/testify/require"
)

// loggedAddress is the actor address an action records for a request that
// went through the client address middleware.
func loggedAddress(trusted string, headers map[string]string) (logged string) {
	tp, _ := api.ParseTrustedProxies(trusted)
	h := api.ClientAddress(tp, nil)(api.RemoteAddrToContext(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logged = enrich(r.Context(), &Action{}).ActorIPAddr
	})))

	req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	req.RemoteAddr = "203.0.113.7:51234"
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	h.ServeHTTP(httptest.NewRecorder(), req)
	return
}

func TestActorIPAddrIsNotTheClientsChoice(t *testing.T) {
	headers := map[string]string{
		"X-Real-IP":       "203.0.113.7",
		"True-Client-IP":  "10.66.66.66",
		"X-Forwarded-For": "10.66.66.67",
	}

	require.Equal(t, "203.0.113.7", loggedAddress("", headers), "no proxy named: the connection's address")
	require.Equal(t, "10.66.66.67", loggedAddress("203.0.113.0/24", headers), "the named proxy's X-Forwarded-For, never True-Client-IP")
}
