package api

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync/atomic"

	"go.uber.org/zap"
)

// TrustedProxies are the addresses and ranges of the reverse proxies whose
// X-Forwarded-For a request's client address is read from.
type TrustedProxies []netip.Prefix

// headers a client can send to name an address of its own choosing
var forwardedHeaders = []string{"X-Forwarded-For", "X-Real-Ip", "True-Client-Ip", "Forwarded"}

// ParseTrustedProxies reads a comma-separated list of IP addresses and CIDR
// ranges; the entries it cannot read are returned apart.
func ParseTrustedProxies(list string) (tp TrustedProxies, invalid []string) {
	for _, s := range strings.Split(list, ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}

		if p, err := netip.ParsePrefix(s); err == nil {
			tp = append(tp, p.Masked())
			continue
		}

		if a, err := netip.ParseAddr(s); err == nil {
			a = a.Unmap()
			tp = append(tp, netip.PrefixFrom(a, a.BitLen()))
			continue
		}

		invalid = append(invalid, s)
	}

	return
}

// Contains tells whether an address is one of the trusted proxies.
func (tp TrustedProxies) Contains(a netip.Addr) bool {
	a = a.Unmap()
	for _, p := range tp {
		if p.Contains(a) {
			return true
		}
	}

	return false
}

// ClientAddr is the address of the client that sent a request: the
// connection's peer, or, when that peer is a trusted proxy, the right-most
// X-Forwarded-For entry that is not a trusted proxy itself. Entries left of
// it are whatever the client sent and are never read. A malformed entry
// gives the peer's address.
func (tp TrustedProxies) ClientAddr(r *http.Request) (netip.Addr, bool) {
	peer, ok := parseAddr(r.RemoteAddr)
	if !ok || !tp.Contains(peer) {
		return peer, ok
	}

	client := peer
	values := r.Header.Values("X-Forwarded-For")
	for i := len(values) - 1; i >= 0; i-- {
		entries := strings.Split(values[i], ",")
		for j := len(entries) - 1; j >= 0; j-- {
			a, ok := parseAddr(strings.TrimSpace(entries[j]))
			if !ok {
				return peer, true
			}

			client = a
			if !tp.Contains(a) {
				return client, true
			}
		}
	}

	return client, true
}

// ClientAddress sets the request's RemoteAddr to its client's address (see
// ClientAddr); everything after it reads the address from there. A forwarded
// header from a peer that is not a trusted proxy is logged once.
func ClientAddress(tp TrustedProxies, log *zap.Logger) func(http.Handler) http.Handler {
	var warned atomic.Bool

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			a, ok := tp.ClientAddr(r)
			if ok {
				peer, _ := parseAddr(r.RemoteAddr)
				if a != peer {
					r.RemoteAddr = a.String()
				} else if !warned.Load() && log != nil && !tp.Contains(peer) && hasForwardedHeader(r) {
					if warned.CompareAndSwap(false, true) {
						log.Warn("a request came with a forwarded client address from a peer that is not a "+
							"trusted proxy, the peer's own address is used; if @Human runs behind a reverse "+
							"proxy, name it in HTTP_TRUSTED_PROXIES",
							zap.String("peer", peer.String()))
					}
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}

func hasForwardedHeader(r *http.Request) bool {
	for _, h := range forwardedHeaders {
		if r.Header.Get(h) != "" {
			return true
		}
	}

	return false
}

// parseAddr reads an IP address with or without a port, IPv6 with or
// without brackets.
func parseAddr(s string) (netip.Addr, bool) {
	if host, _, err := net.SplitHostPort(s); err == nil {
		s = host
	}

	s = strings.TrimSuffix(strings.TrimPrefix(s, "["), "]")
	if i := strings.IndexByte(s, '%'); i >= 0 {
		// zone of a link-local IPv6 address
		s = s[:i]
	}

	a, err := netip.ParseAddr(s)
	if err != nil {
		return netip.Addr{}, false
	}

	return a.Unmap(), true
}
