package automation

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

// TL;DR: a queue write step is refused when the guard refuses it, and when
// no guard is set up at all.
func TestQueueWriteStepPassesTheGuard(t *testing.T) {
	defer SetQueueWriteGuard(queueWriteGuard)

	h := queueHandler{}
	args := &queueWriteArgs{hasQueue: true, Queue: "orders", hasPayload: true, payloadString: "hello"}

	SetQueueWriteGuard(nil)
	require.Error(t, h.write(context.Background(), args))

	refused := errors.New("not allowed to write to queue \"orders\"")
	var asked string
	SetQueueWriteGuard(func(_ context.Context, queue string) error {
		asked = queue
		return refused
	})
	require.ErrorIs(t, h.write(context.Background(), args), refused)
	require.Equal(t, "orders", asked)
}
