package service

import (
	"context"
	"fmt"
	sysTypes "github.com/crusttech/human/server/system/types"
	"reflect"
	"strconv"
	"sync"
	"time"

	"github.com/crusttech/human/server/automation/types"
	cmpEvent "github.com/crusttech/human/server/compose/service/event"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/label"
	"github.com/crusttech/human/server/pkg/logger"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/pkg/scheduler"
	"github.com/crusttech/human/server/pkg/wfexec"
	"github.com/crusttech/human/server/store"
	sysEvent "github.com/crusttech/human/server/system/service/event"
	"go.uber.org/zap"
)

type (
	triggerServices struct {
		eventbus triggerEventTriggerHandler
		opt      options.WorkflowOpt
		log      *zap.Logger
		// maps registered triggers (value, uintptr) to trigger ID (key, uint64)
		// this will keep track of all our trigger registrations and help us do a cleanup on
		// trigger update.
		triggers map[uint64]uintptr
		reg      map[uint64]map[uint64]uintptr
		workflow *workflow
		session  *session
		mux      *sync.RWMutex
	}

	triggerAccessController interface {
		CanSearchTriggers(context.Context) bool
		CanReadWorkflow(context.Context, *types.Workflow) bool
		CanManageTriggersOnWorkflow(context.Context, *types.Workflow) bool
		CanExecuteWorkflow(context.Context, *types.Workflow) bool
		CanImpersonateUser(context.Context, *sysTypes.User) bool
	}

	triggerEventTriggerHandler interface {
		Register(h eventbus.HandlerFn, ops ...eventbus.HandlerRegOp) uintptr
		Unregister(ptrs ...uintptr)
	}

	varsEncoder interface {
		EncodeVars() (*expr.Vars, error)
	}

	varsDecoder interface {
		DecodeVars(*expr.Vars) error
	}
)

func Trigger(log *zap.Logger, opt options.WorkflowOpt) *trigger {
	return &trigger{
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		ac:        DefaultAccessControl,
		services: &triggerServices{
			log:      log,
			opt:      opt,
			eventbus: eventbus.Service(),
			session:  DefaultSession,
			workflow: DefaultWorkflow,
			triggers: make(map[uint64]uintptr),
			reg:      make(map[uint64]map[uint64]uintptr),
			mux:      &sync.RWMutex{},
		},
	}
}

// onSearch is the generated Search body handler.
//
// The recordAction wrapper, aProps and the standard CanSearchTriggers access
// check are owned by the generated trigger.gen.go. The search holds only the
// triggers of workflows in VisibleWorkflowIDs; f is the input filter so
// narrowed, and label-augmented.
func (svc *trigger) onSearch(ctx context.Context, filter types.TriggerFilter, wap *triggerActionProps) (rr types.TriggerSet, f types.TriggerFilter, err error) {
	if filter.WorkflowID, err = svc.visibleOf(ctx, filter.WorkflowID); err != nil {
		return rr, filter, err
	}

	if len(filter.Labels) > 0 {
		filter.LabeledIDs, err = label.Search(
			ctx,
			svc.store,
			types.Trigger{}.LabelResourceKind(),
			filter.Labels,
		)

		if err != nil {
			return rr, filter, err
		}

		// labels specified but no labeled resources found
		if len(filter.LabeledIDs) == 0 {
			return rr, filter, nil
		}
	}

	if rr, _, err = store.SearchAutomationTriggers(ctx, svc.store, filter); err != nil {
		return rr, filter, err
	}

	if err = label.Load(ctx, svc.store, toLabeledTriggers(rr)...); err != nil {
		return rr, filter, err
	}

	return rr, filter, nil
}

// onSearchOnManual finds first matching onManual trigger and returns it
//
// In case stepID is 0, first trigger is returned
func (svc *trigger) onSearchOnManual(ctx context.Context, _ *triggerActionProps, workflowID, stepID uint64) (res *types.Trigger, err error) {
	tt, _, err := svc.Search(ctx, types.TriggerFilter{
		WorkflowID: id.Strings(workflowID),
		EventType:  "onManual",
	})

	if err != nil {
		return nil, err
	}

	if stepID == 0 && len(tt) > 0 {
		return tt[0], nil
	}

	for _, t := range tt {
		if t.StepID == stepID {
			return t, nil
		}
	}

	return nil, nil
}

