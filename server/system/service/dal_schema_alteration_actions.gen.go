package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// system/service/dal_schema_alteration_actions.yaml

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/locale"
	"github.com/crusttech/human/server/pkg/revisions"
	"github.com/crusttech/human/server/system/types"
	"strings"
	"time"
)

type (
	dalSchemaAlterationActionProps struct {
		dalSchemaAlteration *types.DalSchemaAlteration
		new                 *types.DalSchemaAlteration
		apply               []uint64
		dismiss             []uint64
		existing            *types.DalSchemaAlteration
		filter              *types.DalSchemaAlterationFilter
		diff                []*revisions.Change
		old                 json.RawMessage
		before              any

		// the ID reserved by begin, and when it was
		actionID uint64
		beganAt  time.Time
	}

	dalSchemaAlterationAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *dalSchemaAlterationActionProps
	}

	dalSchemaAlterationLogMetaKey      struct{}
	dalSchemaAlterationPropsMetaKey    struct{}
	dalSchemaAlterationSeverityMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setDalSchemaAlteration updates dalSchemaAlterationActionProps's dalSchemaAlteration
//
// This function is auto-generated.
func (p *dalSchemaAlterationActionProps) setDalSchemaAlteration(dalSchemaAlteration *types.DalSchemaAlteration) *dalSchemaAlterationActionProps {
	p.dalSchemaAlteration = dalSchemaAlteration
	return p
}

// setNew updates dalSchemaAlterationActionProps's new
//
// This function is auto-generated.
func (p *dalSchemaAlterationActionProps) setNew(new *types.DalSchemaAlteration) *dalSchemaAlterationActionProps {
	p.new = new
	return p
}

// setApply updates dalSchemaAlterationActionProps's apply
//
// This function is auto-generated.
func (p *dalSchemaAlterationActionProps) setApply(apply []uint64) *dalSchemaAlterationActionProps {
	p.apply = apply
	return p
}

// setDismiss updates dalSchemaAlterationActionProps's dismiss
//
// This function is auto-generated.
func (p *dalSchemaAlterationActionProps) setDismiss(dismiss []uint64) *dalSchemaAlterationActionProps {
	p.dismiss = dismiss
	return p
}

// setExisting updates dalSchemaAlterationActionProps's existing
//
// This function is auto-generated.
func (p *dalSchemaAlterationActionProps) setExisting(existing *types.DalSchemaAlteration) *dalSchemaAlterationActionProps {
	p.existing = existing
	return p
}

// setFilter updates dalSchemaAlterationActionProps's filter
//
// This function is auto-generated.
func (p *dalSchemaAlterationActionProps) setFilter(filter *types.DalSchemaAlterationFilter) *dalSchemaAlterationActionProps {
	p.filter = filter
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *dalSchemaAlterationActionProps) setDiff(diff []*revisions.Change) *dalSchemaAlterationActionProps {
	p.diff = diff
	return p
}

// begin reserves the ID of the action these props describe, before what it
// causes runs: the returned context runs that, with the action as its parent.
// The action is logged at the time it began, ahead of what it caused.
//
// This function is auto-generated.
func (p *dalSchemaAlterationActionProps) begin(ctx context.Context) context.Context {
	ctx, p.actionID = actionlog.Begin(ctx)
	p.beganAt = time.Now()
	return ctx
}

// setOld stores the JSON snapshot of the resource before the update, in the
// shape the action log diffs it.
//
// This function is auto-generated.
func (p *dalSchemaAlterationActionProps) setOld(v any) *dalSchemaAlterationActionProps {
	p.old, _ = json.Marshal(actionlog.LoggedState(v))
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *dalSchemaAlterationActionProps) setBefore(v any) *dalSchemaAlterationActionProps {
	p.before = v
	return p
}

// Serialize converts dalSchemaAlterationActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p dalSchemaAlterationActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.dalSchemaAlteration != nil {
		m.Set("dalSchemaAlteration.ID", p.dalSchemaAlteration.ID, true)
	}
	if p.new != nil {
		m.Set("new.ID", p.new.ID, true)
	}
	m.Set("apply", p.apply, true)
	m.Set("dismiss", p.dismiss, true)
	if p.existing != nil {
		m.Set("existing.ID", p.existing.ID, true)
	}
	if p.filter != nil {
		m.Set("filter.alterationID", p.filter.AlterationID, true)
		m.Set("filter.batchID", p.filter.BatchID, true)
		m.Set("filter.kind", p.filter.Kind, true)
		m.Set("filter.deleted", p.filter.Deleted, true)
		m.Set("filter.completed", p.filter.Completed, true)
	}

	return m
}

