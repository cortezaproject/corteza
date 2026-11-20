package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// system/service/project_pwa_actions.yaml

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
	projectPwaActionProps struct {
		projectPwa *types.ProjectPwa
		new        *types.ProjectPwa
		update     *types.ProjectPwa
		search     *types.ProjectPwaFilter
		diff       []*revisions.Change
		old        json.RawMessage
		before     any

		// the ID reserved by begin, and when it was
		actionID uint64
		beganAt  time.Time
	}

	projectPwaAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *projectPwaActionProps
	}

	projectPwaLogMetaKey      struct{}
	projectPwaPropsMetaKey    struct{}
	projectPwaSeverityMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setProjectPwa updates projectPwaActionProps's projectPwa
//
// This function is auto-generated.
func (p *projectPwaActionProps) setProjectPwa(projectPwa *types.ProjectPwa) *projectPwaActionProps {
	p.projectPwa = projectPwa
	return p
}

// setNew updates projectPwaActionProps's new
//
// This function is auto-generated.
func (p *projectPwaActionProps) setNew(new *types.ProjectPwa) *projectPwaActionProps {
	p.new = new
	return p
}

// setUpdate updates projectPwaActionProps's update
//
// This function is auto-generated.
func (p *projectPwaActionProps) setUpdate(update *types.ProjectPwa) *projectPwaActionProps {
	p.update = update
	return p
}

// setSearch updates projectPwaActionProps's search
//
// This function is auto-generated.
func (p *projectPwaActionProps) setSearch(search *types.ProjectPwaFilter) *projectPwaActionProps {
	p.search = search
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *projectPwaActionProps) setDiff(diff []*revisions.Change) *projectPwaActionProps {
	p.diff = diff
	return p
}

// begin reserves the ID of the action these props describe, before what it
// causes runs: the returned context runs that, with the action as its parent.
// The action is logged at the time it began, ahead of what it caused.
//
// This function is auto-generated.
func (p *projectPwaActionProps) begin(ctx context.Context) context.Context {
	ctx, p.actionID = actionlog.Begin(ctx)
	p.beganAt = time.Now()
	return ctx
}

// setOld stores the JSON snapshot of the resource before the update, in the
// shape the action log diffs it.
//
// This function is auto-generated.
func (p *projectPwaActionProps) setOld(v any) *projectPwaActionProps {
	p.old, _ = json.Marshal(actionlog.LoggedState(v))
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *projectPwaActionProps) setBefore(v any) *projectPwaActionProps {
	p.before = v
	return p
}

