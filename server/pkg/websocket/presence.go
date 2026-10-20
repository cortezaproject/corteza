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
	presenceMaxLabelLength    = 200
)

// How close two people are: on the same resource, in the same container (a
// namespace, a project) or only in the same section of the console.
const (
	presenceLevelSection   = "section"
	presenceLevelContainer = "container"
	presenceLevelResource  = "resource"
)

const (
	presenceActivityViewing = "viewing"
	presenceActivityEditing = "editing"
)

type (
	// presence is who is where: every identified session declares its place
	// (a section, a container, the resources on its screen, and how to name
	// what it shows) and each session is told who shares any of it. It lives
	// in the process with the sessions; nothing is stored.
	presence struct {
		l sync.RWMutex

		// session id => what it declared
		sessions map[uint64]*presencePlace

		// path => the sessions on it; a path is a resource, a container or
		// a section key
		byPath map[string]map[uint64]struct{}
	}

	// presencePlace is one session's declaration and who declared it.
	presencePlace struct {
		uid    uint64
		viewer auth.Identifiable

		section   string
		container string
		resources map[string]struct{}

		// the resource the screen is about, its heading, and whether the
		// person is changing it
		primary  string
		label    string
		activity string
	}

	// payloadPresence is what a client declares, replacing what it declared
	// before. Resources and the container are RBAC resource paths, the same
	// strings the action log records; the section is the console section's
	// key. The label is the screen's heading, the activity viewing or editing.
	payloadPresence struct {
		Resources []string `json:"resources"`
		Section   string   `json:"section,omitempty"`
		Container string   `json:"container,omitempty"`
		Label     string   `json:"label,omitempty"`
		Activity  string   `json:"activity,omitempty"`
	}

	// presencePeople is what each session is told whenever the people near
	// it change: everyone sharing its section, container or a resource, the
	// session's own user left out, closest first.
	presencePeople struct {
		People []presencePerson `json:"people"`
	}

	// presencePerson is one person near the viewer. ID is a string: a uint64
	// does not survive JSON in the browser. Resource and Label say what the
	// person has open and come only when the viewer is on it too or may read
	// it; Activity comes with them.
	presencePerson struct {
		ID       string `json:"id"`
		Name     string `json:"name,omitempty"`
		Level    string `json:"level"`
		Resource string `json:"resource,omitempty"`
		Label    string `json:"label,omitempty"`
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

func sectionKey(s string) string {
	return "section:" + s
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
	if len(d.Section) <= presenceMaxResourceLength {
		p.section = d.Section
	}
	if len(d.Container) <= presenceMaxResourceLength {
		p.container = d.Container
	}
	for _, r := range d.Resources {
		if r == "" || len(r) > presenceMaxResourceLength {
			continue
		}
		if p.primary == "" {
			p.primary = r
		}
		p.resources[r] = struct{}{}
		if len(p.resources) == presenceMaxResources {
			break
		}
	}
	if len(d.Label) <= presenceMaxLabelLength {
		p.label = d.Label
	}
	if d.Activity == presenceActivityEditing {
		p.activity = presenceActivityEditing
	}
	return p
}

// paths is every key a place is found under.
func (p *presencePlace) paths() []string {
	out := make([]string, 0, len(p.resources)+2)
	if p.section != "" {
		out = append(out, sectionKey(p.section))
	}
	if p.container != "" {
		out = append(out, p.container)
	}
	for r := range p.resources {
		out = append(out, r)
	}
	return out
}

func (p *presencePlace) same(o *presencePlace) bool {
	if o == nil || p.uid != o.uid || p.section != o.section || p.container != o.container ||
		p.primary != o.primary || p.label != o.label || p.activity != o.activity ||
		len(p.resources) != len(o.resources) {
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

// neighbours adds every session found under any of the place's paths.
func (p *presence) neighbours(pl *presencePlace, into map[uint64]struct{}) {
	for _, path := range pl.paths() {
		for sid := range p.byPath[path] {
			into[sid] = struct{}{}
		}
	}
}

// level is how close two places are, "" when they share nothing.
func level(a, b *presencePlace) string {
	for r := range a.resources {
		if _, ok := b.resources[r]; ok {
			return presenceLevelResource
		}
	}
	if a.container != "" && a.container == b.container {
		return presenceLevelContainer
	}
	if a.section != "" && a.section == b.section {
		return presenceLevelSection
	}
	return ""
}

var levelRank = map[string]int{
	presenceLevelSection:   1,
	presenceLevelContainer: 2,
	presenceLevelResource:  3,
}

// view is the people near a session as it is told them: one entry per
// person at the closest level any of their sessions shares, what they have
// open only when the viewer is on it too or the gate lets the viewer read
// it. Closest first, then by ID.
func (p *presence) view(sid uint64, gate PresenceGate) (viewer *presencePlace, people []presencePerson) {
	p.l.RLock()
	me := p.sessions[sid]
	if me == nil {
		p.l.RUnlock()
		return nil, nil
	}

	near := map[uint64]struct{}{}
	p.neighbours(me, near)

	type best struct {
		level string
		place *presencePlace
	}
	byUser := map[uint64]best{}
	for other := range near {
		o := p.sessions[other]
		if o == nil || o.uid == me.uid {
			continue
		}
		l := level(me, o)
		if l == "" {
			continue
		}
		if b, ok := byUser[o.uid]; !ok || levelRank[l] > levelRank[b.level] ||
			(l == b.level && o.activity == presenceActivityEditing && b.place.activity != presenceActivityEditing) {
			byUser[o.uid] = best{level: l, place: o}
		}
	}
	p.l.RUnlock()

	people = make([]presencePerson, 0, len(byUser))
	for uid, b := range byUser {
		person := presencePerson{ID: strconv.FormatUint(uid, 10), Level: b.level}
		o := b.place
		if o.primary != "" {
			shared := false
			if _, ok := me.resources[o.primary]; ok {
				shared = true
			}
			if shared || (gate != nil && me.viewer != nil && gate(me.viewer, o.primary)) {
				person.Resource = o.primary
				person.Label = o.label
				person.Activity = o.activity
			}
		}
		people = append(people, person)
	}
	sort.Slice(people, func(i, j int) bool {
		ri, rj := levelRank[people[i].Level], levelRank[people[j].Level]
		if ri != rj {
			return ri > rj
		}
		return people[i].ID < people[j].ID
	})
	return me, people
}

// watchers is every session with the resource itself open, with its user,
// for addressing a change notice. A container or section is not a watch.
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
