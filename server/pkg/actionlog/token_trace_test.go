package actionlog

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/jwtauth"
	"github.com/lestrrat-go/jwx/jwt"
	"github.com/stretchr/testify/require"
)

func TestAdoptTokenTrace(t *testing.T) {
	serve := func(token jwt.Token) string {
		var got string
		h := TraceRequests(AdoptTokenTrace(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			got = TraceFromContext(r.Context())
		})))

		r := httptest.NewRequest(http.MethodGet, "/", nil)
		h = withToken(token, h)
		h.ServeHTTP(httptest.NewRecorder(), r)
		return got
	}

	run := jwt.New()
	require.NoError(t, run.Set("trc", "run-trace"))
	require.Equal(t, "run-trace", serve(run), "a script run's request joins the run's trace")

	plain := jwt.New()
	got := serve(plain)
	require.NotEmpty(t, got)
	require.NotEqual(t, "run-trace", got, "any other token keeps the request's own trace")

	require.NotEmpty(t, serve(nil), "a request without a token keeps its own trace")
}

// withToken puts token where the verifier would, after TraceRequests ran
func withToken(token jwt.Token, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(jwtauth.NewContext(r.Context(), token, nil)))
	})
}
