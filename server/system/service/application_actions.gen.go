package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// system/service/application_actions.yaml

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
	applicationActionProps struct {
		application *types.Application
		new         *types.Application
		update      *types.Application
		filter      *types.ApplicationFilter
		diff        []*revisions.Change
		old         json.RawMessage
		before      any

		// the ID reserved by begin, and when it was
		actionID uint64
		beganAt  time.Time
	}

	applicationAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *applicationActionProps
	}

	applicationLogMetaKey      struct{}
	applicationPropsMetaKey    struct{}
	applicationSeverityMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setApplication updates applicationActionProps's application
//
// This function is auto-generated.
func (p *applicationActionProps) setApplication(application *types.Application) *applicationActionProps {
	p.application = application
	return p
}

// setNew updates applicationActionProps's new
//
// This function is auto-generated.
func (p *applicationActionProps) setNew(new *types.Application) *applicationActionProps {
	p.new = new
	return p
}

// setUpdate updates applicationActionProps's update
//
// This function is auto-generated.
func (p *applicationActionProps) setUpdate(update *types.Application) *applicationActionProps {
	p.update = update
	return p
}

// setFilter updates applicationActionProps's filter
//
// This function is auto-generated.
func (p *applicationActionProps) setFilter(filter *types.ApplicationFilter) *applicationActionProps {
	p.filter = filter
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *applicationActionProps) setDiff(diff []*revisions.Change) *applicationActionProps {
	p.diff = diff
	return p
}

// begin reserves the ID of the action these props describe, before what it
// causes runs: the returned context runs that, with the action as its parent.
// The action is logged at the time it began, ahead of what it caused.
//
// This function is auto-generated.
func (p *applicationActionProps) begin(ctx context.Context) context.Context {
	ctx, p.actionID = actionlog.Begin(ctx)
	p.beganAt = time.Now()
	return ctx
}

// setOld stores the JSON snapshot of the resource before the update, in the
// shape the action log diffs it.
//
// This function is auto-generated.
func (p *applicationActionProps) setOld(v any) *applicationActionProps {
	p.old, _ = json.Marshal(actionlog.LoggedState(v))
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *applicationActionProps) setBefore(v any) *applicationActionProps {
	p.before = v
	return p
}

// Serialize converts applicationActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p applicationActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.application != nil {
		m.Set("application.name", p.application.Name, true)
		m.Set("application.ID", p.application.ID, true)
	}
	if p.new != nil {
		m.Set("new.name", p.new.Name, true)
		m.Set("new.ID", p.new.ID, true)
	}
	if p.update != nil {
		m.Set("update.name", p.update.Name, true)
		m.Set("update.ID", p.update.ID, true)
	}
	if p.filter != nil {
		m.Set("filter.query", p.filter.Query, true)
		m.Set("filter.name", p.filter.Name, true)
		m.Set("filter.deleted", p.filter.Deleted, true)
		m.Set("filter.sort", p.filter.Sort, true)
	}

	return m
}

// tr translates string and replaces meta value placeholder with values
//
// This function is auto-generated.
func (p applicationActionProps) Format(in string, err error) string {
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

	if p.application == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{application}}", "application")
		pairs = append(pairs, "{{application.name}}", "application")
		pairs = append(pairs, "{{application.ID}}", "application")
	} else {
		// replacement for "{{application}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{application}}",
			actionlog.Subject(
				"application",
				p.application.ID,
				p.application.Name,
			),
		)
		pairs = append(pairs, "{{application.name}}", fns(p.application.Name))
		pairs = append(pairs, "{{application.ID}}", fns(p.application.ID))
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

	if p.filter == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{filter}}", "filter")
		pairs = append(pairs, "{{filter.query}}", "filter")
		pairs = append(pairs, "{{filter.name}}", "filter")
		pairs = append(pairs, "{{filter.deleted}}", "filter")
		pairs = append(pairs, "{{filter.sort}}", "filter")
	} else {
		// replacement for "{{filter}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{filter}}",
			actionlog.Subject(
				"filter",
				p.filter.Query,
				p.filter.Name,
				p.filter.Deleted,
				p.filter.Sort,
			),
		)
		pairs = append(pairs, "{{filter.query}}", fns(p.filter.Query))
		pairs = append(pairs, "{{filter.name}}", fns(p.filter.Name))
		pairs = append(pairs, "{{filter.deleted}}", fns(p.filter.Deleted))
		pairs = append(pairs, "{{filter.sort}}", fns(p.filter.Sort))
	}
	return strings.NewReplacer(pairs...).Replace(in)
}

