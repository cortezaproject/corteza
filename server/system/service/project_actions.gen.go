package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// system/service/project_actions.yaml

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
	projectActionProps struct {
		project *types.Project
		new     *types.Project
		update  *types.Project
		filter  *types.ProjectFilter
		diff    []*revisions.Change
		old     json.RawMessage
		before  any

		// the ID reserved by begin, and when it was
		actionID uint64
		beganAt  time.Time
	}

	projectAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *projectActionProps
	}

	projectLogMetaKey      struct{}
	projectPropsMetaKey    struct{}
	projectSeverityMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setProject updates projectActionProps's project
//
// This function is auto-generated.
func (p *projectActionProps) setProject(project *types.Project) *projectActionProps {
	p.project = project
	return p
}

// setNew updates projectActionProps's new
//
// This function is auto-generated.
func (p *projectActionProps) setNew(new *types.Project) *projectActionProps {
	p.new = new
	return p
}

// setUpdate updates projectActionProps's update
//
// This function is auto-generated.
func (p *projectActionProps) setUpdate(update *types.Project) *projectActionProps {
	p.update = update
	return p
}

// setFilter updates projectActionProps's filter
//
// This function is auto-generated.
func (p *projectActionProps) setFilter(filter *types.ProjectFilter) *projectActionProps {
	p.filter = filter
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *projectActionProps) setDiff(diff []*revisions.Change) *projectActionProps {
	p.diff = diff
	return p
}

// begin reserves the ID of the action these props describe, before what it
// causes runs: the returned context runs that, with the action as its parent.
// The action is logged at the time it began, ahead of what it caused.
//
// This function is auto-generated.
func (p *projectActionProps) begin(ctx context.Context) context.Context {
	ctx, p.actionID = actionlog.Begin(ctx)
	p.beganAt = time.Now()
	return ctx
}

// setOld stores the JSON snapshot of the resource before the update, in the
// shape the action log diffs it.
//
// This function is auto-generated.
func (p *projectActionProps) setOld(v any) *projectActionProps {
	p.old, _ = json.Marshal(actionlog.LoggedState(v))
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *projectActionProps) setBefore(v any) *projectActionProps {
	p.before = v
	return p
}

// Serialize converts projectActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p projectActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.project != nil {
		m.Set("project.handle", p.project.Handle, true)
		m.Set("project.ID", p.project.ID, true)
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
	}

	return m
}

