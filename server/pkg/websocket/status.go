package websocket

import (
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/crusttech/human/server/pkg/auth"
)

// A session asks about at most this many people: the conversations a
// messaging sidebar lists, never a directory.
const statusMaxWatched = 500

// How long a person stays as they were after their last tab went: a reload
// or a dropped connection comes back well within it.
const statusGraceDefault = 10 * time.Second

const (
	payloadTypeStatus      = "status"
	payloadTypeStatusWatch = "status.watch"

	statusOnline  = "online"
	statusAway    = "away"
	statusOffline = "offline"
)

type (
	// payloadStatus is a tab saying whether its person is away from it:
	// hidden or without input for a while.
	payloadStatus struct {
		Away bool `json:"away"`
	}

	// payloadStatusWatch names the people a tab shows a status for,
	// replacing the ones it named before. IDs are strings: a uint64 does not
	// survive JSON in the browser.
	payloadStatusWatch struct {
		Users []string `json:"users"`
	}

	// statusPeople is what a tab is told: the people it watches whose
	// status it has not been told yet, or whose status changed.
	statusPeople struct {
		People []statusPerson `json:"people"`
	}

	statusPerson struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}

	// StatusGate answers which of the given people a viewer may be told the
	// status of; the app provides it.
	StatusGate func(viewer auth.Identifiable, userIDs []uint64) []uint64

	// statusBook is whether each person is online, away or offline, from
	// their sessions: online while any tab is with them, away while every
	// one is away, offline once the last has gone for the grace period. It
	// also keeps who watches whom. It lives in the process; nothing is
	// stored.
	statusBook struct {
		l sync.Mutex

		grace time.Duration

		// session id => user id, and whether that tab is away
		owner map[uint64]uint64
		away  map[uint64]bool

		// user id => their sessions
		byUser map[uint64]map[uint64]struct{}

		// user id => the status watchers were last told
		shown map[uint64]string

		// user id => the pending switch to offline
		leaving map[uint64]*time.Timer

		// session id => the people it watches; user id => who watches them
		watches  map[uint64]map[uint64]struct{}
		watchers map[uint64]map[uint64]struct{}
	}
)

func newStatusBook() *statusBook {
	return &statusBook{
		grace:    statusGraceDefault,
		owner:    make(map[uint64]uint64),
		away:     make(map[uint64]bool),
		byUser:   make(map[uint64]map[uint64]struct{}),
		shown:    make(map[uint64]string),
		leaving:  make(map[uint64]*time.Timer),
		watches:  make(map[uint64]map[uint64]struct{}),
		watchers: make(map[uint64]map[uint64]struct{}),
	}
}

// of is a person's status from their sessions; the caller holds the lock.
func (b *statusBook) of(uid uint64) string {
	sids := b.byUser[uid]
	if len(sids) == 0 {
		if _, ok := b.leaving[uid]; ok {
			return b.shown[uid]
		}
		return statusOffline
	}
	for sid := range sids {
		if !b.away[sid] {
			return statusOnline
		}
	}
	return statusAway
}

// settle compares a person's status with what watchers were told and
// returns the new one when it changed; the caller holds the lock.
func (b *statusBook) settle(uid uint64) (string, bool) {
	now := b.of(uid)
	prev, ok := b.shown[uid]
	if !ok {
		prev = statusOffline
	}
	if now == prev {
		return "", false
	}
	if now == statusOffline {
		delete(b.shown, uid)
	} else {
		b.shown[uid] = now
	}
	return now, true
}

// join adds an identified session. A credentials message comes again on
// every token refresh, so a session joins as often as it likes.
func (b *statusBook) join(sid, uid uint64) (string, bool) {
	b.l.Lock()
	defer b.l.Unlock()

	if _, ok := b.owner[sid]; ok {
		return "", false
	}
	b.owner[sid] = uid
	if b.byUser[uid] == nil {
		b.byUser[uid] = make(map[uint64]struct{})
	}
	b.byUser[uid][sid] = struct{}{}
	if t := b.leaving[uid]; t != nil {
		t.Stop()
		delete(b.leaving, uid)
	}
	return b.settle(uid)
}

// leave forgets a session and what it watched. When it was its person's
// last, they keep their status for the grace period and then go offline
// through done, unless a session of theirs joins first.
func (b *statusBook) leave(sid uint64, done func(uid uint64)) (uint64, string, bool) {
	b.l.Lock()
	defer b.l.Unlock()

	b.unwatch(sid)
	uid, ok := b.owner[sid]
	if !ok {
		return 0, "", false
	}
	delete(b.owner, sid)
	delete(b.away, sid)
	delete(b.byUser[uid], sid)
	if len(b.byUser[uid]) > 0 {
		st, changed := b.settle(uid)
		return uid, st, changed
	}
	delete(b.byUser, uid)
	if _, ok := b.shown[uid]; !ok {
		return uid, "", false
	}
	if t := b.leaving[uid]; t != nil {
		t.Stop()
	}
	b.leaving[uid] = time.AfterFunc(b.grace, func() { done(uid) })
	return uid, "", false
}

