package manager

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/automation_exec/runtime"
	"github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/projectrun"
	"github.com/modern-go/reflect2"
	"go.uber.org/zap"
)

//
// ===== errors =====
//

var (
	ErrSystemDraining     = errors.New("manager: system is draining")
	ErrSlotTimeout        = errors.New("manager: concurrency slot timeout")
	ErrExecutableNotFound = errors.New("manager: executable not found")
	ErrExecutionNotFound  = errors.New("manager: execution not found")
	ErrQueueFull          = errors.New("manager: start queue full")
	ErrInvalidConfig      = errors.New("manager: invalid configuration")
	ErrNotInDebugMode     = errors.New("manager: not in debug mode")
	ErrStepInProgress     = errors.New("manager: step already in progress")
	ErrCallStackExceeded  = errors.New("manager: maximum call stack size exceeded")
)

//
// ===== config =====
//

type Config struct {
	MaxConcurrent int
	MaxQueued     int
	SlotTimeout   time.Duration

	// MaxDepth is how many runs deep one run may start another, 16 when 0
	MaxDepth int
}

//
// ===== external dependencies =====
//

type Registry interface {
	GetExecutable(ctx context.Context, id id.ID, revision int) (types.Executable, error)
}

type Ledger interface {
	StepStarted(ctx context.Context, executableID, executionID, stepID id.ID, rev int) error
	StepCompleted(ctx context.Context, executableID, executionID, stepID id.ID, rev int, out any) error
	StepFailed(ctx context.Context, executableID, executionID, stepID id.ID, rev int, err error) error

	ExecutionStarted(ctx context.Context, executableID, executionID id.ID, rev int) error
	ExecutionCompleted(ctx context.Context, executableID, executionID id.ID, rev int) error
	ExecutionCancelled(ctx context.Context, executableID, executionID id.ID, rev int) error
	ExecutionFailed(ctx context.Context, executableID, executionID id.ID, rev int, err error) error
	ExecutionPaused(ctx context.Context, executableID, executionID, stepID id.ID, phaseIndex, rev int, err error) error

	RecordFrame(ctx context.Context, executableID, executionID id.ID, rev int, frame types.StackFrame) error

	IsExecutableInUse(ctx context.Context, executableID id.ID, rev int) (bool, error)

	RegisterExecution(ctx context.Context, executableID, executionID id.ID, rev int, params types.ExecutionParams) error
}

type Governor interface {
	AddExecution(execID id.ID, maxOpPerRequest int, budget types.Budget, rate types.RateLimit) error
	RemoveExecution(execID id.ID)
	Request(execID id.ID, ops int) (<-chan struct{}, error)
}

type Runtime interface {
	Start(ctx context.Context, global *expr.Vars) error
	Stop()
	Block()
	Resume()
	IsBlocked() bool
}

//
// ===== internal types =====
//

type RuntimeEntry struct {
	execID       id.ID
	executableID id.ID
	revision     int

	executable  types.Executable
	globalState *expr.Vars
	entryPoint  string

	runtime Runtime
	cancel  context.CancelFunc

	Done    chan struct{}
	Started chan struct{}
	Err     error

	created time.Time

	// depth counts the runs this one was started inside; a slotted run holds
	// one of the manager's slots
	depth   int
	slotted bool

	// stopped is guarded by the manager's mu; halt closes when it is set
	stopped bool
	halt    chan struct{}

	invoker auth.Identifiable
	runner  auth.Identifiable

	// the action-log trace and parent action the run continues
	traceID  string
	parentID uint64
}

// ID is the run's execution ID
func (e *RuntimeEntry) ID() id.ID { return e.execID }

// ExecutableID is the ID of the executable the run runs
func (e *RuntimeEntry) ExecutableID() id.ID { return e.executableID }

//
// ===== runtime manager =====
//

type runtimeManager struct {
	log *zap.Logger

	registry Registry
	ledger   Ledger
	governor Governor
	config   Config

	executions map[id.ID]*RuntimeEntry
	mu         sync.RWMutex

	queue    []*RuntimeEntry
	queueMux sync.Mutex
	qSignal  chan struct{}

	slots chan struct{}

	running  atomic.Int32
	draining atomic.Bool
}

