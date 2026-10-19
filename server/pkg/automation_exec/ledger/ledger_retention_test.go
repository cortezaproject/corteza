package ledger

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/id"
	"go.uber.org/zap"
)

// at moves the ledger's clock for the rest of the test
func at(t *testing.T, ts time.Time) {
	t.Helper()
	prev := now
	now = func() time.Time { return ts }
	t.Cleanup(func() { now = prev })
}

// TL;DR: a run that was not traced keeps only its last maxUntracedFrames frames.
// Example: a TAQ looping over thousands of records holds 64 frames, not thousands, for the one case it reads them: failing.
func TestRecordFrame_UntracedKeepsLastFrames(t *testing.T) {
	l, xID, eID := setupExecution(t)

	var last types.StackFrame
	for i := 0; i < maxUntracedFrames+10; i++ {
		last = types.StackFrame{ID: nextID(), StepID: nextID()}
		if err := l.RecordFrame(ctx, xID, eID, 1, last); err != nil {
			t.Fatal(err)
		}
	}

	ex, _ := l.GetExecution(ctx, xID, eID, 1)
	if len(ex.Trace) != maxUntracedFrames {
		t.Fatalf("expected %d frames, got %d", maxUntracedFrames, len(ex.Trace))
	}
	if ex.Trace[len(ex.Trace)-1].ID != last.ID {
		t.Fatal("the newest frame was dropped instead of the oldest")
	}
}

// TL;DR: the store hears a run when it starts and at every status change; only a failed untraced run brings its frames.
// Example: a scheduled TAQ that fails at 3am is listed with the frames that explain it; a traced editor run's frames never reach the table.
func TestStore_HearsEveryChange(t *testing.T) {
	var saved []types.Execution
	l := Ledger(zap.NewNop(), WithStore(func(_ context.Context, ex types.Execution) {
		saved = append(saved, ex)
	}))

	xID := nextID()
	frame := types.StackFrame{ID: nextID(), StepID: nextID()}
	run := func(traced bool, end func(eID id.ID) error) (first, last types.Execution) {
		saved = nil
		eID := nextID()
		if err := l.RegisterExecution(ctx, xID, eID, 1, types.ExecutionParams{Trace: traced, TraceID: "77", InvokedBy: 5, KeepFor: 60}); err != nil {
			t.Fatal(err)
		}
		if err := l.RecordFrame(ctx, xID, eID, 1, frame); err != nil {
			t.Fatal(err)
		}
		if err := end(eID); err != nil {
			t.Fatal(err)
		}
		return saved[0], saved[len(saved)-1]
	}

	first, last := run(false, func(eID id.ID) error {
		return l.ExecutionFailed(ctx, xID, eID, 1, errors.New("boom"))
	})
	if first.Status != types.StatusCreated || first.TraceID != "77" || first.InvokedBy != 5 || first.KeepFor != 60 {
		t.Fatalf("registration saved %+v", first)
	}
	if last.Status != types.StatusFailed || len(last.Trace) != 1 {
		t.Fatalf("a failed untraced run should be saved with its frames, got status %s and %d frames", last.Status, len(last.Trace))
	}

	_, last = run(true, func(eID id.ID) error {
		return l.ExecutionFailed(ctx, xID, eID, 1, errors.New("boom"))
	})
	if len(last.Trace) != 0 {
		t.Fatal("a traced run's frames reached the store")
	}

	_, last = run(false, func(eID id.ID) error {
		return l.ExecutionCompleted(ctx, xID, eID, 1)
	})
	if last.Status != types.StatusCompleted || len(last.Trace) != 0 {
		t.Fatalf("a completed run should be saved without frames, got status %s and %d frames", last.Status, len(last.Trace))
	}

	saved = nil
	eID := nextID()
	_ = l.RegisterExecution(ctx, xID, eID, 1, types.ExecutionParams{})
	_ = l.ExecutionPaused(ctx, xID, eID, nextID(), 0, 1, nil)
	if len(saved) != 2 || saved[1].Status != types.StatusPaused {
		t.Fatalf("a pause should be saved, got %d saves", len(saved))
	}
}

// TL;DR: gc drops finished runs after finishedRetention, and a traced run's frames stay readable until traceRetention runs out.
// Example: a run started from the TAQ builder can still be replayed 20 minutes later, but not an hour later; a run in progress is never dropped.
func TestGC_DropsFinishedRuns(t *testing.T) {
	start := time.Date(2026, 10, 19, 12, 0, 0, 0, time.UTC)
	at(t, start)

	l := newLedger()
	xID := nextID()
	traced, plain, running := nextID(), nextID(), nextID()
	_ = l.RegisterExecution(ctx, xID, traced, 1, types.ExecutionParams{Trace: true})
	_ = l.RegisterExecution(ctx, xID, plain, 1, types.ExecutionParams{})
	_ = l.RegisterExecution(ctx, xID, running, 1, types.ExecutionParams{})
	_ = l.RecordFrame(ctx, xID, traced, 1, types.StackFrame{ID: nextID()})
	_ = l.ExecutionCompleted(ctx, xID, traced, 1)
	_ = l.ExecutionCompleted(ctx, xID, plain, 1)

	at(t, start.Add(finishedRetention/2))
	l.GC()
	if _, err := l.GetExecution(ctx, xID, plain, 1); err != nil {
		t.Fatal("a just-finished run was dropped before finishedRetention")
	}

	at(t, start.Add(20*time.Minute))
	l.GC()
	if _, err := l.GetExecution(ctx, xID, plain, 1); !errors.Is(err, ErrExecutionNotFound) {
		t.Fatalf("a finished run outlived finishedRetention: %v", err)
	}
	if _, err := l.GetTrace(ctx, xID, plain, 1); !errors.Is(err, ErrExecutionNotFound) {
		t.Fatal("an untraced run's frames outlived it")
	}
	if frames, err := l.GetTrace(ctx, xID, traced, 1); err != nil || len(frames) != 1 {
		t.Fatalf("a traced run's frames should be readable for traceRetention, got %d frames, %v", len(frames), err)
	}
	if _, err := l.GetExecution(ctx, xID, running, 1); err != nil {
		t.Fatal("a run in progress was dropped")
	}

	at(t, start.Add(traceRetention+time.Minute))
	l.GC()
	if _, err := l.GetTrace(ctx, xID, traced, 1); !errors.Is(err, ErrExecutionNotFound) {
		t.Fatal("a traced run's frames outlived traceRetention")
	}
	if _, err := l.GetExecution(ctx, xID, running, 1); err != nil {
		t.Fatal("a run in progress was dropped")
	}
}
