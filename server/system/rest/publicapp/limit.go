package publicapp

import (
	"strconv"
	"sync"
	"time"

	sysService "github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

// limiter counts each visitor address's calls to one application within the
// current minute, and the writes among them, against the app's own limits.
type limiter struct {
	now func() time.Time

	mu     sync.Mutex
	window int64
	calls  map[string]int
	writes map[string]int
}

func newLimiter() *limiter {
	return &limiter{now: time.Now}
}

// allow counts a call and answers whether it is within the app's limits; a
// refused call is not counted.
func (l *limiter) allow(app *types.Application, client string, write bool) bool {
	calls, writes := sysService.ApplicationPublicCallsPerMinute, sysService.ApplicationPublicWritesPerMinute
	if p := app.Public; p != nil {
		if p.CallsPerMinute > 0 {
			calls = p.CallsPerMinute
		}
		if p.WritesPerMinute > 0 {
			writes = p.WritesPerMinute
		}
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	if w := l.now().Unix() / 60; w != l.window || l.calls == nil {
		l.window, l.calls, l.writes = w, map[string]int{}, map[string]int{}
	}

	key := strconv.FormatUint(app.ID, 10) + "|" + client
	if l.calls[key] >= calls || (write && l.writes[key] >= writes) {
		return false
	}

	l.calls[key]++
	if write {
		l.writes[key]++
	}
	return true
}
