package runtime

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type loopLedger struct {
	completed, failed int
	err               error
	frames            []string
	returned          map[string]expr.TypedValue
}

func (l *loopLedger) StepStarted(context.Context, id.ID, id.ID, id.ID, int) error { return nil }
func (l *loopLedger) StepCompleted(context.Context, id.ID, id.ID, id.ID, int, any) error {
	return nil
}
func (l *loopLedger) StepFailed(context.Context, id.ID, id.ID, id.ID, int, error) error { return nil }
func (l *loopLedger) ExecutionReturned(_ context.Context, _, _ id.ID, _ int, out map[string]expr.TypedValue) error {
	l.returned = out
	return nil
}
func (l *loopLedger) ExecutionCompleted(context.Context, id.ID, id.ID, int) error {
	l.completed++
	return nil
}
func (l *loopLedger) ExecutionFailed(_ context.Context, _, _ id.ID, _ int, err error) error {
	l.failed++
	l.err = err
	return nil
}
func (l *loopLedger) RecordFrame(_ context.Context, _, _ id.ID, _ int, f types.StackFrame) error {
	l.frames = append(l.frames, f.Handle)
	return nil
}

type loopGate struct{}

func (loopGate) Request(id.ID, int) (<-chan struct{}, error) {
	ch := make(chan struct{})
	close(ch)
	return ch, nil
}

type countingHandler struct{ n atomic.Int32 }

func (c *countingHandler) ExecN(context.Context, *types.ExecRequest) (types.ExecResponse, error) {
	c.n.Add(1)
	return nil, nil
}

// loopOf hands a fresh iterator of max passes, the way the iterator step does
type loopOf struct{ max int }

func (l loopOf) ExecN(context.Context, *types.ExecRequest) (types.ExecResponse, error) {
	out := &expr.Vars{}
	_ = out.Set("_iter_handler", expr.Must(expr.NewAny(&mockIteratorHandler{maxIter: l.max})))
	return out, nil
}

// pick is a gateway taking the arms it is given
type pick struct{ arms []int }

func (p pick) Select(context.Context, map[string]*expr.Vars) ([]int, error) { return p.arms, nil }
func (pick) ExecN(context.Context, *types.ExecRequest) (types.ExecResponse, error) {
	return nil, nil
}

func loopStep(n uint64, handle, kind string, h types.StepHandler, parent uint64, children ...types.Step) types.Step {
	s := types.Step{ID: stepID(n), Handle: handle, Kind: kind, Handler: h, Children: children}
	if parent != 0 {
		s.Parents = []types.Step{{ID: stepID(parent)}}
	}
	return s
}

func runLoop(t *testing.T, steps ...types.Step) *loopLedger {
	t.Helper()
	l := &loopLedger{}
	r := Runtime(zap.NewNop(), stepID(77), types.Executable{ID: stepID(999), Steps: steps}, loopGate{}, l, "")
	require.NoError(t, r.Start(context.Background(), expr.EmptyVars()))
	require.Equal(t, 1, l.completed, "the run completes once")
	require.Zero(t, l.failed)
	return l
}

// TL;DR: An End on a branch arm inside a loop ends that pass only.
// Example: for each of 3 records, "if X then B, End" — B runs for every record.
func TestLoopTermination_GatewayArmEndsThePass(t *testing.T) {
	b := &countingHandler{}
	end := loopStep(5, "end_b", "termination", noopHandler{}, 4)
	B := loopStep(4, "b", "function", b, 3, end)
	G := loopStep(3, "g", "gatewayExclusive", pick{[]int{0}}, 1, B)
	exitEnd := loopStep(6, "end_exit", "termination", noopHandler{}, 1)
	after := &countingHandler{}
	A := loopStep(7, "after", "function", after, 1, exitEnd)
	it := loopStep(1, "it", "iterator", loopOf{3}, 0, G, A)

	runLoop(t, it, G, B, end, A, exitEnd)
	require.EqualValues(t, 3, b.n.Load(), "the body runs once per item")
	require.EqualValues(t, 1, after.n.Load(), "the exit path runs after the loop")
}

// TL;DR: The End on an inner loop's exit path ends that pass of the outer loop only.
func TestLoopTermination_NestedInnerExitEnd(t *testing.T) {
	x := &countingHandler{}
	X := loopStep(4, "x", "function", x, 2)
	innerEnd := loopStep(5, "end_inner", "termination", noopHandler{}, 2)
	inner := loopStep(2, "inner", "iterator", loopOf{2}, 1, X, innerEnd)
	outerEnd := loopStep(6, "end_outer", "termination", noopHandler{}, 1)
	outer := loopStep(1, "outer", "iterator", loopOf{3}, 0, inner, outerEnd)

	runLoop(t, outer, inner, X, innerEnd, outerEnd)
	require.EqualValues(t, 6, x.n.Load())
}

// TL;DR: Both arms of an inclusive branch inside a loop run, each ending at its own End, on every pass.
func TestLoopTermination_InclusiveArmsBothEnd(t *testing.T) {
	b, c := &countingHandler{}, &countingHandler{}
	endB := loopStep(5, "end_b", "termination", noopHandler{}, 4)
	B := loopStep(4, "b", "function", b, 3, endB)
	endC := loopStep(7, "end_c", "termination", noopHandler{}, 6)
	C := loopStep(6, "c", "function", c, 3, endC)
	G := loopStep(3, "g", "gatewayInclusive", pick{[]int{0, 1}}, 1, B, C)
	it := loopStep(1, "it", "iterator", loopOf{2}, 0, G)

	runLoop(t, it, G, B, endB, C, endC)
	require.EqualValues(t, 2, b.n.Load())
	require.EqualValues(t, 2, c.n.Load())
}

// TL;DR: An End outside any loop still ends the run.
func TestLoopTermination_EndOutsideLoopEndsRun(t *testing.T) {
	end := loopStep(3, "end", "termination", noopHandler{}, 2)
	B := loopStep(2, "b", "function", &countingHandler{}, 1, end)
	G := loopStep(1, "g", "gatewayExclusive", pick{[]int{0}}, 0, B)

	runLoop(t, G, B, end)
}

// TL;DR: The End the engine adds as the body of a loop that has none ends each
// pass without leaving a frame.
// Example: a run of a 3-pass loop with nothing inside it lists the loop once,
// not 3 hidden auto terminations as well.
func TestLoopTermination_SyntheticEndLeavesNoFrame(t *testing.T) {
	end := loopStep(2, "_auto_termination", "termination", noopHandler{}, 1)
	end.Synthetic = true
	it := loopStep(1, "it", "iterator", loopOf{3}, 0, end)

	l := runLoop(t, it, end)
	require.Equal(t, []string{"it"}, l.frames)
}
