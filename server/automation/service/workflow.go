package service

import (
	"context"
	"fmt"
	"reflect"
	"strconv"
	"sync"

	"github.com/crusttech/human/server/automation/types"
	intAuth "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/handle"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/label"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/pkg/wfexec"
	"github.com/crusttech/human/server/store"
	sysTypes "github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

type (
	workflowServices struct {
		eventbus workflowEventTriggerHandler
		triggers *trigger
		session  *session
		opt      options.WorkflowOpt
		log      *zap.Logger
		// cache of workflows, graphs to workflow ID (key, uint64)
		cache    map[uint64]*wfCacheItem
		muxCache *sync.RWMutex
		// (project, handle) to workflow index
		wIndex    map[wfHandleKey]uint64
		muxWIndex *sync.RWMutex
		// workflow function registry
		reg         *registry
		corredorOpt options.CorredorOpt
		parser      expr.Parsable
	}

	// wfHandleKey names a workflow by its handle within a project; project 0
	// holds the workflows outside any project.
	wfHandleKey struct {
		projectID uint64
		handle    string
	}

	wfCacheItem struct {
		wf *types.Workflow

		// caching exec graph
		g *wfexec.Graph
	}

	workflowAccessController interface {
		CanBuildInProject(context.Context, uint64) bool
		CanSearchWorkflows(context.Context) bool
		CanCreateWorkflow(context.Context) bool
		CanReadWorkflow(context.Context, *types.Workflow) bool
		CanUpdateWorkflow(context.Context, *types.Workflow) bool
		CanDeleteWorkflow(context.Context, *types.Workflow) bool
		CanUndeleteWorkflow(context.Context, *types.Workflow) bool
		CanManageSessionsOnWorkflow(context.Context, *types.Workflow) bool
		CanImpersonateUser(context.Context, *sysTypes.User) bool
		CanGrant(context.Context) bool

		Grant(ctx context.Context, rr ...*rbac.Rule) error

		workflowExecController
	}

	workflowExecController interface {
		CanExecuteWorkflow(context.Context, *types.Workflow) bool
	}

	workflowEventTriggerHandler interface {
		Register(h eventbus.HandlerFn, ops ...eventbus.HandlerRegOp) uintptr
		Unregister(ptrs ...uintptr)
	}

	workflowInvokerCtxKey struct{}
)

func Workflow(log *zap.Logger, corredorOpt options.CorredorOpt, opt options.WorkflowOpt) *workflow {
	return &workflow{
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		ac:        DefaultAccessControl,
		services: &workflowServices{
			log:         log,
			opt:         opt,
			triggers:    DefaultTrigger,
			session:     DefaultSession,
			eventbus:    eventbus.Service(),
			cache:       make(map[uint64]*wfCacheItem),
			wIndex:      make(map[wfHandleKey]uint64),
			muxCache:    &sync.RWMutex{},
			muxWIndex:   &sync.RWMutex{},
			parser:      expr.NewParser(),
			reg:         Registry(),
			corredorOpt: corredorOpt,
		},
	}
}

func (svc *workflow) FindByID(ctx context.Context, workflowID uint64) (wf *types.Workflow, err error) {
	var (
		wap = &workflowActionProps{workflow: &types.Workflow{ID: workflowID}}
	)

	err = store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
		if wf, err = loadWorkflow(ctx, s, workflowID); err != nil {
			return err
		}

		if !svc.ac.CanReadWorkflow(ctx, wf) {
			return WorkflowErrNotAllowedToRead()
		}

		if err = label.Load(ctx, svc.store, wf); err != nil {
			return err
		}

		return nil
	})

	return wf, svc.recordAction(ctx, wap, WorkflowActionLookup, err)
}

