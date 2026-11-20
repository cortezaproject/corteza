package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// system/service/project_request_actions.yaml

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
	projectRequestActionProps struct {
		projectRequest *types.ProjectRequest
		new            *types.ProjectRequest
		update         *types.ProjectRequest
		search         *types.ProjectRequestFilter
		version        *types.Project
		ruleID         uint64
		ruleVersionID  uint64
		firingID       uint64
		events         int
		personID       uint64
		personKind     string
		messageID      uint64
		slaClock       string
		notifiedIDs    string
		diff           []*revisions.Change
		old            json.RawMessage
		before         any

		// the ID reserved by begin, and when it was
		actionID uint64
		beganAt  time.Time
	}

	projectRequestAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *projectRequestActionProps
	}

	projectRequestLogMetaKey      struct{}
	projectRequestPropsMetaKey    struct{}
	projectRequestSeverityMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setProjectRequest updates projectRequestActionProps's projectRequest
//
// This function is auto-generated.
func (p *projectRequestActionProps) setProjectRequest(projectRequest *types.ProjectRequest) *projectRequestActionProps {
	p.projectRequest = projectRequest
	return p
}

// setNew updates projectRequestActionProps's new
//
// This function is auto-generated.
func (p *projectRequestActionProps) setNew(new *types.ProjectRequest) *projectRequestActionProps {
	p.new = new
	return p
}

// setUpdate updates projectRequestActionProps's update
//
// This function is auto-generated.
func (p *projectRequestActionProps) setUpdate(update *types.ProjectRequest) *projectRequestActionProps {
	p.update = update
	return p
}

// setSearch updates projectRequestActionProps's search
//
// This function is auto-generated.
func (p *projectRequestActionProps) setSearch(search *types.ProjectRequestFilter) *projectRequestActionProps {
	p.search = search
	return p
}

// setVersion updates projectRequestActionProps's version
//
// This function is auto-generated.
func (p *projectRequestActionProps) setVersion(version *types.Project) *projectRequestActionProps {
	p.version = version
	return p
}

// setRuleID updates projectRequestActionProps's ruleID
//
// This function is auto-generated.
func (p *projectRequestActionProps) setRuleID(ruleID uint64) *projectRequestActionProps {
	p.ruleID = ruleID
	return p
}

// setRuleVersionID updates projectRequestActionProps's ruleVersionID
//
// This function is auto-generated.
func (p *projectRequestActionProps) setRuleVersionID(ruleVersionID uint64) *projectRequestActionProps {
	p.ruleVersionID = ruleVersionID
	return p
}

// setFiringID updates projectRequestActionProps's firingID
//
// This function is auto-generated.
func (p *projectRequestActionProps) setFiringID(firingID uint64) *projectRequestActionProps {
	p.firingID = firingID
	return p
}

// setEvents updates projectRequestActionProps's events
//
// This function is auto-generated.
func (p *projectRequestActionProps) setEvents(events int) *projectRequestActionProps {
	p.events = events
	return p
}

// setPersonID updates projectRequestActionProps's personID
//
// This function is auto-generated.
func (p *projectRequestActionProps) setPersonID(personID uint64) *projectRequestActionProps {
	p.personID = personID
	return p
}

// setPersonKind updates projectRequestActionProps's personKind
//
// This function is auto-generated.
func (p *projectRequestActionProps) setPersonKind(personKind string) *projectRequestActionProps {
	p.personKind = personKind
	return p
}

// setMessageID updates projectRequestActionProps's messageID
//
// This function is auto-generated.
func (p *projectRequestActionProps) setMessageID(messageID uint64) *projectRequestActionProps {
	p.messageID = messageID
	return p
}

// setSlaClock updates projectRequestActionProps's slaClock
//
// This function is auto-generated.
func (p *projectRequestActionProps) setSlaClock(slaClock string) *projectRequestActionProps {
	p.slaClock = slaClock
	return p
}

// setNotifiedIDs updates projectRequestActionProps's notifiedIDs
//
// This function is auto-generated.
func (p *projectRequestActionProps) setNotifiedIDs(notifiedIDs string) *projectRequestActionProps {
	p.notifiedIDs = notifiedIDs
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *projectRequestActionProps) setDiff(diff []*revisions.Change) *projectRequestActionProps {
	p.diff = diff
	return p
}

