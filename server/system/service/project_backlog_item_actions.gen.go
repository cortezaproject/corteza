package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// system/service/project_backlog_item_actions.yaml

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
	projectBacklogItemActionProps struct {
		projectBacklogItem *types.ProjectBacklogItem
		new                *types.ProjectBacklogItem
		update             *types.ProjectBacklogItem
		filter             *types.ProjectBacklogItemFilter
		diff               []*revisions.Change
		old                json.RawMessage
		before             any

		// the ID reserved by begin, and when it was
		actionID uint64
		beganAt  time.Time
	}

	projectBacklogItemAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *projectBacklogItemActionProps
	}

	projectBacklogItemLogMetaKey      struct{}
	projectBacklogItemPropsMetaKey    struct{}
	projectBacklogItemSeverityMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setProjectBacklogItem updates projectBacklogItemActionProps's projectBacklogItem
//
// This function is auto-generated.
func (p *projectBacklogItemActionProps) setProjectBacklogItem(projectBacklogItem *types.ProjectBacklogItem) *projectBacklogItemActionProps {
	p.projectBacklogItem = projectBacklogItem
	return p
}

// setNew updates projectBacklogItemActionProps's new
//
// This function is auto-generated.
func (p *projectBacklogItemActionProps) setNew(new *types.ProjectBacklogItem) *projectBacklogItemActionProps {
	p.new = new
	return p
}

// setUpdate updates projectBacklogItemActionProps's update
//
// This function is auto-generated.
func (p *projectBacklogItemActionProps) setUpdate(update *types.ProjectBacklogItem) *projectBacklogItemActionProps {
	p.update = update
	return p
}

// setFilter updates projectBacklogItemActionProps's filter
//
// This function is auto-generated.
func (p *projectBacklogItemActionProps) setFilter(filter *types.ProjectBacklogItemFilter) *projectBacklogItemActionProps {
	p.filter = filter
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *projectBacklogItemActionProps) setDiff(diff []*revisions.Change) *projectBacklogItemActionProps {
	p.diff = diff
	return p
}

// begin reserves the ID of the action these props describe, before what it
// causes runs: the returned context runs that, with the action as its parent.
// The action is logged at the time it began, ahead of what it caused.
//
// This function is auto-generated.
func (p *projectBacklogItemActionProps) begin(ctx context.Context) context.Context {
	ctx, p.actionID = actionlog.Begin(ctx)
	p.beganAt = time.Now()
	return ctx
}

// setOld stores the JSON snapshot of the resource before the update, in the
// shape the action log diffs it.
//
// This function is auto-generated.
func (p *projectBacklogItemActionProps) setOld(v any) *projectBacklogItemActionProps {
	p.old, _ = json.Marshal(actionlog.LoggedState(v))
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *projectBacklogItemActionProps) setBefore(v any) *projectBacklogItemActionProps {
	p.before = v
	return p
}

// Serialize converts projectBacklogItemActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p projectBacklogItemActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.projectBacklogItem != nil {
		m.Set("projectBacklogItem.title", p.projectBacklogItem.Title, true)
		m.Set("projectBacklogItem.ID", p.projectBacklogItem.ID, true)
	}
	if p.new != nil {
		m.Set("new.title", p.new.Title, true)
		m.Set("new.ID", p.new.ID, true)
	}
	if p.update != nil {
		m.Set("update.title", p.update.Title, true)
		m.Set("update.ID", p.update.ID, true)
	}
	if p.filter != nil {
	}

	return m
}