// LookupByHandle finds the workflow a caller working in projectID means by
// handle (see PickByHandle)
func (svc *workflow) LookupByHandle(ctx context.Context, projectID uint64, handle string) (*types.Workflow, error) {
	rr, _, err := svc.Search(ctx, types.WorkflowFilter{Handle: handle})
	if err != nil {
		return nil, err
	}

	wf, n := PickByHandle(rr, func(w *types.Workflow) uint64 { return w.ProjectID }, projectID)
	switch {
	case n == 0:
		return nil, WorkflowErrNotFound()
	case n > 1:
		return nil, fmt.Errorf("workflow handle %q matches more than one workflow; use its ID", handle)
	}

	return wf, nil
}

// guard refuses a write to a workflow owned by a project that is not a draft.
func (svc *workflow) guard(ctx context.Context, res *types.Workflow) error {
	return guardProjectWritable(ctx, svc.store, res.ProjectID)
}

// Create adds new workflow resource and saves it into store
// It updates service's cache
func (svc *workflow) Create(ctx context.Context, new *types.Workflow) (wf *types.Workflow, err error) {
	var (
		wap   = &workflowActionProps{workflow: new}
		cUser = intAuth.GetIdentityFromContext(ctx).Identity()
		g     *wfexec.Graph
	)

	err = store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) (err error) {
		if !svc.ac.CanCreateWorkflow(ctx) && !svc.ac.CanBuildInProject(ctx, new.ProjectID) {
			return WorkflowErrNotAllowedToCreate()
		}

		if err = svc.guard(ctx, new); err != nil {
			return err
		}

		// Meta is a pointer and was dereferenced unguarded, so omitting it was a
		// nil panic and an HTTP 500 rather than a rejected request. Update
		// already guards this; create did not.
		if new.Meta == nil || new.Meta.Name == "" {
			return WorkflowErrMissingName()
		}

		if !handle.IsValid(new.Handle) {
			return WorkflowErrInvalidHandle()
		}

		if err = svc.uniqueCheck(ctx, new); err != nil {
			return err
		}

		if !svc.canRunAs(ctx, new.RunAs) {
			return WorkflowErrNotAllowedToSetRunAs()
		}

		wf = &types.Workflow{
			ID:           nextID(),
			ProjectID:    new.ProjectID,
			Handle:       new.Handle,
			Labels:       new.Labels,
			Meta:         new.Meta,
			Enabled:      new.Enabled,
			KeepSessions: new.KeepSessions,

			Scope: new.Scope,
			Steps: new.Steps,
			Paths: new.Paths,

			RunAs:     new.RunAs,
			OwnedBy:   cUser,
			CreatedAt: *now(),
			CreatedBy: cUser,
		}

		wap.workflow = wf

		if err = checkProjectRefs(ctx, s, wf.ProjectID, "workflow", workflowProjectRefs(wf.Steps)); err != nil {
			return
		}

		if g, err = svc.validateWorkflow(ctx, wf); err != nil {
			return
		}

		svc.updateCache(wf, g)

		if len(wf.Issues) == 0 {
			if err = svc.services.triggers.registerWorkflows(ctx, wf); err != nil {
				return err
			}
		}

		if err = store.CreateAutomationWorkflow(ctx, s, wf); err != nil {
			return
		}

		if err = label.Create(ctx, s, wf); err != nil {
			return
		}

		wap.setNew(wf)

		return
	})

	return wf, svc.recordAction(ctx, wap, WorkflowActionCreate, err)
}

// Update modifies existing workflow resource in the store
func (svc *workflow) Update(ctx context.Context, upd *types.Workflow) (res *types.Workflow, err error) {
	var (
		old    *types.Workflow
		aProps = &workflowActionProps{workflow: &types.Workflow{ID: upd.ID}}
	)

	err = store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) (err error) {
		if res, err = loadWorkflow(ctx, s, upd.ID); err != nil {
			return
		}

		if err = label.Load(ctx, svc.store, res); err != nil {
			return err
		}

		old = res.Clone()
		aProps.setWorkflow(res)
		aProps.setUpdate(res)

		if err = svc.guard(ctx, res); err != nil {
			return
		}

		return svc.onUpdate(ctx, s, upd, res, aProps, nil, nil)
	})

	return res, svc.recordAction(ctx, aProps, WorkflowActionUpdate, err, old, res)
}