func (svc *trigger) FindByID(ctx context.Context, triggerID uint64) (res *types.Trigger, err error) {
	var (
		wap = &triggerActionProps{trigger: &types.Trigger{ID: triggerID}}
	)

	err = store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
		if !svc.ac.CanSearchTriggers(ctx) {
			return TriggerErrNotAllowedToRead()
		}

		if res, err = loadTrigger(ctx, s, triggerID); err != nil {
			return err
		}

		// A trigger is part of its workflow and has no read of its own: the
		// search permission lists triggers, reading the workflow or managing
		// its triggers shows one.
		wf, err := loadWorkflow(ctx, s, res.WorkflowID)
		if err != nil {
			return err
		}
		if !svc.ac.CanReadWorkflow(ctx, wf) && !svc.ac.CanManageTriggersOnWorkflow(ctx, wf) {
			res = nil
			return TriggerErrNotAllowedToRead()
		}

		if err = label.Load(ctx, svc.store, res); err != nil {
			return err
		}

		return nil
	})

	return res, svc.recordAction(ctx, wap, TriggerActionLookup, err)
}

// guard refuses a write to a trigger whose project is not a draft. A trigger
// belongs to its workflow's project; one stored without a project reads it off
// the workflow.
func (svc *trigger) guard(ctx context.Context, res *types.Trigger) error {
	projectID, err := svc.projectOf(ctx, res)
	if err != nil {
		return err
	}

	return guardProjectWritable(ctx, svc.store, projectID)
}

// projectOf is the project a trigger belongs to.
func (svc *trigger) projectOf(ctx context.Context, res *types.Trigger) (uint64, error) {
	if res.ProjectID > 0 || res.WorkflowID == 0 {
		return res.ProjectID, nil
	}

	wf, err := loadWorkflow(ctx, svc.store, res.WorkflowID)
	if err != nil {
		if errors.IsNotFound(err) {
			return 0, nil
		}
		return 0, err
	}

	return wf.ProjectID, nil
}

// errTriggerProjectMismatch refuses a trigger on a workflow of another project.
func errTriggerProjectMismatch() error {
	return errors.InvalidData("a trigger belongs to its workflow's project and cannot be placed in another project")
}

// onCreate is the generated Create body handler.
//
// The recordAction wrapper, aProps and the res=new assignment are owned by the
// generated trigger.gen.go. Access runs against the loaded workflow
// (CanManageTriggersOnWorkflow), so the generated scaffold emits no standard
// access check (create is in customAccessOps).
//
// new is mutated in place so the generated res=new carries the created trigger.
// It adds a new trigger resource, saves it into the store and updates the
// service's registrations.
func (svc *trigger) onCreate(ctx context.Context, new *types.Trigger) (err error) {
	var (
		cUser = auth.GetIdentityFromContext(ctx).Identity()
	)

	return store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) (err error) {
		var (
			wf *types.Workflow
		)

		if wf, err = loadWorkflow(ctx, svc.store, new.WorkflowID); err != nil {
			return err
		}

		if !svc.ac.CanManageTriggersOnWorkflow(ctx, wf) {
			return TriggerErrNotAllowedToCreate()
		}

		if !svc.mayRunAs(ctx, wf) {
			return WorkflowErrNotAllowedToSetRunAs()
		}

		if new.ProjectID > 0 && new.ProjectID != wf.ProjectID {
			return errTriggerProjectMismatch()
		}

		new.ProjectID = wf.ProjectID
		if err = guardProjectWritable(ctx, svc.store, new.ProjectID); err != nil {
			return err
		}

		// Meta is NOT NULL in the store but nothing defaults it, so omitting it
		// reached the database and came back as a raw driver error — `pq: null
		// value in column "meta" violates not-null constraint` — for what is
		// simply an optional field left out. Same class as the nil-Meta defects
		// already fixed on workflow and TAQ create.
		if new.Meta == nil {
			new.Meta = &types.TriggerMeta{}
		}

		new.ID = nextID()
		new.OwnedBy = cUser
		new.CreatedAt = *now()
		new.CreatedBy = cUser
		new.UpdatedAt = nil
		new.UpdatedBy = 0
		new.DeletedAt = nil
		new.DeletedBy = 0

		if err = validateTrigger(new); err != nil {
			return
		}

		if err = checkProjectRefs(ctx, s, new.ProjectID, "trigger", triggerProjectRefs(new)); err != nil {
			return
		}

		if err = store.CreateAutomationTrigger(ctx, s, new); err != nil {
			return
		}

		if err = label.Create(ctx, s, new); err != nil {
			return
		}

		// Ignore workflow issues as those are defined by the workflow itself.
		// Internal errors should still be reported.
		if err = svc.registerWorkflow(ctx, wf, new); err != nil {
			if _, ok := err.(types.WorkflowIssueSet); ok {
				err = nil
			}
		}

		return
	})
}

