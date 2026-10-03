package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// Linking a custom web app built outside a project into one, and taking it
// out again. The app itself is built with system_project_application_*,
// generated from the application tools in project_build.go.
//
// This file holds declarations only. Implementations are in
// project_application_handler.go, in the same order.

func (h *projectHandler) registerApplications() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_application_link",
			mcp.WithDescription(
				"Bring a custom web app that belongs to no project into a draft project version: the console's Build "+
					"› Custom web app › Link. Only a custom app (one with source, built outside any project with the "+
					"custom_app skill) can be linked, and only when its source declares no namespace or a "+
					"namespace of this project's chain — a declaration naming an earlier version is moved onto the "+
					"draft's namespace and modules by handle. Once linked it is copied into every later draft and "+
					"follows the project when it goes live, and system_project_application_* reach it. An app built "+
					"with system_project_application_create is already the project's. Find the app's ID in the console "+
					"(Admin › Applications) or with the application lookup of a configuring session. Refused unless "+
					"the project is a draft.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description("ID of the draft project version, as a string.")),
			mcp.WithString("application", mcp.Required(), mcp.Description("The custom app: its ID as a string, or its exact name.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Link project application",
		h.applicationLink,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_application_unlink",
			mcp.WithDescription(
				"Take a custom web app out of a draft project version, leaving it an app of no project: it stays "+
					"in the app selector and keeps its source, but is no longer copied into later drafts, and project "+
					"roles' permissions on it stop applying to it as a project resource. Linking it again with "+
					"system_project_application_link reverses it. To remove the app altogether use "+
					"system_project_application_delete. Refused unless the project is a draft.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description("ID of the draft project version, as a string.")),
			mcp.WithString("application", mcp.Required(), mcp.Description("The project's custom app: its ID as a string, or its exact name.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Unlink project application",
		h.applicationUnlink,
	)
}
