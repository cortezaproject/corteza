package observability

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A dispatcher registered for one stream is gone once the stream is: neither
// held by the bus nor sent events.
func TestBusUnregister(t *testing.T) {
	bus := NewBus()
	a, b := NewSSEDispatcher(1), NewSSEDispatcher(1)
	bus.Register(a)
	bus.Register(b)

	bus.Unregister(a)
	require.Len(t, bus.dispatchers, 1)
	assert.Same(t, b, bus.dispatchers[0])

	bus.EmitEvent(AgentEvent{Event: "token", ConversationID: "1"})
	assert.Len(t, a.events, 0, "an unregistered dispatcher gets nothing")
	assert.Len(t, b.events, 1)

	bus.Unregister(a)
	assert.Len(t, bus.dispatchers, 1, "unregistering twice is harmless")
}
