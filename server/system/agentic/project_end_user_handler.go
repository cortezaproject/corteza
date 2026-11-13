package agentic

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

// Declarations for these handlers are in project_end_user_tools.go, in the
// same order.

// projectEndUsers are the calls the end-user tools make; a variable so tests
// can stand in for the services.
var projectEndUsers = struct {
	roles        func(ctx context.Context, projectID uint64) (sysTypes.RoleSet, error)
	members      func(ctx context.Context, roleID uint64) (sysTypes.RoleMemberSet, error)
	records      func(ctx context.Context, projectID uint64) (sysTypes.ProjectEndUserSet, error)
	groups       func(ctx context.Context, projectID uint64) (sysTypes.UserGroupSet, error)
	groupMembers func(ctx context.Context, userGroupID uint64) (sysTypes.UserSet, error)
	add          func(ctx context.Context, projectID, userID uint64) error
	remove       func(ctx context.Context, projectID, userID uint64) error
	notices      func(ctx context.Context, projectID uint64) (sysTypes.ProjectPrivacyNoticeSet, error)
	notice       func(ctx context.Context, projectID uint64) (*sysTypes.ProjectPrivacyNoticeState, error)
	setNotice    func(ctx context.Context, projectID, userID uint64, accepted bool, note string) error
	create       func(ctx context.Context, projectID uint64, name, email string, accepted bool) (*sysTypes.User, error)
}{
	roles: func(ctx context.Context, projectID uint64) (sysTypes.RoleSet, error) {
		set, _, err := sysService.DefaultRole.Find(ctx, sysTypes.RoleFilter{ProjectID: projectID, Paging: filter.Paging{Limit: 200}})
		return sysService.WithoutOwnerRoles(set), err
	},
	members: func(ctx context.Context, roleID uint64) (sysTypes.RoleMemberSet, error) {
		return sysService.DefaultRole.MemberList(ctx, roleID)
	},
	records: func(ctx context.Context, projectID uint64) (sysTypes.ProjectEndUserSet, error) {
		return sysService.DefaultProject.ListEndUsers(ctx, projectID)
	},
	groups: func(ctx context.Context, projectID uint64) (sysTypes.UserGroupSet, error) {
		set, _, err := sysService.DefaultUserGroup.Search(ctx, sysTypes.UserGroupFilter{ProjectID: projectID, Paging: filter.Paging{Limit: 200}})
		return set, err
	},
	groupMembers: func(ctx context.Context, userGroupID uint64) (sysTypes.UserSet, error) {
		return sysService.DefaultUserGroup.MemberList(ctx, userGroupID)
	},
	add: func(ctx context.Context, projectID, userID uint64) error {
		_, err := sysService.DefaultProject.AddEndUser(ctx, projectID, userID)
		return err
	},
	remove: func(ctx context.Context, projectID, userID uint64) error {
		return sysService.DefaultProject.RemoveEndUser(ctx, projectID, userID)
	},
	notices: func(ctx context.Context, projectID uint64) (sysTypes.ProjectPrivacyNoticeSet, error) {
		return sysService.DefaultProject.ListPrivacyNotices(ctx, projectID)
	},
	notice: func(ctx context.Context, projectID uint64) (*sysTypes.ProjectPrivacyNoticeState, error) {
		return sysService.DefaultProject.PrivacyNotice(ctx, projectID)
	},
	setNotice: func(ctx context.Context, projectID, userID uint64, accepted bool, note string) error {
		_, err := sysService.DefaultProject.SetPrivacyNotice(ctx, projectID, userID, accepted, note, 0)
		return err
	},
	create: func(ctx context.Context, projectID uint64, name, email string, accepted bool) (*sysTypes.User, error) {
		return sysService.DefaultProject.CreateEndUser(ctx, projectID, name, email, nil, accepted)
	},
}

