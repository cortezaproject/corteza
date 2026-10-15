package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// system/service/project_personal_data_group_actions.yaml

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
	projectPersonalDataGroupActionProps struct {
		projectPersonalDataGroup *types.ProjectPersonalDataGroup
		new                      *types.ProjectPersonalDataGroup
		update                   *types.ProjectPersonalDataGroup
		search                   *types.ProjectPersonalDataGroupFilter
		diff                     []*revisions.Change
		old                      json.RawMessage
		before                   any
	}

	projectPersonalDataGroupAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *projectPersonalDataGroupActionProps
	}

	projectPersonalDataGroupLogMetaKey   struct{}
	projectPersonalDataGroupPropsMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setProjectPersonalDataGroup updates projectPersonalDataGroupActionProps's projectPersonalDataGroup
//
// This function is auto-generated.
func (p *projectPersonalDataGroupActionProps) setProjectPersonalDataGroup(projectPersonalDataGroup *types.ProjectPersonalDataGroup) *projectPersonalDataGroupActionProps {
	p.projectPersonalDataGroup = projectPersonalDataGroup
	return p
}

// setNew updates projectPersonalDataGroupActionProps's new
//
// This function is auto-generated.
func (p *projectPersonalDataGroupActionProps) setNew(new *types.ProjectPersonalDataGroup) *projectPersonalDataGroupActionProps {
	p.new = new
	return p
}

// setUpdate updates projectPersonalDataGroupActionProps's update
//
// This function is auto-generated.
func (p *projectPersonalDataGroupActionProps) setUpdate(update *types.ProjectPersonalDataGroup) *projectPersonalDataGroupActionProps {
	p.update = update
	return p
}

// setSearch updates projectPersonalDataGroupActionProps's search
//
// This function is auto-generated.
func (p *projectPersonalDataGroupActionProps) setSearch(search *types.ProjectPersonalDataGroupFilter) *projectPersonalDataGroupActionProps {
	p.search = search
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *projectPersonalDataGroupActionProps) setDiff(diff []*revisions.Change) *projectPersonalDataGroupActionProps {
	p.diff = diff
	return p
}

// setOld stores the full JSON snapshot of the resource before the update.
//
// This function is auto-generated.
func (p *projectPersonalDataGroupActionProps) setOld(v any) *projectPersonalDataGroupActionProps {
	p.old, _ = json.Marshal(v)
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *projectPersonalDataGroupActionProps) setBefore(v any) *projectPersonalDataGroupActionProps {
	p.before = v
	return p
}