// begin reserves the ID of the action these props describe, before what it
// causes runs: the returned context runs that, with the action as its parent.
// The action is logged at the time it began, ahead of what it caused.
//
// This function is auto-generated.
func (p *projectRequestActionProps) begin(ctx context.Context) context.Context {
	ctx, p.actionID = actionlog.Begin(ctx)
	p.beganAt = time.Now()
	return ctx
}

// setOld stores the JSON snapshot of the resource before the update, in the
// shape the action log diffs it.
//
// This function is auto-generated.
func (p *projectRequestActionProps) setOld(v any) *projectRequestActionProps {
	p.old, _ = json.Marshal(actionlog.LoggedState(v))
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *projectRequestActionProps) setBefore(v any) *projectRequestActionProps {
	p.before = v
	return p
}

// Serialize converts projectRequestActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p projectRequestActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.projectRequest != nil {
		m.Set("projectRequest.title", p.projectRequest.Title, true)
		m.Set("projectRequest.ID", p.projectRequest.ID, true)
	}
	if p.new != nil {
		m.Set("new.title", p.new.Title, true)
		m.Set("new.ID", p.new.ID, true)
	}
	if p.update != nil {
		m.Set("update.title", p.update.Title, true)
		m.Set("update.ID", p.update.ID, true)
	}
	if p.search != nil {
	}
	if p.version != nil {
		m.Set("version.handle", p.version.Handle, true)
		m.Set("version.ID", p.version.ID, true)
	}
	m.Set("ruleID", p.ruleID, true)
	m.Set("ruleVersionID", p.ruleVersionID, true)
	m.Set("firingID", p.firingID, true)
	m.Set("events", p.events, true)
	m.Set("personID", p.personID, true)
	m.Set("personKind", p.personKind, true)
	m.Set("messageID", p.messageID, true)
	m.Set("slaClock", p.slaClock, true)
	m.Set("notifiedIDs", p.notifiedIDs, true)

	return m
}

// tr translates string and replaces meta value placeholder with values
//
// This function is auto-generated.
func (p projectRequestActionProps) Format(in string, err error) string {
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

	if p.projectRequest == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{projectRequest}}", "project request")
		pairs = append(pairs, "{{projectRequest.title}}", "project request")
		pairs = append(pairs, "{{projectRequest.ID}}", "project request")
	} else {
		// replacement for "{{projectRequest}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{projectRequest}}",
			actionlog.Subject(
				"project request",
				p.projectRequest.ID,
				p.projectRequest.Title,
			),
		)
		pairs = append(pairs, "{{projectRequest.title}}", fns(p.projectRequest.Title))
		pairs = append(pairs, "{{projectRequest.ID}}", fns(p.projectRequest.ID))
	}

	if p.new == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{new}}", "new")
		pairs = append(pairs, "{{new.title}}", "new")
		pairs = append(pairs, "{{new.ID}}", "new")
	} else {
		// replacement for "{{new}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{new}}",
			actionlog.Subject(
				"new",
				p.new.ID,
				p.new.Title,
			),
		)
		pairs = append(pairs, "{{new.title}}", fns(p.new.Title))
		pairs = append(pairs, "{{new.ID}}", fns(p.new.ID))
	}

	if p.update == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{update}}", "update")
		pairs = append(pairs, "{{update.title}}", "update")
		pairs = append(pairs, "{{update.ID}}", "update")
	} else {
		// replacement for "{{update}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{update}}",
			actionlog.Subject(
				"update",
				p.update.ID,
				p.update.Title,
			),
		)
		pairs = append(pairs, "{{update.title}}", fns(p.update.Title))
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

	if p.version == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{version}}", "version")
		pairs = append(pairs, "{{version.handle}}", "version")
		pairs = append(pairs, "{{version.ID}}", "version")
	} else {
		// replacement for "{{version}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{version}}",
			actionlog.Subject(
				"version",
				p.version.ID,
				p.version.Handle,
			),
		)
		pairs = append(pairs, "{{version.handle}}", fns(p.version.Handle))
		pairs = append(pairs, "{{version.ID}}", fns(p.version.ID))
	}
	pairs = append(pairs, "{{ruleID}}", fns(p.ruleID))
	pairs = append(pairs, "{{ruleVersionID}}", fns(p.ruleVersionID))
	pairs = append(pairs, "{{firingID}}", fns(p.firingID))
	pairs = append(pairs, "{{events}}", fns(p.events))
	pairs = append(pairs, "{{personID}}", fns(p.personID))
	pairs = append(pairs, "{{personKind}}", fns(p.personKind))
	pairs = append(pairs, "{{messageID}}", fns(p.messageID))
	pairs = append(pairs, "{{slaClock}}", fns(p.slaClock))
	pairs = append(pairs, "{{notifiedIDs}}", fns(p.notifiedIDs))
	return strings.NewReplacer(pairs...).Replace(in)
}

