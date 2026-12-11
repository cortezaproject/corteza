package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// system/service/configured_connection_actions.yaml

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
	configuredConnectionActionProps struct {
		connection *types.ConfiguredConnection
		new        *types.ConfiguredConnection
		update     *types.ConfiguredConnection
		filter     *types.ConfiguredConnectionFilter
		diff       []*revisions.Change
		old        json.RawMessage
		before     any

		// the ID reserved by begin, and when it was
		actionID uint64
		beganAt  time.Time
	}

	configuredConnectionAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *configuredConnectionActionProps
	}

	configuredConnectionLogMetaKey      struct{}
	configuredConnectionPropsMetaKey    struct{}
	configuredConnectionSeverityMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setConnection updates configuredConnectionActionProps's connection
//
// This function is auto-generated.
func (p *configuredConnectionActionProps) setConnection(connection *types.ConfiguredConnection) *configuredConnectionActionProps {
	p.connection = connection
	return p
}

// setNew updates configuredConnectionActionProps's new
//
// This function is auto-generated.
func (p *configuredConnectionActionProps) setNew(new *types.ConfiguredConnection) *configuredConnectionActionProps {
	p.new = new
	return p
}

// setUpdate updates configuredConnectionActionProps's update
//
// This function is auto-generated.
func (p *configuredConnectionActionProps) setUpdate(update *types.ConfiguredConnection) *configuredConnectionActionProps {
	p.update = update
	return p
}

// setFilter updates configuredConnectionActionProps's filter
//
// This function is auto-generated.
func (p *configuredConnectionActionProps) setFilter(filter *types.ConfiguredConnectionFilter) *configuredConnectionActionProps {
	p.filter = filter
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *configuredConnectionActionProps) setDiff(diff []*revisions.Change) *configuredConnectionActionProps {
	p.diff = diff
	return p
}

// begin reserves the ID of the action these props describe, before what it
// causes runs: the returned context runs that, with the action as its parent.
// The action is logged at the time it began, ahead of what it caused.
//
// This function is auto-generated.
func (p *configuredConnectionActionProps) begin(ctx context.Context) context.Context {
	ctx, p.actionID = actionlog.Begin(ctx)
	p.beganAt = time.Now()
	return ctx
}

// setOld stores the JSON snapshot of the resource before the update, in the
// shape the action log diffs it.
//
// This function is auto-generated.
func (p *configuredConnectionActionProps) setOld(v any) *configuredConnectionActionProps {
	p.old, _ = json.Marshal(actionlog.LoggedState(v))
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *configuredConnectionActionProps) setBefore(v any) *configuredConnectionActionProps {
	p.before = v
	return p
}

// Serialize converts configuredConnectionActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p configuredConnectionActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.connection != nil {
		m.Set("connection.name", p.connection.Name, true)
		m.Set("connection.ID", p.connection.ID, true)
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
		m.Set("filter.connectionID", p.filter.ConnectionID, true)
		m.Set("filter.query", p.filter.Query, true)
		m.Set("filter.status", p.filter.Status, true)
	}

	return m
}

// tr translates string and replaces meta value placeholder with values
//
// This function is auto-generated.
func (p configuredConnectionActionProps) Format(in string, err error) string {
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

	if p.connection == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{connection}}", "connection")
		pairs = append(pairs, "{{connection.name}}", "connection")
		pairs = append(pairs, "{{connection.ID}}", "connection")
	} else {
		// replacement for "{{connection}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{connection}}",
			actionlog.Subject(
				"connection",
				p.connection.ID,
				p.connection.Name,
			),
		)
		pairs = append(pairs, "{{connection.name}}", fns(p.connection.Name))
		pairs = append(pairs, "{{connection.ID}}", fns(p.connection.ID))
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
		pairs = append(pairs, "{{filter.connectionID}}", "filter")
		pairs = append(pairs, "{{filter.query}}", "filter")
		pairs = append(pairs, "{{filter.status}}", "filter")
	} else {
		// replacement for "{{filter}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{filter}}",
			actionlog.Subject(
				"filter",
				p.filter.ConnectionID,
				p.filter.Query,
				p.filter.Status,
			),
		)
		pairs = append(pairs, "{{filter.connectionID}}", fns(p.filter.ConnectionID))
		pairs = append(pairs, "{{filter.query}}", fns(p.filter.Query))
		pairs = append(pairs, "{{filter.status}}", fns(p.filter.Status))
	}
	return strings.NewReplacer(pairs...).Replace(in)
}

// *********************************************************************************************************************
// *********************************************************************************************************************
// Action methods

