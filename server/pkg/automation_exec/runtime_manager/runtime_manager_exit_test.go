package manager

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/id"
)

// TL;DR: A successful execution calls ExecutionCompleted on the ledger and RemoveExecution on the governor.
// Example: all steps finish without error — the run is sealed, resources are released, and Done is closed.
func TestOnExit_Success(t *testing.T) {
	exec := singleStepExec()
	led := &mockLedger{}
	gov := &mockGovernor{}
	rm := newRM(t, &mockRegistry{exec: exec}, led, gov, defaultConfig())

	eid, err := rm.Start(context.Background(), exec.ID, 1, types.ExecutionParams{})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}

	e, err := rm.Get(eid)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	waitDone(t, e.Done)

	led.mu.Lock()
	completed, failed := led.completedCalled, led.failedCalled
	led.mu.Unlock()
	gov.mu.Lock()
	removed := gov.removeCalled
	gov.mu.Unlock()

	if completed < 1 {
		t.Errorf("want ExecutionCompleted called ≥1, got %d", completed)
	}
	if failed != 0 {
		t.Errorf("want ExecutionFailed not called, got %d", failed)
	}
	if removed < 1 {
		t.Errorf("want RemoveExecution called ≥1, got %d", removed)
	}
}

// TL;DR: A failed execution calls ExecutionFailed on the ledger; the governor always releases the slot.
// Example: a step returns a fatal error — the run is recorded as failed and its governor slot freed.
func TestOnExit_Failure(t *testing.T) {
	stepErr := errors.New("step boom")
	exec := types.Executable{
		ID:       id.MustNumID(id.Next()),
		Revision: 1,
		Steps: []types.Step{
			{ID: id.MustNumID(id.Next()), Handle: "boom", Kind: "action", Handler: &alwaysFailHandler{err: stepErr}},
		},
	}
	led := &mockLedger{}
	gov := &mockGovernor{}
	rm := newRM(t, &mockRegistry{exec: exec}, led, gov, defaultConfig())

	eid, err := rm.Start(context.Background(), exec.ID, 1, types.ExecutionParams{})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}

	e, err := rm.Get(eid)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	waitDone(t, e.Done)

	led.mu.Lock()
	failedCalled := led.failedCalled
	led.mu.Unlock()
	gov.mu.Lock()
	removed := gov.removeCalled
	gov.mu.Unlock()

	if failedCalled < 1 {
		t.Errorf("want ExecutionFailed called ≥1, got %d", failedCalled)
	}
	if removed < 1 {
		t.Errorf("want RemoveExecution called even on failure, got %d", removed)
	}
}

type panickingHandler struct{}

func (panickingHandler) ExecN(context.Context, *types.ExecRequest) (types.ExecResponse, error) {
	var m map[string]int
	m["x"] = 1
	return nil, nil
}

// TL;DR: A step whose handler panics fails its run; the server goes on and the slot is freed.
// Example: a step writes to a nil map — the run ends failed with "crashed", and the next run starts.
func TestOnExit_StepPanicFailsRun(t *testing.T) {
	exec := types.Executable{ID: id.MustNumID(id.Next()), Revision: 1, Steps: []types.Step{
		{ID: id.MustNumID(id.Next()), Handle: "boom", Kind: "action", Handler: panickingHandler{}},
	}}
	led := &mockLedger{}
	gov := &mockGovernor{}
	cfg := defaultConfig()
	cfg.MaxConcurrent = 1
	rm := newRM(t, &mockRegistry{exec: exec}, led, gov, cfg)

	for run := 0; run < 2; run++ {
		eid, err := rm.Start(context.Background(), exec.ID, 1, types.ExecutionParams{})
		if err != nil {
			t.Fatalf("run %d: Start: %v", run, err)
		}

		e, err := rm.Get(eid)
		if err != nil {
			t.Fatalf("run %d: Get: %v", run, err)
		}
		waitDone(t, e.Done)

		if e.Err == nil || !strings.Contains(e.Err.Error(), "step boom crashed") {
			t.Fatalf("run %d: want the step's crashed error, got %v", run, e.Err)
		}
	}

	led.mu.Lock()
	failed := led.failedCalled
	led.mu.Unlock()
	if failed < 2 {
		t.Fatalf("want each run reported failed, got %d", failed)
	}
	if n := rm.running.Load(); n != 0 {
		t.Fatalf("want nothing running, got %d", n)
	}
}
