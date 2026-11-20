package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// system/service/project_cdn_actions.yaml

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
	projectCdnActionProps struct {
		projectCdn *types.ProjectCdn
		new        *types.ProjectCdn
		update     *types.ProjectCdn
		search     *types.ProjectCdnFilter
		project    *types.Project
		diff       []*revisions.Change
		old        json.RawMessage
		before     any

		// the ID reserved by begin, and when it was
		actionID uint64
		beganAt  time.Time
	}

	projectCdnAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *projectCdnActionProps
	}

	projectCdnLogMetaKey      struct{}
	projectCdnPropsMetaKey    struct{}
	projectCdnSeverityMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setProjectCdn updates projectCdnActionProps's projectCdn
//
// This function is auto-generated.
func (p *projectCdnActionProps) setProjectCdn(projectCdn *types.ProjectCdn) *projectCdnActionProps {
	p.projectCdn = projectCdn
	return p
}

// setNew updates projectCdnActionProps's new
//
// This function is auto-generated.
func (p *projectCdnActionProps) setNew(new *types.ProjectCdn) *projectCdnActionProps {
	p.new = new
	return p
}

// setUpdate updates projectCdnActionProps's update
//
// This function is auto-generated.
func (p *projectCdnActionProps) setUpdate(update *types.ProjectCdn) *projectCdnActionProps {
	p.update = update
	return p
}

// setSearch updates projectCdnActionProps's search
//
// This function is auto-generated.
func (p *projectCdnActionProps) setSearch(search *types.ProjectCdnFilter) *projectCdnActionProps {
	p.search = search
	return p
}

// setProject updates projectCdnActionProps's project
//
// This function is auto-generated.
func (p *projectCdnActionProps) setProject(project *types.Project) *projectCdnActionProps {
	p.project = project
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *projectCdnActionProps) setDiff(diff []*revisions.Change) *projectCdnActionProps {
	p.diff = diff
	return p
}

// begin reserves the ID of the action these props describe, before what it
// causes runs: the returned context runs that, with the action as its parent.
// The action is logged at the time it began, ahead of what it caused.
//
// This function is auto-generated.
func (p *projectCdnActionProps) begin(ctx context.Context) context.Context {
	ctx, p.actionID = actionlog.Begin(ctx)
	p.beganAt = time.Now()
	return ctx
}

// setOld stores the JSON snapshot of the resource before the update, in the
// shape the action log diffs it.
//
// This function is auto-generated.
func (p *projectCdnActionProps) setOld(v any) *projectCdnActionProps {
	p.old, _ = json.Marshal(actionlog.LoggedState(v))
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *projectCdnActionProps) setBefore(v any) *projectCdnActionProps {
	p.before = v
	return p
}

// Serialize converts projectCdnActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p projectCdnActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.projectCdn != nil {
		m.Set("projectCdn.name", p.projectCdn.Name, true)
		m.Set("projectCdn.ID", p.projectCdn.ID, true)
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
	if p.project != nil {
		m.Set("project.handle", p.project.Handle, true)
		m.Set("project.ID", p.project.ID, true)
	}

	return m
}

// tr translates string and replaces meta value placeholder with values
//
// This function is auto-generated.
func (p projectCdnActionProps) Format(in string, err error) string {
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

	if p.projectCdn == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{projectCdn}}", "project cdn")
		pairs = append(pairs, "{{projectCdn.name}}", "project cdn")
		pairs = append(pairs, "{{projectCdn.ID}}", "project cdn")
	} else {
		// replacement for "{{projectCdn}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{projectCdn}}",
			actionlog.Subject(
				"project cdn",
				p.projectCdn.ID,
				p.projectCdn.Name,
			),
		)
		pairs = append(pairs, "{{projectCdn.name}}", fns(p.projectCdn.Name))
		pairs = append(pairs, "{{projectCdn.ID}}", fns(p.projectCdn.ID))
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
	return strings.NewReplacer(pairs...).Replace(in)
}

// *********************************************************************************************************************
// *********************************************************************************************************************
// Action methods

