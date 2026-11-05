package ledger

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/expr"
	"go.uber.org/zap"
)

// What a run returned stays with it in memory for the caller waiting on it,
// and is in neither the stored copy nor the one the sink hears.
func TestExecutionReturned_HeldButNeverStored(t *testing.T) {
	var saved, sunk []types.Execution
	l := Ledger(zap.NewNop(),
		WithStore(func(_ context.Context, ex types.Execution) { saved = append(saved, ex) }),
		WithTerminalSink(func(_ context.Context, ex types.Execution) { sunk = append(sunk, ex) }),
	)

	xID, eID := nextID(), nextID()
	if err := l.RegisterExecution(ctx, xID, eID, 1, types.ExecutionParams{}); err != nil {
		t.Fatal(err)
	}

	out := map[string]expr.TypedValue{"name": expr.Must(expr.NewString("Ana"))}
	if err := l.ExecutionReturned(ctx, xID, eID, 1, out); err != nil {
		t.Fatal(err)
	}
	if err := l.ExecutionCompleted(ctx, xID, eID, 1); err != nil {
		t.Fatal(err)
	}

	ex, err := l.GetExecution(ctx, xID, eID, 1)
	if err != nil {
		t.Fatal(err)
	}
	if ex.Output["name"].Get() != "Ana" {
		t.Fatalf("want the returned name kept, got %v", ex.Output)
	}

	for _, s := range append(saved, sunk...) {
		if s.Output != nil {
			t.Fatalf("a stored or sunk copy carries the output: %v", s.Output)
		}
	}
	if len(sunk) != 1 {
		t.Fatalf("want one terminal copy, got %d", len(sunk))
	}
}

// A run the ledger does not know cannot return anything.
func TestExecutionReturned_UnknownRun(t *testing.T) {
	if err := newLedger().ExecutionReturned(ctx, nextID(), nextID(), 1, nil); err == nil {
		t.Fatal("want an error for an unknown run")
	}
}
