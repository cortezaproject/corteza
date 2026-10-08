package widget

import (
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// sessionLimiter caps how many sessions one client address opens on one
// chatbot per minute: the widget key is public, and every session starts an
// LLM step on the provider's bill
type sessionLimiter struct {
	perMinute int
	now       func() time.Time

	mu     sync.Mutex
	window int64
	counts map[string]int
}

func newSessionLimiter(perMinute int) *sessionLimiter {
	return &sessionLimiter{perMinute: perMinute, now: time.Now}
}

// allow counts a session and answers whether it is within the limit; a limit
// of 0 or less allows everything
func (l *sessionLimiter) allow(chatbotID uint64, client string) bool {
	if l == nil || l.perMinute <= 0 {
		return true
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	if w := l.now().Unix() / 60; w != l.window || l.counts == nil {
		l.window, l.counts = w, map[string]int{}
	}

	key := strconv.FormatUint(chatbotID, 10) + "|" + client
	if l.counts[key] >= l.perMinute {
		return false
	}
	l.counts[key]++
	return true
}

// clientAddress is the request's client IP, without a port
func clientAddress(r *http.Request) string {
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}
