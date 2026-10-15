package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// system/service/project_field_classification_actions.yaml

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
	projectFieldClassificationActionProps struct {
		projectFieldClassification *types.ProjectFieldClassification
		new                        *types.ProjectFieldClassification
		update                     *types.ProjectFieldClassification
		search                     *types.ProjectFieldClassificationFilter
		diff                       []*revisions.Change
		old                        json.RawMessage
		before                     any
	}

	projectFieldClassificationAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *projectFieldClassificationActionProps
	}

	projectFieldClassificationLogMetaKey   struct{}
	projectFieldClassificationPropsMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setProjectFieldClassification updates projectFieldClassificationActionProps's projectFieldClassification
//
// This function is auto-generated.
func (p *projectFieldClassificationActionProps) setProjectFieldClassification(projectFieldClassification *types.ProjectFieldClassification) *projectFieldClassificationActionProps {
	p.projectFieldClassification = projectFieldClassification
	return p
}

// setNew updates projectFieldClassificationActionProps's new
//
// This function is auto-generated.
func (p *projectFieldClassificationActionProps) setNew(new *types.ProjectFieldClassification) *projectFieldClassificationActionProps {
	p.new = new
	return p
}

// setUpdate updates projectFieldClassificationActionProps's update
//
// This function is auto-generated.
func (p *projectFieldClassificationActionProps) setUpdate(update *types.ProjectFieldClassification) *projectFieldClassificationActionProps {
	p.update = update
	return p
}

// setSearch updates projectFieldClassificationActionProps's search
//
// This function is auto-generated.
func (p *projectFieldClassificationActionProps) setSearch(search *types.ProjectFieldClassificationFilter) *projectFieldClassificationActionProps {
	p.search = search
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *projectFieldClassificationActionProps) setDiff(diff []*revisions.Change) *projectFieldClassificationActionProps {
	p.diff = diff
	return p
}

// setOld stores the full JSON snapshot of the resource before the update.
//
// This function is auto-generated.
func (p *projectFieldClassificationActionProps) setOld(v any) *projectFieldClassificationActionProps {
	p.old, _ = json.Marshal(v)
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *projectFieldClassificationActionProps) setBefore(v any) *projectFieldClassificationActionProps {
	p.before = v
	return p
}

// Serialize converts projectFieldClassificationActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p projectFieldClassificationActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.projectFieldClassification != nil {
		m.Set("projectFieldClassification.fieldName", p.projectFieldClassification.FieldName, true)
		m.Set("projectFieldClassification.ID", p.projectFieldClassification.ID, true)
	}
	if p.new != nil {
		m.Set("new.fieldName", p.new.FieldName, true)
		m.Set("new.ID", p.new.ID, true)
	}
	if p.update != nil {
		m.Set("update.fieldName", p.update.FieldName, true)
		m.Set("update.ID", p.update.ID, true)
	}
	if p.search != nil {
	}

	return m
}

