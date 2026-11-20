package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// automation/service/session_actions.yaml

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/locale"
	"github.com/crusttech/human/server/pkg/revisions"
	"strings"
	"time"
)

type (
	sessionActionProps struct {
		session *types.Session
		new     *types.Session
		update  *types.Session
		filter  *types.SessionFilter
		diff    []*revisions.Change
		old     json.RawMessage
		before  any

		// the ID reserved by begin, and when it was
		actionID uint64
		beganAt  time.Time
	}

	sessionAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *sessionActionProps
	}

	sessionLogMetaKey      struct{}
	sessionPropsMetaKey    struct{}
	sessionSeverityMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setSession updates sessionActionProps's session
//
// This function is auto-generated.
func (p *sessionActionProps) setSession(session *types.Session) *sessionActionProps {
	p.session = session
	return p
}

// setNew updates sessionActionProps's new
//
// This function is auto-generated.
func (p *sessionActionProps) setNew(new *types.Session) *sessionActionProps {
	p.new = new
	return p
}

// setUpdate updates sessionActionProps's update
//
// This function is auto-generated.
func (p *sessionActionProps) setUpdate(update *types.Session) *sessionActionProps {
	p.update = update
	return p
}

// setFilter updates sessionActionProps's filter
//
// This function is auto-generated.
func (p *sessionActionProps) setFilter(filter *types.SessionFilter) *sessionActionProps {
	p.filter = filter
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *sessionActionProps) setDiff(diff []*revisions.Change) *sessionActionProps {
	p.diff = diff
	return p
}

// begin reserves the ID of the action these props describe, before what it
// causes runs: the returned context runs that, with the action as its parent.
// The action is logged at the time it began, ahead of what it caused.
//
// This function is auto-generated.
func (p *sessionActionProps) begin(ctx context.Context) context.Context {
	ctx, p.actionID = actionlog.Begin(ctx)
	p.beganAt = time.Now()
	return ctx
}

// setOld stores the JSON snapshot of the resource before the update, in the
// shape the action log diffs it.
//
// This function is auto-generated.
func (p *sessionActionProps) setOld(v any) *sessionActionProps {
	p.old, _ = json.Marshal(actionlog.LoggedState(v))
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *sessionActionProps) setBefore(v any) *sessionActionProps {
	p.before = v
	return p
}

// Serialize converts sessionActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p sessionActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.session != nil {
		m.Set("session.ID", p.session.ID, true)
	}
	if p.new != nil {
		m.Set("new.ID", p.new.ID, true)
	}
	if p.update != nil {
		m.Set("update.ID", p.update.ID, true)
	}
	if p.filter != nil {
	}

	return m
}