// Serialize converts projectPersonalDataGroupActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p projectPersonalDataGroupActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.projectPersonalDataGroup != nil {
		m.Set("projectPersonalDataGroup.name", p.projectPersonalDataGroup.Name, true)
		m.Set("projectPersonalDataGroup.ID", p.projectPersonalDataGroup.ID, true)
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
func (p projectPersonalDataGroupActionProps) Format(in string, err error) string {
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

	if p.projectPersonalDataGroup != nil {
		// replacement for "{{projectPersonalDataGroup}}" (in order how fields are defined)
		pairs = append(
			pairs,
			"{{projectPersonalDataGroup}}",
			fns(
				p.projectPersonalDataGroup.Name,
				p.projectPersonalDataGroup.ID,
			),
		)
		pairs = append(pairs, "{{projectPersonalDataGroup.name}}", fns(p.projectPersonalDataGroup.Name))
		pairs = append(pairs, "{{projectPersonalDataGroup.ID}}", fns(p.projectPersonalDataGroup.ID))
	}

	if p.new != nil {
		// replacement for "{{new}}" (in order how fields are defined)
		pairs = append(
			pairs,
			"{{new}}",
			fns(
				p.new.Name,
				p.new.ID,
			),
		)
		pairs = append(pairs, "{{new.name}}", fns(p.new.Name))
		pairs = append(pairs, "{{new.ID}}", fns(p.new.ID))
	}

	if p.update != nil {
		// replacement for "{{update}}" (in order how fields are defined)
		pairs = append(
			pairs,
			"{{update}}",
			fns(
				p.update.Name,
				p.update.ID,
			),
		)
		pairs = append(pairs, "{{update.name}}", fns(p.update.Name))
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
func (a *projectPersonalDataGroupAction) String() string {
	var props = &projectPersonalDataGroupActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *projectPersonalDataGroupAction) ToAction() *actionlog.Action {
	resource := e.resource
	var resourceProjectID uint64
	var resourceRevisionID uint64
	if e.props != nil && e.props.projectPersonalDataGroup != nil {
		if r, ok := any(e.props.projectPersonalDataGroup).(actionlog.RbacResourcer); ok {
			resource = r.RbacResource()
		}

		// Attribute the event to the project owning the affected resource. This is
		// independent of the request scope, so the log stays filterable per project
		// on routes that carry no project.
		if r, ok := any(e.props.projectPersonalDataGroup).(actionlog.ProjectResourcer); ok {
			resourceProjectID = r.ProjectRef()
		}

		// Attribute the event to the revision owning (or assigned to) the affected
		// resource. Work items (RevisionResourcer) file against the chain root and
		// carry their own, independent revision assignment. Everything else already
		// denormalises the revision onto ProjectRef() -- every projects row is its
		// own revision, so whichever revision project row a resource lives under
		// already is one.
		if r, ok := any(e.props.projectPersonalDataGroup).(actionlog.RevisionResourcer); ok {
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

// ProjectPersonalDataGroupActionSearch returns "system:project-personal-data-group.search" action
//
// This function is auto-generated.
func ProjectPersonalDataGroupActionSearch(props ...*projectPersonalDataGroupActionProps) *projectPersonalDataGroupAction {
	a := &projectPersonalDataGroupAction{
		timestamp: time.Now(),
		resource:  "system:project-personal-data-group",
		action:    "search",
		log:       "searched for personal data field groups",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectPersonalDataGroupActionLookup returns "system:project-personal-data-group.lookup" action
//
// This function is auto-generated.
func ProjectPersonalDataGroupActionLookup(props ...*projectPersonalDataGroupActionProps) *projectPersonalDataGroupAction {
	a := &projectPersonalDataGroupAction{
		timestamp: time.Now(),
		resource:  "system:project-personal-data-group",
		action:    "lookup",
		log:       "looked-up for a {{projectPersonalDataGroup}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectPersonalDataGroupActionCreate returns "system:project-personal-data-group.create" action
//
// This function is auto-generated.
func ProjectPersonalDataGroupActionCreate(props ...*projectPersonalDataGroupActionProps) *projectPersonalDataGroupAction {
	a := &projectPersonalDataGroupAction{
		timestamp: time.Now(),
		resource:  "system:project-personal-data-group",
		action:    "create",
		log:       "created {{projectPersonalDataGroup}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectPersonalDataGroupActionUpdate returns "system:project-personal-data-group.update" action
//
// This function is auto-generated.
func ProjectPersonalDataGroupActionUpdate(props ...*projectPersonalDataGroupActionProps) *projectPersonalDataGroupAction {
	a := &projectPersonalDataGroupAction{
		timestamp: time.Now(),
		resource:  "system:project-personal-data-group",
		action:    "update",
		log:       "updated {{projectPersonalDataGroup}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectPersonalDataGroupActionDelete returns "system:project-personal-data-group.delete" action
//
// This function is auto-generated.
func ProjectPersonalDataGroupActionDelete(props ...*projectPersonalDataGroupActionProps) *projectPersonalDataGroupAction {
	a := &projectPersonalDataGroupAction{
		timestamp: time.Now(),
		resource:  "system:project-personal-data-group",
		action:    "delete",
		log:       "deleted {{projectPersonalDataGroup}}",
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

// ProjectPersonalDataGroupErrGeneric returns "system:project-personal-data-group.generic" as *errors.Error
//
// This function is auto-generated.
func ProjectPersonalDataGroupErrGeneric(mm ...*projectPersonalDataGroupActionProps) *errors.Error {
	var p = &projectPersonalDataGroupActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "system:project-personal-data-group"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectPersonalDataGroupLogMetaKey{}, "{err}"),
		errors.Meta(projectPersonalDataGroupPropsMetaKey{}, p),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-personal-data-group.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPersonalDataGroupErrNotFound returns "system:project-personal-data-group.notFound" as *errors.Error
//
// This function is auto-generated.
func ProjectPersonalDataGroupErrNotFound(mm ...*projectPersonalDataGroupActionProps) *errors.Error {
	var p = &projectPersonalDataGroupActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("personal data field group not found", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "system:project-personal-data-group"),

		errors.Meta(projectPersonalDataGroupPropsMetaKey{}, p),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-personal-data-group.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPersonalDataGroupErrInvalidID returns "system:project-personal-data-group.invalidID" as *errors.Error
//
// This function is auto-generated.
func ProjectPersonalDataGroupErrInvalidID(mm ...*projectPersonalDataGroupActionProps) *errors.Error {
	var p = &projectPersonalDataGroupActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid ID", nil),

		errors.Meta("type", "invalidID"),
		errors.Meta("resource", "system:project-personal-data-group"),

		errors.Meta(projectPersonalDataGroupPropsMetaKey{}, p),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-personal-data-group.errors.invalidID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPersonalDataGroupErrMissingProject returns "system:project-personal-data-group.missingProject" as *errors.Error
//
// This function is auto-generated.
func ProjectPersonalDataGroupErrMissingProject(mm ...*projectPersonalDataGroupActionProps) *errors.Error {
	var p = &projectPersonalDataGroupActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("project is required", nil),

		errors.Meta("type", "missingProject"),
		errors.Meta("resource", "system:project-personal-data-group"),

		errors.Meta(projectPersonalDataGroupPropsMetaKey{}, p),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-personal-data-group.errors.missingProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPersonalDataGroupErrStaleData returns "system:project-personal-data-group.staleData" as *errors.Error
//
// This function is auto-generated.
func ProjectPersonalDataGroupErrStaleData(mm ...*projectPersonalDataGroupActionProps) *errors.Error {
	var p = &projectPersonalDataGroupActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("personal data field group was modified by someone else after you've opened it. Please refresh to see the latest updated version", nil),

		errors.Meta("type", "staleData"),
		errors.Meta("resource", "system:project-personal-data-group"),

		errors.Meta(projectPersonalDataGroupPropsMetaKey{}, p),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-personal-data-group.errors.staleData"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPersonalDataGroupErrNotAllowedToCreate returns "system:project-personal-data-group.notAllowedToCreate" as *errors.Error
//
// This function is auto-generated.
func ProjectPersonalDataGroupErrNotAllowedToCreate(mm ...*projectPersonalDataGroupActionProps) *errors.Error {
	var p = &projectPersonalDataGroupActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to create a personal data field group", nil),

		errors.Meta("type", "notAllowedToCreate"),
		errors.Meta("resource", "system:project-personal-data-group"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectPersonalDataGroupLogMetaKey{}, "failed to create a personal data field group; insufficient permissions"),
		errors.Meta(projectPersonalDataGroupPropsMetaKey{}, p),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-personal-data-group.errors.notAllowedToCreate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPersonalDataGroupErrNotAllowedToRead returns "system:project-personal-data-group.notAllowedToRead" as *errors.Error
//
// This function is auto-generated.
func ProjectPersonalDataGroupErrNotAllowedToRead(mm ...*projectPersonalDataGroupActionProps) *errors.Error {
	var p = &projectPersonalDataGroupActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to read this personal data field group", nil),

		errors.Meta("type", "notAllowedToRead"),
		errors.Meta("resource", "system:project-personal-data-group"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectPersonalDataGroupLogMetaKey{}, "failed to read {{projectPersonalDataGroup.name}}; insufficient permissions"),
		errors.Meta(projectPersonalDataGroupPropsMetaKey{}, p),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-personal-data-group.errors.notAllowedToRead"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPersonalDataGroupErrNotAllowedToSearch returns "system:project-personal-data-group.notAllowedToSearch" as *errors.Error
//
// This function is auto-generated.
func ProjectPersonalDataGroupErrNotAllowedToSearch(mm ...*projectPersonalDataGroupActionProps) *errors.Error {
	var p = &projectPersonalDataGroupActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to search or list personal data field groups", nil),

		errors.Meta("type", "notAllowedToSearch"),
		errors.Meta("resource", "system:project-personal-data-group"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectPersonalDataGroupLogMetaKey{}, "failed to search or list personal data field groups; insufficient permissions"),
		errors.Meta(projectPersonalDataGroupPropsMetaKey{}, p),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-personal-data-group.errors.notAllowedToSearch"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPersonalDataGroupErrNotAllowedToUpdate returns "system:project-personal-data-group.notAllowedToUpdate" as *errors.Error
//
// This function is auto-generated.
func ProjectPersonalDataGroupErrNotAllowedToUpdate(mm ...*projectPersonalDataGroupActionProps) *errors.Error {
	var p = &projectPersonalDataGroupActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to update this personal data field group", nil),

		errors.Meta("type", "notAllowedToUpdate"),
		errors.Meta("resource", "system:project-personal-data-group"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectPersonalDataGroupLogMetaKey{}, "failed to update {{projectPersonalDataGroup.name}}; insufficient permissions"),
		errors.Meta(projectPersonalDataGroupPropsMetaKey{}, p),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-personal-data-group.errors.notAllowedToUpdate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPersonalDataGroupErrNotAllowedToDelete returns "system:project-personal-data-group.notAllowedToDelete" as *errors.Error
//
// This function is auto-generated.
func ProjectPersonalDataGroupErrNotAllowedToDelete(mm ...*projectPersonalDataGroupActionProps) *errors.Error {
	var p = &projectPersonalDataGroupActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to delete this personal data field group", nil),

		errors.Meta("type", "notAllowedToDelete"),
		errors.Meta("resource", "system:project-personal-data-group"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectPersonalDataGroupLogMetaKey{}, "failed to delete {{projectPersonalDataGroup.name}}; insufficient permissions"),
		errors.Meta(projectPersonalDataGroupPropsMetaKey{}, p),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-personal-data-group.errors.notAllowedToDelete"),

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
func (svc projectPersonalDataGroup) recordAction(ctx context.Context, props *projectPersonalDataGroupActionProps, actionFn func(...*projectPersonalDataGroupActionProps) *projectPersonalDataGroupAction, err error, diff ...any) error {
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
		a.Description = props.Format(m.AsString(projectPersonalDataGroupLogMetaKey{}), err)

		if p, has := m[projectPersonalDataGroupPropsMetaKey{}]; has {
			a.Meta = p.(*projectPersonalDataGroupActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
