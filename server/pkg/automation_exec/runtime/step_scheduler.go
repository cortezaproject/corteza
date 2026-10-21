package runtime

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/id"
)

var (
	// Frames are numbered by a counter that starts at a generator ID
	//
	// Every step, loop pass and branch is a frame, and the ID generator issues
	// a limited number of IDs per 10 ms: a long loop drew them down and held
	// back every other ID the server needed. Frames live in the execution's
	// trace only; starting from a fresh ID keeps them unique after a restart.
	frameIDs     atomic.Uint64
	frameIDsInit sync.Once

	ErrNoMoreSteps    = fmt.Errorf("scheduler: no runnable steps")
	ErrStepNotFound   = fmt.Errorf("scheduler: step not found")
	ErrOutputNotFound = fmt.Errorf("scheduler: output not found")
)

const (
	frameTypeStep frameType = iota
	frameTypeIterator
	frameTypeGateway
)

type (
	scheduler struct {
		executable types.Executable
		steps      map[id.ID]*types.Step

		// Execution stack
		stack []*frame

		// Completed step outputs indexed by handle
		completedOutputs map[string]map[string]expr.TypedValue

		// Branch tracking for termination
		activeBranches map[id.ID]bool
	}

	IteratorHandler interface {
		Start(context.Context, *expr.Vars) error
		More(context.Context, *expr.Vars) (bool, error)
		Next(context.Context, *expr.Vars) (*expr.Vars, error)
	}

	GatewayHandler interface {
		Select(context.Context, map[string]*expr.Vars) ([]int, error)
	}

	frame struct {
		typ frameType

		id       id.ID
		parentID id.ID

		stepID id.ID
		step   *types.Step

		branchID id.ID

		// Output tracking
		handle  string
		outputs map[string]expr.TypedValue

		// For iterators
		iterHandler IteratorHandler
		iterStarted bool

		// For branches
		branchTaken bool

		// Error handling
		phaseIndex       int   // index of the phase currently executing (0 for non-phased)
		retryCount       int   // retry attempts for the current phase
		errHandlerStepID id.ID // catch step registered on this frame; zero = none
	}

	frameType uint8
)

// newScheduler starts every entry of the executable.
func newScheduler(exe types.Executable) *scheduler {
	return newEntryScheduler(exe, "")
}

// newEntryScheduler starts the steps the entry point's trigger leads to.
func newEntryScheduler(exe types.Executable, entryPoint string) *scheduler {
	ss := &scheduler{
		executable:       exe,
		steps:            make(map[id.ID]*types.Step, len(exe.Steps)),
		stack:            make([]*frame, 0, 16),
		completedOutputs: make(map[string]map[string]expr.TypedValue),
		activeBranches:   make(map[id.ID]bool),
	}

	return ss.init(exe, entryPoint)
}

// Next returns the next step to execute
// Returns (step, hasNext, error)
// Note: For frameTypeStep, the frame is NOT popped here - it remains on stack
// until PopFrame() is called after StoreOutputs
func (ss *scheduler) Next(ctx context.Context, globalVars *expr.Vars, entryPoint string) (*types.Step, id.ID, id.ID, bool, error) {
	for len(ss.stack) > 0 {
		current := ss.stack[len(ss.stack)-1]

		if current.id.IsZero() {
			current.id = nextFrameID()
		}

		switch current.typ {
		case frameTypeIterator:
			return ss.handleIterator(ctx, current, globalVars, entryPoint)

		case frameTypeGateway:
			return ss.handleGateway(ctx, current, globalVars, entryPoint)

		case frameTypeStep:
			// Don't pop yet - wait for StoreOutputs to be called first
			return current.step, current.id, current.parentID, true, nil
		}
	}

	return nil, id.Zero(), id.Zero(), false, nil
}

func (ss *scheduler) FindOutput(handle string) (*expr.Vars, error) {
	// First check completed outputs
	if outputs, ok := ss.completedOutputs[handle]; ok {
		return expr.NewVars(outputs)
	}

	// Then check stack for in-progress frames
	for i := len(ss.stack) - 1; i >= 0; i-- {
		f := ss.stack[i]

		if f.handle == handle && f.outputs != nil {
			return expr.NewVars(f.outputs)
		}
	}

	return nil, fmt.Errorf("%w: %s", ErrOutputNotFound, handle)
}