// onUpdate receives a pre-loaded res and tx store from the generated Update
// scaffold. It verifies access, applies field changes, and persists to store.
func (svc *trigger) onUpdate(ctx context.Context, s store.Storer, upd, res *types.Trigger, aProps *triggerActionProps, _, _ func() error) error {
	if err := svc.canManageTrigger(ctx, res, TriggerErrNotAllowedToUpdate()); err != nil {
		return err
	}

	if err := svc.canRunTriggerAs(ctx, res.WorkflowID, upd.WorkflowID); err != nil {
		return err
	}

	upd.UpdatedBy = auth.GetIdentityFromContext(ctx).Identity()
	changed := false

	if upd.WorkflowID == 0 {
		upd.WorkflowID = res.WorkflowID
	}

	if upd.WorkflowID != res.WorkflowID {
		if err := svc.moveTrigger(ctx, res, upd.WorkflowID); err != nil {
			return err
		}
		changed = true
	}

	if res.Enabled != upd.Enabled {
		changed = true
		res.Enabled = upd.Enabled
	}
	if res.StepID != upd.StepID {
		changed = true
		res.StepID = upd.StepID
	}
	if res.EventType != upd.EventType {
		changed = true
		res.EventType = upd.EventType
	}
	if res.ResourceType != upd.ResourceType {
		changed = true
		res.ResourceType = upd.ResourceType
	}
	if upd.Meta != nil && !reflect.DeepEqual(upd.Meta, res.Meta) {
		changed = true
		res.Meta = upd.Meta
	}
	if upd.Input != nil && !reflect.DeepEqual(upd.Input, res.Input) {
		changed = true
		res.Input = upd.Input
	}
	if upd.Constraints != nil && !reflect.DeepEqual(upd.Constraints, res.Constraints) {
		changed = true
		res.Constraints = upd.Constraints
	}
	if upd.OwnedBy != 0 && res.OwnedBy != upd.OwnedBy {
		changed = true
		res.OwnedBy = upd.OwnedBy
	}

	if err := validateTrigger(res); err != nil {
		return err
	}

	if err := checkProjectRefs(ctx, s, res.ProjectID, "trigger", triggerProjectRefs(res)); err != nil {
		return err
	}

	if changed {
		res.UpdatedAt = now()
		if err := store.UpdateAutomationTrigger(ctx, s, res); err != nil {
			return err
		}
	}

	if upd.Labels != nil && label.Changed(res.Labels, upd.Labels) {
		res.Labels = upd.Labels
		if err := label.Update(ctx, s, res); err != nil {
			return err
		}
	}

	// Re-register so the running eventbus matches the stored row.
	//
	// Without this an edited trigger keeps firing on its old event, and a
	// disabled one keeps firing entirely, until the workflow is saved again or
	// the server restarts. updateTriggerRegistration already existed for this
	// and had no callers. A workflow issue is the workflow's problem, not this
	// write's, so it is not surfaced here — same as onCreate.
	if err := svc.updateTriggerRegistration(ctx, res); err != nil {
		if _, ok := err.(types.WorkflowIssueSet); !ok {
			return err
		}
	}

	return nil
}