// *********************************************************************************************************************
// *********************************************************************************************************************
// Action methods

// String returns loggable description as string
//
// This function is auto-generated.
func (a *projectRequestAction) String() string {
	var props = &projectRequestActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *projectRequestAction) ToAction() *actionlog.Action {
	resource := e.resource
	var resourceProjectID uint64
	var resourceRevisionID uint64
	if e.props != nil && e.props.projectRequest != nil {
		if r, ok := any(e.props.projectRequest).(actionlog.RbacResourcer); ok {
			resource = r.RbacResource()
		}

		// Attribute the event to the project owning the affected resource. This is
		// independent of the request scope, so the log stays filterable per project
		// on routes that carry no project.
		if r, ok := any(e.props.projectRequest).(actionlog.ProjectResourcer); ok {
			resourceProjectID = r.ProjectRef()
		}

		// Attribute the event to the revision owning (or assigned to) the affected
		// resource. Work items (RevisionResourcer) file against the chain root and
		// carry their own, independent revision assignment. Everything else already
		// denormalises the revision onto ProjectRef() -- every projects row is its
		// own revision, so whichever revision project row a resource lives under
		// already is one.
		if r, ok := any(e.props.projectRequest).(actionlog.RevisionResourcer); ok {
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

// ProjectRequestActionSearch returns "system:project-request.search" action
//
// This function is auto-generated.
func ProjectRequestActionSearch(props ...*projectRequestActionProps) *projectRequestAction {
	a := &projectRequestAction{
		timestamp: time.Now(),
		resource:  "system:project-request",
		action:    "search",
		log:       "searched for requests",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectRequestActionLookup returns "system:project-request.lookup" action
//
// This function is auto-generated.
func ProjectRequestActionLookup(props ...*projectRequestActionProps) *projectRequestAction {
	a := &projectRequestAction{
		timestamp: time.Now(),
		resource:  "system:project-request",
		action:    "lookup",
		log:       "looked-up for a {{projectRequest}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectRequestActionCreate returns "system:project-request.create" action
//
// This function is auto-generated.
func ProjectRequestActionCreate(props ...*projectRequestActionProps) *projectRequestAction {
	a := &projectRequestAction{
		timestamp: time.Now(),
		resource:  "system:project-request",
		action:    "create",
		log:       "raised {{projectRequest}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectRequestActionUpdate returns "system:project-request.update" action
//
// This function is auto-generated.
func ProjectRequestActionUpdate(props ...*projectRequestActionProps) *projectRequestAction {
	a := &projectRequestAction{
		timestamp: time.Now(),
		resource:  "system:project-request",
		action:    "update",
		log:       "updated {{projectRequest}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectRequestActionDelete returns "system:project-request.delete" action
//
// This function is auto-generated.
func ProjectRequestActionDelete(props ...*projectRequestActionProps) *projectRequestAction {
	a := &projectRequestAction{
		timestamp: time.Now(),
		resource:  "system:project-request",
		action:    "delete",
		log:       "deleted {{projectRequest}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectRequestActionCarryOver returns "system:project-request.carryOver" action
//
// This function is auto-generated.
func ProjectRequestActionCarryOver(props ...*projectRequestActionProps) *projectRequestAction {
	a := &projectRequestAction{
		timestamp: time.Now(),
		resource:  "system:project-request",
		action:    "carryOver",
		log:       "carried {{projectRequest}} over to {{version}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectRequestActionClearTest returns "system:project-request.clearTest" action
//
// This function is auto-generated.
func ProjectRequestActionClearTest(props ...*projectRequestActionProps) *projectRequestAction {
	a := &projectRequestAction{
		timestamp: time.Now(),
		resource:  "system:project-request",
		action:    "clearTest",
		log:       "deleted test {{projectRequest}} as {{version}} went live",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectRequestActionRefire returns "system:project-request.refire" action
//
// This function is auto-generated.
func ProjectRequestActionRefire(props ...*projectRequestActionProps) *projectRequestAction {
	a := &projectRequestAction{
		timestamp: time.Now(),
		resource:  "system:project-request",
		action:    "refire",
		log:       "added a firing of its monitoring rule to {{projectRequest}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectRequestActionAddPerson returns "system:project-request.addPerson" action
//
// This function is auto-generated.
func ProjectRequestActionAddPerson(props ...*projectRequestActionProps) *projectRequestAction {
	a := &projectRequestAction{
		timestamp: time.Now(),
		resource:  "system:project-request",
		action:    "addPerson",
		log:       "added {{personID}} to {{projectRequest}} as {{personKind}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectRequestActionSlaWarned returns "system:project-request.slaWarned" action
//
// This function is auto-generated.
func ProjectRequestActionSlaWarned(props ...*projectRequestActionProps) *projectRequestAction {
	a := &projectRequestAction{
		timestamp: time.Now(),
		resource:  "system:project-request",
		action:    "slaWarned",
		log:       "warned {{notifiedIDs}} of the {{slaClock}} clock of {{projectRequest}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectRequestActionSlaBreached returns "system:project-request.slaBreached" action
//
// This function is auto-generated.
func ProjectRequestActionSlaBreached(props ...*projectRequestActionProps) *projectRequestAction {
	a := &projectRequestAction{
		timestamp: time.Now(),
		resource:  "system:project-request",
		action:    "slaBreached",
		log:       "escalated the breached {{slaClock}} clock of {{projectRequest}} to {{notifiedIDs}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectRequestActionRemovePerson returns "system:project-request.removePerson" action
//
// This function is auto-generated.
func ProjectRequestActionRemovePerson(props ...*projectRequestActionProps) *projectRequestAction {
	a := &projectRequestAction{
		timestamp: time.Now(),
		resource:  "system:project-request",
		action:    "removePerson",
		log:       "removed {{personID}} from {{projectRequest}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectRequestActionPostMessage returns "system:project-request.postMessage" action
//
// This function is auto-generated.
func ProjectRequestActionPostMessage(props ...*projectRequestActionProps) *projectRequestAction {
	a := &projectRequestAction{
		timestamp: time.Now(),
		resource:  "system:project-request",
		action:    "postMessage",
		log:       "posted {{messageID}} on {{projectRequest}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectRequestActionEditMessage returns "system:project-request.editMessage" action
//
// This function is auto-generated.
func ProjectRequestActionEditMessage(props ...*projectRequestActionProps) *projectRequestAction {
	a := &projectRequestAction{
		timestamp: time.Now(),
		resource:  "system:project-request",
		action:    "editMessage",
		log:       "edited {{messageID}} on {{projectRequest}}",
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

// ProjectRequestErrGeneric returns "system:project-request.generic" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrGeneric(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "system:project-request"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectRequestLogMetaKey{}, "{{err}}"),
		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrNotFound returns "system:project-request.notFound" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrNotFound(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("request not found", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrInvalidID returns "system:project-request.invalidID" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrInvalidID(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid ID", nil),

		errors.Meta("type", "invalidID"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.invalidID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrMissingProject returns "system:project-request.missingProject" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrMissingProject(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("project is required", nil),

		errors.Meta("type", "missingProject"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.missingProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrMissingTitle returns "system:project-request.missingTitle" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrMissingTitle(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a request needs a title", nil),

		errors.Meta("type", "missingTitle"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.missingTitle"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrInvalidValue returns "system:project-request.invalidValue" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrInvalidValue(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a request's type, status, priority or source is not one of the allowed values", nil),

		errors.Meta("type", "invalidValue"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.invalidValue"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrInvalidQueue returns "system:project-request.invalidQueue" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrInvalidQueue(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the queue is not one of this request type's", nil),

		errors.Meta("type", "invalidQueue"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.invalidQueue"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrUnknownChannel returns "system:project-request.unknownChannel" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrUnknownChannel(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the channel is not one of the desk's enabled intake channels", nil),

		errors.Meta("type", "unknownChannel"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.unknownChannel"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrMissingRequester returns "system:project-request.missingRequester" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrMissingRequester(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a request logged from a channel says who asked: an end-user of the project, or a name", nil),

		errors.Meta("type", "missingRequester"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.missingRequester"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrRequesterNotEndUser returns "system:project-request.requesterNotEndUser" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrRequesterNotEndUser(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the requester is not an end-user of this project", nil),

		errors.Meta("type", "requesterNotEndUser"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.requesterNotEndUser"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrInvalidField returns "system:project-request.invalidField" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrInvalidField(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a field is not part of this request type, or its value is not one of the allowed values", nil),

		errors.Meta("type", "invalidField"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.invalidField"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrRevisionNotInProject returns "system:project-request.revisionNotInProject" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrRevisionNotInProject(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the version must be one of this project's own", nil),

		errors.Meta("type", "revisionNotInProject"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.revisionNotInProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrNotCurrentVersion returns "system:project-request.notCurrentVersion" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrNotCurrentVersion(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("requests are raised on the project's live version or its draft only", nil),

		errors.Meta("type", "notCurrentVersion"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.notCurrentVersion"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrArchived returns "system:project-request.archived" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrArchived(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("this request belongs to an archived version and can no longer be changed", nil),

		errors.Meta("type", "archived"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.archived"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrAssigneeNotMember returns "system:project-request.assigneeNotMember" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrAssigneeNotMember(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the assignee must be a member of this project", nil),

		errors.Meta("type", "assigneeNotMember"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.assigneeNotMember"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrRiskScenarioNotInProject returns "system:project-request.riskScenarioNotInProject" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrRiskScenarioNotInProject(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the risk scenario must be one of the version's own", nil),

		errors.Meta("type", "riskScenarioNotInProject"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.riskScenarioNotInProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrAiSystemNotInProject returns "system:project-request.aiSystemNotInProject" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrAiSystemNotInProject(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the AI system must be one of the version's own", nil),

		errors.Meta("type", "aiSystemNotInProject"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.aiSystemNotInProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrMissingResolution returns "system:project-request.missingResolution" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrMissingResolution(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("resolving a request needs a resolution note", nil),

		errors.Meta("type", "missingResolution"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.missingResolution"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrMissingRegulatoryAnswer returns "system:project-request.missingRegulatoryAnswer" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrMissingRegulatoryAnswer(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("resolving this request needs its regulatory questions answered, with the reasons and the rights told when it is not wholly fulfilled", nil),

		errors.Meta("type", "missingRegulatoryAnswer"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.missingRegulatoryAnswer"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrExtensionIncomplete returns "system:project-request.extensionIncomplete" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrExtensionIncomplete(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("an extension needs both the date the person was told and the reasons they were given", nil),

		errors.Meta("type", "extensionIncomplete"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.extensionIncomplete"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrExtensionLate returns "system:project-request.extensionLate" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrExtensionLate(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a request can be extended only when the person is told within the first month of its receipt", nil),

		errors.Meta("type", "extensionLate"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.extensionLate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrOpenBacklogItems returns "system:project-request.openBacklogItems" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrOpenBacklogItems(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("resolving this request needs its required backlog items done first", nil),

		errors.Meta("type", "openBacklogItems"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.openBacklogItems"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrNotAwaitingTriage returns "system:project-request.notAwaitingTriage" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrNotAwaitingTriage(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("this request is not awaiting triage", nil),

		errors.Meta("type", "notAwaitingTriage"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.notAwaitingTriage"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrAdvisorOff returns "system:project-request.advisorOff" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrAdvisorOff(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the triage advisor is switched off in the desk settings", nil),

		errors.Meta("type", "advisorOff"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.advisorOff"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrStaleData returns "system:project-request.staleData" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrStaleData(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("request was modified by someone else after you've opened it. Please refresh to see the latest updated version", nil),

		errors.Meta("type", "staleData"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.staleData"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrNoneToAssign returns "system:project-request.noneToAssign" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrNoneToAssign(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("pick at least one request", nil),

		errors.Meta("type", "noneToAssign"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.noneToAssign"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrTooManyToAssign returns "system:project-request.tooManyToAssign" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrTooManyToAssign(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("change at most 100 requests at once", nil),

		errors.Meta("type", "tooManyToAssign"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.tooManyToAssign"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrInvalidPersonKind returns "system:project-request.invalidPersonKind" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrInvalidPersonKind(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a person on a request is a collaborator or a watcher", nil),

		errors.Meta("type", "invalidPersonKind"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.invalidPersonKind"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrPersonCannotRead returns "system:project-request.personCannotRead" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrPersonCannotRead(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("only someone who can read this request can be added to it", nil),

		errors.Meta("type", "personCannotRead"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.personCannotRead"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrPersonIsAssignee returns "system:project-request.personIsAssignee" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrPersonIsAssignee(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the request's assignee is already on it", nil),

		errors.Meta("type", "personIsAssignee"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.personIsAssignee"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrMessageEmpty returns "system:project-request.messageEmpty" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrMessageEmpty(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a message needs some text", nil),

		errors.Meta("type", "messageEmpty"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.messageEmpty"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrMessageNotFound returns "system:project-request.messageNotFound" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrMessageNotFound(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("message not found", nil),

		errors.Meta("type", "messageNotFound"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.messageNotFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrNotMessageAuthor returns "system:project-request.notMessageAuthor" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrNotMessageAuthor(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("only the author of a message can edit it", nil),

		errors.Meta("type", "notMessageAuthor"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.notMessageAuthor"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrInvalidBacklogParent returns "system:project-request.invalidBacklogParent" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrInvalidBacklogParent(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a backlog item can only belong to a request of the same project that is not a backlog item itself", nil),

		errors.Meta("type", "invalidBacklogParent"),
		errors.Meta("resource", "system:project-request"),

		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.invalidBacklogParent"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrNotAllowedToCreate returns "system:project-request.notAllowedToCreate" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrNotAllowedToCreate(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to raise this request", nil),

		errors.Meta("type", "notAllowedToCreate"),
		errors.Meta("resource", "system:project-request"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectRequestLogMetaKey{}, "failed to raise a request; insufficient permissions"),
		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.notAllowedToCreate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrNotAllowedToRead returns "system:project-request.notAllowedToRead" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrNotAllowedToRead(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to read this request", nil),

		errors.Meta("type", "notAllowedToRead"),
		errors.Meta("resource", "system:project-request"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectRequestLogMetaKey{}, "failed to read {{projectRequest.title}}; insufficient permissions"),
		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.notAllowedToRead"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrNotAllowedToSearch returns "system:project-request.notAllowedToSearch" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrNotAllowedToSearch(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to search or list requests", nil),

		errors.Meta("type", "notAllowedToSearch"),
		errors.Meta("resource", "system:project-request"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectRequestLogMetaKey{}, "failed to search or list requests; insufficient permissions"),
		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.notAllowedToSearch"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrNotAllowedToUpdate returns "system:project-request.notAllowedToUpdate" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrNotAllowedToUpdate(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to update this request", nil),

		errors.Meta("type", "notAllowedToUpdate"),
		errors.Meta("resource", "system:project-request"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectRequestLogMetaKey{}, "failed to update {{projectRequest.title}}; insufficient permissions"),
		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.notAllowedToUpdate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectRequestErrNotAllowedToDelete returns "system:project-request.notAllowedToDelete" as *errors.Error
//
// This function is auto-generated.
func ProjectRequestErrNotAllowedToDelete(mm ...*projectRequestActionProps) *errors.Error {
	var p = &projectRequestActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to delete this request", nil),

		errors.Meta("type", "notAllowedToDelete"),
		errors.Meta("resource", "system:project-request"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectRequestLogMetaKey{}, "failed to delete {{projectRequest.title}}; insufficient permissions"),
		errors.Meta(projectRequestPropsMetaKey{}, p),
		errors.Meta(projectRequestSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-request.errors.notAllowedToDelete"),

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
func (svc projectRequest) recordAction(ctx context.Context, props *projectRequestActionProps, actionFn func(...*projectRequestActionProps) *projectRequestAction, err error, diff ...any) error {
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
		if s, ok := m[projectRequestSeverityMetaKey{}].(actionlog.Severity); ok {
			a.Severity = s
		}
		if log := m.AsString(projectRequestLogMetaKey{}); log != "" {
			a.Description = props.Format(log, err)
		}

		if p, has := m[projectRequestPropsMetaKey{}]; has {
			a.Meta = p.(*projectRequestActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
