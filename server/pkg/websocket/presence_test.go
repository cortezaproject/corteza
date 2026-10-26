package websocket

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// inbox keeps every message a session is written, one per write.
type inbox struct{ msgs []string }

func (b *inbox) Write(p []byte) (int, error) {
	b.msgs = append(b.msgs, string(p))
	return len(p), nil
}

func (b *inbox) reset() { b.msgs = nil }

// people is the last presence message's people, nil when none came.
func (b *inbox) people(t *testing.T) []presencePerson {
	for i := len(b.msgs) - 1; i >= 0; i-- {
		var m struct {
			Type  string         `json:"@type"`
			Value presencePeople `json:"@value"`
		}
		require.NoError(t, json.Unmarshal([]byte(b.msgs[i]), &m))
		if m.Type == payloadTypePresence {
			return m.Value.People
		}
	}
	return nil
}

func at(screen, container string, resources ...string) payloadPresence {
	return payloadPresence{Screen: screen, Container: container, Resources: resources}
}

func TestPresence_sameScreen(t *testing.T) {
	req := require.New(t)
	p := newPresence()
	ana, bo := auth.Authenticated(100), auth.Authenticated(200)

	// Alone: Ana's own session is the only one to tell, and nobody is near.
	req.Equal([]uint64{1}, p.set(1, 100, ana, at("/compose/ns/a/pages/1", "ns/1")))
	_, people := p.view(1, nil)
	req.Empty(people)

	// Declaring the same place again changes nothing.
	req.Nil(p.set(1, 100, ana, at("/compose/ns/a/pages/1", "ns/1")))

	// Bo on another screen of the same namespace is not near, and Ana is
	// not told anything.
	req.Equal([]uint64{2}, p.set(2, 200, bo, at("/compose/ns/a/pages/2", "ns/1")))
	_, people = p.view(1, nil)
	req.Empty(people)

	// Bo on Ana's screen: both are told, with how he is there.
	req.Equal([]uint64{1, 2}, p.set(2, 200, bo, payloadPresence{Screen: "/compose/ns/a/pages/1", Container: "ns/1", Activity: "editing"}))
	_, people = p.view(1, nil)
	req.Equal([]presencePerson{{ID: "200", Activity: "editing"}}, people)

	// The same resource on another screen is not the same page.
	p.set(1, 100, ana, at("/compose/ns/a/pages/1/records/7", "ns/1", "record/7"))
	p.set(2, 200, bo, at("/compose/ns/a/admin/records/7", "ns/1", "record/7"))
	_, people = p.view(1, nil)
	req.Empty(people)

	// A second tab of Ana's is not somebody else.
	p.set(3, 100, ana, at("/compose/ns/a/pages/1/records/7", "ns/1", "record/7"))
	_, people = p.view(1, nil)
	req.Empty(people)

	// Clearing a session tells the ones that were near it.
	req.Equal([]uint64{1}, p.clear(3))
	req.Nil(p.clear(3))
}

// A person is reported once, editing when any of their tabs on the screen is.
func TestPresence_editingTabWins(t *testing.T) {
	req := require.New(t)
	p := newPresence()
	ana, bo := auth.Authenticated(100), auth.Authenticated(200)

	p.set(1, 100, ana, at("/r/7", "", "record/7"))
	p.set(2, 200, bo, at("/r/7", "", "record/7"))
	p.set(3, 200, bo, payloadPresence{Screen: "/r/7", Resources: []string{"record/7"}, Activity: "editing"})

	_, people := p.view(1, nil)
	req.Equal([]presencePerson{{ID: "200", Activity: "editing"}}, people)
}

// Somebody on the viewer's screen is told only when the viewer may read
// their container and everything they have open: declaring a screen's path
// is no way to learn who is on it.
func TestPresence_gate(t *testing.T) {
	req := require.New(t)
	p := newPresence()
	ana, bo := auth.Authenticated(100), auth.Authenticated(200)

	p.set(1, 100, ana, at("/r/7", "ns/1"))
	p.set(2, 200, bo, at("/r/7", "ns/1", "record/7"))

	var asked []string
	gate := func(allowed ...string) PresenceGate {
		return func(v auth.Identifiable, r string) bool {
			asked = append(asked, r)
			for _, a := range allowed {
				if a == r {
					return true
				}
			}
			return false
		}
	}

	_, people := p.view(1, gate("ns/1"))
	req.Empty(people)

	_, people = p.view(1, gate("record/7"))
	req.Empty(people)

	asked = nil
	_, people = p.view(1, gate("ns/1", "record/7"))
	req.Equal([]presencePerson{{ID: "200", Activity: "viewing"}}, people)
	req.ElementsMatch([]string{"ns/1", "record/7"}, asked)
}

// Over-long values are dropped, the resources capped, an unknown activity
// read as viewing.
func TestPresence_limits(t *testing.T) {
	req := require.New(t)
	long := strings.Repeat("x", presenceMaxResourceLength+1)
	many := make([]string, presenceMaxResources+5)
	for i := range many {
		many[i] = "r" + string(rune('A'+i))
	}

	pl := place(1, nil, payloadPresence{Screen: long, Container: long, Resources: append([]string{"", long}, many...), Activity: "dancing"})
	req.Empty(pl.screen)
	req.Empty(pl.container)
	req.Len(pl.resources, presenceMaxResources)
	req.Equal(presenceActivityViewing, pl.activity)
}

