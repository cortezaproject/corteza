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
	memberAdd    func(ctx context.Context, roleID, userID uint64) error
	memberRemove func(ctx context.Context, roleID, userID uint64) error
	notices      func(ctx context.Context, projectID uint64) (sysTypes.ProjectPrivacyNoticeSet, error)
	setNotice    func(ctx context.Context, projectID, userID uint64, accepted bool) error
	create       func(ctx context.Context, projectID uint64, name, email string, roleIDs []uint64, accepted bool) (*sysTypes.User, error)
}{
	roles: func(ctx context.Context, projectID uint64) (sysTypes.RoleSet, error) {
		set, _, err := sysService.DefaultRole.Find(ctx, sysTypes.RoleFilter{ProjectID: projectID, Paging: filter.Paging{Limit: 200}})
		return sysService.WithoutOwnerRoles(set), err
	},
	members: func(ctx context.Context, roleID uint64) (sysTypes.RoleMemberSet, error) {
		return sysService.DefaultRole.MemberList(ctx, roleID)
	},
	memberAdd: func(ctx context.Context, roleID, userID uint64) error {
		return sysService.DefaultRole.MemberAdd(ctx, roleID, userID)
	},
	memberRemove: func(ctx context.Context, roleID, userID uint64) error {
		return sysService.DefaultRole.MemberRemove(ctx, roleID, userID)
	},
	notices: func(ctx context.Context, projectID uint64) (sysTypes.ProjectPrivacyNoticeSet, error) {
		return sysService.DefaultProject.ListPrivacyNotices(ctx, projectID)
	},
	setNotice: func(ctx context.Context, projectID, userID uint64, accepted bool) error {
		_, err := sysService.DefaultProject.SetPrivacyNotice(ctx, projectID, userID, accepted)
		return err
	},
	create: func(ctx context.Context, projectID uint64, name, email string, roleIDs []uint64, accepted bool) (*sysTypes.User, error) {
		return sysService.DefaultProject.CreateEndUser(ctx, projectID, name, email, roleIDs, accepted)
	},
}

type (
	endUserRole struct {
		RoleID string `json:"roleID"`
		Name   string `json:"name"`
		Handle string `json:"handle,omitempty"`
	}

	endUserItem struct {
		UserID                  string        `json:"userID"`
		Name                    string        `json:"name,omitempty"`
		Handle                  string        `json:"handle,omitempty"`
		Email                   string        `json:"email,omitempty"`
		Roles                   []endUserRole `json:"roles"`
		PrivacyNoticeAcceptedAt *time.Time    `json:"privacyNoticeAcceptedAt,omitempty"`
	}

	// endUserState is a version's end-user roles and who holds each.
	endUserState struct {
		roles   sysTypes.RoleSet
		holders map[uint64][]*sysTypes.Role
		order   []uint64
	}
)

const userResourcePrefix = "corteza::system:user/"