// tr translates string and replaces meta value placeholder with values
//
// This function is auto-generated.
func (p dalSchemaAlterationActionProps) Format(in string, err error) string {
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

	if p.dalSchemaAlteration == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{dalSchemaAlteration}}", "dal schema alteration")
		pairs = append(pairs, "{{dalSchemaAlteration.ID}}", "dal schema alteration")
	} else {
		// replacement for "{{dalSchemaAlteration}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{dalSchemaAlteration}}",
			actionlog.Subject(
				"dal schema alteration",
				p.dalSchemaAlteration.ID,
			),
		)
		pairs = append(pairs, "{{dalSchemaAlteration.ID}}", fns(p.dalSchemaAlteration.ID))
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
	pairs = append(pairs, "{{apply}}", fns(p.apply))
	pairs = append(pairs, "{{dismiss}}", fns(p.dismiss))

	if p.existing == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{existing}}", "existing")
		pairs = append(pairs, "{{existing.ID}}", "existing")
	} else {
		// replacement for "{{existing}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{existing}}",
			actionlog.Subject(
				"existing",
				p.existing.ID,
			),
		)
		pairs = append(pairs, "{{existing.ID}}", fns(p.existing.ID))
	}

	if p.filter == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{filter}}", "filter")
		pairs = append(pairs, "{{filter.alterationID}}", "filter")
		pairs = append(pairs, "{{filter.batchID}}", "filter")
		pairs = append(pairs, "{{filter.kind}}", "filter")
		pairs = append(pairs, "{{filter.deleted}}", "filter")
		pairs = append(pairs, "{{filter.completed}}", "filter")
	} else {
		// replacement for "{{filter}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{filter}}",
			actionlog.Subject(
				"filter",
				p.filter.AlterationID,
				p.filter.BatchID,
				p.filter.Kind,
				p.filter.Deleted,
				p.filter.Completed,
			),
		)
		pairs = append(pairs, "{{filter.alterationID}}", fns(p.filter.AlterationID))
		pairs = append(pairs, "{{filter.batchID}}", fns(p.filter.BatchID))
		pairs = append(pairs, "{{filter.kind}}", fns(p.filter.Kind))
		pairs = append(pairs, "{{filter.deleted}}", fns(p.filter.Deleted))
		pairs = append(pairs, "{{filter.completed}}", fns(p.filter.Completed))
	}
	return strings.NewReplacer(pairs...).Replace(in)
}

// *********************************************************************************************************************
// *********************************************************************************************************************
// Action methods

