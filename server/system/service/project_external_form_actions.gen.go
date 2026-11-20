package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// system/service/project_external_form_actions.yaml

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
	projectExternalFormActionProps struct {
		projectExternalForm *types.ProjectExternalForm
		new                 *types.ProjectExternalForm
		update              *types.ProjectExternalForm
		search              *types.ProjectExternalFormFilter
		diff                []*revisions.Change
		old                 json.RawMessage
		before              any

		// the ID reserved by begin, and when it was
		actionID uint64
		beganAt  time.Time
	}

	projectExternalFormAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *projectExternalFormActionProps
	}

	projectExternalFormLogMetaKey      struct{}
	projectExternalFormPropsMetaKey    struct{}
	projectExternalFormSeverityMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setProjectExternalForm updates projectExternalFormActionProps's projectExternalForm
//
// This function is auto-generated.
func (p *projectExternalFormActionProps) setProjectExternalForm(projectExternalForm *types.ProjectExternalForm) *projectExternalFormActionProps {
	p.projectExternalForm = projectExternalForm
	return p
}

// setNew updates projectExternalFormActionProps's new
//
// This function is auto-generated.
func (p *projectExternalFormActionProps) setNew(new *types.ProjectExternalForm) *projectExternalFormActionProps {
	p.new = new
	return p
}

// setUpdate updates projectExternalFormActionProps's update
//
// This function is auto-generated.
func (p *projectExternalFormActionProps) setUpdate(update *types.ProjectExternalForm) *projectExternalFormActionProps {
	p.update = update
	return p
}

// setSearch updates projectExternalFormActionProps's search
//
// This function is auto-generated.
func (p *projectExternalFormActionProps) setSearch(search *types.ProjectExternalFormFilter) *projectExternalFormActionProps {
	p.search = search
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *projectExternalFormActionProps) setDiff(diff []*revisions.Change) *projectExternalFormActionProps {
	p.diff = diff
	return p
}

// begin reserves the ID of the action these props describe, before what it
// causes runs: the returned context runs that, with the action as its parent.
// The action is logged at the time it began, ahead of what it caused.
//
// This function is auto-generated.
func (p *projectExternalFormActionProps) begin(ctx context.Context) context.Context {
	ctx, p.actionID = actionlog.Begin(ctx)
	p.beganAt = time.Now()
	return ctx
}

// setOld stores the JSON snapshot of the resource before the update, in the
// shape the action log diffs it.
//
// This function is auto-generated.
func (p *projectExternalFormActionProps) setOld(v any) *projectExternalFormActionProps {
	p.old, _ = json.Marshal(actionlog.LoggedState(v))
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *projectExternalFormActionProps) setBefore(v any) *projectExternalFormActionProps {
	p.before = v
	return p
}

