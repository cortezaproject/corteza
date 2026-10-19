package service

import (
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/pkg/wfexec"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestSession_Start(t *testing.T) {
	var (
		req = require.New(t)
		ses = &session{}
		g   = wfexec.NewGraph()
		ctx = context.Background()

		err error
	)

	_, _, err = ses.Start(ctx, g, types.SessionStartParams{Invoker: auth.Anonymous()})
	req.EqualError(err, "could not find starting step")

	g.AddStep(wfexec.NewGenericStep(nil))
	_, _, err = ses.Start(ctx, g, types.SessionStartParams{StepID: 4321, Invoker: auth.Anonymous()})
	req.EqualError(err, "trigger staring step references non-existing step")

	// Adding another orphaned step and starting session w/o explicitly specifying the starting step
	g.AddStep(wfexec.NewGenericStep(nil))
	_, _, err = ses.Start(ctx, g, types.SessionStartParams{Invoker: auth.Anonymous()})
	req.EqualError(err, "cannot start workflow session multiple starting steps found")

	// add a generic step with a known ID so we can use it as a starting point
	s := wfexec.NewGenericStep(nil)
	s.SetID(42)
	g.AddStep(s)
	// add parents to the 42 step
	g.AddStep(wfexec.NewGenericStep(nil), s)
	_, _, err = ses.Start(ctx, g, types.SessionStartParams{StepID: 42, Invoker: auth.Anonymous()})
	req.EqualError(err, "cannot start workflow on a step with parents")
}

func TestSessionStackTraces(t *testing.T) {
	stepID := uint64(0)
	getStepID := func() uint64 {
		stepID++
		return uint64(stepID)
	}

	iter1 := &wfexec.Frame{StepID: getStepID(), ParentID: 0, Action: "iterator initialized"}
	iter1stepExpr := &wfexec.Frame{StepID: getStepID(), ParentID: iter1.StepID, Action: ""}
	iter1stepCnt := &wfexec.Frame{StepID: getStepID(), ParentID: iter1stepExpr.StepID, Action: "loop continue"}

	iter2 := &wfexec.Frame{StepID: getStepID(), ParentID: iter1.StepID, Action: "iterator initialized"}
	iter2stepExpr := &wfexec.Frame{StepID: getStepID(), ParentID: iter2.StepID, Action: ""}
	iter2stepCnt := &wfexec.Frame{StepID: getStepID(), ParentID: iter2stepExpr.StepID, Action: "loop continue"}

	rando1 := &wfexec.Frame{StepID: getStepID(), ParentID: iter2.StepID, Action: ""}
	rando2 := &wfexec.Frame{StepID: getStepID(), ParentID: iter2.StepID, Action: ""}

	trace := []*wfexec.Frame{
		// first loop
		iter1,
		iter1stepExpr,
		iter1stepCnt,
		iter1,
		iter1stepExpr,
		iter1stepCnt,
		iter1,

		// second loop
		iter2,
		iter2stepExpr,
		iter2stepCnt,
		iter2,
		iter2stepExpr,
		iter2stepCnt,
		iter2,

		rando1,
		rando2,
	}

	ses := &types.Session{}

	for _, f := range trace {
		ses.AppendRuntimeStacktrace(f)
	}

	require.Len(t, ses.RuntimeStacktrace, 10)

	require.Equal(t, iter1.StepID, ses.RuntimeStacktrace[0].StepID)
	require.Equal(t, iter1stepExpr.StepID, ses.RuntimeStacktrace[1].StepID)
	require.Equal(t, iter1stepCnt.StepID, ses.RuntimeStacktrace[2].StepID)
	require.Equal(t, iter1.StepID, ses.RuntimeStacktrace[3].StepID)
	require.Equal(t, iter2.StepID, ses.RuntimeStacktrace[4].StepID)
	require.Equal(t, iter2stepExpr.StepID, ses.RuntimeStacktrace[5].StepID)
	require.Equal(t, iter2stepCnt.StepID, ses.RuntimeStacktrace[6].StepID)
	require.Equal(t, iter2.StepID, ses.RuntimeStacktrace[7].StepID)
	require.Equal(t, rando1.StepID, ses.RuntimeStacktrace[8].StepID)
	require.Equal(t, rando2.StepID, ses.RuntimeStacktrace[9].StepID)
}

// Before:
// goos: darwin
// goarch: arm64
// pkg: github.com/crusttech/human/server/automation/service
// BenchmarkSessionStackTraces_1000-12                42758             28594 ns/op           87288 B/op         15 allocs/op
// BenchmarkSessionStackTraces_10000-12                3430            348308 ns/op         1160442 B/op         23 allocs/op
// BenchmarkSessionStackTraces_100000-12                229           5299188 ns/op        13317368 B/op         33 allocs/op
// BenchmarkSessionStackTraces_1000000-12                19          52896750 ns/op        128431352 B/op        43 allocs/op
// BenchmarkSessionStackTraces_10000000-12                3         436311292 ns/op        1202337018 B/op       53 allocs/op

