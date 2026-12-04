package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// Connectors: the third-party services @Human can talk to (Google Sheets,
// Gmail), each a definition from the app store or one written on the
// instance. A connector is installed once; the connections people make of it
// are the system_configured_connection_* tools.
//
// This file holds declarations only. Implementations are in
// connection_handler.go, in the same order.

const (
	connectorDoc = "A connector is the definition of one third-party service (Google Sheets, Gmail): how it signs in, " +
		"the operations automations can call and the events they can start on. A connection is one configured use " +
		"of a connector, with its own sign-in (system_configured_connection_create)."

	connectorRefDoc = "The connector: its connectionID as a string (from system_connection_lookup), or its handle, e.g. \"google-sheets-v4\"."

	connectorGuideDoc = "'guide' is how this connector is brought to work, read off its definition: 'signIn' (each " +
		"sign-in method, and whether it is a browser sign-in or secret values a person enters), 'settings' (the " +
		"values a create takes in 'params'), 'steps' (each operation as an automation step, with its ref and " +
		"arguments), 'triggers' (the events an automation can start on), 'providerSetup' (what a person does at the " +
		"provider first, in the app store's words) and 'howTo', the order to do it in. Follow howTo."
)

func (h *connectionHandler) register() {
	h.reg.RegisterTool(
		mcp.NewTool("system_connection_lookup",
			mcp.WithDescription(
				"Look up connectors: the third-party services this instance can connect to, installed or offered by the app store. "+
					connectorDoc+" Provide 'connection' to fetch one with its guide; omit it to list them as "+
					"{connectionID, handle, name, description, installed, source, configured, signIn, updateAvailable, updateChanges}; "+
					"updateChanges lists what the newer definition adds, changes or removes ({change, part, names}). "+
					"An app-store connector nobody installed yet is listed with installed false and is installed with "+
					"system_connection_install. "+connectorGuideDoc,
			),
			mcp.WithString("connection", mcp.Description(connectorRefDoc+" Omit to list instead.")),
			mcp.WithString("query", mcp.Description("List filter: matches the name or handle.")),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup connector",
		h.lookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_connection_install",
			mcp.WithDescription(
				"Install an app-store connector on this instance, so connections can be made of it. "+
					"Takes a connector system_connection_lookup lists with installed false; one already installed is "+
					"returned as it is. Installing stores the definition only: nothing is sent to the provider and no "+
					"sign-in is made. Returns the connector with its guide; next is system_configured_connection_create. "+
					"Uninstalling is done in Administration › Connections.",
			),
			mcp.WithString("connection", mcp.Required(), mcp.Description(connectorRefDoc)),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Install connector",
		h.install,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_connection_resync",
			mcp.WithDescription(
				"Bring an installed app-store connector up to date with the app store's definition. "+
					"Use it when system_connection_lookup shows updateAvailable: the connector's operations, events, "+
					"sign-in options and setup steps are replaced by the app store's, and its steps in the construct "+
					"library follow. Connections made of it keep their settings and sign-in. A connector written on "+
					"the instance has nothing to resync and is refused.",
			),
			mcp.WithString("connection", mcp.Required(), mcp.Description(connectorRefDoc)),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Resync connector",
		h.resync,
	)
}