// onDelete receives a pre-loaded res and tx store from the generated DeleteByID scaffold.
func (svc *trigger) onDelete(ctx context.Context, s store.Storer, res *types.Trigger, aProps *triggerActionProps) error {
	if err := svc.canManageTrigger(ctx, res, TriggerErrNotAllowedToDelete()); err != nil {
		return err
	}

	if res.DeletedAt != nil {
		return nil
	}

	res.DeletedAt = now()
	if err := store.UpdateAutomationTrigger(ctx, s, res); err != nil {
		return err
	}

	// A deleted trigger must stop firing immediately. unregisterTriggers
	// already existed for this and had no callers.
	svc.unregisterTriggers(res)
	return nil
}

// onUndelete receives a pre-loaded res and tx store from the generated UndeleteByID scaffold.
func (svc *trigger) onUndelete(ctx context.Context, s store.Storer, res *types.Trigger, aProps *triggerActionProps) error {
	if err := svc.canManageTrigger(ctx, res, TriggerErrNotAllowedToUndelete()); err != nil {
		return err
	}

	if err := svc.canRunTriggerAs(ctx, res.WorkflowID); err != nil {
		return err
	}

	if res.DeletedAt == nil {
		return nil
	}

	res.DeletedAt = nil
	if err := store.UpdateAutomationTrigger(ctx, s, res); err != nil {
		return err
	}

	// A restored trigger must start firing again without waiting for the
	// workflow to be saved.
	if err := svc.updateTriggerRegistration(ctx, res); err != nil {
		if _, ok := err.(types.WorkflowIssueSet); !ok {
			return err
		}
	}
	return nil
}

// moveTrigger points a trigger at another workflow of the same project.
func (svc *trigger) moveTrigger(ctx context.Context, res *types.Trigger, workflowID uint64) error {
	target, err := loadWorkflow(ctx, svc.store, workflowID)
	if err != nil {
		return err
	}

	if !svc.ac.CanManageTriggersOnWorkflow(ctx, target) {
		return TriggerErrNotAllowedToUpdate()
	}

	projectID, err := svc.projectOf(ctx, res)
	if err != nil {
		return err
	}

	if target.ProjectID != projectID {
		return errTriggerProjectMismatch()
	}

	svc.unregisterTriggers(res)
	res.WorkflowID = workflowID
	res.ProjectID = projectID
	return nil
}

func (svc trigger) canManageTrigger(ctx context.Context, res *types.Trigger, permErr error) error {
	if wf, err := loadWorkflow(ctx, svc.store, res.WorkflowID); err != nil {
		return err
	} else if !svc.ac.CanManageTriggersOnWorkflow(ctx, wf) {
		return permErr
	} else {
		return nil
	}
}

// mayRunAs is whether the caller may start the workflow as its run-as user: a
// trigger fires the workflow with that person's rights, so creating,
// changing or restoring one takes what making the workflow run as them takes
func (svc trigger) mayRunAs(ctx context.Context, wf *types.Workflow) bool {
	if wf == nil || wf.RunAs == 0 || wf.RunAs == auth.GetIdentityFromContext(ctx).Identity() {
		return true
	}

	return svc.ac.CanImpersonateUser(ctx, &sysTypes.User{ID: wf.RunAs})
}

func (svc trigger) canRunTriggerAs(ctx context.Context, workflowIDs ...uint64) error {
	for _, wfID := range workflowIDs {
		if wfID == 0 {
			continue
		}

		wf, err := loadWorkflow(ctx, svc.store, wfID)
		if err != nil {
			return err
		}

		if !svc.mayRunAs(ctx, wf) {
			return WorkflowErrNotAllowedToSetRunAs()
		}
	}

	return nil
}

