package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// automation/service/ng_automation_actions.yaml

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/locale"
	"github.com/crusttech/human/server/pkg/revisions"
	"strings"
	"time"
)

type (
	ngAutomationActionProps struct {
		ngAutomation *types.NgAutomation
		new          *types.NgAutomation
		update       *types.NgAutomation
		trigger      *types.Trigger
		filter       *types.NgAutomationFilter
		entry        string
		issues       string
		input        string
		diff         []*revisions.Change
		old          json.RawMessage
		before       any

		// the ID reserved by begin, and when it was
		actionID uint64
		beganAt  time.Time
	}

	ngAutomationAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *ngAutomationActionProps
	}

	ngAutomationLogMetaKey      struct{}
	ngAutomationPropsMetaKey    struct{}
	ngAutomationSeverityMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setNgAutomation updates ngAutomationActionProps's ngAutomation
//
// This function is auto-generated.
func (p *ngAutomationActionProps) setNgAutomation(ngAutomation *types.NgAutomation) *ngAutomationActionProps {
	p.ngAutomation = ngAutomation
	return p
}

// setNew updates ngAutomationActionProps's new
//
// This function is auto-generated.
func (p *ngAutomationActionProps) setNew(new *types.NgAutomation) *ngAutomationActionProps {
	p.new = new
	return p
}

// setUpdate updates ngAutomationActionProps's update
//
// This function is auto-generated.
func (p *ngAutomationActionProps) setUpdate(update *types.NgAutomation) *ngAutomationActionProps {
	p.update = update
	return p
}

// setTrigger updates ngAutomationActionProps's trigger
//
// This function is auto-generated.
func (p *ngAutomationActionProps) setTrigger(trigger *types.Trigger) *ngAutomationActionProps {
	p.trigger = trigger
	return p
}

// setFilter updates ngAutomationActionProps's filter
//
// This function is auto-generated.
func (p *ngAutomationActionProps) setFilter(filter *types.NgAutomationFilter) *ngAutomationActionProps {
	p.filter = filter
	return p
}

// setEntry updates ngAutomationActionProps's entry
//
// This function is auto-generated.
func (p *ngAutomationActionProps) setEntry(entry string) *ngAutomationActionProps {
	p.entry = entry
	return p
}

// setIssues updates ngAutomationActionProps's issues
//
// This function is auto-generated.
func (p *ngAutomationActionProps) setIssues(issues string) *ngAutomationActionProps {
	p.issues = issues
	return p
}

// setInput updates ngAutomationActionProps's input
//
// This function is auto-generated.
func (p *ngAutomationActionProps) setInput(input string) *ngAutomationActionProps {
	p.input = input
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *ngAutomationActionProps) setDiff(diff []*revisions.Change) *ngAutomationActionProps {
	p.diff = diff
	return p
}

// begin reserves the ID of the action these props describe, before what it
// causes runs: the returned context runs that, with the action as its parent.
// The action is logged at the time it began, ahead of what it caused.
//
// This function is auto-generated.
func (p *ngAutomationActionProps) begin(ctx context.Context) context.Context {
	ctx, p.actionID = actionlog.Begin(ctx)
	p.beganAt = time.Now()
	return ctx
}

// setOld stores the JSON snapshot of the resource before the update, in the
// shape the action log diffs it.
//
// This function is auto-generated.
func (p *ngAutomationActionProps) setOld(v any) *ngAutomationActionProps {
	p.old, _ = json.Marshal(actionlog.LoggedState(v))
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *ngAutomationActionProps) setBefore(v any) *ngAutomationActionProps {
	p.before = v
	return p
}

// Serialize converts ngAutomationActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p ngAutomationActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.ngAutomation != nil {
		m.Set("ngAutomation.handle", p.ngAutomation.Handle, true)
		m.Set("ngAutomation.ID", p.ngAutomation.ID, true)
	}
	if p.new != nil {
		m.Set("new.handle", p.new.Handle, true)
		m.Set("new.ID", p.new.ID, true)
	}
	if p.update != nil {
		m.Set("update.handle", p.update.Handle, true)
		m.Set("update.ID", p.update.ID, true)
	}
	if p.trigger != nil {
		m.Set("trigger.eventType", p.trigger.EventType, true)
		m.Set("trigger.resourceType", p.trigger.ResourceType, true)
		m.Set("trigger.ID", p.trigger.ID, true)
		m.Set("trigger.stepID", p.trigger.StepID, true)
	}
	if p.filter != nil {
	}
	m.Set("entry", p.entry, true)
	m.Set("issues", p.issues, true)
	m.Set("input", p.input, true)

	return m
}