// loadEndUsers reads the version's end-user roles and their user members.
func loadEndUsers(ctx context.Context, projectID uint64) (*endUserState, error) {
	roles, err := projectEndUsers.roles(ctx, projectID)
	if err != nil {
		return nil, toolkit.Errf("end-user role list", err)
	}

	st := &endUserState{holders: map[uint64][]*sysTypes.Role{}}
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
			raw, ok := strings.CutPrefix(m.Resource, userResourcePrefix)
			if !ok {
				continue
			}
			id, err := strconv.ParseUint(raw, 10, 64)
			if err != nil || id == 0 {
				continue
			}
			if _, seen := st.holders[id]; !seen {
				st.order = append(st.order, id)
			}
			st.holders[id] = append(st.holders[id], r)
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

func roleItems(rr []*sysTypes.Role) []endUserRole {
	out := make([]endUserRole, 0, len(rr))
	for _, r := range rr {
		out = append(out, endUserRole{RoleID: idStr(r.ID), Name: r.Name, Handle: r.Handle})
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
		if len(st.holders[u.ID]) > 0 {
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
		"projectID":    idStr(p.ID),
		"endUserRoles": roleItems(st.roles),
		"endUsers":     items,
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
		items = append(items, endUserItem{UserID: idStr(id), Roles: roleItems(st.holders[id])})
	}

	var notes []string
	if note := nameUsers(ctx, strs, func(u *sysTypes.User) {
		it := &items[byUser[idStr(u.ID)]]
		it.Name, it.Handle, it.Email = u.Name, u.Handle, u.Email
	}); note != "" {
		notes = append(notes, note)
	}

	if len(ids) > 0 {
		nn, err := projectEndUsers.notices(ctx, p.ID)
		if err != nil {
			notes = append(notes, "privacy notice acceptances could not be read: "+err.Error())
		}
		for _, n := range nn {
			if i, ok := byUser[idStr(n.UserID)]; ok && n.AcceptedAt != nil {
				items[i].PrivacyNoticeAcceptedAt = n.AcceptedAt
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

	st, err := loadEndUsers(ctx, p.ID)
	if err != nil {
		return nil, err
	}

	roles, err := endUserRolesArg(args, p, st, true)
	if err != nil {
		return nil, err
	}

	ids := make([]uint64, 0, len(roles))
	for _, r := range roles {
		ids = append(ids, r.ID)
	}

	u, err := projectEndUsers.create(ctx, p.ID, strings.TrimSpace(name), strings.TrimSpace(email), ids, toolkit.Bool(args, "privacyNoticeAccepted"))
	if err != nil {
		if u != nil {
			return nil, fmt.Errorf("end-user create failed after user %d was created (some roles or the privacy notice may be missing; finish with system_project_end_user_update): %w", u.ID, err)
		}
		return nil, toolkit.Errf("end-user create", err)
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

	st, err := loadEndUsers(ctx, p.ID)
	if err != nil {
		return nil, err
	}

	if _, present := args["roles"]; present {
		wanted, err := endUserRolesArg(args, p, st, false)
		if err != nil {
			return nil, err
		}
		if len(wanted) == 0 {
			return nil, fmt.Errorf("roles is empty; to take every end-user role away use system_project_end_user_remove")
		}

		held := map[uint64]bool{}
		for _, r := range st.holders[u.ID] {
			held[r.ID] = true
		}
		keep := map[uint64]bool{}
		for _, r := range wanted {
			keep[r.ID] = true
			if !held[r.ID] {
				if err = projectEndUsers.memberAdd(ctx, r.ID, u.ID); err != nil {
					return nil, toolkit.Errf(fmt.Sprintf("end-user role %q add", r.Name), err)
				}
			}
		}
		for _, r := range st.holders[u.ID] {
			if !keep[r.ID] {
				if err = projectEndUsers.memberRemove(ctx, r.ID, u.ID); err != nil {
					return nil, toolkit.Errf(fmt.Sprintf("end-user role %q remove", r.Name), err)
				}
			}
		}
	}

	if accepted, present := toolkit.OptBool(args, "privacyNoticeAccepted"); present {
		if err = projectEndUsers.setNotice(ctx, p.ID, u.ID, accepted); err != nil {
			return nil, toolkit.Errf("privacy notice update", err)
		}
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

	held := st.holders[u.ID]
	if len(held) == 0 {
		return nil, toolkit.NotFoundf("user %d holds no end-user role of project %s", u.ID, projectName(p))
	}
	for _, r := range held {
		if err = projectEndUsers.memberRemove(ctx, r.ID, u.ID); err != nil {
			return nil, toolkit.Errf(fmt.Sprintf("end-user role %q remove", r.Name), err)
		}
	}

	return toolkit.JSONResult(map[string]any{
		"projectID":    idStr(p.ID),
		"userID":       idStr(u.ID),
		"rolesRemoved": roleItems(held),
		"note":         "the user account is kept; the privacy notice record stays",
	})
}

// endUserRolesArg reads 'roles' as end-user roles of the version.
func endUserRolesArg(args map[string]any, p *sysTypes.Project, st *endUserState, required bool) ([]*sysTypes.Role, error) {
	var refs []string
	present, err := decodeJSONArg(args, "roles", "a JSON array of role IDs, handles or names", &refs)
	if err != nil {
		return nil, err
	}
	roles, err := st.endUserRoleRefs(p, refs)
	if err != nil {
		return nil, err
	}
	if required && (!present || len(roles) == 0) {
		return nil, toolkit.Requiredf("roles is required: at least one end-user role of the version")
	}
	return roles, nil
}

// endUserResult re-reads the person as an end-user of the version.
func endUserResult(ctx context.Context, p *sysTypes.Project, userID uint64) (*mcp.CallToolResult, error) {
	st, err := loadEndUsers(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	items, note := endUserItems(ctx, p, st, []uint64{userID})
	res := map[string]any{"projectID": idStr(p.ID), "endUser": items[0]}
	if note != "" {
		res["note"] = note
	}
	return toolkit.JSONResultWith(res, map[string]string{"url": projectSectionURL(p.ID, "build", "users")})
}
