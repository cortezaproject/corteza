package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// system/service/project_dpia_actions.yaml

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
	projectDpiaActionProps struct {
		projectDpia *types.ProjectDpia
		new         *types.ProjectDpia
		update      *types.ProjectDpia
		search      *types.ProjectDpiaFilter
		diff        []*revisions.Change
		old         json.RawMessage
		before      any

		// the ID reserved by begin, and when it was
		actionID uint64
		beganAt  time.Time
	}

	projectDpiaAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *projectDpiaActionProps
	}

	projectDpiaLogMetaKey      struct{}
	projectDpiaPropsMetaKey    struct{}
	projectDpiaSeverityMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setProjectDpia updates projectDpiaActionProps's projectDpia
//
// This function is auto-generated.
func (p *projectDpiaActionProps) setProjectDpia(projectDpia *types.ProjectDpia) *projectDpiaActionProps {
	p.projectDpia = projectDpia
	return p
}

// setNew updates projectDpiaActionProps's new
//
// This function is auto-generated.
func (p *projectDpiaActionProps) setNew(new *types.ProjectDpia) *projectDpiaActionProps {
	p.new = new
	return p
}

// setUpdate updates projectDpiaActionProps's update
//
// This function is auto-generated.
func (p *projectDpiaActionProps) setUpdate(update *types.ProjectDpia) *projectDpiaActionProps {
	p.update = update
	return p
}

// setSearch updates projectDpiaActionProps's search
//
// This function is auto-generated.
func (p *projectDpiaActionProps) setSearch(search *types.ProjectDpiaFilter) *projectDpiaActionProps {
	p.search = search
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *projectDpiaActionProps) setDiff(diff []*revisions.Change) *projectDpiaActionProps {
	p.diff = diff
	return p
}

// begin reserves the ID of the action these props describe, before what it
// causes runs: the returned context runs that, with the action as its parent.
// The action is logged at the time it began, ahead of what it caused.
//
// This function is auto-generated.
func (p *projectDpiaActionProps) begin(ctx context.Context) context.Context {
	ctx, p.actionID = actionlog.Begin(ctx)
	p.beganAt = time.Now()
	return ctx
}

// setOld stores the JSON snapshot of the resource before the update, in the
// shape the action log diffs it.
//
// This function is auto-generated.
func (p *projectDpiaActionProps) setOld(v any) *projectDpiaActionProps {
	p.old, _ = json.Marshal(actionlog.LoggedState(v))
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *projectDpiaActionProps) setBefore(v any) *projectDpiaActionProps {
	p.before = v
	return p
}

// Serialize converts projectDpiaActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p projectDpiaActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.projectDpia != nil {
		m.Set("projectDpia.name", p.projectDpia.Name, true)
		m.Set("projectDpia.ID", p.projectDpia.ID, true)
	}
	if p.new != nil {
		m.Set("new.name", p.new.Name, true)
		m.Set("new.ID", p.new.ID, true)
	}
	if p.update != nil {
		m.Set("update.name", p.update.Name, true)
		m.Set("update.ID", p.update.ID, true)
	}
	if p.search != nil {
	}

	return m
}

