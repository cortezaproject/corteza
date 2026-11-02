package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// system/service/dal_sensitivity_level_actions.yaml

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
	dalSensitivityLevelActionProps struct {
		sensitivityLevel *types.DalSensitivityLevel
		new              *types.DalSensitivityLevel
		update           *types.DalSensitivityLevel
		search           *types.DalSensitivityLevelFilter
		diff             []*revisions.Change
		old              json.RawMessage
		before           any

		// the ID reserved by begin, and when it was
		actionID uint64
		beganAt  time.Time
	}

	dalSensitivityLevelAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *dalSensitivityLevelActionProps
	}

	dalSensitivityLevelLogMetaKey      struct{}
	dalSensitivityLevelPropsMetaKey    struct{}
	dalSensitivityLevelSeverityMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setSensitivityLevel updates dalSensitivityLevelActionProps's sensitivityLevel
//
// This function is auto-generated.
func (p *dalSensitivityLevelActionProps) setSensitivityLevel(sensitivityLevel *types.DalSensitivityLevel) *dalSensitivityLevelActionProps {
	p.sensitivityLevel = sensitivityLevel
	return p
}

// setNew updates dalSensitivityLevelActionProps's new
//
// This function is auto-generated.
func (p *dalSensitivityLevelActionProps) setNew(new *types.DalSensitivityLevel) *dalSensitivityLevelActionProps {
	p.new = new
	return p
}

// setUpdate updates dalSensitivityLevelActionProps's update
//
// This function is auto-generated.
func (p *dalSensitivityLevelActionProps) setUpdate(update *types.DalSensitivityLevel) *dalSensitivityLevelActionProps {
	p.update = update
	return p
}

// setSearch updates dalSensitivityLevelActionProps's search
//
// This function is auto-generated.
func (p *dalSensitivityLevelActionProps) setSearch(search *types.DalSensitivityLevelFilter) *dalSensitivityLevelActionProps {
	p.search = search
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *dalSensitivityLevelActionProps) setDiff(diff []*revisions.Change) *dalSensitivityLevelActionProps {
	p.diff = diff
	return p
}

// begin reserves the ID of the action these props describe, before what it
// causes runs: the returned context runs that, with the action as its parent.
// The action is logged at the time it began, ahead of what it caused.
//
// This function is auto-generated.
func (p *dalSensitivityLevelActionProps) begin(ctx context.Context) context.Context {
	ctx, p.actionID = actionlog.Begin(ctx)
	p.beganAt = time.Now()
	return ctx
}

// setOld stores the JSON snapshot of the resource before the update, in the
// shape the action log diffs it.
//
// This function is auto-generated.
func (p *dalSensitivityLevelActionProps) setOld(v any) *dalSensitivityLevelActionProps {
	p.old, _ = json.Marshal(actionlog.LoggedState(v))
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *dalSensitivityLevelActionProps) setBefore(v any) *dalSensitivityLevelActionProps {
	p.before = v
	return p
}

// Serialize converts dalSensitivityLevelActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p dalSensitivityLevelActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.sensitivityLevel != nil {
		m.Set("sensitivityLevel.handle", p.sensitivityLevel.Handle, true)
		m.Set("sensitivityLevel.ID", p.sensitivityLevel.ID, true)
	}
	if p.new != nil {
		m.Set("new.handle", p.new.Handle, true)
		m.Set("new.ID", p.new.ID, true)
	}
	if p.update != nil {
		m.Set("update.handle", p.update.Handle, true)
		m.Set("update.ID", p.update.ID, true)
	}
	if p.search != nil {
	}

	return m
}

