package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/system/agentic/iconargs"
	"github.com/crusttech/human/server/system/agentic/labelargs"
	"github.com/mark3labs/mcp-go/mcp"
)

// Project auth clients: the OAuth2 credentials the application a project
// builds is reached with, the console's Build › Auth clients. A client belongs
// to the project's chain and is shared by every version, so these tools work
// on any version. The line the global family draws holds here too: create
// shows the secret once and nothing reads it back, and update leaves the
// security settings alone.
//
// This file holds declarations only. Implementations are in
// project_auth_client_handler.go, in the same order.

const (
	authClientProjectIDDoc = "Project ID as a string: any version of the project. An auth client is shared by every version, published ones included."

	authClientRefDoc = "Auth client ID as a string, to prevent precision loss, or the client's handle. A client of another project, or one outside any project, is not found."

	authClientRolesDoc = `JSON array of the project's end-user roles, each an ID (as a string), a handle or a name: ["Agent"]. ` +
		"They are the roles of the live version, or of the draft before the first publish; system_project_role_lookup lists them, and a publish moves the client to the new live version's roles of the same handle. " +
		"A role of another project, or a global one, is refused."
)

func (h *projectHandler) registerAuthClients() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_auth_client_lookup",
			mcp.WithDescription(
				"Look up the OAuth2 auth clients of a project — the identities an external application, integration "+
					"or script uses to obtain a token for the application the project builds. The console's Build › "+
					"Auth clients. A client is shared by every version of the project, so any version lists the same "+
					"ones. Provide 'authClient' to fetch one, which returns its full configuration, security settings "+
					"included; omit it to list, which returns a compact form (ID, handle, name, enabled, isDefault, "+
					"validFrom, expiresAt, labels). "+
					"No response from this tool ever includes a client secret. A client's secret is shown once, by "+
					"system_project_auth_client_create, and there is no tool that reads it back or regenerates it — a "+
					"client whose secret has been lost is replaced rather than recovered, or its secret is read by a "+
					"person in the console. Deleted clients are not listed.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(authClientProjectIDDoc)),
			mcp.WithString("authClient", mcp.Description(authClientRefDoc+" Omit to list instead.")),
			mcp.WithString("handle", mcp.Description("List only the client whose handle is exactly this. Ignored when 'authClient' is given; unlike a lookup by handle, an unknown value returns an empty list rather than an error.")),
			mcp.WithString(labelargs.Arg, mcp.Description(labelargs.FilterDoc)),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup project auth client",
		h.authClientLookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_auth_client_create",
			mcp.WithDescription(
				"Create an OAuth2 auth client of a project — the identity an external application, integration or "+
					"script uses to obtain tokens for the application the project builds. The console's Build › Auth "+
					"clients. The client belongs to the project and is shared by every version of it; any version works. "+
					"THIS IS THE ONE PROJECT TOOL THAT HANDS BACK A CREDENTIAL. The server generates the client secret "+
					"during creation and this returns it, once. Nothing reads it back afterwards: there is no tool that "+
					"exposes or regenerates a secret, so a secret that is lost means creating a new client. Put it where "+
					"it is going before you go on, and do not repeat it anywhere it does not need to be. "+
					"Which grant to use decides what else you must supply. \"authorization_code\" is the flow where a "+
					"person signs in and is sent back to 'redirectURI', which is then required. \"client_credentials\" "+
					"has no person in it: the client authenticates as itself and acts as one nominated user, so "+
					"'impersonateUser' is required — an end-user of the project (system_project_end_user_lookup) or a "+
					"member (system_project_member_lookup) — and everything the client does is done with that user's "+
					"permissions. Pick the narrowest account that can do the job. "+
					"The roles a person signing in through the client holds can be narrowed to the project's end-user "+
					"roles: 'permittedRoles' keeps only those, 'prohibitedRoles' drops those, and 'forcedRoles' always "+
					"adds those, which takes the permission to manage the members of each. "+
					"'scope' is what the token may be used for and is almost always \"profile api\": the API middleware "+
					"requires the 'api' scope, so a client without it authenticates and is then refused by every endpoint. "+
					"The client is enabled on creation unless you say otherwise. 'validFrom' and 'expiresAt' bound when it "+
					"works at all. Security settings are set here only: system_project_auth_client_update does not touch them.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(authClientProjectIDDoc)),
			mcp.WithString("name", mcp.Required(), mcp.Description("Display name, shown in listings. An auth client must have one.")),
			mcp.WithString("handle", mcp.Description("Short URL-safe identifier used in OAuth2 requests, e.g. \"claims_portal\". Optional, but a client without one can only ever be referenced by its numeric ID.")),
			mcp.WithString("description", mcp.Description("What this client is for and who runs it. Markdown, shown formatted. Worth writing: a credential nobody can attribute is a credential nobody dares revoke.")),
			mcp.WithString("validGrant", mcp.Description("OAuth2 grant type: \"authorization_code\" (a person signs in; needs redirectURI) or \"client_credentials\" (no person; needs impersonateUser). Omit to leave it unset, which means the client cannot obtain a token until system_project_auth_client_update sets one.")),
			mcp.WithString("impersonateUser", mcp.Description("The user a client_credentials client acts as: user ID as a string (to prevent precision loss), handle or email. It must be an end-user or a member of the project. REQUIRED when validGrant is client_credentials, and rejected by the server otherwise. Everything the client does carries this user's permissions.")),
			mcp.WithString("redirectURI", mcp.Description("Absolute URL the person is sent back to after authorizing. Required in practice for authorization_code; meaningless for client_credentials.")),
			mcp.WithString("scope", mcp.Description("Space-separated OAuth2 scopes the client may request. Use \"profile api\" unless you have a reason not to — without the 'api' scope every API call is refused after a successful login.")),
			mcp.WithString("permittedRoles", mcp.Description("Only these roles stay on a person signing in through the client. "+authClientRolesDoc)),
			mcp.WithString("prohibitedRoles", mcp.Description("These roles are taken off a person signing in through the client. "+authClientRolesDoc)),
			mcp.WithString("forcedRoles", mcp.Description("These roles are always added to a person signing in through the client, and to the user a client_credentials client acts as. "+authClientRolesDoc)),
			mcp.WithString("userGroup", mcp.Description("The user group a person who signs up through the client is put in: a group ID as a string or its handle. Only the instance's default group for new sign-ups or one of the project's own user groups is accepted. Omit for the default group.")),
			mcp.WithBoolean("enabled", mcp.Description("Whether the client may obtain tokens. Defaults to true. Pass false to create it dormant and enable it later with system_project_auth_client_update.")),
			mcp.WithBoolean("trusted", mcp.Description("A trusted client skips the consent screen a person is otherwise shown when authorizing it. Set it only for clients the project itself owns.")),
			mcp.WithString("validFrom", mcp.Description("Client cannot be used before this time. RFC3339, e.g. 2026-08-03T09:00:00Z. Omit for no lower bound.")),
			mcp.WithString("expiresAt", mcp.Description("Client cannot be used after this time. RFC3339. Omit for a credential that never expires on its own.")),
			mcp.WithString("icon", mcp.Description(iconargs.IconDoc)),
			mcp.WithString("color", mcp.Description(iconargs.ColorDoc)),
			mcp.WithString(labelargs.Arg, mcp.Description(labelargs.Doc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Create project auth client",
		h.authClientCreate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_auth_client_update",
			mcp.WithDescription(
				"Update an auth client of a project: its handle, name and description, whether it is enabled and "+
					"trusted, its OAuth2 grant type, redirect URI, scope, validity window and labels. The console's Build › Auth "+
					"clients; the client is shared by every version of the project, so any version works. "+
					"Omit a field to leave it unchanged; pass it empty to clear it. "+
					"This cannot read, set or regenerate the client secret, so an update never disturbs the credential "+
					"the client is already using. "+
					"It also leaves the client's security settings alone (impersonated user, user group, permitted, "+
					"prohibited and forced roles): those grant privileges and are set when the client is created or by a "+
					"person in the console, which is why setting 'validGrant' to client_credentials is rejected unless an "+
					"impersonation user is already configured. A client of another project is refused.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(authClientProjectIDDoc)),
			mcp.WithString("authClient", mcp.Required(), mcp.Description(authClientRefDoc)),
			mcp.WithString("handle", mcp.Description("New handle: a short URL-safe identifier used in OAuth2 requests. Empty clears it.")),
			mcp.WithString("name", mcp.Description("New display name. Cannot be cleared: an auth client must have a name, so an empty value is rejected.")),
			mcp.WithString("description", mcp.Description("New description of what the client is for. Markdown, shown formatted. Empty clears it.")),
			mcp.WithBoolean("enabled", mcp.Description("Whether the client may be used to obtain tokens at all. Disabling is the reversible alternative to deleting.")),
			mcp.WithBoolean("trusted", mcp.Description("Trusted clients skip the consent step users are otherwise shown when authorizing. Grant this only to clients the project owns.")),
			mcp.WithString("validGrant", mcp.Description("OAuth2 grant type: \"authorization_code\" or \"client_credentials\". Empty clears it. client_credentials needs an impersonation user this tool does not set.")),
			mcp.WithString("redirectURI", mcp.Description("Absolute URL the user is sent back to after authorizing. Empty clears it.")),
			mcp.WithString("scope", mcp.Description("Space-separated OAuth2 scopes the client may request, e.g. \"profile api\". Empty clears it.")),
			mcp.WithString("validFrom", mcp.Description("Client is unusable before this time. RFC3339, e.g. 2026-08-03T09:00:00Z. Empty removes the restriction.")),
			mcp.WithString("expiresAt", mcp.Description("Client is unusable after this time. RFC3339. Empty removes the expiry.")),
			mcp.WithString("icon", mcp.Description(iconargs.IconDoc)),
			mcp.WithString("color", mcp.Description(iconargs.ColorDoc)),
			mcp.WithString(labelargs.Arg, mcp.Description(labelargs.Doc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
			toolkit.WithUpdatedAt(),
		),
		"Update project auth client",
		h.authClientUpdate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_auth_client_delete",
			mcp.WithDescription(
				"Delete an auth client of a project. Every application, integration or script authenticating with it "+
					"stops being able to obtain tokens, for every version of the project, so establish what uses it "+
					"before calling. The console's Build › Auth clients. "+
					"The delete is soft: the client is kept with its secret intact and an administrator can restore it. "+
					"If you only want to stop the client working while keeping it obviously present, set enabled=false "+
					"with system_project_auth_client_update instead. A client of another project is refused, and the "+
					"instance's default auth client can never be deleted.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(authClientProjectIDDoc)),
			mcp.WithString("authClient", mcp.Required(), mcp.Description(authClientRefDoc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Delete project auth client",
		h.authClientDelete,
	)
}
