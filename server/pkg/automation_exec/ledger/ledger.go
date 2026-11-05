package ledger

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/id"
	"go.uber.org/zap"
)

type (
	ledger struct {
		mu sync.RWMutex
		// ExecutableID -> ExecutionID -> Revision -> Execution
		//
		// Runs in progress, and finished ones until gc drops them
		store map[id.ID]map[id.ID]map[int]*types.Execution
		log   *zap.Logger

		// frames of finished traced runs, by execution ID, until they expire
		traces map[id.ID]keptTrace

		// ExecutionID -> frame ParentID -> frames of the run's trace under it
		siblings map[id.ID]map[id.ID]int

		// sink receives a copy of every execution that reaches a terminal
		// status
		sink ExecutionSink

		// save receives a copy of every execution when it is registered and
		// whenever its status changes
		save ExecutionSink
	}

	keptTrace struct {
		frames  []types.StackFrame
		expires time.Time
	}

	// ExecutionSink is called with a snapshot of an execution; the snapshot
	// carries frames only for a failed run that was not traced
	ExecutionSink func(ctx context.Context, ex types.Execution)

	Option func(*ledger)
)

const (
	// how long a finished run stays in the ledger before gc drops it
	finishedRetention = time.Minute

	// how long a finished traced run's frames stay readable; they are never
	// stored, so this is the only copy
	traceRetention = 30 * time.Minute

	// frames an untraced run keeps, newest last; it only reads them back when
	// it fails
	maxUntracedFrames = 64
)

var (
	now = time.Now

	// ErrExecutionNotFound is returned for a run the ledger does not hold:
	// unknown, or finished and dropped by gc
	ErrExecutionNotFound = errors.New("execution not found")
)

func Ledger(log *zap.Logger, opts ...Option) *ledger {
	l := &ledger{
		store:    make(map[id.ID]map[id.ID]map[int]*types.Execution),
		traces:   make(map[id.ID]keptTrace),
		siblings: make(map[id.ID]map[id.ID]int),
		log:      log,
	}

	for _, o := range opts {
		o(l)
	}

	return l
}

// WithTerminalSink registers the function that receives every terminal execution
func WithTerminalSink(fn ExecutionSink) Option {
	return func(l *ledger) { l.sink = fn }
}

// WithStore registers the function that stores every execution as it starts
// and as its status changes
func WithStore(fn ExecutionSink) Option {
	return func(l *ledger) { l.save = fn }
}

func (l *ledger) RegisterExecution(ctx context.Context, executableID, executionID id.ID, revision int, params types.ExecutionParams) error {
	snapshot := l.register(executableID, executionID, revision, params)

	if l.save != nil {
		l.save(ctx, snapshot)
	}

	return nil
}

func (l *ledger) register(executableID, executionID id.ID, revision int, params types.ExecutionParams) types.Execution {
	l.mu.Lock()
	defer l.mu.Unlock()

	if _, ok := l.store[executableID]; !ok {
		l.store[executableID] = make(map[id.ID]map[int]*types.Execution)
	}
	if _, ok := l.store[executableID][executionID]; !ok {
		l.store[executableID][executionID] = make(map[int]*types.Execution)
	}

	at := now()
	ex := &types.Execution{
		ID:           executionID,
		ExecutableID: executableID,
		Revision:     revision,
		Status:       types.StatusCreated,
		CreatedAt:    at,
		UpdatedAt:    at,
		EventType:    params.EventType,
		ResourceType: params.ResourceType,
		EntryPoint:   params.EntryPoint,
		ProjectID:    params.ProjectID,
		InvokedBy:    params.InvokedBy,
		TraceID:      params.TraceID,
		Traced:       params.Trace,
		KeepFor:      params.KeepFor,
		Events:       make([]types.StepEvent, 0),
	}
	l.store[executableID][executionID][revision] = ex

	snapshot := *ex
	snapshot.Events = nil
	return snapshot
}

// ExecutionStarted marks a run as running: picked up by the runtime, or
// resumed after a pause
func (l *ledger) ExecutionStarted(ctx context.Context, executableID, executionID id.ID, revision int) error {
	return l.transition(ctx, executableID, executionID, revision, types.StatusRunning, nil)
}

// ExecutionCancelled ends a run that was stopped
func (l *ledger) ExecutionCancelled(ctx context.Context, executableID, executionID id.ID, revision int) error {
	return l.transition(ctx, executableID, executionID, revision, types.StatusCancelled, nil)
}

