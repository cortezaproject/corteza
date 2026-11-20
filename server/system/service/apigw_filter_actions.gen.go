package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// system/service/apigw_filter_actions.yaml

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
	apigwFilterActionProps struct {
		filter *types.ApigwFilter
		search *types.ApigwFilterFilter
		diff   []*revisions.Change
		old    json.RawMessage
		before any

		// the ID reserved by begin, and when it was
		actionID uint64
		beganAt  time.Time
	}

	apigwFilterAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *apigwFilterActionProps
	}

	apigwFilterLogMetaKey      struct{}
	apigwFilterPropsMetaKey    struct{}
	apigwFilterSeverityMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setFilter updates apigwFilterActionProps's filter
//
// This function is auto-generated.
func (p *apigwFilterActionProps) setFilter(filter *types.ApigwFilter) *apigwFilterActionProps {
	p.filter = filter
	return p
}

// setSearch updates apigwFilterActionProps's search
//
// This function is auto-generated.
func (p *apigwFilterActionProps) setSearch(search *types.ApigwFilterFilter) *apigwFilterActionProps {
	p.search = search
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *apigwFilterActionProps) setDiff(diff []*revisions.Change) *apigwFilterActionProps {
	p.diff = diff
	return p
}

// begin reserves the ID of the action these props describe, before what it
// causes runs: the returned context runs that, with the action as its parent.
// The action is logged at the time it began, ahead of what it caused.
//
// This function is auto-generated.
func (p *apigwFilterActionProps) begin(ctx context.Context) context.Context {
	ctx, p.actionID = actionlog.Begin(ctx)
	p.beganAt = time.Now()
	return ctx
}

// setOld stores the JSON snapshot of the resource before the update, in the
// shape the action log diffs it.
//
// This function is auto-generated.
func (p *apigwFilterActionProps) setOld(v any) *apigwFilterActionProps {
	p.old, _ = json.Marshal(actionlog.LoggedState(v))
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *apigwFilterActionProps) setBefore(v any) *apigwFilterActionProps {
	p.before = v
	return p
}

// Serialize converts apigwFilterActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p apigwFilterActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.filter != nil {
		m.Set("filter.ID", p.filter.ID, true)
		m.Set("filter.ref", p.filter.Ref, true)
	}
	if p.search != nil {
		m.Set("search.kind", p.search.Kind, true)
	}

	return m
}

// tr translates string and replaces meta value placeholder with values
//
// This function is auto-generated.
func (p apigwFilterActionProps) Format(in string, err error) string {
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

	if p.filter == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{filter}}", "filter")
		pairs = append(pairs, "{{filter.ID}}", "filter")
		pairs = append(pairs, "{{filter.ref}}", "filter")
	} else {
		// replacement for "{{filter}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{filter}}",
			actionlog.Subject(
				"filter",
				p.filter.ID,
				p.filter.Ref,
			),
		)
		pairs = append(pairs, "{{filter.ID}}", fns(p.filter.ID))
		pairs = append(pairs, "{{filter.ref}}", fns(p.filter.Ref))
	}

	if p.search == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{search}}", "search")
		pairs = append(pairs, "{{search.kind}}", "search")
	} else {
		// replacement for "{{search}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{search}}",
			actionlog.Subject(
				"search",
				p.search.Kind,
			),
		)
		pairs = append(pairs, "{{search.kind}}", fns(p.search.Kind))
	}
	return strings.NewReplacer(pairs...).Replace(in)
}

// *********************************************************************************************************************
// *********************************************************************************************************************
// Action methods

