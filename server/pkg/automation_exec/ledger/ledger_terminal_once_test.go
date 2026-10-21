package ledger

import (
	"context"
	"errors"
	"testing"

	"github.com/crusttech/human/server/pkg/automation_exec/types"
	"go.uber.org/zap"
)

// TL;DR: A run's end is written once; later reports of it change nothing.
// Example: the failing step, the runtime and its manager each report the same
// failure — the store sees one write and the end time stays the first one.
func TestTransition_TerminalWrittenOnce(t *testing.T) {
	var saved []types.Execution
	l := Ledger(zap.NewNop(), WithStore(func(_ context.Context, ex types.Execution) {
		saved = append(saved, ex)
	}))

	xID, eID := nextID(), nextID()
	if err := l.RegisterExecution(ctx, xID, eID, 1, types.ExecutionParams{}); err != nil {
		t.Fatal(err)
	}

	boom := errors.New("boom")
	for i := 0; i < 3; i++ {
		if err := l.ExecutionFailed(ctx, xID, eID, 1, boom); err != nil {
			t.Fatal(err)
		}
	}
	ended := *saved[len(saved)-1].EndedAt

	if err := l.ExecutionCompleted(ctx, xID, eID, 1); err != nil {
		t.Fatal(err)
	}

	if len(saved) != 2 {
		t.Fatalf("expected registration and one end saved, got %d saves", len(saved))
	}
	ex, _ := l.GetExecution(ctx, xID, eID, 1)
	if ex.Status != types.StatusFailed || !ex.EndedAt.Equal(ended) {
		t.Fatalf("expected the first end to stand, got %s at %v", ex.Status, ex.EndedAt)
	}
}
