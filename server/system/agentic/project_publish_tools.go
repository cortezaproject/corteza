package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// This file holds declarations only. Implementations are in
// project_publish_handler.go, in the same order.

func (h *projectHandler) registerPublish() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_publish",
			mcp.WithDescription(
				"Publish a project's draft version: it becomes the live one and the version it follows is "+
					"retired. Records move over to it as the server's deployment plan maps them. Publishing needs "+
					"the right to publish the project and EVERY approval gate on the draft signed; people sign gates "+
					"in the console, so a refusal names the gates still open and who signs them, and the only next "+
					"step is to ask those people. A promoted draft arrives with its gates unsigned. "+
					"system_project_gate_lookup shows where each gate stands. Confirm with the person first: a "+
					"published version is what everyone using the application sees.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description("ID of the draft version to publish, as a string.")),
			mcp.WithBoolean("confirm", mcp.Required(), mcp.Description("true, once the person said to publish.")),
			hmcp.InGroup(hmcp.GroupProject, hmcp.GroupSitePromotion),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Publish project",
		h.publish,
	)
}