// tr translates string and replaces meta value placeholder with values
//
// This function is auto-generated.
func (p dalSensitivityLevelActionProps) Format(in string, err error) string {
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

	if p.sensitivityLevel == nil {
		pairs = append(pairs, "{{sensitivityLevel}}", "sensitivity level")
	} else {
		// replacement for "{{sensitivityLevel}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{sensitivityLevel}}",
			actionlog.Subject(
				"sensitivity level",
				p.sensitivityLevel.ID,
				p.sensitivityLevel.Handle,
			),
		)
		pairs = append(pairs, "{{sensitivityLevel.handle}}", fns(p.sensitivityLevel.Handle))
		pairs = append(pairs, "{{sensitivityLevel.ID}}", fns(p.sensitivityLevel.ID))
	}

	if p.new == nil {
		pairs = append(pairs, "{{new}}", "new")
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
		pairs = append(pairs, "{{update}}", "update")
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

	if p.search == nil {
		pairs = append(pairs, "{{search}}", "search")
	} else {
		// replacement for "{{search}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{search}}",
			actionlog.Subject(
				"search",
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
func (a *dalSensitivityLevelAction) String() string {
	var props = &dalSensitivityLevelActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *dalSensitivityLevelAction) ToAction() *actionlog.Action {
	resource := e.resource
	var resourceProjectID uint64
	var resourceRevisionID uint64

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

// DalSensitivityLevelActionSearch returns "system:dal-sensitivity-level.search" action
//
// This function is auto-generated.
func DalSensitivityLevelActionSearch(props ...*dalSensitivityLevelActionProps) *dalSensitivityLevelAction {
	a := &dalSensitivityLevelAction{
		timestamp: time.Now(),
		resource:  "system:dal-sensitivity-level",
		action:    "search",
		log:       "searched for sensitivityLevel",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// DalSensitivityLevelActionLookup returns "system:dal-sensitivity-level.lookup" action
//
// This function is auto-generated.
func DalSensitivityLevelActionLookup(props ...*dalSensitivityLevelActionProps) *dalSensitivityLevelAction {
	a := &dalSensitivityLevelAction{
		timestamp: time.Now(),
		resource:  "system:dal-sensitivity-level",
		action:    "lookup",
		log:       "looked-up for a {{sensitivityLevel}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// DalSensitivityLevelActionCreate returns "system:dal-sensitivity-level.create" action
//
// This function is auto-generated.
func DalSensitivityLevelActionCreate(props ...*dalSensitivityLevelActionProps) *dalSensitivityLevelAction {
	a := &dalSensitivityLevelAction{
		timestamp: time.Now(),
		resource:  "system:dal-sensitivity-level",
		action:    "create",
		log:       "created {{sensitivityLevel}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// DalSensitivityLevelActionUpdate returns "system:dal-sensitivity-level.update" action
//
// This function is auto-generated.
func DalSensitivityLevelActionUpdate(props ...*dalSensitivityLevelActionProps) *dalSensitivityLevelAction {
	a := &dalSensitivityLevelAction{
		timestamp: time.Now(),
		resource:  "system:dal-sensitivity-level",
		action:    "update",
		log:       "updated {{sensitivityLevel}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// DalSensitivityLevelActionDelete returns "system:dal-sensitivity-level.delete" action
//
// This function is auto-generated.
func DalSensitivityLevelActionDelete(props ...*dalSensitivityLevelActionProps) *dalSensitivityLevelAction {
	a := &dalSensitivityLevelAction{
		timestamp: time.Now(),
		resource:  "system:dal-sensitivity-level",
		action:    "delete",
		log:       "deleted {{sensitivityLevel}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// DalSensitivityLevelActionUndelete returns "system:dal-sensitivity-level.undelete" action
//
// This function is auto-generated.
func DalSensitivityLevelActionUndelete(props ...*dalSensitivityLevelActionProps) *dalSensitivityLevelAction {
	a := &dalSensitivityLevelAction{
		timestamp: time.Now(),
		resource:  "system:dal-sensitivity-level",
		action:    "undelete",
		log:       "undeleted {{sensitivityLevel}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// DalSensitivityLevelActionReloadSensitivityLevels returns "system:dal-sensitivity-level.reloadSensitivityLevels" action
//
// This function is auto-generated.
func DalSensitivityLevelActionReloadSensitivityLevels(props ...*dalSensitivityLevelActionProps) *dalSensitivityLevelAction {
	a := &dalSensitivityLevelAction{
		timestamp: time.Now(),
		resource:  "system:dal-sensitivity-level",
		action:    "reloadSensitivityLevels",
		log:       "reloaded DAL sensitivity levels",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// *********************************************************************************************************************
// *********************************************************************************************************************
// Error constructors

// DalSensitivityLevelErrGeneric returns "system:dal-sensitivity-level.generic" as *errors.Error
//
// This function is auto-generated.
func DalSensitivityLevelErrGeneric(mm ...*dalSensitivityLevelActionProps) *errors.Error {
	var p = &dalSensitivityLevelActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "system:dal-sensitivity-level"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(dalSensitivityLevelLogMetaKey{}, "{{err}}"),
		errors.Meta(dalSensitivityLevelPropsMetaKey{}, p),
		errors.Meta(dalSensitivityLevelSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "dal-sensitivity-level.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// DalSensitivityLevelErrNotFound returns "system:dal-sensitivity-level.notFound" as *errors.Error
//
// This function is auto-generated.
func DalSensitivityLevelErrNotFound(mm ...*dalSensitivityLevelActionProps) *errors.Error {
	var p = &dalSensitivityLevelActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("sensitivityLevel not found", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "system:dal-sensitivity-level"),

		errors.Meta(dalSensitivityLevelPropsMetaKey{}, p),
		errors.Meta(dalSensitivityLevelSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "dal-sensitivity-level.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// DalSensitivityLevelErrInvalidID returns "system:dal-sensitivity-level.invalidID" as *errors.Error
//
// This function is auto-generated.
func DalSensitivityLevelErrInvalidID(mm ...*dalSensitivityLevelActionProps) *errors.Error {
	var p = &dalSensitivityLevelActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid ID", nil),

		errors.Meta("type", "invalidID"),
		errors.Meta("resource", "system:dal-sensitivity-level"),

		errors.Meta(dalSensitivityLevelPropsMetaKey{}, p),
		errors.Meta(dalSensitivityLevelSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "dal-sensitivity-level.errors.invalidID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// DalSensitivityLevelErrMissingName returns "system:dal-sensitivity-level.missingName" as *errors.Error
//
// This function is auto-generated.
func DalSensitivityLevelErrMissingName(mm ...*dalSensitivityLevelActionProps) *errors.Error {
	var p = &dalSensitivityLevelActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("missing name", nil),

		errors.Meta("type", "missingName"),
		errors.Meta("resource", "system:dal-sensitivity-level"),

		errors.Meta(dalSensitivityLevelPropsMetaKey{}, p),
		errors.Meta(dalSensitivityLevelSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "dal-sensitivity-level.errors.missingName"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// DalSensitivityLevelErrInvalidEndpoint returns "system:dal-sensitivity-level.invalidEndpoint" as *errors.Error
//
// This function is auto-generated.
func DalSensitivityLevelErrInvalidEndpoint(mm ...*dalSensitivityLevelActionProps) *errors.Error {
	var p = &dalSensitivityLevelActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid DSN", nil),

		errors.Meta("type", "invalidEndpoint"),
		errors.Meta("resource", "system:dal-sensitivity-level"),

		errors.Meta(dalSensitivityLevelPropsMetaKey{}, p),
		errors.Meta(dalSensitivityLevelSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "dal-sensitivity-level.errors.invalidEndpoint"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// DalSensitivityLevelErrStaleData returns "system:dal-sensitivity-level.staleData" as *errors.Error
//
// This function is auto-generated.
func DalSensitivityLevelErrStaleData(mm ...*dalSensitivityLevelActionProps) *errors.Error {
	var p = &dalSensitivityLevelActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("sensitivity level was modified by someone else or by a workflow after you've opened it. Please refresh to see the latest updated version", nil),

		errors.Meta("type", "staleData"),
		errors.Meta("resource", "system:dal-sensitivity-level"),

		errors.Meta(dalSensitivityLevelPropsMetaKey{}, p),
		errors.Meta(dalSensitivityLevelSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "dal-sensitivity-level.errors.staleData"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// DalSensitivityLevelErrExistsEndpoint returns "system:dal-sensitivity-level.existsEndpoint" as *errors.Error
//
// This function is auto-generated.
func DalSensitivityLevelErrExistsEndpoint(mm ...*dalSensitivityLevelActionProps) *errors.Error {
	var p = &dalSensitivityLevelActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("sensitivityLevel with this DSN already exists", nil),

		errors.Meta("type", "existsEndpoint"),
		errors.Meta("resource", "system:dal-sensitivity-level"),

		errors.Meta(dalSensitivityLevelPropsMetaKey{}, p),
		errors.Meta(dalSensitivityLevelSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "dal-sensitivity-level.errors.existsEndpoint"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// DalSensitivityLevelErrAlreadyExists returns "system:dal-sensitivity-level.alreadyExists" as *errors.Error
//
// This function is auto-generated.
func DalSensitivityLevelErrAlreadyExists(mm ...*dalSensitivityLevelActionProps) *errors.Error {
	var p = &dalSensitivityLevelActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("sensitivityLevel by that DSN already exists", nil),

		errors.Meta("type", "alreadyExists"),
		errors.Meta("resource", "system:dal-sensitivity-level"),

		errors.Meta(dalSensitivityLevelPropsMetaKey{}, p),
		errors.Meta(dalSensitivityLevelSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "dal-sensitivity-level.errors.alreadyExists"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// DalSensitivityLevelErrDeleteInUse returns "system:dal-sensitivity-level.deleteInUse" as *errors.Error
//
// This function is auto-generated.
func DalSensitivityLevelErrDeleteInUse(mm ...*dalSensitivityLevelActionProps) *errors.Error {
	var p = &dalSensitivityLevelActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to delete sensitivity level {{sensitivityLevel}} because it is in use by other resources", nil),

		errors.Meta("type", "deleteInUse"),
		errors.Meta("resource", "system:dal-sensitivity-level"),

		errors.Meta(dalSensitivityLevelPropsMetaKey{}, p),
		errors.Meta(dalSensitivityLevelSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "dal-sensitivity-level.errors.deleteInUse"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// DalSensitivityLevelErrNotAllowedToManage returns "system:dal-sensitivity-level.notAllowedToManage" as *errors.Error
//
// This function is auto-generated.
func DalSensitivityLevelErrNotAllowedToManage(mm ...*dalSensitivityLevelActionProps) *errors.Error {
	var p = &dalSensitivityLevelActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to Manage a sensitivityLevel", nil),

		errors.Meta("type", "notAllowedToManage"),
		errors.Meta("resource", "system:dal-sensitivity-level"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(dalSensitivityLevelLogMetaKey{}, "failed to Manage a sensitivityLevel; insufficient permissions"),
		errors.Meta(dalSensitivityLevelPropsMetaKey{}, p),
		errors.Meta(dalSensitivityLevelSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "dal-sensitivity-level.errors.notAllowedToManage"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// DalSensitivityLevelErrInvalidHandle returns "system:dal-sensitivity-level.invalidHandle" as *errors.Error
//
// This function is auto-generated.
func DalSensitivityLevelErrInvalidHandle(mm ...*dalSensitivityLevelActionProps) *errors.Error {
	var p = &dalSensitivityLevelActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid handle", nil),

		errors.Meta("type", "invalidHandle"),
		errors.Meta("resource", "system:dal-sensitivity-level"),

		errors.Meta(dalSensitivityLevelPropsMetaKey{}, p),
		errors.Meta(dalSensitivityLevelSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "dal-sensitivity-level.errors.invalidHandle"),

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
func (svc dalSensitivityLevel) recordAction(ctx context.Context, props *dalSensitivityLevelActionProps, actionFn func(...*dalSensitivityLevelActionProps) *dalSensitivityLevelAction, err error, diff ...any) error {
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
		if s, ok := m[dalSensitivityLevelSeverityMetaKey{}].(actionlog.Severity); ok {
			a.Severity = s
		}
		if log := m.AsString(dalSensitivityLevelLogMetaKey{}); log != "" {
			a.Description = props.Format(log, err)
		}

		if p, has := m[dalSensitivityLevelPropsMetaKey{}]; has {
			a.Meta = p.(*dalSensitivityLevelActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
