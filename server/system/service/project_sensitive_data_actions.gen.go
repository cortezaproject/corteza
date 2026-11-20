package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// system/service/project_sensitive_data_actions.yaml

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
	projectSensitiveDataActionProps struct {
		projectSensitiveData *types.ProjectSensitiveData
		new                  *types.ProjectSensitiveData
		update               *types.ProjectSensitiveData
		search               *types.ProjectSensitiveDataFilter
		diff                 []*revisions.Change
		old                  json.RawMessage
		before               any

		// the ID reserved by begin, and when it was
		actionID uint64
		beganAt  time.Time
	}

	projectSensitiveDataAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *projectSensitiveDataActionProps
	}

	projectSensitiveDataLogMetaKey      struct{}
	projectSensitiveDataPropsMetaKey    struct{}
	projectSensitiveDataSeverityMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setProjectSensitiveData updates projectSensitiveDataActionProps's projectSensitiveData
//
// This function is auto-generated.
func (p *projectSensitiveDataActionProps) setProjectSensitiveData(projectSensitiveData *types.ProjectSensitiveData) *projectSensitiveDataActionProps {
	p.projectSensitiveData = projectSensitiveData
	return p
}

// setNew updates projectSensitiveDataActionProps's new
//
// This function is auto-generated.
func (p *projectSensitiveDataActionProps) setNew(new *types.ProjectSensitiveData) *projectSensitiveDataActionProps {
	p.new = new
	return p
}

// setUpdate updates projectSensitiveDataActionProps's update
//
// This function is auto-generated.
func (p *projectSensitiveDataActionProps) setUpdate(update *types.ProjectSensitiveData) *projectSensitiveDataActionProps {
	p.update = update
	return p
}

// setSearch updates projectSensitiveDataActionProps's search
//
// This function is auto-generated.
func (p *projectSensitiveDataActionProps) setSearch(search *types.ProjectSensitiveDataFilter) *projectSensitiveDataActionProps {
	p.search = search
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *projectSensitiveDataActionProps) setDiff(diff []*revisions.Change) *projectSensitiveDataActionProps {
	p.diff = diff
	return p
}

// begin reserves the ID of the action these props describe, before what it
// causes runs: the returned context runs that, with the action as its parent.
// The action is logged at the time it began, ahead of what it caused.
//
// This function is auto-generated.
func (p *projectSensitiveDataActionProps) begin(ctx context.Context) context.Context {
	ctx, p.actionID = actionlog.Begin(ctx)
	p.beganAt = time.Now()
	return ctx
}

// setOld stores the JSON snapshot of the resource before the update, in the
// shape the action log diffs it.
//
// This function is auto-generated.
func (p *projectSensitiveDataActionProps) setOld(v any) *projectSensitiveDataActionProps {
	p.old, _ = json.Marshal(actionlog.LoggedState(v))
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *projectSensitiveDataActionProps) setBefore(v any) *projectSensitiveDataActionProps {
	p.before = v
	return p
}

