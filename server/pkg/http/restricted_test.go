package http

import (
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBlockedIP(t *testing.T) {
	var (
		cases = []struct {
			ip        string
			linkLocal bool
			private   bool
		}{
			// public
			{ip: "93.184.216.34"},
			{ip: "2606:2800:220:1:248:1893:25c8:1946"},

			// cloud metadata endpoints
			{ip: "169.254.169.254", linkLocal: true, private: true},
			{ip: "169.254.170.2", linkLocal: true, private: true},
			{ip: "100.100.100.200", linkLocal: true, private: true},
			{ip: "fd00:ec2::254", linkLocal: true, private: true},
			{ip: "fe80::1", linkLocal: true, private: true},

			// link-local hidden inside IPv6
			{ip: "::ffff:169.254.169.254", linkLocal: true, private: true},
			{ip: "64:ff9b::a9fe:a9fe", linkLocal: true, private: true},
			{ip: "2002:a9fe:a9fe::1", linkLocal: true, private: true},

			// internal networks
			{ip: "127.0.0.1", private: true},
			{ip: "::1", private: true},
			{ip: "10.0.0.5", private: true},
			{ip: "172.16.10.1", private: true},
			{ip: "192.168.1.1", private: true},
			{ip: "100.64.0.1", private: true},
			{ip: "fc00::1", private: true},
			{ip: "0.0.0.0", private: true},
			{ip: "::", private: true},
			{ip: "224.0.0.1", linkLocal: true, private: true},
			{ip: "239.1.1.1", private: true},
			{ip: "::ffff:10.0.0.5", private: true},
			{ip: "64:ff9b::a00:5", private: true},

			// metadata endpoint in every IPv6 form carrying IPv4
			{ip: "::ffff:0:a9fe:a9fe", linkLocal: true, private: true},
			{ip: "::ffff:0:169.254.169.254", linkLocal: true, private: true},
			{ip: "::a9fe:a9fe", linkLocal: true, private: true},
			{ip: "::169.254.169.254", linkLocal: true, private: true},
			{ip: "64:ff9b:1::a9fe:a9fe", linkLocal: true, private: true},
			{ip: "64:ff9b:1:a9fe:a9:fe00::", linkLocal: true, private: true},
			{ip: "64:ff9b:1:a9:fe:a9fe::", linkLocal: true, private: true},
			{ip: "64:ff9b:1:0:a9:fea9:fe00:0", linkLocal: true, private: true},
			{ip: "2001:0:4136:e378:8000:63bf:5601:5601", linkLocal: true, private: true},
			{ip: "2001:0:a9fe:a9fe::", linkLocal: true, private: true},

			// internal networks in every IPv6 form carrying IPv4
			{ip: "::ffff:0:a00:1", private: true},
			{ip: "::a00:1", private: true},
			{ip: "::ffff:0:7f00:1", private: true},
			{ip: "::7f00:1", private: true},
			{ip: "64:ff9b:1::a00:1", private: true},
			{ip: "2002:a00:1::", private: true},
			{ip: "2001:0:4136:e378:8000:63bf:f5ff:fffe", private: true},

			// public address in every IPv6 form carrying IPv4
			{ip: "1.1.1.1"},
			{ip: "::ffff:1.1.1.1"},
			{ip: "::ffff:0:101:101"},
			{ip: "::101:101"},
			{ip: "64:ff9b::101:101"},
			{ip: "2002:101:101::"},
			{ip: "2001:0:4136:e378:8000:63bf:fefe:fefe"},

			// cloud metadata endpoint on a public address
			{ip: "168.63.129.16", linkLocal: true, private: true},
			{ip: "168.63.129.15"},
			{ip: "168.63.129.17"},

			// special-purpose blocks that are not globally reachable
			{ip: "192.0.2.1", private: true},
			{ip: "198.51.100.1", private: true},
			{ip: "203.0.113.1", private: true},
			{ip: "192.88.99.2", private: true},
			{ip: "100::1", private: true},
			{ip: "2001:2::1", private: true},
			{ip: "2001:db8::1", private: true},
			{ip: "3fff::1", private: true},
			{ip: "5f00::1", private: true},

			// globally reachable blocks next to the special-purpose ones
			{ip: "192.88.99.1"},
			{ip: "192.0.0.9"},
			{ip: "192.0.0.10"},
			{ip: "2001:1::1"},
			{ip: "2001:3::1"},
			{ip: "2001:4:112::1"},
			{ip: "2001:20::1"},
			{ip: "2001:200::1"},
		}
	)

	for _, c := range cases {
		t.Run(c.ip, func(t *testing.T) {
			ip := net.ParseIP(c.ip)
			require.NotNil(t, ip)

			require.False(t, blockedIP(RestrictNone, ip))
			require.Equal(t, c.linkLocal, blockedIP(RestrictLinkLocal, ip), "link-local policy")
			require.Equal(t, c.private, blockedIP(RestrictPrivate, ip), "private policy")
		})
	}
}

func TestParseNetworkRestriction(t *testing.T) {
	for in, exp := range map[string]NetworkRestriction{
		"":           RestrictLinkLocal,
		"link-local": RestrictLinkLocal,
		"LINK-LOCAL": RestrictLinkLocal,
		" private ":  RestrictPrivate,
		"none":       RestrictNone,
	} {
		out, err := ParseNetworkRestriction(in)
		require.NoError(t, err, in)
		require.Equal(t, exp, out, in)
	}

	// unknown values must not silently disable the protection
	out, err := ParseNetworkRestriction("nope")
	require.Error(t, err)
	require.Equal(t, RestrictLinkLocal, out)
}

func TestRestrictedClient(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("internal"))
	}))
	defer srv.Close()

	t.Run("loopback is reachable by default", func(t *testing.T) {
		SetupRestricted(0, false, RestrictLinkLocal)

		rsp, err := RestrictedClient().Get(srv.URL)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, rsp.StatusCode)
		_ = rsp.Body.Close()
	})

	t.Run("loopback is blocked with private restriction", func(t *testing.T) {
		SetupRestricted(0, false, RestrictPrivate)
		defer SetupRestricted(0, false, RestrictLinkLocal)

		_, err := RestrictedClient().Get(srv.URL)
		require.ErrorIs(t, err, ErrRestrictedNetwork)
	})

	t.Run("hostname resolving to blocked address", func(t *testing.T) {
		SetupRestricted(0, false, RestrictPrivate)
		defer SetupRestricted(0, false, RestrictLinkLocal)

		_, port, err := net.SplitHostPort(srv.Listener.Addr().String())
		require.NoError(t, err)

		_, err = RestrictedClient().Get("http://localhost:" + port)
		require.ErrorIs(t, err, ErrRestrictedNetwork)
	})

	t.Run("client taken before the setup follows new restriction", func(t *testing.T) {
		SetupRestricted(0, false, RestrictLinkLocal)
		early := RestrictedClient()

		SetupRestricted(0, false, RestrictPrivate)
		defer SetupRestricted(0, false, RestrictLinkLocal)

		_, err := early.Get(srv.URL)
		require.ErrorIs(t, err, ErrRestrictedNetwork)
	})

	t.Run("metadata endpoint is blocked by default", func(t *testing.T) {
		SetupRestricted(0, false, RestrictLinkLocal)

		_, err := RestrictedClient().Get("http://169.254.169.254/latest/meta-data/")
		require.ErrorIs(t, err, ErrRestrictedNetwork)
	})

	t.Run("redirects to restricted addresses are blocked", func(t *testing.T) {
		SetupRestricted(0, false, RestrictLinkLocal)

		redir := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "http://169.254.169.254/latest/meta-data/", http.StatusFound)
		}))
		defer redir.Close()

		_, err := RestrictedClient().Get(redir.URL)
		require.ErrorIs(t, err, ErrRestrictedNetwork)
	})

	t.Run("redirects to allowed addresses are followed", func(t *testing.T) {
		SetupRestricted(0, false, RestrictLinkLocal)

		target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusTeapot)
		}))
		defer target.Close()

		redir := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, target.URL, http.StatusFound)
		}))
		defer redir.Close()

		rsp, err := RestrictedClient().Get(redir.URL)
		require.NoError(t, err)
		require.Equal(t, http.StatusTeapot, rsp.StatusCode)
		_ = rsp.Body.Close()
	})
}