//
// ===== constructor =====
//

// The Runtime Manager is the orchestrator.
//
// * Starts executions
// * Queues them
// * Enforces concurrency limits
// * Wires runtime + governor + ledger
// * Cleans up when executions finish
func RuntimeManager(
	ctx context.Context,
	log *zap.Logger,
	reg Registry,
	led Ledger,
	gov Governor,
	cfg Config,
) (*runtimeManager, error) {
	if cfg.MaxConcurrent <= 0 {
		return nil, ErrInvalidConfig
	}
	if cfg.SlotTimeout <= 0 {
		cfg.SlotTimeout = 30 * time.Second
	}
	if cfg.MaxDepth <= 0 {
		cfg.MaxDepth = 16
	}

	rm := &runtimeManager{
		log:        log,
		registry:   reg,
		ledger:     led,
		governor:   gov,
		config:     cfg,
		executions: make(map[id.ID]*RuntimeEntry),
		queue:      make([]*RuntimeEntry, 0),
		qSignal:    make(chan struct{}, 1),
		slots:      make(chan struct{}, cfg.MaxConcurrent),
	}

	go rm.watchQueue(ctx)
	go rm.watchPending(ctx)
	return rm, nil
}

// pendingStats counts the runs the manager holds by how long ago they were
// started
type pendingStats struct {
	total, pending, pending1m, pending1h, pending1d int
}

func (rm *runtimeManager) pending(now time.Time) (st pendingStats) {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	st.total = len(rm.executions)
	for _, e := range rm.executions {
		switch age := now.Sub(e.created); {
		case age > time.Hour*24:
			st.pending1d++
		case age > time.Hour:
			st.pending1h++
		case age > time.Minute:
			st.pending1m++
		default:
			st.pending++
		}
	}
	return
}

// watchPending logs every 30s how many runs are held and for how long
func (rm *runtimeManager) watchPending(ctx context.Context) {
	t := time.NewTicker(30 * time.Second)
	defer t.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if st := rm.pending(time.Now()); st.total > 0 {
				rm.log.Info("automation runs pending",
					zap.Int("total", st.total),
					zap.Int("pending", st.pending),
					zap.Int("pending1m", st.pending1m),
					zap.Int("pending1h", st.pending1h),
					zap.Int("pending1d", st.pending1d),
				)
			}
		}
	}
}

//
// ===== admission =====
//

func (rm *runtimeManager) Start(ctx context.Context, executableID id.ID, revision int, params types.ExecutionParams) (id.ID, error) {
	e, err := rm.StartEntry(ctx, executableID, revision, params)
	if err != nil {
		return id.Zero(), err
	}
	return e.execID, nil
}

