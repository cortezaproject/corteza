package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// Project end-users: the people who use the application a project builds.
// An end-user is a platform user holding at least one of a version's end-user
// roles (system_project_role_*); what those roles may do is set with
// system_project_permission_*. Who holds an end-user role is shared by every
// version, so these tools work on any version, published ones included, as
// does the project's privacy notice (system_project_end_user_notice_*) and the
// versions of it each person accepted.
//
// This file holds declarations only. Implementations are in
// project_end_user_handler.go, in the same order.

const (
	endUserProjectIDDoc = "Project ID as a string: the version whose end-user roles are meant. Any version works, published ones included; who holds a role is shared by every version."

	endUserRolesDoc = `JSON array of the version's end-user roles, each an ID (as a string), a handle or a name: ["Agent","Supervisor"]. ` +
		`system_project_role_lookup lists them; a role of another project, or a global one, is refused.`

	endUserUserDoc = "The end-user: a user ID as a string, a handle, or an email address."
)

func (h *projectHandler) registerEndUsers() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_end_user_lookup",
			mcp.WithDescription(
				"List the end-users of a project version: everyone holding at least one of its end-user roles, with "+
					"the roles each holds and the latest version of the project's privacy notice they accepted: "+
					"privacyNotice.acceptedCurrent says whether it is the current version (currentPrivacyNoticeVersion, "+
					"0 when none is published), method is self (accepted in the app) or recorded (by an admin on their "+
					"behalf), and version 0 is an acceptance recorded before the notice had versions. The console's "+
					"Build › Users. End-users use the application; the people who build and "+
					"govern the project are its members (system_project_member_lookup). Also returns the version's "+
					"end-user roles, so an empty list still says which roles there are to give. The list is cut at "+
					"'limit' with 'truncated' set; narrow with 'user'. Membership through a user group is not listed.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(endUserProjectIDDoc)),
			mcp.WithString("user", mcp.Description("Fetch one person: a user ID as a string, a handle or an email. Omit to list everyone.")),
			mcp.WithString("limit", mcp.Description("Maximum end-users, default 50, capped at 200.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup project end-user",
		h.endUserLookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_end_user_create",
			mcp.WithDescription(
				"Create a new platform user and make them an end-user of a project: a name, an email and at least "+
					"one of the version's end-user roles, optionally recording on their behalf that they accepted the "+
					"current privacy notice version. "+
					"The user goes into the default group for new sign-ups and can sign in once they set a password "+
					"through the usual reset; creating them takes the permission to create users. For a person who "+
					"already has an account, use system_project_end_user_update with their user and the roles "+
					"instead — this refuses an email that is taken. The roles' permissions decide what they can do "+
					"(system_project_permission_lookup). Works on any version.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(endUserProjectIDDoc)),
			mcp.WithString("name", mcp.Required(), mcp.Description("Full name of the person.")),
			mcp.WithString("email", mcp.Required(), mcp.Description("Email address; it is also how they sign in.")),
			mcp.WithString("roles", mcp.Required(), mcp.Description(endUserRolesDoc)),
			mcp.WithBoolean("privacyNoticeAccepted", mcp.Description("Record on the person's behalf that they accepted the current privacy notice version, for an acceptance given outside the app. Set only when the human says they did; ignored while no notice is published. End-users otherwise accept it themselves when they open the app.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Create project end-user",
		h.endUserCreate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_end_user_update",
			mcp.WithDescription(
				"Set which of a version's end-user roles a person holds, or record on their behalf that they accepted "+
					"the current privacy notice version. "+
					"'roles' is the whole set: roles left out are taken away, so read the person with "+
					"system_project_end_user_lookup first. Giving roles to someone who holds none makes an existing "+
					"platform user an end-user. Sending [] is refused — system_project_end_user_remove takes every role "+
					"away. Omit 'roles' to change only the privacy notice. Works on any version; the change reaches the "+
					"same roles in every version.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(endUserProjectIDDoc)),
			mcp.WithString("user", mcp.Required(), mcp.Description(endUserUserDoc)),
			mcp.WithString("roles", mcp.Description(endUserRolesDoc+" Omit to keep the roles as they are.")),
			mcp.WithBoolean("privacyNoticeAccepted", mcp.Description("true records on their behalf that they accepted the current privacy notice version, for an acceptance given outside the app (an existing one keeps its date and method); false withdraws their acceptance of the current version. Refused while no notice is published. Omit to leave it.")),
			mcp.WithString("privacyNoticeNote", mcp.Description("With privacyNoticeAccepted true: how the acceptance was given, for example \"signed paper copy\". Shown beside the acceptance.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Update project end-user",
		h.endUserUpdate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_end_user_remove",
			mcp.WithDescription(
				"Stop a person being an end-user of a project: take away every end-user role of the version they "+
					"hold, in every version. The platform user is never deleted and keeps any other access, and the "+
					"privacy notice acceptances stay. Reversible with system_project_end_user_update and the roles. "+
					"Works on any version.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(endUserProjectIDDoc)),
			mcp.WithString("user", mcp.Required(), mcp.Description(endUserUserDoc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Remove project end-user",
		h.endUserRemove,
	)
}
