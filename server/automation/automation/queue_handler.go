package automation

import (
	"context"
	"fmt"

	"github.com/crusttech/human/server/pkg/messagebus"
)

type (
	queueHandler struct {
		reg queueHandlerRegistry
	}

	// QueueWriteGuard refuses a write to a queue the caller may not write to
	QueueWriteGuard func(ctx context.Context, queue string) error
)

// queueWriteGuard is the guard a queue write passes; with none set, every
// write is refused
var queueWriteGuard QueueWriteGuard

// SetQueueWriteGuard wires the check a queue write step makes, as whoever the
// run executes as.
func SetQueueWriteGuard(g QueueWriteGuard) { queueWriteGuard = g }

func QueueHandler(reg queueHandlerRegistry) *queueHandler {
	h := &queueHandler{
		reg: reg,
	}

	h.register()
	return h
}

func (h queueHandler) write(ctx context.Context, args *queueWriteArgs) (err error) {
	if !args.hasQueue {
		return fmt.Errorf("could not send message to queue, queue missing")
	}

	if !args.hasPayload {
		return fmt.Errorf("could not send message to queue, payload missing")
	}

	if queueWriteGuard == nil {
		return fmt.Errorf("could not send message to queue %q, queue writes are not set up", args.Queue)
	}
	if err = queueWriteGuard(ctx, args.Queue); err != nil {
		return err
	}

	go func() {
		messagebus.Service().Push(args.Queue, []byte(args.payloadString))
	}()

	return nil
}