// ExecutionReturned keeps what a run returned with it, for the caller that
// waits on it
func (l *ledger) ExecutionReturned(ctx context.Context, executableID, executionID id.ID, revision int, output map[string]expr.TypedValue) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	ex, ok := l.store[executableID][executionID][revision]
	if !ok {
		return ErrExecutionNotFound
	}

	ex.Output = output
	return nil
}

func (l *ledger) ExecutionCompleted(ctx context.Context, executableID, executionID id.ID, revision int) error {
	return l.transition(ctx, executableID, executionID, revision, types.StatusCompleted, nil)
}

func (l *ledger) ExecutionFailed(ctx context.Context, executableID, executionID id.ID, revision int, err error) error {
	return l.transition(ctx, executableID, executionID, revision, types.StatusFailed, err)
}

func (l *ledger) transition(ctx context.Context, executableID, executionID id.ID, revision int, status types.Status, err error) error {
	snapshot, changed, terminal, trErr := l.apply(executableID, executionID, revision, status, err)
	if trErr != nil || !changed {
		return trErr
	}

	// both run outside the lock so they may read the ledger freely
	if l.save != nil {
		l.save(ctx, snapshot)
	}

	if terminal && l.sink != nil {
		sinked := snapshot
		sinked.Trace = nil
		l.sink(ctx, sinked)
	}

	return nil
}

func (l *ledger) apply(executableID, executionID id.ID, revision int, status types.Status, err error) (snapshot types.Execution, changed, terminal bool, _ error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	ex, ok := l.store[executableID][executionID][revision]
	if !ok {
		return snapshot, false, false, ErrExecutionNotFound
	}

	// the runtime and its manager both report the end of a run; only the
	// first report ends it
	if isTerminal(ex.Status) {
		return snapshot, false, false, nil
	}

	at := now()
	ex.Status = status
	ex.UpdatedAt = at
	ex.Error = err

	if isTerminal(status) {
		ex.EndedAt = &at
	}

	snapshot = *ex
	snapshot.Events = nil
	snapshot.Trace = nil
	snapshot.Output = nil

	// a failed run that was not traced is explained by its last frames, so
	// they go with it into the store
	if status == types.StatusFailed && !ex.Traced {
		snapshot.Trace = make([]types.StackFrame, len(ex.Trace))
		copy(snapshot.Trace, ex.Trace)
	}

	return snapshot, true, isTerminal(status), nil
}

func (l *ledger) StepStarted(ctx context.Context, executableID, executionID, stepID id.ID, revision int) error {
	return l.logStep(executableID, executionID, revision, types.StepEvent{
		Type:   types.EventStepStarted,
		StepID: stepID,
	})
}

func (l *ledger) StepCompleted(ctx context.Context, executableID, executionID, stepID id.ID, revision int, payload any) error {
	return l.logStep(executableID, executionID, revision, types.StepEvent{
		Type:    types.EventStepCompleted,
		StepID:  stepID,
		Payload: payload,
	})
}

func (l *ledger) StepFailed(ctx context.Context, executableID, executionID, stepID id.ID, revision int, err error) error {
	return l.logStep(executableID, executionID, revision, types.StepEvent{
		Type:   types.EventStepFailed,
		StepID: stepID,
		Error:  err,
	})
}

func (l *ledger) RecordFrame(ctx context.Context, executableID, executionID id.ID, revision int, frame types.StackFrame) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	ex, ok := l.store[executableID][executionID][revision]
	if !ok {
		return ErrExecutionNotFound
	}

	counts := l.siblings[executionID]
	if counts == nil {
		counts = make(map[id.ID]int)
		l.siblings[executionID] = counts
	}

	// Truncation: keep the last MaxIteratorFrames siblings per parent (sliding window).
	// When the cap is reached, drop the oldest sibling so the count stays stable.
	if !frame.ParentID.IsZero() && counts[frame.ParentID] >= types.MaxIteratorFrames {
		for i, f := range ex.Trace {
			if f.ParentID == frame.ParentID {
				ex.Trace = append(ex.Trace[:i], ex.Trace[i+1:]...)
				counts[frame.ParentID]--
				break
			}
		}
	}

	ex.Trace = append(ex.Trace, frame)
	counts[frame.ParentID]++
	ex.UpdatedAt = now()

	keep := types.MaxTraceFrames
	if !ex.Traced {
		keep = maxUntracedFrames
	}

	if len(ex.Trace) > keep+keep/2 || (!ex.Traced && len(ex.Trace) > keep) {
		drop := len(ex.Trace) - keep
		for _, f := range ex.Trace[:drop] {
			counts[f.ParentID]--
		}
		ex.Trace = newest(ex.Trace, keep, 0)
	}

	return nil
}

