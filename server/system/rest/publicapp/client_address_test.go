package publicapp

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
	"github.com/crusttech/human/server/system/types"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
)

// writesAllowed sends one write per X-Forwarded-For value from one connection
// through the base middleware, against a limit of one write a minute.
func writesAllowed(t *testing.T, trusted, remote string, forwarded ...string) int {
	id.Init(context.Background())
	tp, _ := api.ParseTrustedProxies(trusted)

	l := newLimiter()
	app := &types.Application{ID: 1, Public: &types.ApplicationPublic{CallsPerMinute: 1, WritesPerMinute: 1}}

	allowed := 0
	r := chi.NewRouter()
	r.Use(server.BaseMiddleware(false, logger.Default(), tp)...)
	r.Post("/", func(w http.ResponseWriter, r *http.Request) {
		if l.allow(app, clientAddress(r), true) {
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

func TestLimiterCountsOneVisitorWhateverItForwards(t *testing.T) {
	five := []string{"10.0.0.1", "10.0.0.2", "10.0.0.3", "10.0.0.4", "10.0.0.5"}

	require.Equal(t, 1, writesAllowed(t, "", "203.0.113.7", five...),
		"no proxy named: one connection address is one visitor, whatever its headers and source port")

	require.Equal(t, 5, writesAllowed(t, "192.0.2.10", "192.0.2.10", five...),
		"through a named proxy each forwarded address is its own visitor")

	require.Equal(t, 1, writesAllowed(t, "192.0.2.10", "192.0.2.10",
		"10.0.0.1, 198.51.100.1", "10.0.0.2, 198.51.100.1", "10.0.0.3, 198.51.100.1"),
		"an entry the client prepended does not make a new visitor")
}
