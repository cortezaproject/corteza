package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// Project member tools: the people accountable for a project and the six
// project roles they hold, with each role's capability matrix. Members and
// matrices belong to the chain root, so every version shares them and any
// version's ID reaches them; no write here needs a draft.
//
// This file holds declarations only. Implementations are in
// project_member_handler.go, in the same order.

const (
	memberProjectIDDoc = "Project ID as a string: any version of the project. Members and role matrices are shared by every version."

	memberRoleDoc = "Project role: project-owner, builder, governance-owner, executive-authority or " +
		"data-protection-officer. organisation-owner is implicit (the organisation's super-admins) and cannot be assigned."

	memberUserDoc = "The person: a user ID as a string, a handle, or an email address. system_project_user_lookup finds one."
)

func (h *projectHandler) registerMembers() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_member_lookup",
			mcp.WithDescription(
				"List the members of a project — the people an owner can be picked from. Each item is a user ID, "+
					"name, email and the roles the person holds on the project (one person can hold several). "+
					"Membership is shared by every revision of a project, so any revision's ID gives the same list. "+
					"Call this before setting 'ownerID' on a policy or a sensitive-data entry, and use a member's "+
					"userID; add someone with system_project_member_add. Members are the people who build and "+
					"govern the project, not the end-users of the application it builds — those are "+
					"system_project_end_user_lookup. Pages are cut per role, so a person can appear on two pages "+
					"with part of their roles on each: merge by userID.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description("Project ID as a string: any revision of the project.")),
			mcp.WithString("role", mcp.Description("Filter: project-owner, builder, governance-owner, executive-authority or data-protection-officer.")),
			mcp.WithString("limit", mcp.Description("Maximum role assignments, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup project member",
		h.memberLookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_user_lookup",
			mcp.WithDescription(
				"Find people on the instance to add to a project: as a member (system_project_member_add) or as an "+
					"end-user who already has an account (system_project_end_user_update). Pass 'user' — an ID as a "+
					"string, a handle or an email — to fetch one person, or 'query' to search names, handles and "+
					"emails. Each item is the userID, name, handle and email, and what the person already is in this "+
					"project: their member roles and the version's end-user roles they hold. Only people you may see "+
					"are listed, and a search leaves suspended and deleted ones out. Read-only; it never creates an account — "+
					"system_project_end_user_create does, for someone with none.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description("Project ID as a string: the version whose end-user roles are reported. Any version works.")),
			mcp.WithString("user", mcp.Description("One person: a user ID as a string, a handle or an email address. Omit to search instead.")),
			mcp.WithString("query", mcp.Description("Case-insensitive part of a name, handle or email. Ignored when 'user' is given.")),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup users for a project",
		h.userLookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_member_add",
			mcp.WithDescription(
				"Give a person a role on a project, making them a member: the console's Setup › Members. One call "+
					"adds one role; call again for a second role, and adding a role the person already holds changes "+
					"nothing. What the role lets them do is its capability matrix (system_project_member_role_lookup) — "+
					"executive-authority and governance-owner can grant approval, so confirm with the human who gets "+
					"those before adding them. Shared by every version, so it works on a published project too. "+
					"A member is someone who builds or governs the project; an end-user of the application it builds "+
					"is added with system_project_end_user_create instead. Find the person with system_project_user_lookup; "+
					"reversible with system_project_member_remove.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(memberProjectIDDoc)),
			mcp.WithString("user", mcp.Required(), mcp.Description(memberUserDoc)),
			mcp.WithString("role", mcp.Required(), mcp.Enum(assignableRoleNames()...), mcp.Description(memberRoleDoc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Add project member",
		h.memberAdd,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_member_remove",
			mcp.WithDescription(
				"Take a role on a project away from a member, or every role they hold when 'role' is omitted, "+
					"which removes them from the project. Shared by every version, so it works on a published project "+
					"too. Records they own (policies, register entries) keep them as owner; reassign those first if "+
					"the person is leaving. The user account itself is never touched. Reversible with "+
					"system_project_member_add; system_project_member_lookup lists who holds what.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(memberProjectIDDoc)),
			mcp.WithString("user", mcp.Required(), mcp.Description(memberUserDoc)),
			mcp.WithString("role", mcp.Enum(assignableRoleNames()...), mcp.Description("The one role to take away. Omit to take every role, which removes the person from the project.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Remove project member",
		h.memberRemove,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_member_role_lookup",
			mcp.WithDescription(
				"List a project's six roles with what each may do and who holds it. Each role carries "+
					"'capabilities' (in effect on this project), 'defaults', 'customised' and 'holders'. Capabilities "+
					"are read, edit, request and grant per area: a stage (setup, context, build, govern, manage, comply) "+
					"or a section of one ('build.dataLayer'), which otherwise inherits its stage. organisation-owner is "+
					"implicit — its holders are the organisation's super-admins — and has every capability. A person's "+
					"capabilities are the union of their roles'. Roles are shared by every revision of a project; "+
					"change a matrix with system_project_member_role_update and restore it with "+
					"system_project_member_role_reset.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description("Project ID as a string: any revision of the project.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup project member role",
		h.memberRoleLookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_member_role_update",
			mcp.WithDescription(
				"Replace the capability matrix of one project role: what everyone holding it may read, edit, "+
					"request and grant in each stage. This is a privilege change for every holder, and 'grant' is the "+
					"power to approve a version for publishing — never change a matrix the human has not confirmed "+
					"cell by cell. Read the current matrix with system_project_member_role_lookup and send an edited "+
					"copy: the matrix sent replaces the role's whole matrix, so a stage left out carries no capability. "+
					"A matrix equal to the default clears the customisation. Shared by every version. "+
					"system_project_member_role_reset restores the default.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(memberProjectIDDoc)),
			mcp.WithString("role", mcp.Required(), mcp.Enum(assignableRoleNames()...), mcp.Description(memberRoleDoc)),
			mcp.WithString("capabilities", mcp.Required(), mcp.Description(
				`JSON object: area → capabilities. {"setup":["read"],"context":["read","edit","request"],"build":["read","edit","request"],"build.dataLayer":["read"],"govern":["read"],"manage":["read"],"comply":["read"]}. `+
					`An area is a stage (setup, context, build, govern, manage, comply) or a section of one ("build.dataLayer"), which otherwise inherits its stage. `+
					`Sections: `+stageSectionsDoc()+`. `+
					`Capabilities: read, edit, request (ask for approval), grant (approve).`)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Update project member role",
		h.memberRoleUpdate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_member_role_reset",
			mcp.WithDescription(
				"Restore one project role's capability matrix to the product default, dropping the project's "+
					"customisation of it. It can widen as well as narrow what holders may do — the default of "+
					"executive-authority and governance-owner includes 'grant', the power to approve a version — so "+
					"confirm with the human first. system_project_member_role_lookup shows the 'defaults' it restores. "+
					"Shared by every version; a role that is not customised is returned unchanged.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(memberProjectIDDoc)),
			mcp.WithString("role", mcp.Required(), mcp.Enum(assignableRoleNames()...), mcp.Description(memberRoleDoc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Reset project member role",
		h.memberRoleReset,
	)
}
