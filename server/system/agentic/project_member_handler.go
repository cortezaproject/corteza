package agentic

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

// Declarations for these handlers are in project_member_tools.go, in the same
// order.

// projectMembers are the service calls the member writes make; a variable so
// tests can stand in for the service.
var projectMembers = struct {
	add        func(ctx context.Context, m *sysTypes.ProjectMember) (*sysTypes.ProjectMember, error)
	remove     func(ctx context.Context, projectID, userID uint64, role sysTypes.ProjectMemberRole) error
	updateRole func(ctx context.Context, projectID uint64, role sysTypes.ProjectMemberRole, m sysTypes.ProjectRoleMatrix) (*sysTypes.ProjectRole, error)
	resetRole  func(ctx context.Context, projectID uint64, role sysTypes.ProjectMemberRole) (*sysTypes.ProjectRole, error)
	findUser   func(ctx context.Context, ref string) (*sysTypes.User, error)
}{
	add: func(ctx context.Context, m *sysTypes.ProjectMember) (*sysTypes.ProjectMember, error) {
		return sysService.DefaultProject.AddMember(ctx, m)
	},
	remove: func(ctx context.Context, projectID, userID uint64, role sysTypes.ProjectMemberRole) error {
		return sysService.DefaultProject.RemoveMember(ctx, projectID, userID, role)
	},
	updateRole: func(ctx context.Context, projectID uint64, role sysTypes.ProjectMemberRole, m sysTypes.ProjectRoleMatrix) (*sysTypes.ProjectRole, error) {
		return sysService.DefaultProject.UpdateRole(ctx, projectID, role, m)
	},
	resetRole: func(ctx context.Context, projectID uint64, role sysTypes.ProjectMemberRole) (*sysTypes.ProjectRole, error) {
		return sysService.DefaultProject.ResetRole(ctx, projectID, role)
	},
	findUser: func(ctx context.Context, ref string) (*sysTypes.User, error) {
		return sysService.DefaultUser.FindByAny(ctx, ref)
	},
}

type projectMemberItem struct {
	UserID string   `json:"userID"`
	Name   string   `json:"name,omitempty"`
	Handle string   `json:"handle,omitempty"`
	Email  string   `json:"email,omitempty"`
	Roles  []string `json:"roles"`
}

func (h *projectHandler) memberLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	f := sysTypes.ProjectMemberFilter{
		ProjectID: projectID,
		Role:      sysTypes.ProjectMemberRole(strings.TrimSpace(toolkit.Str(args, "role"))),
	}
	if f.Role != "" && (!f.Role.Valid() || f.Role.Implicit()) {
		return nil, fmt.Errorf("unknown role %q; use one of %s", f.Role, strings.Join(assignableRoleNames(), ", "))
	}
	if f.Paging, err = paging(args); err != nil {
		return nil, err
	}

	set, out, err := searchProjectMembers(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("project member list", err)
	}

	// One row per role in the store; one item per person here.
	var (
		members = make([]projectMemberItem, 0, len(set))
		byUser  = make(map[string]int, len(set))
		ids     = make([]string, 0, len(set))
	)
	for _, m := range set {
		id := idStr(m.UserID)
		i, ok := byUser[id]
		if !ok {
			i = len(members)
			byUser[id] = i
			members = append(members, projectMemberItem{UserID: id, Roles: []string{}})
			ids = append(ids, id)
		}
		members[i].Roles = append(members[i].Roles, string(m.Role))
	}
	for i := range members {
		sortRoles(members[i].Roles)
	}

	res := map[string]any{
		"projectID":      idStr(projectID),
		"members":        members,
		"nextPageCursor": out.NextPage,
	}

	// A member list without names is still the answer to "who may own this";
	// a user search the caller may not run degrades it rather than failing it.
	if note := nameUsers(ctx, ids, func(u *sysTypes.User) {
		m := &members[byUser[idStr(u.ID)]]
		m.Name, m.Handle, m.Email = u.Name, u.Handle, u.Email
	}); note != "" {
		res["note"] = note
	}

	return toolkit.JSONResult(res)
}

func (h *projectHandler) memberAdd(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	role, err := memberRoleArg(args, true)
	if err != nil {
		return nil, err
	}

	u, err := memberUserArg(ctx, args)
	if err != nil {
		return nil, err
	}

	if _, err = projectMembers.add(ctx, &sysTypes.ProjectMember{ProjectID: projectID, UserID: u.ID, Role: role}); err != nil {
		return nil, toolkit.Errf("project member add", err)
	}

	return memberResult(ctx, projectID, u)
}

func (h *projectHandler) memberRemove(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	role, err := memberRoleArg(args, false)
	if err != nil {
		return nil, err
	}

	u, err := memberUserArg(ctx, args)
	if err != nil {
		return nil, err
	}

	if err = projectMembers.remove(ctx, projectID, u.ID, role); err != nil {
		return nil, toolkit.Errf("project member remove", err)
	}

	return memberResult(ctx, projectID, u)
}

type (
	projectRoleHolder struct {
		UserID string `json:"userID"`
		Name   string `json:"name,omitempty"`
		Handle string `json:"handle,omitempty"`
		Email  string `json:"email,omitempty"`
	}

	projectRoleItem struct {
		*sysTypes.ProjectRole
		Holders []*projectRoleHolder `json:"holders"`
	}
)

