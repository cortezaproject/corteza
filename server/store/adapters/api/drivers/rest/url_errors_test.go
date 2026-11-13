package rest

import (
	"testing"

	systemTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// TL;DR: a URL that does not parse is reported by its reason, never quoted:
// a REST connection's base URL or path may carry an API key in its query.
func TestURLErrorsKeepTheURLOut(t *testing.T) {
	const bad = "https://exa mple.com/v1?key=SECRET"

	t.Run("a connection's base URL", func(t *testing.T) {
		conn := &systemTypes.Connection{}
		conn.Service.BaseURL.Value = bad
		_, err := RunnerFromConnection(conn, 0)
		require.ErrorContains(t, err, "invalid base URL")
		require.NotContains(t, err.Error(), "SECRET")
	})

	t.Run("the client's base URL", func(t *testing.T) {
		_, err := (&httpClient{baseURL: bad}).buildURL("/items")
		require.ErrorContains(t, err, "invalid base URL")
		require.NotContains(t, err.Error(), "SECRET")
	})

	t.Run("a request path", func(t *testing.T) {
		_, err := (&httpClient{baseURL: "https://example.com"}).buildURL("/items/%zz?key=SECRET")
		require.ErrorContains(t, err, "invalid path")
		require.NotContains(t, err.Error(), "SECRET")
	})
}
