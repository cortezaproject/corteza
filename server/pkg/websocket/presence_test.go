package websocket

import (
	"bytes"
	"testing"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestPresence_setAndClear(t *testing.T) {
	req := require.New(t)
	p := newPresence()

	// A first declaration changes every resource named.
	req.Equal([]string{"a", "b"}, p.set(1, 100, []string{"b", "a"}))
	req.Equal([]string{"100"}, p.users("a"))

	// Declaring the same set again changes nothing.
	req.Empty(p.set(1, 100, []string{"a", "b"}))

	// Another person on one of them changes that one.
	req.Equal([]string{"a"}, p.set(2, 200, []string{"a"}))
	req.Equal([]string{"100", "200"}, p.users("a"))

	// A second tab of the same person changes nothing for the others.
	req.Empty(p.set(3, 100, []string{"a"}))
	req.Equal([]string{"100", "200"}, p.users("a"))

	// Moving on: the first tab leaves a and b; a keeps user 100 through tab 3.
	req.Equal([]string{"b", "c"}, p.set(1, 100, []string{"c"}))
	req.Equal([]string{"100", "200"}, p.users("a"))
	req.Empty(p.users("b"))

	// Closing the last tab of a person removes them.
	req.Equal([]string{"a"}, p.clear(2))
	req.Equal([]string{"100"}, p.users("a"))
	req.Empty(p.clear(2))

	// Empty and over-long names are ignored; the count is capped.
	long := make([]byte, presenceMaxResourceLength+1)
	for i := range long {
		long[i] = 'x'
	}
	req.Empty(p.set(4, 400, []string{"", string(long)}))
	many := make([]string, presenceMaxResources+5)
	for i := range many {
		many[i] = "r" + string(rune('A'+i))
	}
	req.Len(p.set(5, 500, many), presenceMaxResources)
}

// Every session on a resource hears who is on it when that changes — the one
// declaring included — and nobody else does.
func TestWebsocketPresence_broadcast(t *testing.T) {
	var (
		req = require.New(t)
		ws  = Server(zap.NewNop(), options.WebsocketOpt{}, nil)

		ana1 = &bytes.Buffer{} // user 100, first tab
		ana2 = &bytes.Buffer{} // user 100, second tab
		bo   = &bytes.Buffer{} // user 200
		cy   = &bytes.Buffer{} // user 300, elsewhere
	)

	ws.storeSession(ana1, 100, 1)
	ws.storeSession(ana2, 100, 2)
	ws.storeSession(bo, 200, 3)
	ws.storeSession(cy, 300, 4)

	ws.setPresence(1, 100, []string{"module/1"})
	req.Equal(`{"@type":"presence","@value":{"resource":"module/1","users":["100"]}}`, ana1.String())
	req.Empty(bo.String())
	req.Empty(cy.String())

	ana1.Reset()
	ws.setPresence(3, 200, []string{"module/1"})
	both := `{"@type":"presence","@value":{"resource":"module/1","users":["100","200"]}}`
	req.Equal(both, ana1.String())
	req.Equal(both, bo.String())
	req.Empty(cy.String())

	// Ana's second tab joins: nothing changes for anyone.
	ana1.Reset()
	bo.Reset()
	ws.setPresence(2, 100, []string{"module/1"})
	req.Empty(ana1.String())
	req.Empty(ana2.String())
	req.Empty(bo.String())

	// Bo's session goes away: Ana's tabs hear it, Cy still hears nothing.
	ws.RemoveSession(&session{id: 3, identity: auth.Authenticated(200)})
	alone := `{"@type":"presence","@value":{"resource":"module/1","users":["100"]}}`
	req.Equal(alone, ana1.String())
	req.Equal(alone, ana2.String())
	req.Empty(cy.String())
	req.Empty(ws.presence.sessions("module/1")[3])
}

// A change to a resource reaches the sessions watching it, never the actor's
// own and never a session elsewhere.
func TestWebsocketSendToWatchers(t *testing.T) {
	var (
		req = require.New(t)
		ws  = Server(zap.NewNop(), options.WebsocketOpt{}, nil)

		ana1 = &bytes.Buffer{} // user 100, first tab
		ana2 = &bytes.Buffer{} // user 100, second tab
		bo   = &bytes.Buffer{} // user 200
		cy   = &bytes.Buffer{} // user 300, elsewhere
	)

	ws.storeSession(ana1, 100, 1)
	ws.storeSession(ana2, 100, 2)
	ws.storeSession(bo, 200, 3)
	ws.storeSession(cy, 300, 4)
	ws.presence.set(1, 100, []string{"module/1"})
	ws.presence.set(2, 100, []string{"module/1"})
	ws.presence.set(3, 200, []string{"module/1"})
	ws.presence.set(4, 300, []string{"module/9"})

	req.NoError(ws.SendToWatchers("module/1", "resource.changed", "by bo", 200))
	req.Equal(`{"@type":"resource.changed","@value":"by bo"}`, ana1.String())
	req.Equal(`{"@type":"resource.changed","@value":"by bo"}`, ana2.String())
	req.Empty(bo.String())
	req.Empty(cy.String())

	req.NoError(ws.SendToWatchers("module/7", "resource.changed", "nobody there", 0))
	req.Empty(cy.String())
}

// With a namer, a presence broadcast names the people beside their IDs, so
// a viewer who may not look users up still knows who is here.
func TestWebsocketPresence_names(t *testing.T) {
	var (
		req = require.New(t)
		ws  = Server(zap.NewNop(), options.WebsocketOpt{}, nil)
		ana = &bytes.Buffer{}
	)
	ws.SetUserNamer(func(ids []uint64) map[uint64]string {
		out := map[uint64]string{}
		for _, id := range ids {
			if id == 200 {
				out[id] = "Bo Kranjc"
			}
		}
		return out
	})
	ws.storeSession(ana, 100, 1)
	ws.storeSession(&bytes.Buffer{}, 200, 2)

	ws.setPresence(1, 100, []string{"module/1"})
	ana.Reset()
	ws.setPresence(2, 200, []string{"module/1"})
	req.Equal(`{"@type":"presence","@value":{"resource":"module/1","users":["100","200"],"names":{"200":"Bo Kranjc"}}}`, ana.String())
}