// tr translates string and replaces meta value placeholder with values
//
// This function is auto-generated.
func (p projectBacklogItemActionProps) Format(in string, err error) string {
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

	if p.projectBacklogItem != nil {
		// replacement for "{{projectBacklogItem}}" (in order how fields are defined)
		pairs = append(
			pairs,
			"{{projectBacklogItem}}",
			fns(
				p.projectBacklogItem.Title,
				p.projectBacklogItem.ID,
			),
		)
		pairs = append(pairs, "{{projectBacklogItem.title}}", fns(p.projectBacklogItem.Title))
		pairs = append(pairs, "{{projectBacklogItem.ID}}", fns(p.projectBacklogItem.ID))
	}

	if p.new != nil {
		// replacement for "{{new}}" (in order how fields are defined)
		pairs = append(
			pairs,
			"{{new}}",
			fns(
				p.new.Title,
				p.new.ID,
			),
		)
		pairs = append(pairs, "{{new.title}}", fns(p.new.Title))
		pairs = append(pairs, "{{new.ID}}", fns(p.new.ID))
	}

	if p.update != nil {
		// replacement for "{{update}}" (in order how fields are defined)
		pairs = append(
			pairs,
			"{{update}}",
			fns(
				p.update.Title,
				p.update.ID,
			),
		)
		pairs = append(pairs, "{{update.title}}", fns(p.update.Title))
		pairs = append(pairs, "{{update.ID}}", fns(p.update.ID))
	}

	if p.filter != nil {
		// replacement for "{{filter}}" (in order how fields are defined)
		pairs = append(
			pairs,
			"{{filter}}",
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
func (a *projectBacklogItemAction) String() string {
	var props = &projectBacklogItemActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *projectBacklogItemAction) ToAction() *actionlog.Action {
	resource := e.resource
	var resourceProjectID uint64
	var resourceRevisionID uint64
	if e.props != nil && e.props.projectBacklogItem != nil {
		if r, ok := any(e.props.projectBacklogItem).(actionlog.RbacResourcer); ok {
			resource = r.RbacResource()
		}

		// Attribute the event to the project owning the affected resource. This is
		// independent of the request scope, so the log stays filterable per project
		// on routes that carry no project.
		if r, ok := any(e.props.projectBacklogItem).(actionlog.ProjectResourcer); ok {
			resourceProjectID = r.ProjectRef()
		}

		// Attribute the event to the revision owning (or assigned to) the affected
		// resource. Work items (RevisionResourcer) file against the chain root and
		// carry their own, independent revision assignment. Everything else already
		// denormalises the revision onto ProjectRef() -- every projects row is its
		// own revision, so whichever revision project row a resource lives under
		// already is one.
		if r, ok := any(e.props.projectBacklogItem).(actionlog.RevisionResourcer); ok {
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

// ProjectBacklogItemActionSearch returns "system:project-backlog-item.search" action
//
// This function is auto-generated.
func ProjectBacklogItemActionSearch(props ...*projectBacklogItemActionProps) *projectBacklogItemAction {
	a := &projectBacklogItemAction{
		timestamp: time.Now(),
		resource:  "system:project-backlog-item",
		action:    "search",
		log:       "searched for project backlog items",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectBacklogItemActionLookup returns "system:project-backlog-item.lookup" action
//
// This function is auto-generated.
func ProjectBacklogItemActionLookup(props ...*projectBacklogItemActionProps) *projectBacklogItemAction {
	a := &projectBacklogItemAction{
		timestamp: time.Now(),
		resource:  "system:project-backlog-item",
		action:    "lookup",
		log:       "looked-up for a {{projectBacklogItem}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectBacklogItemActionCreate returns "system:project-backlog-item.create" action
//
// This function is auto-generated.
func ProjectBacklogItemActionCreate(props ...*projectBacklogItemActionProps) *projectBacklogItemAction {
	a := &projectBacklogItemAction{
		timestamp: time.Now(),
		resource:  "system:project-backlog-item",
		action:    "create",
		log:       "created {{projectBacklogItem}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectBacklogItemActionUpdate returns "system:project-backlog-item.update" action
//
// This function is auto-generated.
func ProjectBacklogItemActionUpdate(props ...*projectBacklogItemActionProps) *projectBacklogItemAction {
	a := &projectBacklogItemAction{
		timestamp: time.Now(),
		resource:  "system:project-backlog-item",
		action:    "update",
		log:       "updated {{projectBacklogItem}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectBacklogItemActionDelete returns "system:project-backlog-item.delete" action
//
// This function is auto-generated.
func ProjectBacklogItemActionDelete(props ...*projectBacklogItemActionProps) *projectBacklogItemAction {
	a := &projectBacklogItemAction{
		timestamp: time.Now(),
		resource:  "system:project-backlog-item",
		action:    "delete",
		log:       "deleted {{projectBacklogItem}}",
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

// ProjectBacklogItemErrGeneric returns "system:project-backlog-item.generic" as *errors.Error
//
// This function is auto-generated.
func ProjectBacklogItemErrGeneric(mm ...*projectBacklogItemActionProps) *errors.Error {
	var p = &projectBacklogItemActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "system:project-backlog-item"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectBacklogItemLogMetaKey{}, "{{err}}"),
		errors.Meta(projectBacklogItemPropsMetaKey{}, p),
		errors.Meta(projectBacklogItemSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-backlog-item.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectBacklogItemErrNotFound returns "system:project-backlog-item.notFound" as *errors.Error
//
// This function is auto-generated.
func ProjectBacklogItemErrNotFound(mm ...*projectBacklogItemActionProps) *errors.Error {
	var p = &projectBacklogItemActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("project backlog item not found", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "system:project-backlog-item"),

		errors.Meta(projectBacklogItemPropsMetaKey{}, p),
		errors.Meta(projectBacklogItemSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-backlog-item.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectBacklogItemErrInvalidID returns "system:project-backlog-item.invalidID" as *errors.Error
//
// This function is auto-generated.
func ProjectBacklogItemErrInvalidID(mm ...*projectBacklogItemActionProps) *errors.Error {
	var p = &projectBacklogItemActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid ID", nil),

		errors.Meta("type", "invalidID"),
		errors.Meta("resource", "system:project-backlog-item"),

		errors.Meta(projectBacklogItemPropsMetaKey{}, p),
		errors.Meta(projectBacklogItemSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-backlog-item.errors.invalidID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectBacklogItemErrMissingProject returns "system:project-backlog-item.missingProject" as *errors.Error
//
// This function is auto-generated.
func ProjectBacklogItemErrMissingProject(mm ...*projectBacklogItemActionProps) *errors.Error {
	var p = &projectBacklogItemActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("project is required", nil),

		errors.Meta("type", "missingProject"),
		errors.Meta("resource", "system:project-backlog-item"),

		errors.Meta(projectBacklogItemPropsMetaKey{}, p),
		errors.Meta(projectBacklogItemSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-backlog-item.errors.missingProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectBacklogItemErrMissingEvent returns "system:project-backlog-item.missingEvent" as *errors.Error
//
// This function is auto-generated.
func ProjectBacklogItemErrMissingEvent(mm ...*projectBacklogItemActionProps) *errors.Error {
	var p = &projectBacklogItemActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("parent category item is required", nil),

		errors.Meta("type", "missingEvent"),
		errors.Meta("resource", "system:project-backlog-item"),

		errors.Meta(projectBacklogItemPropsMetaKey{}, p),
		errors.Meta(projectBacklogItemSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-backlog-item.errors.missingEvent"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectBacklogItemErrInvalidCategory returns "system:project-backlog-item.invalidCategory" as *errors.Error
//
// This function is auto-generated.
func ProjectBacklogItemErrInvalidCategory(mm ...*projectBacklogItemActionProps) *errors.Error {
	var p = &projectBacklogItemActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("category must be one of incident, task, feature, privacy, review", nil),

		errors.Meta("type", "invalidCategory"),
		errors.Meta("resource", "system:project-backlog-item"),

		errors.Meta(projectBacklogItemPropsMetaKey{}, p),
		errors.Meta(projectBacklogItemSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-backlog-item.errors.invalidCategory"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectBacklogItemErrInvalidRevision returns "system:project-backlog-item.invalidRevision" as *errors.Error
//
// This function is auto-generated.
func ProjectBacklogItemErrInvalidRevision(mm ...*projectBacklogItemActionProps) *errors.Error {
	var p = &projectBacklogItemActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("revision does not belong to this project's revision chain", nil),

		errors.Meta("type", "invalidRevision"),
		errors.Meta("resource", "system:project-backlog-item"),

		errors.Meta(projectBacklogItemPropsMetaKey{}, p),
		errors.Meta(projectBacklogItemSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-backlog-item.errors.invalidRevision"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectBacklogItemErrStaleData returns "system:project-backlog-item.staleData" as *errors.Error
//
// This function is auto-generated.
func ProjectBacklogItemErrStaleData(mm ...*projectBacklogItemActionProps) *errors.Error {
	var p = &projectBacklogItemActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("project backlog item was modified by someone else after you've opened it. Please refresh to see the latest updated version", nil),

		errors.Meta("type", "staleData"),
		errors.Meta("resource", "system:project-backlog-item"),

		errors.Meta(projectBacklogItemPropsMetaKey{}, p),
		errors.Meta(projectBacklogItemSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-backlog-item.errors.staleData"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectBacklogItemErrNotAllowedToCreate returns "system:project-backlog-item.notAllowedToCreate" as *errors.Error
//
// This function is auto-generated.
func ProjectBacklogItemErrNotAllowedToCreate(mm ...*projectBacklogItemActionProps) *errors.Error {
	var p = &projectBacklogItemActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to create a project backlog item", nil),

		errors.Meta("type", "notAllowedToCreate"),
		errors.Meta("resource", "system:project-backlog-item"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectBacklogItemLogMetaKey{}, "failed to create a project backlog item; insufficient permissions"),
		errors.Meta(projectBacklogItemPropsMetaKey{}, p),
		errors.Meta(projectBacklogItemSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-backlog-item.errors.notAllowedToCreate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectBacklogItemErrNotAllowedToRead returns "system:project-backlog-item.notAllowedToRead" as *errors.Error
//
// This function is auto-generated.
func ProjectBacklogItemErrNotAllowedToRead(mm ...*projectBacklogItemActionProps) *errors.Error {
	var p = &projectBacklogItemActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to read this project backlog item", nil),

		errors.Meta("type", "notAllowedToRead"),
		errors.Meta("resource", "system:project-backlog-item"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectBacklogItemLogMetaKey{}, "failed to read {{projectBacklogItem.title}}; insufficient permissions"),
		errors.Meta(projectBacklogItemPropsMetaKey{}, p),
		errors.Meta(projectBacklogItemSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-backlog-item.errors.notAllowedToRead"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectBacklogItemErrNotAllowedToSearch returns "system:project-backlog-item.notAllowedToSearch" as *errors.Error
//
// This function is auto-generated.
func ProjectBacklogItemErrNotAllowedToSearch(mm ...*projectBacklogItemActionProps) *errors.Error {
	var p = &projectBacklogItemActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to search or list project backlog items", nil),

		errors.Meta("type", "notAllowedToSearch"),
		errors.Meta("resource", "system:project-backlog-item"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectBacklogItemLogMetaKey{}, "failed to search or list project backlog items; insufficient permissions"),
		errors.Meta(projectBacklogItemPropsMetaKey{}, p),
		errors.Meta(projectBacklogItemSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-backlog-item.errors.notAllowedToSearch"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectBacklogItemErrNotAllowedToUpdate returns "system:project-backlog-item.notAllowedToUpdate" as *errors.Error
//
// This function is auto-generated.
func ProjectBacklogItemErrNotAllowedToUpdate(mm ...*projectBacklogItemActionProps) *errors.Error {
	var p = &projectBacklogItemActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to update this project backlog item", nil),

		errors.Meta("type", "notAllowedToUpdate"),
		errors.Meta("resource", "system:project-backlog-item"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectBacklogItemLogMetaKey{}, "failed to update {{projectBacklogItem.title}}; insufficient permissions"),
		errors.Meta(projectBacklogItemPropsMetaKey{}, p),
		errors.Meta(projectBacklogItemSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-backlog-item.errors.notAllowedToUpdate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectBacklogItemErrNotAllowedToDelete returns "system:project-backlog-item.notAllowedToDelete" as *errors.Error
//
// This function is auto-generated.
func ProjectBacklogItemErrNotAllowedToDelete(mm ...*projectBacklogItemActionProps) *errors.Error {
	var p = &projectBacklogItemActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to delete this project backlog item", nil),

		errors.Meta("type", "notAllowedToDelete"),
		errors.Meta("resource", "system:project-backlog-item"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectBacklogItemLogMetaKey{}, "failed to delete {{projectBacklogItem.title}}; insufficient permissions"),
		errors.Meta(projectBacklogItemPropsMetaKey{}, p),
		errors.Meta(projectBacklogItemSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-backlog-item.errors.notAllowedToDelete"),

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
func (svc projectBacklogItem) recordAction(ctx context.Context, props *projectBacklogItemActionProps, actionFn func(...*projectBacklogItemActionProps) *projectBacklogItemAction, err error, diff ...any) error {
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
		if s, ok := m[projectBacklogItemSeverityMetaKey{}].(actionlog.Severity); ok {
			a.Severity = s
		}
		if log := m.AsString(projectBacklogItemLogMetaKey{}); log != "" {
			a.Description = props.Format(log, err)
		}

		if p, has := m[projectBacklogItemPropsMetaKey{}]; has {
			a.Meta = p.(*projectBacklogItemActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
