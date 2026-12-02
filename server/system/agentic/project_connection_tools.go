package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// A project's connectors: the third-party services the project may use
// (Setup › Connections). The project's own connections of them are the
// system_project_configured_connection_* tools (Build › Connections).
//
// This file holds declarations only. Implementations are in
// project_connection_handler.go, in the same order.

const projectConnectorRefDoc = "The connector: its connectionID as a string (from system_project_connection_lookup), or its handle, e.g. \"google-sheets-v4\"."

func (h *projectHandler) registerConnections() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_connection_lookup",
			mcp.WithDescription(
				"Look up the connectors a project may use (Setup › Connections): the third-party services, installed or offered by the app store, each marked permitted or not. "+
					connectorDoc+" Provide 'connection' to fetch one with its guide; omit it to list them as "+
					"{connectionID, handle, name, description, permitted, installed, configured, signIn}. A project makes "+
					"connections only of a connector it permits (system_project_connection_permit); 'configured' counts "+
					"the project's own connections of it. "+connectorGuideDoc,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("connection", mcp.Description(projectConnectorRefDoc+" Omit to list instead.")),
			mcp.WithString("query", mcp.Description("List filter: matches the name or handle.")),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup project connector",
		h.connectionLookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_connection_permit",
			mcp.WithDescription(
				"Permit a draft project to use a connector (Setup › Connections), so the project can make connections of it. "+
					"An app-store connector nobody installed yet is installed on the instance by this, for a person who may "+
					"create connectors, and refused for anyone else. Permitting sends "+
					"nothing to the provider and makes no sign-in. Which third-party services a project reaches is a "+
					"governance decision: permit only what the person asked for. Returns the connector with its guide; "+
					"next is system_project_configured_connection_create."+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("connection", mcp.Required(), mcp.Description(projectConnectorRefDoc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Permit project connector",
		h.connectionPermit,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_connection_unpermit",
			mcp.WithDescription(
				"Withdraw a draft project's permit to use a connector (Setup › Connections). "+
					"Refused while the project still has connections of it: delete those first "+
					"(system_project_configured_connection_delete). The connector stays installed on the instance, and "+
					"the permit can be given again with system_project_connection_permit."+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("connection", mcp.Required(), mcp.Description(projectConnectorRefDoc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Withdraw project connector",
		h.connectionUnpermit,
	)
}
