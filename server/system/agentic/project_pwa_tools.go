package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// Project progressive web apps: apps end-users install that are built and
// hosted outside @Human and sign people in through one of the project's auth
// clients, the console's Build › Progressive web apps. A PWA belongs to one
// version, so writes go through requireDraftProject like the rest of Build.
//
// This file holds declarations only. Implementations are in
// project_pwa_handler.go, in the same order.

const (
	pwaIDDoc = "Progressive web app ID as a string."

	pwaAccessDoc = "Who opens the app: signin (an end-user signed in to the application) or public (anyone, no sign-in)."

	pwaClientDoc = "The project auth client the app signs people in through: its ID as a string or its handle, " +
		"from system_project_auth_client_lookup. Only an authorization_code client people sign in through is accepted; " +
		"a client_credentials client or a client of another project is refused."

	pwaControlsDoc = "The security controls in place, as a JSON array or a comma-separated list. Every PWA needs " +
		"https (served over HTTPS only, the service worker and manifest included), csp (a Content Security Policy set), " +
		"tokens (access tokens kept in memory, never in web storage), swscope (the service worker controls only the app's " +
		"own paths) and cachepd (no personal data in the HTTP cache); a sign-in PWA also wipe (device data wiped on " +
		"sign-out) and session (signed out after inactivity); a public PWA also rate (rate-limited per address) and scope " +
		"(its client reaches public data only)."

	pwaStoresDoc = "Everything the app keeps on the device, as a JSON array of {\"name\", \"kind\", \"encryption\"}: kind " +
		"indexeddb, cache (Cache Storage), local (local storage) or opfs; encryption session (AES-256-GCM, key from the " +
		"@Human session), device (AES-256-GCM, non-extractable device key) or none. An unencrypted store blocks go-live, " +
		"and so does declaring none. The list is replaced whole."

	pwaMaintainerTypeDoc = "Who maintains the app: person (a project member, in maintainerUserID), ai (an AI agent, " +
		"named in maintainerName) or org (an organisation, named in maintainerName)."

	pwaRequirementsDoc = " The result carries the app's four go-live requirements, each met or not: auth (a live " +
		"auth client of the project people sign in through — reason missing or machine), sec (every store declared and " +
		"encrypted and every control its access requires — missing lists the controls, plain the unencrypted stores, " +
		"noStores whether none is declared), code (source version, repository and pinned ref all set) and maint (a " +
		"maintainer: a person with a userID, or an AI or organisation with a name); 'open' lists the unmet ones."
)

