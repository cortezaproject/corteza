package service

import (
	"context"
	"fmt"
	sysTypes "github.com/crusttech/human/server/system/types"
	"reflect"
	"strconv"
	"strings"
	"sync"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/auth"
	intAuth "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/automation_exec/runtime"
	manager "github.com/crusttech/human/server/pkg/automation_exec/runtime_manager"
	execTypes "github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/handle"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/label"
	"github.com/crusttech/human/server/pkg/logger"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/pkg/scope"
	sysAutomation "github.com/crusttech/human/server/system/automation"

	"github.com/crusttech/human/server/store"
	"go.uber.org/zap"
)

type (
	// NgRunTAQMetaKey is the error meta key under which a failed triggered run
	// names its TAQ. It is not a string, so it stays out of API responses.
	NgRunTAQMetaKey struct{}

	// NgRunTAQ is the TAQ a failed triggered run belongs to.
	NgRunTAQ struct {
		ID   uint64
		Name string
	}

	ngAutomationServices struct {
		mux      *sync.RWMutex
		eventbus ngAutomationEventTriggerHandler
		reg      map[uint64]map[uint64]uintptr
		log      *zap.Logger
		parser   expr.Parsable
	}

	ngAutomationAccessController interface {
		CanBuildInProject(context.Context, uint64) bool
		CanCreateNgAutomation(context.Context) bool
		CanSearchNgAutomations(context.Context) bool
		CanReadNgAutomation(context.Context, *types.NgAutomation) bool
		CanUpdateNgAutomation(context.Context, *types.NgAutomation) bool
		CanDeleteNgAutomation(context.Context, *types.NgAutomation) bool
		CanUndeleteNgAutomation(context.Context, *types.NgAutomation) bool
		CanManageExecutionsOnNgAutomation(context.Context, *types.NgAutomation) bool
		CanImpersonateUser(context.Context, *sysTypes.User) bool
		CanGrant(context.Context) bool

		Grant(ctx context.Context, rr ...*rbac.Rule) error

		ngAutomationExecController
	}

	ngAutomationExecController interface {
		CanExecuteNgAutomation(context.Context, *types.NgAutomation) bool
	}

	ngAutomationEventTriggerHandler interface {
		Register(h eventbus.HandlerFn, ops ...eventbus.HandlerRegOp) uintptr
		Unregister(ptrs ...uintptr)
	}

	executionEngine interface {
		DeprecateExecutable(ctx context.Context, exeID id.ID, rev int) error
		Execute(ctx context.Context, exeID id.ID, rev int, params execTypes.ExecutionParams) (id.ID, error)
		ExecuteAndWait(ctx context.Context, exeID id.ID, rev int, params execTypes.ExecutionParams) (*execTypes.ExecutionResult, error)
		RegisterExecutable(ctx context.Context, exe execTypes.Executable) error
		RemoveExecutable(ctx context.Context, exeID id.ID, rev int) error

		GetExecutionTrace(ctx context.Context, exeID id.ID, rev int, execID id.ID) ([]execTypes.StackFrame, error)
		StopExecution(ctx context.Context, exeID, execID id.ID) error
	}

	ngAutomationUpdateHandler func(ctx context.Context, ns *types.NgAutomation) (ngAutomationChanges, error)
	ngAutomationChanges       uint8
)

const (
	ngAutomationUnchanged     ngAutomationChanges = 0
	ngAutomationChanged       ngAutomationChanges = 1
	ngAutomationLabelsChanged ngAutomationChanges = 2
	ngAutomationDefChanged    ngAutomationChanges = 4
)

func NgAutomation(log *zap.Logger, corredorOpt options.CorredorOpt) *ngAutomation {
	return &ngAutomation{
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		ac:        DefaultAccessControl,
		services: &ngAutomationServices{
			log: log,

			// registry for event bus triggers
			// @todo can we get rid of this and keep track of event bus entries via
			// some reference/identifier?
			mux:      &sync.RWMutex{},
			reg:      map[uint64]map[uint64]uintptr{},
			eventbus: eventbus.Service(),
			parser:   expr.NewParser(),
		},
	}
}

// engine resolves the execution engine for the scope on ctx. NG automation is
// project-scoped, so each tenant/project combination gets its own isolated
// engine, lazily built by the registry on first access.
func (svc *ngAutomation) engine(ctx context.Context) (executionEngine, error) {
	sc := scope.GetScopeFromContext(ctx)

	rt, ok := scope.Default.Get(sc)
	if !ok {
		return nil, fmt.Errorf("automation runtime missing for tenant %d project %d", sc.TenantID, sc.ProjectID)
	}

	eng, ok := scope.Get[executionEngine](rt.Container())
	if !ok {
		return nil, fmt.Errorf("automation engine missing for tenant %d project %d", sc.TenantID, sc.ProjectID)
	}

	return eng, nil
}

func (svc *ngAutomation) FindByID(ctx context.Context, ngAutomationID uint64) (ngAtuomation *types.NgAutomation, err error) {
	var (
		wap = &ngAutomationActionProps{ngAutomation: &types.NgAutomation{ID: ngAutomationID}}
	)

	err = store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
		if ngAtuomation, err = loadNgAutomation(ctx, s, ngAutomationID); err != nil {
			return err
		}

		if !svc.ac.CanReadNgAutomation(ctx, ngAtuomation) {
			return NgAutomationErrNotAllowedToRead()
		}

		if err = label.Load(ctx, svc.store, ngAtuomation); err != nil {
			return err
		}

		return nil
	})

	return ngAtuomation, svc.recordAction(ctx, wap, NgAutomationActionLookup, err)
}

// LookupByHandle finds the TAQ a caller working in projectID means by handle
// (see PickByHandle); a disabled one is found too, so a run of it says why
// it does not run
func (svc *ngAutomation) LookupByHandle(ctx context.Context, projectID uint64, handle string) (*types.NgAutomation, error) {
	rr, _, err := svc.Search(ctx, types.NgAutomationFilter{Handle: handle, Disabled: filter.StateInclusive})
	if err != nil {
		return nil, err
	}

	atm, n := PickByHandle(rr, func(a *types.NgAutomation) uint64 { return a.ProjectID }, projectID)
	switch {
	case n == 0:
		return nil, NgAutomationErrNotFound()
	case n > 1:
		return nil, fmt.Errorf("TAQ handle %q matches more than one TAQ; use its ID", handle)
	}

	return atm, nil
}

