package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
// system/service/role_actions.yaml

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
	roleActionProps struct {
		member   *types.User
		group    *types.UserGroup
		role     *types.Role
		new      *types.Role
		update   *types.Role
		existing *types.Role
		target   *types.Role
		filter   *types.RoleFilter
		diff     []*revisions.Change
		old      json.RawMessage
		before   any

		// the ID reserved by begin, and when it was
		actionID uint64
		beganAt  time.Time
	}

	roleAction struct {
		timestamp time.Time
		resource  string
		action    string
		log       string
		severity  actionlog.Severity

		// prefix for error when action fails
		errorMessage string

		props *roleActionProps
	}

	roleLogMetaKey      struct{}
	rolePropsMetaKey    struct{}
	roleSeverityMetaKey struct{}
)

var (
	// just a placeholder to cover template cases w/o fmt package use
	_ = fmt.Println
)

// *********************************************************************************************************************
// *********************************************************************************************************************
// Props methods
// setMember updates roleActionProps's member
//
// This function is auto-generated.
func (p *roleActionProps) setMember(member *types.User) *roleActionProps {
	p.member = member
	return p
}

// setGroup updates roleActionProps's group
//
// This function is auto-generated.
func (p *roleActionProps) setGroup(group *types.UserGroup) *roleActionProps {
	p.group = group
	return p
}

// setRole updates roleActionProps's role
//
// This function is auto-generated.
func (p *roleActionProps) setRole(role *types.Role) *roleActionProps {
	p.role = role
	return p
}

// setNew updates roleActionProps's new
//
// This function is auto-generated.
func (p *roleActionProps) setNew(new *types.Role) *roleActionProps {
	p.new = new
	return p
}

// setUpdate updates roleActionProps's update
//
// This function is auto-generated.
func (p *roleActionProps) setUpdate(update *types.Role) *roleActionProps {
	p.update = update
	return p
}

// setExisting updates roleActionProps's existing
//
// This function is auto-generated.
func (p *roleActionProps) setExisting(existing *types.Role) *roleActionProps {
	p.existing = existing
	return p
}

// setTarget updates roleActionProps's target
//
// This function is auto-generated.
func (p *roleActionProps) setTarget(target *types.Role) *roleActionProps {
	p.target = target
	return p
}

// setFilter updates roleActionProps's filter
//
// This function is auto-generated.
func (p *roleActionProps) setFilter(filter *types.RoleFilter) *roleActionProps {
	p.filter = filter
	return p
}

// setDiff stores the field-level delta of the changed resource for the action log.
//
// This function is auto-generated.
func (p *roleActionProps) setDiff(diff []*revisions.Change) *roleActionProps {
	p.diff = diff
	return p
}

// begin reserves the ID of the action these props describe, before what it
// causes runs: the returned context runs that, with the action as its parent.
// The action is logged at the time it began, ahead of what it caused.
//
// This function is auto-generated.
func (p *roleActionProps) begin(ctx context.Context) context.Context {
	ctx, p.actionID = actionlog.Begin(ctx)
	p.beganAt = time.Now()
	return ctx
}

// setOld stores the JSON snapshot of the resource before the update, in the
// shape the action log diffs it.
//
// This function is auto-generated.
func (p *roleActionProps) setOld(v any) *roleActionProps {
	p.old, _ = json.Marshal(actionlog.LoggedState(v))
	return p
}

// setBefore is the state an update is diffed against, when the one the
// update loaded holds less than the resource it changes.
//
// This function is auto-generated.
func (p *roleActionProps) setBefore(v any) *roleActionProps {
	p.before = v
	return p
}