// StoreOutputs saves step execution results and moves them to completedOutputs
func (ss *scheduler) StoreOutputs(stepID id.ID, outputs map[string]expr.TypedValue) error {
	// Find the frame for this step
	for i := len(ss.stack) - 1; i >= 0; i-- {
		f := ss.stack[i]
		if f.stepID.Equal(stepID) {
			handle := f.handle
			// Iterator steps manage live per-iteration outputs on the stack frame;
			// don't cache the initial empty ExecN output in completedOutputs as it
			// would shadow the live stack lookup in FindOutput.
			if handle != "" && (f.step == nil || f.step.Kind != "iterator") {
				ss.completedOutputs[handle] = outputs
			} else if handle != "" {
				// A loop entered again drops what its last run left behind.
				delete(ss.completedOutputs, handle)
			}
			f.outputs = outputs
			return nil
		}
	}

	return fmt.Errorf("step %v not found on stack", stepID)
}

// OnStepComplete notifies scheduler that a step finished
// Pushes appropriate child frames based on step kind
func (ss *scheduler) OnStepComplete(ctx context.Context, stepID id.ID) error {
	step, ok := ss.steps[stepID]
	if !ok {
		return ErrStepNotFound
	}

	// We finished a step, so the top of the stack should be this step's frame.
	// We pop it now.
	var currentFrame *frame
	if len(ss.stack) > 0 {
		top := ss.stack[len(ss.stack)-1]
		if top.stepID.Equal(stepID) && top.typ == frameTypeStep {
			currentFrame = top
			ss.stack = ss.stack[:len(ss.stack)-1]
		}
	}

	// If the stack is now empty, we've finished a root sequence.
	// That's fine, no error needed.
	var top *frame
	if len(ss.stack) > 0 {
		top = ss.stack[len(ss.stack)-1]
	}

	// Check if the completed step was the body of an iterator loop.
	// After popping its frame, if the new top is an iterator frame, we need to
	// decide whether to push its children or let the iterator handle continuation.
	// - If the step has non-termination children, push them (more body to run).
	// - If all children are termination (end-of-iteration marker) or no children,
	//   return early and let the iterator frame drive the next iteration via More/Next.
	// Exception: iterator-kind steps always fall through to register their own frame.
	if top != nil && top.typ == frameTypeIterator && step.Kind != "iterator" {
		hasBodyChildren := false
		for _, child := range step.Children {
			if child.Kind != "termination" {
				hasBodyChildren = true
				break
			}
		}
		if !hasBodyChildren {
			return nil
		}
	}

	// If we don't have a current frame (already popped or somehow missing),
	// we can't reliably push children with correct parent ID.
	// But we should at least try to push them if they exist.
	var currentFrameID id.ID
	if currentFrame != nil {
		currentFrameID = currentFrame.id
	}

	switch step.Kind {
	case "iterator":
		var handler IteratorHandler
		if currentFrame != nil && currentFrame.outputs != nil {
			if v, ok := currentFrame.outputs["_iter_handler"]; ok {
				if anyVal, ok := v.Get().(IteratorHandler); ok {
					handler = anyVal
				}
			}
		}

		if handler == nil {
			var ok bool
			handler, ok = step.Handler.(IteratorHandler)
			if !ok {
				return fmt.Errorf("step %v: handler is not IteratorHandler", stepID)
			}
		}

		var parentID id.ID
		var bid id.ID
		if top != nil {
			parentID = top.id
			bid = top.branchID
		} else if currentFrame != nil {
			// Iterator is the root step; inherit branchID from the step frame we just popped.
			bid = currentFrame.branchID
		}

		ss.stack = append(ss.stack, &frame{
			typ:         frameTypeIterator,
			id:          nextFrameID(),
			parentID:    parentID,
			stepID:      stepID,
			step:        step,
			handle:      step.Handle,
			iterHandler: handler,
			branchID:    bid,
		})

	case "gatewayExclusive", "gatewayInclusive":
		var parentID id.ID
		var bid id.ID
		if currentFrame != nil {
			bid = currentFrame.branchID
		} else if top != nil {
			bid = top.branchID
		}
		if top != nil {
			parentID = top.id
		}

		ss.stack = append(ss.stack, &frame{
			typ:      frameTypeGateway,
			id:       nextFrameID(),
			parentID: parentID,
			stepID:   stepID,
			step:     step,
			handle:   step.Handle,
			branchID: bid,
		})

	default:
		// Expression/Function: push children
		// Children of this step should have this frame as parent
		var bid id.ID
		if currentFrame != nil {
			bid = currentFrame.branchID
		} else if top != nil {
			bid = top.branchID
		}

		ss.pushChildren(step, currentFrameID, bid)
	}

	return nil
}

