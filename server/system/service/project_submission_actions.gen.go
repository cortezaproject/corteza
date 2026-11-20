package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// system/service/project_submission_actions.yaml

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
	projectSubmissionActionProps struct {
		projectSubmission *types.ProjectSubmission
		search            *types.ProjectSubmissionFilter
		ref               string
		requirement       string
		status            string
		diff              []*revisions.Change
		old               json.RawMessage
		before            any

		// the ID reserved by begin, and when it was
		actionID uint64
		beganAt  time.Time
	}

	projectSubmissionAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *projectSubmissionActionProps
	}

	projectSubmissionLogMetaKey      struct{}
	projectSubmissionPropsMetaKey    struct{}
	projectSubmissionSeverityMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setProjectSubmission updates projectSubmissionActionProps's projectSubmission
//
// This function is auto-generated.
func (p *projectSubmissionActionProps) setProjectSubmission(projectSubmission *types.ProjectSubmission) *projectSubmissionActionProps {
	p.projectSubmission = projectSubmission
	return p
}

// setSearch updates projectSubmissionActionProps's search
//
// This function is auto-generated.
func (p *projectSubmissionActionProps) setSearch(search *types.ProjectSubmissionFilter) *projectSubmissionActionProps {
	p.search = search
	return p
}

// setRef updates projectSubmissionActionProps's ref
//
// This function is auto-generated.
func (p *projectSubmissionActionProps) setRef(ref string) *projectSubmissionActionProps {
	p.ref = ref
	return p
}

// setRequirement updates projectSubmissionActionProps's requirement
//
// This function is auto-generated.
func (p *projectSubmissionActionProps) setRequirement(requirement string) *projectSubmissionActionProps {
	p.requirement = requirement
	return p
}

// setStatus updates projectSubmissionActionProps's status
//
// This function is auto-generated.
func (p *projectSubmissionActionProps) setStatus(status string) *projectSubmissionActionProps {
	p.status = status
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *projectSubmissionActionProps) setDiff(diff []*revisions.Change) *projectSubmissionActionProps {
	p.diff = diff
	return p
}

// begin reserves the ID of the action these props describe, before what it
// causes runs: the returned context runs that, with the action as its parent.
// The action is logged at the time it began, ahead of what it caused.
//
// This function is auto-generated.
func (p *projectSubmissionActionProps) begin(ctx context.Context) context.Context {
	ctx, p.actionID = actionlog.Begin(ctx)
	p.beganAt = time.Now()
	return ctx
}

// setOld stores the JSON snapshot of the resource before the update, in the
// shape the action log diffs it.
//
// This function is auto-generated.
func (p *projectSubmissionActionProps) setOld(v any) *projectSubmissionActionProps {
	p.old, _ = json.Marshal(actionlog.LoggedState(v))
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *projectSubmissionActionProps) setBefore(v any) *projectSubmissionActionProps {
	p.before = v
	return p
}

// Serialize converts projectSubmissionActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p projectSubmissionActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.projectSubmission != nil {
		m.Set("projectSubmission.obligation", p.projectSubmission.Obligation, true)
		m.Set("projectSubmission.ID", p.projectSubmission.ID, true)
	}
	if p.search != nil {
	}
	m.Set("ref", p.ref, true)
	m.Set("requirement", p.requirement, true)
	m.Set("status", p.status, true)

	return m
}

// tr translates string and replaces meta value placeholder with values
//
// This function is auto-generated.
func (p projectSubmissionActionProps) Format(in string, err error) string {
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

	if p.projectSubmission == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{projectSubmission}}", "project submission")
		pairs = append(pairs, "{{projectSubmission.obligation}}", "project submission")
		pairs = append(pairs, "{{projectSubmission.ID}}", "project submission")
	} else {
		// replacement for "{{projectSubmission}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{projectSubmission}}",
			actionlog.Subject(
				"project submission",
				p.projectSubmission.ID,
				p.projectSubmission.Obligation,
			),
		)
		pairs = append(pairs, "{{projectSubmission.obligation}}", fns(p.projectSubmission.Obligation))
		pairs = append(pairs, "{{projectSubmission.ID}}", fns(p.projectSubmission.ID))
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
	pairs = append(pairs, "{{ref}}", fns(p.ref))
	pairs = append(pairs, "{{requirement}}", fns(p.requirement))
	pairs = append(pairs, "{{status}}", fns(p.status))
	return strings.NewReplacer(pairs...).Replace(in)
}