// guard refuses a write to a TAQ owned by a project that is not a draft.
func (svc *ngAutomation) guard(ctx context.Context, res *types.NgAutomation) error {
	return guardProjectWritable(ctx, svc.store, res.ProjectID)
}

// Create adds new ngAutomation resource and saves it into store
func (svc *ngAutomation) Create(ctx context.Context, new *types.NgAutomation) (automation *types.NgAutomation, err error) {
	var (
		wap   = &ngAutomationActionProps{ngAutomation: new}
		cUser = intAuth.GetIdentityFromContext(ctx).Identity()
	)

	err = store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) (err error) {
		if !svc.ac.CanCreateNgAutomation(ctx) && !svc.ac.CanBuildInProject(ctx, new.ProjectID) {
			return NgAutomationErrNotAllowedToCreate()
		}

		if !svc.canRunAs(ctx, new.RunAs) {
			return NgAutomationErrNotAllowedToSetRunAs()
		}

		if err = svc.guard(ctx, new); err != nil {
			return err
		}

		// Meta is a pointer and was dereferenced unguarded, so omitting it was a
		// nil panic and an HTTP 500 rather than a rejected request.
		if new.Meta == nil || new.Meta.Short == "" {
			return NgAutomationErrMissingName()
		}

		if !handle.IsValid(new.Handle) {
			return NgAutomationErrInvalidHandle()
		}

		if err = emptyEntry(new); err != nil {
			return err
		}

		if err = svc.uniqueCheck(ctx, new); err != nil {
			return err
		}

		if err = checkProjectRefs(ctx, s, new.ProjectID, "TAQ", taqProjectRefs(new.Triggers, new.Steps)); err != nil {
			return err
		}

		// Triggers carry an ID so paths can reference them. Only mint one where the
		// caller did not supply it: overwriting unconditionally orphans any
		// trigger->step path in the same payload, making a one-call create impossible.
		// Matches Update, which also fills zeros only.
		triggers := make(types.NgAutomationTriggerSet, len(new.Triggers))
		for i := range triggers {
			t := new.Triggers[i]
			if t.ID == 0 {
				t.ID = nextID()
			}
			triggers[i] = t
		}

		automation = &types.NgAutomation{
			ID:        nextID(),
			ProjectID: new.ProjectID,
			Handle:    new.Handle,
			Labels:    new.Labels,
			Meta:      new.Meta,
			Enabled:   new.Enabled,

			KeepSessions: new.KeepSessions,

			Scope:    new.Scope,
			Triggers: triggers,
			Steps:    new.Steps,
			Paths:    new.Paths,

			RunAs:     new.RunAs,
			OwnedBy:   cUser,
			CreatedAt: *now(),
			CreatedBy: cUser,
		}

		wap.ngAutomation = automation

		res, exec, err := svc.procAutomation(ctx, automation)
		if err != nil {
			return
		}

		if err = store.CreateAutomationNgAutomation(ctx, s, automation); err != nil {
			return
		}

		// registered once stored, so a refused write leaves nothing running
		if len(res.Issues) == 0 {
			eng, err := svc.engine(ctx)
			if err != nil {
				return err
			}

			err = eng.RegisterExecutable(ctx, exec)
			if err != nil {
				return err
			}

			err = svc.registerAutomation(ctx, automation)
			if err != nil {
				return err
			}
		}

		if err = label.Create(ctx, s, automation); err != nil {
			return
		}

		wap.setNew(automation)

		return
	})

	return automation, svc.recordAction(ctx, wap, NgAutomationActionCreate, err)
}

// Update modifies existing ngAutomation resource in the store
func (svc *ngAutomation) Update(ctx context.Context, upd *types.NgAutomation) (*types.NgAutomation, error) {
	return svc.updater(ctx, upd.ID, NgAutomationActionUpdate, func(ctx context.Context, res *types.NgAutomation) (ngAutomationChanges, error) {
		if upd.Meta == nil || upd.Meta.Short == "" {
			return ngAutomationUnchanged, NgAutomationErrMissingName()
		}

		if !svc.ac.CanUpdateNgAutomation(ctx, res) {
			return ngAutomationUnchanged, NgAutomationErrNotAllowedToUpdate()
		}

		if err := checkProjectRefs(ctx, svc.store, res.ProjectID, "TAQ", taqProjectRefs(upd.Triggers, upd.Steps)); err != nil {
			return ngAutomationUnchanged, err
		}

		handler := svc.handleUpdate(upd)
		return handler(ctx, res)
	})
}

func (svc *ngAutomation) DeleteByID(ctx context.Context, ngAutomationID uint64) error {
	return trim1st(svc.updater(ctx, ngAutomationID, NgAutomationActionDelete, func(ctx context.Context, res *types.NgAutomation) (ngAutomationChanges, error) {
		changes, err := svc.handleDelete(ctx, res)
		if err != nil {
			return ngAutomationUnchanged, err
		}

		return changes, err
	}))
}

func (svc *ngAutomation) UndeleteByID(ctx context.Context, ngAutomationID uint64) error {
	return trim1st(svc.updater(ctx, ngAutomationID, NgAutomationActionUndelete, func(ctx context.Context, res *types.NgAutomation) (ngAutomationChanges, error) {
		var (
			changes, err = svc.handleUndelete(ctx, res)
		)

		if err != nil {
			return ngAutomationUnchanged, err
		}

		return changes, err

	}))
}

// ExecTriggered runs a TAQ for one of its own triggers or a chatbot hook.
// Who may fire those was settled when they were configured, so the read and
// execute checks every other run passes through do not apply.
func (svc *ngAutomation) ExecTriggered(ctx context.Context, automationID uint64, p types.NgAutomationExecParams) (out *execTypes.ExecutionResult, err error) {
	aProps := &ngAutomationActionProps{ngAutomation: &types.NgAutomation{ID: automationID}}

	err = func() error {
		if err := svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}

		out, err = svc.execAndWait(aProps.begin(ctx), aProps, automationID, p, false)
		return err
	}()

	return out, svc.recordAction(ctx, aProps, NgAutomationActionExecAndWait, err)
}

