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

func at(section, container string, resources ...string) payloadPresence {
	return payloadPresence{Section: section, Container: container, Resources: resources}
}

func TestPresence_levels(t *testing.T) {
	req := require.New(t)
	p := newPresence()
	ana, bo := auth.Authenticated(100), auth.Authenticated(200)

	// Alone: Ana's own session is the only one to tell, and nobody is near.
	req.Equal([]uint64{1}, p.set(1, 100, ana, at("compose", "ns/1", "module/1")))
	_, people := p.view(1, nil)
	req.Empty(people)

	// Declaring the same place again changes nothing.
	req.Nil(p.set(1, 100, ana, at("compose", "ns/1", "module/1")))

	// Bo elsewhere in compose: both are told, at section level.
	req.Equal([]uint64{1, 2}, p.set(2, 200, bo, at("compose", "ns/2", "module/9")))
	_, people = p.view(1, nil)
	req.Equal([]presencePerson{{ID: "200", Level: presenceLevelSection}}, people)

	// Bo in Ana's namespace, on another module: container level.
	p.set(2, 200, bo, at("compose", "ns/1", "module/2"))
	_, people = p.view(1, nil)
	req.Equal(presenceLevelContainer, people[0].Level)

	// Bo on Ana's module: resource level, with what he has open and how.
	p.set(2, 200, bo, payloadPresence{Section: "compose", Container: "ns/1", Resources: []string{"module/1"}, Label: "Ticket", Activity: "editing"})
	_, people = p.view(1, nil)
	req.Equal([]presencePerson{{ID: "200", Level: presenceLevelResource, Resource: "module/1", Label: "Ticket", Activity: "editing"}}, people)

	// Bo leaves for another section: nobody is near any more, and Ana is told.
	req.Equal([]uint64{1, 2}, p.set(2, 200, bo, at("admin", "")))
	_, people = p.view(1, nil)
	req.Empty(people)

	// A second tab of Ana's is not somebody else.
	p.set(3, 100, ana, at("compose", "ns/1", "module/1"))
	_, people = p.view(1, nil)
	req.Empty(people)

	// Clearing a session tells the ones that were near it.
	req.Equal([]uint64{1}, p.clear(3))
	req.Nil(p.clear(3))
}

// A person is reported once, at the closest level any of their tabs shares.
func TestPresence_closestTabWins(t *testing.T) {
	req := require.New(t)
	p := newPresence()
	ana, bo := auth.Authenticated(100), auth.Authenticated(200)

	p.set(1, 100, ana, at("compose", "ns/1", "module/1"))
	p.set(2, 200, bo, at("compose", "ns/2"))
	p.set(3, 200, bo, at("compose", "ns/1", "module/1"))

	_, people := p.view(1, nil)
	req.Len(people, 1)
	req.Equal(presenceLevelResource, people[0].Level)
}

// What somebody has open reaches a viewer on it too, or one the gate lets
// read it; anybody else hears only that the person is near.
func TestPresence_gate(t *testing.T) {
	req := require.New(t)
	p := newPresence()
	ana, bo := auth.Authenticated(100), auth.Authenticated(200)

	p.set(1, 100, ana, at("compose", "ns/1", "module/1"))
	p.set(2, 200, bo, payloadPresence{Section: "compose", Container: "ns/1", Resources: []string{"record/7"}, Label: "Salary review", Activity: "editing"})

	_, people := p.view(1, nil)
	req.Equal([]presencePerson{{ID: "200", Level: presenceLevelContainer}}, people)

	deny := func(auth.Identifiable, string) bool { return false }
	_, people = p.view(1, deny)
	req.Equal([]presencePerson{{ID: "200", Level: presenceLevelContainer}}, people)

	var asked []string
	allow := func(v auth.Identifiable, r string) bool {
		asked = append(asked, r)
		return v.Identity() == 100 && r == "record/7"
	}
	_, people = p.view(1, allow)
	req.Equal([]presencePerson{{ID: "200", Level: presenceLevelContainer, Resource: "record/7", Label: "Salary review", Activity: "editing"}}, people)
	req.Equal([]string{"record/7"}, asked)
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

	pl := place(1, nil, payloadPresence{Section: long, Container: long, Resources: append([]string{"", long}, many...), Label: strings.Repeat("y", presenceMaxLabelLength+1), Activity: "dancing"})
	req.Empty(pl.section)
	req.Empty(pl.container)
	req.Len(pl.resources, presenceMaxResources)
	req.Equal("rA", pl.primary)
	req.Empty(pl.label)
	req.Equal(presenceActivityViewing, pl.activity)
}

