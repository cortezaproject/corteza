package widget

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/pkg/api/server"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/logger"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
)

// sessionsAllowed opens one session per X-Forwarded-For value from one
// connection through the base middleware, against a limit of one a minute.
func sessionsAllowed(t *testing.T, trusted, remote string, forwarded ...string) int {
	id.Init(context.Background())
	tp, _ := api.ParseTrustedProxies(trusted)

	l := newSessionLimiter(1)

	allowed := 0
	r := chi.NewRouter()
	r.Use(server.BaseMiddleware(false, logger.Default(), tp)...)
	r.Post("/", func(w http.ResponseWriter, r *http.Request) {
		if l.allow(1, clientAddress(r)) {
			allowed++
		}
	})

	for i, xff := range forwarded {
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		req.RemoteAddr = fmt.Sprintf("%s:%d", remote, 5000+i)
		req.Header.Set("X-Forwarded-For", xff)
		req.Header.Set("True-Client-IP", xff)
		r.ServeHTTP(httptest.NewRecorder(), req)
	}

	return allowed
}

func TestSessionLimiterCountsOneVisitorWhateverItForwards(t *testing.T) {
	five := []string{"10.0.0.1", "10.0.0.2", "10.0.0.3", "10.0.0.4", "10.0.0.5"}

	require.Equal(t, 1, sessionsAllowed(t, "", "203.0.113.7", five...),
		"no proxy named: one connection address is one visitor, whatever its headers and source port")

	require.Equal(t, 5, sessionsAllowed(t, "192.0.2.10", "192.0.2.10", five...),
		"through a named proxy each forwarded address is its own visitor")

	require.Equal(t, 1, sessionsAllowed(t, "192.0.2.10", "192.0.2.10",
		"10.0.0.1, 198.51.100.1", "10.0.0.2, 198.51.100.1", "10.0.0.3, 198.51.100.1"),
		"an entry the client prepended does not make a new visitor")
}