// *********************************************************************************************************************
// *********************************************************************************************************************
// Action methods

// String returns loggable description as string
//
// This function is auto-generated.
func (a *projectSubmissionAction) String() string {
	var props = &projectSubmissionActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *projectSubmissionAction) ToAction() *actionlog.Action {
	resource := e.resource
	var resourceProjectID uint64
	var resourceRevisionID uint64
	if e.props != nil && e.props.projectSubmission != nil {
		if r, ok := any(e.props.projectSubmission).(actionlog.RbacResourcer); ok {
			resource = r.RbacResource()
		}

		// Attribute the event to the project owning the affected resource. This is
		// independent of the request scope, so the log stays filterable per project
		// on routes that carry no project.
		if r, ok := any(e.props.projectSubmission).(actionlog.ProjectResourcer); ok {
			resourceProjectID = r.ProjectRef()
		}

		// Attribute the event to the revision owning (or assigned to) the affected
		// resource. Work items (RevisionResourcer) file against the chain root and
		// carry their own, independent revision assignment. Everything else already
		// denormalises the revision onto ProjectRef() -- every projects row is its
		// own revision, so whichever revision project row a resource lives under
		// already is one.
		if r, ok := any(e.props.projectSubmission).(actionlog.RevisionResourcer); ok {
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

// ProjectSubmissionActionSearch returns "system:project-submission.search" action
//
// This function is auto-generated.
func ProjectSubmissionActionSearch(props ...*projectSubmissionActionProps) *projectSubmissionAction {
	a := &projectSubmissionAction{
		timestamp: time.Now(),
		resource:  "system:project-submission",
		action:    "search",
		log:       "searched for submissions",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectSubmissionActionLookup returns "system:project-submission.lookup" action
//
// This function is auto-generated.
func ProjectSubmissionActionLookup(props ...*projectSubmissionActionProps) *projectSubmissionAction {
	a := &projectSubmissionAction{
		timestamp: time.Now(),
		resource:  "system:project-submission",
		action:    "lookup",
		log:       "viewed {{ref}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectSubmissionActionCreate returns "system:project-submission.create" action
//
// This function is auto-generated.
func ProjectSubmissionActionCreate(props ...*projectSubmissionActionProps) *projectSubmissionAction {
	a := &projectSubmissionAction{
		timestamp: time.Now(),
		resource:  "system:project-submission",
		action:    "create",
		log:       "generated {{ref}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectSubmissionActionRegenerate returns "system:project-submission.regenerate" action
//
// This function is auto-generated.
func ProjectSubmissionActionRegenerate(props ...*projectSubmissionActionProps) *projectSubmissionAction {
	a := &projectSubmissionAction{
		timestamp: time.Now(),
		resource:  "system:project-submission",
		action:    "regenerate",
		log:       "regenerated {{ref}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectSubmissionActionUpdate returns "system:project-submission.update" action
//
// This function is auto-generated.
func ProjectSubmissionActionUpdate(props ...*projectSubmissionActionProps) *projectSubmissionAction {
	a := &projectSubmissionAction{
		timestamp: time.Now(),
		resource:  "system:project-submission",
		action:    "update",
		log:       "updated {{ref}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectSubmissionActionAnswer returns "system:project-submission.answer" action
//
// This function is auto-generated.
func ProjectSubmissionActionAnswer(props ...*projectSubmissionActionProps) *projectSubmissionAction {
	a := &projectSubmissionAction{
		timestamp: time.Now(),
		resource:  "system:project-submission",
		action:    "answer",
		log:       "answered {{ref}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectSubmissionActionAdvance returns "system:project-submission.advance" action
//
// This function is auto-generated.
func ProjectSubmissionActionAdvance(props ...*projectSubmissionActionProps) *projectSubmissionAction {
	a := &projectSubmissionAction{
		timestamp: time.Now(),
		resource:  "system:project-submission",
		action:    "advance",
		log:       "advanced {{ref}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectSubmissionActionExport returns "system:project-submission.export" action
//
// This function is auto-generated.
func ProjectSubmissionActionExport(props ...*projectSubmissionActionProps) *projectSubmissionAction {
	a := &projectSubmissionAction{
		timestamp: time.Now(),
		resource:  "system:project-submission",
		action:    "export",
		log:       "exported {{ref}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectSubmissionActionDelete returns "system:project-submission.delete" action
//
// This function is auto-generated.
func ProjectSubmissionActionDelete(props ...*projectSubmissionActionProps) *projectSubmissionAction {
	a := &projectSubmissionAction{
		timestamp: time.Now(),
		resource:  "system:project-submission",
		action:    "delete",
		log:       "deleted {{ref}}",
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

// ProjectSubmissionErrGeneric returns "system:project-submission.generic" as *errors.Error
//
// This function is auto-generated.
func ProjectSubmissionErrGeneric(mm ...*projectSubmissionActionProps) *errors.Error {
	var p = &projectSubmissionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "system:project-submission"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectSubmissionLogMetaKey{}, "{{err}}"),
		errors.Meta(projectSubmissionPropsMetaKey{}, p),
		errors.Meta(projectSubmissionSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-submission.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectSubmissionErrNotFound returns "system:project-submission.notFound" as *errors.Error
//
// This function is auto-generated.
func ProjectSubmissionErrNotFound(mm ...*projectSubmissionActionProps) *errors.Error {
	var p = &projectSubmissionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("submission not found", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "system:project-submission"),

		errors.Meta(projectSubmissionPropsMetaKey{}, p),
		errors.Meta(projectSubmissionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-submission.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectSubmissionErrInvalidID returns "system:project-submission.invalidID" as *errors.Error
//
// This function is auto-generated.
func ProjectSubmissionErrInvalidID(mm ...*projectSubmissionActionProps) *errors.Error {
	var p = &projectSubmissionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid ID", nil),

		errors.Meta("type", "invalidID"),
		errors.Meta("resource", "system:project-submission"),

		errors.Meta(projectSubmissionPropsMetaKey{}, p),
		errors.Meta(projectSubmissionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-submission.errors.invalidID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectSubmissionErrMissingProject returns "system:project-submission.missingProject" as *errors.Error
//
// This function is auto-generated.
func ProjectSubmissionErrMissingProject(mm ...*projectSubmissionActionProps) *errors.Error {
	var p = &projectSubmissionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("project is required", nil),

		errors.Meta("type", "missingProject"),
		errors.Meta("resource", "system:project-submission"),

		errors.Meta(projectSubmissionPropsMetaKey{}, p),
		errors.Meta(projectSubmissionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-submission.errors.missingProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectSubmissionErrInvalidRegime returns "system:project-submission.invalidRegime" as *errors.Error
//
// This function is auto-generated.
func ProjectSubmissionErrInvalidRegime(mm ...*projectSubmissionActionProps) *errors.Error {
	var p = &projectSubmissionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the regime is not one this project can report under", nil),

		errors.Meta("type", "invalidRegime"),
		errors.Meta("resource", "system:project-submission"),

		errors.Meta(projectSubmissionPropsMetaKey{}, p),
		errors.Meta(projectSubmissionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-submission.errors.invalidRegime"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectSubmissionErrInvalidObligation returns "system:project-submission.invalidObligation" as *errors.Error
//
// This function is auto-generated.
func ProjectSubmissionErrInvalidObligation(mm ...*projectSubmissionActionProps) *errors.Error {
	var p = &projectSubmissionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the obligation is not one of the regime's", nil),

		errors.Meta("type", "invalidObligation"),
		errors.Meta("resource", "system:project-submission"),

		errors.Meta(projectSubmissionPropsMetaKey{}, p),
		errors.Meta(projectSubmissionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-submission.errors.invalidObligation"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectSubmissionErrRevisionNotInProject returns "system:project-submission.revisionNotInProject" as *errors.Error
//
// This function is auto-generated.
func ProjectSubmissionErrRevisionNotInProject(mm ...*projectSubmissionActionProps) *errors.Error {
	var p = &projectSubmissionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the version must be one of this project's own", nil),

		errors.Meta("type", "revisionNotInProject"),
		errors.Meta("resource", "system:project-submission"),

		errors.Meta(projectSubmissionPropsMetaKey{}, p),
		errors.Meta(projectSubmissionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-submission.errors.revisionNotInProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectSubmissionErrAiSystemNotInProject returns "system:project-submission.aiSystemNotInProject" as *errors.Error
//
// This function is auto-generated.
func ProjectSubmissionErrAiSystemNotInProject(mm ...*projectSubmissionActionProps) *errors.Error {
	var p = &projectSubmissionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the AI system must be one of the version's own", nil),

		errors.Meta("type", "aiSystemNotInProject"),
		errors.Meta("resource", "system:project-submission"),

		errors.Meta(projectSubmissionPropsMetaKey{}, p),
		errors.Meta(projectSubmissionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-submission.errors.aiSystemNotInProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectSubmissionErrRequirementNotFound returns "system:project-submission.requirementNotFound" as *errors.Error
//
// This function is auto-generated.
func ProjectSubmissionErrRequirementNotFound(mm ...*projectSubmissionActionProps) *errors.Error {
	var p = &projectSubmissionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the report has no such requirement", nil),

		errors.Meta("type", "requirementNotFound"),
		errors.Meta("resource", "system:project-submission"),

		errors.Meta(projectSubmissionPropsMetaKey{}, p),
		errors.Meta(projectSubmissionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-submission.errors.requirementNotFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectSubmissionErrEmptyAnswer returns "system:project-submission.emptyAnswer" as *errors.Error
//
// This function is auto-generated.
func ProjectSubmissionErrEmptyAnswer(mm ...*projectSubmissionActionProps) *errors.Error {
	var p = &projectSubmissionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("an accepted answer needs some text", nil),

		errors.Meta("type", "emptyAnswer"),
		errors.Meta("resource", "system:project-submission"),

		errors.Meta(projectSubmissionPropsMetaKey{}, p),
		errors.Meta(projectSubmissionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-submission.errors.emptyAnswer"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectSubmissionErrSent returns "system:project-submission.sent" as *errors.Error
//
// This function is auto-generated.
func ProjectSubmissionErrSent(mm ...*projectSubmissionActionProps) *errors.Error {
	var p = &projectSubmissionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("this submission has been filed and can no longer be changed", nil),

		errors.Meta("type", "sent"),
		errors.Meta("resource", "system:project-submission"),

		errors.Meta(projectSubmissionPropsMetaKey{}, p),
		errors.Meta(projectSubmissionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-submission.errors.sent"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectSubmissionErrFinished returns "system:project-submission.finished" as *errors.Error
//
// This function is auto-generated.
func ProjectSubmissionErrFinished(mm ...*projectSubmissionActionProps) *errors.Error {
	var p = &projectSubmissionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("this submission has reached its last step", nil),

		errors.Meta("type", "finished"),
		errors.Meta("resource", "system:project-submission"),

		errors.Meta(projectSubmissionPropsMetaKey{}, p),
		errors.Meta(projectSubmissionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-submission.errors.finished"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectSubmissionErrExportUnavailable returns "system:project-submission.exportUnavailable" as *errors.Error
//
// This function is auto-generated.
func ProjectSubmissionErrExportUnavailable(mm ...*projectSubmissionActionProps) *errors.Error {
	var p = &projectSubmissionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("exporting a PDF needs the PDF renderer, which this server has not enabled", nil),

		errors.Meta("type", "exportUnavailable"),
		errors.Meta("resource", "system:project-submission"),

		errors.Meta(projectSubmissionPropsMetaKey{}, p),
		errors.Meta(projectSubmissionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-submission.errors.exportUnavailable"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectSubmissionErrExportFailed returns "system:project-submission.exportFailed" as *errors.Error
//
// This function is auto-generated.
func ProjectSubmissionErrExportFailed(mm ...*projectSubmissionActionProps) *errors.Error {
	var p = &projectSubmissionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the PDF renderer did not produce the report; try again, and tell an administrator if it keeps failing", nil),

		errors.Meta("type", "exportFailed"),
		errors.Meta("resource", "system:project-submission"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectSubmissionLogMetaKey{}, "exporting {{ref}} failed in the PDF renderer"),
		errors.Meta(projectSubmissionPropsMetaKey{}, p),
		errors.Meta(projectSubmissionSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-submission.errors.exportFailed"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectSubmissionErrStaleData returns "system:project-submission.staleData" as *errors.Error
//
// This function is auto-generated.
func ProjectSubmissionErrStaleData(mm ...*projectSubmissionActionProps) *errors.Error {
	var p = &projectSubmissionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("submission was modified by someone else after you've opened it. Please refresh to see the latest updated version", nil),

		errors.Meta("type", "staleData"),
		errors.Meta("resource", "system:project-submission"),

		errors.Meta(projectSubmissionPropsMetaKey{}, p),
		errors.Meta(projectSubmissionSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-submission.errors.staleData"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectSubmissionErrNotAllowedToRead returns "system:project-submission.notAllowedToRead" as *errors.Error
//
// This function is auto-generated.
func ProjectSubmissionErrNotAllowedToRead(mm ...*projectSubmissionActionProps) *errors.Error {
	var p = &projectSubmissionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to read this submission", nil),

		errors.Meta("type", "notAllowedToRead"),
		errors.Meta("resource", "system:project-submission"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectSubmissionLogMetaKey{}, "failed to read {{ref}}; insufficient permissions"),
		errors.Meta(projectSubmissionPropsMetaKey{}, p),
		errors.Meta(projectSubmissionSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-submission.errors.notAllowedToRead"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectSubmissionErrNotAllowedToSearch returns "system:project-submission.notAllowedToSearch" as *errors.Error
//
// This function is auto-generated.
func ProjectSubmissionErrNotAllowedToSearch(mm ...*projectSubmissionActionProps) *errors.Error {
	var p = &projectSubmissionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to list submissions", nil),

		errors.Meta("type", "notAllowedToSearch"),
		errors.Meta("resource", "system:project-submission"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectSubmissionLogMetaKey{}, "failed to search or list submissions; insufficient permissions"),
		errors.Meta(projectSubmissionPropsMetaKey{}, p),
		errors.Meta(projectSubmissionSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-submission.errors.notAllowedToSearch"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectSubmissionErrNotAllowedToCreate returns "system:project-submission.notAllowedToCreate" as *errors.Error
//
// This function is auto-generated.
func ProjectSubmissionErrNotAllowedToCreate(mm ...*projectSubmissionActionProps) *errors.Error {
	var p = &projectSubmissionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to generate submissions", nil),

		errors.Meta("type", "notAllowedToCreate"),
		errors.Meta("resource", "system:project-submission"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectSubmissionLogMetaKey{}, "failed to generate a submission; insufficient permissions"),
		errors.Meta(projectSubmissionPropsMetaKey{}, p),
		errors.Meta(projectSubmissionSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-submission.errors.notAllowedToCreate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectSubmissionErrNotAllowedToUpdate returns "system:project-submission.notAllowedToUpdate" as *errors.Error
//
// This function is auto-generated.
func ProjectSubmissionErrNotAllowedToUpdate(mm ...*projectSubmissionActionProps) *errors.Error {
	var p = &projectSubmissionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to update this submission", nil),

		errors.Meta("type", "notAllowedToUpdate"),
		errors.Meta("resource", "system:project-submission"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectSubmissionLogMetaKey{}, "failed to update {{ref}}; insufficient permissions"),
		errors.Meta(projectSubmissionPropsMetaKey{}, p),
		errors.Meta(projectSubmissionSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-submission.errors.notAllowedToUpdate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectSubmissionErrNotAllowedToDelete returns "system:project-submission.notAllowedToDelete" as *errors.Error
//
// This function is auto-generated.
func ProjectSubmissionErrNotAllowedToDelete(mm ...*projectSubmissionActionProps) *errors.Error {
	var p = &projectSubmissionActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to delete this submission", nil),

		errors.Meta("type", "notAllowedToDelete"),
		errors.Meta("resource", "system:project-submission"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectSubmissionLogMetaKey{}, "failed to delete {{ref}}; insufficient permissions"),
		errors.Meta(projectSubmissionPropsMetaKey{}, p),
		errors.Meta(projectSubmissionSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-submission.errors.notAllowedToDelete"),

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
func (svc projectSubmission) recordAction(ctx context.Context, props *projectSubmissionActionProps, actionFn func(...*projectSubmissionActionProps) *projectSubmissionAction, err error, diff ...any) error {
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
		if s, ok := m[projectSubmissionSeverityMetaKey{}].(actionlog.Severity); ok {
			a.Severity = s
		}
		if log := m.AsString(projectSubmissionLogMetaKey{}); log != "" {
			a.Description = props.Format(log, err)
		}

		if p, has := m[projectSubmissionPropsMetaKey{}]; has {
			a.Meta = p.(*projectSubmissionActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