// StartEntry queues a run and hands back its entry, which stays valid after
// the run ends and leaves the manager
func (rm *runtimeManager) StartEntry(ctx context.Context, executableID id.ID, revision int, params types.ExecutionParams) (*RuntimeEntry, error) {
	if rm.draining.Load() {
		return nil, ErrSystemDraining
	}

	rm.log.Debug("queuing execution",
		zap.Stringer("executableID", executableID),
		zap.Int("revision", revision),
	)

	global, err := rm.validateGlobalState(params.Input)
	if err != nil {
		return nil, err
	}

	executable, err := rm.registry.GetExecutable(ctx, executableID, revision)
	if err != nil {
		return nil, ErrExecutableNotFound
	}

	parent := runOf(ctx)
	depth := 0
	if parent != nil {
		depth = parent.depth + 1
	}
	if depth >= rm.config.MaxDepth {
		return nil, ErrCallStackExceeded
	}

	eid := id.MustNumID(id.Next())

	invoker := auth.GetIdentityFromContext(ctx)

	params.TraceID = traceOf(ctx)
	params.ProjectID = executable.ProjectID
	if !reflect2.IsNil(invoker) {
		params.InvokedBy = invoker.Identity()
	}

	err = rm.ledger.RegisterExecution(ctx, executableID, eid, revision, params)
	if err != nil {
		return nil, err
	}

	runner := params.Runner
	if reflect2.IsNil(runner) {
		runner = executable.RunAs
	}
	if reflect2.IsNil(runner) {
		runner = invoker
	}

	entry := &RuntimeEntry{
		execID:       eid,
		executableID: executableID,
		revision:     revision,
		executable:   executable,
		globalState:  global,
		entryPoint:   params.EntryPoint,

		Done:    make(chan struct{}),
		Started: make(chan struct{}),

		runner:  runner,
		invoker: invoker,

		traceID:  params.TraceID,
		parentID: actionlog.ParentFromContext(ctx),

		created: time.Now(),
		halt:    make(chan struct{}),
		depth:   depth,
	}

	rm.mu.Lock()
	rm.executions[eid] = entry
	rm.mu.Unlock()

	// a run its parent waits for runs in the parent's slot: queued behind the
	// parent, or for a slot the parent holds, it would never start
	if params.Wait && parent != nil {
		execCtx := rm.execContext(entry)
		if err := rm.launch(execCtx, entry); err != nil {
			rm.rejectQueued(execCtx, entry, err)
		}
		return entry, nil
	}

	if err := rm.enqueue(entry); err != nil {
		rm.mu.Lock()
		delete(rm.executions, eid)
		rm.mu.Unlock()
		return nil, err
	}

	rm.signalQueue()
	return entry, nil
}

// Stop ends a run: a running one stops at its next step, a queued one ends
// cancelled without starting
func (rm *runtimeManager) Stop(execID id.ID) error {
	rm.mu.Lock()
	e, ok := rm.executions[execID]
	if !ok {
		rm.mu.Unlock()
		return ErrExecutionNotFound
	}
	first := !e.stopped
	e.stopped = true
	rt, cancel := e.runtime, e.cancel
	rm.mu.Unlock()

	if first {
		close(e.halt)
	}

	if rt != nil {
		rt.Stop()
		cancel()
		return nil
	}

	// still queued; one already taken off the queue sees halt in startQueued
	if rm.unqueue(e) {
		rm.rejectQueued(context.Background(), e, runtime.ErrExecutionStopped)
	}
	return nil
}

// ResumeStep unblocks a paused execution so it can retry the current phase.
// The scheduler frame is already positioned at the correct phaseIndex; calling
// runtime.Resume() is sufficient to re-enter the execution loop.
func (rm *runtimeManager) ResumeStep(execID id.ID) error {
	rm.mu.RLock()
	e, ok := rm.executions[execID]
	rm.mu.RUnlock()

	if !ok {
		return ErrExecutionNotFound
	}
	if e.runtime == nil {
		return ErrExecutionNotFound
	}
	if !e.runtime.IsBlocked() {
		return nil // idempotent
	}
	e.runtime.Resume()
	_ = rm.ledger.ExecutionStarted(context.Background(), e.executableID, e.execID, e.revision)
	return nil
}

// TerminateExecution stops a running or paused execution immediately.
func (rm *runtimeManager) TerminateExecution(execID id.ID) error {
	return rm.Stop(execID)
}

//
// ===== queue =====
//

func (rm *runtimeManager) enqueue(entry *RuntimeEntry) error {
	rm.queueMux.Lock()
	defer rm.queueMux.Unlock()

	if rm.config.MaxQueued > 0 && len(rm.queue) >= rm.config.MaxQueued {
		return ErrQueueFull
	}

	rm.queue = append(rm.queue, entry)
	return nil
}

// unqueue takes e off the queue, reporting whether it was there
func (rm *runtimeManager) unqueue(e *RuntimeEntry) bool {
	rm.queueMux.Lock()
	defer rm.queueMux.Unlock()

	for i := range rm.queue {
		if rm.queue[i] == e {
			rm.queue = append(rm.queue[:i], rm.queue[i+1:]...)
			return true
		}
	}
	return false
}