func (ss *scheduler) handleIterator(ctx context.Context, f *frame, globalVars *expr.Vars, entryPoint string) (*types.Step, id.ID, id.ID, bool, error) {
	if !f.iterStarted {
		// Get initial vars from frame outputs (set by runtime after step exec)
		initialVars := &expr.Vars{}
		if f.outputs != nil {
			for k, v := range f.outputs {
				initialVars.Set(k, v)
			}
		}

		if err := f.iterHandler.Start(ctx, initialVars); err != nil {
			return nil, id.Zero(), id.Zero(), false, fmt.Errorf("iterator start failed: %w", err)
		}
		f.iterStarted = true
	}

	currentVars := &expr.Vars{}
	if f.outputs != nil {
		for k, v := range f.outputs {
			currentVars.Set(k, v)
		}
	}

	more, err := f.iterHandler.More(ctx, currentVars)
	if err != nil {
		return nil, id.Zero(), id.Zero(), false, fmt.Errorf("iterator more check failed: %w", err)
	}

	if !more {
		// Iterator done, pop frame and push exit edge
		ss.stack = ss.stack[:len(ss.stack)-1]

		// What the loop last held stays readable after it.
		if f.handle != "" {
			last := make(map[string]expr.TypedValue, len(f.outputs))
			for k, v := range f.outputs {
				if k != "_iter_handler" {
					last[k] = v
				}
			}
			ss.completedOutputs[f.handle] = last
		}

		// Second child is the exit path (if exists)
		if len(f.step.Children) > 1 {
			exitStep := ss.indexed(&f.step.Children[1])
			ss.stack = append(ss.stack, &frame{
				typ:      frameTypeStep,
				id:       nextFrameID(),
				parentID: f.parentID, // sibling of iterator
				stepID:   exitStep.ID,
				step:     exitStep,
				handle:   exitStep.Handle,
				branchID: f.branchID,

				errHandlerStepID: exitStep.ErrHandlerStepID,
			})
		}

		return ss.Next(ctx, globalVars, entryPoint)
	}

	// Get next iteration vars
	iterVars, err := f.iterHandler.Next(ctx, currentVars)
	if err != nil {
		return nil, id.Zero(), id.Zero(), false, fmt.Errorf("iterator next failed: %w", err)
	}

	// Convert expr.Vars to map for frame outputs
	iterOutputs := make(map[string]expr.TypedValue)
	if iterVars != nil {
		for k, v := range iterVars.GetValue() {
			iterOutputs[k] = v
		}
	}

	// Update the iterator frame's own outputs so FindOutput(iteratorHandle)
	// returns the current iteration's values for body steps referencing this scope.
	f.outputs = iterOutputs

	// First child is the body path
	if len(f.step.Children) == 0 {
		return nil, id.Zero(), id.Zero(), false, fmt.Errorf("iterator missing body edge")
	}

	bodyStep := ss.indexed(&f.step.Children[0])

	ss.stack = append(ss.stack, &frame{
		typ:      frameTypeStep,
		id:       nextFrameID(),
		parentID: f.id,
		stepID:   bodyStep.ID,
		step:     bodyStep,
		handle:   bodyStep.Handle,
		outputs:  iterOutputs,
		branchID: f.branchID,

		errHandlerStepID: bodyStep.ErrHandlerStepID,
	})

	return ss.Next(ctx, globalVars, entryPoint)
}

