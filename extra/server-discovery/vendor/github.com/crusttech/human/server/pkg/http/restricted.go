package http

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

type (
	// NetworkRestriction controls what networks restricted HTTP client can connect to
	NetworkRestriction string

	// restrictedRoundTripper uses the latest configured transport
	restrictedRoundTripper struct{}
)

const (
	// RestrictNone allows connections to any address
	RestrictNone NetworkRestriction = "none"

	// RestrictLinkLocal blocks link-local addresses and well known cloud metadata endpoints
	RestrictLinkLocal NetworkRestriction = "link-local"

	// RestrictPrivate blocks everything that is not a public address
	RestrictPrivate NetworkRestriction = "private"
)

var (
	ErrRestrictedNetwork = errors.New("connection to restricted network address is not allowed")

	// one client for the lifetime of the process, only transport is reconfigured;
	// keeps restrictions in place for everyone that got the client before the setup
	// redirects are followed, every hop is dialed through the restricted transport
	restrictedClient = &http.Client{Transport: restrictedRoundTripper{}}

	restrictedTransport atomic.Pointer[http.Transport]

	// outbound proxy configured by the environment
	proxyFromEnvironment = http.ProxyFromEnvironment

	// cloud metadata endpoints outside of link-local ranges
	metadataNetworks = mustParseCIDRs(
		"100.100.100.200/32",
		"168.63.129.16/32",
		"fd00:ec2::/32",
	)

	// non-public networks not covered by net.IP helpers,
	// IANA special-purpose blocks that are not globally reachable
	privateNetworks = mustParseCIDRs(
		"0.0.0.0/8",
		"100.64.0.0/10",
		"192.0.0.0/24",
		"192.0.2.0/24",
		"192.88.99.2/32",
		"198.18.0.0/15",
		"198.51.100.0/24",
		"203.0.113.0/24",
		"240.0.0.0/4",
		"64:ff9b:1::/48",
		"100::/64",
		"2001::/23",
		"2001:db8::/32",
		"3fff::/20",
		"5f00::/16",
	)

	// globally reachable blocks inside privateNetworks
	publicNetworks = mustParseCIDRs(
		"192.0.0.9/32",
		"192.0.0.10/32",
		"2001::/32",
		"2001:1::1/128",
		"2001:1::2/128",
		"2001:1::3/128",
		"2001:3::/32",
		"2001:4:112::/48",
		"2001:20::/28",
		"2001:30::/28",
	)

	// IPv6 prefixes with embedded IPv4 address
	ipv4Compatible = mustParseCIDRs("::/96")[0]
	ipv4Translated = mustParseCIDRs("::ffff:0:0:0/96")[0]
	nat64Network   = mustParseCIDRs("64:ff9b::/96")[0]
	nat64Local     = mustParseCIDRs("64:ff9b:1::/48")[0]
	sixToFour      = mustParseCIDRs("2002::/16")[0]
	teredo         = mustParseCIDRs("2001::/32")[0]
)

// ParseNetworkRestriction converts string into network restriction
//
// Falls back to link-local restriction on empty and invalid values
func ParseNetworkRestriction(s string) (NetworkRestriction, error) {
	switch r := NetworkRestriction(strings.ToLower(strings.TrimSpace(s))); r {
	case "":
		return RestrictLinkLocal, nil
	case RestrictNone, RestrictLinkLocal, RestrictPrivate:
		return r, nil
	default:
		return RestrictLinkLocal, fmt.Errorf("unknown network restriction %q, expecting one of: %s, %s, %s", s, RestrictNone, RestrictLinkLocal, RestrictPrivate)
	}
}

func init() {
	restrictedTransport.Store(newRestrictedTransport(0, false, RestrictLinkLocal))
}

// RestrictedClient returns HTTP client that should be used
// for all requests to destinations users have control over
func RestrictedClient() *http.Client {
	return restrictedClient
}

// RestrictedClientWithTimeout returns a client with its own timeout that dials
// through the same restricted transport as RestrictedClient
func RestrictedClientWithTimeout(timeout time.Duration) *http.Client {
	return &http.Client{Transport: restrictedRoundTripper{}, Timeout: timeout}
}

// SetupRestricted reconfigures restricted HTTP client, expected to be called when booting
func SetupRestricted(timeout time.Duration, tlsInsecure bool, restriction NetworkRestriction) {
	restrictedTransport.Store(newRestrictedTransport(timeout, tlsInsecure, restriction))
	restrictedClient.Timeout = timeout
}

func (restrictedRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return restrictedTransport.Load().RoundTrip(req)
}

