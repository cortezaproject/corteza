package runtime

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// TL;DR: A catch step runs only when the step it guards fails.
// Example: "send invoice" with a catch "notify finance" — a run where the
// invoice goes out never notifies finance.
func TestCatchStepIsNotAnEntry(t *testing.T) {
	guarded := mkStep(1, "function")
	guarded.ErrHandlerStepID = stepID(2)

	ss := newScheduler(mkExe(guarded, mkStep(2, "function")))

	require.Len(t, ss.stack, 1)
	require.Equal(t, stepID(1), ss.stack[0].stepID)
}

// TL;DR: A step's catch holds however its paths were ordered.
// Example: the path into "send invoice" comes before the path from it to its
// catch, so the copy its parent holds was taken before the catch was known.
func TestCatchAttachesAfterLaterWiring(t *testing.T) {
	ctx := context.Background()

	// first → guarded; the parent's copy of guarded has no catch yet
	guarded := mkStep(2, "function")
	first := mkStep(1, "function", guarded)
	guarded.Parents = []types.Step{first}
	guarded.ErrHandlerStepID = stepID(3)

	ss := newScheduler(mkExe(first, guarded, mkStep(3, "function")))

	s, _, _, _, err := ss.Next(ctx, nil, "")
	require.NoError(t, err)
	require.Equal(t, first.ID, s.ID)
	require.NoError(t, ss.StoreOutputs(first.ID, nil))
	require.NoError(t, ss.OnStepComplete(ctx, first.ID))

	catchID, _ := ss.FindCatch(len(ss.stack) - 1)
	require.Equal(t, stepID(3), catchID)
}

// TL;DR: A step a branch leads to keeps its catch.
// Example: "if overdue → send reminder", with a catch on "send reminder".
func TestCatchAttachesBehindGateway(t *testing.T) {
	ctx := context.Background()

	guarded := mkStep(2, "function")
	gw := mkStep(1, "gatewayExclusive", guarded)
	gw.Handler = &mockGatewayHandler{indices: []int{0}}
	guarded.Parents = []types.Step{gw}
	guarded.ErrHandlerStepID = stepID(3)

	ss := newScheduler(mkExe(gw, guarded, mkStep(3, "function")))

	s, _, _, _, err := ss.Next(ctx, nil, "")
	require.NoError(t, err)
	require.Equal(t, gw.ID, s.ID)
	require.NoError(t, ss.StoreOutputs(gw.ID, nil))
	require.NoError(t, ss.OnStepComplete(ctx, gw.ID))

	s, _, _, _, err = ss.Next(ctx, nil, "")
	require.NoError(t, err)
	require.Equal(t, guarded.ID, s.ID)

	catchID, _ := ss.FindCatch(len(ss.stack) - 1)
	require.Equal(t, stepID(3), catchID)
}

// boom fails every call with a plain error
type boom struct{ calls atomic.Int32 }

func (b *boom) ExecN(context.Context, *types.ExecRequest) (types.ExecResponse, error) {
	b.calls.Add(1)
	return nil, errors.New("invoice not sent")
}

func runCaught(t *testing.T, steps ...types.Step) *loopLedger {
	t.Helper()
	l := &loopLedger{}
	r := Runtime(zap.NewNop(), stepID(77), mkExe(steps...), loopGate{}, l, "")
	_ = r.Start(context.Background(), expr.EmptyVars())
	return l
}

// TL;DR: A caught failure is handled: the catch runs once, the failed step is
// not run again, and the run completes.
// Example: "send invoice" fails, "notify finance" runs, the run reads completed.
func TestCatchRescuesTheRun(t *testing.T) {
	failing := &boom{}
	guarded := mkStep(1, "function")
	guarded.Handler = failing
	guarded.ErrHandlerStepID = stepID(2)
	notify := &countingHandler{}
	catch := mkStep(2, "function")
	catch.Handler = notify

	l := runCaught(t, guarded, catch)

	require.EqualValues(t, 1, failing.calls.Load())
	require.EqualValues(t, 1, notify.n.Load())
	require.Equal(t, 1, l.completed)
	require.Zero(t, l.failed)
}

// TL;DR: An uncaught failure fails the run, reported once.
func TestUncaughtFailureFailsOnce(t *testing.T) {
	failing := &boom{}
	s := mkStep(1, "function")
	s.Handler = failing

	l := runCaught(t, s)

	require.Equal(t, 1, l.failed)
	require.Zero(t, l.completed)
}

// TL;DR: An uncaught failure says which step failed and keeps its cause.
// Example: "send invoice" fails; the run fails with that step's handle and
// "invoice not sent" underneath.
func TestUncaughtFailureNamesTheStep(t *testing.T) {
	s := mkStep(1, "function")
	s.Handler = &boom{}

	l := runCaught(t, s)

	var se *StepFailedError
	require.True(t, errors.As(l.err, &se))
	require.Equal(t, "step1", se.Handle)
	require.EqualError(t, se.Err, "invoice not sent")
	require.ErrorIs(t, l.err, ErrStepFailed)
}

// TL;DR: A step's catch takes only that step's failure, not a sibling's.
// Example: "if paid → archive and email": "email" fails while "archive", which
// has a catch, still waits its turn — the archive catch does not run.
func TestCatchIgnoresASiblingsFailure(t *testing.T) {
	failing := &boom{}
	email := mkStep(3, "function")
	email.Handler = failing
	archive := mkStep(2, "function")
	archive.ErrHandlerStepID = stepID(4)
	undo := &countingHandler{}
	catch := mkStep(4, "function")
	catch.Handler = undo

	gw := mkStep(1, "gatewayInclusive", email, archive)
	gw.Handler = &mockGatewayHandler{indices: []int{0, 1}}
	archive.Parents = []types.Step{gw}
	email.Parents = []types.Step{gw}
	gw.Children = []types.Step{email, archive}

	l := runCaught(t, gw, archive, email, catch)

	require.EqualValues(t, 1, failing.calls.Load())
	require.Zero(t, undo.n.Load(), "the archive catch ran for the email failure")
	require.Equal(t, 1, l.failed)
}