// canRun refuses a caller who cannot read and execute the TAQ.
func (svc *ngAutomation) canRun(ctx context.Context, atm *types.NgAutomation) error {
	if !svc.ac.CanReadNgAutomation(ctx, atm) {
		return NgAutomationErrNotAllowedToRead()
	}

	if !svc.ac.CanExecuteNgAutomation(ctx, atm) {
		return NgAutomationErrNotAllowedToExecute()
	}

	return nil
}

func (svc *ngAutomation) onExec(ctx context.Context, props *ngAutomationActionProps, automationID uint64, p types.NgAutomationExecParams) (executionID id.ID, err error) {
	atm, loadErr := loadNgAutomation(ctx, svc.store, automationID)
	if loadErr != nil {
		return id.Zero(), loadErr
	}

	props.setNgAutomation(atm)

	if atm.DeletedAt != nil {
		return id.Zero(), NgAutomationErrNotFound()
	}

	if err = svc.canRun(ctx, atm); err != nil {
		return id.Zero(), err
	}

	// a traced run keeps every frame with its variables; it is meant for
	// those who design the TAQ, and runs one that is disabled
	if p.Trace && !svc.ac.CanUpdateNgAutomation(ctx, atm) {
		return id.Zero(), NgAutomationErrNotAllowedToUpdate()
	}

	if !atm.Enabled && !p.Trace {
		return id.Zero(), NgAutomationErrDisabled()
	}

	if err = unresolvedIssues(atm); err != nil {
		return id.Zero(), err
	}

	var runner intAuth.Identifiable
	p.Input, runner, err = svc.injectIdentities(ctx, atm.RunAs, p.Input)
	if err != nil {
		return
	}

	eng, err := svc.engine(ctx)
	if err != nil {
		return
	}

	executionID, err = eng.Execute(props.begin(ctx), id.MustNumID(automationID), 0, execTypes.ExecutionParams{
		Runner:       runner,
		EntryPoint:   p.EntryPoint,
		Input:        p.Input,
		EventType:    p.EventType,
		ResourceType: p.ResourceType,
		Trace:        p.Trace,
		KeepFor:      atm.KeepSessions,
	})
	return executionID, engineStartError(err)
}

// engineStartError is the error a run the engine refused to start reads as
func engineStartError(err error) error {
	if errors.Is(err, manager.ErrCallStackExceeded) {
		return NgAutomationErrMaximumCallStackSizeExceeded()
	}
	return err
}

func (svc *ngAutomation) onExecAndWait(ctx context.Context, props *ngAutomationActionProps, automationID uint64, p types.NgAutomationExecParams) (out *execTypes.ExecutionResult, err error) {
	return svc.execAndWait(props.begin(ctx), props, automationID, p, true)
}

func (svc *ngAutomation) execAndWait(ctx context.Context, props *ngAutomationActionProps, automationID uint64, p types.NgAutomationExecParams, checkAccess bool) (out *execTypes.ExecutionResult, err error) {
	entryPoint := p.EntryPoint
	atm, loadErr := loadNgAutomation(ctx, svc.store, automationID)
	if loadErr != nil {
		return nil, loadErr
	}

	props.setNgAutomation(atm)

	if atm.DeletedAt != nil {
		return nil, NgAutomationErrNotFound()
	}

	if checkAccess {
		if err = svc.canRun(ctx, atm); err != nil {
			return nil, err
		}
	}

	// a traced run keeps every frame with its variables; it is meant for
	// those who design the TAQ, and runs one that is disabled
	if p.Trace && !svc.ac.CanUpdateNgAutomation(ctx, atm) {
		return nil, NgAutomationErrNotAllowedToUpdate()
	}

	if !atm.Enabled && !p.Trace {
		return nil, NgAutomationErrDisabled()
	}

	if err = unresolvedIssues(atm); err != nil {
		return nil, err
	}

	// the trigger the run starts from checks the input, and names the event
	// the run is recorded under when the caller did not
	if t, err := entryTrigger(atm, entryPoint); err != nil {
		return nil, err
	} else if t != nil {
		entryPoint = t.Handle
		if err := validateAgenticInput(t.InputSchema, p.Input); err != nil {
			return nil, err
		}
		if p.EventType == "" && p.ResourceType == "" {
			p.EventType, p.ResourceType = t.EventType, t.ResourceType
		}
	}

	var runner intAuth.Identifiable
	p.Input, runner, err = svc.injectIdentities(ctx, atm.RunAs, p.Input)
	if err != nil {
		return
	}

	eng, err := svc.engine(ctx)
	if err != nil {
		return
	}

	out, err = eng.ExecuteAndWait(ctx, id.MustNumID(automationID), 0, execTypes.ExecutionParams{
		Runner:       runner,
		EntryPoint:   entryPoint,
		Input:        p.Input,
		EventType:    p.EventType,
		ResourceType: p.ResourceType,
		Trace:        p.Trace,
		KeepFor:      atm.KeepSessions,
	})
	return out, engineStartError(err)
}

// entryTrigger is the trigger a run starts from: the one whose handle the
// caller named, or the first. A handle no trigger has is refused.
func entryTrigger(atm *types.NgAutomation, handle string) (*types.NgAutomationTrigger, error) {
	if handle == "" {
		if len(atm.Triggers) == 0 {
			return nil, nil
		}
		return atm.Triggers[0], nil
	}

	for _, t := range atm.Triggers {
		if t.Handle == handle {
			return t, nil
		}
	}

	return nil, NgAutomationErrUnknownEntryPoint(&ngAutomationActionProps{entry: handle}).Apply(errors.Meta("entry", handle))
}

// emptyEntry refuses a TAQ whose trigger, step, path, argument or result list
// holds a null; every reader of those lists dereferences each entry
func emptyEntry(atm *types.NgAutomation) error {
	refuse := func(entry string) error {
		return NgAutomationErrEmptyEntry(&ngAutomationActionProps{entry: entry}).Apply(errors.Meta("entry", entry))
	}

	for _, t := range atm.Triggers {
		if t == nil {
			return refuse("trigger")
		}
	}

	for _, p := range atm.Paths {
		if p == nil {
			return refuse("path")
		}
	}

	for _, st := range atm.Steps {
		if st == nil {
			return refuse("step")
		}

		for _, a := range st.Arguments {
			if a == nil {
				return refuse(fmt.Sprintf("argument on step %q", st.Handle))
			}
		}

		for _, r := range st.Results {
			if r == nil {
				return refuse(fmt.Sprintf("result on step %q", st.Handle))
			}
		}
	}

	return nil
}

