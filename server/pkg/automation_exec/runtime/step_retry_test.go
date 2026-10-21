package runtime

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// flaky fails with a recoverable error on its first fails calls
type flaky struct {
	fails int32
	calls atomic.Int32
}

func (f *flaky) ExecN(context.Context, *types.ExecRequest) (types.ExecResponse, error) {
	if f.calls.Add(1) <= f.fails {
		return nil, types.NewRecoverableError("mail server busy")
	}
	return nil, nil
}

func retrying(h types.StepHandler, maxRetries int) types.Step {
	s := mkStep(1, "function")
	s.Handler = h
	s.Recoverable = true
	s.MaxRetries = maxRetries
	return s
}

func runRetries(t *testing.T, steps ...types.Step) *loopLedger {
	t.Helper()
	l := &loopLedger{}
	r := Runtime(zap.NewNop(), stepID(77), mkExe(steps...), loopGate{}, l, "")
	r.retryBase = time.Millisecond
	_ = r.Start(context.Background(), expr.EmptyVars())
	return l
}

// TL;DR: A step that fails with a recoverable error is tried again by itself.
// Example: the mail server is busy twice; the third try sends the invoice and
// the run completes.
func TestRetry_RecoverableStepCompletes(t *testing.T) {
	f := &flaky{fails: 2}
	l := runRetries(t, retrying(f, 3))

	require.EqualValues(t, 3, f.calls.Load())
	require.Equal(t, 1, l.completed)
	require.Zero(t, l.failed)
}

// TL;DR: Out of retries, the step's catch takes the error.
// Example: the mail server stays down; after 2 retries "notify finance" runs.
func TestRetry_ExhaustedGoesToCatch(t *testing.T) {
	f := &flaky{fails: 100}
	s := retrying(f, 2)
	s.ErrHandlerStepID = stepID(2)
	catch := &countingHandler{}
	c := mkStep(2, "function")
	c.Handler = catch

	l := runRetries(t, s, c)

	require.EqualValues(t, 3, f.calls.Load(), "the first try and 2 retries")
	require.EqualValues(t, 1, catch.n.Load())
	require.Zero(t, l.failed)
}

// TL;DR: Without a catch, a step out of retries fails the run; a step that
// sets no limit is retried 3 times.
func TestRetry_ExhaustedFailsTheRun(t *testing.T) {
	f := &flaky{fails: 100}
	l := runRetries(t, retrying(f, 0))

	require.EqualValues(t, 4, f.calls.Load())
	require.Equal(t, 1, l.failed)
	require.Zero(t, l.completed)
}

// TL;DR: Each retry waits twice as long as the one before, at most a minute.
func TestRetry_BackoffDoublesUpToAMinute(t *testing.T) {
	var got []time.Duration
	for attempt := 0; attempt < 8; attempt++ {
		got = append(got, retryDelay(time.Second, attempt))
	}
	require.Equal(t, []time.Duration{
		time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second,
		16 * time.Second, 32 * time.Second, time.Minute, time.Minute,
	}, got)
}

// TL;DR: Stopping a run that waits to retry ends it at once.
// Example: someone stops a run whose step waits a minute for the mail server.
func TestRetry_StopEndsTheWait(t *testing.T) {
	f := &flaky{fails: 100}
	r := Runtime(zap.NewNop(), stepID(77), mkExe(retrying(f, 5)), loopGate{}, &loopLedger{}, "")
	r.retryBase = time.Hour

	done := make(chan error, 1)
	go func() { done <- r.Start(context.Background(), expr.EmptyVars()) }()

	require.Eventually(t, func() bool { return f.calls.Load() == 1 }, time.Second, time.Millisecond)
	r.Stop()

	select {
	case err := <-done:
		require.ErrorIs(t, err, ErrExecutionStopped)
	case <-time.After(3 * time.Second):
		t.Fatal("the run kept waiting after Stop")
	}
}

// stoppingGate stops its run and ends its context on the first request, and
// never grants it
type stoppingGate struct{ stop func() }

func (g stoppingGate) Request(id.ID, int) (<-chan struct{}, error) {
	g.stop()
	return make(chan struct{}), nil
}

// TL;DR: A run stopped while it waits for a step's go-ahead ends stopped, not
// failed, whichever of the stop and its ended context it sees first.
// Example: someone stops a busy run from its page and it reads Cancelled.
func TestStop_WaitingForPermissionEndsStopped(t *testing.T) {
	for i := 0; i < 64; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		var r *runtime
		gate := stoppingGate{stop: func() { r.Stop(); cancel() }}
		r = Runtime(zap.NewNop(), stepID(77), mkExe(retrying(&flaky{}, 0)), gate, &loopLedger{}, "")

		require.ErrorIs(t, r.Start(ctx, expr.EmptyVars()), ErrExecutionStopped)
	}
}
