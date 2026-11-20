package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// system/service/project_policy_actions.yaml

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
	projectPolicyActionProps struct {
		projectPolicy *types.ProjectPolicy
		new           *types.ProjectPolicy
		update        *types.ProjectPolicy
		search        *types.ProjectPolicyFilter
		diff          []*revisions.Change
		old           json.RawMessage
		before        any

		// the ID reserved by begin, and when it was
		actionID uint64
		beganAt  time.Time
	}

	projectPolicyAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *projectPolicyActionProps
	}

	projectPolicyLogMetaKey      struct{}
	projectPolicyPropsMetaKey    struct{}
	projectPolicySeverityMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setProjectPolicy updates projectPolicyActionProps's projectPolicy
//
// This function is auto-generated.
func (p *projectPolicyActionProps) setProjectPolicy(projectPolicy *types.ProjectPolicy) *projectPolicyActionProps {
	p.projectPolicy = projectPolicy
	return p
}

// setNew updates projectPolicyActionProps's new
//
// This function is auto-generated.
func (p *projectPolicyActionProps) setNew(new *types.ProjectPolicy) *projectPolicyActionProps {
	p.new = new
	return p
}

// setUpdate updates projectPolicyActionProps's update
//
// This function is auto-generated.
func (p *projectPolicyActionProps) setUpdate(update *types.ProjectPolicy) *projectPolicyActionProps {
	p.update = update
	return p
}

// setSearch updates projectPolicyActionProps's search
//
// This function is auto-generated.
func (p *projectPolicyActionProps) setSearch(search *types.ProjectPolicyFilter) *projectPolicyActionProps {
	p.search = search
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *projectPolicyActionProps) setDiff(diff []*revisions.Change) *projectPolicyActionProps {
	p.diff = diff
	return p
}

// begin reserves the ID of the action these props describe, before what it
// causes runs: the returned context runs that, with the action as its parent.
// The action is logged at the time it began, ahead of what it caused.
//
// This function is auto-generated.
func (p *projectPolicyActionProps) begin(ctx context.Context) context.Context {
	ctx, p.actionID = actionlog.Begin(ctx)
	p.beganAt = time.Now()
	return ctx
}

// setOld stores the JSON snapshot of the resource before the update, in the
// shape the action log diffs it.
//
// This function is auto-generated.
func (p *projectPolicyActionProps) setOld(v any) *projectPolicyActionProps {
	p.old, _ = json.Marshal(actionlog.LoggedState(v))
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *projectPolicyActionProps) setBefore(v any) *projectPolicyActionProps {
	p.before = v
	return p
}

// Serialize converts projectPolicyActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p projectPolicyActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.projectPolicy != nil {
		m.Set("projectPolicy.title", p.projectPolicy.Title, true)
		m.Set("projectPolicy.ID", p.projectPolicy.ID, true)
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

	return m
}

// tr translates string and replaces meta value placeholder with values
//
// This function is auto-generated.
func (p projectPolicyActionProps) Format(in string, err error) string {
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

	if p.projectPolicy == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{projectPolicy}}", "project policy")
		pairs = append(pairs, "{{projectPolicy.title}}", "project policy")
		pairs = append(pairs, "{{projectPolicy.ID}}", "project policy")
	} else {
		// replacement for "{{projectPolicy}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{projectPolicy}}",
			actionlog.Subject(
				"project policy",
				p.projectPolicy.ID,
				p.projectPolicy.Title,
			),
		)
		pairs = append(pairs, "{{projectPolicy.title}}", fns(p.projectPolicy.Title))
		pairs = append(pairs, "{{projectPolicy.ID}}", fns(p.projectPolicy.ID))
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
	return strings.NewReplacer(pairs...).Replace(in)
}

// *********************************************************************************************************************
// *********************************************************************************************************************
// Action methods