// tr translates string and replaces meta value placeholder with values
//
// This function is auto-generated.
func (p projectDpiaActionProps) Format(in string, err error) string {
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

	if p.projectDpia == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{projectDpia}}", "project dpia")
		pairs = append(pairs, "{{projectDpia.name}}", "project dpia")
		pairs = append(pairs, "{{projectDpia.ID}}", "project dpia")
	} else {
		// replacement for "{{projectDpia}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{projectDpia}}",
			actionlog.Subject(
				"project dpia",
				p.projectDpia.ID,
				p.projectDpia.Name,
			),
		)
		pairs = append(pairs, "{{projectDpia.name}}", fns(p.projectDpia.Name))
		pairs = append(pairs, "{{projectDpia.ID}}", fns(p.projectDpia.ID))
	}

	if p.new == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{new}}", "new")
		pairs = append(pairs, "{{new.name}}", "new")
		pairs = append(pairs, "{{new.ID}}", "new")
	} else {
		// replacement for "{{new}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{new}}",
			actionlog.Subject(
				"new",
				p.new.ID,
				p.new.Name,
			),
		)
		pairs = append(pairs, "{{new.name}}", fns(p.new.Name))
		pairs = append(pairs, "{{new.ID}}", fns(p.new.ID))
	}

	if p.update == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{update}}", "update")
		pairs = append(pairs, "{{update.name}}", "update")
		pairs = append(pairs, "{{update.ID}}", "update")
	} else {
		// replacement for "{{update}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{update}}",
			actionlog.Subject(
				"update",
				p.update.ID,
				p.update.Name,
			),
		)
		pairs = append(pairs, "{{update.name}}", fns(p.update.Name))
		pairs = append(pairs, "{{update.ID}}", fns(p.update.ID))
	}

	if p.search == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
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
func (a *projectDpiaAction) String() string {
	var props = &projectDpiaActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *projectDpiaAction) ToAction() *actionlog.Action {
	resource := e.resource
	var resourceProjectID uint64
	var resourceRevisionID uint64
	if e.props != nil && e.props.projectDpia != nil {
		if r, ok := any(e.props.projectDpia).(actionlog.RbacResourcer); ok {
			resource = r.RbacResource()
		}

		// Attribute the event to the project owning the affected resource. This is
		// independent of the request scope, so the log stays filterable per project
		// on routes that carry no project.
		if r, ok := any(e.props.projectDpia).(actionlog.ProjectResourcer); ok {
			resourceProjectID = r.ProjectRef()
		}

		// Attribute the event to the revision owning (or assigned to) the affected
		// resource. Work items (RevisionResourcer) file against the chain root and
		// carry their own, independent revision assignment. Everything else already
		// denormalises the revision onto ProjectRef() -- every projects row is its
		// own revision, so whichever revision project row a resource lives under
		// already is one.
		if r, ok := any(e.props.projectDpia).(actionlog.RevisionResourcer); ok {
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

// ProjectDpiaActionSearch returns "system:project-dpia.search" action
//
// This function is auto-generated.
func ProjectDpiaActionSearch(props ...*projectDpiaActionProps) *projectDpiaAction {
	a := &projectDpiaAction{
		timestamp: time.Now(),
		resource:  "system:project-dpia",
		action:    "search",
		log:       "searched for DPIA processes",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectDpiaActionLookup returns "system:project-dpia.lookup" action
//
// This function is auto-generated.
func ProjectDpiaActionLookup(props ...*projectDpiaActionProps) *projectDpiaAction {
	a := &projectDpiaAction{
		timestamp: time.Now(),
		resource:  "system:project-dpia",
		action:    "lookup",
		log:       "looked-up for a {{projectDpia}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectDpiaActionCreate returns "system:project-dpia.create" action
//
// This function is auto-generated.
func ProjectDpiaActionCreate(props ...*projectDpiaActionProps) *projectDpiaAction {
	a := &projectDpiaAction{
		timestamp: time.Now(),
		resource:  "system:project-dpia",
		action:    "create",
		log:       "created {{projectDpia}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectDpiaActionUpdate returns "system:project-dpia.update" action
//
// This function is auto-generated.
func ProjectDpiaActionUpdate(props ...*projectDpiaActionProps) *projectDpiaAction {
	a := &projectDpiaAction{
		timestamp: time.Now(),
		resource:  "system:project-dpia",
		action:    "update",
		log:       "updated {{projectDpia}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectDpiaActionDelete returns "system:project-dpia.delete" action
//
// This function is auto-generated.
func ProjectDpiaActionDelete(props ...*projectDpiaActionProps) *projectDpiaAction {
	a := &projectDpiaAction{
		timestamp: time.Now(),
		resource:  "system:project-dpia",
		action:    "delete",
		log:       "deleted {{projectDpia}}",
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

// ProjectDpiaErrGeneric returns "system:project-dpia.generic" as *errors.Error
//
// This function is auto-generated.
func ProjectDpiaErrGeneric(mm ...*projectDpiaActionProps) *errors.Error {
	var p = &projectDpiaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "system:project-dpia"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectDpiaLogMetaKey{}, "{{err}}"),
		errors.Meta(projectDpiaPropsMetaKey{}, p),
		errors.Meta(projectDpiaSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-dpia.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectDpiaErrNotFound returns "system:project-dpia.notFound" as *errors.Error
//
// This function is auto-generated.
func ProjectDpiaErrNotFound(mm ...*projectDpiaActionProps) *errors.Error {
	var p = &projectDpiaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("DPIA process not found", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "system:project-dpia"),

		errors.Meta(projectDpiaPropsMetaKey{}, p),
		errors.Meta(projectDpiaSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-dpia.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectDpiaErrInvalidID returns "system:project-dpia.invalidID" as *errors.Error
//
// This function is auto-generated.
func ProjectDpiaErrInvalidID(mm ...*projectDpiaActionProps) *errors.Error {
	var p = &projectDpiaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid ID", nil),

		errors.Meta("type", "invalidID"),
		errors.Meta("resource", "system:project-dpia"),

		errors.Meta(projectDpiaPropsMetaKey{}, p),
		errors.Meta(projectDpiaSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-dpia.errors.invalidID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectDpiaErrMissingProject returns "system:project-dpia.missingProject" as *errors.Error
//
// This function is auto-generated.
func ProjectDpiaErrMissingProject(mm ...*projectDpiaActionProps) *errors.Error {
	var p = &projectDpiaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("project is required", nil),

		errors.Meta("type", "missingProject"),
		errors.Meta("resource", "system:project-dpia"),

		errors.Meta(projectDpiaPropsMetaKey{}, p),
		errors.Meta(projectDpiaSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-dpia.errors.missingProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectDpiaErrMissingName returns "system:project-dpia.missingName" as *errors.Error
//
// This function is auto-generated.
func ProjectDpiaErrMissingName(mm ...*projectDpiaActionProps) *errors.Error {
	var p = &projectDpiaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("name is required", nil),

		errors.Meta("type", "missingName"),
		errors.Meta("resource", "system:project-dpia"),

		errors.Meta(projectDpiaPropsMetaKey{}, p),
		errors.Meta(projectDpiaSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-dpia.errors.missingName"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectDpiaErrInvalidBasis returns "system:project-dpia.invalidBasis" as *errors.Error
//
// This function is auto-generated.
func ProjectDpiaErrInvalidBasis(mm ...*projectDpiaActionProps) *errors.Error {
	var p = &projectDpiaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("lawful basis must be one of a, b, c, d, e or f", nil),

		errors.Meta("type", "invalidBasis"),
		errors.Meta("resource", "system:project-dpia"),

		errors.Meta(projectDpiaPropsMetaKey{}, p),
		errors.Meta(projectDpiaSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-dpia.errors.invalidBasis"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectDpiaErrInvalidClassification returns "system:project-dpia.invalidClassification" as *errors.Error
//
// This function is auto-generated.
func ProjectDpiaErrInvalidClassification(mm ...*projectDpiaActionProps) *errors.Error {
	var p = &projectDpiaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("screening answer is not one of the question's options", nil),

		errors.Meta("type", "invalidClassification"),
		errors.Meta("resource", "system:project-dpia"),

		errors.Meta(projectDpiaPropsMetaKey{}, p),
		errors.Meta(projectDpiaSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-dpia.errors.invalidClassification"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectDpiaErrInvalidResourceRef returns "system:project-dpia.invalidResourceRef" as *errors.Error
//
// This function is auto-generated.
func ProjectDpiaErrInvalidResourceRef(mm ...*projectDpiaActionProps) *errors.Error {
	var p = &projectDpiaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("resource reference must be <kind>/<id>", nil),

		errors.Meta("type", "invalidResourceRef"),
		errors.Meta("resource", "system:project-dpia"),

		errors.Meta(projectDpiaPropsMetaKey{}, p),
		errors.Meta(projectDpiaSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-dpia.errors.invalidResourceRef"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectDpiaErrStaleData returns "system:project-dpia.staleData" as *errors.Error
//
// This function is auto-generated.
func ProjectDpiaErrStaleData(mm ...*projectDpiaActionProps) *errors.Error {
	var p = &projectDpiaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("DPIA process was modified by someone else after you've opened it. Please refresh to see the latest updated version", nil),

		errors.Meta("type", "staleData"),
		errors.Meta("resource", "system:project-dpia"),

		errors.Meta(projectDpiaPropsMetaKey{}, p),
		errors.Meta(projectDpiaSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-dpia.errors.staleData"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectDpiaErrNotAllowedToCreate returns "system:project-dpia.notAllowedToCreate" as *errors.Error
//
// This function is auto-generated.
func ProjectDpiaErrNotAllowedToCreate(mm ...*projectDpiaActionProps) *errors.Error {
	var p = &projectDpiaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to create a DPIA process", nil),

		errors.Meta("type", "notAllowedToCreate"),
		errors.Meta("resource", "system:project-dpia"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectDpiaLogMetaKey{}, "failed to create a DPIA process; insufficient permissions"),
		errors.Meta(projectDpiaPropsMetaKey{}, p),
		errors.Meta(projectDpiaSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-dpia.errors.notAllowedToCreate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectDpiaErrNotAllowedToRead returns "system:project-dpia.notAllowedToRead" as *errors.Error
//
// This function is auto-generated.
func ProjectDpiaErrNotAllowedToRead(mm ...*projectDpiaActionProps) *errors.Error {
	var p = &projectDpiaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to read this DPIA process", nil),

		errors.Meta("type", "notAllowedToRead"),
		errors.Meta("resource", "system:project-dpia"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectDpiaLogMetaKey{}, "failed to read {{projectDpia.name}}; insufficient permissions"),
		errors.Meta(projectDpiaPropsMetaKey{}, p),
		errors.Meta(projectDpiaSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-dpia.errors.notAllowedToRead"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectDpiaErrNotAllowedToSearch returns "system:project-dpia.notAllowedToSearch" as *errors.Error
//
// This function is auto-generated.
func ProjectDpiaErrNotAllowedToSearch(mm ...*projectDpiaActionProps) *errors.Error {
	var p = &projectDpiaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to search or list DPIA processes", nil),

		errors.Meta("type", "notAllowedToSearch"),
		errors.Meta("resource", "system:project-dpia"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectDpiaLogMetaKey{}, "failed to search or list DPIA processes; insufficient permissions"),
		errors.Meta(projectDpiaPropsMetaKey{}, p),
		errors.Meta(projectDpiaSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-dpia.errors.notAllowedToSearch"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectDpiaErrNotAllowedToUpdate returns "system:project-dpia.notAllowedToUpdate" as *errors.Error
//
// This function is auto-generated.
func ProjectDpiaErrNotAllowedToUpdate(mm ...*projectDpiaActionProps) *errors.Error {
	var p = &projectDpiaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to update this DPIA process", nil),

		errors.Meta("type", "notAllowedToUpdate"),
		errors.Meta("resource", "system:project-dpia"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectDpiaLogMetaKey{}, "failed to update {{projectDpia.name}}; insufficient permissions"),
		errors.Meta(projectDpiaPropsMetaKey{}, p),
		errors.Meta(projectDpiaSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-dpia.errors.notAllowedToUpdate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectDpiaErrNotAllowedToDelete returns "system:project-dpia.notAllowedToDelete" as *errors.Error
//
// This function is auto-generated.
func ProjectDpiaErrNotAllowedToDelete(mm ...*projectDpiaActionProps) *errors.Error {
	var p = &projectDpiaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to delete this DPIA process", nil),

		errors.Meta("type", "notAllowedToDelete"),
		errors.Meta("resource", "system:project-dpia"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectDpiaLogMetaKey{}, "failed to delete {{projectDpia.name}}; insufficient permissions"),
		errors.Meta(projectDpiaPropsMetaKey{}, p),
		errors.Meta(projectDpiaSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-dpia.errors.notAllowedToDelete"),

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
func (svc projectDpia) recordAction(ctx context.Context, props *projectDpiaActionProps, actionFn func(...*projectDpiaActionProps) *projectDpiaAction, err error, diff ...any) error {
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
		if s, ok := m[projectDpiaSeverityMetaKey{}].(actionlog.Severity); ok {
			a.Severity = s
		}
		if log := m.AsString(projectDpiaLogMetaKey{}); log != "" {
			a.Description = props.Format(log, err)
		}

		if p, has := m[projectDpiaPropsMetaKey{}]; has {
			a.Meta = p.(*projectDpiaActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
