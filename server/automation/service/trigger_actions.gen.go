package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// automation/service/trigger_actions.yaml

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
	triggerActionProps struct {
		trigger *types.Trigger
		new     *types.Trigger
		update  *types.Trigger
		filter  *types.TriggerFilter
		diff    []*revisions.Change
		old     json.RawMessage
		before  any

		// the ID reserved by begin, and when it was
		actionID uint64
		beganAt  time.Time
	}

	triggerAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *triggerActionProps
	}

	triggerLogMetaKey      struct{}
	triggerPropsMetaKey    struct{}
	triggerSeverityMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setTrigger updates triggerActionProps's trigger
//
// This function is auto-generated.
func (p *triggerActionProps) setTrigger(trigger *types.Trigger) *triggerActionProps {
	p.trigger = trigger
	return p
}

// setNew updates triggerActionProps's new
//
// This function is auto-generated.
func (p *triggerActionProps) setNew(new *types.Trigger) *triggerActionProps {
	p.new = new
	return p
}

// setUpdate updates triggerActionProps's update
//
// This function is auto-generated.
func (p *triggerActionProps) setUpdate(update *types.Trigger) *triggerActionProps {
	p.update = update
	return p
}

// setFilter updates triggerActionProps's filter
//
// This function is auto-generated.
func (p *triggerActionProps) setFilter(filter *types.TriggerFilter) *triggerActionProps {
	p.filter = filter
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *triggerActionProps) setDiff(diff []*revisions.Change) *triggerActionProps {
	p.diff = diff
	return p
}

// begin reserves the ID of the action these props describe, before what it
// causes runs: the returned context runs that, with the action as its parent.
// The action is logged at the time it began, ahead of what it caused.
//
// This function is auto-generated.
func (p *triggerActionProps) begin(ctx context.Context) context.Context {
	ctx, p.actionID = actionlog.Begin(ctx)
	p.beganAt = time.Now()
	return ctx
}

// setOld stores the JSON snapshot of the resource before the update, in the
// shape the action log diffs it.
//
// This function is auto-generated.
func (p *triggerActionProps) setOld(v any) *triggerActionProps {
	p.old, _ = json.Marshal(actionlog.LoggedState(v))
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *triggerActionProps) setBefore(v any) *triggerActionProps {
	p.before = v
	return p
}

// Serialize converts triggerActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p triggerActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.trigger != nil {
		m.Set("trigger.ID", p.trigger.ID, true)
	}
	if p.new != nil {
		m.Set("new.ID", p.new.ID, true)
	}
	if p.update != nil {
		m.Set("update.ID", p.update.ID, true)
	}
	if p.filter != nil {
	}

	return m
}

// tr translates string and replaces meta value placeholder with values
//
// This function is auto-generated.
func (p triggerActionProps) Format(in string, err error) string {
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

	if p.trigger == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{trigger}}", "trigger")
		pairs = append(pairs, "{{trigger.ID}}", "trigger")
	} else {
		// replacement for "{{trigger}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{trigger}}",
			actionlog.Subject(
				"trigger",
				p.trigger.ID,
			),
		)
		pairs = append(pairs, "{{trigger.ID}}", fns(p.trigger.ID))
	}

	if p.new == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{new}}", "new")
		pairs = append(pairs, "{{new.ID}}", "new")
	} else {
		// replacement for "{{new}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{new}}",
			actionlog.Subject(
				"new",
				p.new.ID,
			),
		)
		pairs = append(pairs, "{{new.ID}}", fns(p.new.ID))
	}

	if p.update == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{update}}", "update")
		pairs = append(pairs, "{{update.ID}}", "update")
	} else {
		// replacement for "{{update}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{update}}",
			actionlog.Subject(
				"update",
				p.update.ID,
			),
		)
		pairs = append(pairs, "{{update.ID}}", fns(p.update.ID))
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
	return strings.NewReplacer(pairs...).Replace(in)
}

// *********************************************************************************************************************
// *********************************************************************************************************************
// Action methods

