package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// Project external forms: the forms end-users fill in that are built and
// hosted outside @Human and reach the application through one of the project's
// auth clients, the console's Build › External Forms. A form belongs to one
// version, so writes go through requireDraftProject like the rest of Build.
//
// This file holds declarations only. Implementations are in
// project_external_form_handler.go, in the same order.

const (
	externalFormIDDoc = "External form ID as a string."

	externalFormAccessDoc = "Who fills the form in: public (anyone, no sign-in) or signin (an end-user signed in to the application)."

	externalFormClientDoc = "The project auth client the form reaches the application through: its ID as a string or its handle, " +
		"from system_project_auth_client_lookup. A sign-in form needs an authorization_code client; a client of another project is refused."

	externalFormControlsDoc = "The security controls in place, as a JSON array or a comma-separated list. Every form needs " +
		"https (served over HTTPS only), validate (validated again on the server), nostore (nothing kept in the browser after " +
		"submit) and csp (a Content Security Policy set); a public form also bot (bot and spam protection), rate (rate-limited " +
		"per address) and scope (its client can only submit this form); a sign-in form also session (the session times out when idle)."

	externalFormMaintainerTypeDoc = "Who maintains the form: person (a project member, in maintainerUserID), ai (an AI agent, " +
		"named in maintainerName) or org (an organisation, named in maintainerName)."

	externalFormRequirementsDoc = " The result carries the form's four go-live requirements, each met or not: auth (a live " +
		"auth client of the project, and for a sign-in form one a person signs in through — reason missing or machine), sec " +
		"(every control its access requires — missing lists the rest), code (source version, repository and pinned ref all " +
		"set) and maint (a maintainer: a person with a userID, or an AI or organisation with a name); 'open' lists the unmet ones."
)

func (h *projectHandler) registerExternalForms() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_external_form_lookup",
			mcp.WithDescription(
				"Look up a project's external forms (Build › External Forms) — forms end-users fill in that are built "+
					"and hosted outside @Human and reach the application through one of the project's auth clients. "+
					"Provide 'externalFormID' to fetch one in full (controls, maintainer, source, requirements); omit it "+
					"to list the version's forms with each one's name, URL, access, auth client and the requirements "+
					"still open. A form belongs to one version, so each version lists its own."+externalFormRequirementsDoc,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("externalFormID", mcp.Description(externalFormIDDoc+" Omit to list instead.")),
			mcp.WithString("access", mcp.Description("List filter: public or signin.")),
			mcp.WithString("query", mcp.Description("List filter: matches the name.")),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup project external form",
		h.externalFormLookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_external_form_create",
			mcp.WithDescription(
				"Register an external form in a draft project (Build › External Forms): a form end-users fill in that "+
					"is built and hosted outside @Human. Give its URL, whether it is public or behind sign-in, the "+
					"project auth client it reaches the application through (system_project_auth_client_lookup; a "+
					"sign-in form needs an authorization_code client), the controls in place, who maintains it "+
					"(a person is a member's userID from system_project_member_lookup) and the repository and pinned "+
					"ref of its source. Ask the user for each; never assume a control is in place."+
					externalFormRequirementsDoc+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("name", mcp.Required(), mcp.Description("What the form is, e.g. \"Claim intake\".")),
			mcp.WithString("url", mcp.Description("Where the form is served: an absolute http(s) URL.")),
			mcp.WithString("description", mcp.Description("What the form collects and who fills it in. Markdown, shown formatted.")),
			mcp.WithString("access", mcp.Description(externalFormAccessDoc+" Defaults to public.")),
			mcp.WithString("clientID", mcp.Description(externalFormClientDoc)),
			mcp.WithString("controls", mcp.Description(externalFormControlsDoc)),
			mcp.WithString("maintainerType", mcp.Description(externalFormMaintainerTypeDoc)),
			mcp.WithString("maintainerUserID", mcp.Description("A person maintainer's user ID, as a string. Must be a member of the project — take it from system_project_member_lookup; the call fails for anyone else.")),
			mcp.WithString("maintainerName", mcp.Description("An AI or organisation maintainer's name.")),
			mcp.WithString("maintainerContact", mcp.Description("How to reach the maintainer, e.g. an email address.")),
			mcp.WithString("sourceVersion", mcp.Description("The version of the form's source that is deployed, e.g. \"1.4.0\".")),
			mcp.WithString("sourceRepo", mcp.Description("The repository holding the form's source, e.g. a Git URL.")),
			mcp.WithString("sourceRef", mcp.Description("The pinned ref deployed: a tag or commit hash, not a branch.")),
			mcp.WithString("sourceNote", mcp.Description("Anything else about the source or how it is deployed.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Create project external form",
		h.externalFormCreate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_external_form_update",
			mcp.WithDescription(
				"Change an external form of a draft project (Build › External Forms)."+mergeNote+" Vocabularies as in "+
					"system_project_external_form_create: access public|signin, controls "+
					"https|validate|nostore|csp|bot|rate|scope|session, maintainerType person|ai|org."+
					externalFormRequirementsDoc+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("externalFormID", mcp.Required(), mcp.Description(externalFormIDDoc)),
			mcp.WithString("name", mcp.Description("New name. Cannot be emptied.")),
			mcp.WithString("url", mcp.Description("Where the form is served: an absolute http(s) URL. Empty clears it.")),
			mcp.WithString("description", mcp.Description("What the form collects and who fills it in. Markdown, shown formatted. Empty clears it.")),
			mcp.WithString("access", mcp.Description(externalFormAccessDoc)),
			mcp.WithString("clientID", mcp.Description(externalFormClientDoc+" Empty unlinks it.")),
			mcp.WithString("controls", mcp.Description(externalFormControlsDoc+" The list is replaced whole; empty clears it.")),
			mcp.WithString("maintainerType", mcp.Description(externalFormMaintainerTypeDoc+" Empty clears the maintainer.")),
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
		"Update project external form",
		h.externalFormUpdate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_external_form_delete",
			mcp.WithDescription(
				"Remove an external form from a draft project (Build › External Forms). The form itself keeps "+
					"running where it is hosted; only its record in the project goes, and its auth client stays."+
					noUndeleteNote+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("externalFormID", mcp.Required(), mcp.Description(externalFormIDDoc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Delete project external form",
		h.externalFormDelete,
	)
}