// String returns loggable description as string
//
// This function is auto-generated.
func (a *dalSchemaAlterationAction) String() string {
	var props = &dalSchemaAlterationActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *dalSchemaAlterationAction) ToAction() *actionlog.Action {
	resource := e.resource
	var resourceProjectID uint64
	var resourceRevisionID uint64
	if e.props != nil && e.props.dalSchemaAlteration != nil {
		if r, ok := any(e.props.dalSchemaAlteration).(actionlog.RbacResourcer); ok {
			resource = r.RbacResource()
		}

		// Attribute the event to the project owning the affected resource. This is
		// independent of the request scope, so the log stays filterable per project
		// on routes that carry no project.
		if r, ok := any(e.props.dalSchemaAlteration).(actionlog.ProjectResourcer); ok {
			resourceProjectID = r.ProjectRef()
		}

		// Attribute the event to the revision owning (or assigned to) the affected
		// resource. Work items (RevisionResourcer) file against the chain root and
		// carry their own, independent revision assignment. Everything else already
		// denormalises the revision onto ProjectRef() -- every projects row is its
		// own revision, so whichever revision project row a resource lives under
		// already is one.
		if r, ok := any(e.props.dalSchemaAlteration).(actionlog.RevisionResourcer); ok {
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

// DalSchemaAlterationActionSearch returns "system:dal-schema-alteration.search" action
//
// This function is auto-generated.
func DalSchemaAlterationActionSearch(props ...*dalSchemaAlterationActionProps) *dalSchemaAlterationAction {
	a := &dalSchemaAlterationAction{
		timestamp: time.Now(),
		resource:  "system:dal-schema-alteration",
		action:    "search",
		log:       "searched for matching dalSchemaAlterations",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// DalSchemaAlterationActionApply returns "system:dal-schema-alteration.apply" action
//
// This function is auto-generated.
func DalSchemaAlterationActionApply(props ...*dalSchemaAlterationActionProps) *dalSchemaAlterationAction {
	a := &dalSchemaAlterationAction{
		timestamp: time.Now(),
		resource:  "system:dal-schema-alteration",
		action:    "apply",
		log:       "applied {{dalSchemaAlteration}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// DalSchemaAlterationActionDismiss returns "system:dal-schema-alteration.dismiss" action
//
// This function is auto-generated.
func DalSchemaAlterationActionDismiss(props ...*dalSchemaAlterationActionProps) *dalSchemaAlterationAction {
	a := &dalSchemaAlterationAction{
		timestamp: time.Now(),
		resource:  "system:dal-schema-alteration",
		action:    "dismiss",
		log:       "dismissed {{dalSchemaAlteration}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// DalSchemaAlterationActionLookup returns "system:dal-schema-alteration.lookup" action
//
// This function is auto-generated.
func DalSchemaAlterationActionLookup(props ...*dalSchemaAlterationActionProps) *dalSchemaAlterationAction {
	a := &dalSchemaAlterationAction{
		timestamp: time.Now(),
		resource:  "system:dal-schema-alteration",
		action:    "lookup",
		log:       "looked-up for a {{dalSchemaAlteration}}",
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

// DalSchemaAlterationErrGeneric returns "system:dal-schema-alteration.generic" as *errors.Error
//
// This function is auto-generated.
func DalSchemaAlterationErrGeneric(mm ...*dalSchemaAlterationActionProps) *errors.Error {
	var p = &dalSchemaAlterationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "system:dal-schema-alteration"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(dalSchemaAlterationLogMetaKey{}, "{{err}}"),
		errors.Meta(dalSchemaAlterationPropsMetaKey{}, p),
		errors.Meta(dalSchemaAlterationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "dal-schema-alteration.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// DalSchemaAlterationErrNotFound returns "system:dal-schema-alteration.notFound" as *errors.Error
//
// This function is auto-generated.
func DalSchemaAlterationErrNotFound(mm ...*dalSchemaAlterationActionProps) *errors.Error {
	var p = &dalSchemaAlterationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("dalSchemaAlteration not found", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "system:dal-schema-alteration"),

		errors.Meta(dalSchemaAlterationPropsMetaKey{}, p),
		errors.Meta(dalSchemaAlterationSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "dal-schema-alteration.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// DalSchemaAlterationErrInvalidID returns "system:dal-schema-alteration.invalidID" as *errors.Error
//
// This function is auto-generated.
func DalSchemaAlterationErrInvalidID(mm ...*dalSchemaAlterationActionProps) *errors.Error {
	var p = &dalSchemaAlterationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid ID", nil),

		errors.Meta("type", "invalidID"),
		errors.Meta("resource", "system:dal-schema-alteration"),

		errors.Meta(dalSchemaAlterationPropsMetaKey{}, p),
		errors.Meta(dalSchemaAlterationSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "dal-schema-alteration.errors.invalidID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// DalSchemaAlterationErrNotAllowedToManage returns "system:dal-schema-alteration.notAllowedToManage" as *errors.Error
//
// This function is auto-generated.
func DalSchemaAlterationErrNotAllowedToManage(mm ...*dalSchemaAlterationActionProps) *errors.Error {
	var p = &dalSchemaAlterationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to manage DAL schema alterations", nil),

		errors.Meta("type", "notAllowedToManage"),
		errors.Meta("resource", "system:dal-schema-alteration"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(dalSchemaAlterationLogMetaKey{}, "failed to manage DAL schema alterations; insufficient permissions"),
		errors.Meta(dalSchemaAlterationPropsMetaKey{}, p),
		errors.Meta(dalSchemaAlterationSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "dal-schema-alteration.errors.notAllowedToManage"),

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
func (svc dalSchemaAlteration) recordAction(ctx context.Context, props *dalSchemaAlterationActionProps, actionFn func(...*dalSchemaAlterationActionProps) *dalSchemaAlterationAction, err error, diff ...any) error {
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
	a.Severity = actionlog.Warning
	// the action's own message describes it succeeding
	a.Description = "failed: " + a.Description

	switch c := err.(type) {
	case *errors.Error:
		m := c.Meta()

		a.Error = err.Error()
		if s, ok := m[dalSchemaAlterationSeverityMetaKey{}].(actionlog.Severity); ok {
			a.Severity = s
		}
		if log := m.AsString(dalSchemaAlterationLogMetaKey{}); log != "" {
			a.Description = props.Format(log, err)
		}

		if p, has := m[dalSchemaAlterationPropsMetaKey{}]; has {
			a.Meta = p.(*dalSchemaAlterationActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
