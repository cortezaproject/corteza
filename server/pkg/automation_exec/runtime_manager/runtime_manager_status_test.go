package manager

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/pkg/automation_exec/ledger"
	"github.com/crusttech/human/server/pkg/automation_exec/types"
	"go.uber.org/zap"
)

// TL;DR: A run reads running once it starts, and cancelled once it is stopped.
// Example: someone opens the runs list during a long import, then stops it.
func TestStatus_RunningThenCancelled(t *testing.T) {
	release := make(chan struct{})

	exec := singleStepExec()
	exec.Steps[0].Handler = &blockHandler{release: release}

	led := ledger.Ledger(zap.NewNop())
	rm := newRM(t, &mockRegistry{exec: exec}, led, &mockGovernor{}, defaultConfig())

	eid, err := rm.Start(context.Background(), exec.ID, 1, types.ExecutionParams{})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	e, _ := rm.Get(eid)
	<-e.Started

	ex, _ := led.GetExecution(context.Background(), exec.ID, eid, 1)
	if ex.Status != types.StatusRunning {
		t.Fatalf("want running while the step works, got %s", ex.Status)
	}

	if err := rm.Stop(eid); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	close(release)
	waitDone(t, e.Done)

	ex, _ = led.GetExecution(context.Background(), exec.ID, eid, 1)
	if ex.Status != types.StatusCancelled {
		t.Fatalf("want cancelled after Stop, got %s", ex.Status)
	}
}