func (svc *workflow) DeleteByID(ctx context.Context, workflowID uint64) (err error) {
	var (
		aProps = &workflowActionProps{workflow: &types.Workflow{ID: workflowID}}
		res    *types.Workflow
	)

	err = store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) (err error) {
		if res, err = loadWorkflow(ctx, s, workflowID); err != nil {
			return
		}

		aProps.setWorkflow(res)

		if err = svc.guard(ctx, res); err != nil {
			return
		}

		return svc.onDelete(ctx, s, res, aProps)
	})

	return svc.recordAction(ctx, aProps, WorkflowActionDelete, err)
}

func (svc *workflow) UndeleteByID(ctx context.Context, workflowID uint64) (err error) {
	var (
		aProps = &workflowActionProps{workflow: &types.Workflow{ID: workflowID}}
		res    *types.Workflow
	)

	err = store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) (err error) {
		if res, err = loadWorkflow(ctx, s, workflowID); err != nil {
			return
		}

		aProps.setWorkflow(res)

		if err = svc.guard(ctx, res); err != nil {
			return
		}

		return svc.onUndelete(ctx, s, res, aProps)
	})

	return svc.recordAction(ctx, aProps, WorkflowActionUndelete, err)
}

// uniqueCheck refuses a handle another workflow of the same project holds.
func (svc workflow) uniqueCheck(ctx context.Context, res *types.Workflow) (err error) {
	if res.Handle != "" {
		if e, _ := store.LookupAutomationWorkflowByProjectIDHandle(ctx, svc.store, res.ProjectID, res.Handle); e != nil && e.ID != res.ID {
			return WorkflowErrHandleNotUnique()
		}
	}

	return nil
}

