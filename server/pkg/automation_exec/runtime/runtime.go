package runtime

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/modern-go/reflect2"
	"go.uber.org/zap"
)

var (
	ErrExecutionStopped = errors.New("runtime: execution stopped")
	ErrStepFailed       = errors.New("runtime: step failed")
)

type executionGate interface {
	Request(execID id.ID, ops int) (<-chan struct{}, error)
}

type stateLedger interface {
	StepStarted(ctx context.Context, executableID, executionID, stepID id.ID, rev int) error
	StepCompleted(ctx context.Context, executableID, executionID, stepID id.ID, rev int, out any) error
	StepFailed(ctx context.Context, executableID, executionID, stepID id.ID, rev int, err error) error

	ExecutionReturned(ctx context.Context, executableID, executionID id.ID, rev int, output map[string]expr.TypedValue) error
	ExecutionCompleted(ctx context.Context, executableID, executionID id.ID, rev int) error
	ExecutionFailed(ctx context.Context, executableID, executionID id.ID, rev int, err error) error

	RecordFrame(ctx context.Context, executableID, executionID id.ID, rev int, frame types.StackFrame) error
}

type StepResult struct {
	StepID      id.ID
	StartedAt   time.Time
	CompletedAt time.Time
	Output      map[string]expr.TypedValue
	Error       error
}

type executionState struct {
	CurrentStep     *id.ID
	CompletedSteps  map[id.ID]StepResult
	InProgressSteps map[id.ID]bool
	// Returned is what the End steps reached so far returned, by name; a
	// later End's value wins
	Returned map[string]expr.TypedValue
	mux      sync.RWMutex
}

type runtime struct {
	log         *zap.Logger
	executionID id.ID
	exec        types.Executable
	scheduler   *scheduler

	globalState *expr.Vars
	entryPoint  string

	gate   executionGate
	ledger stateLedger

	state *executionState

	stopped atomic.Bool

	stopCh chan struct{}

	// retryBase is the wait before a recoverable step's first retry
	retryBase time.Duration
}

func Runtime(
	log *zap.Logger,
	executionID id.ID,
	exec types.Executable,
	gate executionGate,
	ledger stateLedger,
	entryPoint string,
) *runtime {
	state := &executionState{
		CompletedSteps:  make(map[id.ID]StepResult),
		InProgressSteps: make(map[id.ID]bool),
	}

	return &runtime{
		log:         log,
		executionID: executionID,
		exec:        exec,
		gate:        gate,
		ledger:      ledger,
		state:       state,
		entryPoint:  entryPoint,
		scheduler:   newEntryScheduler(exec, entryPoint),
		stopCh:      make(chan struct{}),
		retryBase:   time.Second,
	}
}

func (r *runtime) Start(ctx context.Context, global *expr.Vars) error {
	r.log.Debug("execution started",
		zap.Stringer("executionID", r.executionID),
		zap.String("executableID", r.exec.ID.String()),
		zap.String("entryPoint", r.entryPoint),
	)
	defer r.log.Debug("execution loop exited", zap.Stringer("executionID", r.executionID))

	r.globalState = global

	for {
		select {
		case <-r.stopCh:
			return ErrExecutionStopped
		case <-ctx.Done():
			return r.ctxErr(ctx)
		default:
		}

		step, frameID, parentID, more, err := r.scheduler.Next(ctx, r.globalState, r.entryPoint)
		if err != nil {
			return err
		}
		if !more {
			return r.complete(ctx)
		}

		if err := r.waitForPermission(ctx, r.getStepOps(step)); err != nil {
			return err
		}

		if err := r.executeStep(ctx, step, frameID, parentID); errors.Is(err, errRetryStep) {
			continue
		} else if err != nil {
			r.log.Error("step execution failed",
				zap.String("stepID", step.ID.String()),
				zap.String("handle", step.Handle),
				zap.String("kind", step.Kind),
				zap.Error(err),
			)
			// executeStep only propagates errors not already dispatched internally.
			return r.fail(ctx, err)
		}

		// After executeStep returns nil:
		// - Mid-phase success: top frame is still this step with more phases remaining.
		// - Catch was pushed: top frame is a different step.
		// Only call OnStepComplete when the step is truly finished.

		// If the top frame is still this step and it has more phases, loop again.
		if tf := r.scheduler.topFrame(); tf != nil && tf.stepID.Equal(step.ID) {
			if phased, ok := step.Handler.(types.PhasedStepHandler); ok {
				if tf.phaseIndex < len(phased.Phases()) {
					continue
				}
			}
		}

		// Check if this was a termination step
		if step.Kind == "termination" {
			allTerminated, err := r.scheduler.TerminateBranch(step.ID)
			if err != nil {
				return r.fail(ctx, err)
			}

			if allTerminated {
				return r.complete(ctx)
			}

			continue
		}

		// If catch was pushed, the top frame is a different step — skip OnStepComplete.
		tf := r.scheduler.topFrame()
		if tf == nil || !tf.stepID.Equal(step.ID) {
			continue
		}

		if err := r.scheduler.OnStepComplete(ctx, step.ID); err != nil {
			return err
		}
	}
}