// tr translates string and replaces meta value placeholder with values
//
// This function is auto-generated.
func (p sessionActionProps) Format(in string, err error) string {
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

	if p.session == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{session}}", "session")
		pairs = append(pairs, "{{session.ID}}", "session")
	} else {
		// replacement for "{{session}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{session}}",
			actionlog.Subject(
				"session",
				p.session.ID,
			),
		)
		pairs = append(pairs, "{{session.ID}}", fns(p.session.ID))
	}

	if p.new == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{new}}", "new")
		pairs = append(pairs, "{{new.ID}}", "new")
	} else {
		// replacement for "{{new}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{new}}",
			actionlog.Subject(
				"new",
				p.new.ID,
			),
		)
		pairs = append(pairs, "{{new.ID}}", fns(p.new.ID))
	}

	if p.update == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{update}}", "update")
		pairs = append(pairs, "{{update.ID}}", "update")
	} else {
		// replacement for "{{update}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{update}}",
			actionlog.Subject(
				"update",
				p.update.ID,
			),
		)
		pairs = append(pairs, "{{update.ID}}", fns(p.update.ID))
	}

	if p.filter == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{filter}}", "filter")
	} else {
		// replacement for "{{filter}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{filter}}",
			actionlog.Subject(
				"filter",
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
func (a *sessionAction) String() string {
	var props = &sessionActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *sessionAction) ToAction() *actionlog.Action {
	resource := e.resource
	var resourceProjectID uint64
	var resourceRevisionID uint64
	if e.props != nil && e.props.session != nil {
		if r, ok := any(e.props.session).(actionlog.RbacResourcer); ok {
			resource = r.RbacResource()
		}

		// Attribute the event to the project owning the affected resource. This is
		// independent of the request scope, so the log stays filterable per project
		// on routes that carry no project.
		if r, ok := any(e.props.session).(actionlog.ProjectResourcer); ok {
			resourceProjectID = r.ProjectRef()
		}

		// Attribute the event to the revision owning (or assigned to) the affected
		// resource. Work items (RevisionResourcer) file against the chain root and
		// carry their own, independent revision assignment. Everything else already
		// denormalises the revision onto ProjectRef() -- every projects row is its
		// own revision, so whichever revision project row a resource lives under
		// already is one.
		if r, ok := any(e.props.session).(actionlog.RevisionResourcer); ok {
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

// SessionActionSearch returns "automation:session.search" action
//
// This function is auto-generated.
func SessionActionSearch(props ...*sessionActionProps) *sessionAction {
	a := &sessionAction{
		timestamp: time.Now(),
		resource:  "automation:session",
		action:    "search",
		log:       "searched for matching sessions",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// SessionActionLookup returns "automation:session.lookup" action
//
// This function is auto-generated.
func SessionActionLookup(props ...*sessionActionProps) *sessionAction {
	a := &sessionAction{
		timestamp: time.Now(),
		resource:  "automation:session",
		action:    "lookup",
		log:       "looked-up for a {{session}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// SessionActionCreate returns "automation:session.create" action
//
// This function is auto-generated.
func SessionActionCreate(props ...*sessionActionProps) *sessionAction {
	a := &sessionAction{
		timestamp: time.Now(),
		resource:  "automation:session",
		action:    "create",
		log:       "created {{session}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// SessionActionUpdate returns "automation:session.update" action
//
// This function is auto-generated.
func SessionActionUpdate(props ...*sessionActionProps) *sessionAction {
	a := &sessionAction{
		timestamp: time.Now(),
		resource:  "automation:session",
		action:    "update",
		log:       "updated {{session}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// SessionActionDelete returns "automation:session.delete" action
//
// This function is auto-generated.
func SessionActionDelete(props ...*sessionActionProps) *sessionAction {
	a := &sessionAction{
		timestamp: time.Now(),
		resource:  "automation:session",
		action:    "delete",
		log:       "deleted {{session}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// SessionActionUndelete returns "automation:session.undelete" action
//
// This function is auto-generated.
func SessionActionUndelete(props ...*sessionActionProps) *sessionAction {
	a := &sessionAction{
		timestamp: time.Now(),
		resource:  "automation:session",
		action:    "undelete",
		log:       "undeleted {{session}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// *********************************************************************************************************************
// *********************************************************************************************************************
// Error constructors

// SessionErrGeneric returns "automation:session.generic" as *errors.Error
//
// This function is auto-generated.
func SessionErrGeneric(mm ...*sessionActionProps) *errors.Error {
	var p = &sessionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "automation:session"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(sessionLogMetaKey{}, "{{err}}"),
		errors.Meta(sessionPropsMetaKey{}, p),
		errors.Meta(sessionSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "session.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// SessionErrNotFound returns "automation:session.notFound" as *errors.Error
//
// This function is auto-generated.
func SessionErrNotFound(mm ...*sessionActionProps) *errors.Error {
	var p = &sessionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("session not found", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "automation:session"),

		errors.Meta(sessionPropsMetaKey{}, p),
		errors.Meta(sessionSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "session.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// SessionErrInvalidID returns "automation:session.invalidID" as *errors.Error
//
// This function is auto-generated.
func SessionErrInvalidID(mm ...*sessionActionProps) *errors.Error {
	var p = &sessionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid ID", nil),

		errors.Meta("type", "invalidID"),
		errors.Meta("resource", "automation:session"),

		errors.Meta(sessionPropsMetaKey{}, p),
		errors.Meta(sessionSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "session.errors.invalidID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// SessionErrStaleData returns "automation:session.staleData" as *errors.Error
//
// This function is auto-generated.
func SessionErrStaleData(mm ...*sessionActionProps) *errors.Error {
	var p = &sessionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("session was modified by someone else or by a workflow after you've opened it. Please refresh to see the latest updated version", nil),

		errors.Meta("type", "staleData"),
		errors.Meta("resource", "automation:session"),

		errors.Meta(sessionPropsMetaKey{}, p),
		errors.Meta(sessionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "session.errors.staleData"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// SessionErrNotAllowedToRead returns "automation:session.notAllowedToRead" as *errors.Error
//
// This function is auto-generated.
func SessionErrNotAllowedToRead(mm ...*sessionActionProps) *errors.Error {
	var p = &sessionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to read this session", nil),

		errors.Meta("type", "notAllowedToRead"),
		errors.Meta("resource", "automation:session"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(sessionLogMetaKey{}, "failed to read {{session}}; insufficient permissions"),
		errors.Meta(sessionPropsMetaKey{}, p),
		errors.Meta(sessionSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "session.errors.notAllowedToRead"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// SessionErrNotAllowedToSearch returns "automation:session.notAllowedToSearch" as *errors.Error
//
// This function is auto-generated.
func SessionErrNotAllowedToSearch(mm ...*sessionActionProps) *errors.Error {
	var p = &sessionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to search or list sessions", nil),

		errors.Meta("type", "notAllowedToSearch"),
		errors.Meta("resource", "automation:session"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(sessionLogMetaKey{}, "failed to search or list session; insufficient permissions"),
		errors.Meta(sessionPropsMetaKey{}, p),
		errors.Meta(sessionSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "session.errors.notAllowedToSearch"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// SessionErrNotAllowedToDelete returns "automation:session.notAllowedToDelete" as *errors.Error
//
// This function is auto-generated.
func SessionErrNotAllowedToDelete(mm ...*sessionActionProps) *errors.Error {
	var p = &sessionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to delete this session", nil),

		errors.Meta("type", "notAllowedToDelete"),
		errors.Meta("resource", "automation:session"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(sessionLogMetaKey{}, "failed to delete {{session}}; insufficient permissions"),
		errors.Meta(sessionPropsMetaKey{}, p),
		errors.Meta(sessionSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "session.errors.notAllowedToDelete"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// SessionErrNotAllowedToManage returns "automation:session.notAllowedToManage" as *errors.Error
//
// This function is auto-generated.
func SessionErrNotAllowedToManage(mm ...*sessionActionProps) *errors.Error {
	var p = &sessionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to manage session's workflow", nil),

		errors.Meta("type", "notAllowedToManage"),
		errors.Meta("resource", "automation:session"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(sessionLogMetaKey{}, "failed to manage {{session}}; insufficient permissions"),
		errors.Meta(sessionPropsMetaKey{}, p),
		errors.Meta(sessionSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
		errors.Meta(locale.ErrorMetaKey{}, "session.errors.notAllowedToManage"),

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
func (svc session) recordAction(ctx context.Context, props *sessionActionProps, actionFn func(...*sessionActionProps) *sessionAction, err error, diff ...any) error {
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
		if s, ok := m[sessionSeverityMetaKey{}].(actionlog.Severity); ok {
			a.Severity = s
		}
		if log := m.AsString(sessionLogMetaKey{}); log != "" {
			a.Description = props.Format(log, err)
		}

		if p, has := m[sessionPropsMetaKey{}]; has {
			a.Meta = p.(*sessionActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