func TestRestrictedClientProxy(t *testing.T) {
	var seen []string

	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.URL.String())
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, "http://169.254.169.254/latest/meta-data/", http.StatusFound)
			return
		}

		w.WriteHeader(http.StatusTeapot)
	}))
	defer proxy.Close()

	proxyURL, err := url.Parse(proxy.URL)
	require.NoError(t, err)

	proxyFromEnvironment = http.ProxyURL(proxyURL)
	defer func() {
		proxyFromEnvironment = http.ProxyFromEnvironment
		SetupRestricted(0, false, RestrictLinkLocal)
	}()

	for _, c := range []struct {
		name        string
		restriction NetworkRestriction
		url         string
		blocked     bool
		seen        []string
	}{
		{
			name:        "metadata endpoint is not handed to the proxy",
			restriction: RestrictLinkLocal,
			url:         "http://169.254.169.254/latest/meta-data/",
			blocked:     true,
		},
		{
			name:        "metadata endpoint in IPv6 form is not handed to the proxy",
			restriction: RestrictLinkLocal,
			url:         "http://[::ffff:0:a9fe:a9fe]/latest/meta-data/",
			blocked:     true,
		},
		{
			name:        "hostname resolving to blocked address is not handed to the proxy",
			restriction: RestrictPrivate,
			url:         "http://localhost:1/",
			blocked:     true,
		},
		{
			name:        "redirect through the proxy to blocked address is not followed",
			restriction: RestrictLinkLocal,
			url:         "http://93.184.216.34/redirect",
			blocked:     true,
			seen:        []string{"http://93.184.216.34/redirect"},
		},
		{
			name:        "public address is reached through proxy on a private address",
			restriction: RestrictPrivate,
			url:         "http://93.184.216.34/",
			seen:        []string{"http://93.184.216.34/"},
		},
		{
			name:        "hostname that does not resolve is left to the proxy",
			restriction: RestrictPrivate,
			url:         "http://restricted.invalid/",
			seen:        []string{"http://restricted.invalid/"},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			seen = nil
			SetupRestricted(0, false, c.restriction)

			rsp, err := RestrictedClient().Get(c.url)
			if c.blocked {
				require.ErrorIs(t, err, ErrRestrictedNetwork)
			} else {
				require.NoError(t, err)
				require.Equal(t, http.StatusTeapot, rsp.StatusCode)
				_ = rsp.Body.Close()
			}

			require.Equal(t, c.seen, seen)
		})
	}
}
