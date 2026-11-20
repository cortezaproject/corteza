package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// system/service/report_actions.yaml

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
	reportActionProps struct {
		report *types.Report
		new    *types.Report
		update *types.Report
		filter *types.ReportFilter
		diff   []*revisions.Change
		old    json.RawMessage
		before any

		// the ID reserved by begin, and when it was
		actionID uint64
		beganAt  time.Time
	}

	reportAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *reportActionProps
	}

	reportLogMetaKey      struct{}
	reportPropsMetaKey    struct{}
	reportSeverityMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setReport updates reportActionProps's report
//
// This function is auto-generated.
func (p *reportActionProps) setReport(report *types.Report) *reportActionProps {
	p.report = report
	return p
}

// setNew updates reportActionProps's new
//
// This function is auto-generated.
func (p *reportActionProps) setNew(new *types.Report) *reportActionProps {
	p.new = new
	return p
}

// setUpdate updates reportActionProps's update
//
// This function is auto-generated.
func (p *reportActionProps) setUpdate(update *types.Report) *reportActionProps {
	p.update = update
	return p
}

// setFilter updates reportActionProps's filter
//
// This function is auto-generated.
func (p *reportActionProps) setFilter(filter *types.ReportFilter) *reportActionProps {
	p.filter = filter
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *reportActionProps) setDiff(diff []*revisions.Change) *reportActionProps {
	p.diff = diff
	return p
}

// begin reserves the ID of the action these props describe, before what it
// causes runs: the returned context runs that, with the action as its parent.
// The action is logged at the time it began, ahead of what it caused.
//
// This function is auto-generated.
func (p *reportActionProps) begin(ctx context.Context) context.Context {
	ctx, p.actionID = actionlog.Begin(ctx)
	p.beganAt = time.Now()
	return ctx
}

// setOld stores the JSON snapshot of the resource before the update, in the
// shape the action log diffs it.
//
// This function is auto-generated.
func (p *reportActionProps) setOld(v any) *reportActionProps {
	p.old, _ = json.Marshal(actionlog.LoggedState(v))
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *reportActionProps) setBefore(v any) *reportActionProps {
	p.before = v
	return p
}