func (r *runtime) Stop() {
	if r.stopped.CompareAndSwap(false, true) {
		close(r.stopCh)
	}
}

func (r *runtime) IsStopped() bool { return r.stopped.Load() }

func (r *runtime) executeStep(ctx context.Context, step *types.Step, frameID, parentID id.ID) error {
	r.state.mux.Lock()
	r.state.CurrentStep = &step.ID
	r.state.InProgressSteps[step.ID] = true
	r.state.mux.Unlock()

	// Obtain the current frame so we can read/write phaseIndex and retryCount.
	cf := r.scheduler.topFrame()

	// Only log StepStarted on the very first phase (phaseIndex == 0).
	if cf == nil || cf.phaseIndex == 0 {
		r.log.Debug("step started",
			zap.String("stepID", step.ID.String()),
			zap.String("handle", step.Handle),
			zap.String("kind", step.Kind),
		)
		if err := r.ledger.StepStarted(ctx, r.exec.ID, r.executionID, step.ID, r.exec.Revision); err != nil {
			return fmt.Errorf("step started: %w", err)
		}
	}

	// Resolve inputs from scheduler stack
	inputVars, err := r.resolveInputs(step)
	if err != nil {
		return fmt.Errorf("resolve inputs: %w", err)
	}

	result := StepResult{
		StepID:    step.ID,
		StartedAt: time.Now(),
	}

	// Execute: phased or single-shot.
	var output types.ExecResponse
	execReq := &types.ExecRequest{Scope: inputVars}
	if phased, ok := step.Handler.(types.PhasedStepHandler); ok {
		phases := phased.Phases()
		phIdx := 0
		if cf != nil {
			phIdx = cf.phaseIndex
		}
		if phIdx >= len(phases) {
			// All phases already completed — treat as success with no output.
			output = nil
			err = nil
		} else {
			output, err = callStep(r.log, step, func() (types.ExecResponse, error) { return phases[phIdx](ctx, execReq) })
			if err == nil && cf != nil {
				cf.phaseIndex++
				cf.retryCount = 0
				// If more phases remain, return without completing the step.
				if cf.phaseIndex < len(phases) {
					return nil
				}
			}
		}
	} else {
		output, err = callStep(r.log, step, func() (types.ExecResponse, error) { return step.Handler.ExecN(ctx, execReq) })
	}

	// remove "" from inputVars as it's already outlined by "global"
	delete(inputVars, "")

	result.CompletedAt = time.Now()

	if err != nil {
		result.Error = err

		r.log.Warn("step failed",
			zap.String("stepID", step.ID.String()),
			zap.String("handle", step.Handle),
			zap.String("kind", step.Kind),
			zap.Error(err),
		)

		r.state.mux.Lock()
		delete(r.state.InProgressSteps, step.ID)
		r.state.CompletedSteps[step.ID] = result
		r.state.CurrentStep = nil
		r.state.mux.Unlock()

		_ = r.ledger.StepFailed(ctx, r.exec.ID, r.executionID, step.ID, r.exec.Revision, err)

		// Record frame in ledger even on failure
		phIdx := 0
		if cf != nil {
			phIdx = cf.phaseIndex
		}
		var expArgs *expr.Vars
		if execReq.Arguments != nil {
			expArgs, _ = expr.NewVars(execReq.Arguments)
		}
		r.recordFrame(ctx, step, types.StackFrame{
			ID:        frameID,
			StepID:    step.ID,
			ParentID:  parentID,
			Handle:    step.Handle,
			Kind:      step.Kind,
			Input:     inputVars,
			Args:      expArgs,
			Output:    nil,
			StartedAt: result.StartedAt,
			EndedAt:   &result.CompletedAt,
			Error:     err,
		})

		return r.dispatchError(ctx, step, cf, phIdx, err)
	}

	// Extract results based on step definition
	outputMap := make(map[string]expr.TypedValue)
	if output != nil {
		if vars, ok := output.(*expr.Vars); ok {
			// Map each defined result to a Vars containing that value
			for _, rst := range step.Results {
				v := vars.GetValue()[rst.ArgumentName]

				if !reflect2.IsNil(v) {
					outputMap[rst.ArgumentName] = v
				}
			}

			// an End step declares no results: everything it hands back is
			// what the run returns
			if step.Kind == "termination" {
				for k, v := range vars.GetValue() {
					outputMap[k] = v
				}
			}

			// Preserve internal iterator bindings.
			if iterHandler, ok := vars.GetValue()["_iter_handler"]; ok {
				outputMap["_iter_handler"] = iterHandler
			}
		}
	}

	result.Output = outputMap

	r.state.mux.Lock()
	delete(r.state.InProgressSteps, step.ID)
	r.state.CompletedSteps[step.ID] = result
	r.state.CurrentStep = nil
	if step.Kind == "termination" && len(outputMap) > 0 {
		if r.state.Returned == nil {
			r.state.Returned = make(map[string]expr.TypedValue, len(outputMap))
		}
		for k, v := range outputMap {
			r.state.Returned[k] = v
		}
	}
	r.state.mux.Unlock()

	// Store outputs in scheduler for future step resolution
	if err := r.scheduler.StoreOutputs(step.ID, outputMap); err != nil {
		return fmt.Errorf("store outputs: %w", err)
	}

	r.log.Debug("step completed",
		zap.String("stepID", step.ID.String()),
		zap.String("handle", step.Handle),
		zap.String("kind", step.Kind),
		zap.Duration("duration", result.CompletedAt.Sub(result.StartedAt)),
	)

	if err := r.ledger.StepCompleted(ctx, r.exec.ID, r.executionID, step.ID, r.exec.Revision, outputMap); err != nil {
		return fmt.Errorf("step completed: %w", err)
	}

	// Record frame in ledger
	var expArgs *expr.Vars
	if execReq.Arguments != nil {
		expArgs, _ = expr.NewVars(execReq.Arguments)
	}
	r.recordFrame(ctx, step, types.StackFrame{
		ID:        frameID,
		StepID:    step.ID,
		ParentID:  parentID,
		Handle:    step.Handle,
		Kind:      step.Kind,
		Input:     inputVars,
		Args:      expArgs,
		Output:    expr.Must(expr.NewVars(outputMap)),
		StartedAt: result.StartedAt,
		EndedAt:   &result.CompletedAt,
	})

	return nil
}