// unresolvedIssues refuses a run of a TAQ with issues: it is never registered
// as an executable, so the engine would answer the opaque "executable not
// found", or run the graph saved before it broke
func unresolvedIssues(atm *types.NgAutomation) error {
	if len(atm.Issues) == 0 {
		return nil
	}

	mm := make([]string, 0, len(atm.Issues))
	for _, is := range atm.Issues {
		if is != nil {
			mm = append(mm, is.Message)
		}
	}

	issues := strings.Join(mm, "; ")
	return NgAutomationErrUnresolvedIssues(&ngAutomationActionProps{ngAutomation: atm, issues: issues}).Apply(errors.Meta("issues", issues))
}

// injectIdentities resolves the invoker (from ctx) and runner (from runAsID, defaulting
// to invoker) to full *system/types.User values and injects them as typed expr vars
// into the execution input scope; a run-as user is looked up for every run, and
// the run is refused when that user is suspended or deleted. The runner is nil
// when the run runs as its invoker.
func (svc *ngAutomation) injectIdentities(ctx context.Context, runAsID uint64, input *expr.Vars) (_ *expr.Vars, runner intAuth.Identifiable, err error) {
	sysCtx := intAuth.SetIdentityToContext(ctx, intAuth.ServiceUser())

	if input == nil {
		input = &expr.Vars{}
	}

	invokerIdentity := intAuth.GetIdentityFromContext(ctx)
	invokerUser, err := DefaultUser.FindByAny(sysCtx, invokerIdentity.Identity())
	if err != nil {
		return nil, nil, fmt.Errorf("failed to resolve invoker user: %w", err)
	}

	invokerExpr, err := sysAutomation.NewUser(invokerUser)
	if err != nil {
		return nil, nil, err
	}
	_ = input.AssignFieldValue("invoker", invokerExpr)

	runnerExpr := invokerExpr
	if runAsID > 0 {
		runnerUser, err := DefaultUser.FindByAny(sysCtx, runAsID)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to resolve runner user: %w", err)
		}
		if !runnerUser.Valid() {
			return nil, nil, NgAutomationErrRunAsInvalid()
		}
		runnerExpr, err = sysAutomation.NewUser(runnerUser)
		if err != nil {
			return nil, nil, err
		}
		runner = runnerUser
	}
	_ = input.AssignFieldValue("runner", runnerExpr)

	return input, runner, nil
}

// readableNgAutomation loads a TAQ whose runs the caller asks for; a deleted
// TAQ's runs stay readable to whoever can read the TAQ
func (svc *ngAutomation) readableNgAutomation(ctx context.Context, props *ngAutomationActionProps, automationID uint64) error {
	atm, err := loadNgAutomation(ctx, svc.store, automationID)
	if err != nil {
		return err
	}

	props.setNgAutomation(atm)
	if !svc.ac.CanReadNgAutomation(ctx, atm) {
		return NgAutomationErrNotAllowedToRead()
	}

	return nil
}

func (svc *ngAutomation) onGetExecutions(ctx context.Context, props *ngAutomationActionProps, automationID uint64) (out []*execTypes.ExecutionResult, err error) {
	if err = svc.readableNgAutomation(ctx, props, automationID); err != nil {
		return
	}

	f := types.NgExecutionFilter{AutomationID: id.Strings(automationID)}
	f.Limit = ngExecutionListLimit

	out, _, err = searchNgExecutions(ctx, svc.store, f)
	return
}

// onGetExecutionTrace reads the frames of a run in progress, or of a traced
// run that ended in the last traceRetention, from the engine; any other run's
// frames are the ones stored with it, which only a failed untraced run has
func (svc *ngAutomation) onGetExecutionTrace(ctx context.Context, props *ngAutomationActionProps, exeID, executionID uint64, rev int) (out []execTypes.StackFrame, err error) {
	if err = svc.readableNgAutomation(ctx, props, exeID); err != nil {
		return
	}

	eng, err := svc.engine(ctx)
	if err != nil {
		return
	}

	out, err = eng.GetExecutionTrace(ctx, id.MustNumID(exeID), 0, id.MustNumID(executionID))
	if !engineDroppedRun(err) {
		return
	}

	row, err := store.LookupAutomationNgExecutionByID(ctx, svc.store, executionID)
	if errors.Is(err, store.ErrNotFound) || (err == nil && row.AutomationID != exeID) {
		return nil, NgAutomationErrExecutionNotFound(props)
	}
	if err != nil {
		return nil, err
	}

	return ngExecutionFrames(row), nil
}

// onStopExecution stops a queued or running run of the TAQ; a deleted TAQ's
// runs can still be stopped
func (svc *ngAutomation) onStopExecution(ctx context.Context, props *ngAutomationActionProps, automationID, executionID uint64) error {
	atm, err := loadNgAutomation(ctx, svc.store, automationID)
	if err != nil {
		return err
	}

	props.setNgAutomation(atm)
	if !svc.ac.CanManageExecutionsOnNgAutomation(ctx, atm) {
		return NgAutomationErrNotAllowedToManageExecutions()
	}

	eng, err := svc.engine(ctx)
	if err != nil {
		return err
	}

	err = eng.StopExecution(ctx, id.MustNumID(automationID), numID(executionID))
	if errors.Is(err, manager.ErrExecutionNotFound) {
		return NgAutomationErrExecutionNotRunning(props)
	}
	return err
}

// onGetAllExecutions lists the runs of the TAQs the caller can read, in the
// filter's project when it names one; the readable TAQs are collected first
// because the store calls Check with the rows cursor still open
func (svc *ngAutomation) onGetAllExecutions(ctx context.Context, _ *ngAutomationActionProps, f types.NgExecutionFilter) (out []*execTypes.ExecutionResult, fOut types.NgExecutionFilter, err error) {
	if !svc.ac.CanSearchNgAutomations(ctx) {
		return nil, f, NgAutomationErrNotAllowedToSearch()
	}

	atms, _, err := store.SearchAutomationNgAutomations(ctx, svc.store, types.NgAutomationFilter{
		ProjectID: f.ProjectID,
		Deleted:   filter.StateInclusive,
		Disabled:  filter.StateInclusive,
		Check: func(atm *types.NgAutomation) (bool, error) {
			return svc.ac.CanReadNgAutomation(ctx, atm), nil
		},
	})
	if err != nil {
		return nil, f, err
	}

	readable := make(map[uint64]bool, len(atms))
	for _, atm := range atms {
		readable[atm.ID] = true
	}

	f.Check = func(row *types.NgExecution) (bool, error) {
		return readable[row.AutomationID], nil
	}

	return searchNgExecutions(ctx, svc.store, f)
}