// onUpdate applies field changes from upd onto res, validates, updates the cache
// and trigger registrations, then persists.
func (svc *workflow) onUpdate(ctx context.Context, s store.Storer, upd, res *types.Workflow, aProps *workflowActionProps, _ func() error, _ func() error) error {
	if upd.Meta == nil || upd.Meta.Name == "" {
		return WorkflowErrMissingName()
	}

	if !svc.ac.CanUpdateWorkflow(ctx, res) {
		return WorkflowErrNotAllowedToUpdate()
	}

	if err := checkProjectRefs(ctx, s, res.ProjectID, "workflow", workflowProjectRefs(upd.Steps)); err != nil {
		return err
	}

	if isStale(upd.UpdatedAt, res.UpdatedAt, res.CreatedAt) {
		return WorkflowErrStaleData()
	}

	// res is loaded from the store, so res.Issues holds the persisted issue set.
	// Capture it before validateWorkflow recomputes it so we can detect issue
	// transitions (e.g. issues resolved) and re-persist even when no other field
	// changed — otherwise the read endpoint keeps serving stale issues.
	priorIssues := res.Issues

	if upd.Handle != res.Handle && !handle.IsValid(upd.Handle) {
		return WorkflowErrInvalidHandle()
	}

	if err := svc.uniqueCheck(ctx, &types.Workflow{ID: res.ID, ProjectID: res.ProjectID, Handle: upd.Handle}); err != nil {
		return err
	}

	changed := false
	logicChanged := false
	labelsChanged := false

	if res.Handle != upd.Handle {
		changed = true
		res.Handle = upd.Handle
	}
	if res.Enabled != upd.Enabled {
		changed = true
		logicChanged = logicChanged || upd.Enabled
		res.Enabled = upd.Enabled
	}
	if upd.Labels != nil && label.Changed(res.Labels, upd.Labels) {
		labelsChanged = true
		res.Labels = upd.Labels
	}
	if res.KeepSessions != upd.KeepSessions {
		changed = true
		res.KeepSessions = upd.KeepSessions
	}
	if upd.Meta != nil && !reflect.DeepEqual(upd.Meta, res.Meta) {
		changed = true
		res.Meta = upd.Meta
	}
	if upd.Scope != nil && !reflect.DeepEqual(upd.Scope, res.Scope) {
		changed = true
		logicChanged = true
		res.Scope = upd.Scope
	}
	if upd.Steps != nil && !reflect.DeepEqual(upd.Steps, res.Steps) {
		changed = true
		logicChanged = true
		res.Steps = upd.Steps
	}
	if upd.Paths != nil && !reflect.DeepEqual(upd.Paths, res.Paths) {
		changed = true
		logicChanged = true
		res.Paths = upd.Paths
	}
	if res.RunAs != upd.RunAs {
		if !svc.canRunAs(ctx, upd.RunAs) {
			return WorkflowErrNotAllowedToSetRunAs()
		}

		changed = true
		res.RunAs = upd.RunAs
	}

	// Changing what the workflow does while it runs as another user
	// executes that change with the other user's rights, so it takes
	// the same permission as making the workflow run as them
	if logicChanged && !svc.canRunAs(ctx, res.RunAs) {
		return WorkflowErrNotAllowedToSetRunAs()
	}
	if upd.OwnedBy != 0 && res.OwnedBy != upd.OwnedBy {
		// owner gets permissions through contextual roles
		if !svc.ac.CanGrant(ctx) {
			return WorkflowErrNotAllowedToChangeOwner()
		}

		changed = true
		res.OwnedBy = upd.OwnedBy
	}
	if changed {
		res.UpdatedAt = now()
	}

	g, err := svc.validateWorkflow(ctx, res)
	if err != nil {
		return err
	}

	svc.updateCache(res, g)

	// takes the old triggers off and registers them again only for an
	// enabled, undeleted workflow without issues
	if err = svc.services.triggers.registerWorkflows(ctx, res); err != nil {
		return err
	}

	if changed || !reflect.DeepEqual(priorIssues, res.Issues) {
		if err = store.UpdateAutomationWorkflow(ctx, s, res); err != nil {
			return err
		}
	}

	if labelsChanged {
		if err = label.Update(ctx, s, res); err != nil {
			return err
		}
	}

	return nil
}

// onDelete soft-deletes the workflow, updates cache, and persists.
func (svc *workflow) onDelete(ctx context.Context, s store.Storer, res *types.Workflow, aProps *workflowActionProps) error {
	if !svc.ac.CanDeleteWorkflow(ctx, res) {
		return WorkflowErrNotAllowedToDelete()
	}

	if res.DeletedAt != nil {
		// already deleted
		return nil
	}

	res.DeletedAt = now()

	g, err := svc.validateWorkflow(ctx, res)
	if err != nil {
		return err
	}
	svc.updateCache(res, g)

	if err = svc.services.triggers.registerWorkflows(ctx, res); err != nil {
		return err
	}

	return store.UpdateAutomationWorkflow(ctx, s, res)
}

// onUndelete reverses a soft-delete, updates cache, and persists.
func (svc *workflow) onUndelete(ctx context.Context, s store.Storer, res *types.Workflow, aProps *workflowActionProps) error {
	if !svc.ac.CanUndeleteWorkflow(ctx, res) {
		return WorkflowErrNotAllowedToUndelete()
	}

	// restoring puts it back to running as its run-as user
	if res.DeletedAt != nil && !svc.canRunAs(ctx, res.RunAs) {
		return WorkflowErrNotAllowedToSetRunAs()
	}

	if res.DeletedAt == nil {
		// not deleted
		return nil
	}

	res.DeletedAt = nil

	g, err := svc.validateWorkflow(ctx, res)
	if err != nil {
		return err
	}
	svc.updateCache(res, g)

	// takes the old triggers off and registers them again only for an
	// enabled, undeleted workflow without issues
	if err = svc.services.triggers.registerWorkflows(ctx, res); err != nil {
		return err
	}

	return store.UpdateAutomationWorkflow(ctx, s, res)
}