func (rm *runtimeManager) dequeue() (*RuntimeEntry, bool) {
	rm.queueMux.Lock()
	defer rm.queueMux.Unlock()

	if len(rm.queue) == 0 {
		return nil, false
	}

	entry := rm.queue[0]
	rm.queue = rm.queue[1:]
	return entry, true
}

func (rm *runtimeManager) signalQueue() {
	select {
	case rm.qSignal <- struct{}{}:
	default:
	}
}

func (rm *runtimeManager) watchQueue(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-rm.qSignal:
			rm.processQueue(ctx)
		}
	}
}

func (rm *runtimeManager) processQueue(ctx context.Context) {
	for {
		entry, ok := rm.dequeue()
		if !ok {
			return
		}

		execCtx := rm.execContext(entry)
		err := rm.startQueued(execCtx, entry)
		if err != nil {
			rm.rejectQueued(execCtx, entry, err)
		}
	}
}

// runKey holds the run a context belongs to
type runKey struct{}

func runOf(ctx context.Context) *RuntimeEntry {
	e, _ := ctx.Value(runKey{}).(*RuntimeEntry)
	return e
}

// execContext is the context a run's steps run in
func (rm *runtimeManager) execContext(entry *RuntimeEntry) context.Context {
	execCtx := context.WithValue(context.Background(), runKey{}, entry)

	// Encode runner into execution context
	// runner is used as identity and for access control
	execCtx = auth.SetIdentityToContext(execCtx, entry.runner)
	execCtx = projectrun.With(execCtx, entry.executable.ProjectID)
	execCtx = actionlog.WithParent(actionlog.WithTrace(execCtx, entry.traceID), entry.parentID)
	execCtx = actionlog.RequestOriginToContext(execCtx, actionlog.RequestOrigin_Automation)

	// Encode invoker into execution context
	// invoker is who started the run, recorded beside the runner
	return auth.SetInvokerToContext(execCtx, entry.invoker)
}

//
// ===== runtime start =====
//

func (rm *runtimeManager) startQueued(ctx context.Context, entry *RuntimeEntry) error {
	select {
	case rm.slots <- struct{}{}:
	case <-time.After(rm.config.SlotTimeout):
		return ErrSlotTimeout
	case <-entry.halt:
		return runtime.ErrExecutionStopped
	case <-ctx.Done():
		return ctx.Err()
	}

	entry.slotted = true
	return rm.launch(ctx, entry)
}

// launch starts a run's runtime; what it took is given back if it fails
func (rm *runtimeManager) launch(ctx context.Context, entry *RuntimeEntry) error {
	if err := rm.governor.AddExecution(entry.execID, 0, types.Budget{}, types.RateLimit{}); err != nil {
		rm.releaseSlotOf(entry)
		return err
	}

	rctx, cancel := context.WithCancel(ctx)
	rt := rm.createRuntime(entry.execID, entry.executable, entry.entryPoint)

	rm.mu.Lock()
	if entry.stopped {
		rm.mu.Unlock()
		cancel()
		rm.governor.RemoveExecution(entry.execID)
		rm.releaseSlotOf(entry)
		return runtime.ErrExecutionStopped
	}
	entry.runtime = rt
	entry.cancel = cancel
	rm.mu.Unlock()

	_ = rm.ledger.ExecutionStarted(ctx, entry.executableID, entry.execID, entry.revision)
	close(entry.Started)

	// Record a synthetic trigger frame so the trace includes the entry point.
	if entry.entryPoint != "" {
		now := time.Now()
		_ = rm.ledger.RecordFrame(ctx, entry.executableID, entry.execID, entry.revision, types.StackFrame{
			ID:        id.MustNumID(id.Next()),
			Handle:    entry.entryPoint,
			Kind:      "trigger",
			Input:     entry.globalState,
			StartedAt: now,
			EndedAt:   &now,
		})
	}

	rm.running.Add(1)
	go rm.runRuntime(rctx, entry, entry.globalState)
	return nil
}