func (svc ngAutomation) uniqueCheck(ctx context.Context, res *types.NgAutomation) (err error) {
	// Scoped to the project, matching the store lookup. A handle is unique
	// WITHIN a project, not globally: a project revision branch copies its
	// automations into the draft, so the same handle deliberately exists in both
	// revisions at once (see system/service/project_revision_clone.go).
	if res.Handle != "" {
		if e, _ := store.LookupAutomationNgAutomationByProjectIDHandle(ctx, svc.store, res.ProjectID, res.Handle); e != nil && e.ID != res.ID {
			return NgAutomationErrHandleNotUnique()
		}
	}

	return nil
}

func (svc *ngAutomation) updater(ctx context.Context, ngAutomationID uint64, action func(...*ngAutomationActionProps) *ngAutomationAction, fn ngAutomationUpdateHandler) (*types.NgAutomation, error) {
	var (
		changes ngAutomationChanges
		old     *types.NgAutomation
		res     *types.NgAutomation
		aProps  = &ngAutomationActionProps{ngAutomation: &types.NgAutomation{ID: ngAutomationID}}
		err     error
	)

	err = store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) (err error) {

		res, err = loadNgAutomation(ctx, s, ngAutomationID)
		if err != nil {
			return
		}

		if err = svc.guard(ctx, res); err != nil {
			return
		}

		old = res.Clone()

		res.Issues = nil

		if err = label.Load(ctx, svc.store, res); err != nil {
			return err
		}

		aProps.setNgAutomation(res)
		aProps.setUpdate(res)

		if changes, err = fn(ctx, res); err != nil {
			return err
		}

		// Triggers
		triggers := make(types.NgAutomationTriggerSet, len(res.Triggers))
		for i := range triggers {
			t := res.Triggers[i]

			if t.ID == 0 {
				t.ID = nextID()
			}

			triggers[i] = t
		}

		res.Triggers = triggers

		res, exec, err := svc.procAutomation(ctx, res)
		if err != nil {
			return
		}

		if changes&ngAutomationChanged > 0 || len(res.Issues) > 0 {
			if err = store.UpdateAutomationNgAutomation(ctx, s, res); err != nil {
				return err
			}
		}

		if changes&ngAutomationLabelsChanged > 0 {
			if err = label.Update(ctx, s, res); err != nil {
				return
			}
		}

		// registered once stored, so a refused write leaves the running
		// definition as it was
		eng, err := svc.engine(ctx)
		if err != nil {
			return err
		}

		if err = svc.syncExecutable(ctx, eng, res, exec); err != nil {
			return err
		}

		return svc.registerAutomation(ctx, res)
	})

	return res, svc.recordAction(ctx, aProps, action, err, old, res)
}

func (svc ngAutomation) handleUpdate(upd *types.NgAutomation) ngAutomationUpdateHandler {
	return func(ctx context.Context, res *types.NgAutomation) (changes ngAutomationChanges, err error) {
		if res.DeletedAt != nil {
			return ngAutomationUnchanged, NgAutomationErrNotFound()
		}

		if isStale(upd.UpdatedAt, res.UpdatedAt, res.CreatedAt) {
			return ngAutomationUnchanged, NgAutomationErrStaleData()
		}

		if upd.Handle != res.Handle && !handle.IsValid(upd.Handle) {
			return ngAutomationUnchanged, NgAutomationErrInvalidHandle()
		}

		if err := emptyEntry(upd); err != nil {
			return ngAutomationUnchanged, err
		}

		// the update payload carries no project; the stored TAQ's is the one
		if err := svc.uniqueCheck(ctx, &types.NgAutomation{ID: res.ID, ProjectID: res.ProjectID, Handle: upd.Handle}); err != nil {
			return ngAutomationUnchanged, err
		}

		if !svc.ac.CanUpdateNgAutomation(ctx, res) {
			return ngAutomationUnchanged, NgAutomationErrNotAllowedToUpdate()
		}

		if res.Handle != upd.Handle {
			changes |= ngAutomationChanged
			res.Handle = upd.Handle
		}

		if res.Enabled != upd.Enabled {
			changes |= ngAutomationChanged | ngAutomationDefChanged
			res.Enabled = upd.Enabled
		}

		if res.KeepSessions != upd.KeepSessions {
			changes |= ngAutomationChanged
			res.KeepSessions = upd.KeepSessions
		}

		if upd.Labels != nil {
			if label.Changed(res.Labels, upd.Labels) {
				changes |= ngAutomationLabelsChanged
				res.Labels = upd.Labels
			}
		}

		if upd.Meta != nil {
			if !reflect.DeepEqual(upd.Meta, res.Meta) {
				changes |= ngAutomationChanged
				res.Meta = upd.Meta
			}
		}

		if upd.Scope != nil {
			if !reflect.DeepEqual(upd.Scope, res.Scope) {
				changes |= ngAutomationChanged | ngAutomationDefChanged
				res.Scope = upd.Scope
			}
		}

		if upd.Triggers != nil {
			if !reflect.DeepEqual(upd.Triggers, res.Triggers) {
				changes |= ngAutomationChanged | ngAutomationDefChanged
				res.Triggers = upd.Triggers
			}
		}

		if upd.Steps != nil {
			if !reflect.DeepEqual(upd.Steps, res.Steps) {
				changes |= ngAutomationChanged | ngAutomationDefChanged
				res.Steps = upd.Steps
			}
		}

		if upd.Paths != nil {
			if !reflect.DeepEqual(upd.Paths, res.Paths) {
				changes |= ngAutomationChanged | ngAutomationDefChanged
				res.Paths = upd.Paths
			}
		}

		if res.RunAs != upd.RunAs {
			changes |= ngAutomationChanged | ngAutomationDefChanged
			res.RunAs = upd.RunAs
		}

		// Making the TAQ run as another user, or changing what it does while
		// it does, acts with that user's rights.
		if changes&ngAutomationDefChanged > 0 && !svc.canRunAs(ctx, res.RunAs) {
			return changes, NgAutomationErrNotAllowedToSetRunAs()
		}

		if upd.OwnedBy != 0 && res.OwnedBy != upd.OwnedBy {
			// The owner gets permissions through contextual roles.
			if !svc.ac.CanGrant(ctx) {
				return changes, NgAutomationErrNotAllowedToChangeOwner()
			}
			changes |= ngAutomationChanged
			res.OwnedBy = upd.OwnedBy
		}

		if changes&ngAutomationChanged > 0 {
			res.UpdatedAt = now()
		}

		return
	}
}