// *********************************************************************************************************************
// *********************************************************************************************************************
// Action methods

// String returns loggable description as string
//
// This function is auto-generated.
func (a *applicationAction) String() string {
	var props = &applicationActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *applicationAction) ToAction() *actionlog.Action {
	resource := e.resource
	var resourceProjectID uint64
	var resourceRevisionID uint64
	if e.props != nil && e.props.application != nil {
		if r, ok := any(e.props.application).(actionlog.RbacResourcer); ok {
			resource = r.RbacResource()
		}

		// Attribute the event to the project owning the affected resource. This is
		// independent of the request scope, so the log stays filterable per project
		// on routes that carry no project.
		if r, ok := any(e.props.application).(actionlog.ProjectResourcer); ok {
			resourceProjectID = r.ProjectRef()
		}

		// Attribute the event to the revision owning (or assigned to) the affected
		// resource. Work items (RevisionResourcer) file against the chain root and
		// carry their own, independent revision assignment. Everything else already
		// denormalises the revision onto ProjectRef() -- every projects row is its
		// own revision, so whichever revision project row a resource lives under
		// already is one.
		if r, ok := any(e.props.application).(actionlog.RevisionResourcer); ok {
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

// ApplicationActionSearch returns "system:application.search" action
//
// This function is auto-generated.
func ApplicationActionSearch(props ...*applicationActionProps) *applicationAction {
	a := &applicationAction{
		timestamp: time.Now(),
		resource:  "system:application",
		action:    "search",
		log:       "searched for applications",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ApplicationActionReorder returns "system:application.reorder" action
//
// This function is auto-generated.
func ApplicationActionReorder(props ...*applicationActionProps) *applicationAction {
	a := &applicationAction{
		timestamp: time.Now(),
		resource:  "system:application",
		action:    "reorder",
		log:       "reordered applications",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ApplicationActionLookup returns "system:application.lookup" action
//
// This function is auto-generated.
func ApplicationActionLookup(props ...*applicationActionProps) *applicationAction {
	a := &applicationAction{
		timestamp: time.Now(),
		resource:  "system:application",
		action:    "lookup",
		log:       "looked-up for a {{application}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ApplicationActionCreate returns "system:application.create" action
//
// This function is auto-generated.
func ApplicationActionCreate(props ...*applicationActionProps) *applicationAction {
	a := &applicationAction{
		timestamp: time.Now(),
		resource:  "system:application",
		action:    "create",
		log:       "created {{application}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ApplicationActionUpdate returns "system:application.update" action
//
// This function is auto-generated.
func ApplicationActionUpdate(props ...*applicationActionProps) *applicationAction {
	a := &applicationAction{
		timestamp: time.Now(),
		resource:  "system:application",
		action:    "update",
		log:       "updated {{application}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ApplicationActionDelete returns "system:application.delete" action
//
// This function is auto-generated.
func ApplicationActionDelete(props ...*applicationActionProps) *applicationAction {
	a := &applicationAction{
		timestamp: time.Now(),
		resource:  "system:application",
		action:    "delete",
		log:       "deleted {{application}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ApplicationActionUndelete returns "system:application.undelete" action
//
// This function is auto-generated.
func ApplicationActionUndelete(props ...*applicationActionProps) *applicationAction {
	a := &applicationAction{
		timestamp: time.Now(),
		resource:  "system:application",
		action:    "undelete",
		log:       "undeleted {{application}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ApplicationActionFlagManage returns "system:application.flagManage" action
//
// This function is auto-generated.
func ApplicationActionFlagManage(props ...*applicationActionProps) *applicationAction {
	a := &applicationAction{
		timestamp: time.Now(),
		resource:  "system:application",
		action:    "flagManage",
		log:       "managed flags for application {{application}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ApplicationActionFlagManageGlobal returns "system:application.flagManageGlobal" action
//
// This function is auto-generated.
func ApplicationActionFlagManageGlobal(props ...*applicationActionProps) *applicationAction {
	a := &applicationAction{
		timestamp: time.Now(),
		resource:  "system:application",
		action:    "flagManageGlobal",
		log:       "managed global flags for application {{application}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ApplicationActionFlag returns "system:application.flag" action
//
// This function is auto-generated.
func ApplicationActionFlag(props ...*applicationActionProps) *applicationAction {
	a := &applicationAction{
		timestamp: time.Now(),
		resource:  "system:application",
		action:    "flag",
		log:       "flagged application {{application}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ApplicationActionUnflag returns "system:application.unflag" action
//
// This function is auto-generated.
func ApplicationActionUnflag(props ...*applicationActionProps) *applicationAction {
	a := &applicationAction{
		timestamp: time.Now(),
		resource:  "system:application",
		action:    "unflag",
		log:       "unflagged application {{application}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ApplicationActionSourceSet returns "system:application.sourceSet" action
//
// This function is auto-generated.
func ApplicationActionSourceSet(props ...*applicationActionProps) *applicationAction {
	a := &applicationAction{
		timestamp: time.Now(),
		resource:  "system:application",
		action:    "sourceSet",
		log:       "replaced source of application {{application}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ApplicationActionPublicSet returns "system:application.publicSet" action
//
// This function is auto-generated.
func ApplicationActionPublicSet(props ...*applicationActionProps) *applicationAction {
	a := &applicationAction{
		timestamp: time.Now(),
		resource:  "system:application",
		action:    "publicSet",
		log:       "changed who may open application {{application}} by its public link",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ApplicationActionLink returns "system:application.link" action
//
// This function is auto-generated.
func ApplicationActionLink(props ...*applicationActionProps) *applicationAction {
	a := &applicationAction{
		timestamp: time.Now(),
		resource:  "system:application",
		action:    "link",
		log:       "linked {{application}} to a project",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ApplicationActionUnlink returns "system:application.unlink" action
//
// This function is auto-generated.
func ApplicationActionUnlink(props ...*applicationActionProps) *applicationAction {
	a := &applicationAction{
		timestamp: time.Now(),
		resource:  "system:application",
		action:    "unlink",
		log:       "unlinked {{application}} from its project",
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

// ApplicationErrGeneric returns "system:application.generic" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrGeneric(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "system:application"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(applicationLogMetaKey{}, "{{err}}"),
		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrNotFound returns "system:application.notFound" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrNotFound(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("application not found", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "system:application"),

		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrInvalidID returns "system:application.invalidID" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrInvalidID(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid ID", nil),

		errors.Meta("type", "invalidID"),
		errors.Meta("resource", "system:application"),

		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.invalidID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrStaleData returns "system:application.staleData" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrStaleData(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("application was modified by someone else or by a workflow after you've opened it. Please refresh to see the latest updated version", nil),

		errors.Meta("type", "staleData"),
		errors.Meta("resource", "system:application"),

		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.staleData"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrNotAllowedToRead returns "system:application.notAllowedToRead" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrNotAllowedToRead(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to read this application", nil),

		errors.Meta("type", "notAllowedToRead"),
		errors.Meta("resource", "system:application"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(applicationLogMetaKey{}, "failed to read {{application.name}}; insufficient permissions"),
		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.notAllowedToRead"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrNotAllowedToSearch returns "system:application.notAllowedToSearch" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrNotAllowedToSearch(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to search or list applications", nil),

		errors.Meta("type", "notAllowedToSearch"),
		errors.Meta("resource", "system:application"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(applicationLogMetaKey{}, "failed to search or list applications; insufficient permissions"),
		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.notAllowedToSearch"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrNotAllowedToCreate returns "system:application.notAllowedToCreate" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrNotAllowedToCreate(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to create applications", nil),

		errors.Meta("type", "notAllowedToCreate"),
		errors.Meta("resource", "system:application"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(applicationLogMetaKey{}, "failed to create application; insufficient permissions"),
		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.notAllowedToCreate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrNotAllowedToManageSource returns "system:application.notAllowedToManageSource" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrNotAllowedToManageSource(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to change the source of this application", nil),

		errors.Meta("type", "notAllowedToManageSource"),
		errors.Meta("resource", "system:application"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(applicationLogMetaKey{}, "failed to set source of {{application.name}}; insufficient permissions"),
		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.notAllowedToManageSource"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrDeclarationNotResolved returns "system:application.declarationNotResolved" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrDeclarationNotResolved(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the namespace and modules the app declares must be resolved to IDs before the source is stored", nil),

		errors.Meta("type", "declarationNotResolved"),
		errors.Meta("resource", "system:application"),

		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.declarationNotResolved"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrUnknownNamespace returns "system:application.unknownNamespace" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrUnknownNamespace(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the namespace this app declares does not exist, or you may not read it", nil),

		errors.Meta("type", "unknownNamespace"),
		errors.Meta("resource", "system:application"),

		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.unknownNamespace"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrUnknownModule returns "system:application.unknownModule" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrUnknownModule(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a module this app declares does not exist in that namespace, or you may not read it", nil),

		errors.Meta("type", "unknownModule"),
		errors.Meta("resource", "system:application"),

		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.unknownModule"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrUnknownAutomation returns "system:application.unknownAutomation" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrUnknownAutomation(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("an automation this app declares is not a workflow or TAQ of the app's project", nil),

		errors.Meta("type", "unknownAutomation"),
		errors.Meta("resource", "system:application"),

		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.unknownAutomation"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrUnknownChatbot returns "system:application.unknownChatbot" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrUnknownChatbot(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a chatbot this app declares is not a chatbot of the app's project", nil),

		errors.Meta("type", "unknownChatbot"),
		errors.Meta("resource", "system:application"),

		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.unknownChatbot"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrUndeclaredWrite returns "system:application.undeclaredWrite" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrUndeclaredWrite(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a module the app may change must also be one it may read; add it to modules", nil),

		errors.Meta("type", "undeclaredWrite"),
		errors.Meta("resource", "system:application"),

		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.undeclaredWrite"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrInvalidAsk returns "system:application.invalidAsk" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrInvalidAsk(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("when the viewer is asked must be once, always or never", nil),

		errors.Meta("type", "invalidAsk"),
		errors.Meta("resource", "system:application"),

		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.invalidAsk"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrInvalidAskLinks returns "system:application.invalidAskLinks" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrInvalidAskLinks(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("whether the viewer is warned before a link opens must be always or never", nil),

		errors.Meta("type", "invalidAskLinks"),
		errors.Meta("resource", "system:application"),

		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.invalidAskLinks"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrNotAllowedToManagePublic returns "system:application.notAllowedToManagePublic" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrNotAllowedToManagePublic(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to change who may open this application by its public link", nil),

		errors.Meta("type", "notAllowedToManagePublic"),
		errors.Meta("resource", "system:application"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(applicationLogMetaKey{}, "failed to change the public settings of {{application.name}}; insufficient permissions"),
		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.notAllowedToManagePublic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrPublicRunAsMissing returns "system:application.publicRunAsMissing" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrPublicRunAsMissing(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a public application needs the user every visitor runs as (runAs)", nil),

		errors.Meta("type", "publicRunAsMissing"),
		errors.Meta("resource", "system:application"),

		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.publicRunAsMissing"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrPublicRunAsInvalid returns "system:application.publicRunAsInvalid" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrPublicRunAsInvalid(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the user a public application runs as must exist and not be suspended or deleted", nil),

		errors.Meta("type", "publicRunAsInvalid"),
		errors.Meta("resource", "system:application"),

		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.publicRunAsInvalid"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrNotAllowedToSetPublicRunAs returns "system:application.notAllowedToSetPublicRunAs" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrNotAllowedToSetPublicRunAs(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a public application may only run as yourself or a user you may impersonate", nil),

		errors.Meta("type", "notAllowedToSetPublicRunAs"),
		errors.Meta("resource", "system:application"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(applicationLogMetaKey{}, "failed to change the public settings of {{application.name}}; may not impersonate the run-as user"),
		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.notAllowedToSetPublicRunAs"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrNotAllowedToChangePublicSource returns "system:application.notAllowedToChangePublicSource" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrNotAllowedToChangePublicSource(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the page of a public application may only be changed by its run-as user or someone who may impersonate them", nil),

		errors.Meta("type", "notAllowedToChangePublicSource"),
		errors.Meta("resource", "system:application"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(applicationLogMetaKey{}, "failed to change the page of public application {{application.name}}; may not impersonate the run-as user"),
		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.notAllowedToChangePublicSource"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrPublicLimitsInvalid returns "system:application.publicLimitsInvalid" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrPublicLimitsInvalid(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("callsPerMinute must be between 1 and 600, and writesPerMinute between 0 and callsPerMinute", nil),

		errors.Meta("type", "publicLimitsInvalid"),
		errors.Meta("resource", "system:application"),

		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.publicLimitsInvalid"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrNotCustom returns "system:application.notCustom" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrNotCustom(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("this application is not a custom application", nil),

		errors.Meta("type", "notCustom"),
		errors.Meta("resource", "system:application"),

		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.notCustom"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrLinkedElsewhere returns "system:application.linkedElsewhere" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrLinkedElsewhere(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("this application already belongs to another project; unlink it there first", nil),

		errors.Meta("type", "linkedElsewhere"),
		errors.Meta("resource", "system:application"),

		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.linkedElsewhere"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrNamespaceOutsideProject returns "system:application.namespaceOutsideProject" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrNamespaceOutsideProject(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the namespace this app declares is not its project version's own", nil),

		errors.Meta("type", "namespaceOutsideProject"),
		errors.Meta("resource", "system:application"),

		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.namespaceOutsideProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrNotLinkable returns "system:application.notLinkable" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrNotLinkable(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("only a custom application can belong to a project", nil),

		errors.Meta("type", "notLinkable"),
		errors.Meta("resource", "system:application"),

		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.notLinkable"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrSourceTooLarge returns "system:application.sourceTooLarge" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrSourceTooLarge(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("application source exceeds the size limit (unify.sourceMaxSize KB, 4096 when unset)", nil),

		errors.Meta("type", "sourceTooLarge"),
		errors.Meta("resource", "system:application"),

		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.sourceTooLarge"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrNotAllowedToUpdate returns "system:application.notAllowedToUpdate" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrNotAllowedToUpdate(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to update this application", nil),

		errors.Meta("type", "notAllowedToUpdate"),
		errors.Meta("resource", "system:application"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(applicationLogMetaKey{}, "failed to update {{application.name}}; insufficient permissions"),
		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.notAllowedToUpdate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrNotAllowedToDelete returns "system:application.notAllowedToDelete" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrNotAllowedToDelete(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to delete this application", nil),

		errors.Meta("type", "notAllowedToDelete"),
		errors.Meta("resource", "system:application"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(applicationLogMetaKey{}, "failed to delete {{application.name}}; insufficient permissions"),
		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.notAllowedToDelete"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrNotAllowedToUndelete returns "system:application.notAllowedToUndelete" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrNotAllowedToUndelete(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to undelete this application", nil),

		errors.Meta("type", "notAllowedToUndelete"),
		errors.Meta("resource", "system:application"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(applicationLogMetaKey{}, "failed to undelete {{application.name}}; insufficient permissions"),
		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.notAllowedToUndelete"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrNotAllowedToManageFlag returns "system:application.notAllowedToManageFlag" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrNotAllowedToManageFlag(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to manage flags for applications", nil),

		errors.Meta("type", "notAllowedToManageFlag"),
		errors.Meta("resource", "system:application"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(applicationLogMetaKey{}, "failed to manage flags {{application.name}}; insufficient permissions"),
		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.notAllowedToManageFlag"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApplicationErrNotAllowedToManageFlagGlobal returns "system:application.notAllowedToManageFlagGlobal" as *errors.Error
//
// This function is auto-generated.
func ApplicationErrNotAllowedToManageFlagGlobal(mm ...*applicationActionProps) *errors.Error {
	var p = &applicationActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to manage global flags for applications", nil),

		errors.Meta("type", "notAllowedToManageFlagGlobal"),
		errors.Meta("resource", "system:application"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(applicationLogMetaKey{}, "failed to manage global flags {{application.name}}; insufficient permissions"),
		errors.Meta(applicationPropsMetaKey{}, p),
		errors.Meta(applicationSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "application.errors.notAllowedToManageFlagGlobal"),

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
func (svc application) recordAction(ctx context.Context, props *applicationActionProps, actionFn func(...*applicationActionProps) *applicationAction, err error, diff ...any) error {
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
		if s, ok := m[applicationSeverityMetaKey{}].(actionlog.Severity); ok {
			a.Severity = s
		}
		if log := m.AsString(applicationLogMetaKey{}); log != "" {
			a.Description = props.Format(log, err)
		}

		if p, has := m[applicationPropsMetaKey{}]; has {
			a.Meta = p.(*applicationActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
