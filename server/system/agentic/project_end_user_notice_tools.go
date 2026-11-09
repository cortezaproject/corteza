package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// The project's privacy notice: the text its end-users accept before they use
// the application, kept as numbered versions on the whole project. Not the
// privacy work items (system_project_privacy_*).
//
// This file holds declarations only. Implementations are in
// project_end_user_notice_handler.go, in the same order.

const noticeProjectIDDoc = "Project ID as a string. Any version works, published ones included; the notice is shared by every version."

func (h *projectHandler) registerEndUserNotice() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_end_user_notice_lookup",
			mcp.WithDescription(
				"Read a project's privacy notice: the text its end-users accept before they use the application. "+
					"Returns the current version (the latest published, which end-users are asked to accept), the "+
					"draft of the next one if there is one, and the history of versions with when and by whom each "+
					"was published. Version text is returned for the current version and the draft; pass 'version' "+
					"to read an older one. Not the privacy work items (system_project_privacy_*). Who accepted which "+
					"version is on system_project_end_user_lookup. The console's Policies and Risk › Privacy Notice, also shown in Govern.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(noticeProjectIDDoc)),
			mcp.WithString("version", mcp.Description("A version number (\"2\") to read that version's text as well.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup project privacy notice",
		h.endUserNoticeLookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_end_user_notice_update",
			mcp.WithDescription(
				"Write the draft of a project's next privacy notice version: its title and Markdown body "+
					"(headings, lists, links; end-users see it rendered). The first call after a publish starts a new numbered draft; "+
					"later calls overwrite that draft. End-users see nothing until the draft is published with "+
					"system_project_end_user_notice_publish. Read the current text with "+
					"system_project_end_user_notice_lookup first when revising it. Works on any version.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(noticeProjectIDDoc)),
			mcp.WithString("title", mcp.Required(), mcp.Description("Title of the notice, for example \"Privacy notice\".")),
			mcp.WithString("body", mcp.Required(), mcp.Description("The whole text of the notice, in Markdown; it replaces the draft's text.")),
			mcp.WithString("checklist", mcp.Description("JSON array of the GDPR Art. 13/14 contents the text covers, replacing the ticked set, e.g. [\"controller\",\"purposes\"]. "+
				"Keys: controller, dpo, purposes, legitimate_interests, recipients, transfers, retention, rights, withdraw_consent, complaint, requirement, automated_decisions. "+
				"A reminder for the author, not checked at publish. Omit to keep the draft's ticks; a new draft starts with the previous version's.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Update project privacy notice draft",
		h.endUserNoticeUpdate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_end_user_notice_publish",
			mcp.WithDescription(
				"Publish the draft privacy notice version, making it the current one. Every end-user who has not "+
					"acknowledged this version is asked to read and acknowledge it the next time they open the application, "+
					"and cannot use it until they do — so publish only when the human says the text is final. "+
					"Refused when there is no draft or the draft has no text. Works on any version.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(noticeProjectIDDoc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Publish project privacy notice",
		h.endUserNoticePublish,
	)
}