type (
	// endUserRole is a role a person holds: through the user group named in
	// Group, or directly when Group is empty.
	endUserRole struct {
		RoleID string `json:"roleID"`
		Name   string `json:"name"`
		Handle string `json:"handle,omitempty"`
		Group  string `json:"group,omitempty"`
	}

	endUserGroup struct {
		UserGroupID string `json:"userGroupID"`
		Name        string `json:"name"`
	}

	endUserItem struct {
		UserID        string                 `json:"userID"`
		Name          string                 `json:"name,omitempty"`
		Handle        string                 `json:"handle,omitempty"`
		Email         string                 `json:"email,omitempty"`
		Group         *endUserGroup          `json:"group,omitempty"`
		Roles         []endUserRole          `json:"roles"`
		PrivacyNotice *endUserNoticeAccepted `json:"privacyNotice,omitempty"`
	}

	// endUserNoticeAccepted is the latest privacy notice version a person
	// accepted: the current one when they have. Version 0 is an acceptance
	// recorded before the notice had versions.
	endUserNoticeAccepted struct {
		AcceptedCurrent bool       `json:"acceptedCurrent"`
		Version         int        `json:"version"`
		AcceptedAt      *time.Time `json:"acceptedAt,omitempty"`
		Method          string     `json:"method,omitempty"`
		RecordedBy      string     `json:"recordedBy,omitempty"`
		Note            string     `json:"note,omitempty"`
	}

	// endUserState is a version's end-user roles and its end-users: the
	// people added to the project, holding one of its roles directly, or in
	// one of its user groups.
	endUserState struct {
		roles      sysTypes.RoleSet
		holders    map[uint64][]*sysTypes.Role
		groupRoles map[uint64][]*sysTypes.Role
		groupOf    map[uint64]*sysTypes.UserGroup
		known      map[uint64]bool
		order      []uint64
		note       string
	}
)

const (
	userResourcePrefix      = "corteza::system:user/"
	userGroupResourcePrefix = "corteza::system:user-group/"
)

// endUserGroupName is how the console names a project's user group.
func endUserGroupName(g *sysTypes.UserGroup) string {
	if g.Meta != nil && strings.TrimSpace(g.Meta.Short) != "" {
		return strings.TrimSpace(g.Meta.Short)
	}
	return g.Handle
}

func (st *endUserState) see(id uint64) {
	if id != 0 && !st.known[id] {
		st.known[id] = true
		st.order = append(st.order, id)
	}
}

// rolesOf is everything the person holds: their own roles, then those their
// group gives them besides.
func (st *endUserState) rolesOf(userID uint64) []endUserRole {
	out := roleItems(st.holders[userID], "")
	if g := st.groupOf[userID]; g != nil {
		held := map[uint64]bool{}
		for _, r := range st.holders[userID] {
			held[r.ID] = true
		}
		var given []*sysTypes.Role
		for _, r := range st.groupRoles[g.ID] {
			if !held[r.ID] {
				given = append(given, r)
			}
		}
		out = append(out, roleItems(given, endUserGroupName(g))...)
	}
	return out
}

// loadEndUsers reads the version's end-user roles, who holds each, the
// project's user groups with their members, and the people added to the
// project. What could not be read is in the state's note.
func loadEndUsers(ctx context.Context, projectID uint64) (*endUserState, error) {
	roles, err := projectEndUsers.roles(ctx, projectID)
	if err != nil {
		return nil, toolkit.Errf("end-user role list", err)
	}

	st := &endUserState{
		holders:    map[uint64][]*sysTypes.Role{},
		groupRoles: map[uint64][]*sysTypes.Role{},
		groupOf:    map[uint64]*sysTypes.UserGroup{},
		known:      map[uint64]bool{},
	}

	recs, err := projectEndUsers.records(ctx, projectID)
	if err != nil {
		return nil, toolkit.Errf("end-user list", err)
	}
	for _, r := range recs {
		st.see(r.UserID)
	}

	for _, r := range roles {
		if r.ProjectID != projectID || r.DeletedAt != nil {
			continue
		}
		st.roles = append(st.roles, r)

		mm, err := projectEndUsers.members(ctx, r.ID)
		if err != nil {
			return nil, toolkit.Errf("end-user role member list", err)
		}
		for _, m := range mm {
			if raw, ok := strings.CutPrefix(m.Resource, userGroupResourcePrefix); ok {
				if id, err := strconv.ParseUint(raw, 10, 64); err == nil && id != 0 {
					st.groupRoles[id] = append(st.groupRoles[id], r)
				}
				continue
			}
			raw, ok := strings.CutPrefix(m.Resource, userResourcePrefix)
			if !ok {
				continue
			}
			id, err := strconv.ParseUint(raw, 10, 64)
			if err != nil || id == 0 {
				continue
			}
			st.see(id)
			st.holders[id] = append(st.holders[id], r)
		}
	}

	groups, err := projectEndUsers.groups(ctx, projectID)
	if err != nil {
		st.note = "the project's user groups could not be read, so people in them are left out: " + err.Error()
		return st, nil
	}
	for _, g := range groups {
		if g.DeletedAt != nil {
			continue
		}
		uu, err := projectEndUsers.groupMembers(ctx, g.ID)
		if err != nil {
			st.note = "the members of a user group could not be read: " + err.Error()
			continue
		}
		for _, u := range uu {
			st.see(u.ID)
			st.groupOf[u.ID] = g
		}
	}
	return st, nil
}