func newRestrictedTransport(timeout time.Duration, tlsInsecure bool, restriction NetworkRestriction) *http.Transport {
	var (
		transport = http.DefaultTransport.(*http.Transport).Clone()

		// addresses of configured proxies, dialed without restriction
		proxies sync.Map

		direct = &net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}

		restricted = &net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,

			// Address is checked right before connecting and after the host is resolved,
			// this covers hostnames pointing to restricted addresses as well
			Control: func(network, address string, _ syscall.RawConn) error {
				host, _, err := net.SplitHostPort(address)
				if err != nil {
					return err
				}

				if ip := parseIP(host); ip == nil || blockedIP(restriction, ip) {
					return fmt.Errorf("%w: %s", ErrRestrictedNetwork, host)
				}

				return nil
			},
		}
	)

	if timeout > 0 {
		direct.Timeout = timeout
		restricted.Timeout = timeout
		transport.TLSHandshakeTimeout = timeout
	}

	if tlsInsecure {
		transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	}

	// Proxy dials the target itself, so the target is checked before the request
	// is handed over; hostnames that do not resolve here are left to the proxy
	transport.Proxy = func(req *http.Request) (*url.URL, error) {
		proxy, err := proxyFromEnvironment(req)
		if err != nil || proxy == nil {
			return proxy, err
		}

		if err = checkProxiedTarget(req, restriction); err != nil {
			return nil, err
		}

		proxies.Store(proxyAddr(proxy), struct{}{})
		return proxy, nil
	}

	transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		if _, ok := proxies.Load(address); ok {
			return direct.DialContext(ctx, network, address)
		}

		return restricted.DialContext(ctx, network, address)
	}

	return transport
}

func checkProxiedTarget(req *http.Request, restriction NetworkRestriction) error {
	host := req.URL.Hostname()

	if ip := parseIP(host); ip != nil {
		if blockedIP(restriction, ip) {
			return fmt.Errorf("%w: %s", ErrRestrictedNetwork, host)
		}

		return nil
	}

	addrs, err := net.DefaultResolver.LookupIPAddr(req.Context(), host)
	if err != nil {
		return nil
	}

	for _, addr := range addrs {
		if blockedIP(restriction, addr.IP) {
			return fmt.Errorf("%w: %s (%s)", ErrRestrictedNetwork, host, addr.IP)
		}
	}

	return nil
}

// proxyAddr returns host:port the transport dials for the proxy
func proxyAddr(proxy *url.URL) string {
	port := proxy.Port()
	if port == "" {
		switch proxy.Scheme {
		case "https":
			port = "443"
		case "socks5", "socks5h":
			port = "1080"
		default:
			port = "80"
		}
	}

	return net.JoinHostPort(proxy.Hostname(), port)
}

// parseIP parses IP address without IPv6 zone
func parseIP(host string) net.IP {
	if i := strings.IndexByte(host, '%'); i >= 0 {
		host = host[:i]
	}

	return net.ParseIP(host)
}

func blockedIP(restriction NetworkRestriction, ip net.IP) bool {
	if restriction == RestrictNone {
		return false
	}

	if ip4 := ip.To4(); ip4 != nil {
		ip = ip4
	} else {
		for _, embedded := range embeddedIPv4(ip) {
			if blockedIP(restriction, embedded) {
				return true
			}
		}
	}

	if ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || containsIP(metadataNetworks, ip) {
		return true
	}

	if restriction != RestrictPrivate {
		return false
	}

	return ip.IsLoopback() ||
		ip.IsPrivate() ||
		ip.IsUnspecified() ||
		ip.IsMulticast() ||
		(containsIP(privateNetworks, ip) && !containsIP(publicNetworks, ip))
}

// embeddedIPv4 extracts every IPv4 address an IPv6 address can carry:
// IPv4-compatible, IPv4-translated, NAT64 (RFC 6052 layouts), 6to4 and Teredo
func embeddedIPv4(ip net.IP) (out []net.IP) {
	ip = ip.To16()
	if ip == nil {
		return nil
	}

	switch {
	case ip.IsLoopback() || ip.IsUnspecified():
	case ipv4Compatible.Contains(ip), ipv4Translated.Contains(ip), nat64Network.Contains(ip):
		out = append(out, ip[12:16])
	case nat64Local.Contains(ip):
		// prefix length is chosen by the operator, byte 8 is reserved
		out = append(out,
			net.IP{ip[6], ip[7], ip[9], ip[10]},
			net.IP{ip[7], ip[9], ip[10], ip[11]},
			net.IP{ip[9], ip[10], ip[11], ip[12]},
			ip[12:16],
		)
	case sixToFour.Contains(ip):
		out = append(out, ip[2:6])
	case teredo.Contains(ip):
		// server address and obfuscated client address
		out = append(out,
			ip[4:8],
			net.IP{^ip[12], ^ip[13], ^ip[14], ^ip[15]},
		)
	}

	return
}

func containsIP(nn []*net.IPNet, ip net.IP) bool {
	for _, n := range nn {
		if n.Contains(ip) {
			return true
		}
	}

	return false
}

func mustParseCIDRs(cidrs ...string) (out []*net.IPNet) {
	for _, cidr := range cidrs {
		_, n, err := net.ParseCIDR(cidr)
		if err != nil {
			panic(err)
		}

		out = append(out, n)
	}

	return
}