func (svc *workflow) Load(ctx context.Context) error {
	var (
		set, _, err = store.SearchAutomationWorkflows(ctx, svc.store, types.WorkflowFilter{
			Deleted:     filter.StateInclusive,
			Disabled:    filter.StateExcluded,
			SubWorkflow: filter.StateInclusive,
		})
		g *wfexec.Graph
	)
	if err != nil {
		return err
	}

	svc.services.muxWIndex.Lock()
	defer svc.services.muxWIndex.Unlock()

	for _, wf := range set {
		svc.services.wIndex[wfHandleKey{wf.ProjectID, wf.Handle}] = wf.ID

		if g, err = svc.validateWorkflow(ctx, wf); err != nil {
			continue
		}

		svc.updateCache(wf, g)
	}

	return svc.services.triggers.registerWorkflows(ctx, set...)
}

// SyncProject brings a project's workflows and their trigger registrations in
// line with the project: a draft's or a live revision's enabled workflows fire,
// a retired revision's do not.
func (svc *workflow) SyncProject(ctx context.Context, projectID uint64) error {
	if projectID == 0 {
		return nil
	}

	// Deleted ones too: registerWorkflows takes their triggers off.
	set, _, err := store.SearchAutomationWorkflows(ctx, svc.store, types.WorkflowFilter{
		ProjectID:   projectID,
		Deleted:     filter.StateInclusive,
		Disabled:    filter.StateInclusive,
		SubWorkflow: filter.StateInclusive,
	})
	if err != nil {
		return err
	}

	for _, wf := range set {
		if wf.DeletedAt != nil {
			continue
		}

		g, err := svc.validateWorkflow(ctx, wf)
		if err != nil {
			return err
		}

		svc.updateCache(wf, g)
	}

	return svc.services.triggers.registerWorkflows(ctx, set...)
}

// SyncWorkflows brings the given workflows' cache entries and trigger
// registrations in line with the store, whatever state each is in: an enabled
// one fires with the triggers it holds now, a disabled or deleted one does not.
func (svc *workflow) SyncWorkflows(ctx context.Context, workflowIDs ...uint64) error {
	if len(workflowIDs) == 0 {
		return nil
	}

	set, _, err := store.SearchAutomationWorkflows(ctx, svc.store, types.WorkflowFilter{
		WorkflowID:  id.Strings(workflowIDs...),
		Deleted:     filter.StateInclusive,
		Disabled:    filter.StateInclusive,
		SubWorkflow: filter.StateInclusive,
	})
	if err != nil {
		return err
	}

	for _, wf := range set {
		var g *wfexec.Graph
		if wf.Executable() {
			if g, err = svc.validateWorkflow(ctx, wf); err != nil {
				return err
			}
		}

		svc.updateCache(wf, g)
	}

	return svc.services.triggers.registerWorkflows(ctx, set...)
}

// updateCache
func (svc *workflow) updateCache(wf *types.Workflow, g *wfexec.Graph) {
	defer svc.services.muxCache.Unlock()
	svc.services.muxCache.Lock()

	key := wfHandleKey{wf.ProjectID, wf.Handle}
	if wf.Executable() {
		svc.services.wIndex[key] = wf.ID
		svc.services.cache[wf.ID] = &wfCacheItem{g: g, wf: wf}
	} else {
		// remove deleted
		delete(svc.services.cache, wf.ID)
		if svc.services.wIndex[key] == wf.ID {
			delete(svc.services.wIndex, key)
		}
	}

	return
}