// endUserRoleRefs resolves role references among the version's end-user
// roles: an ID, the handle, its suffix after the project prefix, or the name.
func (st *endUserState) endUserRoleRefs(p *sysTypes.Project, refs []string) ([]*sysTypes.Role, error) {
	out := make([]*sysTypes.Role, 0, len(refs))
	seen := map[uint64]bool{}
	for _, ref := range refs {
		ref = strings.TrimSpace(ref)
		if ref == "" {
			continue
		}
		r, err := st.endUserRole(p, ref)
		if err != nil {
			return nil, err
		}
		if !seen[r.ID] {
			seen[r.ID] = true
			out = append(out, r)
		}
	}
	return out, nil
}

func (st *endUserState) endUserRole(p *sysTypes.Project, ref string) (*sysTypes.Role, error) {
	var match []*sysTypes.Role
	for _, r := range st.roles {
		_, suffix, _ := strings.Cut(strings.TrimPrefix(r.Handle, "proj_"), "_")
		if idStr(r.ID) == ref || r.Handle == ref || suffix == ref || strings.EqualFold(r.Name, ref) {
			match = append(match, r)
		}
	}
	switch len(match) {
	case 1:
		return match[0], nil
	case 0:
		names := make([]string, 0, len(st.roles))
		for _, r := range st.roles {
			names = append(names, fmt.Sprintf("%q (%d)", r.Name, r.ID))
		}
		if len(names) == 0 {
			return nil, fmt.Errorf("project %s has no end-user role; create one with system_project_role_create on the draft", projectName(p))
		}
		return nil, fmt.Errorf("%q is not an end-user role of project %s; its roles are %s", ref, projectName(p), strings.Join(names, ", "))
	default:
		return nil, fmt.Errorf("%q matches more than one end-user role of project %s; use the role ID", ref, projectName(p))
	}
}

