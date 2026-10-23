package websocket

import (
	"strconv"
	"sync"
	"time"

	"github.com/crusttech/human/server/pkg/auth"
)

const payloadTypeTyping = "typing"

// How many typing messages one session may send at once, and how fast that
// allowance comes back: a ping, a stop and a ping again pass, a flood does not.
const (
	typingBurst  = 4
	typingRefill = time.Second
)

type (
	// payloadTyping is a client saying its person is writing into a thread
	// (a module's comments, by RBAC path) on a resource its screen has open,
	// or has stopped. Nothing is kept: a receiver forgets a ping that no
	// other follows within a few seconds.
	payloadTyping struct {
		Resource string `json:"resource"`
		Thread   string `json:"thread"`
		Stop     bool   `json:"stop,omitempty"`
	}

	// typingNotice is what the others with the resource open are told. ID
	// is a string: a uint64 does not survive JSON in the browser.
	typingNotice struct {
		Resource string `json:"resource"`
		Thread   string `json:"thread"`
		UserID   string `json:"userID"`
		Name     string `json:"name,omitempty"`
		Stop     bool   `json:"stop,omitempty"`
	}

	// ThreadGate says whether a viewer may read a thread's messages, so they
	// may be told that somebody is writing one; the app provides it.
	ThreadGate func(viewer auth.Identifiable, thread string) bool

	// typingClock is each session's allowance of typing messages.
	typingClock struct {
		l       sync.Mutex
		allowed map[uint64]typingAllowance
	}

	typingAllowance struct {
		left float64
		at   time.Time
	}

	// watcher is a session with a resource open, and who it is.
	watcher struct {
		uid    uint64
		viewer auth.Identifiable
	}
)

// SetThreadGate gives the server a way to tell whether a viewer may read a
// thread; without one no typing is passed on.
func (ws *server) SetThreadGate(g ThreadGate) {
	ws.threadGate = g
}

// relayTyping passes a ping on to every other person's session with the
// resource open who may read the thread. The sender must have the resource
// open and may read the thread itself.
func (ws *server) relayTyping(sid, uid uint64, viewer auth.Identifiable, d payloadTyping) {
	if ws.threadGate == nil || viewer == nil ||
		d.Resource == "" || len(d.Resource) > presenceMaxResourceLength ||
		d.Thread == "" || len(d.Thread) > presenceMaxResourceLength {
		return
	}

	targets := ws.presence.watching(d.Resource)
	if _, ok := targets[sid]; !ok || !ws.threadGate(viewer, d.Thread) {
		return
	}
	if !ws.typing.pass(sid, time.Now()) {
		return
	}

	to := make(map[uint64]uint64, len(targets))
	for other, w := range targets {
		if w.uid != uid && w.viewer != nil && ws.threadGate(w.viewer, d.Thread) {
			to[other] = w.uid
		}
	}
	if len(to) == 0 {
		return
	}

	id := strconv.FormatUint(uid, 10)
	pb, err := MarshalPayload(payloadTypeTyping, typingNotice{
		Resource: d.Resource,
		Thread:   d.Thread,
		UserID:   id,
		Name:     ws.Names([]uint64{uid})[id],
		Stop:     d.Stop,
	})
	if err != nil {
		return
	}
	ws.sendToSessions(to, pb)
}

// watching is every session with the resource itself open, with who it is.
func (p *presence) watching(r string) map[uint64]watcher {
	p.l.RLock()
	defer p.l.RUnlock()

	out := make(map[uint64]watcher)
	for sid := range p.byPath[r] {
		if pl := p.sessions[sid]; pl != nil {
			if _, ok := pl.resources[r]; ok {
				out[sid] = watcher{uid: pl.uid, viewer: pl.viewer}
			}
		}
	}
	return out
}

// pass says whether a session's message at now goes on, and spends one of
// its allowance if so.
func (c *typingClock) pass(sid uint64, now time.Time) bool {
	c.l.Lock()
	defer c.l.Unlock()

	a, ok := c.allowed[sid]
	if !ok {
		a = typingAllowance{left: typingBurst, at: now}
	}
	a.left = min(typingBurst, a.left+float64(now.Sub(a.at))/float64(typingRefill))
	a.at = now
	ok = a.left >= 1
	if ok {
		a.left--
	}
	c.allowed[sid] = a
	return ok
}

func (c *typingClock) forget(sid uint64) {
	c.l.Lock()
	delete(c.allowed, sid)
	c.l.Unlock()
}