// dispatchError retries a recoverable step that has retries left, after its
// backoff; otherwise the error goes to the step's catch, or fails the run
func (r *runtime) dispatchError(ctx context.Context, step *types.Step, cf *frame, phIdx int, err error) error {
	if r.stopped.Load() {
		return ErrExecutionStopped
	}

	if step.Recoverable && types.IsRecoverable(err) && cf != nil && cf.retryCount < maxRetries(step) {
		wait := retryDelay(r.retryBase, cf.retryCount)
		cf.retryCount++

		r.log.Debug("retrying step",
			zap.String("stepID", step.ID.String()),
			zap.Int("phase", phIdx),
			zap.Int("attempt", cf.retryCount),
			zap.Duration("after", wait),
		)

		t := time.NewTimer(wait)
		defer t.Stop()

		select {
		case <-t.C:
			return errRetryStep
		case <-r.stopCh:
			return ErrExecutionStopped
		case <-ctx.Done():
			return r.ctxErr(ctx)
		}
	}

	// the run loop reports the failure of an error returned from here
	catchID, at := r.scheduler.FindCatch(r.scheduler.topFrameIdx())
	if catchID.IsZero() {
		return &StepFailedError{StepID: step.ID, Handle: step.Handle, Err: err}
	}

	errVars, _ := buildErrVars(step.ID, err)
	if pushErr := r.scheduler.PushCatch(catchID, at, errVars); pushErr != nil {
		return fmt.Errorf("%w: push catch: %v (original: %v)", ErrStepFailed, pushErr, err)
	}

	return nil
}

// errRetryStep has the loop run the top step's current phase again
var errRetryStep = errors.New("retry step")

const (
	defaultMaxRetries = 3
	maxRetryDelay     = time.Minute
)

func maxRetries(step *types.Step) int {
	if step.MaxRetries > 0 {
		return step.MaxRetries
	}
	return defaultMaxRetries
}

// retryDelay is the wait before retry attempt+1: base doubled per attempt,
// at most maxRetryDelay
func retryDelay(base time.Duration, attempt int) time.Duration {
	d := base
	for i := 0; i < attempt && d < maxRetryDelay; i++ {
		d *= 2
	}
	return min(d, maxRetryDelay)
}