func (svc ngAutomation) handleDelete(ctx context.Context, res *types.NgAutomation) (ngAutomationChanges, error) {
	if !svc.ac.CanDeleteNgAutomation(ctx, res) {
		return ngAutomationUnchanged, NgAutomationErrNotAllowedToDelete()
	}

	if res.DeletedAt != nil {
		// ngAutomation already deleted
		return ngAutomationUnchanged, nil
	}

	res.DeletedAt = now()
	return ngAutomationChanged, nil
}

func (svc ngAutomation) handleUndelete(ctx context.Context, res *types.NgAutomation) (ngAutomationChanges, error) {
	if !svc.ac.CanUndeleteNgAutomation(ctx, res) {
		return ngAutomationUnchanged, NgAutomationErrNotAllowedToUndelete()
	}

	if res.DeletedAt == nil {
		// ngAutomation not deleted
		return ngAutomationUnchanged, nil
	}

	res.DeletedAt = nil
	return ngAutomationChanged, nil
}

func (svc *ngAutomation) onLoad(ctx context.Context, _ *ngAutomationActionProps) error {
	var (
		set, _, err = store.SearchAutomationNgAutomations(ctx, svc.store, types.NgAutomationFilter{
			Deleted:  filter.StateExcluded,
			Disabled: filter.StateInclusive,
		})
	)
	if err != nil {
		return err
	}

	// @todo Load currently registers every automation into the engine for the
	//       scope on ctx (system scope at boot). Once automations are loaded
	//       per project, resolve the engine per automation's scope instead.
	eng, err := svc.engine(ctx)
	if err != nil {
		return err
	}

	for _, atn := range set {
		stored := atn.Issues
		atn.Issues = nil

		atm, exe, err := svc.procAutomation(ctx, atn)
		if err != nil {
			// @todo?
			return err
		}

		// the issues are what the builder shows for a TAQ that is not
		// registered, so they follow the checks of the running server
		if !reflect.DeepEqual(issueLines(stored), issueLines(atm.Issues)) {
			if err = store.UpdateAutomationNgAutomation(ctx, svc.store, atm); err != nil {
				return err
			}
		}

		if len(atm.Issues) == 0 {
			err = eng.RegisterExecutable(ctx, exe)
			if err != nil {
				// @todo?
				return err
			}

			err = svc.registerAutomation(ctx, atm)
			if err != nil {
				// @todo?
				return err
			}
		}
	}

	return nil
}

func issueLines(ii types.NgAutomationIssueSet) (out []string) {
	for _, is := range ii {
		if is != nil {
			out = append(out, is.Code+": "+is.Message)
		}
	}
	return out
}

func loadNgAutomation(ctx context.Context, s store.Storer, ngAutomationID uint64) (res *types.NgAutomation, err error) {
	if ngAutomationID == 0 {
		return nil, NgAutomationErrInvalidID()
	}

	// @todo :)
	if res, err = store.LookupAutomationNgAutomationByID(ctx, s, ngAutomationID); errors.IsNotFound(err) {
		return nil, NgAutomationErrNotFound()
	}

	return
}

func (svc *ngAutomation) procAutomation(ctx context.Context, atm *types.NgAutomation) (out *types.NgAutomation, exe execTypes.Executable, err error) {
	out = atm

	exe, issues := ConvertNgAutomation(ctx, svc, out)
	if len(issues) > 0 {
		out.Issues = types.NgAutomationIssueSet(issues)
	}

	// Returns context with identity set to service user
	//
	// Current user (identity in the context) might not have
	// sufficient privileges to load info about invoker and runner
	sysUserCtx := func() context.Context {
		return intAuth.SetIdentityToContext(ctx, intAuth.ServiceUser())
	}

	// @todo this might not be the smartest thing, users might get invalidated after
	//       we add cache them as workflow runners
	if out.RunAs > 0 {
		if exe.RunAs, err = DefaultUser.FindByAny(sysUserCtx(), out.RunAs); err != nil {
			out.Issues = append(out.Issues, &types.NgAutomationIssue{
				Code:     types.IssueCodeRunAsLoadFailed,
				Severity: types.NgAutomationSeverityError,
				Message:  fmt.Sprintf("failed to load run-as user %d: %v", out.RunAs, err),
			})

			// The issue is the report; leaving err set on the named return would
			// abort Load and, with it, server boot over one broken automation.
			err = nil
		} else if !exe.RunAs.Valid() {
			out.Issues = append(out.Issues, &types.NgAutomationIssue{
				Code:     types.IssueCodeRunAsInvalid,
				Severity: types.NgAutomationSeverityError,
				Message:  fmt.Sprintf("invalid user %d used for workflow run-as", out.RunAs),
			})
		}
	}

	return
}

// SyncProject brings the eventbus registrations of a project's TAQs in line
// with the project: a draft's or a live revision's enabled TAQs are registered,
// a retired revision's are taken off.
func (svc *ngAutomation) SyncProject(ctx context.Context, projectID uint64) error {
	if projectID == 0 {
		return nil
	}

	// Deleted ones too, so a TAQ deleted with its project leaves the eventbus.
	set, _, err := store.SearchAutomationNgAutomations(ctx, svc.store, types.NgAutomationFilter{
		ProjectID: projectID,
		Deleted:   filter.StateInclusive,
		Disabled:  filter.StateInclusive,
	})
	if err != nil {
		return err
	}

	retired, err := svc.projectRetired(ctx, projectID)
	if err != nil {
		return err
	}

	if retired {
		for _, a := range set {
			svc.unregisterAutomation(a)
		}
		return nil
	}

	return svc.syncSet(ctx, set)
}