// registers all triggers on all given workflows
// before registering triggers on a workflow, all workflow triggers are unregistered
func (svc *trigger) registerWorkflows(ctx context.Context, workflows ...*types.Workflow) error {
	// load ALL triggers directly from store
	tt, _, err := store.SearchAutomationTriggers(ctx, svc.store, types.TriggerFilter{
		WorkflowID: id.Strings(types.WorkflowSet(workflows).IDs()...),
		Deleted:    filter.StateInclusive,
		Disabled:   filter.StateExcluded,
	})

	if err != nil {
		return err
	}

	for _, wf := range workflows {
		svc.unregisterWorkflows(wf)

		if !wf.Enabled {
			continue
		}

		if wf.DeletedAt != nil {
			continue
		}

		if len(wf.Issues) > 0 {
			// workflow was processed before and issues were detected
			// and stored on the workflow; no need to continue
			continue
		}

		if err = svc.registerWorkflow(ctx, wf, tt.FilterByWorkflowID(wf.ID)...); err != nil {
			return err
		}
	}

	return nil
}

// updates trigger handler registration
//
// Loads associated workflow and registers specific trigger
func (svc *trigger) updateTriggerRegistration(ctx context.Context, t *types.Trigger) error {
	wf, err := loadWorkflow(ctx, svc.store, t.WorkflowID)
	if err != nil {
		return err
	}

	return svc.registerWorkflow(ctx, wf, t)
}

// registers one workflow and a set of triggers
func (svc *trigger) registerWorkflow(ctx context.Context, wf *types.Workflow, tt ...*types.Trigger) (err error) {
	if !svc.services.opt.Register {
		return nil
	}

	if !wf.Enabled || len(wf.Issues) > 0 {
		// do not even try to register disabled
		// workflows or workflows with issues
		return nil
	}

	if len(types.TriggerSet(tt).FilterByWorkflowID(wf.ID)) < len(tt) {
		return fmt.Errorf("all triggers must reference the given workflow")
	}

	// A retired project revision's workflows never fire.
	sc, err := loadProjectScope(ctx, svc.store, wf.ProjectID)
	if err != nil {
		return err
	} else if sc.retired {
		svc.unregisterTriggers(tt...)
		return nil
	}

	if wis := validateWorkflowTriggers(wf, tt...); len(wis) > 0 {
		// skip trigger registration of there is a trigger related issue(s)
		// on a specific workflow.
		//
		// this really happens since we run all validation on save,
		// but there might be workflow from the time when these checks were
		// not in place
		return nil
	}

	svc.registerTriggers(wf, sc, tt...)
	return nil
}

