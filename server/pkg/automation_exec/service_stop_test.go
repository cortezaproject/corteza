package automation_exec

import (
	"context"
	"testing"
	"time"

	manager "github.com/crusttech/human/server/pkg/automation_exec/runtime_manager"
	"github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/id"
	"go.uber.org/zap"
)

// waitsForStop is a step that runs until its run is stopped
type waitsForStop struct{}

func (waitsForStop) ExecN(ctx context.Context, _ *types.ExecRequest) (types.ExecResponse, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

// TL;DR: A run is stopped through the TAQ it belongs to, and reads cancelled.
// Example: stopping run 42 of "Sync invoices" through "Import orders" finds
// no such run; through "Sync invoices" it stops it.
func TestStopExecution_OnlyThroughItsExecutable(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	id.Init(ctx)

	s, err := AutomationService(ctx, zap.NewNop(), manager.Config{MaxConcurrent: 1, SlotTimeout: time.Second})
	if err != nil {
		t.Fatalf("AutomationService: %v", err)
	}

	exe := types.Executable{
		ID:       id.MustNumID(id.Next()),
		Revision: 1,
		Steps:    []types.Step{{ID: id.MustNumID(id.Next()), Handle: "wait", Kind: "action", Handler: waitsForStop{}}},
	}
	if err := s.RegisterExecutable(ctx, exe); err != nil {
		t.Fatalf("RegisterExecutable: %v", err)
	}

	run, err := s.rm.StartEntry(ctx, exe.ID, 1, types.ExecutionParams{})
	if err != nil {
		t.Fatalf("StartEntry: %v", err)
	}
	<-run.Started

	if err := s.StopExecution(ctx, id.MustNumID(id.Next()), run.ID()); err != manager.ErrExecutionNotFound {
		t.Fatalf("stopping through another executable: want not found, got %v", err)
	}
	if err := s.StopExecution(ctx, exe.ID, run.ID()); err != nil {
		t.Fatalf("StopExecution: %v", err)
	}

	select {
	case <-run.Done:
	case <-time.After(3 * time.Second):
		t.Fatal("the stopped run never ended")
	}

	ex, err := s.led.GetExecution(ctx, exe.ID, run.ID(), 1)
	if err != nil {
		t.Fatalf("GetExecution: %v", err)
	}
	if ex.Status != types.StatusCancelled {
		t.Fatalf("want cancelled, got %s", ex.Status)
	}
}