// buildErrVars constructs the error context map injected into the catch scope.
func buildErrVars(stepID id.ID, err error) (map[string]expr.TypedValue, error) {
	msg, _ := expr.NewString(err.Error())
	sid, _ := expr.NewString(stepID.String())
	return map[string]expr.TypedValue{
		"errorMessage": msg,
		"errorStepID":  sid,
	}, nil
}

func (r *runtime) resolveInputs(step *types.Step) (map[string]*expr.Vars, error) {
	out := make(map[string]*expr.Vars, 4)

	out[""] = r.globalState
	out["global"] = r.globalState
	out[r.entryPoint] = r.globalState

	if len(step.Arguments) == 0 {
		return out, nil
	}

	for _, arg := range step.Arguments {
		// Reserved names, served from the global state above. Everything else is
		// a step or trigger handle and has to be looked up among the outputs.
		if arg.Scope == "" || arg.Scope == "global" || arg.Scope == r.entryPoint {
			continue
		}

		// Another trigger of this executable did not start the run and has no
		// values; a nil scope marks them absent rather than unknown.
		if _, isTrigger := r.exec.Entries[arg.Scope]; isTrigger {
			out[arg.Scope] = nil
			continue
		}

		// Get entire output map from the scope handle
		outputs, err := r.scheduler.FindOutput(arg.Scope)
		if err != nil {
			keys := ""
			for k := range r.scheduler.completedOutputs {
				keys += k + ","
			}
			for i := len(r.scheduler.stack) - 1; i >= 0; i-- {
				f := r.scheduler.stack[i]
				keys += fmt.Sprintf("stack:%v[%v],", f.handle, f.stepID)
			}
			r.log.Debug("scheduler output not found for scope",
				zap.String("scope", arg.Scope),
				zap.String("available_keys", keys),
				zap.Any("arg", arg),
			)
			return nil, fmt.Errorf("resolve %s from scope %s: %w", arg.Target, arg.Scope, err)
		}

		out[arg.Scope] = outputs
	}

	return out, nil
}

func (r *runtime) waitForPermission(ctx context.Context, ops int) error {
	permCh, err := r.gate.Request(r.executionID, ops)
	if err != nil {
		return err
	}

	select {
	case <-permCh:
		return nil
	case <-r.stopCh:
		return ErrExecutionStopped
	case <-ctx.Done():
		return r.ctxErr(ctx)
	}
}

func (r *runtime) complete(ctx context.Context) error {
	r.state.mux.RLock()
	returned := r.state.Returned
	r.state.mux.RUnlock()

	if len(returned) > 0 {
		if err := r.ledger.ExecutionReturned(ctx, r.exec.ID, r.executionID, r.exec.Revision, returned); err != nil {
			return fmt.Errorf("execution returned: %w", err)
		}
	}

	if err := r.ledger.ExecutionCompleted(ctx, r.exec.ID, r.executionID, r.exec.Revision); err != nil {
		return fmt.Errorf("execution complete: %w", err)
	}
	return nil
}

// ctxErr is the loop's exit when its context ends: a stopped run reads as
// stopped, whatever ended the context
func (r *runtime) ctxErr(ctx context.Context) error {
	if r.stopped.Load() {
		return ErrExecutionStopped
	}
	return ctx.Err()
}

// fail reports the run failed; a stopped run is reported by its manager
func (r *runtime) fail(ctx context.Context, err error) error {
	if r.stopped.Load() {
		return ErrExecutionStopped
	}
	if repErr := r.ledger.ExecutionFailed(ctx, r.exec.ID, r.executionID, r.exec.Revision, err); repErr != nil {
		return fmt.Errorf("execution failed: %w (report error: %v)", err, repErr)
	}
	return err
}

// recordFrame records what a step did; a synthetic step leaves no frame
func (r *runtime) recordFrame(ctx context.Context, step *types.Step, frame types.StackFrame) {
	if step.Synthetic {
		return
	}
	_ = r.ledger.RecordFrame(ctx, r.exec.ID, r.executionID, r.exec.Revision, frame)
}

func (r *runtime) getStepOps(step *types.Step) int {
	return 1
}

// callStep runs one call of a step's handler; a panic in it becomes the
// step's error, so a crashing handler fails its run and not the server
func callStep(log *zap.Logger, step *types.Step, call func() (types.ExecResponse, error)) (out types.ExecResponse, err error) {
	defer func() {
		reason := recover()
		if reason == nil {
			return
		}

		if rErr, ok := reason.(error); ok {
			err = fmt.Errorf("step %s crashed: %w", step.Handle, rErr)
		} else {
			err = fmt.Errorf("step %s crashed: %v", step.Handle, reason)
		}

		out = nil
		log.Error("step crashed", zap.String("handle", step.Handle), zap.Error(err), zap.Stack("stack"))
	}()

	return call()
}