// Every session on a changed screen is told who is there now, the declaring
// one included, each its own view; a session elsewhere hears nothing.
func TestWebsocketPresence_tell(t *testing.T) {
	var (
		req = require.New(t)
		ws  = Server(zap.NewNop(), options.WebsocketOpt{}, nil)

		ana = &inbox{} // user 100
		bo  = &inbox{} // user 200
		cy  = &inbox{} // user 300, another screen
	)
	ws.SetUserNamer(func(ids []uint64) map[uint64]string {
		return map[uint64]string{100: "Ana", 200: "Bo Kranjc"}
	})
	ws.storeSession(ana, 100, 1)
	ws.storeSession(bo, 200, 2)
	ws.storeSession(cy, 300, 3)

	ws.setPresence(1, 100, auth.Authenticated(100), at("/m/1", "ns/1", "module/1"))
	ws.setPresence(3, 300, auth.Authenticated(300), at("/admin", ""))
	req.Empty(ana.people(t))
	ana.reset()
	cy.reset()

	ws.setPresence(2, 200, auth.Authenticated(200), at("/m/1", "ns/1", "module/1"))
	req.Equal([]presencePerson{{ID: "200", Name: "Bo Kranjc", Activity: "viewing"}}, ana.people(t))
	req.Equal([]presencePerson{{ID: "100", Name: "Ana", Activity: "viewing"}}, bo.people(t))
	req.Empty(cy.msgs)

	// Bo opening a second resource changes nothing Ana or Bo is told, so
	// neither is told again.
	ana.reset()
	bo.reset()
	ws.setPresence(2, 200, auth.Authenticated(200), at("/m/1", "ns/1", "module/1", "module/2"))
	req.Empty(ana.msgs)
	req.Empty(bo.msgs)

	// Bo's session goes away: Ana hears she is alone, Cy still hears nothing.
	ana.reset()
	ws.RemoveSession(&session{id: 2, identity: auth.Authenticated(200)})
	req.Len(ana.msgs, 1)
	req.Empty(ana.people(t))
	req.Empty(cy.msgs)
}

// A change notice reaches the sessions with the resource itself open, never
// the actor's own, never one only on the same screen.
func TestWebsocketSendToWatchers(t *testing.T) {
	var (
		req = require.New(t)
		ws  = Server(zap.NewNop(), options.WebsocketOpt{}, nil)

		ana1 = &inbox{} // user 100, first tab
		ana2 = &inbox{} // user 100, second tab
		bo   = &inbox{} // user 200
		cy   = &inbox{} // user 300, same screen, another module
	)

	ws.storeSession(ana1, 100, 1)
	ws.storeSession(ana2, 100, 2)
	ws.storeSession(bo, 200, 3)
	ws.storeSession(cy, 300, 4)
	ws.presence.set(1, 100, nil, at("/m/1", "ns/1", "module/1"))
	ws.presence.set(2, 100, nil, at("/m/1", "ns/1", "module/1"))
	ws.presence.set(3, 200, nil, at("/m/1", "ns/1", "module/1"))
	ws.presence.set(4, 300, nil, at("/m/1", "ns/1", "module/9"))

	req.NoError(ws.SendToWatchers("module/1", "resource.changed", "by bo", 200))
	req.Equal([]string{`{"@type":"resource.changed","@value":"by bo"}`}, ana1.msgs)
	req.Equal([]string{`{"@type":"resource.changed","@value":"by bo"}`}, ana2.msgs)
	req.Empty(bo.msgs)
	req.Empty(cy.msgs)
}

// Names are asked of the namer once and kept: presence names the same
// people on every move.
func TestWebsocketNames_cached(t *testing.T) {
	req := require.New(t)
	ws := Server(zap.NewNop(), options.WebsocketOpt{}, nil)
	calls := 0
	ws.SetUserNamer(func(ids []uint64) map[uint64]string {
		calls++
		return map[uint64]string{200: "Bo"}
	})

	req.Equal(map[string]string{"200": "Bo"}, ws.Names([]uint64{200, 300}))
	req.Equal(map[string]string{"200": "Bo"}, ws.Names([]uint64{200, 300}))
	req.Equal(1, calls)

	ws.namesTTL = 0
	ws.Names([]uint64{200})
	req.Equal(2, calls)
}

// A declaration keeps only what the declarer may read: naming a resource is
// no way to watch it, and somebody on the same screen with something the
// viewer may not read is not told about.
func TestWebsocketPresence_declareReadableOnly(t *testing.T) {
	var (
		req = require.New(t)
		ws  = Server(zap.NewNop(), options.WebsocketOpt{}, nil)
		ana = &inbox{}
		bo  = &inbox{}
	)
	ws.SetPresenceGate(func(v auth.Identifiable, r string) bool {
		return v.Identity() == 100 || r != "record/7" && r != "ns/secret"
	})
	ws.storeSession(ana, 100, 1)
	ws.storeSession(bo, 200, 2)

	ws.setPresence(1, 100, auth.Authenticated(100), at("/r/7", "ns/secret", "record/7"))
	ws.setPresence(2, 200, auth.Authenticated(200), at("/r/7", "ns/secret", "record/7"))

	req.Empty(ws.presence.watchers("record/7")[2])
	req.Empty(ws.presence.sessions[2].container)
	req.Empty(bo.people(t))
	req.Equal([]presencePerson{{ID: "200", Activity: "viewing"}}, ana.people(t))
}