func roleItems(rr []*sysTypes.Role, group string) []endUserRole {
	out := make([]endUserRole, 0, len(rr))
	for _, r := range rr {
		out = append(out, endUserRole{RoleID: idStr(r.ID), Name: r.Name, Handle: r.Handle, Group: group})
	}
	sort.SliceStable(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

func (h *projectHandler) endUserLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	p, err := findProject(ctx, projectID)
	if err != nil {
		return nil, toolkit.Errf("project lookup", err)
	}

	st, err := loadEndUsers(ctx, p.ID)
	if err != nil {
		return nil, err
	}

	ids := st.order
	ref, err := toolkit.Ref(args, "user")
	if err != nil {
		return nil, err
	}
	if ref = strings.TrimSpace(ref); ref != "" {
		u, err := projectMembers.findUser(ctx, ref)
		if err != nil {
			return nil, toolkit.Errf("user lookup", err)
		}
		ids = nil
		if st.known[u.ID] {
			ids = []uint64{u.ID}
		}
	}

	limit := int(toolkit.Page(args).Limit)
	truncated := len(ids) > limit
	if truncated {
		ids = ids[:limit]
	}

	items, note := endUserItems(ctx, p, st, ids)

	res := map[string]any{
		"projectID":                   idStr(p.ID),
		"endUserRoles":                roleItems(st.roles, ""),
		"endUsers":                    items,
		"currentPrivacyNoticeVersion": currentNoticeNumber(ctx, p),
	}
	if truncated {
		res["truncated"] = true
		res["total"] = len(st.order)
	}
	if note != "" {
		res["note"] = note
	}
	return toolkit.JSONResultWith(res, map[string]string{"url": projectSectionURL(p.ID, "build", "users")})
}

// endUserItems describes the given holders, named and with their privacy
// notice acceptance; the note says what could not be read.
func endUserItems(ctx context.Context, p *sysTypes.Project, st *endUserState, ids []uint64) ([]endUserItem, string) {
	items := make([]endUserItem, 0, len(ids))
	byUser := make(map[string]int, len(ids))
	strs := make([]string, 0, len(ids))
	for _, id := range ids {
		byUser[idStr(id)] = len(items)
		strs = append(strs, idStr(id))
		it := endUserItem{UserID: idStr(id), Roles: st.rolesOf(id)}
		if g := st.groupOf[id]; g != nil {
			it.Group = &endUserGroup{UserGroupID: idStr(g.ID), Name: endUserGroupName(g)}
		}
		items = append(items, it)
	}

	var notes []string
	if st.note != "" {
		notes = append(notes, st.note)
	}
	if note := nameUsers(ctx, strs, func(u *sysTypes.User) {
		it := &items[byUser[idStr(u.ID)]]
		it.Name, it.Handle, it.Email = u.Name, u.Handle, u.Email
	}); note != "" {
		notes = append(notes, note)
	}

	if len(ids) > 0 {
		accepted, note := latestAcceptances(ctx, p)
		if note != "" {
			notes = append(notes, note)
		}
		for uid, a := range accepted {
			if i, ok := byUser[uid]; ok {
				items[i].PrivacyNotice = a
			}
		}
	}

	sort.SliceStable(items, func(i, j int) bool {
		return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
	})
	return items, strings.Join(notes, "; ")
}

func (h *projectHandler) endUserCreate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	p, err := findProject(ctx, projectID)
	if err != nil {
		return nil, toolkit.Errf("project lookup", err)
	}

	name, err := toolkit.ReqStr(args, "name")
	if err != nil {
		return nil, err
	}
	email, err := toolkit.ReqStr(args, "email")
	if err != nil {
		return nil, err
	}

	u, err := projectEndUsers.create(ctx, p.ID, strings.TrimSpace(name), strings.TrimSpace(email), toolkit.Bool(args, "privacyNoticeAccepted"))
	if err != nil {
		if u != nil {
			return nil, fmt.Errorf("end-user create failed after user %d was created (add them with system_project_end_user_add): %w", u.ID, err)
		}
		return nil, toolkit.Errf("end-user create", err)
	}

	return endUserResult(ctx, p, u.ID)
}

func (h *projectHandler) endUserAdd(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	p, err := findProject(ctx, projectID)
	if err != nil {
		return nil, toolkit.Errf("project lookup", err)
	}

	u, err := memberUserArg(ctx, args)
	if err != nil {
		return nil, err
	}

	if err = projectEndUsers.add(ctx, p.ID, u.ID); err != nil {
		return nil, toolkit.Errf("end-user add", err)
	}

	return endUserResult(ctx, p, u.ID)
}

func (h *projectHandler) endUserUpdate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	p, err := findProject(ctx, projectID)
	if err != nil {
		return nil, toolkit.Errf("project lookup", err)
	}

	u, err := memberUserArg(ctx, args)
	if err != nil {
		return nil, err
	}

	if _, present := args["roles"]; present {
		return nil, fmt.Errorf("roles reach end-users through the project's user groups; put the person in a group with system_user_group_member_add")
	}

	accepted, present := toolkit.OptBool(args, "privacyNoticeAccepted")
	if !present {
		return nil, toolkit.Requiredf("privacyNoticeAccepted is required: it is the one thing this tool changes")
	}
	note, _ := args["privacyNoticeNote"].(string)
	if err = projectEndUsers.setNotice(ctx, p.ID, u.ID, accepted, note); err != nil {
		return nil, toolkit.Errf("privacy notice update", err)
	}

	return endUserResult(ctx, p, u.ID)
}

