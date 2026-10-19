package manager

import (
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/id"
)

type trailHandler struct {
	traceID  chan string
	parentID chan uint64
	origin   chan string
}

func (h *trailHandler) ExecN(ctx context.Context, _ *types.ExecRequest) (types.ExecResponse, error) {
	h.traceID <- actionlog.TraceFromContext(ctx)
	h.parentID <- actionlog.ParentFromContext(ctx)
	h.origin <- actionlog.RequestOriginFromContext(ctx)
	return nil, nil
}

// TL;DR: A run's steps continue the action-log trail of the call that started it.
// Example: a record write triggers a TAQ — what the TAQ does is logged as that write's consequence.
func TestStart_RunContinuesTheTrail(t *testing.T) {
	h := &trailHandler{traceID: make(chan string, 1), parentID: make(chan uint64, 1), origin: make(chan string, 1)}
	exec := types.Executable{
		ID:       id.MustNumID(id.Next()),
		Revision: 1,
		Steps: []types.Step{
			{ID: id.MustNumID(id.Next()), Handle: "trail", Kind: "action", Handler: h},
		},
	}
	rm := newRM(t, &mockRegistry{exec: exec}, &mockLedger{}, &mockGovernor{}, Config{
		MaxConcurrent: 1,
		SlotTimeout:   5 * time.Second,
	})

	ctx, causeID := actionlog.Begin(actionlog.WithTrace(context.Background(), "trace-1"))
	eid, err := rm.Start(ctx, exec.ID, 1, types.ExecutionParams{})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}

	e, err := rm.Get(eid)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	waitDone(t, e.Done)

	if got := <-h.traceID; got != "trace-1" {
		t.Errorf("trace = %q, want trace-1", got)
	}
	if got := <-h.parentID; got != causeID {
		t.Errorf("parent = %d, want %d", got, causeID)
	}
	if got := <-h.origin; got != actionlog.RequestOrigin_Automation {
		t.Errorf("origin = %q, want %q", got, actionlog.RequestOrigin_Automation)
	}
}

// TL;DR: A run started outside any trace (a schedule) starts its own.
func TestStart_RunWithoutTrailStartsATrace(t *testing.T) {
	h := &trailHandler{traceID: make(chan string, 1), parentID: make(chan uint64, 1), origin: make(chan string, 1)}
	exec := types.Executable{
		ID:       id.MustNumID(id.Next()),
		Revision: 1,
		Steps: []types.Step{
			{ID: id.MustNumID(id.Next()), Handle: "trail", Kind: "action", Handler: h},
		},
	}
	rm := newRM(t, &mockRegistry{exec: exec}, &mockLedger{}, &mockGovernor{}, Config{
		MaxConcurrent: 1,
		SlotTimeout:   5 * time.Second,
	})

	eid, err := rm.Start(context.Background(), exec.ID, 1, types.ExecutionParams{})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	e, err := rm.Get(eid)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	waitDone(t, e.Done)

	if got := <-h.traceID; got == "" {
		t.Error("run has no trace")
	}
	if got := <-h.parentID; got != 0 {
		t.Errorf("parent = %d, want 0", got)
	}
}