// Serialize converts projectExternalFormActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p projectExternalFormActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.projectExternalForm != nil {
		m.Set("projectExternalForm.name", p.projectExternalForm.Name, true)
		m.Set("projectExternalForm.ID", p.projectExternalForm.ID, true)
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
func (p projectExternalFormActionProps) Format(in string, err error) string {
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

	if p.projectExternalForm == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{projectExternalForm}}", "project external form")
		pairs = append(pairs, "{{projectExternalForm.name}}", "project external form")
		pairs = append(pairs, "{{projectExternalForm.ID}}", "project external form")
	} else {
		// replacement for "{{projectExternalForm}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{projectExternalForm}}",
			actionlog.Subject(
				"project external form",
				p.projectExternalForm.ID,
				p.projectExternalForm.Name,
			),
		)
		pairs = append(pairs, "{{projectExternalForm.name}}", fns(p.projectExternalForm.Name))
		pairs = append(pairs, "{{projectExternalForm.ID}}", fns(p.projectExternalForm.ID))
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
func (a *projectExternalFormAction) String() string {
	var props = &projectExternalFormActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *projectExternalFormAction) ToAction() *actionlog.Action {
	resource := e.resource
	var resourceProjectID uint64
	var resourceRevisionID uint64
	if e.props != nil && e.props.projectExternalForm != nil {
		if r, ok := any(e.props.projectExternalForm).(actionlog.RbacResourcer); ok {
			resource = r.RbacResource()
		}

		// Attribute the event to the project owning the affected resource. This is
		// independent of the request scope, so the log stays filterable per project
		// on routes that carry no project.
		if r, ok := any(e.props.projectExternalForm).(actionlog.ProjectResourcer); ok {
			resourceProjectID = r.ProjectRef()
		}

		// Attribute the event to the revision owning (or assigned to) the affected
		// resource. Work items (RevisionResourcer) file against the chain root and
		// carry their own, independent revision assignment. Everything else already
		// denormalises the revision onto ProjectRef() -- every projects row is its
		// own revision, so whichever revision project row a resource lives under
		// already is one.
		if r, ok := any(e.props.projectExternalForm).(actionlog.RevisionResourcer); ok {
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

// ProjectExternalFormActionSearch returns "system:project-external-form.search" action
//
// This function is auto-generated.
func ProjectExternalFormActionSearch(props ...*projectExternalFormActionProps) *projectExternalFormAction {
	a := &projectExternalFormAction{
		timestamp: time.Now(),
		resource:  "system:project-external-form",
		action:    "search",
		log:       "searched for external forms",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectExternalFormActionLookup returns "system:project-external-form.lookup" action
//
// This function is auto-generated.
func ProjectExternalFormActionLookup(props ...*projectExternalFormActionProps) *projectExternalFormAction {
	a := &projectExternalFormAction{
		timestamp: time.Now(),
		resource:  "system:project-external-form",
		action:    "lookup",
		log:       "looked-up for a {{projectExternalForm}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectExternalFormActionCreate returns "system:project-external-form.create" action
//
// This function is auto-generated.
func ProjectExternalFormActionCreate(props ...*projectExternalFormActionProps) *projectExternalFormAction {
	a := &projectExternalFormAction{
		timestamp: time.Now(),
		resource:  "system:project-external-form",
		action:    "create",
		log:       "created {{projectExternalForm}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectExternalFormActionUpdate returns "system:project-external-form.update" action
//
// This function is auto-generated.
func ProjectExternalFormActionUpdate(props ...*projectExternalFormActionProps) *projectExternalFormAction {
	a := &projectExternalFormAction{
		timestamp: time.Now(),
		resource:  "system:project-external-form",
		action:    "update",
		log:       "updated {{projectExternalForm}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectExternalFormActionDelete returns "system:project-external-form.delete" action
//
// This function is auto-generated.
func ProjectExternalFormActionDelete(props ...*projectExternalFormActionProps) *projectExternalFormAction {
	a := &projectExternalFormAction{
		timestamp: time.Now(),
		resource:  "system:project-external-form",
		action:    "delete",
		log:       "deleted {{projectExternalForm}}",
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

// ProjectExternalFormErrGeneric returns "system:project-external-form.generic" as *errors.Error
//
// This function is auto-generated.
func ProjectExternalFormErrGeneric(mm ...*projectExternalFormActionProps) *errors.Error {
	var p = &projectExternalFormActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "system:project-external-form"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectExternalFormLogMetaKey{}, "{{err}}"),
		errors.Meta(projectExternalFormPropsMetaKey{}, p),
		errors.Meta(projectExternalFormSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-external-form.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectExternalFormErrNotFound returns "system:project-external-form.notFound" as *errors.Error
//
// This function is auto-generated.
func ProjectExternalFormErrNotFound(mm ...*projectExternalFormActionProps) *errors.Error {
	var p = &projectExternalFormActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("external form not found", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "system:project-external-form"),

		errors.Meta(projectExternalFormPropsMetaKey{}, p),
		errors.Meta(projectExternalFormSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-external-form.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectExternalFormErrInvalidID returns "system:project-external-form.invalidID" as *errors.Error
//
// This function is auto-generated.
func ProjectExternalFormErrInvalidID(mm ...*projectExternalFormActionProps) *errors.Error {
	var p = &projectExternalFormActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid ID", nil),

		errors.Meta("type", "invalidID"),
		errors.Meta("resource", "system:project-external-form"),

		errors.Meta(projectExternalFormPropsMetaKey{}, p),
		errors.Meta(projectExternalFormSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-external-form.errors.invalidID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectExternalFormErrMissingProject returns "system:project-external-form.missingProject" as *errors.Error
//
// This function is auto-generated.
func ProjectExternalFormErrMissingProject(mm ...*projectExternalFormActionProps) *errors.Error {
	var p = &projectExternalFormActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("project is required", nil),

		errors.Meta("type", "missingProject"),
		errors.Meta("resource", "system:project-external-form"),

		errors.Meta(projectExternalFormPropsMetaKey{}, p),
		errors.Meta(projectExternalFormSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-external-form.errors.missingProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectExternalFormErrMissingName returns "system:project-external-form.missingName" as *errors.Error
//
// This function is auto-generated.
func ProjectExternalFormErrMissingName(mm ...*projectExternalFormActionProps) *errors.Error {
	var p = &projectExternalFormActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("name is required", nil),

		errors.Meta("type", "missingName"),
		errors.Meta("resource", "system:project-external-form"),

		errors.Meta(projectExternalFormPropsMetaKey{}, p),
		errors.Meta(projectExternalFormSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-external-form.errors.missingName"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectExternalFormErrInvalidURL returns "system:project-external-form.invalidURL" as *errors.Error
//
// This function is auto-generated.
func ProjectExternalFormErrInvalidURL(mm ...*projectExternalFormActionProps) *errors.Error {
	var p = &projectExternalFormActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the form's URL must be an absolute http or https address", nil),

		errors.Meta("type", "invalidURL"),
		errors.Meta("resource", "system:project-external-form"),

		errors.Meta(projectExternalFormPropsMetaKey{}, p),
		errors.Meta(projectExternalFormSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-external-form.errors.invalidURL"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectExternalFormErrInvalidAccess returns "system:project-external-form.invalidAccess" as *errors.Error
//
// This function is auto-generated.
func ProjectExternalFormErrInvalidAccess(mm ...*projectExternalFormActionProps) *errors.Error {
	var p = &projectExternalFormActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("access must be public or signin", nil),

		errors.Meta("type", "invalidAccess"),
		errors.Meta("resource", "system:project-external-form"),

		errors.Meta(projectExternalFormPropsMetaKey{}, p),
		errors.Meta(projectExternalFormSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-external-form.errors.invalidAccess"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectExternalFormErrInvalidControl returns "system:project-external-form.invalidControl" as *errors.Error
//
// This function is auto-generated.
func ProjectExternalFormErrInvalidControl(mm ...*projectExternalFormActionProps) *errors.Error {
	var p = &projectExternalFormActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a control is not one of the external form controls", nil),

		errors.Meta("type", "invalidControl"),
		errors.Meta("resource", "system:project-external-form"),

		errors.Meta(projectExternalFormPropsMetaKey{}, p),
		errors.Meta(projectExternalFormSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-external-form.errors.invalidControl"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectExternalFormErrInvalidMaintainer returns "system:project-external-form.invalidMaintainer" as *errors.Error
//
// This function is auto-generated.
func ProjectExternalFormErrInvalidMaintainer(mm ...*projectExternalFormActionProps) *errors.Error {
	var p = &projectExternalFormActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the maintainer must be an AI, a project member or an organisation, named", nil),

		errors.Meta("type", "invalidMaintainer"),
		errors.Meta("resource", "system:project-external-form"),

		errors.Meta(projectExternalFormPropsMetaKey{}, p),
		errors.Meta(projectExternalFormSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-external-form.errors.invalidMaintainer"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectExternalFormErrMaintainerNotMember returns "system:project-external-form.maintainerNotMember" as *errors.Error
//
// This function is auto-generated.
func ProjectExternalFormErrMaintainerNotMember(mm ...*projectExternalFormActionProps) *errors.Error {
	var p = &projectExternalFormActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a maintaining person must be a member of the project", nil),

		errors.Meta("type", "maintainerNotMember"),
		errors.Meta("resource", "system:project-external-form"),

		errors.Meta(projectExternalFormPropsMetaKey{}, p),
		errors.Meta(projectExternalFormSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-external-form.errors.maintainerNotMember"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectExternalFormErrClientNotInProject returns "system:project-external-form.clientNotInProject" as *errors.Error
//
// This function is auto-generated.
func ProjectExternalFormErrClientNotInProject(mm ...*projectExternalFormActionProps) *errors.Error {
	var p = &projectExternalFormActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the auth client must be one of the project's own", nil),

		errors.Meta("type", "clientNotInProject"),
		errors.Meta("resource", "system:project-external-form"),

		errors.Meta(projectExternalFormPropsMetaKey{}, p),
		errors.Meta(projectExternalFormSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-external-form.errors.clientNotInProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectExternalFormErrStaleData returns "system:project-external-form.staleData" as *errors.Error
//
// This function is auto-generated.
func ProjectExternalFormErrStaleData(mm ...*projectExternalFormActionProps) *errors.Error {
	var p = &projectExternalFormActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("external form was modified by someone else after you've opened it. Please refresh to see the latest updated version", nil),

		errors.Meta("type", "staleData"),
		errors.Meta("resource", "system:project-external-form"),

		errors.Meta(projectExternalFormPropsMetaKey{}, p),
		errors.Meta(projectExternalFormSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-external-form.errors.staleData"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectExternalFormErrNotAllowedToCreate returns "system:project-external-form.notAllowedToCreate" as *errors.Error
//
// This function is auto-generated.
func ProjectExternalFormErrNotAllowedToCreate(mm ...*projectExternalFormActionProps) *errors.Error {
	var p = &projectExternalFormActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to create an external form", nil),

		errors.Meta("type", "notAllowedToCreate"),
		errors.Meta("resource", "system:project-external-form"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectExternalFormLogMetaKey{}, "failed to create an external form; insufficient permissions"),
		errors.Meta(projectExternalFormPropsMetaKey{}, p),
		errors.Meta(projectExternalFormSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-external-form.errors.notAllowedToCreate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectExternalFormErrNotAllowedToRead returns "system:project-external-form.notAllowedToRead" as *errors.Error
//
// This function is auto-generated.
func ProjectExternalFormErrNotAllowedToRead(mm ...*projectExternalFormActionProps) *errors.Error {
	var p = &projectExternalFormActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to read this external form", nil),

		errors.Meta("type", "notAllowedToRead"),
		errors.Meta("resource", "system:project-external-form"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectExternalFormLogMetaKey{}, "failed to read {{projectExternalForm.name}}; insufficient permissions"),
		errors.Meta(projectExternalFormPropsMetaKey{}, p),
		errors.Meta(projectExternalFormSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-external-form.errors.notAllowedToRead"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectExternalFormErrNotAllowedToSearch returns "system:project-external-form.notAllowedToSearch" as *errors.Error
//
// This function is auto-generated.
func ProjectExternalFormErrNotAllowedToSearch(mm ...*projectExternalFormActionProps) *errors.Error {
	var p = &projectExternalFormActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to search or list external forms", nil),

		errors.Meta("type", "notAllowedToSearch"),
		errors.Meta("resource", "system:project-external-form"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectExternalFormLogMetaKey{}, "failed to search or list external forms; insufficient permissions"),
		errors.Meta(projectExternalFormPropsMetaKey{}, p),
		errors.Meta(projectExternalFormSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-external-form.errors.notAllowedToSearch"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectExternalFormErrNotAllowedToUpdate returns "system:project-external-form.notAllowedToUpdate" as *errors.Error
//
// This function is auto-generated.
func ProjectExternalFormErrNotAllowedToUpdate(mm ...*projectExternalFormActionProps) *errors.Error {
	var p = &projectExternalFormActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to update this external form", nil),

		errors.Meta("type", "notAllowedToUpdate"),
		errors.Meta("resource", "system:project-external-form"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectExternalFormLogMetaKey{}, "failed to update {{projectExternalForm.name}}; insufficient permissions"),
		errors.Meta(projectExternalFormPropsMetaKey{}, p),
		errors.Meta(projectExternalFormSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-external-form.errors.notAllowedToUpdate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectExternalFormErrNotAllowedToDelete returns "system:project-external-form.notAllowedToDelete" as *errors.Error
//
// This function is auto-generated.
func ProjectExternalFormErrNotAllowedToDelete(mm ...*projectExternalFormActionProps) *errors.Error {
	var p = &projectExternalFormActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to delete this external form", nil),

		errors.Meta("type", "notAllowedToDelete"),
		errors.Meta("resource", "system:project-external-form"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectExternalFormLogMetaKey{}, "failed to delete {{projectExternalForm.name}}; insufficient permissions"),
		errors.Meta(projectExternalFormPropsMetaKey{}, p),
		errors.Meta(projectExternalFormSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-external-form.errors.notAllowedToDelete"),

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
func (svc projectExternalForm) recordAction(ctx context.Context, props *projectExternalFormActionProps, actionFn func(...*projectExternalFormActionProps) *projectExternalFormAction, err error, diff ...any) error {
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
		if s, ok := m[projectExternalFormSeverityMetaKey{}].(actionlog.Severity); ok {
			a.Severity = s
		}
		if log := m.AsString(projectExternalFormLogMetaKey{}); log != "" {
			a.Description = props.Format(log, err)
		}

		if p, has := m[projectExternalFormPropsMetaKey{}]; has {
			a.Meta = p.(*projectExternalFormActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