func (h *projectHandler) memberRoleLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	_, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	set, err := listProjectRoles(ctx, projectID)
	if err != nil {
		return nil, toolkit.Errf("project role list", err)
	}

	var (
		roles   = make([]projectRoleItem, 0, len(set))
		holders = make(map[string][]*projectRoleHolder)
		ids     = make([]string, 0)
	)
	for _, r := range set {
		item := projectRoleItem{ProjectRole: r, Holders: make([]*projectRoleHolder, 0, len(r.UserIDs))}
		for _, id := range r.UserIDs {
			hh := &projectRoleHolder{UserID: id}
			item.Holders = append(item.Holders, hh)
			if _, seen := holders[id]; !seen {
				ids = append(ids, id)
			}
			holders[id] = append(holders[id], hh)
		}
		roles = append(roles, item)
	}

	res := map[string]any{
		"projectID": idStr(projectID),
		"roles":     roles,
	}

	if note := nameUsers(ctx, ids, func(u *sysTypes.User) {
		for _, hh := range holders[idStr(u.ID)] {
			hh.Name, hh.Handle, hh.Email = u.Name, u.Handle, u.Email
		}
	}); note != "" {
		res["note"] = note
	}

	return toolkit.JSONResult(res)
}

func (h *projectHandler) memberRoleUpdate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	role, err := memberRoleArg(args, true)
	if err != nil {
		return nil, err
	}

	var matrix sysTypes.ProjectRoleMatrix
	present, err := decodeJSONArg(args, "capabilities", `a JSON object of area to capabilities, e.g. {"build":["read","edit"]}`, &matrix)
	if err != nil {
		return nil, err
	}
	if !present {
		return nil, toolkit.Requiredf("capabilities is required: the whole matrix, as system_project_member_role_lookup returns it")
	}
	if _, err = matrix.Normalize(); err != nil {
		return nil, toolkit.WithCode(fmt.Errorf(
			"capabilities: %w; an area is a stage (%s) or a section of one such as \"build.dataLayer\", and a capability is read, edit, request or grant",
			err, strings.Join(sysTypes.ProjectStages, ", "),
		), toolkit.CodeInvalidArgument, "")
	}

	r, err := projectMembers.updateRole(ctx, projectID, role, matrix)
	if err != nil {
		return nil, toolkit.Errf("project role update", err)
	}
	return toolkit.JSONResult(map[string]any{"projectID": idStr(projectID), "role": r})
}

func (h *projectHandler) memberRoleReset(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	role, err := memberRoleArg(args, true)
	if err != nil {
		return nil, err
	}

	r, err := projectMembers.resetRole(ctx, projectID, role)
	if err != nil {
		return nil, toolkit.Errf("project role reset", err)
	}
	return toolkit.JSONResult(map[string]any{"projectID": idStr(projectID), "role": r})
}

// memberRoleArg reads 'role' as an assignable project role; an absent role is
// refused when required and empty otherwise.
func memberRoleArg(args map[string]any, required bool) (sysTypes.ProjectMemberRole, error) {
	r := sysTypes.ProjectMemberRole(strings.TrimSpace(toolkit.Str(args, "role")))
	switch {
	case r == "" && !required:
		return "", nil
	case r == "":
		return "", toolkit.Requiredf("role is required: one of %s", strings.Join(assignableRoleNames(), ", "))
	case !r.Valid() || r.Implicit():
		return "", toolkit.WithCode(fmt.Errorf("role %q cannot be assigned; use one of %s", r, strings.Join(assignableRoleNames(), ", ")), toolkit.CodeInvalidArgument, "")
	}
	return r, nil
}

// memberUserArg resolves the 'user' reference: an ID, a handle or an email.
func memberUserArg(ctx context.Context, args map[string]any) (*sysTypes.User, error) {
	ref, err := toolkit.ReqRef(args, "user")
	if err != nil {
		return nil, err
	}
	u, err := projectMembers.findUser(ctx, strings.TrimSpace(ref))
	if err != nil {
		return nil, toolkit.Errf("user lookup", err)
	}
	return u, nil
}

// memberResult is the person and every role they now hold on the project.
func memberResult(ctx context.Context, projectID uint64, u *sysTypes.User) (*mcp.CallToolResult, error) {
	set, _, err := searchProjectMembers(ctx, sysTypes.ProjectMemberFilter{ProjectID: projectID, UserID: u.ID})
	if err != nil {
		return nil, toolkit.Errf("project member list", err)
	}

	item := projectMemberItem{UserID: idStr(u.ID), Name: u.Name, Handle: u.Handle, Email: u.Email, Roles: []string{}}
	for _, m := range set {
		if !slices.Contains(item.Roles, string(m.Role)) {
			item.Roles = append(item.Roles, string(m.Role))
		}
	}
	sortRoles(item.Roles)

	return toolkit.JSONResult(map[string]any{"projectID": idStr(projectID), "member": item})
}

// nameUsers looks the users up and hands each one found to set; the returned
// note says why names are missing when the lookup failed.
func nameUsers(ctx context.Context, ids []string, set func(*sysTypes.User)) string {
	if len(ids) == 0 {
		return ""
	}

	uu, err := findUsers(ctx, ids)
	for _, u := range uu {
		set(u)
	}

	if err != nil {
		return "names could not be resolved: " + err.Error()
	}
	return ""
}

// sortRoles puts role names in the project's role order.
func sortRoles(rr []string) {
	rank := make(map[string]int, len(sysTypes.ProjectMemberRoles))
	for i, r := range sysTypes.ProjectMemberRoles {
		rank[string(r)] = i
	}
	slices.SortStableFunc(rr, func(x, y string) int { return rank[x] - rank[y] })
}

// assignableRoleNames lists the roles a membership row can carry.
func assignableRoleNames() []string {
	out := make([]string, 0, len(sysTypes.ProjectMemberRoles))
	for _, r := range sysTypes.ProjectMemberRoles {
		if !r.Implicit() {
			out = append(out, string(r))
		}
	}
	return out
}