// After:
// goos: darwin
// goarch: arm64
// pkg: github.com/crusttech/human/server/automation/service
// BenchmarkSessionStackTraces_1000-12                40142             29860 ns/op             120 B/op          4 allocs/op
// BenchmarkSessionStackTraces_10000-12                4387            264930 ns/op             120 B/op          4 allocs/op
// BenchmarkSessionStackTraces_100000-12                447           2735284 ns/op             120 B/op          4 allocs/op
// BenchmarkSessionStackTraces_1000000-12                42          26596636 ns/op             120 B/op          4 allocs/op
// BenchmarkSessionStackTraces_10000000-12                4         265553667 ns/op             120 B/op          4 allocs/op
func benchmarkSessionStackTraces(b *testing.B, iters int) {
	stepID := uint64(0)
	getStepID := func() uint64 {
		stepID++
		return uint64(stepID)
	}

	iter := &wfexec.Frame{
		StepID: getStepID(),
		Action: "iterator initialized",
	}

	loop := []*wfexec.Frame{iter}
	loop = append(loop, &wfexec.Frame{
		StepID:   getStepID(),
		ParentID: iter.ParentID,
		Action:   "",
	})
	loop = append(loop, &wfexec.Frame{
		StepID:   getStepID(),
		ParentID: loop[len(loop)-1].StepID,
		Action:   "loop continue",
	})

	frames := []*wfexec.Frame{}
	for x := 0; x < iters; x++ {
		frames = append(frames, loop...)
	}

	frames = append(frames, iter)
	frames = append(frames, &wfexec.Frame{
		StepID:   getStepID(),
		ParentID: iter.ParentID,
		Action:   "termination",
	})

	b.StopTimer()
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		ses := &types.Session{}
		b.StartTimer()
		for _, f := range frames {
			ses.AppendRuntimeStacktrace(f)
		}
		b.StopTimer()
	}
}

func BenchmarkSessionStackTraces_1000(b *testing.B) {
	benchmarkSessionStackTraces(b, 1000)
}

func BenchmarkSessionStackTraces_10000(b *testing.B) {
	benchmarkSessionStackTraces(b, 10000)
}

func BenchmarkSessionStackTraces_100000(b *testing.B) {
	benchmarkSessionStackTraces(b, 100000)
}

func BenchmarkSessionStackTraces_1000000(b *testing.B) {
	benchmarkSessionStackTraces(b, 1000000)
}

func BenchmarkSessionStackTraces_10000000(b *testing.B) {
	benchmarkSessionStackTraces(b, 10000000)
}

func TestSession_logPending(t *testing.T) {
	var (
		req       = require.New(t)
		core, o   = observer.New(zap.NewAtomicLevelAt(zap.InfoLevel))
		ref       = time.Now()
		nextSesID uint64
		mkSes     = func(age time.Duration) *types.Session {
			nextSesID++
			return &types.Session{ID: nextSesID, CreatedAt: ref.Add(-age)}
		}

		svc = &session{
			log: zap.New(core),
			pool: map[uint64]*types.Session{
				1: mkSes(time.Second * 5),
				2: mkSes(time.Minute * 5),
				3: mkSes(time.Hour * 5),
				4: mkSes(time.Hour * 30),
				5: mkSes(time.Hour * 72),
			},
		}
	)

	// pin the clock so bucketing does not depend on test runtime
	now = func() *time.Time { return &ref }
	defer func() { now = func() *time.Time { c := time.Now(); return &c } }()

	svc.logPending()

	entries := o.All()
	req.Len(entries, 1)

	fields := entries[0].ContextMap()
	req.EqualValues(5, fields["total"])
	req.EqualValues(1, fields["pending"])
	req.EqualValues(1, fields["pending1m"])
	req.EqualValues(1, fields["pending1h"])
	req.EqualValues(2, fields["pending1d"])
}

func TestSessionWatchSurvivesPanic(t *testing.T) {
	var (
		req         = require.New(t)
		ctx, cancel = context.WithCancel(context.Background())
		svc         = Session(zap.NewNop(), options.WorkflowOpt{}, nil)
		done        = make(chan *types.Session)
	)

	defer cancel()
	id.Init(ctx)

	// a pooled session without an execution panics when collected
	svc.pool[1] = &types.Session{ID: 1}
	svc.Watch(ctx)
	time.Sleep(1500 * time.Millisecond)

	svc.mux.Lock()
	delete(svc.pool, 1)
	svc.mux.Unlock()

	go func() {
		ses, _ := svc.spawn(context.Background(), wfexec.NewGraph(), 1, 0, false, nil, auth.Anonymous(), auth.Anonymous(), nil)
		done <- ses
	}()

	select {
	case ses := <-done:
		req.NotNil(ses)
	case <-time.After(2 * time.Second):
		req.FailNow("session watcher stopped after a panic")
	}
}

// A finished traced session leaves the pool but its stacktrace stays readable
// until traceRetention has passed
func TestSession_gcKeepsTracedStacktrace(t *testing.T) {
	var (
		req       = require.New(t)
		ref       = time.Now()
		completed = ref

		traced = &types.Session{ID: 1, CompletedAt: &completed}
		plain  = &types.Session{ID: 2, CompletedAt: &completed}

		svc = &session{
			pool:   map[uint64]*types.Session{1: traced, 2: plain},
			traces: make(map[uint64]keptTrace),
		}
	)

	traced.Traced()
	traced.AppendRuntimeStacktrace(&wfexec.Frame{StepID: 10, CreatedAt: ref})

	now = func() *time.Time { return &ref }
	defer func() { now = func() *time.Time { c := time.Now(); return &c } }()

	svc.gc()
	req.Empty(svc.pool)

	trace, ok := svc.tracedStacktrace(1)
	req.True(ok)
	req.Len(trace, 1)

	_, ok = svc.tracedStacktrace(2)
	req.False(ok)

	later := ref.Add(traceRetention + time.Second)
	now = func() *time.Time { return &later }

	svc.gc()

	_, ok = svc.tracedStacktrace(1)
	req.False(ok)
}