// Serialize converts projectSensitiveDataActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p projectSensitiveDataActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.projectSensitiveData != nil {
		m.Set("projectSensitiveData.name", p.projectSensitiveData.Name, true)
		m.Set("projectSensitiveData.ID", p.projectSensitiveData.ID, true)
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
func (p projectSensitiveDataActionProps) Format(in string, err error) string {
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

	if p.projectSensitiveData == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{projectSensitiveData}}", "project sensitive data")
		pairs = append(pairs, "{{projectSensitiveData.name}}", "project sensitive data")
		pairs = append(pairs, "{{projectSensitiveData.ID}}", "project sensitive data")
	} else {
		// replacement for "{{projectSensitiveData}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{projectSensitiveData}}",
			actionlog.Subject(
				"project sensitive data",
				p.projectSensitiveData.ID,
				p.projectSensitiveData.Name,
			),
		)
		pairs = append(pairs, "{{projectSensitiveData.name}}", fns(p.projectSensitiveData.Name))
		pairs = append(pairs, "{{projectSensitiveData.ID}}", fns(p.projectSensitiveData.ID))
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
func (a *projectSensitiveDataAction) String() string {
	var props = &projectSensitiveDataActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *projectSensitiveDataAction) ToAction() *actionlog.Action {
	resource := e.resource
	var resourceProjectID uint64
	var resourceRevisionID uint64
	if e.props != nil && e.props.projectSensitiveData != nil {
		if r, ok := any(e.props.projectSensitiveData).(actionlog.RbacResourcer); ok {
			resource = r.RbacResource()
		}

		// Attribute the event to the project owning the affected resource. This is
		// independent of the request scope, so the log stays filterable per project
		// on routes that carry no project.
		if r, ok := any(e.props.projectSensitiveData).(actionlog.ProjectResourcer); ok {
			resourceProjectID = r.ProjectRef()
		}

		// Attribute the event to the revision owning (or assigned to) the affected
		// resource. Work items (RevisionResourcer) file against the chain root and
		// carry their own, independent revision assignment. Everything else already
		// denormalises the revision onto ProjectRef() -- every projects row is its
		// own revision, so whichever revision project row a resource lives under
		// already is one.
		if r, ok := any(e.props.projectSensitiveData).(actionlog.RevisionResourcer); ok {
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

// ProjectSensitiveDataActionSearch returns "system:project-sensitive-data.search" action
//
// This function is auto-generated.
func ProjectSensitiveDataActionSearch(props ...*projectSensitiveDataActionProps) *projectSensitiveDataAction {
	a := &projectSensitiveDataAction{
		timestamp: time.Now(),
		resource:  "system:project-sensitive-data",
		action:    "search",
		log:       "searched for sensitive data register entries",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectSensitiveDataActionLookup returns "system:project-sensitive-data.lookup" action
//
// This function is auto-generated.
func ProjectSensitiveDataActionLookup(props ...*projectSensitiveDataActionProps) *projectSensitiveDataAction {
	a := &projectSensitiveDataAction{
		timestamp: time.Now(),
		resource:  "system:project-sensitive-data",
		action:    "lookup",
		log:       "looked-up for a {{projectSensitiveData}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectSensitiveDataActionCreate returns "system:project-sensitive-data.create" action
//
// This function is auto-generated.
func ProjectSensitiveDataActionCreate(props ...*projectSensitiveDataActionProps) *projectSensitiveDataAction {
	a := &projectSensitiveDataAction{
		timestamp: time.Now(),
		resource:  "system:project-sensitive-data",
		action:    "create",
		log:       "created {{projectSensitiveData}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectSensitiveDataActionUpdate returns "system:project-sensitive-data.update" action
//
// This function is auto-generated.
func ProjectSensitiveDataActionUpdate(props ...*projectSensitiveDataActionProps) *projectSensitiveDataAction {
	a := &projectSensitiveDataAction{
		timestamp: time.Now(),
		resource:  "system:project-sensitive-data",
		action:    "update",
		log:       "updated {{projectSensitiveData}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectSensitiveDataActionDelete returns "system:project-sensitive-data.delete" action
//
// This function is auto-generated.
func ProjectSensitiveDataActionDelete(props ...*projectSensitiveDataActionProps) *projectSensitiveDataAction {
	a := &projectSensitiveDataAction{
		timestamp: time.Now(),
		resource:  "system:project-sensitive-data",
		action:    "delete",
		log:       "deleted {{projectSensitiveData}}",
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

// ProjectSensitiveDataErrGeneric returns "system:project-sensitive-data.generic" as *errors.Error
//
// This function is auto-generated.
func ProjectSensitiveDataErrGeneric(mm ...*projectSensitiveDataActionProps) *errors.Error {
	var p = &projectSensitiveDataActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "system:project-sensitive-data"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectSensitiveDataLogMetaKey{}, "{{err}}"),
		errors.Meta(projectSensitiveDataPropsMetaKey{}, p),
		errors.Meta(projectSensitiveDataSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-sensitive-data.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectSensitiveDataErrNotFound returns "system:project-sensitive-data.notFound" as *errors.Error
//
// This function is auto-generated.
func ProjectSensitiveDataErrNotFound(mm ...*projectSensitiveDataActionProps) *errors.Error {
	var p = &projectSensitiveDataActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("sensitive data register entry not found", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "system:project-sensitive-data"),

		errors.Meta(projectSensitiveDataPropsMetaKey{}, p),
		errors.Meta(projectSensitiveDataSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-sensitive-data.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectSensitiveDataErrInvalidID returns "system:project-sensitive-data.invalidID" as *errors.Error
//
// This function is auto-generated.
func ProjectSensitiveDataErrInvalidID(mm ...*projectSensitiveDataActionProps) *errors.Error {
	var p = &projectSensitiveDataActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid ID", nil),

		errors.Meta("type", "invalidID"),
		errors.Meta("resource", "system:project-sensitive-data"),

		errors.Meta(projectSensitiveDataPropsMetaKey{}, p),
		errors.Meta(projectSensitiveDataSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-sensitive-data.errors.invalidID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectSensitiveDataErrMissingProject returns "system:project-sensitive-data.missingProject" as *errors.Error
//
// This function is auto-generated.
func ProjectSensitiveDataErrMissingProject(mm ...*projectSensitiveDataActionProps) *errors.Error {
	var p = &projectSensitiveDataActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("project is required", nil),

		errors.Meta("type", "missingProject"),
		errors.Meta("resource", "system:project-sensitive-data"),

		errors.Meta(projectSensitiveDataPropsMetaKey{}, p),
		errors.Meta(projectSensitiveDataSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-sensitive-data.errors.missingProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectSensitiveDataErrOwnerNotMember returns "system:project-sensitive-data.ownerNotMember" as *errors.Error
//
// This function is auto-generated.
func ProjectSensitiveDataErrOwnerNotMember(mm ...*projectSensitiveDataActionProps) *errors.Error {
	var p = &projectSensitiveDataActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("owner must be a member of this project", nil),

		errors.Meta("type", "ownerNotMember"),
		errors.Meta("resource", "system:project-sensitive-data"),

		errors.Meta(projectSensitiveDataPropsMetaKey{}, p),
		errors.Meta(projectSensitiveDataSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-sensitive-data.errors.ownerNotMember"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectSensitiveDataErrStaleData returns "system:project-sensitive-data.staleData" as *errors.Error
//
// This function is auto-generated.
func ProjectSensitiveDataErrStaleData(mm ...*projectSensitiveDataActionProps) *errors.Error {
	var p = &projectSensitiveDataActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("sensitive data register entry was modified by someone else after you've opened it. Please refresh to see the latest updated version", nil),

		errors.Meta("type", "staleData"),
		errors.Meta("resource", "system:project-sensitive-data"),

		errors.Meta(projectSensitiveDataPropsMetaKey{}, p),
		errors.Meta(projectSensitiveDataSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-sensitive-data.errors.staleData"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectSensitiveDataErrNotAllowedToCreate returns "system:project-sensitive-data.notAllowedToCreate" as *errors.Error
//
// This function is auto-generated.
func ProjectSensitiveDataErrNotAllowedToCreate(mm ...*projectSensitiveDataActionProps) *errors.Error {
	var p = &projectSensitiveDataActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to create a sensitive data register entry", nil),

		errors.Meta("type", "notAllowedToCreate"),
		errors.Meta("resource", "system:project-sensitive-data"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectSensitiveDataLogMetaKey{}, "failed to create a sensitive data register entry; insufficient permissions"),
		errors.Meta(projectSensitiveDataPropsMetaKey{}, p),
		errors.Meta(projectSensitiveDataSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-sensitive-data.errors.notAllowedToCreate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectSensitiveDataErrNotAllowedToRead returns "system:project-sensitive-data.notAllowedToRead" as *errors.Error
//
// This function is auto-generated.
func ProjectSensitiveDataErrNotAllowedToRead(mm ...*projectSensitiveDataActionProps) *errors.Error {
	var p = &projectSensitiveDataActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to read this sensitive data register entry", nil),

		errors.Meta("type", "notAllowedToRead"),
		errors.Meta("resource", "system:project-sensitive-data"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectSensitiveDataLogMetaKey{}, "failed to read {{projectSensitiveData.name}}; insufficient permissions"),
		errors.Meta(projectSensitiveDataPropsMetaKey{}, p),
		errors.Meta(projectSensitiveDataSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-sensitive-data.errors.notAllowedToRead"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectSensitiveDataErrNotAllowedToSearch returns "system:project-sensitive-data.notAllowedToSearch" as *errors.Error
//
// This function is auto-generated.
func ProjectSensitiveDataErrNotAllowedToSearch(mm ...*projectSensitiveDataActionProps) *errors.Error {
	var p = &projectSensitiveDataActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to search or list sensitive data register entries", nil),

		errors.Meta("type", "notAllowedToSearch"),
		errors.Meta("resource", "system:project-sensitive-data"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectSensitiveDataLogMetaKey{}, "failed to search or list sensitive data register entries; insufficient permissions"),
		errors.Meta(projectSensitiveDataPropsMetaKey{}, p),
		errors.Meta(projectSensitiveDataSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-sensitive-data.errors.notAllowedToSearch"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectSensitiveDataErrNotAllowedToUpdate returns "system:project-sensitive-data.notAllowedToUpdate" as *errors.Error
//
// This function is auto-generated.
func ProjectSensitiveDataErrNotAllowedToUpdate(mm ...*projectSensitiveDataActionProps) *errors.Error {
	var p = &projectSensitiveDataActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to update this sensitive data register entry", nil),

		errors.Meta("type", "notAllowedToUpdate"),
		errors.Meta("resource", "system:project-sensitive-data"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectSensitiveDataLogMetaKey{}, "failed to update {{projectSensitiveData.name}}; insufficient permissions"),
		errors.Meta(projectSensitiveDataPropsMetaKey{}, p),
		errors.Meta(projectSensitiveDataSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-sensitive-data.errors.notAllowedToUpdate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectSensitiveDataErrNotAllowedToDelete returns "system:project-sensitive-data.notAllowedToDelete" as *errors.Error
//
// This function is auto-generated.
func ProjectSensitiveDataErrNotAllowedToDelete(mm ...*projectSensitiveDataActionProps) *errors.Error {
	var p = &projectSensitiveDataActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to delete this sensitive data register entry", nil),

		errors.Meta("type", "notAllowedToDelete"),
		errors.Meta("resource", "system:project-sensitive-data"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectSensitiveDataLogMetaKey{}, "failed to delete {{projectSensitiveData.name}}; insufficient permissions"),
		errors.Meta(projectSensitiveDataPropsMetaKey{}, p),
		errors.Meta(projectSensitiveDataSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-sensitive-data.errors.notAllowedToDelete"),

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
func (svc projectSensitiveData) recordAction(ctx context.Context, props *projectSensitiveDataActionProps, actionFn func(...*projectSensitiveDataActionProps) *projectSensitiveDataAction, err error, diff ...any) error {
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
		if s, ok := m[projectSensitiveDataSeverityMetaKey{}].(actionlog.Severity); ok {
			a.Severity = s
		}
		if log := m.AsString(projectSensitiveDataLogMetaKey{}); log != "" {
			a.Description = props.Format(log, err)
		}

		if p, has := m[projectSensitiveDataPropsMetaKey{}]; has {
			a.Meta = p.(*projectSensitiveDataActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