// SyncAutomations brings the given TAQs' executables and eventbus
// registrations in line with the store, whatever state each is in: an enabled
// one fires with the triggers it holds now, a disabled or deleted one does not.
func (svc *ngAutomation) SyncAutomations(ctx context.Context, automationIDs ...uint64) error {
	if len(automationIDs) == 0 {
		return nil
	}

	set, _, err := store.SearchAutomationNgAutomations(ctx, svc.store, types.NgAutomationFilter{
		AutomationID: id.Strings(automationIDs...),
		Deleted:      filter.StateInclusive,
		Disabled:     filter.StateInclusive,
	})
	if err != nil {
		return err
	}

	return svc.syncSet(ctx, set)
}

// syncSet compiles each TAQ as the store holds it, and registers or
// unregisters it accordingly
func (svc *ngAutomation) syncSet(ctx context.Context, set types.NgAutomationSet) error {
	var eng executionEngine
	for _, a := range set {
		a.Issues = nil

		atm, exe, err := svc.procAutomation(ctx, a)
		if err != nil {
			return err
		}

		if eng == nil {
			if eng, err = svc.engine(ctx); err != nil {
				return err
			}
		}

		if err = svc.syncExecutable(ctx, eng, atm, exe); err != nil {
			return err
		}

		if err = svc.registerAutomation(ctx, atm); err != nil {
			return err
		}
	}

	return nil
}

// syncExecutable puts a runnable TAQ's executable in the engine and takes a
// deleted or broken one's out; a run still using it keeps it until it ends,
// which is why the removal is not an error
func (svc *ngAutomation) syncExecutable(ctx context.Context, eng executionEngine, atm *types.NgAutomation, exe execTypes.Executable) error {
	if len(atm.Issues) == 0 && atm.DeletedAt == nil {
		return eng.RegisterExecutable(ctx, exe)
	}

	exeID := id.MustNumID(atm.ID)
	if err := eng.DeprecateExecutable(ctx, exeID, 0); err != nil {
		svc.services.log.Debug("executable not deprecated", logger.Uint64("automationID", atm.ID), zap.Error(err))
		return nil
	}

	if err := eng.RemoveExecutable(ctx, exeID, 0); err != nil {
		svc.services.log.Debug("executable not removed", logger.Uint64("automationID", atm.ID), zap.Error(err))
	}

	return nil
}

// projectRetired reports whether the TAQ's project is a retired revision.
func (svc *ngAutomation) projectRetired(ctx context.Context, projectID uint64) (bool, error) {
	return projectRetired(ctx, svc.store, projectID)
}

func (svc *ngAutomation) unregisterAutomation(a *types.NgAutomation) {
	svc.services.mux.Lock()
	defer svc.services.mux.Unlock()

	if ptrs, ok := svc.services.reg[a.ID]; ok {
		for _, ptr := range ptrs {
			svc.services.eventbus.Unregister(ptr)
		}
		delete(svc.services.reg, a.ID)
	}
}

// registerAutomation puts the TAQ's enabled triggers on the eventbus, or takes
// them off when the TAQ is disabled, deleted, broken or owned by a retired
// project revision.
func (svc *ngAutomation) registerAutomation(ctx context.Context, a *types.NgAutomation) error {
	if !a.Enabled || a.DeletedAt != nil || len(a.Issues) > 0 || len(a.Triggers) == 0 {
		svc.unregisterAutomation(a)
		return nil
	}

	sc, err := loadProjectScope(ctx, svc.store, a.ProjectID)
	if err != nil {
		return err
	} else if sc.retired {
		svc.unregisterAutomation(a)
		return nil
	}

	var runAs auth.Identifiable
	if a.RunAs > 0 {
		sysCtx := auth.SetIdentityToContext(ctx, auth.ServiceUser())
		if runAs, err = DefaultUser.FindByAny(sysCtx, a.RunAs); err != nil {
			return fmt.Errorf("failed to load run-as user %d: %w", a.RunAs, err)
		}
		if !runAs.Valid() {
			return fmt.Errorf("invalid user %d used for automation run-as", a.RunAs)
		}
	}

	log := svc.services.log.With(logger.Uint64("automationID", a.ID))

	svc.services.mux.Lock()
	defer svc.services.mux.Unlock()

	if svc.services.reg[a.ID] == nil {
		svc.services.reg[a.ID] = make(map[uint64]uintptr)
	}

	live := make(map[uint64]bool, len(a.Triggers))
	for _, t := range a.Triggers {
		if t != nil && t.Enabled {
			live[t.ID] = true
		}
	}

	// a trigger switched off or dropped from the TAQ comes off the eventbus
	for tID, ptr := range svc.services.reg[a.ID] {
		if !live[tID] {
			svc.services.eventbus.Unregister(ptr)
			delete(svc.services.reg[a.ID], tID)
		}
	}

	for _, t := range a.Triggers {
		if t == nil || !t.Enabled {
			continue
		}

		svc.registerTrigger(log, sc, a, t)
	}

	return nil
}

func (svc *ngAutomation) registerTrigger(log *zap.Logger, sc projectScope, a *types.NgAutomation, t *types.NgAutomationTrigger) {
	log = log.With(logger.Uint64("triggerID", t.ID))

	if t.ResourceType == "automation:trigger:agentic" {
		// EventBus is skipped for natively-executed agentic triggers
		if ptr := svc.services.reg[a.ID][t.ID]; ptr != 0 {
			svc.services.eventbus.Unregister(ptr)
			delete(svc.services.reg[a.ID], t.ID)
		}
		return
	}

	// Always unregister existing handler
	if ptr := svc.services.reg[a.ID][t.ID]; ptr != 0 {
		svc.services.eventbus.Unregister(ptr)
		delete(svc.services.reg[a.ID], t.ID)
	}

	ops := append([]eventbus.HandlerRegOp{
		eventbus.On(t.EventType),
		eventbus.For(t.ResourceType),
		eventbus.Automation(),
	}, sc.handlerOps()...)

	for _, c := range t.Constraints {
		cnstr, err := triggerConstraint(c)
		if err != nil {
			// Skipping the constraint registers the trigger BROADER than it was
			// written — a compose:record trigger meant for one module would fire
			// across every namespace — so an unusable constraint has to stop the
			// registration rather than be passed over.
			log.Error("refusing to register trigger with an unusable constraint",
				zap.Any("constraint", c),
				zap.Error(err),
			)
			return
		}
		ops = append(ops, eventbus.Constraint(cnstr))
	}

	handlerFn := makeAutomationHandler(svc, a, t)
	svc.services.reg[a.ID][t.ID] = svc.services.eventbus.Register(handlerFn, ops...)

	log.Debug("trigger registered",
		zap.String("eventType", t.EventType),
		zap.String("resourceType", t.ResourceType),
		zap.Any("constraints", t.Constraints),
	)
}