func (svc *workflow) onExec(ctx context.Context, aProps *workflowActionProps, workflowID uint64, p types.WorkflowExecParams) (results *expr.Vars, sessionID uint64, stacktrace types.Stacktrace, err error) {
	var (
		wait WaitFn
	)

	svc.services.muxCache.Lock()
	if nil == svc.services.cache[workflowID] || nil == svc.services.cache[workflowID].wf {
		svc.services.muxCache.Unlock()
		return nil, 0, nil, WorkflowErrNotFound()
	}

	wf := svc.services.cache[workflowID].wf
	svc.services.muxCache.Unlock()

	aProps.setWorkflow(wf)

	if !svc.ac.CanExecuteWorkflow(ctx, wf) {
		return nil, 0, nil, WorkflowErrNotAllowedToExecute()
	}

	ctx = aProps.begin(ctx)

	if p.Trace && !svc.ac.CanUpdateWorkflow(ctx, wf) {
		// trace skips trigger checks and returns the whole scope,
		// it is meant for users that design the workflow
		return nil, 0, nil, WorkflowErrNotAllowedToUpdate()
	}

	if !wf.Enabled && !p.Trace {
		return nil, 0, nil, WorkflowErrDisabled()
	}

	// Find the trigger.
	// @todo can we cache this as well?
	err = func() error {
		if p.CallerWorkflowID > 0 {
			// skip triggers checking when executed as sub-workflow
			// @todo be more strict and allow this ONLY when workflow is flagged as a sub-workflow
			return nil
		}

		var tt types.TriggerSet
		// Load triggers directly from the store. At this point we do not care
		// about trigger search or read permissions
		tt, err = loadWorkflowTriggers(ctx, svc.store, workflowID)
		if err != nil {
			return err
		}

		if len(tt) == 0 {
			return nil
		}

		// StepID is assigned here, where the selected trigger is in hand — not in a
		// tail block reading this closure’s own return value, which is written only
		// once the closure returns. A zero StepID makes session.Start find the entry
		// structurally, count the parentless steps, and refuse anything with more
		// than one, so a two-entry workflow runs on an event (which passes the step)
		// and fails every manual exec.
		if p.StepID == 0 {
			t := tt[0]
			aProps.setTrigger(t)
			p.StepID = t.StepID
			return nil
		}

		for _, tMatch := range tt {
			if tMatch.StepID == p.StepID {
				aProps.setTrigger(tMatch)
				return nil
			}
		}

		if !p.Trace {
			// when not doing a trace (designing the workflow) we are stricter
			// and refuse to run a workflow whose step we could not resolve
			return WorkflowErrUnknownWorkflowStep()
		}

		p.EventType = "onTrace"

		return nil
	}()

	if err != nil {
		return
	}

	wait, sessionID, err = svc.exec(ctx, wf, p)

	if err != nil {
		return
	}

	if p.Async && !p.Wait && wf.CheckDeferred() {
		// deferred workflow, return right away and keep the workflow session
		// running without waiting for the execution
		return
	}

	// wait for the workflow to complete
	// reuse scope for results
	// this will be decoded back to event properties
	results, sessionID, _, stacktrace, err = wait(ctx)
	return
}

// validates workflow by trying to convert it to graph and checking assigned triggers
// canRunAs checks if current user can make workflow run as the given user
//
// Workflow can always run as invoker (0) or as the current user
func (svc *workflow) canRunAs(ctx context.Context, runAs uint64) bool {
	if runAs == 0 || runAs == intAuth.GetIdentityFromContext(ctx).Identity() {
		return true
	}

	return svc.ac.CanImpersonateUser(ctx, &sysTypes.User{ID: runAs})
}

