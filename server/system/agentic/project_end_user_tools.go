package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// Project end-users: the people who use the application a project builds.
// An end-user is a platform user added to the project, holding one of a
// version's end-user roles (system_project_role_*), or in one of the
// project's user groups (system_user_group_*). Roles reach end-users through
// those groups; what the roles may do is set with system_project_permission_*.
// Who is an end-user is shared by every version, so these tools work on any
// version, published ones included, as does the project's privacy notice
// (system_project_end_user_notice_*) and the versions of it each person
// accepted.
//
// This file holds declarations only. Implementations are in
// project_end_user_handler.go, in the same order.

const (
	endUserProjectIDDoc = "Project ID as a string: the version whose end-user roles are meant. Any version works, published ones included; who is an end-user is shared by every version."

	endUserUserDoc = "The end-user: a user ID as a string, a handle, or an email address."
)

func (h *projectHandler) registerEndUsers() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_end_user_lookup",
			mcp.WithDescription(
				"List the end-users of a project version: everyone added to the project, holding one of its "+
					"end-user roles, or in one of its user groups, with their group, the roles each holds (a role "+
					"with 'group' set comes from that user group, one without it is held directly) and the latest "+
					"version of the project's privacy notice they accepted: privacyNotice.acceptedCurrent says "+
					"whether it is the current version (currentPrivacyNoticeVersion, 0 when none is published), "+
					"method is self (accepted in the app) or recorded (by an admin on their behalf), and version 0 "+
					"is an acceptance recorded before the notice had versions. The console's Build › End-users. "+
					"End-users use the application; the people who build and govern the project are its members "+
					"(system_project_member_lookup). Also returns the version's end-user roles. The list is cut "+
					"at 'limit' with 'truncated' set; narrow with 'user'.",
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
				"Create a new platform user and add them to a project's end-users, with no access yet: a name and "+
					"an email, optionally recording on their behalf that they accepted the current privacy notice "+
					"version. They get roles by being put in one of the project's user groups "+
					"(system_user_group_member_add), whose roles they then hold. "+
					"The user goes into the default group for new sign-ups and can sign in once they set a password: "+
					"through the link emailed to them when the organisation's Invite email setting (Admin › "+
					"Security) is on, otherwise through the usual reset. Creating them takes the permission to "+
					"create users. For a person who "+
					"already has an account, use system_project_end_user_add instead — this refuses an email that "+
					"is taken. Works on any version.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(endUserProjectIDDoc)),
			mcp.WithString("name", mcp.Required(), mcp.Description("Full name of the person.")),
			mcp.WithString("email", mcp.Required(), mcp.Description("Email address; it is also how they sign in.")),
			mcp.WithBoolean("privacyNoticeAccepted", mcp.Description("Record on the person's behalf that they accepted the current privacy notice version, for an acceptance given outside the app. Set only when the human says they did; ignored while no notice is published. End-users otherwise accept it themselves when they open the app.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Create project end-user",
		h.endUserCreate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_end_user_add",
			mcp.WithDescription(
				"Add a person who already has a platform account to a project's end-users, with no access yet. "+
					"They get roles by being put in one of the project's user groups (system_user_group_member_add). "+
					"Adding someone already an end-user changes nothing. Works on any version.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(endUserProjectIDDoc)),
			mcp.WithString("user", mcp.Required(), mcp.Description(endUserUserDoc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Add project end-user",
		h.endUserAdd,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_end_user_update",
			mcp.WithDescription(
				"Record on a person's behalf that they accepted the current privacy notice version, or withdraw "+
					"that record. Roles are not set here: they reach end-users through the project's user groups "+
					"(system_user_group_member_add). Works on any version.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(endUserProjectIDDoc)),
			mcp.WithString("user", mcp.Required(), mcp.Description(endUserUserDoc)),
			mcp.WithBoolean("privacyNoticeAccepted", mcp.Required(), mcp.Description("true records on their behalf that they accepted the current privacy notice version, for an acceptance given outside the app (an existing one keeps its date and method); false withdraws their acceptance of the current version. Refused while no notice is published.")),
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
				"Stop a person being an end-user of a project: take them off its end-users, take away every "+
					"end-user role of the version they hold directly (in every version), and take them out of the "+
					"project's user group they are in, back to the default group. The platform user is never "+
					"deleted and keeps any other access, and the privacy notice acceptances stay. Reversible with "+
					"system_project_end_user_add. Works on any version.",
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