// String returns loggable description as string
//
// This function is auto-generated.
func (a *triggerAction) String() string {
	var props = &triggerActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *triggerAction) ToAction() *actionlog.Action {
	resource := e.resource
	var resourceProjectID uint64
	var resourceRevisionID uint64
	if e.props != nil && e.props.trigger != nil {
		if r, ok := any(e.props.trigger).(actionlog.RbacResourcer); ok {
			resource = r.RbacResource()
		}

		// Attribute the event to the project owning the affected resource. This is
		// independent of the request scope, so the log stays filterable per project
		// on routes that carry no project.
		if r, ok := any(e.props.trigger).(actionlog.ProjectResourcer); ok {
			resourceProjectID = r.ProjectRef()
		}

		// Attribute the event to the revision owning (or assigned to) the affected
		// resource. Work items (RevisionResourcer) file against the chain root and
		// carry their own, independent revision assignment. Everything else already
		// denormalises the revision onto ProjectRef() -- every projects row is its
		// own revision, so whichever revision project row a resource lives under
		// already is one.
		if r, ok := any(e.props.trigger).(actionlog.RevisionResourcer); ok {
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

// TriggerActionSearch returns "automation:trigger.search" action
//
// This function is auto-generated.
func TriggerActionSearch(props ...*triggerActionProps) *triggerAction {
	a := &triggerAction{
		timestamp: time.Now(),
		resource:  "automation:trigger",
		action:    "search",
		log:       "searched for matching triggers",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// TriggerActionLookup returns "automation:trigger.lookup" action
//
// This function is auto-generated.
func TriggerActionLookup(props ...*triggerActionProps) *triggerAction {
	a := &triggerAction{
		timestamp: time.Now(),
		resource:  "automation:trigger",
		action:    "lookup",
		log:       "looked-up for a {{trigger}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// TriggerActionCreate returns "automation:trigger.create" action
//
// This function is auto-generated.
func TriggerActionCreate(props ...*triggerActionProps) *triggerAction {
	a := &triggerAction{
		timestamp: time.Now(),
		resource:  "automation:trigger",
		action:    "create",
		log:       "created {{trigger}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// TriggerActionUpdate returns "automation:trigger.update" action
//
// This function is auto-generated.
func TriggerActionUpdate(props ...*triggerActionProps) *triggerAction {
	a := &triggerAction{
		timestamp: time.Now(),
		resource:  "automation:trigger",
		action:    "update",
		log:       "updated {{trigger}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// TriggerActionDelete returns "automation:trigger.delete" action
//
// This function is auto-generated.
func TriggerActionDelete(props ...*triggerActionProps) *triggerAction {
	a := &triggerAction{
		timestamp: time.Now(),
		resource:  "automation:trigger",
		action:    "delete",
		log:       "deleted {{trigger}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// TriggerActionUndelete returns "automation:trigger.undelete" action
//
// This function is auto-generated.
func TriggerActionUndelete(props ...*triggerActionProps) *triggerAction {
	a := &triggerAction{
		timestamp: time.Now(),
		resource:  "automation:trigger",
		action:    "undelete",
		log:       "undeleted {{trigger}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// TriggerActionSearchOnManual returns "automation:trigger.searchOnManual" action
//
// This function is auto-generated.
func TriggerActionSearchOnManual(props ...*triggerActionProps) *triggerAction {
	a := &triggerAction{
		timestamp: time.Now(),
		resource:  "automation:trigger",
		action:    "searchOnManual",
		log:       "searched for manual trigger",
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

// TriggerErrGeneric returns "automation:trigger.generic" as *errors.Error
//
// This function is auto-generated.
func TriggerErrGeneric(mm ...*triggerActionProps) *errors.Error {
	var p = &triggerActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "automation:trigger"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(triggerLogMetaKey{}, "{{err}}"),
		errors.Meta(triggerPropsMetaKey{}, p),
		errors.Meta(triggerSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "trigger.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// TriggerErrNotFound returns "automation:trigger.notFound" as *errors.Error
//
// This function is auto-generated.
func TriggerErrNotFound(mm ...*triggerActionProps) *errors.Error {
	var p = &triggerActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("trigger not found", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "automation:trigger"),

		errors.Meta(triggerPropsMetaKey{}, p),
		errors.Meta(triggerSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "trigger.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// TriggerErrInvalidID returns "automation:trigger.invalidID" as *errors.Error
//
// This function is auto-generated.
func TriggerErrInvalidID(mm ...*triggerActionProps) *errors.Error {
	var p = &triggerActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid ID", nil),

		errors.Meta("type", "invalidID"),
		errors.Meta("resource", "automation:trigger"),

		errors.Meta(triggerPropsMetaKey{}, p),
		errors.Meta(triggerSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "trigger.errors.invalidID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// TriggerErrStaleData returns "automation:trigger.staleData" as *errors.Error
//
// This function is auto-generated.
func TriggerErrStaleData(mm ...*triggerActionProps) *errors.Error {
	var p = &triggerActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("trigger was modified by someone else or by a workflow after you've opened it. Please refresh to see the latest updated version", nil),

		errors.Meta("type", "staleData"),
		errors.Meta("resource", "automation:trigger"),

		errors.Meta(triggerPropsMetaKey{}, p),
		errors.Meta(triggerSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "trigger.errors.staleData"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// TriggerErrInvalidInterval returns "automation:trigger.invalidInterval" as *errors.Error
//
// This function is auto-generated.
func TriggerErrInvalidInterval(mm ...*triggerActionProps) *errors.Error {
	var p = &triggerActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid interval; use five cron fields: minute, hour, day of month, month and day of week (e.g. 0 6 * * *)", nil),

		errors.Meta("type", "invalidInterval"),
		errors.Meta("resource", "automation:trigger"),

		errors.Meta(triggerPropsMetaKey{}, p),
		errors.Meta(triggerSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "trigger.errors.invalidInterval"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// TriggerErrValueRequired returns "automation:trigger.valueRequired" as *errors.Error
//
// This function is auto-generated.
func TriggerErrValueRequired(mm ...*triggerActionProps) *errors.Error {
	var p = &triggerActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("an enabled interval or timestamp trigger needs a value", nil),

		errors.Meta("type", "valueRequired"),
		errors.Meta("resource", "automation:trigger"),

		errors.Meta(triggerPropsMetaKey{}, p),
		errors.Meta(triggerSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "trigger.errors.valueRequired"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// TriggerErrInvalidTimestamp returns "automation:trigger.invalidTimestamp" as *errors.Error
//
// This function is auto-generated.
func TriggerErrInvalidTimestamp(mm ...*triggerActionProps) *errors.Error {
	var p = &triggerActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid timestamp; use an RFC 3339 date and time (e.g. 2026-10-01T06:00:00Z)", nil),

		errors.Meta("type", "invalidTimestamp"),
		errors.Meta("resource", "automation:trigger"),

		errors.Meta(triggerPropsMetaKey{}, p),
		errors.Meta(triggerSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "trigger.errors.invalidTimestamp"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// TriggerErrInvalidConstraint returns "automation:trigger.invalidConstraint" as *errors.Error
//
// This function is auto-generated.
func TriggerErrInvalidConstraint(mm ...*triggerActionProps) *errors.Error {
	var p = &triggerActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid trigger constraint; the operator is not supported or its pattern does not compile", nil),

		errors.Meta("type", "invalidConstraint"),
		errors.Meta("resource", "automation:trigger"),

		errors.Meta(triggerPropsMetaKey{}, p),
		errors.Meta(triggerSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "trigger.errors.invalidConstraint"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// TriggerErrNotAllowedToRead returns "automation:trigger.notAllowedToRead" as *errors.Error
//
// This function is auto-generated.
func TriggerErrNotAllowedToRead(mm ...*triggerActionProps) *errors.Error {
	var p = &triggerActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to read this trigger", nil),

		errors.Meta("type", "notAllowedToRead"),
		errors.Meta("resource", "automation:trigger"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(triggerLogMetaKey{}, "failed to read {{trigger.ID}}; insufficient permissions"),
		errors.Meta(triggerPropsMetaKey{}, p),
		errors.Meta(triggerSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "trigger.errors.notAllowedToRead"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// TriggerErrNotAllowedToSearch returns "automation:trigger.notAllowedToSearch" as *errors.Error
//
// This function is auto-generated.
func TriggerErrNotAllowedToSearch(mm ...*triggerActionProps) *errors.Error {
	var p = &triggerActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to search or list triggers", nil),

		errors.Meta("type", "notAllowedToSearch"),
		errors.Meta("resource", "automation:trigger"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(triggerLogMetaKey{}, "failed to search or list trigger; insufficient permissions"),
		errors.Meta(triggerPropsMetaKey{}, p),
		errors.Meta(triggerSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "trigger.errors.notAllowedToSearch"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// TriggerErrNotAllowedToCreate returns "automation:trigger.notAllowedToCreate" as *errors.Error
//
// This function is auto-generated.
func TriggerErrNotAllowedToCreate(mm ...*triggerActionProps) *errors.Error {
	var p = &triggerActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to create triggers", nil),

		errors.Meta("type", "notAllowedToCreate"),
		errors.Meta("resource", "automation:trigger"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(triggerLogMetaKey{}, "failed to create trigger; insufficient permissions"),
		errors.Meta(triggerPropsMetaKey{}, p),
		errors.Meta(triggerSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "trigger.errors.notAllowedToCreate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// TriggerErrNotAllowedToUpdate returns "automation:trigger.notAllowedToUpdate" as *errors.Error
//
// This function is auto-generated.
func TriggerErrNotAllowedToUpdate(mm ...*triggerActionProps) *errors.Error {
	var p = &triggerActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to update this trigger", nil),

		errors.Meta("type", "notAllowedToUpdate"),
		errors.Meta("resource", "automation:trigger"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(triggerLogMetaKey{}, "failed to update {{trigger.ID}}; insufficient permissions"),
		errors.Meta(triggerPropsMetaKey{}, p),
		errors.Meta(triggerSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "trigger.errors.notAllowedToUpdate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// TriggerErrNotAllowedToDelete returns "automation:trigger.notAllowedToDelete" as *errors.Error
//
// This function is auto-generated.
func TriggerErrNotAllowedToDelete(mm ...*triggerActionProps) *errors.Error {
	var p = &triggerActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to delete this trigger", nil),

		errors.Meta("type", "notAllowedToDelete"),
		errors.Meta("resource", "automation:trigger"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(triggerLogMetaKey{}, "failed to delete {{trigger.ID}}; insufficient permissions"),
		errors.Meta(triggerPropsMetaKey{}, p),
		errors.Meta(triggerSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "trigger.errors.notAllowedToDelete"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// TriggerErrNotAllowedToUndelete returns "automation:trigger.notAllowedToUndelete" as *errors.Error
//
// This function is auto-generated.
func TriggerErrNotAllowedToUndelete(mm ...*triggerActionProps) *errors.Error {
	var p = &triggerActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to undelete this trigger", nil),

		errors.Meta("type", "notAllowedToUndelete"),
		errors.Meta("resource", "automation:trigger"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(triggerLogMetaKey{}, "failed to undelete {{trigger.ID}}; insufficient permissions"),
		errors.Meta(triggerPropsMetaKey{}, p),
		errors.Meta(triggerSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "trigger.errors.notAllowedToUndelete"),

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
func (svc trigger) recordAction(ctx context.Context, props *triggerActionProps, actionFn func(...*triggerActionProps) *triggerAction, err error, diff ...any) error {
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
		if s, ok := m[triggerSeverityMetaKey{}].(actionlog.Severity); ok {
			a.Severity = s
		}
		if log := m.AsString(triggerLogMetaKey{}); log != "" {
			a.Description = props.Format(log, err)
		}

		if p, has := m[triggerPropsMetaKey{}]; has {
			a.Meta = p.(*triggerActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
