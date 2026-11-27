package handlers

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TL;DR: an avatar shows the first letters of a name's first two words, and
// skips a word that starts with punctuation.
func TestInitials(t *testing.T) {
	require.Equal(t, "DA", Initials("Dev Agent (local tooling)"))
	require.Equal(t, "MN", Initials("maja novak"))
	require.Equal(t, "ŽK", Initials("Živa Kos"))
	require.Equal(t, "A", Initials("agent@local.dev"))
	require.Equal(t, "", Initials(""))
	require.Equal(t, "", Initials("  "))
}

// TL;DR: a sign-in session is named after its browser and system, each read
// from the user agent string, and neither is guessed for an unknown one.
func TestBrowserNameAndSystem(t *testing.T) {
	cases := []struct {
		ua, browser, system string
	}{
		{"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36", "Chrome", "Linux"},
		{"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36 Edg/149.0.0.0", "Edge", "Windows"},
		{"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/19.0 Safari/605.1.15", "Safari", "macOS"},
		{"Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:140.0) Gecko/20100101 Firefox/140.0", "Firefox", "macOS"},
		{"Mozilla/5.0 (iPhone; CPU iPhone OS 19_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/19.0 Mobile/15E148 Safari/604.1", "Safari", "iOS"},
		{"Mozilla/5.0 (Linux; Android 16; Pixel 9) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Mobile Safari/537.36", "Chrome", "Android"},
		{"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36 OPR/120.0.0.0", "Opera", "Windows"},
		{"curl/8.5.0", "", ""},
		{"", "", ""},
	}

	for _, c := range cases {
		require.Equal(t, c.browser, BrowserName(c.ua), c.ua)
		require.Equal(t, c.system, BrowserSystem(c.ua), c.ua)
	}
}