func (ss *scheduler) handleGateway(ctx context.Context, f *frame, globalVars *expr.Vars, entryPoint string) (*types.Step, id.ID, id.ID, bool, error) {
	if f.branchTaken {
		ss.stack = ss.stack[:len(ss.stack)-1]
		return ss.Next(ctx, globalVars, entryPoint)
	}

	handler, ok := f.step.Handler.(GatewayHandler)
	if !ok {
		return nil, id.Zero(), id.Zero(), false, fmt.Errorf("step %v: handler is not GatewayHandler", f.stepID)
	}

	// Build scope matching resolveInputs: global + entryPoint alias + every
	// output FindOutput would serve — in-progress frames such as an enclosing
	// loop's current item, then completed steps, which take precedence.
	condScope := make(map[string]*expr.Vars, len(ss.completedOutputs)+3)
	condScope[""] = globalVars
	condScope["global"] = globalVars
	if entryPoint != "" {
		condScope[entryPoint] = globalVars
	}

	for _, sf := range ss.stack {
		if sf.handle != "" && sf.outputs != nil {
			v, _ := expr.NewVars(sf.outputs)
			condScope[sf.handle] = v
		}
	}

	for handle, outputs := range ss.completedOutputs {
		v, _ := expr.NewVars(outputs)
		condScope[handle] = v
	}

	indices, err := handler.Select(ctx, condScope)
	if err != nil {
		return nil, id.Zero(), id.Zero(), false, fmt.Errorf("gateway selection failed: %w", err)
	}

	f.branchTaken = true

	// Push selected children for execution
	// Push in reverse as this is a stack
	for i := len(indices) - 1; i >= 0; i-- {
		idx := indices[i]
		if idx < 0 || idx >= len(f.step.Children) {
			continue
		}
		nextStep := ss.indexed(&f.step.Children[idx])
		bid := f.branchID
		if len(indices) > 1 {
			bid = nextFrameID()
			ss.activeBranches[bid] = true
		}
		ss.stack = append(ss.stack, &frame{
			typ:      frameTypeStep,
			id:       nextFrameID(),
			parentID: f.id,
			stepID:   nextStep.ID,
			step:     nextStep,
			handle:   nextStep.Handle,
			branchID: bid,

			errHandlerStepID: nextStep.ErrHandlerStepID,
		})
	}

	return ss.Next(ctx, globalVars, entryPoint)
}

func (ss *scheduler) pushChildren(step *types.Step, parentID, branchID id.ID) {
	// Push children in reverse order so first child executes first

	if len(step.Children) == 1 {
		child := ss.indexed(&step.Children[0])
		ss.stack = append(ss.stack, &frame{
			typ:              frameTypeStep,
			id:               nextFrameID(),
			parentID:         parentID,
			stepID:           child.ID,
			step:             child,
			handle:           child.Handle,
			branchID:         branchID,
			errHandlerStepID: child.ErrHandlerStepID,
		})
		return
	}

	// Multiple children spawn new branches
	delete(ss.activeBranches, branchID)

	for i := len(step.Children) - 1; i >= 0; i-- {
		child := ss.indexed(&step.Children[i])
		bid := nextFrameID()
		ss.activeBranches[bid] = true

		ss.stack = append(ss.stack, &frame{
			typ:              frameTypeStep,
			id:               nextFrameID(),
			parentID:         parentID,
			stepID:           child.ID,
			step:             child,
			handle:           child.Handle,
			branchID:         bid,
			errHandlerStepID: child.ErrHandlerStepID,
		})
	}
}

// indexed returns the executable's own step for a child edge. A parent holds
// copies of its children taken while paths were wired, so a copy can lack
// what a later path added, such as its catch.
func (ss *scheduler) indexed(child *types.Step) *types.Step {
	if s, ok := ss.steps[child.ID]; ok {
		return s
	}
	return child
}

// TerminateBranch marks the current branch as terminated
// Returns true if all branches are terminated (automation should end)
//
// A termination inside a loop body ends only that pass's arm: the frames of
// its branch above the nearest iterator frame go and the loop goes on. Frames
// above an iterator frame are all its body, since its exit path is pushed
// only once the iterator frame is popped.
func (ss *scheduler) TerminateBranch(stepID id.ID) (bool, error) {
	// Find the current branch ID from the frame associated with this stepID
	var (
		branchID id.ID
		at       = -1
	)
	for i := len(ss.stack) - 1; i >= 0; i-- {
		if ss.stack[i].stepID.Equal(stepID) {
			branchID = ss.stack[i].branchID
			at = i
			break
		}
	}

	if branchID.IsZero() {
		// Should not happen if step is on stack
		return len(ss.activeBranches) == 0, nil
	}

	for k := at - 1; k >= 0; k-- {
		if ss.stack[k].typ != frameTypeIterator {
			continue
		}

		loop := ss.stack[k]
		kept := ss.stack[: k+1 : k+1]
		for _, f := range ss.stack[k+1:] {
			if !f.branchID.Equal(branchID) {
				kept = append(kept, f)
			}
		}
		ss.stack = kept

		if !branchID.Equal(loop.branchID) {
			delete(ss.activeBranches, branchID)
		}

		return false, nil
	}

	delete(ss.activeBranches, branchID)
	ss.clearBranchFrames(branchID)

	return len(ss.activeBranches) == 0, nil
}

// topFrame returns the top-most frame on the stack (nil if empty).
func (ss *scheduler) topFrame() *frame {
	if len(ss.stack) == 0 {
		return nil
	}
	return ss.stack[len(ss.stack)-1]
}