// Serialize converts roleActionProps to actionlog.Meta
//
// This function is auto-generated.
func (p roleActionProps) Serialize() actionlog.Meta {
	var (
		m = make(actionlog.Meta)
	)

	if p.member != nil {
		m.Set("member.handle", p.member.Handle, true)
		m.Set("member.email", p.member.Email, true)
		m.Set("member.name", p.member.Name, true)
		m.Set("member.ID", p.member.ID, true)
	}
	if p.group != nil {
		m.Set("group.handle", p.group.Handle, true)
		m.Set("group.ID", p.group.ID, true)
	}
	if p.role != nil {
		m.Set("role.handle", p.role.Handle, true)
		m.Set("role.name", p.role.Name, true)
		m.Set("role.ID", p.role.ID, true)
	}
	if p.new != nil {
		m.Set("new.handle", p.new.Handle, true)
		m.Set("new.name", p.new.Name, true)
		m.Set("new.ID", p.new.ID, true)
	}
	if p.update != nil {
		m.Set("update.handle", p.update.Handle, true)
		m.Set("update.name", p.update.Name, true)
		m.Set("update.ID", p.update.ID, true)
	}
	if p.existing != nil {
		m.Set("existing.handle", p.existing.Handle, true)
		m.Set("existing.name", p.existing.Name, true)
		m.Set("existing.ID", p.existing.ID, true)
	}
	if p.target != nil {
		m.Set("target.handle", p.target.Handle, true)
		m.Set("target.name", p.target.Name, true)
		m.Set("target.ID", p.target.ID, true)
	}
	if p.filter != nil {
		m.Set("filter.query", p.filter.Query, true)
		m.Set("filter.roleID", p.filter.RoleID, true)
		m.Set("filter.memberID", p.filter.MemberID, true)
		m.Set("filter.handle", p.filter.Handle, true)
		m.Set("filter.name", p.filter.Name, true)
		m.Set("filter.deleted", p.filter.Deleted, true)
		m.Set("filter.archived", p.filter.Archived, true)
		m.Set("filter.sort", p.filter.Sort, true)
	}

	return m
}

