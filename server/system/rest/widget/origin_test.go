package widget

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// What the chatbot tools' allowedOrigins description promises: an empty list
// answers nowhere, ["*"] answers any site, and anything else matches the
// origin exactly.
func TestOriginAllowed(t *testing.T) {
	require.False(t, originAllowed("https://shop.example.com", nil))
	require.False(t, originAllowed("https://shop.example.com", []string{}))

	require.True(t, originAllowed("https://shop.example.com", []string{"*"}))
	require.True(t, originAllowed("", []string{"*"}))

	require.True(t, originAllowed("https://shop.example.com", []string{"https://SHOP.example.com"}))
	require.False(t, originAllowed("https://shop.example.com:8443", []string{"https://shop.example.com"}))
	require.False(t, originAllowed("", []string{"https://shop.example.com"}))
}
