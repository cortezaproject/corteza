package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// system/service/auth_client_actions.yaml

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
	authClientActionProps struct {
		authClient *types.AuthClient
		new        *types.AuthClient
		update     *types.AuthClient
		filter     *types.AuthClientFilter
		diff       []*revisions.Change
		old        json.RawMessage
		before     any

		// the ID reserved by begin, and when it was
		actionID uint64
		beganAt  time.Time
	}

	authClientAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *authClientActionProps
	}

	authClientLogMetaKey      struct{}
	authClientPropsMetaKey    struct{}
	authClientSeverityMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setAuthClient updates authClientActionProps's authClient
//
// This function is auto-generated.
func (p *authClientActionProps) setAuthClient(authClient *types.AuthClient) *authClientActionProps {
	p.authClient = authClient
	return p
}

// setNew updates authClientActionProps's new
//
// This function is auto-generated.
func (p *authClientActionProps) setNew(new *types.AuthClient) *authClientActionProps {
	p.new = new
	return p
}

// setUpdate updates authClientActionProps's update
//
// This function is auto-generated.
func (p *authClientActionProps) setUpdate(update *types.AuthClient) *authClientActionProps {
	p.update = update
	return p
}

// setFilter updates authClientActionProps's filter
//
// This function is auto-generated.
func (p *authClientActionProps) setFilter(filter *types.AuthClientFilter) *authClientActionProps {
	p.filter = filter
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *authClientActionProps) setDiff(diff []*revisions.Change) *authClientActionProps {
	p.diff = diff
	return p
}

// begin reserves the ID of the action these props describe, before what it
// causes runs: the returned context runs that, with the action as its parent.
// The action is logged at the time it began, ahead of what it caused.
//
// This function is auto-generated.
func (p *authClientActionProps) begin(ctx context.Context) context.Context {
	ctx, p.actionID = actionlog.Begin(ctx)
	p.beganAt = time.Now()
	return ctx
}

// setOld stores the JSON snapshot of the resource before the update, in the
// shape the action log diffs it.
//
// This function is auto-generated.
func (p *authClientActionProps) setOld(v any) *authClientActionProps {
	p.old, _ = json.Marshal(actionlog.LoggedState(v))
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *authClientActionProps) setBefore(v any) *authClientActionProps {
	p.before = v
	return p
}

// Serialize converts authClientActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p authClientActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.authClient != nil {
		m.Set("authClient.handle", p.authClient.Handle, true)
		m.Set("authClient.ID", p.authClient.ID, true)
	}
	if p.new != nil {
		m.Set("new.handle", p.new.Handle, true)
		m.Set("new.ID", p.new.ID, true)
	}
	if p.update != nil {
		m.Set("update.handle", p.update.Handle, true)
		m.Set("update.ID", p.update.ID, true)
	}
	if p.filter != nil {
		m.Set("filter.handle", p.filter.Handle, true)
		m.Set("filter.deleted", p.filter.Deleted, true)
		m.Set("filter.sort", p.filter.Sort, true)
	}

	return m
}

