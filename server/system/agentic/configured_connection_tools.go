package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// Configured connections: one configured use of a connector, with its own
// settings and sign-in. Made as a draft, completed by a person on its screen,
// then checked and enabled; an active one is what automation steps and
// triggers name as configurationID.
//
// This file holds declarations only. Implementations are in
// configured_connection_handler.go, in the same order.

const (
	configuredConnectionDoc = "A connection is one configured use of a connector (system_connection_lookup): its " +
		"settings and its sign-in. It starts as a draft, a person completes its sign-in on its screen, and once " +
		"enabled it is active: its operations are steps in the construct library and automations name it as " +
		"configurationID."

	configuredConnectionRefDoc = "The connection: its configuredConnectionID as a string, from system_configured_connection_lookup."

	// credentialRule is why no connection tool takes a secret.
	credentialRule = "Credentials never pass through a tool: a secret value (an API key, a service account key, a " +
		"password) and a browser sign-in are entered by a person at the 'url' the result carries. Naming a secret " +
		"in 'params' is refused."

	configuredConnectionStateDoc = "'state' says where it stands: incomplete (something in 'missing' is still to be " +
		"done: a secret or the sign-in by a person at 'url', a setting with system_configured_connection_update; " +
		"'next' says which), ready (complete: check it, then enable it) or active."

	configuredConnectionParamsDoc = "The connection's settings as a JSON object of name to value, e.g. " +
		"{\"subdomain\": \"acme\"}: the names in the connector's guide.settings. Secrets are not settings and are refused."
)

func (h *configuredConnectionHandler) register() {
	h.reg.RegisterTool(
		mcp.NewTool("system_configured_connection_lookup",
			mcp.WithDescription(
				"Look up connections: the configured uses of connectors, with where each stands. "+configuredConnectionDoc+" "+
					"Provide 'configuredConnection' to fetch one in full (its settings, which secrets are set, what is "+
					"missing, its url); omit it to list them as {configuredConnectionID, name, connectionID, connector, "+
					"status, state, missing}. "+configuredConnectionStateDoc+" Secret values are never returned, only "+
					"the names of those that are set. An active connection also lists 'webhooks': where the provider "+
					"delivers each pushed event, an address a person registers at the provider. A project's connections "+
					"are reached through the system_project_configured_connection_* tools only.",
			),
			mcp.WithString("configuredConnection", mcp.Description(configuredConnectionRefDoc+" Omit to list instead.")),
			mcp.WithString("connection", mcp.Description("List filter: only connections of this connector. "+connectorRefDoc)),
			mcp.WithString("status", mcp.Description("List filter: draft or active.")),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup connection",
		h.lookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_configured_connection_create",
			mcp.WithDescription(
				"Create a connection of an installed connector, as a draft. "+configuredConnectionDoc+" "+
					"Read the connector's guide first (system_connection_lookup with 'connection'): it names the "+
					"sign-in methods, the settings 'params' takes and what a person must do at the provider. "+
					credentialRule+" The result carries 'state', 'missing', the 'url' of the connection's screen and "+
					"'next': give the person the url, and when they say the sign-in is done call "+
					"system_configured_connection_check, then system_configured_connection_enable.",
			),
			mcp.WithString("connection", mcp.Required(), mcp.Description(connectorRefDoc)),
			mcp.WithString("name", mcp.Required(), mcp.Description("What the connection is called, e.g. \"Sales team's Google Sheets\". Automations pick it by this name.")),
			mcp.WithString("authMethod", mcp.Description("The sign-in method, one of the connector's guide.signIn methods, e.g. \"oauth2_authorization_code\". Required when the connector offers more than one; ask the person which.")),
			mcp.WithString("params", mcp.Description(configuredConnectionParamsDoc)),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskWrite),
			hmcp.NeedsFullDocs(),
		),
		"Create connection",
		h.create,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_configured_connection_update",
			mcp.WithDescription(
				"Change a draft connection: its name, its sign-in method or its settings. "+
					"Only a draft can be changed; an active connection is refused, and is replaced by deleting it and "+
					"creating a new one. Omitted arguments are left as they are; 'params' merges by name, and a name "+
					"given an empty value is cleared. Secrets and the sign-in it already holds are kept. "+credentialRule,
			),
			mcp.WithString("configuredConnection", mcp.Required(), mcp.Description(configuredConnectionRefDoc)),
			mcp.WithString("name", mcp.Description("What the connection is called.")),
			mcp.WithString("authMethod", mcp.Description("The sign-in method, one of the connector's guide.signIn methods.")),
			mcp.WithString("params", mcp.Description(configuredConnectionParamsDoc+" Only the names given change.")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Update connection",
		h.update,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_configured_connection_delete",
			mcp.WithDescription(
				"Delete a connection, permanently. "+
					"There is no undelete: its settings and secrets are gone, and every automation step or trigger "+
					"naming it as configurationID stops working. Check what uses it first, and delete only what the "+
					"person asked to remove. The connector stays installed.",
			),
			mcp.WithString("configuredConnection", mcp.Required(), mcp.Description(configuredConnectionRefDoc)),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Delete connection",
		h.delete,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_configured_connection_check",
			mcp.WithDescription(
				"Test whether a connection reaches its provider and signs in, without changing it. "+
					"Makes the provider calls the Check button makes: 'connectivity' (the service answers), 'auth' "+
					"(the sign-in is accepted) and 'probe' where the connector defines one. 'ok' is true when all "+
					"pass; a failure's message names the cause, e.g. a secret that was never entered or a sign-in "+
					"that was never made. Works on a draft and on an active connection. When ok, enable a draft with "+
					"system_configured_connection_enable.",
			),
			mcp.WithString("configuredConnection", mcp.Required(), mcp.Description(configuredConnectionRefDoc)),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Check connection",
		h.check,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_configured_connection_enable",
			mcp.WithDescription(
				"Enable a draft connection, making it active. "+
					"From then on its connector's operations are steps in the construct library "+
					"(automation_taq_construct_lookup, refs starting conn_) and its events are triggers, and "+
					"automations can name it as configurationID. Check it first (system_configured_connection_check): "+
					"enabling does not test the sign-in. A connection that still lacks a secret, the sign-in or a required "+
					"setting is refused. An active connection cannot be changed or made a draft again, only deleted.",
			),
			mcp.WithString("configuredConnection", mcp.Required(), mcp.Description(configuredConnectionRefDoc)),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Enable connection",
		h.enable,
	)
}
