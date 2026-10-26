package websocket

import (
	"sort"
	"strconv"
	"sync"

	"github.com/crusttech/human/server/pkg/auth"
)

// Limits on what one session may declare: a screen names the handful of
// resources it edits, never a listing.
const (
	presenceMaxResources      = 32
	presenceMaxResourceLength = 512
)

const (
	presenceActivityViewing = "viewing"
	presenceActivityEditing = "editing"
)

type (
	// presence is who is where: every identified session declares its place
	// (the screen it shows, the container that screen is in, the resources
	// on it, and whether the person is changing them) and each session is
	// told who else is on the same screen. It lives in the process with the
	// sessions; nothing is stored.
	presence struct {
		l sync.RWMutex

		// session id => what it declared
		sessions map[uint64]*presencePlace

		// path => the sessions on it; a path is a resource or a screen key
		byPath map[string]map[uint64]struct{}
	}

	// presencePlace is one session's declaration and who declared it.
	presencePlace struct {
		uid    uint64
		viewer auth.Identifiable

		screen    string
		container string
		resources map[string]struct{}
		activity  string
	}

	// payloadPresence is what a client declares, replacing what it declared
	// before. The screen is the route path the tab shows; the container and
	// resources are RBAC resource paths, the same strings the action log
	// records; the activity is viewing or editing.
	payloadPresence struct {
		Resources []string `json:"resources"`
		Screen    string   `json:"screen,omitempty"`
		Container string   `json:"container,omitempty"`
		Activity  string   `json:"activity,omitempty"`
	}

	// presencePeople is what each session is told whenever the people on its
	// screen change: everyone else there, the session's own user left out.
	presencePeople struct {
		People []presencePerson `json:"people"`
	}

	// presencePerson is one person on the viewer's screen. ID is a string: a
	// uint64 does not survive JSON in the browser.
	presencePerson struct {
		ID       string `json:"id"`
		Name     string `json:"name,omitempty"`
		Activity string `json:"activity,omitempty"`
	}

	// UserNamer answers display names for user IDs; the app provides it.
	UserNamer func(ids []uint64) map[uint64]string

	// PresenceGate says whether a viewer may read a resource, so they may be
	// told that somebody has it open; the app provides it.
	PresenceGate func(viewer auth.Identifiable, resource string) bool
)

const payloadTypePresence = "presence"

func newPresence() *presence {
	return &presence{
		sessions: make(map[uint64]*presencePlace),
		byPath:   make(map[string]map[uint64]struct{}),
	}
}

func screenKey(s string) string {
	return "screen:" + s
}

// place turns a declaration into what is kept: empty and over-long values
// dropped, the resources capped, an unknown activity read as viewing.
func place(uid uint64, viewer auth.Identifiable, d payloadPresence) *presencePlace {
	p := &presencePlace{
		uid:       uid,
		viewer:    viewer,
		resources: make(map[string]struct{}),
		activity:  presenceActivityViewing,
	}
	if len(d.Screen) <= presenceMaxResourceLength {
		p.screen = d.Screen
	}
	if len(d.Container) <= presenceMaxResourceLength {
		p.container = d.Container
	}
	for _, r := range d.Resources {
		if r == "" || len(r) > presenceMaxResourceLength {
			continue
		}
		p.resources[r] = struct{}{}
		if len(p.resources) == presenceMaxResources {
			break
		}
	}
	if d.Activity == presenceActivityEditing {
		p.activity = presenceActivityEditing
	}
	return p
}

// paths is every key a place is found under.
func (p *presencePlace) paths() []string {
	out := make([]string, 0, len(p.resources)+1)
	if p.screen != "" {
		out = append(out, screenKey(p.screen))
	}
	for r := range p.resources {
		out = append(out, r)
	}
	return out
}

func (p *presencePlace) same(o *presencePlace) bool {
	if o == nil || p.uid != o.uid || p.screen != o.screen || p.container != o.container ||
		p.activity != o.activity || len(p.resources) != len(o.resources) {
		return false
	}
	for r := range p.resources {
		if _, ok := o.resources[r]; !ok {
			return false
		}
	}
	return true
}