// tr translates string and replaces meta value placeholder with values
//
// This function is auto-generated.
func (p projectFieldClassificationActionProps) Format(in string, err error) string {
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

	if p.projectFieldClassification != nil {
		// replacement for "{{projectFieldClassification}}" (in order how fields are defined)
		pairs = append(
			pairs,
			"{{projectFieldClassification}}",
			fns(
				p.projectFieldClassification.FieldName,
				p.projectFieldClassification.ID,
			),
		)
		pairs = append(pairs, "{{projectFieldClassification.fieldName}}", fns(p.projectFieldClassification.FieldName))
		pairs = append(pairs, "{{projectFieldClassification.ID}}", fns(p.projectFieldClassification.ID))
	}

	if p.new != nil {
		// replacement for "{{new}}" (in order how fields are defined)
		pairs = append(
			pairs,
			"{{new}}",
			fns(
				p.new.FieldName,
				p.new.ID,
			),
		)
		pairs = append(pairs, "{{new.fieldName}}", fns(p.new.FieldName))
		pairs = append(pairs, "{{new.ID}}", fns(p.new.ID))
	}

	if p.update != nil {
		// replacement for "{{update}}" (in order how fields are defined)
		pairs = append(
			pairs,
			"{{update}}",
			fns(
				p.update.FieldName,
				p.update.ID,
			),
		)
		pairs = append(pairs, "{{update.fieldName}}", fns(p.update.FieldName))
		pairs = append(pairs, "{{update.ID}}", fns(p.update.ID))
	}

	if p.search != nil {
		// replacement for "{{search}}" (in order how fields are defined)
		pairs = append(
			pairs,
			"{{search}}",
			fns(),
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
func (a *projectFieldClassificationAction) String() string {
	var props = &projectFieldClassificationActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *projectFieldClassificationAction) ToAction() *actionlog.Action {
	resource := e.resource
	var resourceProjectID uint64
	var resourceRevisionID uint64
	if e.props != nil && e.props.projectFieldClassification != nil {
		if r, ok := any(e.props.projectFieldClassification).(actionlog.RbacResourcer); ok {
			resource = r.RbacResource()
		}

		// Attribute the event to the project owning the affected resource. This is
		// independent of the request scope, so the log stays filterable per project
		// on routes that carry no project.
		if r, ok := any(e.props.projectFieldClassification).(actionlog.ProjectResourcer); ok {
			resourceProjectID = r.ProjectRef()
		}

		// Attribute the event to the revision owning (or assigned to) the affected
		// resource. Work items (RevisionResourcer) file against the chain root and
		// carry their own, independent revision assignment. Everything else already
		// denormalises the revision onto ProjectRef() -- every projects row is its
		// own revision, so whichever revision project row a resource lives under
		// already is one.
		if r, ok := any(e.props.projectFieldClassification).(actionlog.RevisionResourcer); ok {
			resourceRevisionID = r.RevisionRef()
		} else {
			resourceRevisionID = resourceProjectID
		}
	}
	return &actionlog.Action{
		Resource:           resource,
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

// ProjectFieldClassificationActionSearch returns "system:project-field-classification.search" action
//
// This function is auto-generated.
func ProjectFieldClassificationActionSearch(props ...*projectFieldClassificationActionProps) *projectFieldClassificationAction {
	a := &projectFieldClassificationAction{
		timestamp: time.Now(),
		resource:  "system:project-field-classification",
		action:    "search",
		log:       "searched for field classifications",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectFieldClassificationActionLookup returns "system:project-field-classification.lookup" action
//
// This function is auto-generated.
func ProjectFieldClassificationActionLookup(props ...*projectFieldClassificationActionProps) *projectFieldClassificationAction {
	a := &projectFieldClassificationAction{
		timestamp: time.Now(),
		resource:  "system:project-field-classification",
		action:    "lookup",
		log:       "looked-up for a {{projectFieldClassification}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectFieldClassificationActionCreate returns "system:project-field-classification.create" action
//
// This function is auto-generated.
func ProjectFieldClassificationActionCreate(props ...*projectFieldClassificationActionProps) *projectFieldClassificationAction {
	a := &projectFieldClassificationAction{
		timestamp: time.Now(),
		resource:  "system:project-field-classification",
		action:    "create",
		log:       "created {{projectFieldClassification}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectFieldClassificationActionUpdate returns "system:project-field-classification.update" action
//
// This function is auto-generated.
func ProjectFieldClassificationActionUpdate(props ...*projectFieldClassificationActionProps) *projectFieldClassificationAction {
	a := &projectFieldClassificationAction{
		timestamp: time.Now(),
		resource:  "system:project-field-classification",
		action:    "update",
		log:       "updated {{projectFieldClassification}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectFieldClassificationActionDelete returns "system:project-field-classification.delete" action
//
// This function is auto-generated.
func ProjectFieldClassificationActionDelete(props ...*projectFieldClassificationActionProps) *projectFieldClassificationAction {
	a := &projectFieldClassificationAction{
		timestamp: time.Now(),
		resource:  "system:project-field-classification",
		action:    "delete",
		log:       "deleted {{projectFieldClassification}}",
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

// ProjectFieldClassificationErrGeneric returns "system:project-field-classification.generic" as *errors.Error
//
// This function is auto-generated.
func ProjectFieldClassificationErrGeneric(mm ...*projectFieldClassificationActionProps) *errors.Error {
	var p = &projectFieldClassificationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "system:project-field-classification"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectFieldClassificationLogMetaKey{}, "{err}"),
		errors.Meta(projectFieldClassificationPropsMetaKey{}, p),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-field-classification.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectFieldClassificationErrNotFound returns "system:project-field-classification.notFound" as *errors.Error
//
// This function is auto-generated.
func ProjectFieldClassificationErrNotFound(mm ...*projectFieldClassificationActionProps) *errors.Error {
	var p = &projectFieldClassificationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("field classification not found", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "system:project-field-classification"),

		errors.Meta(projectFieldClassificationPropsMetaKey{}, p),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-field-classification.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectFieldClassificationErrInvalidID returns "system:project-field-classification.invalidID" as *errors.Error
//
// This function is auto-generated.
func ProjectFieldClassificationErrInvalidID(mm ...*projectFieldClassificationActionProps) *errors.Error {
	var p = &projectFieldClassificationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid ID", nil),

		errors.Meta("type", "invalidID"),
		errors.Meta("resource", "system:project-field-classification"),

		errors.Meta(projectFieldClassificationPropsMetaKey{}, p),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-field-classification.errors.invalidID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectFieldClassificationErrMissingProject returns "system:project-field-classification.missingProject" as *errors.Error
//
// This function is auto-generated.
func ProjectFieldClassificationErrMissingProject(mm ...*projectFieldClassificationActionProps) *errors.Error {
	var p = &projectFieldClassificationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("project is required", nil),

		errors.Meta("type", "missingProject"),
		errors.Meta("resource", "system:project-field-classification"),

		errors.Meta(projectFieldClassificationPropsMetaKey{}, p),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-field-classification.errors.missingProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectFieldClassificationErrInvalidLevel returns "system:project-field-classification.invalidLevel" as *errors.Error
//
// This function is auto-generated.
func ProjectFieldClassificationErrInvalidLevel(mm ...*projectFieldClassificationActionProps) *errors.Error {
	var p = &projectFieldClassificationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("level must be public, internal, confidential or restricted", nil),

		errors.Meta("type", "invalidLevel"),
		errors.Meta("resource", "system:project-field-classification"),

		errors.Meta(projectFieldClassificationPropsMetaKey{}, p),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-field-classification.errors.invalidLevel"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectFieldClassificationErrFieldNotInProject returns "system:project-field-classification.fieldNotInProject" as *errors.Error
//
// This function is auto-generated.
func ProjectFieldClassificationErrFieldNotInProject(mm ...*projectFieldClassificationActionProps) *errors.Error {
	var p = &projectFieldClassificationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the field must be one of this project's own modules' fields", nil),

		errors.Meta("type", "fieldNotInProject"),
		errors.Meta("resource", "system:project-field-classification"),

		errors.Meta(projectFieldClassificationPropsMetaKey{}, p),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-field-classification.errors.fieldNotInProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectFieldClassificationErrAlreadyClassified returns "system:project-field-classification.alreadyClassified" as *errors.Error
//
// This function is auto-generated.
func ProjectFieldClassificationErrAlreadyClassified(mm ...*projectFieldClassificationActionProps) *errors.Error {
	var p = &projectFieldClassificationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("this field is already classified; change its level instead", nil),

		errors.Meta("type", "alreadyClassified"),
		errors.Meta("resource", "system:project-field-classification"),

		errors.Meta(projectFieldClassificationPropsMetaKey{}, p),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-field-classification.errors.alreadyClassified"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectFieldClassificationErrStaleData returns "system:project-field-classification.staleData" as *errors.Error
//
// This function is auto-generated.
func ProjectFieldClassificationErrStaleData(mm ...*projectFieldClassificationActionProps) *errors.Error {
	var p = &projectFieldClassificationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("field classification was modified by someone else after you've opened it. Please refresh to see the latest updated version", nil),

		errors.Meta("type", "staleData"),
		errors.Meta("resource", "system:project-field-classification"),

		errors.Meta(projectFieldClassificationPropsMetaKey{}, p),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-field-classification.errors.staleData"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectFieldClassificationErrNotAllowedToCreate returns "system:project-field-classification.notAllowedToCreate" as *errors.Error
//
// This function is auto-generated.
func ProjectFieldClassificationErrNotAllowedToCreate(mm ...*projectFieldClassificationActionProps) *errors.Error {
	var p = &projectFieldClassificationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to create a field classification", nil),

		errors.Meta("type", "notAllowedToCreate"),
		errors.Meta("resource", "system:project-field-classification"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectFieldClassificationLogMetaKey{}, "failed to create a field classification; insufficient permissions"),
		errors.Meta(projectFieldClassificationPropsMetaKey{}, p),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-field-classification.errors.notAllowedToCreate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectFieldClassificationErrNotAllowedToRead returns "system:project-field-classification.notAllowedToRead" as *errors.Error
//
// This function is auto-generated.
func ProjectFieldClassificationErrNotAllowedToRead(mm ...*projectFieldClassificationActionProps) *errors.Error {
	var p = &projectFieldClassificationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to read this field classification", nil),

		errors.Meta("type", "notAllowedToRead"),
		errors.Meta("resource", "system:project-field-classification"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectFieldClassificationLogMetaKey{}, "failed to read {{projectFieldClassification.fieldName}}; insufficient permissions"),
		errors.Meta(projectFieldClassificationPropsMetaKey{}, p),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-field-classification.errors.notAllowedToRead"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectFieldClassificationErrNotAllowedToSearch returns "system:project-field-classification.notAllowedToSearch" as *errors.Error
//
// This function is auto-generated.
func ProjectFieldClassificationErrNotAllowedToSearch(mm ...*projectFieldClassificationActionProps) *errors.Error {
	var p = &projectFieldClassificationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to search or list field classifications", nil),

		errors.Meta("type", "notAllowedToSearch"),
		errors.Meta("resource", "system:project-field-classification"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectFieldClassificationLogMetaKey{}, "failed to search or list field classifications; insufficient permissions"),
		errors.Meta(projectFieldClassificationPropsMetaKey{}, p),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-field-classification.errors.notAllowedToSearch"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectFieldClassificationErrNotAllowedToUpdate returns "system:project-field-classification.notAllowedToUpdate" as *errors.Error
//
// This function is auto-generated.
func ProjectFieldClassificationErrNotAllowedToUpdate(mm ...*projectFieldClassificationActionProps) *errors.Error {
	var p = &projectFieldClassificationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to update this field classification", nil),

		errors.Meta("type", "notAllowedToUpdate"),
		errors.Meta("resource", "system:project-field-classification"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectFieldClassificationLogMetaKey{}, "failed to update {{projectFieldClassification.fieldName}}; insufficient permissions"),
		errors.Meta(projectFieldClassificationPropsMetaKey{}, p),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-field-classification.errors.notAllowedToUpdate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectFieldClassificationErrNotAllowedToDelete returns "system:project-field-classification.notAllowedToDelete" as *errors.Error
//
// This function is auto-generated.
func ProjectFieldClassificationErrNotAllowedToDelete(mm ...*projectFieldClassificationActionProps) *errors.Error {
	var p = &projectFieldClassificationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to delete this field classification", nil),

		errors.Meta("type", "notAllowedToDelete"),
		errors.Meta("resource", "system:project-field-classification"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectFieldClassificationLogMetaKey{}, "failed to delete {{projectFieldClassification.fieldName}}; insufficient permissions"),
		errors.Meta(projectFieldClassificationPropsMetaKey{}, p),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-field-classification.errors.notAllowedToDelete"),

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
func (svc projectFieldClassification) recordAction(ctx context.Context, props *projectFieldClassificationActionProps, actionFn func(...*projectFieldClassificationActionProps) *projectFieldClassificationAction, err error, diff ...any) error {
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

	switch c := err.(type) {
	case *errors.Error:
		m := c.Meta()

		a.Error = err.Error()
		a.Severity = actionlog.Severity(m.AsInt("severity"))
		a.Description = props.Format(m.AsString(projectFieldClassificationLogMetaKey{}), err)

		if p, has := m[projectFieldClassificationPropsMetaKey{}]; has {
			a.Meta = p.(*projectFieldClassificationActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
