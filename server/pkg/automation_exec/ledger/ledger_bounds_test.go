package ledger

import (
	"testing"

	"github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/id"
)

// seqID hands numeric IDs without the generator's rate limit
func seqID(n int) id.ID { return id.MustNumID(uint64(1_000_000 + n)) }

// TL;DR: A traced run keeps at most MaxTraceFrames frames, the newest.
// Example: a traced loop over 100k records with a three-step body — every
// body step after the first hangs off the previous pass's frame, so no
// per-parent window catches them.
func TestRecordFrame_TracedTotalBound(t *testing.T) {
	l, xID, eID := setupTracedExecution(t)

	var last types.StackFrame
	prev := seqID(0)
	for i := 1; i <= types.MaxTraceFrames*2; i++ {
		last = types.StackFrame{ID: seqID(i), StepID: seqID(i), ParentID: prev}
		if err := l.RecordFrame(ctx, xID, eID, 1, last); err != nil {
			t.Fatalf("unexpected error at i=%d: %v", i, err)
		}
		prev = last.ID
	}

	ex, _ := l.GetExecution(ctx, xID, eID, 1)
	if len(ex.Trace) > types.MaxTraceFrames+types.MaxTraceFrames/2 {
		t.Fatalf("expected at most %d frames, got %d", types.MaxTraceFrames+types.MaxTraceFrames/2, len(ex.Trace))
	}
	if !ex.Trace[len(ex.Trace)-1].ID.Equal(last.ID) {
		t.Fatalf("expected the newest frame last")
	}
}

// TL;DR: A run's step events are bounded the same way.
func TestLogStep_EventsBound(t *testing.T) {
	l, xID, eID := setupExecution(t)

	for i := 0; i < types.MaxTraceFrames*2; i++ {
		if err := l.StepStarted(ctx, xID, eID, seqID(i), 1); err != nil {
			t.Fatalf("unexpected error at i=%d: %v", i, err)
		}
	}

	ex, _ := l.GetExecution(ctx, xID, eID, 1)
	if len(ex.Events) > types.MaxTraceFrames+types.MaxTraceFrames/2 {
		t.Fatalf("expected at most %d events, got %d", types.MaxTraceFrames+types.MaxTraceFrames/2, len(ex.Events))
	}
}