// runRuntime runs one execution to its end; a panic outside a step handler
// (the scheduler, a gateway, an iterator) fails the run instead of the server
func (rm *runtimeManager) runRuntime(ctx context.Context, e *RuntimeEntry, global *expr.Vars) {
	var err error

	defer func() {
		if reason := recover(); reason != nil {
			err = fmt.Errorf("execution crashed: %v", reason)
			rm.log.Error("execution crashed",
				zap.Stringer("execID", e.execID),
				zap.Stringer("executableID", e.executableID),
				zap.Any("reason", reason),
				zap.Stack("stack"),
			)
		}

		rm.onExit(ctx, e, err)
	}()

	err = e.runtime.Start(ctx, global)
}

// onExit ends a run that started: it gives back its slot and its governor entry
func (rm *runtimeManager) onExit(ctx context.Context, e *RuntimeEntry, err error) {
	rm.finish(ctx, e, err, true)
}

// rejectQueued ends a queued run that never started; it holds no slot and the
// governor has no entry for it (startQueued gives back what it took)
func (rm *runtimeManager) rejectQueued(ctx context.Context, e *RuntimeEntry, err error) {
	rm.finish(ctx, e, err, false)
}

func (rm *runtimeManager) finish(ctx context.Context, e *RuntimeEntry, err error, started bool) {
	e.Err = err

	if err != nil {
		rm.log.Warn("execution failed",
			zap.Stringer("execID", e.execID),
			zap.Stringer("executableID", e.executableID),
			zap.Error(err),
		)
	} else {
		rm.log.Debug("execution completed",
			zap.Stringer("execID", e.execID),
			zap.Stringer("executableID", e.executableID),
		)
	}

	status := types.StatusCompleted
	switch {
	case errors.Is(err, runtime.ErrExecutionStopped):
		status = types.StatusCancelled
	case err != nil:
		status = types.StatusFailed
	}

	switch status {
	case types.StatusCompleted:
		_ = rm.ledger.ExecutionCompleted(ctx, e.executableID, e.execID, e.revision)
	case types.StatusCancelled:
		_ = rm.ledger.ExecutionCancelled(ctx, e.executableID, e.execID, e.revision)
	case types.StatusFailed:
		_ = rm.ledger.ExecutionFailed(ctx, e.executableID, e.execID, e.revision, err)
	}

	if started {
		rm.governor.RemoveExecution(e.execID)
		rm.running.Add(-1)
	}
	rm.releaseSlotOf(e)

	// everything the run held is given back before its waiters are told
	rm.mu.Lock()
	close(e.Done)
	delete(rm.executions, e.execID)
	rm.mu.Unlock()

	rm.signalQueue()
}

// releaseSlotOf gives back the slot e holds, if any
func (rm *runtimeManager) releaseSlotOf(e *RuntimeEntry) {
	if !e.slotted {
		return
	}
	e.slotted = false

	select {
	case <-rm.slots:
	default:
	}
}

func (rm *runtimeManager) SetDraining(draining bool) {
	rm.draining.Store(draining)
}

func (rm *runtimeManager) IsDraining() bool {
	return rm.draining.Load()
}

//
// ===== helpers =====
//

func (rm *runtimeManager) Get(execID id.ID) (*RuntimeEntry, error) {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	e, ok := rm.executions[execID]
	if !ok {
		return nil, ErrExecutionNotFound
	}
	return e, nil
}

func (rm *runtimeManager) createRuntime(executionID id.ID, exe types.Executable, entryPoint string) Runtime {
	return runtime.Runtime(
		rm.log.Named("runtime").With(zap.Stringer("executionID", executionID)),
		executionID,
		exe,
		rm.governor,
		rm.ledger,
		entryPoint,
	)
}

func (rm *runtimeManager) validateGlobalState(global *expr.Vars) (out *expr.Vars, err error) {
	out = global

	if global == nil {
		return expr.EmptyVars(), nil
	}

	if out.Type() == (expr.Unresolved{}).Type() {
		return nil, fmt.Errorf("global state is not resolved")
	}

	return
}

// traceOf is the action-log trace a run continues, a new one when it was
// started outside any.
func traceOf(ctx context.Context) string {
	if t := actionlog.TraceFromContext(ctx); t != "" {
		return t
	}
	return actionlog.NewTrace()
}
