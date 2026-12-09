package websocket

import (
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// statusServer is a server whose gate lets everyone know about users 100
// and 200, and nobody about user 300.
func statusServer(grace time.Duration) *server {
	ws := Server(zap.NewNop(), options.WebsocketOpt{}, nil)
	ws.status.grace = grace
	ws.SetStatusGate(func(v auth.Identifiable, ids []uint64) []uint64 {
		out := []uint64{}
		for _, id := range ids {
			if id != 300 {
				out = append(out, id)
			}
		}
		return out
	})
	return ws
}

// mailbox keeps every message a session is written, for a writer on
// another goroutine: a grace period ends on a timer.
type mailbox struct {
	mu   sync.Mutex
	msgs []string
}

func (b *mailbox) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.msgs = append(b.msgs, string(p))
	return len(p), nil
}

func (b *mailbox) reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.msgs = nil
}

func (b *mailbox) all() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]string(nil), b.msgs...)
}

// open stores an identified session, as StoreSession does.
func open(ws *server, box *mailbox, uid, sid uint64) {
	ws.l.Lock()
	ws.storeSession(box, uid, sid)
	ws.l.Unlock()
	ws.joinStatus(sid, uid)
}

// statuses reads the status messages a session was sent.
func statuses(t *testing.T, b *mailbox) []statusPerson {
	t.Helper()
	var out []statusPerson
	for _, m := range b.all() {
		var w struct {
			Type  string       `json:"@type"`
			Value statusPeople `json:"@value"`
		}
		require.NoError(t, json.Unmarshal([]byte(m), &w))
		require.Equal(t, payloadTypeStatus, w.Type)
		out = append(out, w.Value.People...)
	}
	return out
}

// A watcher is told where the people are on watching, then each change:
// online with a tab, away once every tab is away, online again with input.
func TestWebsocketStatus_tell(t *testing.T) {
	var (
		req = require.New(t)
		ws  = statusServer(time.Hour)
		ana = &mailbox{} // user 100, watches 200
		bo1 = &mailbox{} // user 200
		bo2 = &mailbox{} // user 200, second tab
	)
	open(ws, ana, 100, 1)
	ws.watchStatus(1, 100, auth.Authenticated(100), payloadStatusWatch{Users: []string{"200"}})
	req.Equal([]statusPerson{{ID: "200", Status: statusOffline}}, statuses(t, ana))

	ana.reset()
	open(ws, bo1, 200, 2)
	open(ws, bo2, 200, 3)
	req.Equal([]statusPerson{{ID: "200", Status: statusOnline}}, statuses(t, ana))

	// One tab away is not the person away.
	ana.reset()
	ws.setAway(2, true)
	req.Empty(ana.all())
	ws.setAway(3, true)
	req.Equal([]statusPerson{{ID: "200", Status: statusAway}}, statuses(t, ana))

	ana.reset()
	ws.setAway(3, false)
	req.Equal([]statusPerson{{ID: "200", Status: statusOnline}}, statuses(t, ana))

	// The same flag again changes nothing.
	ana.reset()
	ws.setAway(3, false)
	req.Empty(ana.all())
	req.Empty(bo1.all())
}

// The last tab going keeps the person's status for the grace period: a
// reload within it tells nobody anything, a tab that stays gone turns them
// offline once it ends.
func TestWebsocketStatus_grace(t *testing.T) {
	var (
		req = require.New(t)
		ws  = statusServer(50 * time.Millisecond)
		ana = &mailbox{}
		bo  = &mailbox{}
	)
	open(ws, ana, 100, 1)
	ws.watchStatus(1, 100, auth.Authenticated(100), payloadStatusWatch{Users: []string{"200"}})
	open(ws, bo, 200, 2)
	ana.reset()

	// A reload: gone, and back as a new session before the grace ends.
	ws.leaveStatus(2)
	open(ws, bo, 200, 3)
	time.Sleep(100 * time.Millisecond)
	req.Empty(ana.all())

	ws.leaveStatus(3)
	req.Empty(ana.all())
	req.Eventually(func() bool { return len(ana.all()) == 1 }, time.Second, 10*time.Millisecond)
	req.Equal([]statusPerson{{ID: "200", Status: statusOffline}}, statuses(t, ana))
}

// A session is told only about the people the gate lets it know, never
// about its own person; a closed session is told nothing more.
func TestWebsocketStatus_watchGated(t *testing.T) {
	var (
		req = require.New(t)
		ws  = statusServer(time.Hour)
		ana = &mailbox{}
		bo  = &mailbox{}
		cy  = &mailbox{}
	)
	open(ws, bo, 200, 2)
	open(ws, cy, 300, 3)
	open(ws, ana, 100, 1)
	ws.watchStatus(1, 100, auth.Authenticated(100), payloadStatusWatch{Users: []string{"100", "200", "300", "x", "200"}})
	req.Equal([]statusPerson{{ID: "200", Status: statusOnline}}, statuses(t, ana))

	ana.reset()
	ws.setAway(3, true)
	req.Empty(ana.all())

	// A new list replaces the old one.
	ws.watchStatus(1, 100, auth.Authenticated(100), payloadStatusWatch{Users: []string{}})
	ws.setAway(2, true)
	req.Empty(ana.all())

	// A closed session stops watching.
	ws.watchStatus(1, 100, auth.Authenticated(100), payloadStatusWatch{Users: []string{"200"}})
	ana.reset()
	ws.leaveStatus(1)
	ws.setAway(2, false)
	req.Empty(ana.all())
}

// Without a gate nobody is told anybody's status.
func TestWebsocketStatus_noGate(t *testing.T) {
	var (
		req = require.New(t)
		ws  = Server(zap.NewNop(), options.WebsocketOpt{}, nil)
		ana = &mailbox{}
		bo  = &mailbox{}
	)
	open(ws, bo, 200, 2)
	open(ws, ana, 100, 1)
	ws.watchStatus(1, 100, auth.Authenticated(100), payloadStatusWatch{Users: []string{"200"}})
	ws.setAway(2, true)
	req.Empty(ana.all())
}

// A credentials message comes again on every token refresh; the session
// still counts once, so one tab going takes its person offline.
func TestWebsocketStatus_joinTwice(t *testing.T) {
	var (
		req = require.New(t)
		ws  = statusServer(0)
		ana = &mailbox{}
		bo  = &mailbox{}
	)
	open(ws, ana, 100, 1)
	ws.watchStatus(1, 100, auth.Authenticated(100), payloadStatusWatch{Users: []string{"200"}})
	open(ws, bo, 200, 2)
	open(ws, bo, 200, 2)
	ana.reset()

	ws.leaveStatus(2)
	req.Eventually(func() bool { return len(ana.all()) == 1 }, time.Second, 10*time.Millisecond)
	req.Equal([]statusPerson{{ID: "200", Status: statusOffline}}, statuses(t, ana))
}
