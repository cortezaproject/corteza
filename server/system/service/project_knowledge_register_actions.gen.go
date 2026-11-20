package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// system/service/project_knowledge_register_actions.yaml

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
	projectKnowledgeRegisterActionProps struct {
		projectKnowledgeRegister *types.ProjectKnowledgeRegister
		new                      *types.ProjectKnowledgeRegister
		update                   *types.ProjectKnowledgeRegister
		search                   *types.ProjectKnowledgeRegisterFilter
		diff                     []*revisions.Change
		old                      json.RawMessage
		before                   any

		// the ID reserved by begin, and when it was
		actionID uint64
		beganAt  time.Time
	}

	projectKnowledgeRegisterAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *projectKnowledgeRegisterActionProps
	}

	projectKnowledgeRegisterLogMetaKey      struct{}
	projectKnowledgeRegisterPropsMetaKey    struct{}
	projectKnowledgeRegisterSeverityMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setProjectKnowledgeRegister updates projectKnowledgeRegisterActionProps's projectKnowledgeRegister
//
// This function is auto-generated.
func (p *projectKnowledgeRegisterActionProps) setProjectKnowledgeRegister(projectKnowledgeRegister *types.ProjectKnowledgeRegister) *projectKnowledgeRegisterActionProps {
	p.projectKnowledgeRegister = projectKnowledgeRegister
	return p
}

// setNew updates projectKnowledgeRegisterActionProps's new
//
// This function is auto-generated.
func (p *projectKnowledgeRegisterActionProps) setNew(new *types.ProjectKnowledgeRegister) *projectKnowledgeRegisterActionProps {
	p.new = new
	return p
}

// setUpdate updates projectKnowledgeRegisterActionProps's update
//
// This function is auto-generated.
func (p *projectKnowledgeRegisterActionProps) setUpdate(update *types.ProjectKnowledgeRegister) *projectKnowledgeRegisterActionProps {
	p.update = update
	return p
}

// setSearch updates projectKnowledgeRegisterActionProps's search
//
// This function is auto-generated.
func (p *projectKnowledgeRegisterActionProps) setSearch(search *types.ProjectKnowledgeRegisterFilter) *projectKnowledgeRegisterActionProps {
	p.search = search
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *projectKnowledgeRegisterActionProps) setDiff(diff []*revisions.Change) *projectKnowledgeRegisterActionProps {
	p.diff = diff
	return p
}

// begin reserves the ID of the action these props describe, before what it
// causes runs: the returned context runs that, with the action as its parent.
// The action is logged at the time it began, ahead of what it caused.
//
// This function is auto-generated.
func (p *projectKnowledgeRegisterActionProps) begin(ctx context.Context) context.Context {
	ctx, p.actionID = actionlog.Begin(ctx)
	p.beganAt = time.Now()
	return ctx
}

// setOld stores the JSON snapshot of the resource before the update, in the
// shape the action log diffs it.
//
// This function is auto-generated.
func (p *projectKnowledgeRegisterActionProps) setOld(v any) *projectKnowledgeRegisterActionProps {
	p.old, _ = json.Marshal(actionlog.LoggedState(v))
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *projectKnowledgeRegisterActionProps) setBefore(v any) *projectKnowledgeRegisterActionProps {
	p.before = v
	return p
}

// Serialize converts projectKnowledgeRegisterActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p projectKnowledgeRegisterActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.projectKnowledgeRegister != nil {
		m.Set("projectKnowledgeRegister.name", p.projectKnowledgeRegister.Name, true)
		m.Set("projectKnowledgeRegister.ID", p.projectKnowledgeRegister.ID, true)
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
func (p projectKnowledgeRegisterActionProps) Format(in string, err error) string {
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

	if p.projectKnowledgeRegister == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{projectKnowledgeRegister}}", "project knowledge register")
		pairs = append(pairs, "{{projectKnowledgeRegister.name}}", "project knowledge register")
		pairs = append(pairs, "{{projectKnowledgeRegister.ID}}", "project knowledge register")
	} else {
		// replacement for "{{projectKnowledgeRegister}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{projectKnowledgeRegister}}",
			actionlog.Subject(
				"project knowledge register",
				p.projectKnowledgeRegister.ID,
				p.projectKnowledgeRegister.Name,
			),
		)
		pairs = append(pairs, "{{projectKnowledgeRegister.name}}", fns(p.projectKnowledgeRegister.Name))
		pairs = append(pairs, "{{projectKnowledgeRegister.ID}}", fns(p.projectKnowledgeRegister.ID))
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
func (a *projectKnowledgeRegisterAction) String() string {
	var props = &projectKnowledgeRegisterActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *projectKnowledgeRegisterAction) ToAction() *actionlog.Action {
	resource := e.resource
	var resourceProjectID uint64
	var resourceRevisionID uint64
	if e.props != nil && e.props.projectKnowledgeRegister != nil {
		if r, ok := any(e.props.projectKnowledgeRegister).(actionlog.RbacResourcer); ok {
			resource = r.RbacResource()
		}

		// Attribute the event to the project owning the affected resource. This is
		// independent of the request scope, so the log stays filterable per project
		// on routes that carry no project.
		if r, ok := any(e.props.projectKnowledgeRegister).(actionlog.ProjectResourcer); ok {
			resourceProjectID = r.ProjectRef()
		}

		// Attribute the event to the revision owning (or assigned to) the affected
		// resource. Work items (RevisionResourcer) file against the chain root and
		// carry their own, independent revision assignment. Everything else already
		// denormalises the revision onto ProjectRef() -- every projects row is its
		// own revision, so whichever revision project row a resource lives under
		// already is one.
		if r, ok := any(e.props.projectKnowledgeRegister).(actionlog.RevisionResourcer); ok {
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

// ProjectKnowledgeRegisterActionSearch returns "system:project-knowledge-register.search" action
//
// This function is auto-generated.
func ProjectKnowledgeRegisterActionSearch(props ...*projectKnowledgeRegisterActionProps) *projectKnowledgeRegisterAction {
	a := &projectKnowledgeRegisterAction{
		timestamp: time.Now(),
		resource:  "system:project-knowledge-register",
		action:    "search",
		log:       "searched for knowledge register entries",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectKnowledgeRegisterActionLookup returns "system:project-knowledge-register.lookup" action
//
// This function is auto-generated.
func ProjectKnowledgeRegisterActionLookup(props ...*projectKnowledgeRegisterActionProps) *projectKnowledgeRegisterAction {
	a := &projectKnowledgeRegisterAction{
		timestamp: time.Now(),
		resource:  "system:project-knowledge-register",
		action:    "lookup",
		log:       "looked-up for a {{projectKnowledgeRegister}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectKnowledgeRegisterActionCreate returns "system:project-knowledge-register.create" action
//
// This function is auto-generated.
func ProjectKnowledgeRegisterActionCreate(props ...*projectKnowledgeRegisterActionProps) *projectKnowledgeRegisterAction {
	a := &projectKnowledgeRegisterAction{
		timestamp: time.Now(),
		resource:  "system:project-knowledge-register",
		action:    "create",
		log:       "created {{projectKnowledgeRegister}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectKnowledgeRegisterActionUpdate returns "system:project-knowledge-register.update" action
//
// This function is auto-generated.
func ProjectKnowledgeRegisterActionUpdate(props ...*projectKnowledgeRegisterActionProps) *projectKnowledgeRegisterAction {
	a := &projectKnowledgeRegisterAction{
		timestamp: time.Now(),
		resource:  "system:project-knowledge-register",
		action:    "update",
		log:       "updated {{projectKnowledgeRegister}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectKnowledgeRegisterActionDelete returns "system:project-knowledge-register.delete" action
//
// This function is auto-generated.
func ProjectKnowledgeRegisterActionDelete(props ...*projectKnowledgeRegisterActionProps) *projectKnowledgeRegisterAction {
	a := &projectKnowledgeRegisterAction{
		timestamp: time.Now(),
		resource:  "system:project-knowledge-register",
		action:    "delete",
		log:       "deleted {{projectKnowledgeRegister}}",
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

// ProjectKnowledgeRegisterErrGeneric returns "system:project-knowledge-register.generic" as *errors.Error
//
// This function is auto-generated.
func ProjectKnowledgeRegisterErrGeneric(mm ...*projectKnowledgeRegisterActionProps) *errors.Error {
	var p = &projectKnowledgeRegisterActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "system:project-knowledge-register"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectKnowledgeRegisterLogMetaKey{}, "{{err}}"),
		errors.Meta(projectKnowledgeRegisterPropsMetaKey{}, p),
		errors.Meta(projectKnowledgeRegisterSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-knowledge-register.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectKnowledgeRegisterErrNotFound returns "system:project-knowledge-register.notFound" as *errors.Error
//
// This function is auto-generated.
func ProjectKnowledgeRegisterErrNotFound(mm ...*projectKnowledgeRegisterActionProps) *errors.Error {
	var p = &projectKnowledgeRegisterActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("knowledge register entry not found", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "system:project-knowledge-register"),

		errors.Meta(projectKnowledgeRegisterPropsMetaKey{}, p),
		errors.Meta(projectKnowledgeRegisterSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-knowledge-register.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectKnowledgeRegisterErrInvalidID returns "system:project-knowledge-register.invalidID" as *errors.Error
//
// This function is auto-generated.
func ProjectKnowledgeRegisterErrInvalidID(mm ...*projectKnowledgeRegisterActionProps) *errors.Error {
	var p = &projectKnowledgeRegisterActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid ID", nil),

		errors.Meta("type", "invalidID"),
		errors.Meta("resource", "system:project-knowledge-register"),

		errors.Meta(projectKnowledgeRegisterPropsMetaKey{}, p),
		errors.Meta(projectKnowledgeRegisterSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-knowledge-register.errors.invalidID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectKnowledgeRegisterErrMissingProject returns "system:project-knowledge-register.missingProject" as *errors.Error
//
// This function is auto-generated.
func ProjectKnowledgeRegisterErrMissingProject(mm ...*projectKnowledgeRegisterActionProps) *errors.Error {
	var p = &projectKnowledgeRegisterActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("project is required", nil),

		errors.Meta("type", "missingProject"),
		errors.Meta("resource", "system:project-knowledge-register"),

		errors.Meta(projectKnowledgeRegisterPropsMetaKey{}, p),
		errors.Meta(projectKnowledgeRegisterSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-knowledge-register.errors.missingProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectKnowledgeRegisterErrOwnerNotMember returns "system:project-knowledge-register.ownerNotMember" as *errors.Error
//
// This function is auto-generated.
func ProjectKnowledgeRegisterErrOwnerNotMember(mm ...*projectKnowledgeRegisterActionProps) *errors.Error {
	var p = &projectKnowledgeRegisterActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("owner must be a member of this project", nil),

		errors.Meta("type", "ownerNotMember"),
		errors.Meta("resource", "system:project-knowledge-register"),

		errors.Meta(projectKnowledgeRegisterPropsMetaKey{}, p),
		errors.Meta(projectKnowledgeRegisterSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-knowledge-register.errors.ownerNotMember"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectKnowledgeRegisterErrKnowledgeBaseNotInProject returns "system:project-knowledge-register.knowledgeBaseNotInProject" as *errors.Error
//
// This function is auto-generated.
func ProjectKnowledgeRegisterErrKnowledgeBaseNotInProject(mm ...*projectKnowledgeRegisterActionProps) *errors.Error {
	var p = &projectKnowledgeRegisterActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the knowledge base must be one of this project's own", nil),

		errors.Meta("type", "knowledgeBaseNotInProject"),
		errors.Meta("resource", "system:project-knowledge-register"),

		errors.Meta(projectKnowledgeRegisterPropsMetaKey{}, p),
		errors.Meta(projectKnowledgeRegisterSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-knowledge-register.errors.knowledgeBaseNotInProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectKnowledgeRegisterErrStaleData returns "system:project-knowledge-register.staleData" as *errors.Error
//
// This function is auto-generated.
func ProjectKnowledgeRegisterErrStaleData(mm ...*projectKnowledgeRegisterActionProps) *errors.Error {
	var p = &projectKnowledgeRegisterActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("knowledge register entry was modified by someone else after you've opened it. Please refresh to see the latest updated version", nil),

		errors.Meta("type", "staleData"),
		errors.Meta("resource", "system:project-knowledge-register"),

		errors.Meta(projectKnowledgeRegisterPropsMetaKey{}, p),
		errors.Meta(projectKnowledgeRegisterSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-knowledge-register.errors.staleData"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectKnowledgeRegisterErrNotAllowedToCreate returns "system:project-knowledge-register.notAllowedToCreate" as *errors.Error
//
// This function is auto-generated.
func ProjectKnowledgeRegisterErrNotAllowedToCreate(mm ...*projectKnowledgeRegisterActionProps) *errors.Error {
	var p = &projectKnowledgeRegisterActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to create a knowledge register entry", nil),

		errors.Meta("type", "notAllowedToCreate"),
		errors.Meta("resource", "system:project-knowledge-register"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectKnowledgeRegisterLogMetaKey{}, "failed to create a knowledge register entry; insufficient permissions"),
		errors.Meta(projectKnowledgeRegisterPropsMetaKey{}, p),
		errors.Meta(projectKnowledgeRegisterSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-knowledge-register.errors.notAllowedToCreate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectKnowledgeRegisterErrNotAllowedToRead returns "system:project-knowledge-register.notAllowedToRead" as *errors.Error
//
// This function is auto-generated.
func ProjectKnowledgeRegisterErrNotAllowedToRead(mm ...*projectKnowledgeRegisterActionProps) *errors.Error {
	var p = &projectKnowledgeRegisterActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to read this knowledge register entry", nil),

		errors.Meta("type", "notAllowedToRead"),
		errors.Meta("resource", "system:project-knowledge-register"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectKnowledgeRegisterLogMetaKey{}, "failed to read {{projectKnowledgeRegister.name}}; insufficient permissions"),
		errors.Meta(projectKnowledgeRegisterPropsMetaKey{}, p),
		errors.Meta(projectKnowledgeRegisterSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-knowledge-register.errors.notAllowedToRead"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectKnowledgeRegisterErrNotAllowedToSearch returns "system:project-knowledge-register.notAllowedToSearch" as *errors.Error
//
// This function is auto-generated.
func ProjectKnowledgeRegisterErrNotAllowedToSearch(mm ...*projectKnowledgeRegisterActionProps) *errors.Error {
	var p = &projectKnowledgeRegisterActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to search or list knowledge register entries", nil),

		errors.Meta("type", "notAllowedToSearch"),
		errors.Meta("resource", "system:project-knowledge-register"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectKnowledgeRegisterLogMetaKey{}, "failed to search or list knowledge register entries; insufficient permissions"),
		errors.Meta(projectKnowledgeRegisterPropsMetaKey{}, p),
		errors.Meta(projectKnowledgeRegisterSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-knowledge-register.errors.notAllowedToSearch"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectKnowledgeRegisterErrNotAllowedToUpdate returns "system:project-knowledge-register.notAllowedToUpdate" as *errors.Error
//
// This function is auto-generated.
func ProjectKnowledgeRegisterErrNotAllowedToUpdate(mm ...*projectKnowledgeRegisterActionProps) *errors.Error {
	var p = &projectKnowledgeRegisterActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to update this knowledge register entry", nil),

		errors.Meta("type", "notAllowedToUpdate"),
		errors.Meta("resource", "system:project-knowledge-register"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectKnowledgeRegisterLogMetaKey{}, "failed to update {{projectKnowledgeRegister.name}}; insufficient permissions"),
		errors.Meta(projectKnowledgeRegisterPropsMetaKey{}, p),
		errors.Meta(projectKnowledgeRegisterSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-knowledge-register.errors.notAllowedToUpdate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectKnowledgeRegisterErrNotAllowedToDelete returns "system:project-knowledge-register.notAllowedToDelete" as *errors.Error
//
// This function is auto-generated.
func ProjectKnowledgeRegisterErrNotAllowedToDelete(mm ...*projectKnowledgeRegisterActionProps) *errors.Error {
	var p = &projectKnowledgeRegisterActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to delete this knowledge register entry", nil),

		errors.Meta("type", "notAllowedToDelete"),
		errors.Meta("resource", "system:project-knowledge-register"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectKnowledgeRegisterLogMetaKey{}, "failed to delete {{projectKnowledgeRegister.name}}; insufficient permissions"),
		errors.Meta(projectKnowledgeRegisterPropsMetaKey{}, p),
		errors.Meta(projectKnowledgeRegisterSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-knowledge-register.errors.notAllowedToDelete"),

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
func (svc projectKnowledgeRegister) recordAction(ctx context.Context, props *projectKnowledgeRegisterActionProps, actionFn func(...*projectKnowledgeRegisterActionProps) *projectKnowledgeRegisterAction, err error, diff ...any) error {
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
		if s, ok := m[projectKnowledgeRegisterSeverityMetaKey{}].(actionlog.Severity); ok {
			a.Severity = s
		}
		if log := m.AsString(projectKnowledgeRegisterLogMetaKey{}); log != "" {
			a.Description = props.Format(log, err)
		}

		if p, has := m[projectKnowledgeRegisterPropsMetaKey{}]; has {
			a.Meta = p.(*projectKnowledgeRegisterActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