// tr translates string and replaces meta value placeholder with values
//
// This function is auto-generated.
func (p ngAutomationActionProps) Format(in string, err error) string {
	var (
		pairs = []string{"{{err}}"}
		// first non-empty string
		fns = func(ii ...interface{}) string {
			for _, i := range ii {
				if s := fmt.Sprintf("%v", i); len(s) > 0 {
					return s
				}
			}

			return ""
		}
	)

	if err != nil {
		pairs = append(pairs, err.Error())
	} else {
		pairs = append(pairs, "nil")
	}

	if p.ngAutomation == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{ngAutomation}}", "ng automation")
		pairs = append(pairs, "{{ngAutomation.handle}}", "ng automation")
		pairs = append(pairs, "{{ngAutomation.ID}}", "ng automation")
	} else {
		// replacement for "{{ngAutomation}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{ngAutomation}}",
			actionlog.Subject(
				"ng automation",
				p.ngAutomation.ID,
				p.ngAutomation.Handle,
			),
		)
		pairs = append(pairs, "{{ngAutomation.handle}}", fns(p.ngAutomation.Handle))
		pairs = append(pairs, "{{ngAutomation.ID}}", fns(p.ngAutomation.ID))
	}

	if p.new == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{new}}", "new")
		pairs = append(pairs, "{{new.handle}}", "new")
		pairs = append(pairs, "{{new.ID}}", "new")
	} else {
		// replacement for "{{new}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{new}}",
			actionlog.Subject(
				"new",
				p.new.ID,
				p.new.Handle,
			),
		)
		pairs = append(pairs, "{{new.handle}}", fns(p.new.Handle))
		pairs = append(pairs, "{{new.ID}}", fns(p.new.ID))
	}

	if p.update == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{update}}", "update")
		pairs = append(pairs, "{{update.handle}}", "update")
		pairs = append(pairs, "{{update.ID}}", "update")
	} else {
		// replacement for "{{update}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{update}}",
			actionlog.Subject(
				"update",
				p.update.ID,
				p.update.Handle,
			),
		)
		pairs = append(pairs, "{{update.handle}}", fns(p.update.Handle))
		pairs = append(pairs, "{{update.ID}}", fns(p.update.ID))
	}

	if p.trigger == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{trigger}}", "trigger")
		pairs = append(pairs, "{{trigger.eventType}}", "trigger")
		pairs = append(pairs, "{{trigger.resourceType}}", "trigger")
		pairs = append(pairs, "{{trigger.ID}}", "trigger")
		pairs = append(pairs, "{{trigger.stepID}}", "trigger")
	} else {
		// replacement for "{{trigger}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{trigger}}",
			actionlog.Subject(
				"trigger",
				p.trigger.ID,
				p.trigger.EventType,
				p.trigger.ResourceType,
				p.trigger.StepID,
			),
		)
		pairs = append(pairs, "{{trigger.eventType}}", fns(p.trigger.EventType))
		pairs = append(pairs, "{{trigger.resourceType}}", fns(p.trigger.ResourceType))
		pairs = append(pairs, "{{trigger.ID}}", fns(p.trigger.ID))
		pairs = append(pairs, "{{trigger.stepID}}", fns(p.trigger.StepID))
	}

	if p.filter == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{filter}}", "filter")
	} else {
		// replacement for "{{filter}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{filter}}",
			actionlog.Subject(
				"filter",
			),
		)
	}
	pairs = append(pairs, "{{entry}}", fns(p.entry))
	pairs = append(pairs, "{{issues}}", fns(p.issues))
	pairs = append(pairs, "{{input}}", fns(p.input))
	return strings.NewReplacer(pairs...).Replace(in)
}

// *********************************************************************************************************************
// *********************************************************************************************************************
// Action methods