// Serialize converts reportActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p reportActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.report != nil {
		m.Set("report.handle", p.report.Handle, true)
		m.Set("report.ID", p.report.ID, true)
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
func (p reportActionProps) Format(in string, err error) string {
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

	if p.report == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{report}}", "report")
		pairs = append(pairs, "{{report.handle}}", "report")
		pairs = append(pairs, "{{report.ID}}", "report")
	} else {
		// replacement for "{{report}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{report}}",
			actionlog.Subject(
				"report",
				p.report.ID,
				p.report.Handle,
			),
		)
		pairs = append(pairs, "{{report.handle}}", fns(p.report.Handle))
		pairs = append(pairs, "{{report.ID}}", fns(p.report.ID))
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
func (a *reportAction) String() string {
	var props = &reportActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *reportAction) ToAction() *actionlog.Action {
	resource := e.resource
	var resourceProjectID uint64
	var resourceRevisionID uint64
	if e.props != nil && e.props.report != nil {
		if r, ok := any(e.props.report).(actionlog.RbacResourcer); ok {
			resource = r.RbacResource()
		}

		// Attribute the event to the project owning the affected resource. This is
		// independent of the request scope, so the log stays filterable per project
		// on routes that carry no project.
		if r, ok := any(e.props.report).(actionlog.ProjectResourcer); ok {
			resourceProjectID = r.ProjectRef()
		}

		// Attribute the event to the revision owning (or assigned to) the affected
		// resource. Work items (RevisionResourcer) file against the chain root and
		// carry their own, independent revision assignment. Everything else already
		// denormalises the revision onto ProjectRef() -- every projects row is its
		// own revision, so whichever revision project row a resource lives under
		// already is one.
		if r, ok := any(e.props.report).(actionlog.RevisionResourcer); ok {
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

// ReportActionSearch returns "system:report.search" action
//
// This function is auto-generated.
func ReportActionSearch(props ...*reportActionProps) *reportAction {
	a := &reportAction{
		timestamp: time.Now(),
		resource:  "system:report",
		action:    "search",
		log:       "searched for reports",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ReportActionLookup returns "system:report.lookup" action
//
// This function is auto-generated.
func ReportActionLookup(props ...*reportActionProps) *reportAction {
	a := &reportAction{
		timestamp: time.Now(),
		resource:  "system:report",
		action:    "lookup",
		log:       "looked-up for a {{report}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ReportActionCreate returns "system:report.create" action
//
// This function is auto-generated.
func ReportActionCreate(props ...*reportActionProps) *reportAction {
	a := &reportAction{
		timestamp: time.Now(),
		resource:  "system:report",
		action:    "create",
		log:       "created {{report}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ReportActionUpdate returns "system:report.update" action
//
// This function is auto-generated.
func ReportActionUpdate(props ...*reportActionProps) *reportAction {
	a := &reportAction{
		timestamp: time.Now(),
		resource:  "system:report",
		action:    "update",
		log:       "updated {{report}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ReportActionDelete returns "system:report.delete" action
//
// This function is auto-generated.
func ReportActionDelete(props ...*reportActionProps) *reportAction {
	a := &reportAction{
		timestamp: time.Now(),
		resource:  "system:report",
		action:    "delete",
		log:       "deleted {{report}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ReportActionUndelete returns "system:report.undelete" action
//
// This function is auto-generated.
func ReportActionUndelete(props ...*reportActionProps) *reportAction {
	a := &reportAction{
		timestamp: time.Now(),
		resource:  "system:report",
		action:    "undelete",
		log:       "undeleted {{report}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ReportActionRun returns "system:report.run" action
//
// This function is auto-generated.
func ReportActionRun(props ...*reportActionProps) *reportAction {
	a := &reportAction{
		timestamp: time.Now(),
		resource:  "system:report",
		action:    "run",
		log:       "report ran",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ReportActionDescribe returns "system:report.describe" action
//
// This function is auto-generated.
func ReportActionDescribe(props ...*reportActionProps) *reportAction {
	a := &reportAction{
		timestamp: time.Now(),
		resource:  "system:report",
		action:    "describe",
		log:       "described report sources",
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

// ReportErrGeneric returns "system:report.generic" as *errors.Error
//
// This function is auto-generated.
func ReportErrGeneric(mm ...*reportActionProps) *errors.Error {
	var p = &reportActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "system:report"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(reportLogMetaKey{}, "{{err}}"),
		errors.Meta(reportPropsMetaKey{}, p),
		errors.Meta(reportSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "report.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ReportErrNotFound returns "system:report.notFound" as *errors.Error
//
// This function is auto-generated.
func ReportErrNotFound(mm ...*reportActionProps) *errors.Error {
	var p = &reportActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("report not found", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "system:report"),

		errors.Meta(reportPropsMetaKey{}, p),
		errors.Meta(reportSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "report.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ReportErrInvalidID returns "system:report.invalidID" as *errors.Error
//
// This function is auto-generated.
func ReportErrInvalidID(mm ...*reportActionProps) *errors.Error {
	var p = &reportActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid ID", nil),

		errors.Meta("type", "invalidID"),
		errors.Meta("resource", "system:report"),

		errors.Meta(reportPropsMetaKey{}, p),
		errors.Meta(reportSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "report.errors.invalidID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ReportErrStaleData returns "system:report.staleData" as *errors.Error
//
// This function is auto-generated.
func ReportErrStaleData(mm ...*reportActionProps) *errors.Error {
	var p = &reportActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("report was modified by someone else or by a workflow after you've opened it. Please refresh to see the latest updated version", nil),

		errors.Meta("type", "staleData"),
		errors.Meta("resource", "system:report"),

		errors.Meta(reportPropsMetaKey{}, p),
		errors.Meta(reportSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "report.errors.staleData"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ReportErrNotAllowedToRead returns "system:report.notAllowedToRead" as *errors.Error
//
// This function is auto-generated.
func ReportErrNotAllowedToRead(mm ...*reportActionProps) *errors.Error {
	var p = &reportActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to read this report", nil),

		errors.Meta("type", "notAllowedToRead"),
		errors.Meta("resource", "system:report"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(reportLogMetaKey{}, "failed to read {{report}}; insufficient permissions"),
		errors.Meta(reportPropsMetaKey{}, p),
		errors.Meta(reportSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "report.errors.notAllowedToRead"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ReportErrNotAllowedToSearch returns "system:report.notAllowedToSearch" as *errors.Error
//
// This function is auto-generated.
func ReportErrNotAllowedToSearch(mm ...*reportActionProps) *errors.Error {
	var p = &reportActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to list or search reports", nil),

		errors.Meta("type", "notAllowedToSearch"),
		errors.Meta("resource", "system:report"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(reportLogMetaKey{}, "failed to search for reports; insufficient permissions"),
		errors.Meta(reportPropsMetaKey{}, p),
		errors.Meta(reportSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "report.errors.notAllowedToSearch"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ReportErrNotAllowedToListReports returns "system:report.notAllowedToListReports" as *errors.Error
//
// This function is auto-generated.
func ReportErrNotAllowedToListReports(mm ...*reportActionProps) *errors.Error {
	var p = &reportActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to list reports", nil),

		errors.Meta("type", "notAllowedToListReports"),
		errors.Meta("resource", "system:report"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(reportLogMetaKey{}, "failed to list report; insufficient permissions"),
		errors.Meta(reportPropsMetaKey{}, p),
		errors.Meta(reportSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "report.errors.notAllowedToListReports"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ReportErrNotAllowedToCreate returns "system:report.notAllowedToCreate" as *errors.Error
//
// This function is auto-generated.
func ReportErrNotAllowedToCreate(mm ...*reportActionProps) *errors.Error {
	var p = &reportActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to create reports", nil),

		errors.Meta("type", "notAllowedToCreate"),
		errors.Meta("resource", "system:report"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(reportLogMetaKey{}, "failed to create report; insufficient permissions"),
		errors.Meta(reportPropsMetaKey{}, p),
		errors.Meta(reportSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "report.errors.notAllowedToCreate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ReportErrNotAllowedToUpdate returns "system:report.notAllowedToUpdate" as *errors.Error
//
// This function is auto-generated.
func ReportErrNotAllowedToUpdate(mm ...*reportActionProps) *errors.Error {
	var p = &reportActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to update this report", nil),

		errors.Meta("type", "notAllowedToUpdate"),
		errors.Meta("resource", "system:report"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(reportLogMetaKey{}, "failed to update {{report}}; insufficient permissions"),
		errors.Meta(reportPropsMetaKey{}, p),
		errors.Meta(reportSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "report.errors.notAllowedToUpdate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ReportErrNotAllowedToDelete returns "system:report.notAllowedToDelete" as *errors.Error
//
// This function is auto-generated.
func ReportErrNotAllowedToDelete(mm ...*reportActionProps) *errors.Error {
	var p = &reportActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to delete this report", nil),

		errors.Meta("type", "notAllowedToDelete"),
		errors.Meta("resource", "system:report"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(reportLogMetaKey{}, "failed to delete {{report}}; insufficient permissions"),
		errors.Meta(reportPropsMetaKey{}, p),
		errors.Meta(reportSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "report.errors.notAllowedToDelete"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ReportErrNotAllowedToUndelete returns "system:report.notAllowedToUndelete" as *errors.Error
//
// This function is auto-generated.
func ReportErrNotAllowedToUndelete(mm ...*reportActionProps) *errors.Error {
	var p = &reportActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to undelete this report", nil),

		errors.Meta("type", "notAllowedToUndelete"),
		errors.Meta("resource", "system:report"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(reportLogMetaKey{}, "failed to undelete {{report}}; insufficient permissions"),
		errors.Meta(reportPropsMetaKey{}, p),
		errors.Meta(reportSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "report.errors.notAllowedToUndelete"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ReportErrNotAllowedToRun returns "system:report.notAllowedToRun" as *errors.Error
//
// This function is auto-generated.
func ReportErrNotAllowedToRun(mm ...*reportActionProps) *errors.Error {
	var p = &reportActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to run this report", nil),

		errors.Meta("type", "notAllowedToRun"),
		errors.Meta("resource", "system:report"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(reportLogMetaKey{}, "failed to run {{report}}; insufficient permissions"),
		errors.Meta(reportPropsMetaKey{}, p),
		errors.Meta(reportSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "report.errors.notAllowedToRun"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ReportErrNotAllowedToReadSource returns "system:report.notAllowedToReadSource" as *errors.Error
//
// This function is auto-generated.
func ReportErrNotAllowedToReadSource(mm ...*reportActionProps) *errors.Error {
	var p = &reportActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("You can't read every module or field this report uses, so it can't run for you.", nil),

		errors.Meta("type", "notAllowedToReadSource"),
		errors.Meta("resource", "system:report"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(reportLogMetaKey{}, "failed to run {{report}}; a module or field it uses is not readable"),
		errors.Meta(reportPropsMetaKey{}, p),
		errors.Meta(reportSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "report.errors.notAllowedToReadSource"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ReportErrInvalidConfiguration returns "system:report.invalidConfiguration" as *errors.Error
//
// This function is auto-generated.
func ReportErrInvalidConfiguration(mm ...*reportActionProps) *errors.Error {
	var p = &reportActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid report configuration", nil),

		errors.Meta("type", "invalidConfiguration"),
		errors.Meta("resource", "system:report"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(reportLogMetaKey{}, "failed to run {{report}}; invalid configuration"),
		errors.Meta(reportPropsMetaKey{}, p),
		errors.Meta(reportSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "report.errors.invalidConfiguration"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ReportErrInvalidHandle returns "system:report.invalidHandle" as *errors.Error
//
// This function is auto-generated.
func ReportErrInvalidHandle(mm ...*reportActionProps) *errors.Error {
	var p = &reportActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid handle", nil),

		errors.Meta("type", "invalidHandle"),
		errors.Meta("resource", "system:report"),

		errors.Meta(reportPropsMetaKey{}, p),
		errors.Meta(reportSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "report.errors.invalidHandle"),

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
func (svc report) recordAction(ctx context.Context, props *reportActionProps, actionFn func(...*reportActionProps) *reportAction, err error, diff ...any) error {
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
		if s, ok := m[reportSeverityMetaKey{}].(actionlog.Severity); ok {
			a.Severity = s
		}
		if log := m.AsString(reportLogMetaKey{}); log != "" {
			a.Description = props.Format(log, err)
		}

		if p, has := m[reportPropsMetaKey{}]; has {
			a.Meta = p.(*reportActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