// newest trims ss to its last max entries once it holds slack more, so a long
// run trims in batches rather than on every append
func newest[T any](ss []T, max, slack int) []T {
	if len(ss) <= max+slack {
		return ss
	}

	kept := copy(ss, ss[len(ss)-max:])
	clear(ss[kept:])
	return ss[:kept]
}

func (l *ledger) GetTrace(ctx context.Context, executableID, executionID id.ID, revision int) ([]types.StackFrame, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	frames := l.traces[executionID].frames
	if ex, ok := l.store[executableID][executionID][revision]; ok {
		frames = ex.Trace
	} else if _, kept := l.traces[executionID]; !kept {
		return nil, ErrExecutionNotFound
	}

	// A copy: the stored trace stays live for the execution's lifetime, and a
	// caller that filters or sorts the returned slice in place would be
	// rewriting it.
	out := make([]types.StackFrame, len(frames))
	copy(out, frames)

	return out, nil
}

// GC drops finished runs once finishedRetention has passed, keeping a traced
// run's frames until traceRetention runs out
func (l *ledger) GC() {
	l.mu.Lock()
	defer l.mu.Unlock()

	at := now()

	for exeID, execs := range l.store {
		for execID, revs := range execs {
			for rev, ex := range revs {
				if ex.EndedAt == nil || at.Sub(*ex.EndedAt) < finishedRetention {
					continue
				}

				if ex.Traced {
					l.traces[execID] = keptTrace{frames: ex.Trace, expires: ex.EndedAt.Add(traceRetention)}
				}

				delete(revs, rev)
			}

			if len(revs) == 0 {
				delete(execs, execID)
				delete(l.siblings, execID)
			}
		}

		if len(execs) == 0 {
			delete(l.store, exeID)
		}
	}

	for execID, kept := range l.traces {
		if at.After(kept.expires) {
			delete(l.traces, execID)
		}
	}
}

// Watch runs GC until ctx is done
func (l *ledger) Watch(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			l.GC()
		}
	}
}

func (l *ledger) logStep(executableID, executionID id.ID, revision int, event types.StepEvent) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	ex, ok := l.store[executableID][executionID][revision]
	if !ok {
		return ErrExecutionNotFound
	}

	event.Timestamp = time.Now()
	ex.Events = newest(append(ex.Events, event), types.MaxTraceFrames, types.MaxTraceFrames/2)
	ex.UpdatedAt = event.Timestamp

	return nil
}

func (l *ledger) IsExecutableInUse(ctx context.Context, executableID id.ID, revision int) (bool, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	execs, ok := l.store[executableID]
	if !ok {
		return false, nil
	}

	for _, revs := range execs {
		ex, ok := revs[revision]
		if !ok {
			continue
		}

		if !isTerminal(ex.Status) {
			return true, nil
		}
	}

	return false, nil
}

func (l *ledger) GetExecution(ctx context.Context, executableID, executionID id.ID, revision int) (*types.Execution, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	ex, ok := l.store[executableID][executionID][revision]
	if !ok {
		return nil, ErrExecutionNotFound
	}

	return ex, nil
}

func (l *ledger) ListExecutions(ctx context.Context) ([]*types.Execution, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	out := make([]*types.Execution, 0)
	for _, execs := range l.store {
		for _, revs := range execs {
			for _, ex := range revs {
				out = append(out, ex)
			}
		}
	}

	sortExecutions(out)
	return out, nil
}

func (l *ledger) ListExecutionsByExecutable(ctx context.Context, executableID id.ID) ([]*types.Execution, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	out := make([]*types.Execution, 0)
	execs, ok := l.store[executableID]
	if !ok {
		return out, nil
	}

	for _, revs := range execs {
		for _, ex := range revs {
			out = append(out, ex)
		}
	}

	sortExecutions(out)
	return out, nil
}

// sortExecutions orders executions newest first. The store is a map, so
// without this the caller gets Go's randomised iteration order and the same
// list comes back differently on consecutive calls — which makes out[0] the
// latest run only by chance, and sends anyone reading a trace to an arbitrary
// execution. ID descending breaks ties, since IDs are monotonic and two
// executions can share a timestamp.
func sortExecutions(ee []*types.Execution) {
	sort.Slice(ee, func(i, j int) bool {
		if !ee[i].CreatedAt.Equal(ee[j].CreatedAt) {
			return ee[i].CreatedAt.After(ee[j].CreatedAt)
		}
		return ee[i].ID.Num() > ee[j].ID.Num()
	})
}

func isTerminal(s types.Status) bool {
	return s == types.StatusCompleted ||
		s == types.StatusFailed ||
		s == types.StatusCancelled
}