// String returns loggable description as string
//
// This function is auto-generated.
func (a *configuredConnectionAction) String() string {
	var props = &configuredConnectionActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *configuredConnectionAction) ToAction() *actionlog.Action {
	resource := e.resource
	var resourceProjectID uint64
	var resourceRevisionID uint64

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

// ConfiguredConnectionActionSearch returns "system:configured-connection.search" action
//
// This function is auto-generated.
func ConfiguredConnectionActionSearch(props ...*configuredConnectionActionProps) *configuredConnectionAction {
	a := &configuredConnectionAction{
		timestamp: time.Now(),
		resource:  "system:configured-connection",
		action:    "search",
		log:       "searched for matching connections",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ConfiguredConnectionActionLookup returns "system:configured-connection.lookup" action
//
// This function is auto-generated.
func ConfiguredConnectionActionLookup(props ...*configuredConnectionActionProps) *configuredConnectionAction {
	a := &configuredConnectionAction{
		timestamp: time.Now(),
		resource:  "system:configured-connection",
		action:    "lookup",
		log:       "looked-up for a {{connection}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ConfiguredConnectionActionCreate returns "system:configured-connection.create" action
//
// This function is auto-generated.
func ConfiguredConnectionActionCreate(props ...*configuredConnectionActionProps) *configuredConnectionAction {
	a := &configuredConnectionAction{
		timestamp: time.Now(),
		resource:  "system:configured-connection",
		action:    "create",
		log:       "created {{connection}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ConfiguredConnectionActionUpdate returns "system:configured-connection.update" action
//
// This function is auto-generated.
func ConfiguredConnectionActionUpdate(props ...*configuredConnectionActionProps) *configuredConnectionAction {
	a := &configuredConnectionAction{
		timestamp: time.Now(),
		resource:  "system:configured-connection",
		action:    "update",
		log:       "updated {{connection}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ConfiguredConnectionActionDelete returns "system:configured-connection.delete" action
//
// This function is auto-generated.
func ConfiguredConnectionActionDelete(props ...*configuredConnectionActionProps) *configuredConnectionAction {
	a := &configuredConnectionAction{
		timestamp: time.Now(),
		resource:  "system:configured-connection",
		action:    "delete",
		log:       "deleted {{connection}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ConfiguredConnectionActionEnable returns "system:configured-connection.enable" action
//
// This function is auto-generated.
func ConfiguredConnectionActionEnable(props ...*configuredConnectionActionProps) *configuredConnectionAction {
	a := &configuredConnectionAction{
		timestamp: time.Now(),
		resource:  "system:configured-connection",
		action:    "enable",
		log:       "enabled {{connection}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ConfiguredConnectionActionCheck returns "system:configured-connection.check" action
//
// This function is auto-generated.
func ConfiguredConnectionActionCheck(props ...*configuredConnectionActionProps) *configuredConnectionAction {
	a := &configuredConnectionAction{
		timestamp: time.Now(),
		resource:  "system:configured-connection",
		action:    "check",
		log:       "checked connectivity for {{connection}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ConfiguredConnectionActionRefreshDiscovery returns "system:configured-connection.refreshDiscovery" action
//
// This function is auto-generated.
func ConfiguredConnectionActionRefreshDiscovery(props ...*configuredConnectionActionProps) *configuredConnectionAction {
	a := &configuredConnectionAction{
		timestamp: time.Now(),
		resource:  "system:configured-connection",
		action:    "refreshDiscovery",
		log:       "refreshed discovery for {{connection}}",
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

// ConfiguredConnectionErrGeneric returns "system:configured-connection.generic" as *errors.Error
//
// This function is auto-generated.
func ConfiguredConnectionErrGeneric(mm ...*configuredConnectionActionProps) *errors.Error {
	var p = &configuredConnectionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "system:configured-connection"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(configuredConnectionLogMetaKey{}, "{{err}}"),
		errors.Meta(configuredConnectionPropsMetaKey{}, p),
		errors.Meta(configuredConnectionSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "configured-connection.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ConfiguredConnectionErrNotFound returns "system:configured-connection.notFound" as *errors.Error
//
// This function is auto-generated.
func ConfiguredConnectionErrNotFound(mm ...*configuredConnectionActionProps) *errors.Error {
	var p = &configuredConnectionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("connection not found", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "system:configured-connection"),

		errors.Meta(configuredConnectionPropsMetaKey{}, p),
		errors.Meta(configuredConnectionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "configured-connection.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ConfiguredConnectionErrInvalidID returns "system:configured-connection.invalidID" as *errors.Error
//
// This function is auto-generated.
func ConfiguredConnectionErrInvalidID(mm ...*configuredConnectionActionProps) *errors.Error {
	var p = &configuredConnectionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid ID", nil),

		errors.Meta("type", "invalidID"),
		errors.Meta("resource", "system:configured-connection"),

		errors.Meta(configuredConnectionPropsMetaKey{}, p),
		errors.Meta(configuredConnectionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "configured-connection.errors.invalidID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ConfiguredConnectionErrDeletionNotSupported returns "system:configured-connection.deletionNotSupported" as *errors.Error
//
// This function is auto-generated.
func ConfiguredConnectionErrDeletionNotSupported(mm ...*configuredConnectionActionProps) *errors.Error {
	var p = &configuredConnectionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("connection deletion is not yet supported", nil),

		errors.Meta("type", "deletionNotSupported"),
		errors.Meta("resource", "system:configured-connection"),

		errors.Meta(configuredConnectionPropsMetaKey{}, p),
		errors.Meta(configuredConnectionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "configured-connection.errors.deletionNotSupported"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ConfiguredConnectionErrCannotUpdateInstalled returns "system:configured-connection.cannotUpdateInstalled" as *errors.Error
//
// This function is auto-generated.
func ConfiguredConnectionErrCannotUpdateInstalled(mm ...*configuredConnectionActionProps) *errors.Error {
	var p = &configuredConnectionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("cannot update installed connection", nil),

		errors.Meta("type", "cannotUpdateInstalled"),
		errors.Meta("resource", "system:configured-connection"),

		errors.Meta(configuredConnectionPropsMetaKey{}, p),
		errors.Meta(configuredConnectionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "configured-connection.errors.cannotUpdateInstalled"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ConfiguredConnectionErrNotAllowedToRead returns "system:configured-connection.notAllowedToRead" as *errors.Error
//
// This function is auto-generated.
func ConfiguredConnectionErrNotAllowedToRead(mm ...*configuredConnectionActionProps) *errors.Error {
	var p = &configuredConnectionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to read this connection", nil),

		errors.Meta("type", "notAllowedToRead"),
		errors.Meta("resource", "system:configured-connection"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(configuredConnectionLogMetaKey{}, "failed to read {{connection.name}}; insufficient permissions"),
		errors.Meta(configuredConnectionPropsMetaKey{}, p),
		errors.Meta(configuredConnectionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "configured-connection.errors.notAllowedToRead"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ConfiguredConnectionErrNotAllowedToCreate returns "system:configured-connection.notAllowedToCreate" as *errors.Error
//
// This function is auto-generated.
func ConfiguredConnectionErrNotAllowedToCreate(mm ...*configuredConnectionActionProps) *errors.Error {
	var p = &configuredConnectionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to create configured connections", nil),

		errors.Meta("type", "notAllowedToCreate"),
		errors.Meta("resource", "system:configured-connection"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(configuredConnectionLogMetaKey{}, "failed to create configured connections; insufficient permissions"),
		errors.Meta(configuredConnectionPropsMetaKey{}, p),
		errors.Meta(configuredConnectionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "configured-connection.errors.notAllowedToCreate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ConfiguredConnectionErrNotAllowedToSearch returns "system:configured-connection.notAllowedToSearch" as *errors.Error
//
// This function is auto-generated.
func ConfiguredConnectionErrNotAllowedToSearch(mm ...*configuredConnectionActionProps) *errors.Error {
	var p = &configuredConnectionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to search connections", nil),

		errors.Meta("type", "notAllowedToSearch"),
		errors.Meta("resource", "system:configured-connection"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(configuredConnectionLogMetaKey{}, "failed to search for connections; insufficient permissions"),
		errors.Meta(configuredConnectionPropsMetaKey{}, p),
		errors.Meta(configuredConnectionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "configured-connection.errors.notAllowedToSearch"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ConfiguredConnectionErrNotAllowedToInstall returns "system:configured-connection.notAllowedToInstall" as *errors.Error
//
// This function is auto-generated.
func ConfiguredConnectionErrNotAllowedToInstall(mm ...*configuredConnectionActionProps) *errors.Error {
	var p = &configuredConnectionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to install connections", nil),

		errors.Meta("type", "notAllowedToInstall"),
		errors.Meta("resource", "system:configured-connection"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(configuredConnectionLogMetaKey{}, "failed to install connection; insufficient permissions"),
		errors.Meta(configuredConnectionPropsMetaKey{}, p),
		errors.Meta(configuredConnectionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "configured-connection.errors.notAllowedToInstall"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ConfiguredConnectionErrNotAllowedToDelete returns "system:configured-connection.notAllowedToDelete" as *errors.Error
//
// This function is auto-generated.
func ConfiguredConnectionErrNotAllowedToDelete(mm ...*configuredConnectionActionProps) *errors.Error {
	var p = &configuredConnectionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to delete this connection", nil),

		errors.Meta("type", "notAllowedToDelete"),
		errors.Meta("resource", "system:configured-connection"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(configuredConnectionLogMetaKey{}, "failed to delete {{connection.name}}; insufficient permissions"),
		errors.Meta(configuredConnectionPropsMetaKey{}, p),
		errors.Meta(configuredConnectionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "configured-connection.errors.notAllowedToDelete"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ConfiguredConnectionErrNotAllowedToUpdate returns "system:configured-connection.notAllowedToUpdate" as *errors.Error
//
// This function is auto-generated.
func ConfiguredConnectionErrNotAllowedToUpdate(mm ...*configuredConnectionActionProps) *errors.Error {
	var p = &configuredConnectionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to update this connection", nil),

		errors.Meta("type", "notAllowedToUpdate"),
		errors.Meta("resource", "system:configured-connection"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(configuredConnectionLogMetaKey{}, "failed to update {{connection.name}}; insufficient permissions"),
		errors.Meta(configuredConnectionPropsMetaKey{}, p),
		errors.Meta(configuredConnectionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "configured-connection.errors.notAllowedToUpdate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ConfiguredConnectionErrOtherProject returns "system:configured-connection.otherProject" as *errors.Error
//
// This function is auto-generated.
func ConfiguredConnectionErrOtherProject(mm ...*configuredConnectionActionProps) *errors.Error {
	var p = &configuredConnectionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("this connection belongs to another project; an automation uses only the connections of its own project", nil),

		errors.Meta("type", "otherProject"),
		errors.Meta("resource", "system:configured-connection"),

		errors.Meta(configuredConnectionPropsMetaKey{}, p),
		errors.Meta(configuredConnectionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "configured-connection.errors.otherProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ConfiguredConnectionErrNotPermittedInProject returns "system:configured-connection.notPermittedInProject" as *errors.Error
//
// This function is auto-generated.
func ConfiguredConnectionErrNotPermittedInProject(mm ...*configuredConnectionActionProps) *errors.Error {
	var p = &configuredConnectionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("this connector is not permitted in the project; permit it in Setup › Connections first", nil),

		errors.Meta("type", "notPermittedInProject"),
		errors.Meta("resource", "system:configured-connection"),

		errors.Meta(configuredConnectionPropsMetaKey{}, p),
		errors.Meta(configuredConnectionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "configured-connection.errors.notPermittedInProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ConfiguredConnectionErrProjectNotFound returns "system:configured-connection.projectNotFound" as *errors.Error
//
// This function is auto-generated.
func ConfiguredConnectionErrProjectNotFound(mm ...*configuredConnectionActionProps) *errors.Error {
	var p = &configuredConnectionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the project this connection is for does not exist", nil),

		errors.Meta("type", "projectNotFound"),
		errors.Meta("resource", "system:configured-connection"),

		errors.Meta(configuredConnectionPropsMetaKey{}, p),
		errors.Meta(configuredConnectionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "configured-connection.errors.projectNotFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ConfiguredConnectionErrUnavailable returns "system:configured-connection.unavailable" as *errors.Error
//
// This function is auto-generated.
func ConfiguredConnectionErrUnavailable(mm ...*configuredConnectionActionProps) *errors.Error {
	var p = &configuredConnectionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the connection \"{{connection.name}}\" does not exist or is not active, so nothing was sent through it; choose another connection in the step", nil),

		errors.Meta("type", "unavailable"),
		errors.Meta("resource", "system:configured-connection"),

		errors.Meta(configuredConnectionPropsMetaKey{}, p),
		errors.Meta(configuredConnectionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "configured-connection.errors.unavailable"),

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
func (svc configuredConnection) recordAction(ctx context.Context, props *configuredConnectionActionProps, actionFn func(...*configuredConnectionActionProps) *configuredConnectionAction, err error, diff ...any) error {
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
	a.Severity = actionlog.Warning
	// the action's own message describes it succeeding
	a.Description = "failed: " + a.Description

	switch c := err.(type) {
	case *errors.Error:
		m := c.Meta()

		a.Error = err.Error()
		if s, ok := m[configuredConnectionSeverityMetaKey{}].(actionlog.Severity); ok {
			a.Severity = s
		}
		if log := m.AsString(configuredConnectionLogMetaKey{}); log != "" {
			a.Description = props.Format(log, err)
		}

		if p, has := m[configuredConnectionPropsMetaKey{}]; has {
			a.Meta = p.(*configuredConnectionActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