// topFrameIdx returns the index of the top-most frame (-1 if empty).
func (ss *scheduler) topFrameIdx() int {
	return len(ss.stack) - 1
}

func (ss *scheduler) clearBranchFrames(branchID id.ID) {
	newStack := make([]*frame, 0, len(ss.stack))
	for _, f := range ss.stack {
		if !f.branchID.Equal(branchID) {
			newStack = append(newStack, f)
		}
	}
	ss.stack = newStack
}

// FindCatch returns the catch of the failing step's frame at idx, and idx;
// a step frame further down is a sibling still waiting to run, never the
// failing step's parent. The catch is cleared so it is taken once.
// Returns (zero, -1) if there is none.
func (ss *scheduler) FindCatch(idx int) (id.ID, int) {
	if idx < 0 || idx >= len(ss.stack) {
		return id.Zero(), -1
	}

	f := ss.stack[idx]
	if f.errHandlerStepID.IsZero() {
		return id.Zero(), -1
	}

	catchID := f.errHandlerStepID
	f.errHandlerStepID = id.Zero()
	return catchID, idx
}

// PushCatch puts the catch in place of the failed frame at idx, and of every
// frame above it: the catch's path is what follows the failed step, on its
// branch, with errVars as the catch's initial outputs.
func (ss *scheduler) PushCatch(catchStepID id.ID, idx int, errVars map[string]expr.TypedValue) error {
	step, ok := ss.steps[catchStepID]
	if !ok {
		return ErrStepNotFound
	}
	if idx < 0 || idx >= len(ss.stack) {
		return fmt.Errorf("catch for frame %d: stack holds %d", idx, len(ss.stack))
	}

	failed := ss.stack[idx]
	ss.stack = ss.stack[:idx]

	bid := failed.branchID
	if bid.IsZero() {
		bid = nextFrameID()
		ss.activeBranches[bid] = true
	}

	ss.stack = append(ss.stack, &frame{
		typ:      frameTypeStep,
		id:       nextFrameID(),
		stepID:   catchStepID,
		step:     step,
		handle:   step.Handle,
		outputs:  errVars,
		branchID: bid,
		parentID: failed.parentID,
	})

	return nil
}

// RePushPhase re-pushes the frame for stepID at its current phaseIndex for retry.
// The frame must still be on the stack (it is kept there between phase executions).
func (ss *scheduler) RePushPhase(stepID id.ID) error {
	for _, f := range ss.stack {
		if f.stepID.Equal(stepID) && f.typ == frameTypeStep {
			// Frame is already on stack; just reset blocking state so Next() returns it again.
			// retryCount is already incremented by the runtime before calling Block().
			return nil
		}
	}
	return fmt.Errorf("frame for step %v not found on stack", stepID)
}

func (ss *scheduler) init(exe types.Executable, entryPoint string) *scheduler {
	// Index steps
	for i := range exe.Steps {
		step := &exe.Steps[i]
		ss.steps[step.ID] = step
	}

	// A catch step is reached only through the step it guards.
	catches := make(map[id.ID]bool)
	for i := range exe.Steps {
		if h := exe.Steps[i].ErrHandlerStepID; !h.IsZero() {
			catches[h] = true
		}
	}

	// The steps this run starts with: the entry point's, every trigger's
	// when it names none, or every parentless step of an executable that
	// records no entries.
	var starts map[id.ID]bool
	if len(exe.Entries) > 0 {
		starts = make(map[id.ID]bool)
		for _, sid := range exe.Entries[entryPoint] {
			starts[sid] = true
		}
		if len(starts) == 0 {
			for _, ids := range exe.Entries {
				for _, sid := range ids {
					starts[sid] = true
				}
			}
		}
	}

	for i := range exe.Steps {
		step := &exe.Steps[i]
		if starts != nil && !starts[step.ID] {
			continue
		}
		if len(step.Parents) == 0 && !catches[step.ID] {
			bid := nextFrameID()
			ss.activeBranches[bid] = true

			ss.stack = append(ss.stack, &frame{
				typ:              frameTypeStep,
				id:               nextFrameID(),
				stepID:           step.ID,
				step:             step,
				handle:           step.Handle,
				branchID:         bid,
				errHandlerStepID: step.ErrHandlerStepID,
			})
		}
	}

	return ss
}

func nextFrameID() id.ID {
	return id.MustNumID(nextFrameNumber())
}

func nextFrameNumber() uint64 {
	frameIDsInit.Do(func() { frameIDs.Store(id.Next()) })
	return frameIDs.Add(1)
}