func (svc *workflow) validateWorkflow(ctx context.Context, wf *types.Workflow) (g *wfexec.Graph, err error) {
	var (
		tt []*types.Trigger
	)

	g, wf.Issues = Convert(svc, wf)

	tt, _, err = store.SearchAutomationTriggers(ctx, svc.store, types.TriggerFilter{
		WorkflowID: id.Strings(types.WorkflowSet{wf}.IDs()...),
		Deleted:    filter.StateExcluded,
		Disabled:   filter.StateExcluded,
	})

	if err != nil {
		return
	}

	wf.Issues = append(wf.Issues, validateWorkflowTriggers(wf, tt...)...)

	// Returns context with identity set to service user
	//
	// Current user (identity in the context) might not have
	// sufficient privileges to load info about invoker and runner
	sysUserCtx := func() context.Context {
		return intAuth.SetIdentityToContext(ctx, intAuth.ServiceUser())
	}

	// suspended or deleted run-as users are checked on each execution
	if wf.RunAs > 0 {
		if _, err = DefaultUser.FindByAny(sysUserCtx(), wf.RunAs); err != nil {
			wf.Issues = wf.Issues.Append(fmt.Errorf("failed to load run-as user %d: %w", wf.RunAs, err), nil)
		}
	}

	return
}

// Loads the run-as user with the roles and state it has now; nil when the
// workflow runs as its invoker
func loadRunAs(ctx context.Context, wf *types.Workflow) (intAuth.Identifiable, error) {
	if wf.RunAs == 0 {
		return nil, nil
	}

	u, err := DefaultUser.FindByAny(intAuth.SetIdentityToContext(ctx, intAuth.ServiceUser()), wf.RunAs)
	if err != nil {
		return nil, fmt.Errorf("failed to load run-as user %d: %w", wf.RunAs, err)
	}

	if !u.Valid() {
		return nil, fmt.Errorf("run-as user %d is suspended or deleted", wf.RunAs)
	}

	return u, nil
}

func (svc *workflow) exec(ctx context.Context, wf *types.Workflow, p types.WorkflowExecParams) (WaitFn, uint64, error) {
	if wf.Issues != nil {
		return nil, 0, wf.Issues
	}

	runAs, err := loadRunAs(ctx, wf)
	if err != nil {
		return nil, 0, err
	}

	defer svc.services.muxCache.Unlock()
	svc.services.muxCache.Lock()

	if svc.services.cache[wf.ID] == nil {
		return nil, 0, WorkflowErrNotExecutable()
	}

	var (
		g = svc.services.cache[wf.ID].g

		scope *expr.Vars
	)

	// merge workflow scope with the input
	scope = wf.Scope.MustMerge(p.Input)

	wait, sessionID, err := svc.services.session.Start(ctx, g, types.SessionStartParams{
		Invoker: intAuth.GetIdentityFromContext(ctx),
		Runner:  runAs,

		WorkflowID:   wf.ID,
		ProjectID:    wf.ProjectID,
		KeepFor:      wf.KeepSessions,
		Trace:        p.Trace,
		Input:        scope,
		StepID:       p.StepID,
		EventType:    p.EventType,
		ResourceType: p.ResourceType,

		CallStack: wfexec.GetContextCallStack(ctx),
	})

	if err != nil {
		return nil, 0, err
	}

	return func(ctx context.Context) (*expr.Vars, uint64, wfexec.SessionStatus, types.Stacktrace, error) {
		scope, id, status, trace, err := wait(ctx)
		return scope, id, status, trace, userFacingError(err)
	}, sessionID, nil
}

// userFacingError returns the error raised by an error step as it was
// configured in the workflow
//
// The session wraps it with its workflow and step IDs, which is useful in
// logs and traces but not for the person who sees the message in the UI
func userFacingError(err error) error {
	var e *errors.Error
	if errors.As(err, &e) && errors.IsAutomation(e) {
		return e
	}

	return err
}