// expire ends a person's grace period: offline, unless they came back.
func (b *statusBook) expire(uid uint64) (string, bool) {
	b.l.Lock()
	defer b.l.Unlock()

	if _, ok := b.leaving[uid]; !ok {
		return "", false
	}
	delete(b.leaving, uid)
	return b.settle(uid)
}

// setAway records whether a session's tab is away from its person.
func (b *statusBook) setAway(sid uint64, away bool) (uint64, string, bool) {
	b.l.Lock()
	defer b.l.Unlock()

	uid, ok := b.owner[sid]
	if !ok || b.away[sid] == away {
		return 0, "", false
	}
	if away {
		b.away[sid] = true
	} else {
		delete(b.away, sid)
	}
	st, changed := b.settle(uid)
	return uid, st, changed
}

// watch replaces the people a session watches and returns their statuses
// as they are now.
func (b *statusBook) watch(sid uint64, uids []uint64) []statusPerson {
	b.l.Lock()
	defer b.l.Unlock()

	b.unwatch(sid)
	if len(uids) == 0 {
		return nil
	}
	set := make(map[uint64]struct{}, len(uids))
	out := make([]statusPerson, 0, len(uids))
	for _, uid := range uids {
		if _, dup := set[uid]; dup {
			continue
		}
		set[uid] = struct{}{}
		if b.watchers[uid] == nil {
			b.watchers[uid] = make(map[uint64]struct{})
		}
		b.watchers[uid][sid] = struct{}{}
		st, ok := b.shown[uid]
		if !ok {
			st = statusOffline
		}
		out = append(out, statusPerson{ID: strconv.FormatUint(uid, 10), Status: st})
	}
	b.watches[sid] = set
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// unwatch forgets what a session watches; the caller holds the lock.
func (b *statusBook) unwatch(sid uint64) {
	for uid := range b.watches[sid] {
		delete(b.watchers[uid], sid)
		if len(b.watchers[uid]) == 0 {
			delete(b.watchers, uid)
		}
	}
	delete(b.watches, sid)
}

// watching is every session watching a person, with its user.
func (b *statusBook) watching(uid uint64) map[uint64]uint64 {
	b.l.Lock()
	defer b.l.Unlock()

	out := make(map[uint64]uint64, len(b.watchers[uid]))
	for sid := range b.watchers[uid] {
		out[sid] = b.owner[sid]
	}
	return out
}

// SetStatusGate gives the server a way to tell whose status a viewer may
// know; without one nobody is told anybody's.
func (ws *server) SetStatusGate(g StatusGate) {
	ws.statusGate = g
}

// joinStatus counts an identified session towards its person's status.
func (ws *server) joinStatus(sid, uid uint64) {
	if st, changed := ws.status.join(sid, uid); changed {
		ws.tellStatus(uid, st)
	}
}

// leaveStatus takes a closed session out of its person's status.
func (ws *server) leaveStatus(sid uint64) {
	uid, st, changed := ws.status.leave(sid, func(uid uint64) {
		if st, changed := ws.status.expire(uid); changed {
			ws.tellStatus(uid, st)
		}
	})
	if changed {
		ws.tellStatus(uid, st)
	}
}

// setAway records a tab's away flag and tells the watchers when it changed
// its person's status.
func (ws *server) setAway(sid uint64, away bool) {
	if uid, st, changed := ws.status.setAway(sid, away); changed {
		ws.tellStatus(uid, st)
	}
}

// watchStatus replaces the people a session watches with those of the
// named it may know about, its own person left out, and tells it where
// they are now.
func (ws *server) watchStatus(sid, uid uint64, viewer auth.Identifiable, d payloadStatusWatch) {
	ids := make([]uint64, 0, len(d.Users))
	for _, s := range d.Users {
		id, err := strconv.ParseUint(s, 10, 64)
		if err != nil || id == 0 || id == uid {
			continue
		}
		ids = append(ids, id)
		if len(ids) == statusMaxWatched {
			break
		}
	}
	if ws.statusGate == nil || viewer == nil {
		ids = nil
	} else if len(ids) > 0 {
		ids = ws.statusGate(viewer, ids)
	}

	people := ws.status.watch(sid, ids)
	if len(people) == 0 {
		return
	}
	pb, err := MarshalPayload(payloadTypeStatus, statusPeople{People: people})
	if err != nil {
		return
	}
	ws.sendToSessions(map[uint64]uint64{sid: uid}, pb)
}

// tellStatus sends a person's new status to every session watching them.
func (ws *server) tellStatus(uid uint64, st string) {
	targets := ws.status.watching(uid)
	if len(targets) == 0 {
		return
	}
	pb, err := MarshalPayload(payloadTypeStatus, statusPeople{People: []statusPerson{
		{ID: strconv.FormatUint(uid, 10), Status: st},
	}})
	if err != nil {
		return
	}
	ws.sendToSessions(targets, pb)
}