// String returns loggable description as string
//
// This function is auto-generated.
func (a *projectPolicyAction) String() string {
	var props = &projectPolicyActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *projectPolicyAction) ToAction() *actionlog.Action {
	resource := e.resource
	var resourceProjectID uint64
	var resourceRevisionID uint64
	if e.props != nil && e.props.projectPolicy != nil {
		if r, ok := any(e.props.projectPolicy).(actionlog.RbacResourcer); ok {
			resource = r.RbacResource()
		}

		// Attribute the event to the project owning the affected resource. This is
		// independent of the request scope, so the log stays filterable per project
		// on routes that carry no project.
		if r, ok := any(e.props.projectPolicy).(actionlog.ProjectResourcer); ok {
			resourceProjectID = r.ProjectRef()
		}

		// Attribute the event to the revision owning (or assigned to) the affected
		// resource. Work items (RevisionResourcer) file against the chain root and
		// carry their own, independent revision assignment. Everything else already
		// denormalises the revision onto ProjectRef() -- every projects row is its
		// own revision, so whichever revision project row a resource lives under
		// already is one.
		if r, ok := any(e.props.projectPolicy).(actionlog.RevisionResourcer); ok {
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

// ProjectPolicyActionSearch returns "system:project-policy.search" action
//
// This function is auto-generated.
func ProjectPolicyActionSearch(props ...*projectPolicyActionProps) *projectPolicyAction {
	a := &projectPolicyAction{
		timestamp: time.Now(),
		resource:  "system:project-policy",
		action:    "search",
		log:       "searched for policies",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectPolicyActionLookup returns "system:project-policy.lookup" action
//
// This function is auto-generated.
func ProjectPolicyActionLookup(props ...*projectPolicyActionProps) *projectPolicyAction {
	a := &projectPolicyAction{
		timestamp: time.Now(),
		resource:  "system:project-policy",
		action:    "lookup",
		log:       "looked-up for a {{projectPolicy}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectPolicyActionCreate returns "system:project-policy.create" action
//
// This function is auto-generated.
func ProjectPolicyActionCreate(props ...*projectPolicyActionProps) *projectPolicyAction {
	a := &projectPolicyAction{
		timestamp: time.Now(),
		resource:  "system:project-policy",
		action:    "create",
		log:       "created {{projectPolicy}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectPolicyActionUpdate returns "system:project-policy.update" action
//
// This function is auto-generated.
func ProjectPolicyActionUpdate(props ...*projectPolicyActionProps) *projectPolicyAction {
	a := &projectPolicyAction{
		timestamp: time.Now(),
		resource:  "system:project-policy",
		action:    "update",
		log:       "updated {{projectPolicy}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// ProjectPolicyActionDelete returns "system:project-policy.delete" action
//
// This function is auto-generated.
func ProjectPolicyActionDelete(props ...*projectPolicyActionProps) *projectPolicyAction {
	a := &projectPolicyAction{
		timestamp: time.Now(),
		resource:  "system:project-policy",
		action:    "delete",
		log:       "deleted {{projectPolicy}}",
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

// ProjectPolicyErrGeneric returns "system:project-policy.generic" as *errors.Error
//
// This function is auto-generated.
func ProjectPolicyErrGeneric(mm ...*projectPolicyActionProps) *errors.Error {
	var p = &projectPolicyActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "system:project-policy"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectPolicyLogMetaKey{}, "{{err}}"),
		errors.Meta(projectPolicyPropsMetaKey{}, p),
		errors.Meta(projectPolicySeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-policy.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPolicyErrNotFound returns "system:project-policy.notFound" as *errors.Error
//
// This function is auto-generated.
func ProjectPolicyErrNotFound(mm ...*projectPolicyActionProps) *errors.Error {
	var p = &projectPolicyActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("policy not found", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "system:project-policy"),

		errors.Meta(projectPolicyPropsMetaKey{}, p),
		errors.Meta(projectPolicySeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-policy.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPolicyErrInvalidID returns "system:project-policy.invalidID" as *errors.Error
//
// This function is auto-generated.
func ProjectPolicyErrInvalidID(mm ...*projectPolicyActionProps) *errors.Error {
	var p = &projectPolicyActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid ID", nil),

		errors.Meta("type", "invalidID"),
		errors.Meta("resource", "system:project-policy"),

		errors.Meta(projectPolicyPropsMetaKey{}, p),
		errors.Meta(projectPolicySeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-policy.errors.invalidID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPolicyErrMissingProject returns "system:project-policy.missingProject" as *errors.Error
//
// This function is auto-generated.
func ProjectPolicyErrMissingProject(mm ...*projectPolicyActionProps) *errors.Error {
	var p = &projectPolicyActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("project is required", nil),

		errors.Meta("type", "missingProject"),
		errors.Meta("resource", "system:project-policy"),

		errors.Meta(projectPolicyPropsMetaKey{}, p),
		errors.Meta(projectPolicySeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-policy.errors.missingProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPolicyErrOwnerNotMember returns "system:project-policy.ownerNotMember" as *errors.Error
//
// This function is auto-generated.
func ProjectPolicyErrOwnerNotMember(mm ...*projectPolicyActionProps) *errors.Error {
	var p = &projectPolicyActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("owner must be a member of this project", nil),

		errors.Meta("type", "ownerNotMember"),
		errors.Meta("resource", "system:project-policy"),

		errors.Meta(projectPolicyPropsMetaKey{}, p),
		errors.Meta(projectPolicySeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-policy.errors.ownerNotMember"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPolicyErrStaleData returns "system:project-policy.staleData" as *errors.Error
//
// This function is auto-generated.
func ProjectPolicyErrStaleData(mm ...*projectPolicyActionProps) *errors.Error {
	var p = &projectPolicyActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("policy was modified by someone else after you've opened it. Please refresh to see the latest updated version", nil),

		errors.Meta("type", "staleData"),
		errors.Meta("resource", "system:project-policy"),

		errors.Meta(projectPolicyPropsMetaKey{}, p),
		errors.Meta(projectPolicySeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-policy.errors.staleData"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPolicyErrNotAllowedToCreate returns "system:project-policy.notAllowedToCreate" as *errors.Error
//
// This function is auto-generated.
func ProjectPolicyErrNotAllowedToCreate(mm ...*projectPolicyActionProps) *errors.Error {
	var p = &projectPolicyActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to create a policy", nil),

		errors.Meta("type", "notAllowedToCreate"),
		errors.Meta("resource", "system:project-policy"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectPolicyLogMetaKey{}, "failed to create a policy; insufficient permissions"),
		errors.Meta(projectPolicyPropsMetaKey{}, p),
		errors.Meta(projectPolicySeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-policy.errors.notAllowedToCreate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPolicyErrNotAllowedToRead returns "system:project-policy.notAllowedToRead" as *errors.Error
//
// This function is auto-generated.
func ProjectPolicyErrNotAllowedToRead(mm ...*projectPolicyActionProps) *errors.Error {
	var p = &projectPolicyActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to read this policy", nil),

		errors.Meta("type", "notAllowedToRead"),
		errors.Meta("resource", "system:project-policy"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectPolicyLogMetaKey{}, "failed to read {{projectPolicy.title}}; insufficient permissions"),
		errors.Meta(projectPolicyPropsMetaKey{}, p),
		errors.Meta(projectPolicySeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-policy.errors.notAllowedToRead"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPolicyErrNotAllowedToSearch returns "system:project-policy.notAllowedToSearch" as *errors.Error
//
// This function is auto-generated.
func ProjectPolicyErrNotAllowedToSearch(mm ...*projectPolicyActionProps) *errors.Error {
	var p = &projectPolicyActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to search or list policies", nil),

		errors.Meta("type", "notAllowedToSearch"),
		errors.Meta("resource", "system:project-policy"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectPolicyLogMetaKey{}, "failed to search or list policies; insufficient permissions"),
		errors.Meta(projectPolicyPropsMetaKey{}, p),
		errors.Meta(projectPolicySeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-policy.errors.notAllowedToSearch"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPolicyErrNotAllowedToUpdate returns "system:project-policy.notAllowedToUpdate" as *errors.Error
//
// This function is auto-generated.
func ProjectPolicyErrNotAllowedToUpdate(mm ...*projectPolicyActionProps) *errors.Error {
	var p = &projectPolicyActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to update this policy", nil),

		errors.Meta("type", "notAllowedToUpdate"),
		errors.Meta("resource", "system:project-policy"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectPolicyLogMetaKey{}, "failed to update {{projectPolicy.title}}; insufficient permissions"),
		errors.Meta(projectPolicyPropsMetaKey{}, p),
		errors.Meta(projectPolicySeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-policy.errors.notAllowedToUpdate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// ProjectPolicyErrNotAllowedToDelete returns "system:project-policy.notAllowedToDelete" as *errors.Error
//
// This function is auto-generated.
func ProjectPolicyErrNotAllowedToDelete(mm ...*projectPolicyActionProps) *errors.Error {
	var p = &projectPolicyActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to delete this policy", nil),

		errors.Meta("type", "notAllowedToDelete"),
		errors.Meta("resource", "system:project-policy"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(projectPolicyLogMetaKey{}, "failed to delete {{projectPolicy.title}}; insufficient permissions"),
		errors.Meta(projectPolicyPropsMetaKey{}, p),
		errors.Meta(projectPolicySeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "project-policy.errors.notAllowedToDelete"),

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
func (svc projectPolicy) recordAction(ctx context.Context, props *projectPolicyActionProps, actionFn func(...*projectPolicyActionProps) *projectPolicyAction, err error, diff ...any) error {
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
		if s, ok := m[projectPolicySeverityMetaKey{}].(actionlog.Severity); ok {
			a.Severity = s
		}
		if log := m.AsString(projectPolicyLogMetaKey{}); log != "" {
			a.Description = props.Format(log, err)
		}

		if p, has := m[projectPolicyPropsMetaKey{}]; has {
			a.Meta = p.(*projectPolicyActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
