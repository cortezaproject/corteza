package websocket

import (
	"testing"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// A ping reaches every other person with the record open who may read the
// thread: never the sender's own tabs, never someone only nearby, never
// someone who may not read the comments.
func TestWebsocketTyping_relay(t *testing.T) {
	var (
		req = require.New(t)
		ws  = Server(zap.NewNop(), options.WebsocketOpt{}, nil)

		ana1 = &inbox{} // user 100, typing
		ana2 = &inbox{} // user 100, second tab on the record
		bo   = &inbox{} // user 200, on the record
		cy   = &inbox{} // user 300, same namespace, another record
		di   = &inbox{} // user 400, on the record, may not read the comments
	)
	ws.SetUserNamer(func(ids []uint64) map[uint64]string { return map[uint64]string{100: "Ana"} })
	ws.SetThreadGate(func(v auth.Identifiable, thread string) bool {
		return thread == "module/5" && v.Identity() != 400
	})
	for sid, s := range map[uint64]struct {
		uid uint64
		box *inbox
		on  string
	}{
		1: {100, ana1, "record/7"},
		2: {100, ana2, "record/7"},
		3: {200, bo, "record/7"},
		4: {300, cy, "record/8"},
		5: {400, di, "record/7"},
	} {
		ws.storeSession(s.box, s.uid, sid)
		ws.presence.set(sid, s.uid, auth.Authenticated(s.uid), at("compose", "ns/1", s.on))
	}

	ws.relayTyping(1, 100, auth.Authenticated(100), payloadTyping{Resource: "record/7", Thread: "module/5"})
	req.Equal([]string{`{"@type":"typing","@value":{"resource":"record/7","thread":"module/5","userID":"100","name":"Ana"}}`}, bo.msgs)
	req.Empty(ana1.msgs)
	req.Empty(ana2.msgs)
	req.Empty(cy.msgs)
	req.Empty(di.msgs)

	// A thread nobody may read is not passed on.
	bo.reset()
	ws.relayTyping(1, 100, auth.Authenticated(100), payloadTyping{Resource: "record/7", Thread: "module/6"})
	req.Empty(bo.msgs)
}

// The sender must have the resource open itself: naming a record is no way
// to reach the people on it.
func TestWebsocketTyping_senderMustBeOnIt(t *testing.T) {
	var (
		req = require.New(t)
		ws  = Server(zap.NewNop(), options.WebsocketOpt{}, nil)
		bo  = &inbox{}
	)
	ws.SetThreadGate(func(auth.Identifiable, string) bool { return true })
	ws.storeSession(&inbox{}, 100, 1)
	ws.storeSession(bo, 200, 2)
	ws.presence.set(1, 100, auth.Authenticated(100), at("compose", "ns/1", "record/8"))
	ws.presence.set(2, 200, auth.Authenticated(200), at("compose", "ns/1", "record/7"))

	ws.relayTyping(1, 100, auth.Authenticated(100), payloadTyping{Resource: "record/7", Thread: "module/5"})
	req.Empty(bo.msgs)

	// Without a gate nothing is passed on.
	ws.SetThreadGate(nil)
	ws.presence.set(1, 100, auth.Authenticated(100), at("compose", "ns/1", "record/7"))
	ws.relayTyping(1, 100, auth.Authenticated(100), payloadTyping{Resource: "record/7", Thread: "module/5"})
	req.Empty(bo.msgs)
}

// A session may send a few typing messages at once, stops included, then
// one a second: a ping, a stop and a ping again pass, a flood does not.
func TestWebsocketTyping_paced(t *testing.T) {
	var (
		req = require.New(t)
		ws  = Server(zap.NewNop(), options.WebsocketOpt{}, nil)
		bo  = &inbox{}
	)
	ws.SetThreadGate(func(auth.Identifiable, string) bool { return true })
	ws.storeSession(&inbox{}, 100, 1)
	ws.storeSession(bo, 200, 2)
	ws.presence.set(1, 100, auth.Authenticated(100), at("compose", "ns/1", "record/7"))
	ws.presence.set(2, 200, auth.Authenticated(200), at("compose", "ns/1", "record/7"))

	ping := payloadTyping{Resource: "record/7", Thread: "module/5"}
	stop := payloadTyping{Resource: "record/7", Thread: "module/5", Stop: true}
	for _, d := range []payloadTyping{ping, stop, ping, ping, ping, stop} {
		ws.relayTyping(1, 100, auth.Authenticated(100), d)
	}
	req.Len(bo.msgs, typingBurst)
	req.Contains(bo.msgs[1], `"stop":true`)

	a := ws.typing.allowed[1]
	a.at = a.at.Add(-typingRefill)
	ws.typing.allowed[1] = a
	ws.relayTyping(1, 100, auth.Authenticated(100), ping)
	ws.relayTyping(1, 100, auth.Authenticated(100), ping)
	req.Len(bo.msgs, typingBurst+1)
}