func makeWorkflowHandler(svc *workflow, wf *types.Workflow, t *types.Trigger) eventbus.HandlerFn {
	return func(ctx context.Context, ev eventbus.Event) (err error) {
		var (
			scope *expr.Vars
		)

		if dec, is := ev.(varsEncoder); is {
			scope, err = dec.EncodeVars()
			if err != nil {
				return
			}
		}

		scope, err = svc.execTriggered(ctx, wf, t, scope)
		if err != nil || scope == nil {
			return
		}

		if dec, is := ev.(varsDecoder); is {
			return dec.DecodeVars(scope)
		}

		return
	}
}

// execTriggered runs a workflow for one of its triggers and logs it as
// executed, the run's own events under that entry. Who may fire a trigger was
// settled when it was configured, so no execute check applies. A deferred
// workflow returns once started, with no scope.
func (svc *workflow) execTriggered(ctx context.Context, wf *types.Workflow, t *types.Trigger, scope *expr.Vars) (out *expr.Vars, err error) {
	aProps := &workflowActionProps{workflow: wf, trigger: t}

	err = func() error {
		wait, _, err := svc.exec(aProps.begin(ctx), wf, types.WorkflowExecParams{
			StepID:       t.StepID,
			EventType:    t.EventType,
			ResourceType: t.ResourceType,
			Input:        t.Input.MustMerge(scope),

			Async: false,
		})
		if err != nil || wf.CheckDeferred() {
			return err
		}

		// the results are decoded back into the event's properties
		out, _, _, _, err = wait(ctx)
		return err
	}()

	return out, triggerFailure(wf, t, svc.recordAction(ctx, aProps, WorkflowActionExecute, err))
}

// triggerFailure names the workflow, the step and the event a triggered run
// failed on, so the error reads on its own where the event was raised; an
// error step's message is shown as its author wrote it
func triggerFailure(wf *types.Workflow, t *types.Trigger, err error) error {
	if err == nil || errors.IsAutomation(err) {
		return err
	}

	name := wf.Handle
	if wf.Meta != nil && wf.Meta.Name != "" {
		name = wf.Meta.Name
	}
	if name == "" {
		name = strconv.FormatUint(wf.ID, 10)
	}

	var (
		at     string
		reason = err
		se     *wfexec.StepError
	)

	if errors.As(err, &se) {
		reason = se.Err
		at = fmt.Sprintf(" at step %d", se.StepID)
		if st := wf.Steps.FindByID(se.StepID); st != nil {
			if st.Meta.Name != "" {
				at = fmt.Sprintf(" at step %q", st.Meta.Name)
			} else {
				at = fmt.Sprintf(" at step %d (%s)", st.ID, st.Kind)
			}
		}
	}

	return errors.Restate(err, "workflow %q failed%s%s: %s", name, at, eventbus.Moment(t.EventType, t.ResourceType), reason.Error())
}

// handleToID resolves a handle to a workflow of the given project, or to one
// outside any project.
func (svc *workflow) handleToID(projectID uint64, h string) uint64 {
	svc.services.muxWIndex.RLock()
	defer svc.services.muxWIndex.RUnlock()

	if id := svc.services.wIndex[wfHandleKey{projectID, h}]; id > 0 {
		return id
	}

	return svc.services.wIndex[wfHandleKey{0, h}]
}

func loadWorkflow(ctx context.Context, s store.Storer, workflowID uint64) (res *types.Workflow, err error) {
	if workflowID == 0 {
		return nil, WorkflowErrInvalidID()
	}

	if res, err = store.LookupAutomationWorkflowByID(ctx, s, workflowID); errors.IsNotFound(err) {
		return nil, WorkflowErrNotFound()
	}

	return
}

func exprTypeSetter(reg *registry, e *types.Expr) func(string) (expr.Type, error) {
	return func(name string) (expr.Type, error) {
		if name == "" {
			name = "Any"
		}

		if typ := reg.Type(name); typ != nil {
			return typ, nil
		} else {
			return nil, errors.NotFound(
				"unknown or unregistered type %q used for expression %q on %q",
				name,
				e.Expr,
				e.Target,
			)
		}
	}
}