// set replaces a session's place and returns every session whose view of
// the people near it may have changed, the declaring one included; nil when
// nothing did.
func (p *presence) set(sid, uid uint64, viewer auth.Identifiable, d payloadPresence) []uint64 {
	p.l.Lock()
	defer p.l.Unlock()

	next := place(uid, viewer, d)
	prev := p.sessions[sid]
	if next.same(prev) {
		return nil
	}

	touched := map[uint64]struct{}{sid: {}}
	if prev != nil {
		p.neighbours(prev, touched)
		p.unindex(sid, prev)
	}

	p.sessions[sid] = next
	for _, path := range next.paths() {
		m := p.byPath[path]
		if m == nil {
			m = make(map[uint64]struct{})
			p.byPath[path] = m
		}
		m[sid] = struct{}{}
	}
	p.neighbours(next, touched)

	return sortedIDs(touched)
}

// clear forgets a session and returns the sessions that were near it.
func (p *presence) clear(sid uint64) []uint64 {
	p.l.Lock()
	defer p.l.Unlock()

	prev := p.sessions[sid]
	if prev == nil {
		return nil
	}
	touched := map[uint64]struct{}{}
	p.neighbours(prev, touched)
	p.unindex(sid, prev)
	delete(p.sessions, sid)
	delete(touched, sid)

	return sortedIDs(touched)
}

func (p *presence) unindex(sid uint64, pl *presencePlace) {
	for _, path := range pl.paths() {
		if m := p.byPath[path]; m != nil {
			delete(m, sid)
			if len(m) == 0 {
				delete(p.byPath, path)
			}
		}
	}
}

// neighbours adds every session on the place's screen.
func (p *presence) neighbours(pl *presencePlace, into map[uint64]struct{}) {
	if pl.screen == "" {
		return
	}
	for sid := range p.byPath[screenKey(pl.screen)] {
		into[sid] = struct{}{}
	}
}

// readable says whether the viewer may read everything the place has open:
// its container and every resource on it.
func (pl *presencePlace) readable(viewer auth.Identifiable, gate PresenceGate) bool {
	if gate == nil || viewer == nil {
		return true
	}
	if pl.container != "" && !gate(viewer, pl.container) {
		return false
	}
	for r := range pl.resources {
		if !gate(viewer, r) {
			return false
		}
	}
	return true
}

// view is the people on a session's screen as it is told them: one entry per
// person, editing when any of their sessions there is, and only those whose
// container and resources the viewer may read, so nobody learns who is on a
// screen by declaring its path. Ordered by ID.
func (p *presence) view(sid uint64, gate PresenceGate) (viewer *presencePlace, people []presencePerson) {
	p.l.RLock()
	me := p.sessions[sid]
	if me == nil {
		p.l.RUnlock()
		return nil, nil
	}

	near := map[uint64]struct{}{}
	p.neighbours(me, near)

	others := make([]*presencePlace, 0, len(near))
	for other := range near {
		if o := p.sessions[other]; o != nil && o.uid != me.uid && o.screen == me.screen {
			others = append(others, o)
		}
	}
	p.l.RUnlock()

	byUser := map[uint64]string{}
	for _, o := range others {
		if !o.readable(me.viewer, gate) {
			continue
		}
		if a, ok := byUser[o.uid]; !ok || a != presenceActivityEditing {
			byUser[o.uid] = o.activity
		}
	}

	people = make([]presencePerson, 0, len(byUser))
	for uid, activity := range byUser {
		people = append(people, presencePerson{ID: strconv.FormatUint(uid, 10), Activity: activity})
	}
	sort.Slice(people, func(i, j int) bool { return people[i].ID < people[j].ID })
	return me, people
}

// watchers is every session with the resource itself open, with its user,
// for addressing a change notice. A screen is not a watch.
func (p *presence) watchers(r string) map[uint64]uint64 {
	p.l.RLock()
	defer p.l.RUnlock()

	out := make(map[uint64]uint64)
	for sid := range p.byPath[r] {
		if pl := p.sessions[sid]; pl != nil {
			if _, ok := pl.resources[r]; ok {
				out[sid] = pl.uid
			}
		}
	}
	return out
}

func sortedIDs(m map[uint64]struct{}) []uint64 {
	out := make([]uint64, 0, len(m))
	for id := range m {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}
