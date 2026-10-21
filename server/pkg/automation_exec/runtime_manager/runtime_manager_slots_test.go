package manager

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/automation_exec/runtime"
	"github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/id"
)

// TL;DR: With MaxConcurrent=1, a second Start queues and only runs after the first finishes.
// Example: a limited deployment allows only one automation run at a time — concurrent triggers wait their turn.
func TestSlotEnforcement_SecondStartWaitsForFirst(t *testing.T) {
	release := make(chan struct{})
	exec := types.Executable{
		ID:       id.MustNumID(id.Next()),
		Revision: 1,
		Steps: []types.Step{
			{ID: id.MustNumID(id.Next()), Handle: "block", Kind: "action", Handler: &blockHandler{release: release}},
		},
	}
	rm := newRM(t, &mockRegistry{exec: exec}, &mockLedger{}, &mockGovernor{}, Config{
		MaxConcurrent: 1,
		SlotTimeout:   5 * time.Second,
	})
	ctx := context.Background()

	eid1, err := rm.Start(ctx, exec.ID, 1, types.ExecutionParams{})
	if err != nil {
		t.Fatalf("first Start: %v", err)
	}

	e1, err := rm.Get(eid1)
	if err != nil {
		t.Fatalf("Get first: %v", err)
	}

	select {
	case <-e1.Started:
	case <-time.After(3 * time.Second):
		t.Fatal("first execution never started")
	}

	eid2, err := rm.Start(ctx, exec.ID, 1, types.ExecutionParams{})
	if err != nil {
		t.Fatalf("second Start: %v", err)
	}

	// Second must not have started while first holds the slot
	if e2, _ := rm.Get(eid2); e2 != nil {
		select {
		case <-e2.Started:
			t.Error("second execution started while first still holds the slot")
		default:
		}
	}

	close(release)
	waitDone(t, e1.Done)

	// Second should eventually start and complete
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if e2, err := rm.Get(eid2); err == nil {
			waitDone(t, e2.Done)
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// gaugeHandler blocks until released and keeps the most runs it saw at once.
type gaugeHandler struct {
	release <-chan struct{}
	cur     atomic.Int32
	max     atomic.Int32
}

func (g *gaugeHandler) ExecN(context.Context, *types.ExecRequest) (types.ExecResponse, error) {
	n := g.cur.Add(1)
	for m := g.max.Load(); n > m && !g.max.CompareAndSwap(m, n); m = g.max.Load() {
	}
	<-g.release
	g.cur.Add(-1)
	return nil, nil
}

func gaugeExec(g *gaugeHandler) types.Executable {
	return types.Executable{ID: id.MustNumID(id.Next()), Revision: 1, Steps: []types.Step{
		{ID: id.MustNumID(id.Next()), Handle: "gauge", Kind: "action", Handler: g},
	}}
}

func startWait(t *testing.T, rm *runtimeManager, exec types.Executable) *RuntimeEntry {
	t.Helper()
	eid, err := rm.Start(context.Background(), exec.ID, 1, types.ExecutionParams{})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	e, err := rm.Get(eid)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	return e
}

// TL;DR: A queued run that times out waiting for a slot leaves the running run's slot alone.
// Example: with one slot busy, a run gives up after the slot timeout; the next run still waits its turn.
func TestSlotTimeout_KeepsRunningSlot(t *testing.T) {
	release := make(chan struct{})
	g := &gaugeHandler{release: release}
	exec := gaugeExec(g)
	rm := newRM(t, &mockRegistry{exec: exec}, &mockLedger{}, &mockGovernor{}, Config{MaxConcurrent: 1, SlotTimeout: 100 * time.Millisecond})

	first := startWait(t, rm, exec)
	<-first.Started

	timedOut := startWait(t, rm, exec)
	waitDone(t, timedOut.Done)
	if !errors.Is(timedOut.Err, ErrSlotTimeout) {
		t.Fatalf("want a slot timeout, got %v", timedOut.Err)
	}

	next := startWait(t, rm, exec)
	select {
	case <-next.Started:
		t.Fatal("a run started while the only slot is taken")
	case <-time.After(50 * time.Millisecond):
	}

	close(release)
	waitDone(t, first.Done)
	waitDone(t, next.Done)

	if m := g.max.Load(); m != 1 {
		t.Fatalf("want at most 1 run at once, saw %d", m)
	}
	if n := rm.running.Load(); n != 0 {
		t.Fatalf("want nothing running, got %d", n)
	}
}

// TL;DR: A run the governor refuses gives back only the slot it took.
// Example: two slots; one run is busy, one is refused — two more runs may not then run beside the busy one.
func TestGovernorError_ReleasesOnlyItsSlot(t *testing.T) {
	release := make(chan struct{})
	g := &gaugeHandler{release: release}
	exec := gaugeExec(g)
	gov := &mockGovernor{}
	rm := newRM(t, &mockRegistry{exec: exec}, &mockLedger{}, gov, Config{MaxConcurrent: 2, SlotTimeout: 100 * time.Millisecond})

	busy := startWait(t, rm, exec)
	<-busy.Started

	gov.failAdds(errors.New("over budget"))
	refused := startWait(t, rm, exec)
	waitDone(t, refused.Done)
	gov.failAdds(nil)

	more := []*RuntimeEntry{startWait(t, rm, exec), startWait(t, rm, exec)}
	time.Sleep(50 * time.Millisecond)

	close(release)
	waitDone(t, busy.Done)
	for _, e := range more {
		waitDone(t, e.Done)
	}

	if m := g.max.Load(); m > 2 {
		t.Fatalf("want at most 2 runs at once, saw %d", m)
	}
	if n := rm.running.Load(); n != 0 {
		t.Fatalf("want nothing running, got %d", n)
	}
}

// TL;DR: Stopping a run that waits its turn ends it cancelled; it never starts.
// Example: a bulk import queues 50 runs behind a slow one; stopping the queued
// ones means none of them run once the slow one ends.
func TestSlotEnforcement_StopQueuedRun(t *testing.T) {
	release := make(chan struct{})
	h := &firstBlocksHandler{release: release}
	exec := singleStepExec()
	exec.Steps[0].Handler = h

	led := &mockLedger{}
	rm := newRM(t, &mockRegistry{exec: exec}, led, &mockGovernor{}, Config{
		MaxConcurrent: 1,
		SlotTimeout:   time.Minute,
	})
	ctx := context.Background()

	first, err := rm.StartEntry(ctx, exec.ID, 1, types.ExecutionParams{})
	if err != nil {
		t.Fatalf("first Start: %v", err)
	}
	<-first.Started

	// waiting has been taken off the queue and waits for the slot; queued is behind it
	waiting, _ := rm.StartEntry(ctx, exec.ID, 1, types.ExecutionParams{})
	queued, _ := rm.StartEntry(ctx, exec.ID, 1, types.ExecutionParams{})
	deadline := time.Now().Add(3 * time.Second)
	for {
		rm.queueMux.Lock()
		n := len(rm.queue)
		rm.queueMux.Unlock()
		if n == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("want one run left in the queue, got %d", n)
		}
		time.Sleep(time.Millisecond)
	}

	for _, e := range []*RuntimeEntry{waiting, queued} {
		if err := rm.Stop(e.ID()); err != nil {
			t.Fatalf("Stop: %v", err)
		}
		waitDone(t, e.Done)
		if !errors.Is(e.Err, runtime.ErrExecutionStopped) {
			t.Fatalf("want stopped, got %v", e.Err)
		}
	}

	close(release)
	waitDone(t, first.Done)

	if n := h.calls.Load(); n != 1 {
		t.Fatalf("want only the first run to run, the step ran %d time(s)", n)
	}
	led.mu.Lock()
	defer led.mu.Unlock()
	if led.cancelledCalled != 2 {
		t.Fatalf("want 2 runs recorded cancelled, got %d", led.cancelledCalled)
	}
}

// firstBlocksHandler holds its first call until release; later calls return at once
type firstBlocksHandler struct {
	release <-chan struct{}
	calls   atomic.Int32
}

func (h *firstBlocksHandler) ExecN(context.Context, *types.ExecRequest) (types.ExecResponse, error) {
	if h.calls.Add(1) == 1 {
		<-h.release
	}
	return nil, nil
}