func (h *projectHandler) endUserRemove(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	p, err := findProject(ctx, projectID)
	if err != nil {
		return nil, toolkit.Errf("project lookup", err)
	}

	u, err := memberUserArg(ctx, args)
	if err != nil {
		return nil, err
	}

	st, err := loadEndUsers(ctx, p.ID)
	if err != nil {
		return nil, err
	}

	if !st.known[u.ID] {
		return nil, toolkit.NotFoundf("user %d is not an end-user of project %s", u.ID, projectName(p))
	}
	if err = projectEndUsers.remove(ctx, p.ID, u.ID); err != nil {
		return nil, toolkit.Errf("end-user remove", err)
	}

	res := map[string]any{
		"projectID":    idStr(p.ID),
		"userID":       idStr(u.ID),
		"rolesRemoved": roleItems(st.holders[u.ID], ""),
		"note":         "the user account is kept; the privacy notice acceptances stay",
	}
	if g := st.groupOf[u.ID]; g != nil {
		res["leftGroup"] = endUserGroup{UserGroupID: idStr(g.ID), Name: endUserGroupName(g)}
	}
	return toolkit.JSONResult(res)
}

// latestAcceptances is each person's latest privacy notice acceptance on the
// project, by user ID: the current version's when they accepted it, else the
// newest version they did. The note says what could not be read.
func latestAcceptances(ctx context.Context, p *sysTypes.Project) (map[string]*endUserNoticeAccepted, string) {
	nn, err := projectEndUsers.notices(ctx, p.ID)
	if err != nil {
		return nil, "privacy notice acceptances could not be read: " + err.Error()
	}
	st, err := projectEndUsers.notice(ctx, p.ID)
	if err != nil {
		return nil, "privacy notice versions could not be read: " + err.Error()
	}

	number := map[uint64]int{}
	var current uint64
	if st != nil {
		for _, v := range st.Versions {
			number[v.ID] = v.Number
		}
		if st.Current != nil {
			current = st.Current.ID
		}
	}

	out := map[string]*endUserNoticeAccepted{}
	for _, n := range nn {
		if n.AcceptedAt == nil {
			continue
		}
		a := &endUserNoticeAccepted{
			AcceptedCurrent: current != 0 && n.VersionID == current,
			Version:         number[n.VersionID],
			AcceptedAt:      n.AcceptedAt,
			Method:          n.Method,
			Note:            n.Note,
		}
		if a.Method == "" {
			a.Method = sysTypes.PrivacyNoticeMethodRecorded
		}
		if n.RecordedBy != 0 {
			a.RecordedBy = idStr(n.RecordedBy)
		}
		uid := idStr(n.UserID)
		if was, ok := out[uid]; ok && (was.AcceptedCurrent || (!a.AcceptedCurrent && was.Version >= a.Version)) {
			continue
		}
		out[uid] = a
	}
	return out, ""
}

// currentNoticeNumber is the number of the project's current privacy notice
// version, 0 when none is published.
func currentNoticeNumber(ctx context.Context, p *sysTypes.Project) int {
	st, err := projectEndUsers.notice(ctx, p.ID)
	if err != nil || st == nil || st.Current == nil {
		return 0
	}
	return st.Current.Number
}

// endUserResult re-reads the person as an end-user of the version.
func endUserResult(ctx context.Context, p *sysTypes.Project, userID uint64) (*mcp.CallToolResult, error) {
	st, err := loadEndUsers(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	items, note := endUserItems(ctx, p, st, []uint64{userID})
	res := map[string]any{"projectID": idStr(p.ID), "endUser": items[0], "currentPrivacyNoticeVersion": currentNoticeNumber(ctx, p)}
	if note != "" {
		res["note"] = note
	}
	return toolkit.JSONResultWith(res, map[string]string{"url": projectSectionURL(p.ID, "build", "users")})
}