// Every session near a change is told who is near it now, the declaring one
// included, each its own view; a session elsewhere hears nothing.
func TestWebsocketPresence_tell(t *testing.T) {
	var (
		req = require.New(t)
		ws  = Server(zap.NewNop(), options.WebsocketOpt{}, nil)

		ana = &inbox{} // user 100
		bo  = &inbox{} // user 200
		cy  = &inbox{} // user 300, another section
	)
	ws.SetUserNamer(func(ids []uint64) map[uint64]string {
		return map[uint64]string{100: "Ana", 200: "Bo Kranjc"}
	})
	ws.storeSession(ana, 100, 1)
	ws.storeSession(bo, 200, 2)
	ws.storeSession(cy, 300, 3)

	ws.setPresence(1, 100, auth.Authenticated(100), at("compose", "ns/1", "module/1"))
	ws.setPresence(3, 300, auth.Authenticated(300), at("admin", ""))
	req.Empty(ana.people(t))
	ana.reset()
	cy.reset()

	ws.setPresence(2, 200, auth.Authenticated(200), at("compose", "ns/1", "module/1"))
	req.Equal([]presencePerson{{ID: "200", Name: "Bo Kranjc", Level: presenceLevelResource, Resource: "module/1", Activity: "viewing"}}, ana.people(t))
	req.Equal([]presencePerson{{ID: "100", Name: "Ana", Level: presenceLevelResource, Resource: "module/1", Activity: "viewing"}}, bo.people(t))
	req.Empty(cy.msgs)

	// Bo opening a second resource changes nothing Ana or Bo is told, so
	// neither is told again.
	ana.reset()
	bo.reset()
	ws.setPresence(2, 200, auth.Authenticated(200), at("compose", "ns/1", "module/1", "module/2"))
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
// the actor's own, never one only in its container or section.
func TestWebsocketSendToWatchers(t *testing.T) {
	var (
		req = require.New(t)
		ws  = Server(zap.NewNop(), options.WebsocketOpt{}, nil)

		ana1 = &inbox{} // user 100, first tab
		ana2 = &inbox{} // user 100, second tab
		bo   = &inbox{} // user 200
		cy   = &inbox{} // user 300, same namespace, another module
	)

	ws.storeSession(ana1, 100, 1)
	ws.storeSession(ana2, 100, 2)
	ws.storeSession(bo, 200, 3)
	ws.storeSession(cy, 300, 4)
	ws.presence.set(1, 100, nil, at("compose", "module/1", "module/1"))
	ws.presence.set(2, 100, nil, at("compose", "ns/1", "module/1"))
	ws.presence.set(3, 200, nil, at("compose", "ns/1", "module/1"))
	ws.presence.set(4, 300, nil, at("compose", "module/1", "module/9"))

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
// no way to learn who has it open or what it is called.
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

	ws.setPresence(1, 100, auth.Authenticated(100), payloadPresence{Section: "compose", Container: "ns/secret", Resources: []string{"record/7"}, Label: "Salary review"})
	ws.setPresence(2, 200, auth.Authenticated(200), at("compose", "ns/secret", "record/7"))

	req.Empty(ws.presence.watchers("record/7")[2])
	req.Empty(ws.presence.sessions[2].container)
	req.Equal([]presencePerson{{ID: "100", Level: presenceLevelSection}}, bo.people(t))
}