// Serialize converts projectPwaActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p projectPwaActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.projectPwa != nil {
		m.Set("projectPwa.name", p.projectPwa.Name, true)
		m.Set("projectPwa.ID", p.projectPwa.ID, true)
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
func (p projectPwaActionProps) Format(in string, err error) string {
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

	if p.projectPwa == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{projectPwa}}", "project pwa")
		pairs = append(pairs, "{{projectPwa.name}}", "project pwa")
		pairs = append(pairs, "{{projectPwa.ID}}", "project pwa")
	} else {
		// replacement for "{{projectPwa}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{projectPwa}}",
			actionlog.Subject(
				"project pwa",
				p.projectPwa.ID,
				p.projectPwa.Name,
			),
		)
		pairs = append(pairs, "{{projectPwa.name}}", fns(p.projectPwa.Name))
		pairs = append(pairs, "{{projectPwa.ID}}", fns(p.projectPwa.ID))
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
func (a *projectPwaAction) String() string {
	var props = &projectPwaActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *projectPwaAction) ToAction() *actionlog.Action {
	resource := e.resource
	var resourceProjectID uint64
	var resourceRevisionID uint64
	if e.props != nil && e.props.projectPwa != nil {
		if r, ok := any(e.props.projectPwa).(actionlog.RbacResourcer); ok {
			resource = r.RbacResource()
		}

		// Attribute the event to the project owning the affected resource. This is
		// independent of the request scope, so the log stays filterable per project
		// on routes that carry no project.
		if r, ok := any(e.props.projectPwa).(actionlog.ProjectResourcer); ok {
			resourceProjectID = r.ProjectRef()
		}

		// Attribute the event to the revision owning (or assigned to) the affected
		// resource. Work items (RevisionResourcer) file against the chain root and
		// carry their own, independent revision assignment. Everything else already
		// denormalises the revision onto ProjectRef() -- every projects row is its
		// own revision, so whichever revision project row a resource lives under
		// already is one.
		if r, ok := any(e.props.projectPwa).(actionlog.RevisionResourcer); ok {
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

// ProjectPwaActionSearch returns "system:project-pwa.search" action
//
// This function is auto-generated.
func ProjectPwaActionSearch(props ...*projectPwaActionProps) *projectPwaAction {
	a := &projectPwaAction{
		timestamp: time.Now(),
		resource:  "system:project-pwa",
		action:    "search",
		log:       "searched for progressive web apps",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectPwaActionLookup returns "system:project-pwa.lookup" action
//
// This function is auto-generated.
func ProjectPwaActionLookup(props ...*projectPwaActionProps) *projectPwaAction {
	a := &projectPwaAction{
		timestamp: time.Now(),
		resource:  "system:project-pwa",
		action:    "lookup",
		log:       "looked-up for a {{projectPwa}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectPwaActionCreate returns "system:project-pwa.create" action
//
// This function is auto-generated.
func ProjectPwaActionCreate(props ...*projectPwaActionProps) *projectPwaAction {
	a := &projectPwaAction{
		timestamp: time.Now(),
		resource:  "system:project-pwa",
		action:    "create",
		log:       "created {{projectPwa}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectPwaActionUpdate returns "system:project-pwa.update" action
//
// This function is auto-generated.
func ProjectPwaActionUpdate(props ...*projectPwaActionProps) *projectPwaAction {
	a := &projectPwaAction{
		timestamp: time.Now(),
		resource:  "system:project-pwa",
		action:    "update",
		log:       "updated {{projectPwa}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectPwaActionDelete returns "system:project-pwa.delete" action
//
// This function is auto-generated.
func ProjectPwaActionDelete(props ...*projectPwaActionProps) *projectPwaAction {
	a := &projectPwaAction{
		timestamp: time.Now(),
		resource:  "system:project-pwa",
		action:    "delete",
		log:       "deleted {{projectPwa}}",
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

// ProjectPwaErrGeneric returns "system:project-pwa.generic" as *errors.Error
//
// This function is auto-generated.
func ProjectPwaErrGeneric(mm ...*projectPwaActionProps) *errors.Error {
	var p = &projectPwaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "system:project-pwa"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectPwaLogMetaKey{}, "{{err}}"),
		errors.Meta(projectPwaPropsMetaKey{}, p),
		errors.Meta(projectPwaSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-pwa.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPwaErrNotFound returns "system:project-pwa.notFound" as *errors.Error
//
// This function is auto-generated.
func ProjectPwaErrNotFound(mm ...*projectPwaActionProps) *errors.Error {
	var p = &projectPwaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("progressive web app not found", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "system:project-pwa"),

		errors.Meta(projectPwaPropsMetaKey{}, p),
		errors.Meta(projectPwaSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-pwa.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPwaErrInvalidID returns "system:project-pwa.invalidID" as *errors.Error
//
// This function is auto-generated.
func ProjectPwaErrInvalidID(mm ...*projectPwaActionProps) *errors.Error {
	var p = &projectPwaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid ID", nil),

		errors.Meta("type", "invalidID"),
		errors.Meta("resource", "system:project-pwa"),

		errors.Meta(projectPwaPropsMetaKey{}, p),
		errors.Meta(projectPwaSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-pwa.errors.invalidID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPwaErrMissingProject returns "system:project-pwa.missingProject" as *errors.Error
//
// This function is auto-generated.
func ProjectPwaErrMissingProject(mm ...*projectPwaActionProps) *errors.Error {
	var p = &projectPwaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("project is required", nil),

		errors.Meta("type", "missingProject"),
		errors.Meta("resource", "system:project-pwa"),

		errors.Meta(projectPwaPropsMetaKey{}, p),
		errors.Meta(projectPwaSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-pwa.errors.missingProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPwaErrMissingName returns "system:project-pwa.missingName" as *errors.Error
//
// This function is auto-generated.
func ProjectPwaErrMissingName(mm ...*projectPwaActionProps) *errors.Error {
	var p = &projectPwaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("name is required", nil),

		errors.Meta("type", "missingName"),
		errors.Meta("resource", "system:project-pwa"),

		errors.Meta(projectPwaPropsMetaKey{}, p),
		errors.Meta(projectPwaSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-pwa.errors.missingName"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPwaErrInvalidURL returns "system:project-pwa.invalidURL" as *errors.Error
//
// This function is auto-generated.
func ProjectPwaErrInvalidURL(mm ...*projectPwaActionProps) *errors.Error {
	var p = &projectPwaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the start URL must be an absolute http or https address", nil),

		errors.Meta("type", "invalidURL"),
		errors.Meta("resource", "system:project-pwa"),

		errors.Meta(projectPwaPropsMetaKey{}, p),
		errors.Meta(projectPwaSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-pwa.errors.invalidURL"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPwaErrInvalidAccess returns "system:project-pwa.invalidAccess" as *errors.Error
//
// This function is auto-generated.
func ProjectPwaErrInvalidAccess(mm ...*projectPwaActionProps) *errors.Error {
	var p = &projectPwaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("access must be public or signin", nil),

		errors.Meta("type", "invalidAccess"),
		errors.Meta("resource", "system:project-pwa"),

		errors.Meta(projectPwaPropsMetaKey{}, p),
		errors.Meta(projectPwaSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-pwa.errors.invalidAccess"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPwaErrInvalidControl returns "system:project-pwa.invalidControl" as *errors.Error
//
// This function is auto-generated.
func ProjectPwaErrInvalidControl(mm ...*projectPwaActionProps) *errors.Error {
	var p = &projectPwaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a control is not one of the progressive web app controls", nil),

		errors.Meta("type", "invalidControl"),
		errors.Meta("resource", "system:project-pwa"),

		errors.Meta(projectPwaPropsMetaKey{}, p),
		errors.Meta(projectPwaSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-pwa.errors.invalidControl"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPwaErrInvalidMaintainer returns "system:project-pwa.invalidMaintainer" as *errors.Error
//
// This function is auto-generated.
func ProjectPwaErrInvalidMaintainer(mm ...*projectPwaActionProps) *errors.Error {
	var p = &projectPwaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the maintainer must be an AI, a project member or an organisation, named", nil),

		errors.Meta("type", "invalidMaintainer"),
		errors.Meta("resource", "system:project-pwa"),

		errors.Meta(projectPwaPropsMetaKey{}, p),
		errors.Meta(projectPwaSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-pwa.errors.invalidMaintainer"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPwaErrMaintainerNotMember returns "system:project-pwa.maintainerNotMember" as *errors.Error
//
// This function is auto-generated.
func ProjectPwaErrMaintainerNotMember(mm ...*projectPwaActionProps) *errors.Error {
	var p = &projectPwaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a maintaining person must be a member of the project", nil),

		errors.Meta("type", "maintainerNotMember"),
		errors.Meta("resource", "system:project-pwa"),

		errors.Meta(projectPwaPropsMetaKey{}, p),
		errors.Meta(projectPwaSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-pwa.errors.maintainerNotMember"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPwaErrClientNotInProject returns "system:project-pwa.clientNotInProject" as *errors.Error
//
// This function is auto-generated.
func ProjectPwaErrClientNotInProject(mm ...*projectPwaActionProps) *errors.Error {
	var p = &projectPwaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the auth client must be one of the project's own", nil),

		errors.Meta("type", "clientNotInProject"),
		errors.Meta("resource", "system:project-pwa"),

		errors.Meta(projectPwaPropsMetaKey{}, p),
		errors.Meta(projectPwaSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-pwa.errors.clientNotInProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPwaErrClientNotSignIn returns "system:project-pwa.clientNotSignIn" as *errors.Error
//
// This function is auto-generated.
func ProjectPwaErrClientNotSignIn(mm ...*projectPwaActionProps) *errors.Error {
	var p = &projectPwaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a progressive web app signs people in, so its auth client must be one they sign in through", nil),

		errors.Meta("type", "clientNotSignIn"),
		errors.Meta("resource", "system:project-pwa"),

		errors.Meta(projectPwaPropsMetaKey{}, p),
		errors.Meta(projectPwaSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-pwa.errors.clientNotSignIn"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPwaErrInvalidStore returns "system:project-pwa.invalidStore" as *errors.Error
//
// This function is auto-generated.
func ProjectPwaErrInvalidStore(mm ...*projectPwaActionProps) *errors.Error {
	var p = &projectPwaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("each store needs a name, a kind (indexeddb, cache, local or opfs) and an encryption (session, device or none)", nil),

		errors.Meta("type", "invalidStore"),
		errors.Meta("resource", "system:project-pwa"),

		errors.Meta(projectPwaPropsMetaKey{}, p),
		errors.Meta(projectPwaSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-pwa.errors.invalidStore"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPwaErrStaleData returns "system:project-pwa.staleData" as *errors.Error
//
// This function is auto-generated.
func ProjectPwaErrStaleData(mm ...*projectPwaActionProps) *errors.Error {
	var p = &projectPwaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("progressive web app was modified by someone else after you've opened it. Please refresh to see the latest updated version", nil),

		errors.Meta("type", "staleData"),
		errors.Meta("resource", "system:project-pwa"),

		errors.Meta(projectPwaPropsMetaKey{}, p),
		errors.Meta(projectPwaSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-pwa.errors.staleData"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPwaErrNotAllowedToCreate returns "system:project-pwa.notAllowedToCreate" as *errors.Error
//
// This function is auto-generated.
func ProjectPwaErrNotAllowedToCreate(mm ...*projectPwaActionProps) *errors.Error {
	var p = &projectPwaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to create a progressive web app", nil),

		errors.Meta("type", "notAllowedToCreate"),
		errors.Meta("resource", "system:project-pwa"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectPwaLogMetaKey{}, "failed to create a progressive web app; insufficient permissions"),
		errors.Meta(projectPwaPropsMetaKey{}, p),
		errors.Meta(projectPwaSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-pwa.errors.notAllowedToCreate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPwaErrNotAllowedToRead returns "system:project-pwa.notAllowedToRead" as *errors.Error
//
// This function is auto-generated.
func ProjectPwaErrNotAllowedToRead(mm ...*projectPwaActionProps) *errors.Error {
	var p = &projectPwaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to read this progressive web app", nil),

		errors.Meta("type", "notAllowedToRead"),
		errors.Meta("resource", "system:project-pwa"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectPwaLogMetaKey{}, "failed to read {{projectPwa.name}}; insufficient permissions"),
		errors.Meta(projectPwaPropsMetaKey{}, p),
		errors.Meta(projectPwaSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-pwa.errors.notAllowedToRead"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPwaErrNotAllowedToSearch returns "system:project-pwa.notAllowedToSearch" as *errors.Error
//
// This function is auto-generated.
func ProjectPwaErrNotAllowedToSearch(mm ...*projectPwaActionProps) *errors.Error {
	var p = &projectPwaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to search or list progressive web apps", nil),

		errors.Meta("type", "notAllowedToSearch"),
		errors.Meta("resource", "system:project-pwa"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectPwaLogMetaKey{}, "failed to search or list progressive web apps; insufficient permissions"),
		errors.Meta(projectPwaPropsMetaKey{}, p),
		errors.Meta(projectPwaSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-pwa.errors.notAllowedToSearch"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPwaErrNotAllowedToUpdate returns "system:project-pwa.notAllowedToUpdate" as *errors.Error
//
// This function is auto-generated.
func ProjectPwaErrNotAllowedToUpdate(mm ...*projectPwaActionProps) *errors.Error {
	var p = &projectPwaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to update this progressive web app", nil),

		errors.Meta("type", "notAllowedToUpdate"),
		errors.Meta("resource", "system:project-pwa"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectPwaLogMetaKey{}, "failed to update {{projectPwa.name}}; insufficient permissions"),
		errors.Meta(projectPwaPropsMetaKey{}, p),
		errors.Meta(projectPwaSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-pwa.errors.notAllowedToUpdate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPwaErrNotAllowedToDelete returns "system:project-pwa.notAllowedToDelete" as *errors.Error
//
// This function is auto-generated.
func ProjectPwaErrNotAllowedToDelete(mm ...*projectPwaActionProps) *errors.Error {
	var p = &projectPwaActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to delete this progressive web app", nil),

		errors.Meta("type", "notAllowedToDelete"),
		errors.Meta("resource", "system:project-pwa"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectPwaLogMetaKey{}, "failed to delete {{projectPwa.name}}; insufficient permissions"),
		errors.Meta(projectPwaPropsMetaKey{}, p),
		errors.Meta(projectPwaSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-pwa.errors.notAllowedToDelete"),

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
func (svc projectPwa) recordAction(ctx context.Context, props *projectPwaActionProps, actionFn func(...*projectPwaActionProps) *projectPwaAction, err error, diff ...any) error {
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
		if s, ok := m[projectPwaSeverityMetaKey{}].(actionlog.Severity); ok {
			a.Severity = s
		}
		if log := m.AsString(projectPwaLogMetaKey{}); log != "" {
			a.Description = props.Format(log, err)
		}

		if p, has := m[projectPwaPropsMetaKey{}]; has {
			a.Meta = p.(*projectPwaActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