// String returns loggable description as string
//
// This function is auto-generated.
func (a *apigwFilterAction) String() string {
	var props = &apigwFilterActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *apigwFilterAction) ToAction() *actionlog.Action {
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

// ApigwFilterActionSearch returns "system:filter.search" action
//
// This function is auto-generated.
func ApigwFilterActionSearch(props ...*apigwFilterActionProps) *apigwFilterAction {
	a := &apigwFilterAction{
		timestamp: time.Now(),
		resource:  "system:filter",
		action:    "search",
		log:       "searched for filter",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ApigwFilterActionLookup returns "system:filter.lookup" action
//
// This function is auto-generated.
func ApigwFilterActionLookup(props ...*apigwFilterActionProps) *apigwFilterAction {
	a := &apigwFilterAction{
		timestamp: time.Now(),
		resource:  "system:filter",
		action:    "lookup",
		log:       "looked-up for a {{filter}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ApigwFilterActionCreate returns "system:filter.create" action
//
// This function is auto-generated.
func ApigwFilterActionCreate(props ...*apigwFilterActionProps) *apigwFilterAction {
	a := &apigwFilterAction{
		timestamp: time.Now(),
		resource:  "system:filter",
		action:    "create",
		log:       "created {{filter}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ApigwFilterActionUpdate returns "system:filter.update" action
//
// This function is auto-generated.
func ApigwFilterActionUpdate(props ...*apigwFilterActionProps) *apigwFilterAction {
	a := &apigwFilterAction{
		timestamp: time.Now(),
		resource:  "system:filter",
		action:    "update",
		log:       "updated {{filter}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ApigwFilterActionDelete returns "system:filter.delete" action
//
// This function is auto-generated.
func ApigwFilterActionDelete(props ...*apigwFilterActionProps) *apigwFilterAction {
	a := &apigwFilterAction{
		timestamp: time.Now(),
		resource:  "system:filter",
		action:    "delete",
		log:       "deleted {{filter}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ApigwFilterActionUndelete returns "system:filter.undelete" action
//
// This function is auto-generated.
func ApigwFilterActionUndelete(props ...*apigwFilterActionProps) *apigwFilterAction {
	a := &apigwFilterAction{
		timestamp: time.Now(),
		resource:  "system:filter",
		action:    "undelete",
		log:       "undeleted {{filter}}",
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

// ApigwFilterErrGeneric returns "system:filter.generic" as *errors.Error
//
// This function is auto-generated.
func ApigwFilterErrGeneric(mm ...*apigwFilterActionProps) *errors.Error {
	var p = &apigwFilterActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "system:filter"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(apigwFilterLogMetaKey{}, "{{err}}"),
		errors.Meta(apigwFilterPropsMetaKey{}, p),
		errors.Meta(apigwFilterSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "apigw-filter.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApigwFilterErrNotFound returns "system:filter.notFound" as *errors.Error
//
// This function is auto-generated.
func ApigwFilterErrNotFound(mm ...*apigwFilterActionProps) *errors.Error {
	var p = &apigwFilterActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("filter not found", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "system:filter"),

		errors.Meta(apigwFilterPropsMetaKey{}, p),
		errors.Meta(apigwFilterSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "apigw-filter.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApigwFilterErrInvalidID returns "system:filter.invalidID" as *errors.Error
//
// This function is auto-generated.
func ApigwFilterErrInvalidID(mm ...*apigwFilterActionProps) *errors.Error {
	var p = &apigwFilterActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid ID", nil),

		errors.Meta("type", "invalidID"),
		errors.Meta("resource", "system:filter"),

		errors.Meta(apigwFilterPropsMetaKey{}, p),
		errors.Meta(apigwFilterSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "apigw-filter.errors.invalidID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApigwFilterErrInvalidRoute returns "system:filter.invalidRoute" as *errors.Error
//
// This function is auto-generated.
func ApigwFilterErrInvalidRoute(mm ...*apigwFilterActionProps) *errors.Error {
	var p = &apigwFilterActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid route", nil),

		errors.Meta("type", "invalidRoute"),
		errors.Meta("resource", "system:filter"),

		errors.Meta(apigwFilterPropsMetaKey{}, p),
		errors.Meta(apigwFilterSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "apigw-filter.errors.invalidRoute"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApigwFilterErrStaleData returns "system:filter.staleData" as *errors.Error
//
// This function is auto-generated.
func ApigwFilterErrStaleData(mm ...*apigwFilterActionProps) *errors.Error {
	var p = &apigwFilterActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("filter was modified by someone else or by a workflow after you've opened it. Please refresh to see the latest updated version", nil),

		errors.Meta("type", "staleData"),
		errors.Meta("resource", "system:filter"),

		errors.Meta(apigwFilterPropsMetaKey{}, p),
		errors.Meta(apigwFilterSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "apigw-filter.errors.staleData"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApigwFilterErrAsyncRouteTooManyProcessers returns "system:filter.asyncRouteTooManyProcessers" as *errors.Error
//
// This function is auto-generated.
func ApigwFilterErrAsyncRouteTooManyProcessers(mm ...*apigwFilterActionProps) *errors.Error {
	var p = &apigwFilterActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("processer already exists for this async route", nil),

		errors.Meta("type", "asyncRouteTooManyProcessers"),
		errors.Meta("resource", "system:filter"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(apigwFilterLogMetaKey{}, "failed to add {{filter}}; too many processers, async route"),
		errors.Meta(apigwFilterPropsMetaKey{}, p),
		errors.Meta(apigwFilterSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "apigw-filter.errors.asyncRouteTooManyProcessers"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ApigwFilterErrAsyncRouteTooManyAfterFilters returns "system:filter.asyncRouteTooManyAfterFilters" as *errors.Error
//
// This function is auto-generated.
func ApigwFilterErrAsyncRouteTooManyAfterFilters(mm ...*apigwFilterActionProps) *errors.Error {
	var p = &apigwFilterActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("no after filters are allowd for this async route", nil),

		errors.Meta("type", "asyncRouteTooManyAfterFilters"),
		errors.Meta("resource", "system:filter"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(apigwFilterLogMetaKey{}, "failed to add {{filter}}; too many afterfilters, async route"),
		errors.Meta(apigwFilterPropsMetaKey{}, p),
		errors.Meta(apigwFilterSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "apigw-filter.errors.asyncRouteTooManyAfterFilters"),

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
func (svc apigwFilter) recordAction(ctx context.Context, props *apigwFilterActionProps, actionFn func(...*apigwFilterActionProps) *apigwFilterAction, err error, diff ...any) error {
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
		if s, ok := m[apigwFilterSeverityMetaKey{}].(actionlog.Severity); ok {
			a.Severity = s
		}
		if log := m.AsString(apigwFilterLogMetaKey{}); log != "" {
			a.Description = props.Format(log, err)
		}

		if p, has := m[apigwFilterPropsMetaKey{}]; has {
			a.Meta = p.(*apigwFilterActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
