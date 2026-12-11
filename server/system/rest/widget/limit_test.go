package widget

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// One client address opens a bounded number of sessions per chatbot per
// minute; other addresses and other chatbots keep their own count, and the
// next minute starts over.
func TestSessionLimiter(t *testing.T) {
	at := time.Unix(6000, 0)
	l := newSessionLimiter(2)
	l.now = func() time.Time { return at }

	require.True(t, l.allow(1, "203.0.113.7"))
	require.True(t, l.allow(1, "203.0.113.7"))
	require.False(t, l.allow(1, "203.0.113.7"), "third in the minute")

	require.True(t, l.allow(1, "198.51.100.2"), "another address")
	require.True(t, l.allow(2, "203.0.113.7"), "another chatbot")

	at = at.Add(time.Minute)
	require.True(t, l.allow(1, "203.0.113.7"), "the next minute")

	require.True(t, newSessionLimiter(0).allow(1, "203.0.113.7"), "no limit")
	require.True(t, (*sessionLimiter)(nil).allow(1, "203.0.113.7"), "not configured")
}

func TestClientAddress(t *testing.T) {
	r := httptest.NewRequest("POST", "/widget/v1/session", nil)
	r.RemoteAddr = "203.0.113.7:51234"
	require.Equal(t, "203.0.113.7", clientAddress(r))

	r.RemoteAddr = "203.0.113.7"
	require.Equal(t, "203.0.113.7", clientAddress(r), "as a forwarded address is left on the request")
}