// registerTriggers registers workflows triggers to eventbus
//
// It finds a starting step for each trigger
func (svc *trigger) registerTriggers(wf *types.Workflow, sc projectScope, tt ...*types.Trigger) {
	var (
		handlerFn eventbus.HandlerFn
		err       error
		g         *wfexec.Graph
		issues    types.WorkflowIssueSet
		wfLog     = svc.services.log.
				With(logger.Uint64("workflowID", wf.ID))

		// register only enabled, undeleted workflows
		registerWorkflow = wf.Enabled && wf.DeletedAt == nil
	)

	// convert only registrable and workflows without issues
	if registerWorkflow && len(wf.Issues) == 0 {
		// Convert workflow only when valid (no issues, enable, not delete)
		if g, issues = Convert(svc.services.workflow, wf); len(issues) > 0 {
			wfLog.Error("failed to convert workflow to graph", zap.Error(issues))
			_ = issues.Walk(func(i *types.WorkflowIssue) error {
				wfLog.Debug("workflow issue found: "+i.Description, zap.Any("culprit", i.Culprit))
				return nil
			})
			g = nil
		}
	}

	defer svc.services.mux.Unlock()
	svc.services.mux.Lock()

	for _, t := range tt {
		log := wfLog.With(logger.Uint64("triggerID", t.ID))

		// always unregister
		if svc.services.reg[wf.ID] == nil {
			svc.services.reg[wf.ID] = make(map[uint64]uintptr)
		} else if ptr := svc.services.reg[wf.ID][t.ID]; ptr != 0 {
			// unregister handlers for this trigger if they exist
			svc.services.eventbus.Unregister(ptr)
		}

		// do not register disabled or deleted triggers
		if !registerWorkflow || !t.Enabled || t.DeletedAt != nil {
			continue
		}

		var (
			cnstr eventbus.ConstraintMatcher
			ops   = make([]eventbus.HandlerRegOp, 0, len(t.Constraints)+4)
		)

		if g == nil {
			handlerFn = func(_ context.Context, ev eventbus.Event) error {
				return errors.Internal(
					"trigger %s on %s failed due to invalid workflow %d: %s",
					ev.EventType(),
					ev.ResourceType(),
					wf.ID,
					wf.Issues,
				).Wrap(wf.Issues)
			}
		} else {
			handlerFn = makeWorkflowHandler(svc.services.workflow, wf, t)
		}

		ops = append(
			ops,
			eventbus.On(t.EventType),
			eventbus.For(t.ResourceType),
			eventbus.Automation(),
		)
		ops = append(ops, sc.handlerOps()...)

		unusable := false
		for _, c := range t.Constraints {
			if cnstr, err = eventbus.ConstraintMaker(c.Name, c.Op, c.Values...); err != nil {
				// Same hazard as the TAQ path: a constraint that is logged and
				// dropped leaves the trigger registered more broadly than it was
				// authored, so refuse the registration instead.
				log.Error(
					"refusing to register workflow trigger with an unusable constraint",
					zap.Any("constraint", c),
					zap.Error(err),
				)
				unusable = true
				break
			}
			ops = append(ops, eventbus.Constraint(cnstr))
		}
		if unusable {
			continue
		}

		svc.services.reg[wf.ID][t.ID] = svc.services.eventbus.Register(handlerFn, ops...)

		log.Debug("trigger registered",
			zap.String("eventType", t.EventType),
			zap.String("resourceType", t.ResourceType),
			zap.Any("constraints", t.Constraints),
		)
	}
}

func (svc *trigger) unregisterWorkflows(wwf ...*types.Workflow) {
	defer svc.services.mux.Unlock()
	svc.services.mux.Lock()

	for _, wf := range wwf {
		for triggerID, ptr := range svc.services.reg[wf.ID] {
			svc.services.eventbus.Unregister(ptr)
			svc.services.log.Debug("trigger unregistered", logger.Uint64("triggerID", triggerID), logger.Uint64("workflowID", wf.ID))
			delete(svc.services.triggers, wf.ID)
		}

		delete(svc.services.reg, wf.ID)
	}
}

func (svc *trigger) unregisterTriggers(tt ...*types.Trigger) {
	defer svc.services.mux.Unlock()
	svc.services.mux.Lock()

	for _, t := range tt {
		if svc.services.reg[t.WorkflowID] == nil {
			continue
		}

		if ptr, has := svc.services.reg[t.WorkflowID][t.ID]; has {
			svc.services.eventbus.Unregister(ptr)
			svc.services.log.Debug("trigger unregistered", logger.Uint64("triggerID", t.ID), logger.Uint64("workflowID", t.WorkflowID))
			delete(svc.services.triggers, t.ID)
		}
	}
}

func loadWorkflowTriggers(ctx context.Context, s store.Storer, workflowID uint64) (tt types.TriggerSet, err error) {
	if workflowID == 0 {
		return nil, TriggerErrInvalidID()
	}

	if tt, _, err = store.SearchAutomationTriggers(ctx, s, types.TriggerFilter{WorkflowID: id.Strings(workflowID)}); errors.IsNotFound(err) {
		return nil, TriggerErrNotFound()
	}

	return
}