// triggerConstraint builds the eventbus constraint a trigger registers with;
// the converter flags each one it rejects, so a refused trigger is an issue
func triggerConstraint(c types.NgTriggerConstraint) (eventbus.ConstraintMatcher, error) {
	name, op, values, err := prepConstraintBits(c)
	if err != nil {
		return nil, err
	}

	cnstr, err := eventbus.ConstraintMaker(name, op, values...)
	if err == eventbus.ErrUnsupportedOp {
		return nil, fmt.Errorf("operator %q is not supported", op)
	}
	return cnstr, err
}

// @todo expand when needed; will probably need some custom handler on the trigger
func prepConstraintBits(c types.NgTriggerConstraint) (name string, _ string, values []string, err error) {
	if len(c.Values) == 0 {
		return c.Name, c.Op, nil, nil
	}

	typ := c.Values[0].Type
	for _, v := range c.Values {
		if v.Type != typ {
			err = fmt.Errorf("its values must all be of one type")
			return
		}

		values = append(values, v.Value)
	}

	var ok bool
	if name, ok = types.TriggerConstraintMatchName(c.Name, typ); !ok {
		err = fmt.Errorf("unknown constraint type %q (expected ID, Handle or String)", typ)
		return
	}

	return name, c.Op, values, nil
}

func makeAutomationHandler(svc *ngAutomation, a *types.NgAutomation, t *types.NgAutomationTrigger) eventbus.HandlerFn {
	run := func(ctx context.Context, ev eventbus.Event) error {
		var scope *expr.Vars
		if dec, ok := ev.(varsEncoder); ok {
			var err error
			if scope, err = dec.EncodeVars(); err != nil {
				return err
			}
		}

		out, err := svc.ExecTriggered(ctx, a.ID, types.NgAutomationExecParams{
			EntryPoint:   t.Handle,
			EventType:    t.EventType,
			ResourceType: t.ResourceType,
			Input:        t.Input.MustMerge(scope),
		})
		if err != nil {
			return err
		}

		// a failed run fails the event, so a before-save TAQ refuses the save
		return taqTriggerFailure(a, t, NgRunError(out))
	}

	return func(ctx context.Context, ev eventbus.Event) error {
		return withFailedTAQ(run(ctx, ev), a)
	}
}

// withFailedTAQ names TAQ a on err, so whoever logs the error can say which
// TAQ failed
func withFailedTAQ(err error, a *types.NgAutomation) error {
	if err == nil {
		return nil
	}

	e, ok := err.(*errors.Error)
	if !ok {
		e = errors.New(errors.KindInternal, err.Error(), errors.Wrap(err))
	}

	return e.Apply(errors.Meta(NgRunTAQMetaKey{}, NgRunTAQ{ID: a.ID, Name: a.Meta.Short}))
}

// taqTriggerFailure names the TAQ, the step and the event a triggered run
// failed on, so the error reads on its own where the event was raised; an
// error step's message is shown as its author wrote it
func taqTriggerFailure(a *types.NgAutomation, t *types.NgAutomationTrigger, err error) error {
	var raised *execTypes.RaisedError
	if err == nil || errors.As(err, &raised) {
		return err
	}

	name := a.Handle
	if a.Meta != nil && a.Meta.Short != "" {
		name = a.Meta.Short
	}
	if name == "" {
		name = strconv.FormatUint(a.ID, 10)
	}

	var (
		at     string
		reason = err
		se     *runtime.StepFailedError
	)

	if errors.As(err, &se) {
		reason = se.Err
		step := se.Handle
		for _, st := range a.Steps {
			if st != nil && st.Handle == se.Handle && st.Meta.Short != "" {
				step = st.Meta.Short
				break
			}
		}

		at = fmt.Sprintf(" at step %q", step)
		if step == "" {
			at = fmt.Sprintf(" at step %s", se.StepID)
		}
	}

	return errors.Restate(err, "TAQ %q failed%s%s: %s", name, at, eventbus.Moment(t.EventType, t.ResourceType), reason.Error())
}

// NgRunFailedTAQ returns the TAQ a failed triggered run named in err, if any.
func NgRunFailedTAQ(err error) (NgRunTAQ, bool) {
	var e *errors.Error
	if !errors.As(err, &e) {
		return NgRunTAQ{}, false
	}
	v, ok := e.MetaValue(NgRunTAQMetaKey{})
	if !ok {
		return NgRunTAQ{}, false
	}
	taq, ok := v.(NgRunTAQ)
	return taq, ok
}

// NgRunError is the error a TAQ run that waited for its end failed with, or
// nil when it did not fail; a waited run reports its failure in the result,
// not as an error, so that the caller still gets its ID and trace
func NgRunError(out *execTypes.ExecutionResult) error {
	if out == nil || out.Status != execTypes.StatusFailed {
		return nil
	}

	var raised *execTypes.RaisedError
	if errors.As(out.Err, &raised) {
		return errors.New(errors.KindAutomation, raised.Message).Wrap(out.Err)
	}

	if out.Error == "" {
		return errors.Newf(errors.KindAutomation, "automation %s failed", out.ExecutableID.Value())
	}

	return errors.New(errors.KindAutomation, out.Error).Wrap(out.Err)
}

func validateAgenticInput(schema types.NgAutomationTriggerSchema, input *expr.Vars) error {
	if len(schema) == 0 {
		return nil
	}
	if input == nil {
		input = &expr.Vars{}
	}
	for _, p := range schema {
		if p.Required && !input.Has(p.Name) {
			return NgAutomationErrMissingInput(&ngAutomationActionProps{input: p.Name}).Apply(errors.Meta("input", p.Name))
		}
	}
	return nil
}

// canRunAs reports whether the caller may make a TAQ run as runAs: as the
// invoker (0) or themselves always, as anybody else only with the right to
// impersonate them — the rule workflows keep.
func (svc *ngAutomation) canRunAs(ctx context.Context, runAs uint64) bool {
	if runAs == 0 || runAs == intAuth.GetIdentityFromContext(ctx).Identity() {
		return true
	}
	return svc.ac.CanImpersonateUser(ctx, &sysTypes.User{ID: runAs})
}