// String returns loggable description as string
//
// This function is auto-generated.
func (a *ngAutomationAction) String() string {
	var props = &ngAutomationActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *ngAutomationAction) ToAction() *actionlog.Action {
	resource := e.resource
	var resourceProjectID uint64
	var resourceRevisionID uint64
	if e.props != nil && e.props.ngAutomation != nil {
		if r, ok := any(e.props.ngAutomation).(actionlog.RbacResourcer); ok {
			resource = r.RbacResource()
		}

		// Attribute the event to the project owning the affected resource. This is
		// independent of the request scope, so the log stays filterable per project
		// on routes that carry no project.
		if r, ok := any(e.props.ngAutomation).(actionlog.ProjectResourcer); ok {
			resourceProjectID = r.ProjectRef()
		}

		// Attribute the event to the revision owning (or assigned to) the affected
		// resource. Work items (RevisionResourcer) file against the chain root and
		// carry their own, independent revision assignment. Everything else already
		// denormalises the revision onto ProjectRef() -- every projects row is its
		// own revision, so whichever revision project row a resource lives under
		// already is one.
		if r, ok := any(e.props.ngAutomation).(actionlog.RevisionResourcer); ok {
			resourceRevisionID = r.RevisionRef()
		} else {
			resourceRevisionID = resourceProjectID
		}
	}
	var (
		actionID uint64
		beganAt  time.Time
	)
	if e.props != nil {
		actionID, beganAt = e.props.actionID, e.props.beganAt
	}
	return &actionlog.Action{
		ID:                 actionID,
		Timestamp:          beganAt,
		Resource:           resource,
		Event:              e.resource + "." + e.action,
		ResourceProjectID:  resourceProjectID,
		ResourceRevisionID: resourceRevisionID,
		Action:             e.action,
		Severity:           e.severity,
		Description:        e.String(),
		Meta:               e.props.Serialize(),
		Delta:              actionlog.Delta(e.props.diff),
		OldState:           actionlog.OldState(e.props.old),
	}
}

// *********************************************************************************************************************
// *********************************************************************************************************************
// Action constructors

