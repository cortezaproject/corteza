package websocket

import (
	"sort"
	"strconv"
	"sync"
)

// Limits on what one session may declare: a screen names the handful of
// resources it edits, never a listing.
const (
	presenceMaxResources      = 32
	presenceMaxResourceLength = 512
)

type (
	// presence is who has what open: every identified session declares the
	// resources on its screen and the server tells the other sessions on
	// those resources. It lives in the process with the sessions; nothing is
	// stored.
	presence struct {
		l sync.RWMutex

		// resource => session id => user id
		byResource map[string]map[uint64]uint64

		// session id => the resources it declared
		bySession map[uint64]map[string]struct{}
	}

	// payloadPresence is what a client declares: the resources now open on
	// its screen, replacing whatever it declared before. Resources are RBAC
	// resource paths, the same strings the action log records.
	payloadPresence struct {
		Resources []string `json:"resources"`
	}

	// presenceUsers is what every session on a resource is told when the set
	// of people on it changes. IDs are strings: a uint64 does not survive
	// JSON in the browser.
	presenceUsers struct {
		Resource string   `json:"resource"`
		Users    []string `json:"users"`
		// user id => display name, so a client that may not list users can
		// still say who is here
		Names map[string]string `json:"names,omitempty"`
	}

	// UserNamer answers display names for user IDs; the app provides it.
	UserNamer func(ids []uint64) map[uint64]string
)

const payloadTypePresence = "presence"

func newPresence() *presence {
	return &presence{
		byResource: make(map[string]map[uint64]uint64),
		bySession:  make(map[uint64]map[string]struct{}),
	}
}

// set replaces a session's declared resources and returns every resource
// whose set of people changed. A second tab of the same user changes nothing
// for the others and is not reported.
func (p *presence) set(sid, uid uint64, resources []string) (changed []string) {
	p.l.Lock()
	defer p.l.Unlock()

	next := make(map[string]struct{}, len(resources))
	for _, r := range resources {
		if r == "" || len(r) > presenceMaxResourceLength {
			continue
		}
		next[r] = struct{}{}
		if len(next) == presenceMaxResources {
			break
		}
	}

	prev := p.bySession[sid]
	for r := range prev {
		if _, keep := next[r]; !keep {
			if p.remove(r, sid) {
				changed = append(changed, r)
			}
		}
	}
	for r := range next {
		if _, had := prev[r]; !had {
			if p.add(r, sid, uid) {
				changed = append(changed, r)
			}
		}
	}

	if len(next) == 0 {
		delete(p.bySession, sid)
	} else {
		p.bySession[sid] = next
	}

	sort.Strings(changed)
	return changed
}

// clear forgets a session and returns every resource whose set of people
// changed because of it.
func (p *presence) clear(sid uint64) (changed []string) {
	p.l.Lock()
	defer p.l.Unlock()

	for r := range p.bySession[sid] {
		if p.remove(r, sid) {
			changed = append(changed, r)
		}
	}
	delete(p.bySession, sid)

	sort.Strings(changed)
	return changed
}

// add records a session on a resource; true when its user was not there yet.
func (p *presence) add(r string, sid, uid uint64) bool {
	m := p.byResource[r]
	if m == nil {
		m = make(map[uint64]uint64)
		p.byResource[r] = m
	}
	had := false
	for _, u := range m {
		if u == uid {
			had = true
			break
		}
	}
	m[sid] = uid
	return !had
}

// remove drops a session from a resource; true when its user is now gone.
func (p *presence) remove(r string, sid uint64) bool {
	m := p.byResource[r]
	uid, ok := m[sid]
	if !ok {
		return false
	}
	delete(m, sid)
	if len(m) == 0 {
		delete(p.byResource, r)
		return true
	}
	for _, u := range m {
		if u == uid {
			return false
		}
	}
	return true
}

// users is the distinct people on a resource, as the broadcast carries them.
func (p *presence) users(r string) []string {
	p.l.RLock()
	defer p.l.RUnlock()

	seen := make(map[uint64]struct{})
	out := make([]string, 0)
	for _, uid := range p.byResource[r] {
		if _, dup := seen[uid]; dup {
			continue
		}
		seen[uid] = struct{}{}
		out = append(out, strconv.FormatUint(uid, 10))
	}
	sort.Strings(out)
	return out
}

// sessions is every session on a resource with its user, for addressing the
// broadcast.
func (p *presence) sessions(r string) map[uint64]uint64 {
	p.l.RLock()
	defer p.l.RUnlock()

	out := make(map[uint64]uint64, len(p.byResource[r]))
	for sid, uid := range p.byResource[r] {
		out[sid] = uid
	}
	return out
}
