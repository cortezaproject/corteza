package filter

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/eventbus"
	sysEvent "github.com/crusttech/human/server/system/service/event"
)

// TL;DR: a pushed connector event reaches every TAQ listening to it, even when
// one of them fails. Example: two TAQs listened to one webhook; the first one
// failed and the second never ran.
func TestEventDispatch_EveryTAQRuns(t *testing.T) {
	prev := eventbus.Service()
	bus := eventbus.New()
	eventbus.Set(bus)
	t.Cleanup(func() { eventbus.Set(prev) })

	h := &eventDispatch{}
	h.params.ConnectionID = 11
	h.params.ConfiguredConnectionID = 12
	h.params.EventType = "messageReceived"

	ev := sysEvent.ConnectionWebhookEvent(h.params.ConnectionID, 0, h.params.EventType, nil)
	on := []eventbus.HandlerRegOp{eventbus.On(ev.EventType()), eventbus.For(ev.ResourceType())}

	broken := errors.New(errors.KindAutomation, "Unable to parse range: Sheet1")
	bus.Register(func(context.Context, eventbus.Event) error { return broken }, on...)

	// Handlers run in no fixed order, so several healthy ones and many events
	// make sure the failing one comes first many times over.
	const events = 20
	ran := make([]int, 5)
	for i := range ran {
		bus.Register(func(context.Context, eventbus.Event) error { ran[i]++; return nil }, on...)
	}

	for range events {
		req := httptest.NewRequest("POST", "/", strings.NewReader(`{}`))
		err := h.Handler()(httptest.NewRecorder(), req)
		require.Same(t, broken, err, "the one failure comes back as it is")
	}

	for i, n := range ran {
		require.Equal(t, events, n, "healthy TAQ %d got every event", i)
	}
}