// String returns loggable description as string
//
// This function is auto-generated.
func (a *projectCdnAction) String() string {
	var props = &projectCdnActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *projectCdnAction) ToAction() *actionlog.Action {
	resource := e.resource
	var resourceProjectID uint64
	var resourceRevisionID uint64
	if e.props != nil && e.props.projectCdn != nil {
		if r, ok := any(e.props.projectCdn).(actionlog.RbacResourcer); ok {
			resource = r.RbacResource()
		}

		// Attribute the event to the project owning the affected resource. This is
		// independent of the request scope, so the log stays filterable per project
		// on routes that carry no project.
		if r, ok := any(e.props.projectCdn).(actionlog.ProjectResourcer); ok {
			resourceProjectID = r.ProjectRef()
		}

		// Attribute the event to the revision owning (or assigned to) the affected
		// resource. Work items (RevisionResourcer) file against the chain root and
		// carry their own, independent revision assignment. Everything else already
		// denormalises the revision onto ProjectRef() -- every projects row is its
		// own revision, so whichever revision project row a resource lives under
		// already is one.
		if r, ok := any(e.props.projectCdn).(actionlog.RevisionResourcer); ok {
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

// ProjectCdnActionSearch returns "system:project-cdn.search" action
//
// This function is auto-generated.
func ProjectCdnActionSearch(props ...*projectCdnActionProps) *projectCdnAction {
	a := &projectCdnAction{
		timestamp: time.Now(),
		resource:  "system:project-cdn",
		action:    "search",
		log:       "searched for content delivery networks",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectCdnActionLookup returns "system:project-cdn.lookup" action
//
// This function is auto-generated.
func ProjectCdnActionLookup(props ...*projectCdnActionProps) *projectCdnAction {
	a := &projectCdnAction{
		timestamp: time.Now(),
		resource:  "system:project-cdn",
		action:    "lookup",
		log:       "looked-up for a {{projectCdn}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectCdnActionCreate returns "system:project-cdn.create" action
//
// This function is auto-generated.
func ProjectCdnActionCreate(props ...*projectCdnActionProps) *projectCdnAction {
	a := &projectCdnAction{
		timestamp: time.Now(),
		resource:  "system:project-cdn",
		action:    "create",
		log:       "created {{projectCdn}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectCdnActionUpdate returns "system:project-cdn.update" action
//
// This function is auto-generated.
func ProjectCdnActionUpdate(props ...*projectCdnActionProps) *projectCdnAction {
	a := &projectCdnAction{
		timestamp: time.Now(),
		resource:  "system:project-cdn",
		action:    "update",
		log:       "updated {{projectCdn}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectCdnActionDelete returns "system:project-cdn.delete" action
//
// This function is auto-generated.
func ProjectCdnActionDelete(props ...*projectCdnActionProps) *projectCdnAction {
	a := &projectCdnAction{
		timestamp: time.Now(),
		resource:  "system:project-cdn",
		action:    "delete",
		log:       "deleted {{projectCdn}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectCdnActionCdnjs returns "system:project-cdn.cdnjs" action
//
// This function is auto-generated.
func ProjectCdnActionCdnjs(props ...*projectCdnActionProps) *projectCdnAction {
	a := &projectCdnAction{
		timestamp: time.Now(),
		resource:  "system:project-cdn",
		action:    "cdnjs",
		log:       "switched cdnjs on or off for {{project}}",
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

// ProjectCdnErrGeneric returns "system:project-cdn.generic" as *errors.Error
//
// This function is auto-generated.
func ProjectCdnErrGeneric(mm ...*projectCdnActionProps) *errors.Error {
	var p = &projectCdnActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "system:project-cdn"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectCdnLogMetaKey{}, "{{err}}"),
		errors.Meta(projectCdnPropsMetaKey{}, p),
		errors.Meta(projectCdnSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-cdn.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectCdnErrNotFound returns "system:project-cdn.notFound" as *errors.Error
//
// This function is auto-generated.
func ProjectCdnErrNotFound(mm ...*projectCdnActionProps) *errors.Error {
	var p = &projectCdnActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("content delivery network not found", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "system:project-cdn"),

		errors.Meta(projectCdnPropsMetaKey{}, p),
		errors.Meta(projectCdnSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-cdn.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectCdnErrInvalidID returns "system:project-cdn.invalidID" as *errors.Error
//
// This function is auto-generated.
func ProjectCdnErrInvalidID(mm ...*projectCdnActionProps) *errors.Error {
	var p = &projectCdnActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid ID", nil),

		errors.Meta("type", "invalidID"),
		errors.Meta("resource", "system:project-cdn"),

		errors.Meta(projectCdnPropsMetaKey{}, p),
		errors.Meta(projectCdnSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-cdn.errors.invalidID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectCdnErrMissingProject returns "system:project-cdn.missingProject" as *errors.Error
//
// This function is auto-generated.
func ProjectCdnErrMissingProject(mm ...*projectCdnActionProps) *errors.Error {
	var p = &projectCdnActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("project is required", nil),

		errors.Meta("type", "missingProject"),
		errors.Meta("resource", "system:project-cdn"),

		errors.Meta(projectCdnPropsMetaKey{}, p),
		errors.Meta(projectCdnSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-cdn.errors.missingProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectCdnErrMissingName returns "system:project-cdn.missingName" as *errors.Error
//
// This function is auto-generated.
func ProjectCdnErrMissingName(mm ...*projectCdnActionProps) *errors.Error {
	var p = &projectCdnActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("name is required", nil),

		errors.Meta("type", "missingName"),
		errors.Meta("resource", "system:project-cdn"),

		errors.Meta(projectCdnPropsMetaKey{}, p),
		errors.Meta(projectCdnSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-cdn.errors.missingName"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectCdnErrNoHosts returns "system:project-cdn.noHosts" as *errors.Error
//
// This function is auto-generated.
func ProjectCdnErrNoHosts(mm ...*projectCdnActionProps) *errors.Error {
	var p = &projectCdnActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a content delivery network needs at least one host it is reached on", nil),

		errors.Meta("type", "noHosts"),
		errors.Meta("resource", "system:project-cdn"),

		errors.Meta(projectCdnPropsMetaKey{}, p),
		errors.Meta(projectCdnSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-cdn.errors.noHosts"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectCdnErrInvalidHost returns "system:project-cdn.invalidHost" as *errors.Error
//
// This function is auto-generated.
func ProjectCdnErrInvalidHost(mm ...*projectCdnActionProps) *errors.Error {
	var p = &projectCdnActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a host must be an exact https origin, such as https://cdn.jsdelivr.net, with no path and no wildcard", nil),

		errors.Meta("type", "invalidHost"),
		errors.Meta("resource", "system:project-cdn"),

		errors.Meta(projectCdnPropsMetaKey{}, p),
		errors.Meta(projectCdnSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-cdn.errors.invalidHost"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectCdnErrDefaultHost returns "system:project-cdn.defaultHost" as *errors.Error
//
// This function is auto-generated.
func ProjectCdnErrDefaultHost(mm ...*projectCdnActionProps) *errors.Error {
	var p = &projectCdnActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("cdnjs is the platform's default CDN; it is switched on or off rather than listed", nil),

		errors.Meta("type", "defaultHost"),
		errors.Meta("resource", "system:project-cdn"),

		errors.Meta(projectCdnPropsMetaKey{}, p),
		errors.Meta(projectCdnSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-cdn.errors.defaultHost"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectCdnErrDuplicateHost returns "system:project-cdn.duplicateHost" as *errors.Error
//
// This function is auto-generated.
func ProjectCdnErrDuplicateHost(mm ...*projectCdnActionProps) *errors.Error {
	var p = &projectCdnActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a host is already listed by another content delivery network of this version", nil),

		errors.Meta("type", "duplicateHost"),
		errors.Meta("resource", "system:project-cdn"),

		errors.Meta(projectCdnPropsMetaKey{}, p),
		errors.Meta(projectCdnSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-cdn.errors.duplicateHost"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectCdnErrInvalidStatus returns "system:project-cdn.invalidStatus" as *errors.Error
//
// This function is auto-generated.
func ProjectCdnErrInvalidStatus(mm ...*projectCdnActionProps) *errors.Error {
	var p = &projectCdnActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the status must be awaiting, approved or declined", nil),

		errors.Meta("type", "invalidStatus"),
		errors.Meta("resource", "system:project-cdn"),

		errors.Meta(projectCdnPropsMetaKey{}, p),
		errors.Meta(projectCdnSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-cdn.errors.invalidStatus"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectCdnErrApproverRequired returns "system:project-cdn.approverRequired" as *errors.Error
//
// This function is auto-generated.
func ProjectCdnErrApproverRequired(mm ...*projectCdnActionProps) *errors.Error {
	var p = &projectCdnActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("an approved or declined content delivery network names the project member who decided it", nil),

		errors.Meta("type", "approverRequired"),
		errors.Meta("resource", "system:project-cdn"),

		errors.Meta(projectCdnPropsMetaKey{}, p),
		errors.Meta(projectCdnSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-cdn.errors.approverRequired"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectCdnErrApproverNotMember returns "system:project-cdn.approverNotMember" as *errors.Error
//
// This function is auto-generated.
func ProjectCdnErrApproverNotMember(mm ...*projectCdnActionProps) *errors.Error {
	var p = &projectCdnActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the approver must be a member of the project", nil),

		errors.Meta("type", "approverNotMember"),
		errors.Meta("resource", "system:project-cdn"),

		errors.Meta(projectCdnPropsMetaKey{}, p),
		errors.Meta(projectCdnSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-cdn.errors.approverNotMember"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectCdnErrDeclineReasonRequired returns "system:project-cdn.declineReasonRequired" as *errors.Error
//
// This function is auto-generated.
func ProjectCdnErrDeclineReasonRequired(mm ...*projectCdnActionProps) *errors.Error {
	var p = &projectCdnActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a declined content delivery network says why it was declined", nil),

		errors.Meta("type", "declineReasonRequired"),
		errors.Meta("resource", "system:project-cdn"),

		errors.Meta(projectCdnPropsMetaKey{}, p),
		errors.Meta(projectCdnSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-cdn.errors.declineReasonRequired"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectCdnErrAiSystemNotInProject returns "system:project-cdn.aiSystemNotInProject" as *errors.Error
//
// This function is auto-generated.
func ProjectCdnErrAiSystemNotInProject(mm ...*projectCdnActionProps) *errors.Error {
	var p = &projectCdnActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("the AI system must be one of this project version's own", nil),

		errors.Meta("type", "aiSystemNotInProject"),
		errors.Meta("resource", "system:project-cdn"),

		errors.Meta(projectCdnPropsMetaKey{}, p),
		errors.Meta(projectCdnSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-cdn.errors.aiSystemNotInProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectCdnErrInvalidAsset returns "system:project-cdn.invalidAsset" as *errors.Error
//
// This function is auto-generated.
func ProjectCdnErrInvalidAsset(mm ...*projectCdnActionProps) *errors.Error {
	var p = &projectCdnActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("each asset needs a name", nil),

		errors.Meta("type", "invalidAsset"),
		errors.Meta("resource", "system:project-cdn"),

		errors.Meta(projectCdnPropsMetaKey{}, p),
		errors.Meta(projectCdnSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-cdn.errors.invalidAsset"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectCdnErrStaleData returns "system:project-cdn.staleData" as *errors.Error
//
// This function is auto-generated.
func ProjectCdnErrStaleData(mm ...*projectCdnActionProps) *errors.Error {
	var p = &projectCdnActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("content delivery network was modified by someone else after you've opened it. Please refresh to see the latest updated version", nil),

		errors.Meta("type", "staleData"),
		errors.Meta("resource", "system:project-cdn"),

		errors.Meta(projectCdnPropsMetaKey{}, p),
		errors.Meta(projectCdnSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-cdn.errors.staleData"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectCdnErrNotAllowedToCreate returns "system:project-cdn.notAllowedToCreate" as *errors.Error
//
// This function is auto-generated.
func ProjectCdnErrNotAllowedToCreate(mm ...*projectCdnActionProps) *errors.Error {
	var p = &projectCdnActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to create a content delivery network", nil),

		errors.Meta("type", "notAllowedToCreate"),
		errors.Meta("resource", "system:project-cdn"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectCdnLogMetaKey{}, "failed to create a content delivery network; insufficient permissions"),
		errors.Meta(projectCdnPropsMetaKey{}, p),
		errors.Meta(projectCdnSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-cdn.errors.notAllowedToCreate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectCdnErrNotAllowedToRead returns "system:project-cdn.notAllowedToRead" as *errors.Error
//
// This function is auto-generated.
func ProjectCdnErrNotAllowedToRead(mm ...*projectCdnActionProps) *errors.Error {
	var p = &projectCdnActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to read this content delivery network", nil),

		errors.Meta("type", "notAllowedToRead"),
		errors.Meta("resource", "system:project-cdn"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectCdnLogMetaKey{}, "failed to read {{projectCdn.name}}; insufficient permissions"),
		errors.Meta(projectCdnPropsMetaKey{}, p),
		errors.Meta(projectCdnSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-cdn.errors.notAllowedToRead"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectCdnErrNotAllowedToSearch returns "system:project-cdn.notAllowedToSearch" as *errors.Error
//
// This function is auto-generated.
func ProjectCdnErrNotAllowedToSearch(mm ...*projectCdnActionProps) *errors.Error {
	var p = &projectCdnActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to search or list content delivery networks", nil),

		errors.Meta("type", "notAllowedToSearch"),
		errors.Meta("resource", "system:project-cdn"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectCdnLogMetaKey{}, "failed to search or list content delivery networks; insufficient permissions"),
		errors.Meta(projectCdnPropsMetaKey{}, p),
		errors.Meta(projectCdnSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-cdn.errors.notAllowedToSearch"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectCdnErrNotAllowedToUpdate returns "system:project-cdn.notAllowedToUpdate" as *errors.Error
//
// This function is auto-generated.
func ProjectCdnErrNotAllowedToUpdate(mm ...*projectCdnActionProps) *errors.Error {
	var p = &projectCdnActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to update this content delivery network", nil),

		errors.Meta("type", "notAllowedToUpdate"),
		errors.Meta("resource", "system:project-cdn"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectCdnLogMetaKey{}, "failed to update {{projectCdn.name}}; insufficient permissions"),
		errors.Meta(projectCdnPropsMetaKey{}, p),
		errors.Meta(projectCdnSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-cdn.errors.notAllowedToUpdate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectCdnErrNotAllowedToDelete returns "system:project-cdn.notAllowedToDelete" as *errors.Error
//
// This function is auto-generated.
func ProjectCdnErrNotAllowedToDelete(mm ...*projectCdnActionProps) *errors.Error {
	var p = &projectCdnActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to delete this content delivery network", nil),

		errors.Meta("type", "notAllowedToDelete"),
		errors.Meta("resource", "system:project-cdn"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectCdnLogMetaKey{}, "failed to delete {{projectCdn.name}}; insufficient permissions"),
		errors.Meta(projectCdnPropsMetaKey{}, p),
		errors.Meta(projectCdnSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-cdn.errors.notAllowedToDelete"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectCdnErrNotAllowedToSwitchCdnjs returns "system:project-cdn.notAllowedToSwitchCdnjs" as *errors.Error
//
// This function is auto-generated.
func ProjectCdnErrNotAllowedToSwitchCdnjs(mm ...*projectCdnActionProps) *errors.Error {
	var p = &projectCdnActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to switch cdnjs for this project version", nil),

		errors.Meta("type", "notAllowedToSwitchCdnjs"),
		errors.Meta("resource", "system:project-cdn"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectCdnLogMetaKey{}, "failed to switch cdnjs for {{project.handle}}; insufficient permissions"),
		errors.Meta(projectCdnPropsMetaKey{}, p),
		errors.Meta(projectCdnSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-cdn.errors.notAllowedToSwitchCdnjs"),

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
func (svc projectCdn) recordAction(ctx context.Context, props *projectCdnActionProps, actionFn func(...*projectCdnActionProps) *projectCdnAction, err error, diff ...any) error {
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
		if s, ok := m[projectCdnSeverityMetaKey{}].(actionlog.Severity); ok {
			a.Severity = s
		}
		if log := m.AsString(projectCdnLogMetaKey{}); log != "" {
			a.Description = props.Format(log, err)
		}

		if p, has := m[projectCdnPropsMetaKey{}]; has {
			a.Meta = p.(*projectCdnActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
