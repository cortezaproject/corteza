package manager

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/automation_exec/types"
)

// nestHandler starts another run of the same executable and waits for it,
// as a TAQ whose record save fires another TAQ does, until depth runs deep
type nestHandler struct {
	rm      *runtimeManager
	exeID   func() types.Executable
	runs    atomic.Int32
	depth   int32
	refused atomic.Value
}

func (h *nestHandler) ExecN(ctx context.Context, _ *types.ExecRequest) (types.ExecResponse, error) {
	if h.runs.Add(1) >= h.depth {
		return nil, nil
	}

	child, err := h.rm.StartEntry(ctx, h.exeID().ID, 1, types.ExecutionParams{Wait: true})
	if err != nil {
		h.refused.Store(err)
		return nil, err
	}

	select {
	case <-child.Done:
		return nil, child.Err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func nestedRM(t *testing.T, depth int32, maxDepth int) (*runtimeManager, *nestHandler, types.Executable) {
	t.Helper()
	exec := singleStepExec()
	h := &nestHandler{depth: depth, exeID: func() types.Executable { return exec }}
	exec.Steps[0].Handler = h

	rm := newRM(t, &mockRegistry{exec: exec}, &mockLedger{}, &mockGovernor{}, Config{
		MaxConcurrent: 1,
		SlotTimeout:   time.Second,
		MaxDepth:      maxDepth,
	})
	h.rm = rm
	return rm, h, exec
}

// TL;DR: A run started inside a run that waits for it runs at once, in its
// parent's slot.
// Example: with one slot, a TAQ saves a record that fires a second TAQ, which
// saves one that fires a third — all three finish, none waits for a slot.
func TestNested_WaitedRunUsesItsParentsSlot(t *testing.T) {
	rm, h, exec := nestedRM(t, 3, 0)

	root, err := rm.StartEntry(context.Background(), exec.ID, 1, types.ExecutionParams{})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}

	select {
	case <-root.Done:
	case <-time.After(900 * time.Millisecond):
		t.Fatal("the nested runs waited for a slot")
	}
	if root.Err != nil {
		t.Fatalf("want the chain to complete, got %v", root.Err)
	}
	if n := h.runs.Load(); n != 3 {
		t.Fatalf("want 3 runs, got %d", n)
	}
}

// TL;DR: Runs that keep starting one another stop at the call stack limit.
// Example: a TAQ updates a record that fires itself; the 4th start is refused
// and every run in the chain fails.
func TestNested_DepthIsLimited(t *testing.T) {
	rm, h, exec := nestedRM(t, 100, 4)

	root, err := rm.StartEntry(context.Background(), exec.ID, 1, types.ExecutionParams{})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	waitDone(t, root.Done)

	if n := h.runs.Load(); n != 4 {
		t.Fatalf("want 4 runs before the limit, got %d", n)
	}
	refused, _ := h.refused.Load().(error)
	if !errors.Is(refused, ErrCallStackExceeded) {
		t.Fatalf("want the 5th start refused for depth, got %v", refused)
	}
	if root.Err == nil {
		t.Fatal("want the root run to fail")
	}
}

// TL;DR: A run started inside another that does not wait for it queues for a
// slot of its own.
func TestNested_UnwaitedRunQueues(t *testing.T) {
	exec := singleStepExec()
	rm := newRM(t, &mockRegistry{exec: exec}, &mockLedger{}, &mockGovernor{}, Config{MaxConcurrent: 1, SlotTimeout: time.Minute})

	var child atomic.Pointer[RuntimeEntry]
	release := make(chan struct{})
	exec.Steps[0].Handler = handlerFunc(func(ctx context.Context) error {
		if child.Load() != nil {
			return nil
		}
		e, err := rm.StartEntry(ctx, exec.ID, 1, types.ExecutionParams{})
		if err != nil {
			return err
		}
		child.Store(e)
		<-release
		return nil
	})
	rm.registry = &mockRegistry{exec: exec}

	root, err := rm.StartEntry(context.Background(), exec.ID, 1, types.ExecutionParams{})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if !waitFor(func() bool { return child.Load() != nil }) {
		t.Fatal("the child run was never started")
	}

	select {
	case <-child.Load().Started:
		t.Fatal("the child took a slot its parent holds")
	case <-time.After(50 * time.Millisecond):
	}

	close(release)
	waitDone(t, root.Done)
	waitDone(t, child.Load().Done)
}

type handlerFunc func(ctx context.Context) error

func (f handlerFunc) ExecN(ctx context.Context, _ *types.ExecRequest) (types.ExecResponse, error) {
	return nil, f(ctx)
}

func waitFor(cond func() bool) bool {
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return true
		}
		time.Sleep(time.Millisecond)
	}
	return false
}