// tr translates string and replaces meta value placeholder with values
//
// This function is auto-generated.
func (p authClientActionProps) Format(in string, err error) string {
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

	if p.authClient == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{authClient}}", "auth client")
		pairs = append(pairs, "{{authClient.handle}}", "auth client")
		pairs = append(pairs, "{{authClient.ID}}", "auth client")
	} else {
		// replacement for "{{authClient}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{authClient}}",
			actionlog.Subject(
				"auth client",
				p.authClient.ID,
				p.authClient.Handle,
			),
		)
		pairs = append(pairs, "{{authClient.handle}}", fns(p.authClient.Handle))
		pairs = append(pairs, "{{authClient.ID}}", fns(p.authClient.ID))
	}

	if p.new == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{new}}", "new")
		pairs = append(pairs, "{{new.handle}}", "new")
		pairs = append(pairs, "{{new.ID}}", "new")
	} else {
		// replacement for "{{new}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{new}}",
			actionlog.Subject(
				"new",
				p.new.ID,
				p.new.Handle,
			),
		)
		pairs = append(pairs, "{{new.handle}}", fns(p.new.Handle))
		pairs = append(pairs, "{{new.ID}}", fns(p.new.ID))
	}

	if p.update == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{update}}", "update")
		pairs = append(pairs, "{{update.handle}}", "update")
		pairs = append(pairs, "{{update.ID}}", "update")
	} else {
		// replacement for "{{update}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{update}}",
			actionlog.Subject(
				"update",
				p.update.ID,
				p.update.Handle,
			),
		)
		pairs = append(pairs, "{{update.handle}}", fns(p.update.Handle))
		pairs = append(pairs, "{{update.ID}}", fns(p.update.ID))
	}

	if p.filter == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{filter}}", "filter")
		pairs = append(pairs, "{{filter.handle}}", "filter")
		pairs = append(pairs, "{{filter.deleted}}", "filter")
		pairs = append(pairs, "{{filter.sort}}", "filter")
	} else {
		// replacement for "{{filter}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{filter}}",
			actionlog.Subject(
				"filter",
				p.filter.Handle,
				p.filter.Deleted,
				p.filter.Sort,
			),
		)
		pairs = append(pairs, "{{filter.handle}}", fns(p.filter.Handle))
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
func (a *authClientAction) String() string {
	var props = &authClientActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *authClientAction) ToAction() *actionlog.Action {
	resource := e.resource
	var resourceProjectID uint64
	var resourceRevisionID uint64
	if e.props != nil && e.props.authClient != nil {
		if r, ok := any(e.props.authClient).(actionlog.RbacResourcer); ok {
			resource = r.RbacResource()
		}

		// Attribute the event to the project owning the affected resource. This is
		// independent of the request scope, so the log stays filterable per project
		// on routes that carry no project.
		if r, ok := any(e.props.authClient).(actionlog.ProjectResourcer); ok {
			resourceProjectID = r.ProjectRef()
		}

		// Attribute the event to the revision owning (or assigned to) the affected
		// resource. Work items (RevisionResourcer) file against the chain root and
		// carry their own, independent revision assignment. Everything else already
		// denormalises the revision onto ProjectRef() -- every projects row is its
		// own revision, so whichever revision project row a resource lives under
		// already is one.
		if r, ok := any(e.props.authClient).(actionlog.RevisionResourcer); ok {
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

// AuthClientActionSearch returns "system:auth-client.search" action
//
// This function is auto-generated.
func AuthClientActionSearch(props ...*authClientActionProps) *authClientAction {
	a := &authClientAction{
		timestamp: time.Now(),
		resource:  "system:auth-client",
		action:    "search",
		log:       "searched for auth clients",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// AuthClientActionLookup returns "system:auth-client.lookup" action
//
// This function is auto-generated.
func AuthClientActionLookup(props ...*authClientActionProps) *authClientAction {
	a := &authClientAction{
		timestamp: time.Now(),
		resource:  "system:auth-client",
		action:    "lookup",
		log:       "looked-up for a {{authClient}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// AuthClientActionCreate returns "system:auth-client.create" action
//
// This function is auto-generated.
func AuthClientActionCreate(props ...*authClientActionProps) *authClientAction {
	a := &authClientAction{
		timestamp: time.Now(),
		resource:  "system:auth-client",
		action:    "create",
		log:       "created {{authClient}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// AuthClientActionUpdate returns "system:auth-client.update" action
//
// This function is auto-generated.
func AuthClientActionUpdate(props ...*authClientActionProps) *authClientAction {
	a := &authClientAction{
		timestamp: time.Now(),
		resource:  "system:auth-client",
		action:    "update",
		log:       "updated {{authClient}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// AuthClientActionDelete returns "system:auth-client.delete" action
//
// This function is auto-generated.
func AuthClientActionDelete(props ...*authClientActionProps) *authClientAction {
	a := &authClientAction{
		timestamp: time.Now(),
		resource:  "system:auth-client",
		action:    "delete",
		log:       "deleted {{authClient}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// AuthClientActionUndelete returns "system:auth-client.undelete" action
//
// This function is auto-generated.
func AuthClientActionUndelete(props ...*authClientActionProps) *authClientAction {
	a := &authClientAction{
		timestamp: time.Now(),
		resource:  "system:auth-client",
		action:    "undelete",
		log:       "undeleted {{authClient}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// AuthClientActionExposeSecret returns "system:auth-client.exposeSecret" action
//
// This function is auto-generated.
func AuthClientActionExposeSecret(props ...*authClientActionProps) *authClientAction {
	a := &authClientAction{
		timestamp: time.Now(),
		resource:  "system:auth-client",
		action:    "exposeSecret",
		log:       "secret exposed",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// AuthClientActionRegenerateSecret returns "system:auth-client.regenerateSecret" action
//
// This function is auto-generated.
func AuthClientActionRegenerateSecret(props ...*authClientActionProps) *authClientAction {
	a := &authClientAction{
		timestamp: time.Now(),
		resource:  "system:auth-client",
		action:    "regenerateSecret",
		log:       "secret regenerated",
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

// AuthClientErrGeneric returns "system:auth-client.generic" as *errors.Error
//
// This function is auto-generated.
func AuthClientErrGeneric(mm ...*authClientActionProps) *errors.Error {
	var p = &authClientActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "system:auth-client"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(authClientLogMetaKey{}, "{{err}}"),
		errors.Meta(authClientPropsMetaKey{}, p),
		errors.Meta(authClientSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "auth-client.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AuthClientErrNotFound returns "system:auth-client.notFound" as *errors.Error
//
// This function is auto-generated.
func AuthClientErrNotFound(mm ...*authClientActionProps) *errors.Error {
	var p = &authClientActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("auth client not found", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "system:auth-client"),

		errors.Meta(authClientPropsMetaKey{}, p),
		errors.Meta(authClientSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "auth-client.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AuthClientErrInvalidID returns "system:auth-client.invalidID" as *errors.Error
//
// This function is auto-generated.
func AuthClientErrInvalidID(mm ...*authClientActionProps) *errors.Error {
	var p = &authClientActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid ID", nil),

		errors.Meta("type", "invalidID"),
		errors.Meta("resource", "system:auth-client"),

		errors.Meta(authClientPropsMetaKey{}, p),
		errors.Meta(authClientSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "auth-client.errors.invalidID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AuthClientErrStaleData returns "system:auth-client.staleData" as *errors.Error
//
// This function is auto-generated.
func AuthClientErrStaleData(mm ...*authClientActionProps) *errors.Error {
	var p = &authClientActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("auth client was modified by someone else or by a workflow after you've opened it. Please refresh to see the latest updated version", nil),

		errors.Meta("type", "staleData"),
		errors.Meta("resource", "system:auth-client"),

		errors.Meta(authClientPropsMetaKey{}, p),
		errors.Meta(authClientSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "auth-client.errors.staleData"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AuthClientErrMissingName returns "system:auth-client.missingName" as *errors.Error
//
// This function is auto-generated.
func AuthClientErrMissingName(mm ...*authClientActionProps) *errors.Error {
	var p = &authClientActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("missing name", nil),

		errors.Meta("type", "missingName"),
		errors.Meta("resource", "system:auth-client"),

		errors.Meta(authClientPropsMetaKey{}, p),
		errors.Meta(authClientSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "auth-client.errors.missingName"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AuthClientErrUnknownGrantType returns "system:auth-client.unknownGrantType" as *errors.Error
//
// This function is auto-generated.
func AuthClientErrUnknownGrantType(mm ...*authClientActionProps) *errors.Error {
	var p = &authClientActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("unknown grant type", nil),

		errors.Meta("type", "unknownGrantType"),
		errors.Meta("resource", "system:auth-client"),

		errors.Meta(authClientPropsMetaKey{}, p),
		errors.Meta(authClientSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "auth-client.errors.unknownGrantType"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AuthClientErrUnknownScope returns "system:auth-client.unknownScope" as *errors.Error
//
// This function is auto-generated.
func AuthClientErrUnknownScope(mm ...*authClientActionProps) *errors.Error {
	var p = &authClientActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("unknown scope", nil),

		errors.Meta("type", "unknownScope"),
		errors.Meta("resource", "system:auth-client"),

		errors.Meta(authClientPropsMetaKey{}, p),
		errors.Meta(authClientSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "auth-client.errors.unknownScope"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AuthClientErrUnableToChangeDefaultClientHandle returns "system:auth-client.unableToChangeDefaultClientHandle" as *errors.Error
//
// This function is auto-generated.
func AuthClientErrUnableToChangeDefaultClientHandle(mm ...*authClientActionProps) *errors.Error {
	var p = &authClientActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("unable to change the handle of the default auth client", nil),

		errors.Meta("type", "unableToChangeDefaultClientHandle"),
		errors.Meta("resource", "system:auth-client"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(authClientLogMetaKey{}, "failed to update {{authClient}}; unable to change the default auth client handle"),
		errors.Meta(authClientPropsMetaKey{}, p),
		errors.Meta(authClientSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "auth-client.errors.unableToChangeDefaultClientHandle"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AuthClientErrUnableToDisableDefaultClient returns "system:auth-client.unableToDisableDefaultClient" as *errors.Error
//
// This function is auto-generated.
func AuthClientErrUnableToDisableDefaultClient(mm ...*authClientActionProps) *errors.Error {
	var p = &authClientActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("unable to disable the default auth client", nil),

		errors.Meta("type", "unableToDisableDefaultClient"),
		errors.Meta("resource", "system:auth-client"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(authClientLogMetaKey{}, "failed to update {{authClient}}; unable to disable the default auth client"),
		errors.Meta(authClientPropsMetaKey{}, p),
		errors.Meta(authClientSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "auth-client.errors.unableToDisableDefaultClient"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AuthClientErrUnableToDeleteDefaultClient returns "system:auth-client.unableToDeleteDefaultClient" as *errors.Error
//
// This function is auto-generated.
func AuthClientErrUnableToDeleteDefaultClient(mm ...*authClientActionProps) *errors.Error {
	var p = &authClientActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("unable to delete the default auth client", nil),

		errors.Meta("type", "unableToDeleteDefaultClient"),
		errors.Meta("resource", "system:auth-client"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(authClientLogMetaKey{}, "failed to update {{authClient}}; unable to delete the default auth client"),
		errors.Meta(authClientPropsMetaKey{}, p),
		errors.Meta(authClientSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "auth-client.errors.unableToDeleteDefaultClient"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AuthClientErrNotAllowedToRead returns "system:auth-client.notAllowedToRead" as *errors.Error
//
// This function is auto-generated.
func AuthClientErrNotAllowedToRead(mm ...*authClientActionProps) *errors.Error {
	var p = &authClientActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to read this auth client", nil),

		errors.Meta("type", "notAllowedToRead"),
		errors.Meta("resource", "system:auth-client"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(authClientLogMetaKey{}, "failed to read {{authClient}}; insufficient permissions"),
		errors.Meta(authClientPropsMetaKey{}, p),
		errors.Meta(authClientSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "auth-client.errors.notAllowedToRead"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AuthClientErrNotAllowedToSearch returns "system:auth-client.notAllowedToSearch" as *errors.Error
//
// This function is auto-generated.
func AuthClientErrNotAllowedToSearch(mm ...*authClientActionProps) *errors.Error {
	var p = &authClientActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to search or list auth clients", nil),

		errors.Meta("type", "notAllowedToSearch"),
		errors.Meta("resource", "system:auth-client"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(authClientLogMetaKey{}, "failed to search or list authClient; insufficient permissions"),
		errors.Meta(authClientPropsMetaKey{}, p),
		errors.Meta(authClientSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "auth-client.errors.notAllowedToSearch"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AuthClientErrNotAllowedToCreate returns "system:auth-client.notAllowedToCreate" as *errors.Error
//
// This function is auto-generated.
func AuthClientErrNotAllowedToCreate(mm ...*authClientActionProps) *errors.Error {
	var p = &authClientActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to create auth clients", nil),

		errors.Meta("type", "notAllowedToCreate"),
		errors.Meta("resource", "system:auth-client"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(authClientLogMetaKey{}, "failed to create authClient; insufficient permissions"),
		errors.Meta(authClientPropsMetaKey{}, p),
		errors.Meta(authClientSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "auth-client.errors.notAllowedToCreate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AuthClientErrNotAllowedToImpersonate returns "system:auth-client.notAllowedToImpersonate" as *errors.Error
//
// This function is auto-generated.
func AuthClientErrNotAllowedToImpersonate(mm ...*authClientActionProps) *errors.Error {
	var p = &authClientActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to impersonate the selected user", nil),

		errors.Meta("type", "notAllowedToImpersonate"),
		errors.Meta("resource", "system:auth-client"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(authClientLogMetaKey{}, "failed to set impersonated user on authClient; insufficient permissions"),
		errors.Meta(authClientPropsMetaKey{}, p),
		errors.Meta(authClientSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "auth-client.errors.notAllowedToImpersonate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AuthClientErrNotAllowedToForceRoles returns "system:auth-client.notAllowedToForceRoles" as *errors.Error
//
// This function is auto-generated.
func AuthClientErrNotAllowedToForceRoles(mm ...*authClientActionProps) *errors.Error {
	var p = &authClientActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to force the selected roles", nil),

		errors.Meta("type", "notAllowedToForceRoles"),
		errors.Meta("resource", "system:auth-client"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(authClientLogMetaKey{}, "failed to set forced roles on authClient; insufficient permissions"),
		errors.Meta(authClientPropsMetaKey{}, p),
		errors.Meta(authClientSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "auth-client.errors.notAllowedToForceRoles"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AuthClientErrRoleNotInProject returns "system:auth-client.roleNotInProject" as *errors.Error
//
// This function is auto-generated.
func AuthClientErrRoleNotInProject(mm ...*authClientActionProps) *errors.Error {
	var p = &authClientActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a project's auth client may permit, prohibit or force only the project's own end-user roles", nil),

		errors.Meta("type", "roleNotInProject"),
		errors.Meta("resource", "system:auth-client"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(authClientLogMetaKey{}, "failed to save {{authClient}}; a role is not one of the project's end-user roles"),
		errors.Meta(authClientPropsMetaKey{}, p),
		errors.Meta(authClientSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "auth-client.errors.roleNotInProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AuthClientErrUserGroupNotInProject returns "system:auth-client.userGroupNotInProject" as *errors.Error
//
// This function is auto-generated.
func AuthClientErrUserGroupNotInProject(mm ...*authClientActionProps) *errors.Error {
	var p = &authClientActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a project's auth client may put people only in the default sign-up group or one of the project's own user groups", nil),

		errors.Meta("type", "userGroupNotInProject"),
		errors.Meta("resource", "system:auth-client"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(authClientLogMetaKey{}, "failed to save {{authClient}}; the user group is not one the project may use"),
		errors.Meta(authClientPropsMetaKey{}, p),
		errors.Meta(authClientSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "auth-client.errors.userGroupNotInProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AuthClientErrImpersonateUserNotInProject returns "system:auth-client.impersonateUserNotInProject" as *errors.Error
//
// This function is auto-generated.
func AuthClientErrImpersonateUserNotInProject(mm ...*authClientActionProps) *errors.Error {
	var p = &authClientActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a project's auth client may act only as one of the project's end-users or members", nil),

		errors.Meta("type", "impersonateUserNotInProject"),
		errors.Meta("resource", "system:auth-client"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(authClientLogMetaKey{}, "failed to save {{authClient}}; the user it acts as is not one of the project's end-users or members"),
		errors.Meta(authClientPropsMetaKey{}, p),
		errors.Meta(authClientSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "auth-client.errors.impersonateUserNotInProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AuthClientErrNotAllowedToUpdate returns "system:auth-client.notAllowedToUpdate" as *errors.Error
//
// This function is auto-generated.
func AuthClientErrNotAllowedToUpdate(mm ...*authClientActionProps) *errors.Error {
	var p = &authClientActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to update this auth client", nil),

		errors.Meta("type", "notAllowedToUpdate"),
		errors.Meta("resource", "system:auth-client"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(authClientLogMetaKey{}, "failed to update {{authClient}}; insufficient permissions"),
		errors.Meta(authClientPropsMetaKey{}, p),
		errors.Meta(authClientSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "auth-client.errors.notAllowedToUpdate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AuthClientErrNotAllowedToDelete returns "system:auth-client.notAllowedToDelete" as *errors.Error
//
// This function is auto-generated.
func AuthClientErrNotAllowedToDelete(mm ...*authClientActionProps) *errors.Error {
	var p = &authClientActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to delete this auth client", nil),

		errors.Meta("type", "notAllowedToDelete"),
		errors.Meta("resource", "system:auth-client"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(authClientLogMetaKey{}, "failed to delete {{authClient}}; insufficient permissions"),
		errors.Meta(authClientPropsMetaKey{}, p),
		errors.Meta(authClientSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "auth-client.errors.notAllowedToDelete"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// AuthClientErrNotAllowedToUndelete returns "system:auth-client.notAllowedToUndelete" as *errors.Error
//
// This function is auto-generated.
func AuthClientErrNotAllowedToUndelete(mm ...*authClientActionProps) *errors.Error {
	var p = &authClientActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to undelete this auth client", nil),

		errors.Meta("type", "notAllowedToUndelete"),
		errors.Meta("resource", "system:auth-client"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(authClientLogMetaKey{}, "failed to undelete {{authClient}}; insufficient permissions"),
		errors.Meta(authClientPropsMetaKey{}, p),
		errors.Meta(authClientSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "auth-client.errors.notAllowedToUndelete"),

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
func (svc authClient) recordAction(ctx context.Context, props *authClientActionProps, actionFn func(...*authClientActionProps) *authClientAction, err error, diff ...any) error {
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
		if s, ok := m[authClientSeverityMetaKey{}].(actionlog.Severity); ok {
			a.Severity = s
		}
		if log := m.AsString(authClientLogMetaKey{}); log != "" {
			a.Description = props.Format(log, err)
		}

		if p, has := m[authClientPropsMetaKey{}]; has {
			a.Meta = p.(*authClientActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
