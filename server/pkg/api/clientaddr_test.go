package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseTrustedProxies(t *testing.T) {
	tp, invalid := ParseTrustedProxies(" 10.0.0.0/8, 192.0.2.10 ,, ::1, 2001:db8::/32, proxy.local, 10.0.0.1/99")
	require.Equal(t, []string{"proxy.local", "10.0.0.1/99"}, invalid)
	require.Len(t, tp, 4)

	tp, invalid = ParseTrustedProxies("")
	require.Empty(t, tp)
	require.Empty(t, invalid)
}

func TestClientAddr(t *testing.T) {
	tp, _ := ParseTrustedProxies("10.0.0.0/8, 192.0.2.10, ::1")

	for _, c := range []struct {
		name    string
		trusted TrustedProxies
		remote  string
		headers map[string][]string
		want    string
	}{
		{
			name:    "no proxy named: the peer, whatever the headers say",
			remote:  "203.0.113.7:5000",
			headers: map[string][]string{"X-Forwarded-For": {"10.66.66.66"}, "X-Real-Ip": {"10.66.66.67"}, "True-Client-Ip": {"10.66.66.68"}},
			want:    "203.0.113.7",
		},
		{
			name:    "peer not a named proxy",
			trusted: tp,
			remote:  "203.0.113.7:5000",
			headers: map[string][]string{"X-Forwarded-For": {"198.51.100.1"}},
			want:    "203.0.113.7",
		},
		{
			name:    "named proxy: the forwarded address",
			trusted: tp,
			remote:  "192.0.2.10:5000",
			headers: map[string][]string{"X-Forwarded-For": {"198.51.100.1"}},
			want:    "198.51.100.1",
		},
		{
			name:    "an entry the client prepended does not win",
			trusted: tp,
			remote:  "192.0.2.10:5000",
			headers: map[string][]string{"X-Forwarded-For": {"10.66.66.66, 198.51.100.1"}},
			want:    "198.51.100.1",
		},
		{
			name:    "a chain of named proxies is skipped",
			trusted: tp,
			remote:  "192.0.2.10:5000",
			headers: map[string][]string{"X-Forwarded-For": {"6.6.6.6, 198.51.100.1, 10.1.2.3", "10.4.5.6"}},
			want:    "198.51.100.1",
		},
		{
			name:    "only named proxies: the left-most",
			trusted: tp,
			remote:  "192.0.2.10:5000",
			headers: map[string][]string{"X-Forwarded-For": {"10.1.2.3, 10.4.5.6"}},
			want:    "10.1.2.3",
		},
		{
			name:    "X-Real-IP and True-Client-IP are not read",
			trusted: tp,
			remote:  "192.0.2.10:5000",
			headers: map[string][]string{"X-Real-Ip": {"10.66.66.67"}, "True-Client-Ip": {"10.66.66.68"}},
			want:    "192.0.2.10",
		},
		{
			name:    "a malformed entry gives the peer",
			trusted: tp,
			remote:  "192.0.2.10:5000",
			headers: map[string][]string{"X-Forwarded-For": {"198.51.100.1, unknown"}},
			want:    "192.0.2.10",
		},
		{
			name:    "IPv6 proxy and client, with a port",
			trusted: tp,
			remote:  "[::1]:5000",
			headers: map[string][]string{"X-Forwarded-For": {"[2001:db8::7]:4711"}},
			want:    "2001:db8::7",
		},
		{
			name:    "an IPv4-mapped peer matches an IPv4 proxy",
			trusted: tp,
			remote:  "[::ffff:192.0.2.10]:5000",
			headers: map[string][]string{"X-Forwarded-For": {"198.51.100.1"}},
			want:    "198.51.100.1",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.RemoteAddr = c.remote
			for h, vv := range c.headers {
				r.Header[h] = vv
			}

			a, ok := c.trusted.ClientAddr(r)
			require.True(t, ok)
			require.Equal(t, c.want, a.String())
		})
	}
}