// tr translates string and replaces meta value placeholder with values
//
// This function is auto-generated.
func (p projectActionProps) Format(in string, err error) string {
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

	if p.project == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{project}}", "project")
		pairs = append(pairs, "{{project.handle}}", "project")
		pairs = append(pairs, "{{project.ID}}", "project")
	} else {
		// replacement for "{{project}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{project}}",
			actionlog.Subject(
				"project",
				p.project.ID,
				p.project.Handle,
			),
		)
		pairs = append(pairs, "{{project.handle}}", fns(p.project.Handle))
		pairs = append(pairs, "{{project.ID}}", fns(p.project.ID))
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
func (a *projectAction) String() string {
	var props = &projectActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *projectAction) ToAction() *actionlog.Action {
	resource := e.resource
	var resourceProjectID uint64
	var resourceRevisionID uint64
	if e.props != nil && e.props.project != nil {
		if r, ok := any(e.props.project).(actionlog.RbacResourcer); ok {
			resource = r.RbacResource()
		}

		// Attribute the event to the project owning the affected resource. This is
		// independent of the request scope, so the log stays filterable per project
		// on routes that carry no project.
		if r, ok := any(e.props.project).(actionlog.ProjectResourcer); ok {
			resourceProjectID = r.ProjectRef()
		}

		// Attribute the event to the revision owning (or assigned to) the affected
		// resource. Work items (RevisionResourcer) file against the chain root and
		// carry their own, independent revision assignment. Everything else already
		// denormalises the revision onto ProjectRef() -- every projects row is its
		// own revision, so whichever revision project row a resource lives under
		// already is one.
		if r, ok := any(e.props.project).(actionlog.RevisionResourcer); ok {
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

// ProjectActionSearch returns "system:project.search" action
//
// This function is auto-generated.
func ProjectActionSearch(props ...*projectActionProps) *projectAction {
	a := &projectAction{
		timestamp: time.Now(),
		resource:  "system:project",
		action:    "search",
		log:       "searched for projects",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectActionLookup returns "system:project.lookup" action
//
// This function is auto-generated.
func ProjectActionLookup(props ...*projectActionProps) *projectAction {
	a := &projectAction{
		timestamp: time.Now(),
		resource:  "system:project",
		action:    "lookup",
		log:       "looked-up for a {{project}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectActionCreate returns "system:project.create" action
//
// This function is auto-generated.
func ProjectActionCreate(props ...*projectActionProps) *projectAction {
	a := &projectAction{
		timestamp: time.Now(),
		resource:  "system:project",
		action:    "create",
		log:       "created {{project}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectActionUpdate returns "system:project.update" action
//
// This function is auto-generated.
func ProjectActionUpdate(props ...*projectActionProps) *projectAction {
	a := &projectAction{
		timestamp: time.Now(),
		resource:  "system:project",
		action:    "update",
		log:       "updated {{project}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectActionDelete returns "system:project.delete" action
//
// This function is auto-generated.
func ProjectActionDelete(props ...*projectActionProps) *projectAction {
	a := &projectAction{
		timestamp: time.Now(),
		resource:  "system:project",
		action:    "delete",
		log:       "deleted {{project}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectActionUndelete returns "system:project.undelete" action
//
// This function is auto-generated.
func ProjectActionUndelete(props ...*projectActionProps) *projectAction {
	a := &projectAction{
		timestamp: time.Now(),
		resource:  "system:project",
		action:    "undelete",
		log:       "undeleted {{project}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectActionArchive returns "system:project.archive" action
//
// This function is auto-generated.
func ProjectActionArchive(props ...*projectActionProps) *projectAction {
	a := &projectAction{
		timestamp: time.Now(),
		resource:  "system:project",
		action:    "archive",
		log:       "archived {{project}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectActionUnarchive returns "system:project.unarchive" action
//
// This function is auto-generated.
func ProjectActionUnarchive(props ...*projectActionProps) *projectAction {
	a := &projectAction{
		timestamp: time.Now(),
		resource:  "system:project",
		action:    "unarchive",
		log:       "unarchived {{project}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectActionUpdateGates returns "system:project.updateGates" action
//
// This function is auto-generated.
func ProjectActionUpdateGates(props ...*projectActionProps) *projectAction {
	a := &projectAction{
		timestamp: time.Now(),
		resource:  "system:project",
		action:    "updateGates",
		log:       "set the approval gates of {{project}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectActionRaiseGateRequest returns "system:project.raiseGateRequest" action
//
// This function is auto-generated.
func ProjectActionRaiseGateRequest(props ...*projectActionProps) *projectAction {
	a := &projectAction{
		timestamp: time.Now(),
		resource:  "system:project",
		action:    "raiseGateRequest",
		log:       "requested gate sign-off on {{project}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectActionEditGateRequest returns "system:project.editGateRequest" action
//
// This function is auto-generated.
func ProjectActionEditGateRequest(props ...*projectActionProps) *projectAction {
	a := &projectAction{
		timestamp: time.Now(),
		resource:  "system:project",
		action:    "editGateRequest",
		log:       "edited a gate request on {{project}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectActionSignGateRequest returns "system:project.signGateRequest" action
//
// This function is auto-generated.
func ProjectActionSignGateRequest(props ...*projectActionProps) *projectAction {
	a := &projectAction{
		timestamp: time.Now(),
		resource:  "system:project",
		action:    "signGateRequest",
		log:       "signed a gate request on {{project}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectActionSendBackGateRequest returns "system:project.sendBackGateRequest" action
//
// This function is auto-generated.
func ProjectActionSendBackGateRequest(props ...*projectActionProps) *projectAction {
	a := &projectAction{
		timestamp: time.Now(),
		resource:  "system:project",
		action:    "sendBackGateRequest",
		log:       "sent a gate request back on {{project}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectActionSavePrivacyNotice returns "system:project.savePrivacyNotice" action
//
// This function is auto-generated.
func ProjectActionSavePrivacyNotice(props ...*projectActionProps) *projectAction {
	a := &projectAction{
		timestamp: time.Now(),
		resource:  "system:project",
		action:    "savePrivacyNotice",
		log:       "saved the privacy notice draft of {{project}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectActionPublishPrivacyNotice returns "system:project.publishPrivacyNotice" action
//
// This function is auto-generated.
func ProjectActionPublishPrivacyNotice(props ...*projectActionProps) *projectAction {
	a := &projectAction{
		timestamp: time.Now(),
		resource:  "system:project",
		action:    "publishPrivacyNotice",
		log:       "published the privacy notice of {{project}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectActionRecordPrivacyAcceptance returns "system:project.recordPrivacyAcceptance" action
//
// This function is auto-generated.
func ProjectActionRecordPrivacyAcceptance(props ...*projectActionProps) *projectAction {
	a := &projectAction{
		timestamp: time.Now(),
		resource:  "system:project",
		action:    "recordPrivacyAcceptance",
		log:       "recorded an end-user's privacy notice acceptance on {{project}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectActionCreateEndUser returns "system:project.createEndUser" action
//
// This function is auto-generated.
func ProjectActionCreateEndUser(props ...*projectActionProps) *projectAction {
	a := &projectAction{
		timestamp: time.Now(),
		resource:  "system:project",
		action:    "createEndUser",
		log:       "created an end-user of {{project}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectActionAddEndUser returns "system:project.addEndUser" action
//
// This function is auto-generated.
func ProjectActionAddEndUser(props ...*projectActionProps) *projectAction {
	a := &projectAction{
		timestamp: time.Now(),
		resource:  "system:project",
		action:    "addEndUser",
		log:       "added an end-user to {{project}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectActionRemoveEndUser returns "system:project.removeEndUser" action
//
// This function is auto-generated.
func ProjectActionRemoveEndUser(props ...*projectActionProps) *projectAction {
	a := &projectAction{
		timestamp: time.Now(),
		resource:  "system:project",
		action:    "removeEndUser",
		log:       "removed an end-user from {{project}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectActionSearchMembers returns "system:project.searchMembers" action
//
// This function is auto-generated.
func ProjectActionSearchMembers(props ...*projectActionProps) *projectAction {
	a := &projectAction{
		timestamp: time.Now(),
		resource:  "system:project",
		action:    "searchMembers",
		log:       "searched members of {{project}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectActionAddMember returns "system:project.addMember" action
//
// This function is auto-generated.
func ProjectActionAddMember(props ...*projectActionProps) *projectAction {
	a := &projectAction{
		timestamp: time.Now(),
		resource:  "system:project",
		action:    "addMember",
		log:       "added member to {{project}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectActionRemoveMember returns "system:project.removeMember" action
//
// This function is auto-generated.
func ProjectActionRemoveMember(props ...*projectActionProps) *projectAction {
	a := &projectAction{
		timestamp: time.Now(),
		resource:  "system:project",
		action:    "removeMember",
		log:       "removed member from {{project}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectActionCreateRevision returns "system:project.createRevision" action
//
// This function is auto-generated.
func ProjectActionCreateRevision(props ...*projectActionProps) *projectAction {
	a := &projectAction{
		timestamp: time.Now(),
		resource:  "system:project",
		action:    "createRevision",
		log:       "created a new draft of {{project}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectActionDeleteVersion returns "system:project.deleteVersion" action
//
// This function is auto-generated.
func ProjectActionDeleteVersion(props ...*projectActionProps) *projectAction {
	a := &projectAction{
		timestamp: time.Now(),
		resource:  "system:project",
		action:    "deleteVersion",
		log:       "deleted a draft of {{project}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectActionPublish returns "system:project.publish" action
//
// This function is auto-generated.
func ProjectActionPublish(props ...*projectActionProps) *projectAction {
	a := &projectAction{
		timestamp: time.Now(),
		resource:  "system:project",
		action:    "publish",
		log:       "published {{project}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectActionListRoles returns "system:project.listRoles" action
//
// This function is auto-generated.
func ProjectActionListRoles(props ...*projectActionProps) *projectAction {
	a := &projectAction{
		timestamp: time.Now(),
		resource:  "system:project",
		action:    "listRoles",
		log:       "listed roles of {{project}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectActionUpdateRole returns "system:project.updateRole" action
//
// This function is auto-generated.
func ProjectActionUpdateRole(props ...*projectActionProps) *projectAction {
	a := &projectAction{
		timestamp: time.Now(),
		resource:  "system:project",
		action:    "updateRole",
		log:       "updated a role's capabilities on {{project}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectActionResetRole returns "system:project.resetRole" action
//
// This function is auto-generated.
func ProjectActionResetRole(props ...*projectActionProps) *projectAction {
	a := &projectAction{
		timestamp: time.Now(),
		resource:  "system:project",
		action:    "resetRole",
		log:       "reset a role's capabilities on {{project}}",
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

// ProjectErrGeneric returns "system:project.generic" as *errors.Error
//
// This function is auto-generated.
func ProjectErrGeneric(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "system:project"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectLogMetaKey{}, "{{err}}"),
		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrNotFound returns "system:project.notFound" as *errors.Error
//
// This function is auto-generated.
func ProjectErrNotFound(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("project not found", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrInvalidID returns "system:project.invalidID" as *errors.Error
//
// This function is auto-generated.
func ProjectErrInvalidID(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid ID", nil),

		errors.Meta("type", "invalidID"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.invalidID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrInvalidHandle returns "system:project.invalidHandle" as *errors.Error
//
// This function is auto-generated.
func ProjectErrInvalidHandle(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid handle", nil),

		errors.Meta("type", "invalidHandle"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.invalidHandle"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrHandleNotUnique returns "system:project.handleNotUnique" as *errors.Error
//
// This function is auto-generated.
func ProjectErrHandleNotUnique(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("handle not unique", nil),

		errors.Meta("type", "handleNotUnique"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.handleNotUnique"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrInvalidStatus returns "system:project.invalidStatus" as *errors.Error
//
// This function is auto-generated.
func ProjectErrInvalidStatus(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid project status", nil),

		errors.Meta("type", "invalidStatus"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.invalidStatus"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrStaleData returns "system:project.staleData" as *errors.Error
//
// This function is auto-generated.
func ProjectErrStaleData(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("project was modified by someone else after you've opened it. Please refresh to see the latest updated version", nil),

		errors.Meta("type", "staleData"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.staleData"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrNotAllowedToCreate returns "system:project.notAllowedToCreate" as *errors.Error
//
// This function is auto-generated.
func ProjectErrNotAllowedToCreate(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to create a project", nil),

		errors.Meta("type", "notAllowedToCreate"),
		errors.Meta("resource", "system:project"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectLogMetaKey{}, "failed to create a project; insufficient permissions"),
		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.notAllowedToCreate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrNotAllowedToRead returns "system:project.notAllowedToRead" as *errors.Error
//
// This function is auto-generated.
func ProjectErrNotAllowedToRead(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to read this project", nil),

		errors.Meta("type", "notAllowedToRead"),
		errors.Meta("resource", "system:project"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectLogMetaKey{}, "failed to read {{project.handle}}; insufficient permissions"),
		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.notAllowedToRead"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrNotAllowedToSearch returns "system:project.notAllowedToSearch" as *errors.Error
//
// This function is auto-generated.
func ProjectErrNotAllowedToSearch(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to search or list projects", nil),

		errors.Meta("type", "notAllowedToSearch"),
		errors.Meta("resource", "system:project"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectLogMetaKey{}, "failed to search or list projects; insufficient permissions"),
		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.notAllowedToSearch"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrNotAllowedToUpdate returns "system:project.notAllowedToUpdate" as *errors.Error
//
// This function is auto-generated.
func ProjectErrNotAllowedToUpdate(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to update this project", nil),

		errors.Meta("type", "notAllowedToUpdate"),
		errors.Meta("resource", "system:project"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectLogMetaKey{}, "failed to update {{project.handle}}; insufficient permissions"),
		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.notAllowedToUpdate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrNotAllowedToExport returns "system:project.notAllowedToExport" as *errors.Error
//
// This function is auto-generated.
func ProjectErrNotAllowedToExport(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to export this project", nil),

		errors.Meta("type", "notAllowedToExport"),
		errors.Meta("resource", "system:project"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectLogMetaKey{}, "failed to export {{project.handle}}; insufficient permissions"),
		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.notAllowedToExport"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrNotAllowedToImport returns "system:project.notAllowedToImport" as *errors.Error
//
// This function is auto-generated.
func ProjectErrNotAllowedToImport(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to import projects", nil),

		errors.Meta("type", "notAllowedToImport"),
		errors.Meta("resource", "system:project"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectLogMetaKey{}, "failed to import a project package; insufficient permissions"),
		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.notAllowedToImport"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrNotAllowedToDelete returns "system:project.notAllowedToDelete" as *errors.Error
//
// This function is auto-generated.
func ProjectErrNotAllowedToDelete(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to delete this project", nil),

		errors.Meta("type", "notAllowedToDelete"),
		errors.Meta("resource", "system:project"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectLogMetaKey{}, "failed to delete {{project.handle}}; insufficient permissions"),
		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.notAllowedToDelete"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrNotAllowedToManageMembers returns "system:project.notAllowedToManageMembers" as *errors.Error
//
// This function is auto-generated.
func ProjectErrNotAllowedToManageMembers(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to manage members of this project", nil),

		errors.Meta("type", "notAllowedToManageMembers"),
		errors.Meta("resource", "system:project"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectLogMetaKey{}, "failed to manage members of {{project.handle}}; insufficient permissions"),
		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.notAllowedToManageMembers"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrVersionNotDeletable returns "system:project.versionNotDeletable" as *errors.Error
//
// This function is auto-generated.
func ProjectErrVersionNotDeletable(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("only a draft version, or the only version of a project, can be deleted", nil),

		errors.Meta("type", "versionNotDeletable"),
		errors.Meta("resource", "system:project"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectLogMetaKey{}, "failed to delete version {{project.handle}}; not a draft"),
		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.versionNotDeletable"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrNotAllowedToRevise returns "system:project.notAllowedToRevise" as *errors.Error
//
// This function is auto-generated.
func ProjectErrNotAllowedToRevise(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to create a revision of this project", nil),

		errors.Meta("type", "notAllowedToRevise"),
		errors.Meta("resource", "system:project"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectLogMetaKey{}, "failed to revise {{project.handle}}; insufficient permissions"),
		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.notAllowedToRevise"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrNotAllowedToPublish returns "system:project.notAllowedToPublish" as *errors.Error
//
// This function is auto-generated.
func ProjectErrNotAllowedToPublish(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to publish this project", nil),

		errors.Meta("type", "notAllowedToPublish"),
		errors.Meta("resource", "system:project"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectLogMetaKey{}, "failed to publish {{project.handle}}; insufficient permissions"),
		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.notAllowedToPublish"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrNotAllowedToEditGates returns "system:project.notAllowedToEditGates" as *errors.Error
//
// This function is auto-generated.
func ProjectErrNotAllowedToEditGates(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to set the approval gates of this project", nil),

		errors.Meta("type", "notAllowedToEditGates"),
		errors.Meta("resource", "system:project"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectLogMetaKey{}, "failed to set the approval gates of {{project.handle}}; insufficient permissions"),
		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.notAllowedToEditGates"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrNotAllowedToRequestApproval returns "system:project.notAllowedToRequestApproval" as *errors.Error
//
// This function is auto-generated.
func ProjectErrNotAllowedToRequestApproval(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to request sign-off on this gate", nil),

		errors.Meta("type", "notAllowedToRequestApproval"),
		errors.Meta("resource", "system:project"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectLogMetaKey{}, "failed to request gate sign-off on {{project.handle}}; insufficient permissions"),
		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.notAllowedToRequestApproval"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrNotAllowedToSignGate returns "system:project.notAllowedToSignGate" as *errors.Error
//
// This function is auto-generated.
func ProjectErrNotAllowedToSignGate(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("none of your project roles signs this gate with \"Grant approval\" on the stage or section it gates", nil),

		errors.Meta("type", "notAllowedToSignGate"),
		errors.Meta("resource", "system:project"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectLogMetaKey{}, "failed to sign a gate on {{project.handle}}; insufficient permissions"),
		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.notAllowedToSignGate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrCannotApproveOwnRequest returns "system:project.cannotApproveOwnRequest" as *errors.Error
//
// This function is auto-generated.
func ProjectErrCannotApproveOwnRequest(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the person who raised a gate request cannot sign it or send it back; a second person has to", nil),

		errors.Meta("type", "cannotApproveOwnRequest"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.cannotApproveOwnRequest"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrInvalidGates returns "system:project.invalidGates" as *errors.Error
//
// This function is auto-generated.
func ProjectErrInvalidGates(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid approval gates: a gate is a stage (setup, context, build, govern, manage, comply), quorum is all, two or one, evidence is required, optional or none, lapse is change, 90d or never, and a named role must be a project role other than organisation owner", nil),

		errors.Meta("type", "invalidGates"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.invalidGates"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrInvalidChangeType returns "system:project.invalidChangeType" as *errors.Error
//
// This function is auto-generated.
func ProjectErrInvalidChangeType(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a gate request is a normal or an emergency change", nil),

		errors.Meta("type", "invalidChangeType"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.invalidChangeType"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrGateNotInSet returns "system:project.gateNotInSet" as *errors.Error
//
// This function is auto-generated.
func ProjectErrGateNotInSet(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("this version does not carry that gate", nil),

		errors.Meta("type", "gateNotInSet"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.gateNotInSet"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrGateRequestNotFound returns "system:project.gateRequestNotFound" as *errors.Error
//
// This function is auto-generated.
func ProjectErrGateRequestNotFound(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("no such gate request on this version", nil),

		errors.Meta("type", "gateRequestNotFound"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.gateRequestNotFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrGateRequestNotOpen returns "system:project.gateRequestNotOpen" as *errors.Error
//
// This function is auto-generated.
func ProjectErrGateRequestNotOpen(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("this gate request is no longer open", nil),

		errors.Meta("type", "gateRequestNotOpen"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.gateRequestNotOpen"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrGateRequestOpen returns "system:project.gateRequestOpen" as *errors.Error
//
// This function is auto-generated.
func ProjectErrGateRequestOpen(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("this gate already has an open request", nil),

		errors.Meta("type", "gateRequestOpen"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.gateRequestOpen"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrGateAlreadySigned returns "system:project.gateAlreadySigned" as *errors.Error
//
// This function is auto-generated.
func ProjectErrGateAlreadySigned(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("this gate is already signed for the version as it stands", nil),

		errors.Meta("type", "gateAlreadySigned"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.gateAlreadySigned"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrGateRequestChanged returns "system:project.gateRequestChanged" as *errors.Error
//
// This function is auto-generated.
func ProjectErrGateRequestChanged(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the version changed after this request was raised; raise it again so the signatures cover what would ship", nil),

		errors.Meta("type", "gateRequestChanged"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.gateRequestChanged"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrGateNoteRequired returns "system:project.gateNoteRequired" as *errors.Error
//
// This function is auto-generated.
func ProjectErrGateNoteRequired(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a note is required", nil),

		errors.Meta("type", "gateNoteRequired"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.gateNoteRequired"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrGatesUnsigned returns "system:project.gatesUnsigned" as *errors.Error
//
// This function is auto-generated.
func ProjectErrGatesUnsigned(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("every approval gate on this version has to be signed before it can be published", nil),

		errors.Meta("type", "gatesUnsigned"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.gatesUnsigned"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrPublishRunning returns "system:project.publishRunning" as *errors.Error
//
// This function is auto-generated.
func ProjectErrPublishRunning(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a publish of this project is already running; reload once it has finished", nil),

		errors.Meta("type", "publishRunning"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.publishRunning"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrInvalidRole returns "system:project.invalidRole" as *errors.Error
//
// This function is auto-generated.
func ProjectErrInvalidRole(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("unknown project role", nil),

		errors.Meta("type", "invalidRole"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.invalidRole"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrImplicitRole returns "system:project.implicitRole" as *errors.Error
//
// This function is auto-generated.
func ProjectErrImplicitRole(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("organisation owner is held through the organisation's bypass role and cannot be assigned or edited on a project", nil),

		errors.Meta("type", "implicitRole"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.implicitRole"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrInvalidRoleCapabilities returns "system:project.invalidRoleCapabilities" as *errors.Error
//
// This function is auto-generated.
func ProjectErrInvalidRoleCapabilities(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid role capabilities: an area is a stage (setup, context, build, govern, manage, comply) or <stage>.<section>, and a capability is read, edit, request or grant", nil),

		errors.Meta("type", "invalidRoleCapabilities"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.invalidRoleCapabilities"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrMemberNotFound returns "system:project.memberNotFound" as *errors.Error
//
// This function is auto-generated.
func ProjectErrMemberNotFound(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("project member not found", nil),

		errors.Meta("type", "memberNotFound"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.memberNotFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrNotAllowedToManageEndUsers returns "system:project.notAllowedToManageEndUsers" as *errors.Error
//
// This function is auto-generated.
func ProjectErrNotAllowedToManageEndUsers(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to manage this project's end-users", nil),

		errors.Meta("type", "notAllowedToManageEndUsers"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.notAllowedToManageEndUsers"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrNotAllowedToManagePrivacyNotice returns "system:project.notAllowedToManagePrivacyNotice" as *errors.Error
//
// This function is auto-generated.
func ProjectErrNotAllowedToManagePrivacyNotice(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to change this project's privacy notice", nil),

		errors.Meta("type", "notAllowedToManagePrivacyNotice"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.notAllowedToManagePrivacyNotice"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrEndUserRoleNotInProject returns "system:project.endUserRoleNotInProject" as *errors.Error
//
// This function is auto-generated.
func ProjectErrEndUserRoleNotInProject(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("an end-user role given is not a role of this project version", nil),

		errors.Meta("type", "endUserRoleNotInProject"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.endUserRoleNotInProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrNoDefaultUserGroup returns "system:project.noDefaultUserGroup" as *errors.Error
//
// This function is auto-generated.
func ProjectErrNoDefaultUserGroup(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("no default user group for new users is configured; set the default auth client's user group or AUTH_DEFAULT_USER_GROUP", nil),

		errors.Meta("type", "noDefaultUserGroup"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.noDefaultUserGroup"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrPrivacyNoticeTitleMissing returns "system:project.privacyNoticeTitleMissing" as *errors.Error
//
// This function is auto-generated.
func ProjectErrPrivacyNoticeTitleMissing(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("give the privacy notice a title", nil),

		errors.Meta("type", "privacyNoticeTitleMissing"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.privacyNoticeTitleMissing"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrPrivacyNoticeNoDraft returns "system:project.privacyNoticeNoDraft" as *errors.Error
//
// This function is auto-generated.
func ProjectErrPrivacyNoticeNoDraft(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("there is no draft privacy notice version to publish; edit the notice first", nil),

		errors.Meta("type", "privacyNoticeNoDraft"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.privacyNoticeNoDraft"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrPrivacyNoticeBodyMissing returns "system:project.privacyNoticeBodyMissing" as *errors.Error
//
// This function is auto-generated.
func ProjectErrPrivacyNoticeBodyMissing(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the draft privacy notice version has no text to publish", nil),

		errors.Meta("type", "privacyNoticeBodyMissing"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.privacyNoticeBodyMissing"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrPrivacyNoticeNone returns "system:project.privacyNoticeNone" as *errors.Error
//
// This function is auto-generated.
func ProjectErrPrivacyNoticeNone(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the project has no published privacy notice to accept", nil),

		errors.Meta("type", "privacyNoticeNone"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.privacyNoticeNone"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrPrivacyNoticeNotCurrent returns "system:project.privacyNoticeNotCurrent" as *errors.Error
//
// This function is auto-generated.
func ProjectErrPrivacyNoticeNotCurrent(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("only the current privacy notice version can be accepted; a newer version has been published", nil),

		errors.Meta("type", "privacyNoticeNotCurrent"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.privacyNoticeNotCurrent"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrPrivacyNoticeNotEndUser returns "system:project.privacyNoticeNotEndUser" as *errors.Error
//
// This function is auto-generated.
func ProjectErrPrivacyNoticeNotEndUser(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("only an end-user of the project accepts its privacy notice", nil),

		errors.Meta("type", "privacyNoticeNotEndUser"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.privacyNoticeNotEndUser"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrNotAllowedToEditConnections returns "system:project.notAllowedToEditConnections" as *errors.Error
//
// This function is auto-generated.
func ProjectErrNotAllowedToEditConnections(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to change which connectors this project may use", nil),

		errors.Meta("type", "notAllowedToEditConnections"),
		errors.Meta("resource", "system:project"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectLogMetaKey{}, "failed to change the permitted connectors of {{project.handle}}; insufficient permissions"),
		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.notAllowedToEditConnections"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrConnectorNotInstalled returns "system:project.connectorNotInstalled" as *errors.Error
//
// This function is auto-generated.
func ProjectErrConnectorNotInstalled(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("that connector is not installed; an administrator installs it in Admin › Connections first", nil),

		errors.Meta("type", "connectorNotInstalled"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.connectorNotInstalled"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrConnectorInUse returns "system:project.connectorInUse" as *errors.Error
//
// This function is auto-generated.
func ProjectErrConnectorInUse(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the project still has connections of that connector; remove them in Build › Connections first", nil),

		errors.Meta("type", "connectorInUse"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.connectorInUse"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrNotAllowedToEditAiProviders returns "system:project.notAllowedToEditAiProviders" as *errors.Error
//
// This function is auto-generated.
func ProjectErrNotAllowedToEditAiProviders(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to change which LLM providers this project may use", nil),

		errors.Meta("type", "notAllowedToEditAiProviders"),
		errors.Meta("resource", "system:project"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectLogMetaKey{}, "failed to change the permitted LLM providers of {{project.handle}}; insufficient permissions"),
		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.notAllowedToEditAiProviders"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrAiProviderNotFound returns "system:project.aiProviderNotFound" as *errors.Error
//
// This function is auto-generated.
func ProjectErrAiProviderNotFound(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("that LLM provider does not exist or is not active; an administrator sets it up in Admin › LLM Providers first", nil),

		errors.Meta("type", "aiProviderNotFound"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.aiProviderNotFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrAiProviderInUse returns "system:project.aiProviderInUse" as *errors.Error
//
// This function is auto-generated.
func ProjectErrAiProviderInUse(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("an agent of this version still runs on that LLM provider; move it to another provider in Build › Agents first", nil),

		errors.Meta("type", "aiProviderInUse"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.aiProviderInUse"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrAiDefaultNotPermitted returns "system:project.aiDefaultNotPermitted" as *errors.Error
//
// This function is auto-generated.
func ProjectErrAiDefaultNotPermitted(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the default LLM provider must be one the project permits", nil),

		errors.Meta("type", "aiDefaultNotPermitted"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.aiDefaultNotPermitted"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrNotAllowedToEditInfrastructure returns "system:project.notAllowedToEditInfrastructure" as *errors.Error
//
// This function is auto-generated.
func ProjectErrNotAllowedToEditInfrastructure(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to change the infrastructure this project declares", nil),

		errors.Meta("type", "notAllowedToEditInfrastructure"),
		errors.Meta("resource", "system:project"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectLogMetaKey{}, "failed to change the declared infrastructure of {{project.handle}}; insufficient permissions"),
		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.notAllowedToEditInfrastructure"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectErrInvalidInfrastructure returns "system:project.invalidInfrastructure" as *errors.Error
//
// This function is auto-generated.
func ProjectErrInvalidInfrastructure(mm ...*projectActionProps) *errors.Error {
	var p = &projectActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("every infrastructure entry needs a name of at most 200 characters, each name once, a failover target of at most 200 characters, and at most 50 entries", nil),

		errors.Meta("type", "invalidInfrastructure"),
		errors.Meta("resource", "system:project"),

		errors.Meta(projectPropsMetaKey{}, p),
		errors.Meta(projectSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.invalidInfrastructure"),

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
func (svc project) recordAction(ctx context.Context, props *projectActionProps, actionFn func(...*projectActionProps) *projectAction, err error, diff ...any) error {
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
		if s, ok := m[projectSeverityMetaKey{}].(actionlog.Severity); ok {
			a.Severity = s
		}
		if log := m.AsString(projectLogMetaKey{}); log != "" {
			a.Description = props.Format(log, err)
		}

		if p, has := m[projectPropsMetaKey{}]; has {
			a.Meta = p.(*projectActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