// NgAutomationActionSearch returns "automation:ng-automation.search" action
//
// This function is auto-generated.
func NgAutomationActionSearch(props ...*ngAutomationActionProps) *ngAutomationAction {
	a := &ngAutomationAction{
		timestamp: time.Now(),
		resource:  "automation:ng-automation",
		action:    "search",
		log:       "searched for matching ngAutomations",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// NgAutomationActionLookup returns "automation:ng-automation.lookup" action
//
// This function is auto-generated.
func NgAutomationActionLookup(props ...*ngAutomationActionProps) *ngAutomationAction {
	a := &ngAutomationAction{
		timestamp: time.Now(),
		resource:  "automation:ng-automation",
		action:    "lookup",
		log:       "looked-up for a {{ngAutomation}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// NgAutomationActionCreate returns "automation:ng-automation.create" action
//
// This function is auto-generated.
func NgAutomationActionCreate(props ...*ngAutomationActionProps) *ngAutomationAction {
	a := &ngAutomationAction{
		timestamp: time.Now(),
		resource:  "automation:ng-automation",
		action:    "create",
		log:       "created {{ngAutomation}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// NgAutomationActionUpdate returns "automation:ng-automation.update" action
//
// This function is auto-generated.
func NgAutomationActionUpdate(props ...*ngAutomationActionProps) *ngAutomationAction {
	a := &ngAutomationAction{
		timestamp: time.Now(),
		resource:  "automation:ng-automation",
		action:    "update",
		log:       "updated {{ngAutomation}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// NgAutomationActionDelete returns "automation:ng-automation.delete" action
//
// This function is auto-generated.
func NgAutomationActionDelete(props ...*ngAutomationActionProps) *ngAutomationAction {
	a := &ngAutomationAction{
		timestamp: time.Now(),
		resource:  "automation:ng-automation",
		action:    "delete",
		log:       "deleted {{ngAutomation}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// NgAutomationActionUndelete returns "automation:ng-automation.undelete" action
//
// This function is auto-generated.
func NgAutomationActionUndelete(props ...*ngAutomationActionProps) *ngAutomationAction {
	a := &ngAutomationAction{
		timestamp: time.Now(),
		resource:  "automation:ng-automation",
		action:    "undelete",
		log:       "undeleted {{ngAutomation}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// NgAutomationActionExecute returns "automation:ng-automation.execute" action
//
// This function is auto-generated.
func NgAutomationActionExecute(props ...*ngAutomationActionProps) *ngAutomationAction {
	a := &ngAutomationAction{
		timestamp: time.Now(),
		resource:  "automation:ng-automation",
		action:    "execute",
		log:       "{{ngAutomation}} executed",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// NgAutomationActionExec returns "automation:ng-automation.exec" action
//
// This function is auto-generated.
func NgAutomationActionExec(props ...*ngAutomationActionProps) *ngAutomationAction {
	a := &ngAutomationAction{
		timestamp: time.Now(),
		resource:  "automation:ng-automation",
		action:    "exec",
		log:       "{{ngAutomation}} execution started",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// NgAutomationActionExecAndWait returns "automation:ng-automation.execAndWait" action
//
// This function is auto-generated.
func NgAutomationActionExecAndWait(props ...*ngAutomationActionProps) *ngAutomationAction {
	a := &ngAutomationAction{
		timestamp: time.Now(),
		resource:  "automation:ng-automation",
		action:    "execAndWait",
		log:       "{{ngAutomation}} executed synchronously",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// NgAutomationActionGetExecutions returns "automation:ng-automation.getExecutions" action
//
// This function is auto-generated.
func NgAutomationActionGetExecutions(props ...*ngAutomationActionProps) *ngAutomationAction {
	a := &ngAutomationAction{
		timestamp: time.Now(),
		resource:  "automation:ng-automation",
		action:    "getExecutions",
		log:       "retrieved executions for {{ngAutomation}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// NgAutomationActionGetExecutionTrace returns "automation:ng-automation.getExecutionTrace" action
//
// This function is auto-generated.
func NgAutomationActionGetExecutionTrace(props ...*ngAutomationActionProps) *ngAutomationAction {
	a := &ngAutomationAction{
		timestamp: time.Now(),
		resource:  "automation:ng-automation",
		action:    "getExecutionTrace",
		log:       "retrieved execution trace",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// NgAutomationActionStopExecution returns "automation:ng-automation.stopExecution" action
//
// This function is auto-generated.
func NgAutomationActionStopExecution(props ...*ngAutomationActionProps) *ngAutomationAction {
	a := &ngAutomationAction{
		timestamp: time.Now(),
		resource:  "automation:ng-automation",
		action:    "stopExecution",
		log:       "stopped a run of {{ngAutomation}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// NgAutomationActionGetAllExecutions returns "automation:ng-automation.getAllExecutions" action
//
// This function is auto-generated.
func NgAutomationActionGetAllExecutions(props ...*ngAutomationActionProps) *ngAutomationAction {
	a := &ngAutomationAction{
		timestamp: time.Now(),
		resource:  "automation:ng-automation",
		action:    "getAllExecutions",
		log:       "retrieved all executions",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// NgAutomationActionLoad returns "automation:ng-automation.load" action
//
// This function is auto-generated.
func NgAutomationActionLoad(props ...*ngAutomationActionProps) *ngAutomationAction {
	a := &ngAutomationAction{
		timestamp: time.Now(),
		resource:  "automation:ng-automation",
		action:    "load",
		log:       "loaded automations",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// *********************************************************************************************************************
// *********************************************************************************************************************
// Error constructors

// NgAutomationErrGeneric returns "automation:ng-automation.generic" as *errors.Error
//
// This function is auto-generated.
func NgAutomationErrGeneric(mm ...*ngAutomationActionProps) *errors.Error {
	var p = &ngAutomationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "automation:ng-automation"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(ngAutomationLogMetaKey{}, "{{err}}"),
		errors.Meta(ngAutomationPropsMetaKey{}, p),
		errors.Meta(ngAutomationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "ng-automation.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// NgAutomationErrNotFound returns "automation:ng-automation.notFound" as *errors.Error
//
// This function is auto-generated.
func NgAutomationErrNotFound(mm ...*ngAutomationActionProps) *errors.Error {
	var p = &ngAutomationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("ngAutomation not found", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "automation:ng-automation"),

		errors.Meta(ngAutomationPropsMetaKey{}, p),
		errors.Meta(ngAutomationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "ng-automation.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// NgAutomationErrInvalidID returns "automation:ng-automation.invalidID" as *errors.Error
//
// This function is auto-generated.
func NgAutomationErrInvalidID(mm ...*ngAutomationActionProps) *errors.Error {
	var p = &ngAutomationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid ID", nil),

		errors.Meta("type", "invalidID"),
		errors.Meta("resource", "automation:ng-automation"),

		errors.Meta(ngAutomationPropsMetaKey{}, p),
		errors.Meta(ngAutomationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "ng-automation.errors.invalidID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// NgAutomationErrDisabled returns "automation:ng-automation.disabled" as *errors.Error
//
// This function is auto-generated.
func NgAutomationErrDisabled(mm ...*ngAutomationActionProps) *errors.Error {
	var p = &ngAutomationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("disabled ngAutomation or trigger", nil),

		errors.Meta("type", "disabled"),
		errors.Meta("resource", "automation:ng-automation"),

		errors.Meta(ngAutomationPropsMetaKey{}, p),
		errors.Meta(ngAutomationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "ng-automation.errors.disabled"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// NgAutomationErrInvalidHandle returns "automation:ng-automation.invalidHandle" as *errors.Error
//
// This function is auto-generated.
func NgAutomationErrInvalidHandle(mm ...*ngAutomationActionProps) *errors.Error {
	var p = &ngAutomationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid handle", nil),

		errors.Meta("type", "invalidHandle"),
		errors.Meta("resource", "automation:ng-automation"),

		errors.Meta(ngAutomationPropsMetaKey{}, p),
		errors.Meta(ngAutomationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "ng-automation.errors.invalidHandle"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// NgAutomationErrMissingName returns "automation:ng-automation.missingName" as *errors.Error
//
// This function is auto-generated.
func NgAutomationErrMissingName(mm ...*ngAutomationActionProps) *errors.Error {
	var p = &ngAutomationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("missing name", nil),

		errors.Meta("type", "missingName"),
		errors.Meta("resource", "automation:ng-automation"),

		errors.Meta(ngAutomationPropsMetaKey{}, p),
		errors.Meta(ngAutomationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "ng-automation.errors.missingName"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// NgAutomationErrEmptyEntry returns "automation:ng-automation.emptyEntry" as *errors.Error
//
// This function is auto-generated.
func NgAutomationErrEmptyEntry(mm ...*ngAutomationActionProps) *errors.Error {
	var p = &ngAutomationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the TAQ has an empty {{entry}}", nil),

		errors.Meta("type", "emptyEntry"),
		errors.Meta("resource", "automation:ng-automation"),

		errors.Meta(ngAutomationPropsMetaKey{}, p),
		errors.Meta(ngAutomationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "ng-automation.errors.emptyEntry"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// NgAutomationErrUnknownEntryPoint returns "automation:ng-automation.unknownEntryPoint" as *errors.Error
//
// This function is auto-generated.
func NgAutomationErrUnknownEntryPoint(mm ...*ngAutomationActionProps) *errors.Error {
	var p = &ngAutomationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the TAQ has no trigger {{entry}} to start from", nil),

		errors.Meta("type", "unknownEntryPoint"),
		errors.Meta("resource", "automation:ng-automation"),

		errors.Meta(ngAutomationPropsMetaKey{}, p),
		errors.Meta(ngAutomationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "ng-automation.errors.unknownEntryPoint"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// NgAutomationErrUnresolvedIssues returns "automation:ng-automation.unresolvedIssues" as *errors.Error
//
// This function is auto-generated.
func NgAutomationErrUnresolvedIssues(mm ...*ngAutomationActionProps) *errors.Error {
	var p = &ngAutomationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the TAQ has unresolved issues and cannot run: {{issues}}", nil),

		errors.Meta("type", "unresolvedIssues"),
		errors.Meta("resource", "automation:ng-automation"),

		errors.Meta(ngAutomationPropsMetaKey{}, p),
		errors.Meta(ngAutomationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "ng-automation.errors.unresolvedIssues"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// NgAutomationErrMissingInput returns "automation:ng-automation.missingInput" as *errors.Error
//
// This function is auto-generated.
func NgAutomationErrMissingInput(mm ...*ngAutomationActionProps) *errors.Error {
	var p = &ngAutomationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the TAQ cannot run without its required input {{input}}", nil),

		errors.Meta("type", "missingInput"),
		errors.Meta("resource", "automation:ng-automation"),

		errors.Meta(ngAutomationPropsMetaKey{}, p),
		errors.Meta(ngAutomationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "ng-automation.errors.missingInput"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// NgAutomationErrStaleData returns "automation:ng-automation.staleData" as *errors.Error
//
// This function is auto-generated.
func NgAutomationErrStaleData(mm ...*ngAutomationActionProps) *errors.Error {
	var p = &ngAutomationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("ngAutomation was modified by someone else or by a ngAutomation after you've opened it. Please refresh to see the latest updated version", nil),

		errors.Meta("type", "staleData"),
		errors.Meta("resource", "automation:ng-automation"),

		errors.Meta(ngAutomationPropsMetaKey{}, p),
		errors.Meta(ngAutomationSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "ng-automation.errors.staleData"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// NgAutomationErrNotAllowedToRead returns "automation:ng-automation.notAllowedToRead" as *errors.Error
//
// This function is auto-generated.
func NgAutomationErrNotAllowedToRead(mm ...*ngAutomationActionProps) *errors.Error {
	var p = &ngAutomationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to read this ngAutomation", nil),

		errors.Meta("type", "notAllowedToRead"),
		errors.Meta("resource", "automation:ng-automation"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(ngAutomationLogMetaKey{}, "failed to read {{ngAutomation.handle}}; insufficient permissions"),
		errors.Meta(ngAutomationPropsMetaKey{}, p),
		errors.Meta(ngAutomationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "ng-automation.errors.notAllowedToRead"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// NgAutomationErrNotAllowedToSearch returns "automation:ng-automation.notAllowedToSearch" as *errors.Error
//
// This function is auto-generated.
func NgAutomationErrNotAllowedToSearch(mm ...*ngAutomationActionProps) *errors.Error {
	var p = &ngAutomationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to search or list ngAutomations", nil),

		errors.Meta("type", "notAllowedToSearch"),
		errors.Meta("resource", "automation:ng-automation"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(ngAutomationLogMetaKey{}, "failed to search or list ngAutomation; insufficient permissions"),
		errors.Meta(ngAutomationPropsMetaKey{}, p),
		errors.Meta(ngAutomationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "ng-automation.errors.notAllowedToSearch"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// NgAutomationErrNotAllowedToCreate returns "automation:ng-automation.notAllowedToCreate" as *errors.Error
//
// This function is auto-generated.
func NgAutomationErrNotAllowedToCreate(mm ...*ngAutomationActionProps) *errors.Error {
	var p = &ngAutomationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to create ngAutomations", nil),

		errors.Meta("type", "notAllowedToCreate"),
		errors.Meta("resource", "automation:ng-automation"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(ngAutomationLogMetaKey{}, "failed to create ngAutomation; insufficient permissions"),
		errors.Meta(ngAutomationPropsMetaKey{}, p),
		errors.Meta(ngAutomationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "ng-automation.errors.notAllowedToCreate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// NgAutomationErrNotAllowedToUpdate returns "automation:ng-automation.notAllowedToUpdate" as *errors.Error
//
// This function is auto-generated.
func NgAutomationErrNotAllowedToUpdate(mm ...*ngAutomationActionProps) *errors.Error {
	var p = &ngAutomationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to update this ngAutomation", nil),

		errors.Meta("type", "notAllowedToUpdate"),
		errors.Meta("resource", "automation:ng-automation"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(ngAutomationLogMetaKey{}, "failed to update {{ngAutomation}}; insufficient permissions"),
		errors.Meta(ngAutomationPropsMetaKey{}, p),
		errors.Meta(ngAutomationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "ng-automation.errors.notAllowedToUpdate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// NgAutomationErrNotAllowedToDelete returns "automation:ng-automation.notAllowedToDelete" as *errors.Error
//
// This function is auto-generated.
func NgAutomationErrNotAllowedToDelete(mm ...*ngAutomationActionProps) *errors.Error {
	var p = &ngAutomationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to delete this ngAutomation", nil),

		errors.Meta("type", "notAllowedToDelete"),
		errors.Meta("resource", "automation:ng-automation"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(ngAutomationLogMetaKey{}, "failed to delete {{ngAutomation}}; insufficient permissions"),
		errors.Meta(ngAutomationPropsMetaKey{}, p),
		errors.Meta(ngAutomationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "ng-automation.errors.notAllowedToDelete"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// NgAutomationErrNotAllowedToUndelete returns "automation:ng-automation.notAllowedToUndelete" as *errors.Error
//
// This function is auto-generated.
func NgAutomationErrNotAllowedToUndelete(mm ...*ngAutomationActionProps) *errors.Error {
	var p = &ngAutomationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to undelete this ngAutomation", nil),

		errors.Meta("type", "notAllowedToUndelete"),
		errors.Meta("resource", "automation:ng-automation"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(ngAutomationLogMetaKey{}, "failed to undelete {{ngAutomation}}; insufficient permissions"),
		errors.Meta(ngAutomationPropsMetaKey{}, p),
		errors.Meta(ngAutomationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "ng-automation.errors.notAllowedToUndelete"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// NgAutomationErrNotAllowedToExecute returns "automation:ng-automation.notAllowedToExecute" as *errors.Error
//
// This function is auto-generated.
func NgAutomationErrNotAllowedToExecute(mm ...*ngAutomationActionProps) *errors.Error {
	var p = &ngAutomationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to execute this ngAutomation", nil),

		errors.Meta("type", "notAllowedToExecute"),
		errors.Meta("resource", "automation:ng-automation"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(ngAutomationLogMetaKey{}, "failed to execute {{ngAutomation}}; insufficient permissions"),
		errors.Meta(ngAutomationPropsMetaKey{}, p),
		errors.Meta(ngAutomationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "ng-automation.errors.notAllowedToExecute"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// NgAutomationErrNotAllowedToManageExecutions returns "automation:ng-automation.notAllowedToManageExecutions" as *errors.Error
//
// This function is auto-generated.
func NgAutomationErrNotAllowedToManageExecutions(mm ...*ngAutomationActionProps) *errors.Error {
	var p = &ngAutomationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to manage runs of this ngAutomation", nil),

		errors.Meta("type", "notAllowedToManageExecutions"),
		errors.Meta("resource", "automation:ng-automation"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(ngAutomationLogMetaKey{}, "failed to stop a run of {{ngAutomation}}; insufficient permissions"),
		errors.Meta(ngAutomationPropsMetaKey{}, p),
		errors.Meta(ngAutomationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "ng-automation.errors.notAllowedToManageExecutions"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// NgAutomationErrExecutionNotRunning returns "automation:ng-automation.executionNotRunning" as *errors.Error
//
// This function is auto-generated.
func NgAutomationErrExecutionNotRunning(mm ...*ngAutomationActionProps) *errors.Error {
	var p = &ngAutomationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("this run is not queued or running", nil),

		errors.Meta("type", "executionNotRunning"),
		errors.Meta("resource", "automation:ng-automation"),

		errors.Meta(ngAutomationPropsMetaKey{}, p),
		errors.Meta(ngAutomationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "ng-automation.errors.executionNotRunning"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// NgAutomationErrExecutionNotFound returns "automation:ng-automation.executionNotFound" as *errors.Error
//
// This function is auto-generated.
func NgAutomationErrExecutionNotFound(mm ...*ngAutomationActionProps) *errors.Error {
	var p = &ngAutomationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("no run with this ID belongs to this ngAutomation", nil),

		errors.Meta("type", "executionNotFound"),
		errors.Meta("resource", "automation:ng-automation"),

		errors.Meta(ngAutomationPropsMetaKey{}, p),
		errors.Meta(ngAutomationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "ng-automation.errors.executionNotFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// NgAutomationErrUnknownNgAutomationStep returns "automation:ng-automation.unknownNgAutomationStep" as *errors.Error
//
// This function is auto-generated.
func NgAutomationErrUnknownNgAutomationStep(mm ...*ngAutomationActionProps) *errors.Error {
	var p = &ngAutomationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("unknown ngAutomation step", nil),

		errors.Meta("type", "unknownNgAutomationStep"),
		errors.Meta("resource", "automation:ng-automation"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(ngAutomationLogMetaKey{}, "failed to execute {{ngAutomation}}; unknown ngAutomation step"),
		errors.Meta(ngAutomationPropsMetaKey{}, p),
		errors.Meta(ngAutomationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "ng-automation.errors.unknownNgAutomationStep"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// NgAutomationErrHandleNotUnique returns "automation:ng-automation.handleNotUnique" as *errors.Error
//
// This function is auto-generated.
func NgAutomationErrHandleNotUnique(mm ...*ngAutomationActionProps) *errors.Error {
	var p = &ngAutomationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("ngAutomation handle not unique", nil),

		errors.Meta("type", "handleNotUnique"),
		errors.Meta("resource", "automation:ng-automation"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(ngAutomationLogMetaKey{}, "duplicate handle used for ngAutomation ({{ngAutomation}})"),
		errors.Meta(ngAutomationPropsMetaKey{}, p),
		errors.Meta(ngAutomationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "ng-automation.errors.handleNotUnique"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// NgAutomationErrRunAsInvalid returns "automation:ng-automation.runAsInvalid" as *errors.Error
//
// This function is auto-generated.
func NgAutomationErrRunAsInvalid(mm ...*ngAutomationActionProps) *errors.Error {
	var p = &ngAutomationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the user this TAQ runs as is suspended or deleted", nil),

		errors.Meta("type", "runAsInvalid"),
		errors.Meta("resource", "automation:ng-automation"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(ngAutomationLogMetaKey{}, "failed to run {{ngAutomation}}; its run-as user is suspended or deleted"),
		errors.Meta(ngAutomationPropsMetaKey{}, p),
		errors.Meta(ngAutomationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "ng-automation.errors.runAsInvalid"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// NgAutomationErrRunAsRequired returns "automation:ng-automation.runAsRequired" as *errors.Error
//
// This function is auto-generated.
func NgAutomationErrRunAsRequired(mm ...*ngAutomationActionProps) *errors.Error {
	var p = &ngAutomationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("this TAQ was started by the system (a schedule, a connector or a webhook), not by a person who is signed in, and has no run-as user: set Run as before it can run", nil),

		errors.Meta("type", "runAsRequired"),
		errors.Meta("resource", "automation:ng-automation"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(ngAutomationLogMetaKey{}, "failed to run {{ngAutomation}}; started by the system and has no run-as user"),
		errors.Meta(ngAutomationPropsMetaKey{}, p),
		errors.Meta(ngAutomationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "ng-automation.errors.runAsRequired"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// NgAutomationErrNotAllowedToSetRunAs returns "automation:ng-automation.notAllowedToSetRunAs" as *errors.Error
//
// This function is auto-generated.
func NgAutomationErrNotAllowedToSetRunAs(mm ...*ngAutomationActionProps) *errors.Error {
	var p = &ngAutomationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to run this TAQ as the selected user", nil),

		errors.Meta("type", "notAllowedToSetRunAs"),
		errors.Meta("resource", "automation:ng-automation"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(ngAutomationLogMetaKey{}, "failed to set run-as user on {{ngAutomation}}; insufficient permissions"),
		errors.Meta(ngAutomationPropsMetaKey{}, p),
		errors.Meta(ngAutomationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "ng-automation.errors.notAllowedToSetRunAs"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// NgAutomationErrNotAllowedToChangeOwner returns "automation:ng-automation.notAllowedToChangeOwner" as *errors.Error
//
// This function is auto-generated.
func NgAutomationErrNotAllowedToChangeOwner(mm ...*ngAutomationActionProps) *errors.Error {
	var p = &ngAutomationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to change owner of this TAQ", nil),

		errors.Meta("type", "notAllowedToChangeOwner"),
		errors.Meta("resource", "automation:ng-automation"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(ngAutomationLogMetaKey{}, "failed to change owner of {{ngAutomation}}; insufficient permissions"),
		errors.Meta(ngAutomationPropsMetaKey{}, p),
		errors.Meta(ngAutomationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "ng-automation.errors.notAllowedToChangeOwner"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// NgAutomationErrNotAllowedToExecuteCorredorStep returns "automation:ng-automation.notAllowedToExecuteCorredorStep" as *errors.Error
//
// This function is auto-generated.
func NgAutomationErrNotAllowedToExecuteCorredorStep(mm ...*ngAutomationActionProps) *errors.Error {
	var p = &ngAutomationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to run corredorExec function, corredor is disabled", nil),

		errors.Meta("type", "notAllowedToExecuteCorredorStep"),
		errors.Meta("resource", "automation:ng-automation"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(ngAutomationLogMetaKey{}, "failed to execute {{ngAutomation}} with corredorExec function step; corredor is disabled"),
		errors.Meta(ngAutomationPropsMetaKey{}, p),
		errors.Meta(ngAutomationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "ng-automation.errors.notAllowedToExecuteCorredorStep"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// NgAutomationErrMaximumCallStackSizeExceeded returns "automation:ng-automation.maximumCallStackSizeExceeded" as *errors.Error
//
// This function is auto-generated.
func NgAutomationErrMaximumCallStackSizeExceeded(mm ...*ngAutomationActionProps) *errors.Error {
	var p = &ngAutomationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("maximum call stack size exceeded", nil),

		errors.Meta("type", "maximumCallStackSizeExceeded"),
		errors.Meta("resource", "automation:ng-automation"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(ngAutomationLogMetaKey{}, "maximum call stack size exceeded"),
		errors.Meta(ngAutomationPropsMetaKey{}, p),
		errors.Meta(ngAutomationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "ng-automation.errors.maximumCallStackSizeExceeded"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// *********************************************************************************************************************
// *********************************************************************************************************************

// recordAction is a service helper function wraps function that can return error
//
// It will wrap unrecognized/internal errors with generic errors.
//
// This function is auto-generated.
func (svc ngAutomation) recordAction(ctx context.Context, props *ngAutomationActionProps, actionFn func(...*ngAutomationActionProps) *ngAutomationAction, err error, diff ...any) error {
	if len(diff) == 2 && diff[0] != nil {
		if props.before != nil {
			diff[0] = props.before
		}
		props.setDiff(actionlog.DiffResourceState(diff[0], diff[1]))
		props.setOld(diff[0])
	}
	if svc.actionlog == nil || actionFn == nil {
		// action log disabled or no action fn passed, return error as-is
		return err
	} else if err == nil {
		// action completed w/o error, record it
		svc.actionlog.Record(ctx, actionFn(props).ToAction())
		return nil
	}

	a := actionFn(props).ToAction()

	// Extracting error information and recording it as action
	a.Error = err.Error()
	a.Severity = actionlog.Error
	// the action's own message describes it succeeding
	a.Description = "failed: " + a.Description

	switch c := err.(type) {
	case *errors.Error:
		m := c.Meta()

		a.Error = err.Error()
		if s, ok := m[ngAutomationSeverityMetaKey{}].(actionlog.Severity); ok {
			a.Severity = s
		}
		if log := m.AsString(ngAutomationLogMetaKey{}); log != "" {
			a.Description = props.Format(log, err)
		}

		if p, has := m[ngAutomationPropsMetaKey{}]; has {
			a.Meta = p.(*ngAutomationActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