// Checks trigger constraints can be registered and scheduled triggers
// carry a valid interval or timestamp
func validateTrigger(t *types.Trigger) error {
	var (
		hasValue bool
	)

	for _, c := range t.Constraints {
		if _, err := eventbus.ConstraintMaker(c.Name, c.Op, c.Values...); err != nil {
			return TriggerErrInvalidConstraint().Wrap(err)
		}

		for _, v := range c.Values {
			if len(v) == 0 {
				continue
			}

			hasValue = true

			switch t.EventType {
			case "onInterval":
				if err := scheduler.ValidateInterval(v); err != nil {
					return TriggerErrInvalidInterval().Wrap(err)
				}

			case "onTimestamp":
				if _, err := time.Parse(time.RFC3339, v); err != nil {
					return TriggerErrInvalidTimestamp().Wrap(err)
				}
			}
		}
	}

	if t.Enabled && !hasValue && (t.EventType == "onInterval" || t.EventType == "onTimestamp") {
		return TriggerErrValueRequired()
	}

	return nil
}

// Checks if triggers are compatible with the workflow
//
// It ignores disabled triggers and does not care if triggers are in fact bond to the
// given workflow
func validateWorkflowTriggers(wf *types.Workflow, tt ...*types.Trigger) (wis types.WorkflowIssueSet) {
	var (
		// @todo find a better way how to flag events type that require
		//       run-as param to be set
		//       Possible solution: flag in definition that generates static
		//       list w/o the need  of cross-component imports
		requireRunAs = []eventbus.Event{
			sysEvent.SinkOnRequest(nil, nil),
			sysEvent.QueueOnMessage(nil),
			sysEvent.SystemOnInterval(),
			sysEvent.SystemOnTimestamp(),
			cmpEvent.ComposeOnInterval(),
			cmpEvent.ComposeOnTimestamp(),
		}
	)

	for i, t := range tt {
		if !t.Enabled || t.DeletedAt != nil {
			continue
		}

		for _, ev := range requireRunAs {
			if t.ResourceType == ev.ResourceType() && t.EventType == ev.EventType() {
				if wf.RunAs == 0 {
					wis = wis.Append(
						errors.InvalidData("%s for %s requires run-as to be set", ev.ResourceType(), ev.EventType()),
						map[string]int{"trigger": i},
					)
				}
			}
		}

		if wf.Meta != nil && wf.Meta.SubWorkflow {
			wis = wis.Append(
				errors.InvalidData("workflow marked as sub-workflow cannot have enabled triggers"),
				map[string]int{"trigger": i},
			)
		}
	}

	return
}

// VisibleWorkflowIDs are the workflows whose triggers the caller may see: the
// ones they may read, or whose triggers they may manage — the rule FindByID
// keeps for one trigger.
func (svc *trigger) VisibleWorkflowIDs(ctx context.Context) ([]uint64, error) {
	set, _, err := store.SearchAutomationWorkflows(ctx, svc.store, types.WorkflowFilter{
		Deleted:  filter.StateInclusive,
		Disabled: filter.StateInclusive,
		Check: func(wf *types.Workflow) (bool, error) {
			return svc.ac.CanReadWorkflow(ctx, wf) || svc.ac.CanManageTriggersOnWorkflow(ctx, wf), nil
		},
	})
	if err != nil {
		return nil, err
	}

	out := make([]uint64, 0, len(set))
	for _, wf := range set {
		out = append(out, wf.ID)
	}
	return out, nil
}

// visibleOf is the workflow IDs of a trigger filter narrowed to the visible
// ones: all of them when none were asked for, and "0" alone when none is
// visible, so the narrowed filter never reads as unfiltered.
func (svc *trigger) visibleOf(ctx context.Context, asked []string) ([]string, error) {
	ids, err := svc.VisibleWorkflowIDs(ctx)
	if err != nil {
		return nil, err
	}

	want := make(map[string]bool, len(asked))
	for _, id := range asked {
		want[id] = true
	}

	out := []string{"0"}
	for _, id := range ids {
		s := strconv.FormatUint(id, 10)
		if len(asked) == 0 || want[s] {
			out = append(out, s)
		}
	}
	return out, nil
}