func (h *projectHandler) registerPwas() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_pwa_lookup",
			mcp.WithDescription(
				"Look up a project's progressive web apps (Build › Progressive web apps) — apps end-users install that "+
					"are built and hosted outside @Human and sign people in through one of the project's auth clients. "+
					"Provide 'pwaID' to fetch one in full (stores, controls, maintainer, source, requirements); omit it "+
					"to list the version's PWAs with each one's name, start URL, access, auth client and the requirements "+
					"still open. A PWA belongs to one version, so each version lists its own."+pwaRequirementsDoc,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("pwaID", mcp.Description(pwaIDDoc+" Omit to list instead.")),
			mcp.WithString("access", mcp.Description("List filter: public or signin.")),
			mcp.WithString("query", mcp.Description("List filter: matches the name.")),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup project progressive web app",
		h.pwaLookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_pwa_create",
			mcp.WithDescription(
				"Register a progressive web app in a draft project (Build › Progressive web apps): an app end-users "+
					"install that is built and hosted outside @Human. Give its start URL, whether it needs sign-in or is "+
					"public, the project auth client it signs people in through (system_project_auth_client_lookup; "+
					"authorization_code only), everything it stores on the device and how each store is encrypted, the "+
					"controls in place, who maintains it (a person is a member's userID from system_project_member_lookup) "+
					"and the repository and pinned ref of its source. Ask the user for each; never assume a store is "+
					"encrypted or a control is in place."+
					pwaRequirementsDoc+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("name", mcp.Required(), mcp.Description("What the app is, e.g. \"Field inspections\".")),
			mcp.WithString("url", mcp.Description("The URL the app starts at: an absolute http(s) URL.")),
			mcp.WithString("description", mcp.Description("Who uses the app and what they do with it. Markdown, shown formatted.")),
			mcp.WithString("access", mcp.Description(pwaAccessDoc+" Defaults to signin.")),
			mcp.WithString("clientID", mcp.Description(pwaClientDoc)),
			mcp.WithString("controls", mcp.Description(pwaControlsDoc)),
			mcp.WithString("stores", mcp.Description(pwaStoresDoc)),
			mcp.WithString("maintainerType", mcp.Description(pwaMaintainerTypeDoc)),
			mcp.WithString("maintainerUserID", mcp.Description("A person maintainer's user ID, as a string. Must be a member of the project — take it from system_project_member_lookup; the call fails for anyone else.")),
			mcp.WithString("maintainerName", mcp.Description("An AI or organisation maintainer's name.")),
			mcp.WithString("maintainerContact", mcp.Description("How to reach the maintainer, e.g. an email address.")),
			mcp.WithString("sourceVersion", mcp.Description("The version of the app's source that is deployed, e.g. \"1.4.0\".")),
			mcp.WithString("sourceRepo", mcp.Description("The repository holding the app's source, e.g. a Git URL.")),
			mcp.WithString("sourceRef", mcp.Description("The pinned ref deployed: a tag or commit hash, not a branch.")),
			mcp.WithString("sourceNote", mcp.Description("Anything else about the source or how it is deployed.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Create project progressive web app",
		h.pwaCreate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_pwa_update",
			mcp.WithDescription(
				"Change a progressive web app of a draft project (Build › Progressive web apps)."+mergeNote+" Vocabularies "+
					"as in system_project_pwa_create: access signin|public, controls "+
					"https|csp|tokens|swscope|cachepd|wipe|session|rate|scope, store kind indexeddb|cache|local|opfs and "+
					"encryption session|device|none, maintainerType person|ai|org."+
					pwaRequirementsDoc+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("pwaID", mcp.Required(), mcp.Description(pwaIDDoc)),
			mcp.WithString("name", mcp.Description("New name. Cannot be emptied.")),
			mcp.WithString("url", mcp.Description("The URL the app starts at: an absolute http(s) URL. Empty clears it.")),
			mcp.WithString("description", mcp.Description("Who uses the app and what they do with it. Markdown, shown formatted. Empty clears it.")),
			mcp.WithString("access", mcp.Description(pwaAccessDoc)),
			mcp.WithString("clientID", mcp.Description(pwaClientDoc+" Empty unlinks it.")),
			mcp.WithString("controls", mcp.Description(pwaControlsDoc+" The list is replaced whole; empty clears it.")),
			mcp.WithString("stores", mcp.Description(pwaStoresDoc+" [] clears it.")),
			mcp.WithString("maintainerType", mcp.Description(pwaMaintainerTypeDoc+" Empty clears the maintainer.")),
			mcp.WithString("maintainerUserID", mcp.Description("A person maintainer's user ID, as a string, from system_project_member_lookup. Empty clears it.")),
			mcp.WithString("maintainerName", mcp.Description("An AI or organisation maintainer's name. Empty clears it.")),
			mcp.WithString("maintainerContact", mcp.Description("How to reach the maintainer. Empty clears it.")),
			mcp.WithString("sourceVersion", mcp.Description("The deployed version of the source. Empty clears it.")),
			mcp.WithString("sourceRepo", mcp.Description("The repository holding the source. Empty clears it.")),
			mcp.WithString("sourceRef", mcp.Description("The pinned ref deployed: a tag or commit hash. Empty clears it.")),
			mcp.WithString("sourceNote", mcp.Description("Anything else about the source. Empty clears it.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
			toolkit.WithUpdatedAt(),
		),
		"Update project progressive web app",
		h.pwaUpdate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_pwa_delete",
			mcp.WithDescription(
				"Remove a progressive web app from a draft project (Build › Progressive web apps). The app itself "+
					"keeps running where it is hosted; only its record in the project goes, and its auth client stays."+
					noUndeleteNote+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("pwaID", mcp.Required(), mcp.Description(pwaIDDoc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Delete project progressive web app",
		h.pwaDelete,
	)
}