// tr translates string and replaces meta value placeholder with values
//
// This function is auto-generated.
func (p roleActionProps) Format(in string, err error) string {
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

	if p.member == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{member}}", "member")
		pairs = append(pairs, "{{member.handle}}", "member")
		pairs = append(pairs, "{{member.email}}", "member")
		pairs = append(pairs, "{{member.name}}", "member")
		pairs = append(pairs, "{{member.ID}}", "member")
	} else {
		// replacement for "{{member}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{member}}",
			actionlog.Subject(
				"member",
				p.member.ID,
				p.member.Handle,
				p.member.Email,
				p.member.Name,
			),
		)
		pairs = append(pairs, "{{member.handle}}", fns(p.member.Handle))
		pairs = append(pairs, "{{member.email}}", fns(p.member.Email))
		pairs = append(pairs, "{{member.name}}", fns(p.member.Name))
		pairs = append(pairs, "{{member.ID}}", fns(p.member.ID))
	}

	if p.group == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{group}}", "group")
		pairs = append(pairs, "{{group.handle}}", "group")
		pairs = append(pairs, "{{group.ID}}", "group")
	} else {
		// replacement for "{{group}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{group}}",
			actionlog.Subject(
				"group",
				p.group.ID,
				p.group.Handle,
			),
		)
		pairs = append(pairs, "{{group.handle}}", fns(p.group.Handle))
		pairs = append(pairs, "{{group.ID}}", fns(p.group.ID))
	}

	if p.role == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{role}}", "role")
		pairs = append(pairs, "{{role.handle}}", "role")
		pairs = append(pairs, "{{role.name}}", "role")
		pairs = append(pairs, "{{role.ID}}", "role")
	} else {
		// replacement for "{{role}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{role}}",
			actionlog.Subject(
				"role",
				p.role.ID,
				p.role.Handle,
				p.role.Name,
			),
		)
		pairs = append(pairs, "{{role.handle}}", fns(p.role.Handle))
		pairs = append(pairs, "{{role.name}}", fns(p.role.Name))
		pairs = append(pairs, "{{role.ID}}", fns(p.role.ID))
	}

	if p.new == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{new}}", "new")
		pairs = append(pairs, "{{new.handle}}", "new")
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
				p.new.Handle,
				p.new.Name,
			),
		)
		pairs = append(pairs, "{{new.handle}}", fns(p.new.Handle))
		pairs = append(pairs, "{{new.name}}", fns(p.new.Name))
		pairs = append(pairs, "{{new.ID}}", fns(p.new.ID))
	}

	if p.update == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{update}}", "update")
		pairs = append(pairs, "{{update.handle}}", "update")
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
				p.update.Handle,
				p.update.Name,
			),
		)
		pairs = append(pairs, "{{update.handle}}", fns(p.update.Handle))
		pairs = append(pairs, "{{update.name}}", fns(p.update.Name))
		pairs = append(pairs, "{{update.ID}}", fns(p.update.ID))
	}

	if p.existing == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{existing}}", "existing")
		pairs = append(pairs, "{{existing.handle}}", "existing")
		pairs = append(pairs, "{{existing.name}}", "existing")
		pairs = append(pairs, "{{existing.ID}}", "existing")
	} else {
		// replacement for "{{existing}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{existing}}",
			actionlog.Subject(
				"existing",
				p.existing.ID,
				p.existing.Handle,
				p.existing.Name,
			),
		)
		pairs = append(pairs, "{{existing.handle}}", fns(p.existing.Handle))
		pairs = append(pairs, "{{existing.name}}", fns(p.existing.Name))
		pairs = append(pairs, "{{existing.ID}}", fns(p.existing.ID))
	}

	if p.target == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{target}}", "target")
		pairs = append(pairs, "{{target.handle}}", "target")
		pairs = append(pairs, "{{target.name}}", "target")
		pairs = append(pairs, "{{target.ID}}", "target")
	} else {
		// replacement for "{{target}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{target}}",
			actionlog.Subject(
				"target",
				p.target.ID,
				p.target.Handle,
				p.target.Name,
			),
		)
		pairs = append(pairs, "{{target.handle}}", fns(p.target.Handle))
		pairs = append(pairs, "{{target.name}}", fns(p.target.Name))
		pairs = append(pairs, "{{target.ID}}", fns(p.target.ID))
	}

	if p.filter == nil {
		// a subject that was never set reads as its noun, and so does each of its fields
		pairs = append(pairs, "{{filter}}", "filter")
		pairs = append(pairs, "{{filter.query}}", "filter")
		pairs = append(pairs, "{{filter.roleID}}", "filter")
		pairs = append(pairs, "{{filter.memberID}}", "filter")
		pairs = append(pairs, "{{filter.handle}}", "filter")
		pairs = append(pairs, "{{filter.name}}", "filter")
		pairs = append(pairs, "{{filter.deleted}}", "filter")
		pairs = append(pairs, "{{filter.archived}}", "filter")
		pairs = append(pairs, "{{filter.sort}}", "filter")
	} else {
		// replacement for "{{filter}}": its ID first, then the fields as defined
		pairs = append(
			pairs,
			"{{filter}}",
			actionlog.Subject(
				"filter",
				p.filter.Query,
				p.filter.RoleID,
				p.filter.MemberID,
				p.filter.Handle,
				p.filter.Name,
				p.filter.Deleted,
				p.filter.Archived,
				p.filter.Sort,
			),
		)
		pairs = append(pairs, "{{filter.query}}", fns(p.filter.Query))
		pairs = append(pairs, "{{filter.roleID}}", fns(p.filter.RoleID))
		pairs = append(pairs, "{{filter.memberID}}", fns(p.filter.MemberID))
		pairs = append(pairs, "{{filter.handle}}", fns(p.filter.Handle))
		pairs = append(pairs, "{{filter.name}}", fns(p.filter.Name))
		pairs = append(pairs, "{{filter.deleted}}", fns(p.filter.Deleted))
		pairs = append(pairs, "{{filter.archived}}", fns(p.filter.Archived))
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
func (a *roleAction) String() string {
	var props = &roleActionProps{}

	if a.props != nil {
		props = a.props
	}

	return props.Format(a.log, nil)
}

func (e *roleAction) ToAction() *actionlog.Action {
	resource := e.resource
	var resourceProjectID uint64
	var resourceRevisionID uint64
	if e.props != nil && e.props.role != nil {
		if r, ok := any(e.props.role).(actionlog.RbacResourcer); ok {
			resource = r.RbacResource()
		}

		// Attribute the event to the project owning the affected resource. This is
		// independent of the request scope, so the log stays filterable per project
		// on routes that carry no project.
		if r, ok := any(e.props.role).(actionlog.ProjectResourcer); ok {
			resourceProjectID = r.ProjectRef()
		}

		// Attribute the event to the revision owning (or assigned to) the affected
		// resource. Work items (RevisionResourcer) file against the chain root and
		// carry their own, independent revision assignment. Everything else already
		// denormalises the revision onto ProjectRef() -- every projects row is its
		// own revision, so whichever revision project row a resource lives under
		// already is one.
		if r, ok := any(e.props.role).(actionlog.RevisionResourcer); ok {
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

// RoleActionSearch returns "system:role.search" action
//
// This function is auto-generated.
func RoleActionSearch(props ...*roleActionProps) *roleAction {
	a := &roleAction{
		timestamp: time.Now(),
		resource:  "system:role",
		action:    "search",
		log:       "searched for roles",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// RoleActionLookup returns "system:role.lookup" action
//
// This function is auto-generated.
func RoleActionLookup(props ...*roleActionProps) *roleAction {
	a := &roleAction{
		timestamp: time.Now(),
		resource:  "system:role",
		action:    "lookup",
		log:       "looked-up for a {{role}}",
		severity:  actionlog.Info,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// RoleActionCreate returns "system:role.create" action
//
// This function is auto-generated.
func RoleActionCreate(props ...*roleActionProps) *roleAction {
	a := &roleAction{
		timestamp: time.Now(),
		resource:  "system:role",
		action:    "create",
		log:       "created {{role}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// RoleActionUpdate returns "system:role.update" action
//
// This function is auto-generated.
func RoleActionUpdate(props ...*roleActionProps) *roleAction {
	a := &roleAction{
		timestamp: time.Now(),
		resource:  "system:role",
		action:    "update",
		log:       "updated {{role}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// RoleActionDelete returns "system:role.delete" action
//
// This function is auto-generated.
func RoleActionDelete(props ...*roleActionProps) *roleAction {
	a := &roleAction{
		timestamp: time.Now(),
		resource:  "system:role",
		action:    "delete",
		log:       "deleted {{role}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// RoleActionUndelete returns "system:role.undelete" action
//
// This function is auto-generated.
func RoleActionUndelete(props ...*roleActionProps) *roleAction {
	a := &roleAction{
		timestamp: time.Now(),
		resource:  "system:role",
		action:    "undelete",
		log:       "undeleted {{role}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// RoleActionArchive returns "system:role.archive" action
//
// This function is auto-generated.
func RoleActionArchive(props ...*roleActionProps) *roleAction {
	a := &roleAction{
		timestamp: time.Now(),
		resource:  "system:role",
		action:    "archive",
		log:       "archived {{role}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// RoleActionUnarchive returns "system:role.unarchive" action
//
// This function is auto-generated.
func RoleActionUnarchive(props ...*roleActionProps) *roleAction {
	a := &roleAction{
		timestamp: time.Now(),
		resource:  "system:role",
		action:    "unarchive",
		log:       "unarchived {{role}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// RoleActionMerge returns "system:role.merge" action
//
// This function is auto-generated.
func RoleActionMerge(props ...*roleActionProps) *roleAction {
	a := &roleAction{
		timestamp: time.Now(),
		resource:  "system:role",
		action:    "merge",
		log:       "merged {{target}} with {{role}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// RoleActionMembers returns "system:role.members" action
//
// This function is auto-generated.
func RoleActionMembers(props ...*roleActionProps) *roleAction {
	a := &roleAction{
		timestamp: time.Now(),
		resource:  "system:role",
		action:    "members",
		log:       "searched for members of {{role}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// RoleActionMemberAdd returns "system:role.memberAdd" action
//
// This function is auto-generated.
func RoleActionMemberAdd(props ...*roleActionProps) *roleAction {
	a := &roleAction{
		timestamp: time.Now(),
		resource:  "system:role",
		action:    "memberAdd",
		log:       "added {{member.email}} to {{role}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// RoleActionMemberRemove returns "system:role.memberRemove" action
//
// This function is auto-generated.
func RoleActionMemberRemove(props ...*roleActionProps) *roleAction {
	a := &roleAction{
		timestamp: time.Now(),
		resource:  "system:role",
		action:    "memberRemove",
		log:       "removed {{member.email}} from {{role}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// RoleActionMemberAddGroup returns "system:role.memberAddGroup" action
//
// This function is auto-generated.
func RoleActionMemberAddGroup(props ...*roleActionProps) *roleAction {
	a := &roleAction{
		timestamp: time.Now(),
		resource:  "system:role",
		action:    "memberAddGroup",
		log:       "added user group {{group}} to {{role}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// RoleActionMemberRemoveGroup returns "system:role.memberRemoveGroup" action
//
// This function is auto-generated.
func RoleActionMemberRemoveGroup(props ...*roleActionProps) *roleAction {
	a := &roleAction{
		timestamp: time.Now(),
		resource:  "system:role",
		action:    "memberRemoveGroup",
		log:       "removed user group {{group}} from {{role}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// RoleActionCloneRules returns "system:role.cloneRules" action
//
// This function is auto-generated.
func RoleActionCloneRules(props ...*roleActionProps) *roleAction {
	a := &roleAction{
		timestamp: time.Now(),
		resource:  "system:role",
		action:    "cloneRules",
		log:       "cloned rules from {{role}}",
		severity:  actionlog.Notice,
	}

	if len(props) > 0 {
		a.props = props[0]
	}

	return a
}

// RoleActionMembership returns "system:role.membership" action
//
// This function is auto-generated.
func RoleActionMembership(props ...*roleActionProps) *roleAction {
	a := &roleAction{
		timestamp: time.Now(),
		resource:  "system:role",
		action:    "membership",
		log:       "listed membership for user",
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

// RoleErrGeneric returns "system:role.generic" as *errors.Error
//
// This function is auto-generated.
func RoleErrGeneric(mm ...*roleActionProps) *errors.Error {
	var p = &roleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("failed to complete request due to internal error", nil),

		errors.Meta("type", "generic"),
		errors.Meta("resource", "system:role"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(roleLogMetaKey{}, "{{err}}"),
		errors.Meta(rolePropsMetaKey{}, p),
		errors.Meta(roleSeverityMetaKey{}, actionlog.Error),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "role.errors.generic"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// RoleErrNotFound returns "system:role.notFound" as *errors.Error
//
// This function is auto-generated.
func RoleErrNotFound(mm ...*roleActionProps) *errors.Error {
	var p = &roleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("role not found", nil),

		errors.Meta("type", "notFound"),
		errors.Meta("resource", "system:role"),

		errors.Meta(rolePropsMetaKey{}, p),
		errors.Meta(roleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "role.errors.notFound"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// RoleErrInvalidID returns "system:role.invalidID" as *errors.Error
//
// This function is auto-generated.
func RoleErrInvalidID(mm ...*roleActionProps) *errors.Error {
	var p = &roleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid ID", nil),

		errors.Meta("type", "invalidID"),
		errors.Meta("resource", "system:role"),

		errors.Meta(rolePropsMetaKey{}, p),
		errors.Meta(roleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "role.errors.invalidID"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// RoleErrInvalidHandle returns "system:role.invalidHandle" as *errors.Error
//
// This function is auto-generated.
func RoleErrInvalidHandle(mm ...*roleActionProps) *errors.Error {
	var p = &roleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("invalid handle", nil),

		errors.Meta("type", "invalidHandle"),
		errors.Meta("resource", "system:role"),

		errors.Meta(rolePropsMetaKey{}, p),
		errors.Meta(roleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "role.errors.invalidHandle"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// RoleErrInvalidName returns "system:role.invalidName" as *errors.Error
//
// This function is auto-generated.
func RoleErrInvalidName(mm ...*roleActionProps) *errors.Error {
	var p = &roleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a role needs a name", nil),

		errors.Meta("type", "invalidName"),
		errors.Meta("resource", "system:role"),

		errors.Meta(rolePropsMetaKey{}, p),
		errors.Meta(roleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "role.errors.invalidName"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// RoleErrStaleData returns "system:role.staleData" as *errors.Error
//
// This function is auto-generated.
func RoleErrStaleData(mm ...*roleActionProps) *errors.Error {
	var p = &roleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("role was modified by someone else or by a workflow after you've opened it. Please refresh to see the latest updated version", nil),

		errors.Meta("type", "staleData"),
		errors.Meta("resource", "system:role"),

		errors.Meta(rolePropsMetaKey{}, p),
		errors.Meta(roleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "role.errors.staleData"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// RoleErrSearchByMemberUserGroup returns "system:role.searchByMemberUserGroup" as *errors.Error
//
// This function is auto-generated.
func RoleErrSearchByMemberUserGroup(mm ...*roleActionProps) *errors.Error {
	var p = &roleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("can't search by both member and user group", nil),

		errors.Meta("type", "searchByMemberUserGroup"),
		errors.Meta("resource", "system:role"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(roleLogMetaKey{}, "failed to search or list roles; can't search by both member and user group"),
		errors.Meta(rolePropsMetaKey{}, p),
		errors.Meta(roleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "role.errors.searchByMemberUserGroup"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// RoleErrNotAllowedToRead returns "system:role.notAllowedToRead" as *errors.Error
//
// This function is auto-generated.
func RoleErrNotAllowedToRead(mm ...*roleActionProps) *errors.Error {
	var p = &roleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to read this role", nil),

		errors.Meta("type", "notAllowedToRead"),
		errors.Meta("resource", "system:role"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(roleLogMetaKey{}, "failed to read {{role.handle}}; insufficient permissions"),
		errors.Meta(rolePropsMetaKey{}, p),
		errors.Meta(roleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "role.errors.notAllowedToRead"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// RoleErrNotAllowedToSearch returns "system:role.notAllowedToSearch" as *errors.Error
//
// This function is auto-generated.
func RoleErrNotAllowedToSearch(mm ...*roleActionProps) *errors.Error {
	var p = &roleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to search or list roles", nil),

		errors.Meta("type", "notAllowedToSearch"),
		errors.Meta("resource", "system:role"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(roleLogMetaKey{}, "failed to search or list roles; insufficient permissions"),
		errors.Meta(rolePropsMetaKey{}, p),
		errors.Meta(roleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "role.errors.notAllowedToSearch"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// RoleErrNotAllowedToCreate returns "system:role.notAllowedToCreate" as *errors.Error
//
// This function is auto-generated.
func RoleErrNotAllowedToCreate(mm ...*roleActionProps) *errors.Error {
	var p = &roleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to create roles", nil),

		errors.Meta("type", "notAllowedToCreate"),
		errors.Meta("resource", "system:role"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(roleLogMetaKey{}, "failed to create role; insufficient permissions"),
		errors.Meta(rolePropsMetaKey{}, p),
		errors.Meta(roleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "role.errors.notAllowedToCreate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// RoleErrNotAllowedToUpdate returns "system:role.notAllowedToUpdate" as *errors.Error
//
// This function is auto-generated.
func RoleErrNotAllowedToUpdate(mm ...*roleActionProps) *errors.Error {
	var p = &roleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to update this role", nil),

		errors.Meta("type", "notAllowedToUpdate"),
		errors.Meta("resource", "system:role"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(roleLogMetaKey{}, "failed to update {{role.handle}}; insufficient permissions"),
		errors.Meta(rolePropsMetaKey{}, p),
		errors.Meta(roleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "role.errors.notAllowedToUpdate"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// RoleErrNotAllowedToDelete returns "system:role.notAllowedToDelete" as *errors.Error
//
// This function is auto-generated.
func RoleErrNotAllowedToDelete(mm ...*roleActionProps) *errors.Error {
	var p = &roleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to delete this role", nil),

		errors.Meta("type", "notAllowedToDelete"),
		errors.Meta("resource", "system:role"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(roleLogMetaKey{}, "failed to delete {{role.handle}}; insufficient permissions"),
		errors.Meta(rolePropsMetaKey{}, p),
		errors.Meta(roleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "role.errors.notAllowedToDelete"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// RoleErrNotAllowedToUndelete returns "system:role.notAllowedToUndelete" as *errors.Error
//
// This function is auto-generated.
func RoleErrNotAllowedToUndelete(mm ...*roleActionProps) *errors.Error {
	var p = &roleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to undelete this role", nil),

		errors.Meta("type", "notAllowedToUndelete"),
		errors.Meta("resource", "system:role"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(roleLogMetaKey{}, "failed to undelete {{role.handle}}; insufficient permissions"),
		errors.Meta(rolePropsMetaKey{}, p),
		errors.Meta(roleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "role.errors.notAllowedToUndelete"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// RoleErrNotAllowedToArchive returns "system:role.notAllowedToArchive" as *errors.Error
//
// This function is auto-generated.
func RoleErrNotAllowedToArchive(mm ...*roleActionProps) *errors.Error {
	var p = &roleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to archive this role", nil),

		errors.Meta("type", "notAllowedToArchive"),
		errors.Meta("resource", "system:role"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(roleLogMetaKey{}, "failed to archive {{role.handle}}; insufficient permissions"),
		errors.Meta(rolePropsMetaKey{}, p),
		errors.Meta(roleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "role.errors.notAllowedToArchive"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// RoleErrNotAllowedToUnarchive returns "system:role.notAllowedToUnarchive" as *errors.Error
//
// This function is auto-generated.
func RoleErrNotAllowedToUnarchive(mm ...*roleActionProps) *errors.Error {
	var p = &roleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to unarchive this role", nil),

		errors.Meta("type", "notAllowedToUnarchive"),
		errors.Meta("resource", "system:role"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(roleLogMetaKey{}, "failed to unarchive {{role.handle}}; insufficient permissions"),
		errors.Meta(rolePropsMetaKey{}, p),
		errors.Meta(roleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "role.errors.notAllowedToUnarchive"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// RoleErrNotAllowedToCloneRules returns "system:role.notAllowedToCloneRules" as *errors.Error
//
// This function is auto-generated.
func RoleErrNotAllowedToCloneRules(mm ...*roleActionProps) *errors.Error {
	var p = &roleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to clone rules of this role", nil),

		errors.Meta("type", "notAllowedToCloneRules"),
		errors.Meta("resource", "system:role"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(roleLogMetaKey{}, "failed to clone rules of {{role.handle}}; insufficient permissions"),
		errors.Meta(rolePropsMetaKey{}, p),
		errors.Meta(roleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "role.errors.notAllowedToCloneRules"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// RoleErrNotAllowedToManageMembers returns "system:role.notAllowedToManageMembers" as *errors.Error
//
// This function is auto-generated.
func RoleErrNotAllowedToManageMembers(mm ...*roleActionProps) *errors.Error {
	var p = &roleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("not allowed to manage role members", nil),

		errors.Meta("type", "notAllowedToManageMembers"),
		errors.Meta("resource", "system:role"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(roleLogMetaKey{}, "failed to manage {{role.handle}} members; insufficient permissions"),
		errors.Meta(rolePropsMetaKey{}, p),
		errors.Meta(roleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "role.errors.notAllowedToManageMembers"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// RoleErrGroupNotInProject returns "system:role.groupNotInProject" as *errors.Error
//
// This function is auto-generated.
func RoleErrGroupNotInProject(mm ...*roleActionProps) *errors.Error {
	var p = &roleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("a project's role can be given only to the project's own user groups", nil),

		errors.Meta("type", "groupNotInProject"),
		errors.Meta("resource", "system:role"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(roleLogMetaKey{}, "refused to give {{role.handle}} to a user group of another project or of the organisation"),
		errors.Meta(rolePropsMetaKey{}, p),
		errors.Meta(roleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "role.errors.groupNotInProject"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// RoleErrHandleNotUnique returns "system:role.handleNotUnique" as *errors.Error
//
// This function is auto-generated.
func RoleErrHandleNotUnique(mm ...*roleActionProps) *errors.Error {
	var p = &roleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("role handle not unique", nil),

		errors.Meta("type", "handleNotUnique"),
		errors.Meta("resource", "system:role"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(roleLogMetaKey{}, "used duplicate handle ({{role.handle}}) for role"),
		errors.Meta(rolePropsMetaKey{}, p),
		errors.Meta(roleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "role.errors.handleNotUnique"),

		errors.StackSkip(1),
	)

	if len(mm) > 0 {
	}

	return e
}

// RoleErrNameNotUnique returns "system:role.nameNotUnique" as *errors.Error
//
// This function is auto-generated.
func RoleErrNameNotUnique(mm ...*roleActionProps) *errors.Error {
	var p = &roleActionProps{}
	if len(mm) > 0 {
		p = mm[0]
	}

	var e = errors.New(
		errors.KindInternal,

		p.Format("role name not unique", nil),

		errors.Meta("type", "nameNotUnique"),
		errors.Meta("resource", "system:role"),

		// action log entry; no formatting, it will be applied inside recordAction fn.
		errors.Meta(roleLogMetaKey{}, "used duplicate name ({{role.name}}) for role"),
		errors.Meta(rolePropsMetaKey{}, p),
		errors.Meta(roleSeverityMetaKey{}, actionlog.Warning),

		// translation namespace & key
		errors.Meta(locale.ErrorMetaNamespace{}, "system"),
		errors.Meta(locale.ErrorMetaKey{}, "role.errors.nameNotUnique"),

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
func (svc role) recordAction(ctx context.Context, props *roleActionProps, actionFn func(...*roleActionProps) *roleAction, err error, diff ...any) error {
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
		if s, ok := m[roleSeverityMetaKey{}].(actionlog.Severity); ok {
			a.Severity = s
		}
		if log := m.AsString(roleLogMetaKey{}); log != "" {
			a.Description = props.Format(log, err)
		}

		if p, has := m[rolePropsMetaKey{}]; has {
			a.Meta = p.(*roleActionProps).Serialize()
		}

		svc.actionlog.Record(ctx, a)
	default:
		svc.actionlog.Record(ctx, a)
	}

	// Original error is passed on
	return err
}
