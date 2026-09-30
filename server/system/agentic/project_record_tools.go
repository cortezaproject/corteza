package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// Project record tools: the records of a project's Policies and Risk stage —
// policies, the sensitive-data register, risk frameworks and the risk
// scenarios written under them — plus the member list an owner is picked from.
// Every record belongs to one project row; writes go through
// requireDraftProject, so only a draft revision's records change.
//
// This file holds declarations only. Implementations are in
// project_record_handler.go, in the same order.

const (
	projectIDArgDoc = "ID of the project the record belongs to, as a string: the draft revision's own ID, " +
		"as system_project_lookup returns it."

	listArgNote = " Send a JSON array or the JSON text of one. On update, omit to keep the list, send [] to clear it; a list is replaced whole, never merged."

	ownerArgDoc = "User ID of the owner, as a string. Must be a member of the project — take it from " +
		"system_project_member_lookup, never guess one; the call fails for anyone else. Empty clears the owner."

	draftRuleNote = " Refused unless the project is a draft: a published revision is changed by its owner " +
		"creating a new revision in the console, and Claude writes only to that draft."

	mergeNote = " Only the arguments you send change; every other field, list included, keeps its stored value."

	noUndeleteNote = " The delete is soft, but there is no undelete tool: treat it as final and confirm with the user first."
)

func (h *projectHandler) registerRecords() {
	h.registerPolicyTools()
	h.registerSensitiveDataTools()
	h.registerRiskScenarioTools()
	h.registerRiskFrameworkTools()
	h.registerMemberTools()
}

// --- policies ---

func (h *projectHandler) registerPolicyTools() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_policy_lookup",
			mcp.WithDescription(
				"Look up a project's policies — the written rules an application operates under, shown in the "+
					"project's Policies and Risk stage. Provide 'policyID' to fetch one in full (body, clauses, "+
					"history); omit it to list the project's policies in a compact form, narrowed by the filters. "+
					"A project policy is not a permission rule (system_permission_*) and not a role.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("policyID", mcp.Description("Policy ID as a string. Omit to list instead.")),
			mcp.WithString("category", mcp.Description("List filter: use-conduct, data, oversight, assessments, security or procurement.")),
			mcp.WithString("status", mcp.Description("List filter: draft, active or archived.")),
			mcp.WithString("kind", mcp.Description("List filter: text or pdf.")),
			mcp.WithString("ownerID", mcp.Description("List filter: owner's user ID, as a string.")),
			mcp.WithString("query", mcp.Description("List filter: matches the title.")),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup project policy",
		h.policyLookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_policy_create",
			mcp.WithDescription(
				"Create a policy in a draft project. Claude writes 'text' policies: the body drafted as numbered "+
					"clauses, with the clause headings in 'clauses'. 'pdf' is for a signed document a person "+
					"uploads in the console. Status starts at 'draft'; version starts at \"0.1\" by convention. "+
					"Read the project_setup skill before the first policy."+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("title", mcp.Required(), mcp.Description("Policy title, e.g. \"AI Acceptable Use\".")),
			mcp.WithString("category", mcp.Description("One of use-conduct, data, oversight, assessments, security, procurement.")),
			mcp.WithString("status", mcp.Description("draft (default), active or archived.")),
			mcp.WithString("kind", mcp.Description("text (default) or pdf.")),
			mcp.WithString("version", mcp.Description("Version label, e.g. \"0.1\".")),
			mcp.WithString("body", mcp.Description("The policy text, as markdown: its numbered clauses written out.")),
			mcp.WithString("ownerID", mcp.Description(ownerArgDoc)),
			mcp.WithString("appVersion", mcp.Description("The application version the policy applies to, when it is tied to one.")),
			mcp.WithString("clauses", mcp.Description("Clause headings in order, e.g. [\"Purpose and scope\",\"Permitted uses\"]."+listArgNote)),
			mcp.WithString("note", mcp.Description("Note for the first version history entry. Defaults to \"Created\".")),
			mcp.WithString("history", mcp.Description("Version history, newest first. Omit it and a \"Created\" entry is recorded for you: [{\"version\":\"0.1\",\"appVersion\":\"\",\"at\":\"2026-09-28T09:00:00Z\",\"by\":\"<userID as a string>\",\"note\":\"First draft\"}]."+listArgNote)),
			mcp.WithString("fileName", mcp.Description("A pdf policy's file name. Set by the console's upload; leave empty for text policies.")),
			mcp.WithString("fileSize", mcp.Description("A pdf policy's file size, as displayed. Set by the console's upload.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Create project policy",
		h.policyCreate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_policy_update",
			mcp.WithDescription(
				"Change a policy of a draft project."+mergeNote+" Vocabularies as in "+
					"system_project_policy_create: category use-conduct|data|oversight|assessments|security|procurement, "+
					"status draft|active|archived, kind text|pdf."+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("policyID", mcp.Required(), mcp.Description("Policy ID as a string.")),
			mcp.WithString("title", mcp.Description("New title. Cannot be emptied.")),
			mcp.WithString("category", mcp.Description("use-conduct, data, oversight, assessments, security or procurement. Empty clears it.")),
			mcp.WithString("status", mcp.Description("draft, active or archived.")),
			mcp.WithString("kind", mcp.Description("text or pdf.")),
			mcp.WithString("version", mcp.Description("Version label. Empty clears it.")),
			mcp.WithString("body", mcp.Description("Replacement policy text, as markdown. Empty clears it.")),
			mcp.WithString("ownerID", mcp.Description(ownerArgDoc)),
			mcp.WithString("appVersion", mcp.Description("Application version the policy applies to. Empty clears it.")),
			mcp.WithString("clauses", mcp.Description("Clause headings in order."+listArgNote)),
			mcp.WithString("history", mcp.Description("Replacement version history, newest first, [{\"version\",\"appVersion\",\"at\",\"by\",\"note\"}] with 'by' a user ID string. Omit it and a change to the content records a new version for you."+listArgNote)),
			mcp.WithString("note", mcp.Description("What changed, for the version history entry this update records.")),
			mcp.WithString("fileName", mcp.Description("A pdf policy's file name. Empty clears it.")),
			mcp.WithString("fileSize", mcp.Description("A pdf policy's file size. Empty clears it.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Update project policy",
		h.policyUpdate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_policy_delete",
			mcp.WithDescription(
				"Delete a policy from a draft project."+noUndeleteNote+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("policyID", mcp.Required(), mcp.Description("Policy ID as a string.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Delete project policy",
		h.policyDelete,
	)
}

// --- sensitive data register ---

const sensitiveDataLocationsDoc = "Every place the data lands: [{\"id\":\"loc1\",\"kind\":\"database-field\",\"place\":\"Claims module\",\"field\":\"email\",\"region\":\"EU\",\"persistence\":\"persistent\"}]. " +
	"Kinds: database-field, uploaded-file, form, log, agent-memory, prompt, output, external-connection — data sent to a model has landed somewhere. " +
	"Persistence: persistent, cached, transient or archived."

func (h *projectHandler) registerSensitiveDataTools() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_sensitive_data_lookup",
			mcp.WithDescription(
				"Look up a project's sensitive data register — one entry per kind of data the application "+
					"touches, where it lands and how it is protected. Provide 'sensitiveDataID' to fetch one entry "+
					"in full (locations, retention, controls); omit it to list the project's entries in a compact "+
					"form. This is the project's own register, not the instance's DAL sensitivity levels.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("sensitiveDataID", mcp.Description("Register entry ID as a string. Omit to list instead.")),
			mcp.WithString("category", mcp.Description("List filter: personal, special-category, financial, credentials, derived or commercial.")),
			mcp.WithString("level", mcp.Description("List filter: public, internal, confidential or restricted.")),
			mcp.WithString("status", mcp.Description("List filter: draft, under-review, active or retired.")),
			mcp.WithString("ownerID", mcp.Description("List filter: owner's user ID, as a string.")),
			mcp.WithString("query", mcp.Description("List filter: matches the name.")),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup project sensitive data",
		h.sensitiveDataLookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_sensitive_data_create",
			mcp.WithDescription(
				"Add an entry to a draft project's sensitive data register: one kind of data, whose it is, why it "+
					"is held, every place it lands, and how long it is kept. Status starts at 'draft'. Ask the user "+
					"for retention periods, recipients and countries rather than inventing them."+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("name", mcp.Required(), mcp.Description("What the data is, e.g. \"Claimant contact details\".")),
			mcp.WithString("category", mcp.Description("personal, special-category, financial, credentials, derived or commercial.")),
			mcp.WithString("level", mcp.Description("public, internal, confidential or restricted.")),
			mcp.WithString("status", mcp.Description("draft (default), under-review, active or retired.")),
			mcp.WithString("ownerID", mcp.Description(ownerArgDoc)),
			mcp.WithString("subject", mcp.Description("Whose data it is, e.g. \"Claimants\".")),
			mcp.WithString("description", mcp.Description("What the data consists of.")),
			mcp.WithString("purpose", mcp.Description("Why the application holds it.")),
			mcp.WithString("source", mcp.Description("Where it comes from.")),
			mcp.WithString("reviewedAt", mcp.Description("When the entry was last reviewed, RFC3339.")),
			mcp.WithString("locations", mcp.Description(sensitiveDataLocationsDoc+listArgNote)),
			mcp.WithString("roles", mcp.Description("Roles that may access it, as a list of names."+listArgNote)),
			mcp.WithString("retention", mcp.Description("How long it is kept.")),
			mcp.WithString("deletion", mcp.Description("How it is removed: scheduled-hard-delete, archive-then-delete, secure-overwrite, anonymise, provider-deletion or manual.")),
			mcp.WithString("controls", mcp.Description("What protects it, as a list, e.g. [\"Encrypted at rest\",\"Access logged\"]."+listArgNote)),
			mcp.WithString("recipients", mcp.Description("Who it is shared with, as a list."+listArgNote)),
			mcp.WithString("countries", mcp.Description("Where it goes, as a list of country names or codes."+listArgNote)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Create project sensitive data",
		h.sensitiveDataCreate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_sensitive_data_update",
			mcp.WithDescription(
				"Change an entry of a draft project's sensitive data register."+mergeNote+" Vocabularies: "+
					"category personal|special-category|financial|credentials|derived|commercial, level "+
					"public|internal|confidential|restricted, status draft|under-review|active|retired."+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("sensitiveDataID", mcp.Required(), mcp.Description("Register entry ID as a string.")),
			mcp.WithString("name", mcp.Description("New name. Cannot be emptied.")),
			mcp.WithString("category", mcp.Description("New category. Empty clears it.")),
			mcp.WithString("level", mcp.Description("New level. Empty clears it.")),
			mcp.WithString("status", mcp.Description("draft, under-review, active or retired.")),
			mcp.WithString("ownerID", mcp.Description(ownerArgDoc)),
			mcp.WithString("subject", mcp.Description("Whose data it is. Empty clears it.")),
			mcp.WithString("description", mcp.Description("What the data consists of. Empty clears it.")),
			mcp.WithString("purpose", mcp.Description("Why it is held. Empty clears it.")),
			mcp.WithString("source", mcp.Description("Where it comes from. Empty clears it.")),
			mcp.WithString("reviewedAt", mcp.Description("Last review time, RFC3339. Empty clears it.")),
			mcp.WithString("locations", mcp.Description(sensitiveDataLocationsDoc+listArgNote)),
			mcp.WithString("roles", mcp.Description("Roles that may access it."+listArgNote)),
			mcp.WithString("retention", mcp.Description("How long it is kept. Empty clears it.")),
			mcp.WithString("deletion", mcp.Description("How it is removed: scheduled-hard-delete, archive-then-delete, secure-overwrite, anonymise, provider-deletion or manual. Empty clears it.")),
			mcp.WithString("controls", mcp.Description("What protects it."+listArgNote)),
			mcp.WithString("recipients", mcp.Description("Who it is shared with."+listArgNote)),
			mcp.WithString("countries", mcp.Description("Where it goes."+listArgNote)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Update project sensitive data",
		h.sensitiveDataUpdate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_sensitive_data_delete",
			mcp.WithDescription(
				"Remove an entry from a draft project's sensitive data register."+noUndeleteNote+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("sensitiveDataID", mcp.Required(), mcp.Description("Register entry ID as a string.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Delete project sensitive data",
		h.sensitiveDataDelete,
	)
}

// --- risk scenarios ---

const (
	riskScenarioFrameworkDoc = "Handle of the framework the scenario is written under: \"rights\" — the built-in " +
		"fundamental-rights framework (EU Charter; the FRIA taxonomy) — or the handle of one of this project's " +
		"custom frameworks from system_project_risk_framework_lookup. A handle, never a name or an ID; an " +
		"unknown handle is refused."

	riskScenarioRightsDoc = "The framework values the scenario touches: fundamental rights under \"rights\", " +
		"the framework's own values under a custom framework."

	riskScenarioGroupsDoc = "Priority groups affected — vulnerable groups under \"rights\", the framework's own " +
		"groups under a custom framework."

	// riskScenarioOptionsNote is appended to every list a scenario picks from
	// its framework.
	riskScenarioOptionsNote = " Each item names an option of the scenario's framework, by the 'key' or the 'label' " +
		"system_project_risk_framework_lookup returns; it is stored as the key. A value that names no option is refused."

	riskScenarioKeysRule = " Before writing option lists, call system_project_risk_framework_lookup for the framework " +
		"(handle \"rights\" for the built-in one, 'riskFrameworkID' for a custom one) and name each chosen option " +
		"by its 'key' or its 'label' (\"humanDignity\" or \"Human Dignity\" under \"rights\"); it is stored as " +
		"the key. A value that names no option is refused."
)

func (h *projectHandler) registerRiskScenarioTools() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_risk_scenario_lookup",
			mcp.WithDescription(
				"Look up a project's risk scenarios — what the application could do to people (harm) or for "+
					"them (benefit), each written under a risk framework. Provide 'riskScenarioID' to fetch one "+
					"in full; omit it to list the project's scenarios in a compact form showing each one's "+
					"framework handle, kind and severity. The console calls these FRIA scenarios; a scenario is "+
					"not a risk framework (system_project_risk_framework_*).",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("riskScenarioID", mcp.Description("Risk scenario ID as a string. Omit to list instead.")),
			mcp.WithString("severity", mcp.Description("List filter: low, medium, high or critical.")),
			mcp.WithString("aiSystemID", mcp.Description("List filter: only scenarios linked to this AI system, ID as a string.")),
			mcp.WithString("query", mcp.Description("List filter: matches the title.")),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup project risk scenario",
		h.riskScenarioLookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_risk_scenario_create",
			mcp.WithDescription(
				"Create a risk scenario in a draft project. Every scenario sits under a framework, named by its "+
					"handle in 'framework': \"rights\" (the default, the built-in fundamental-rights framework) or a "+
					"custom framework of this project — create that first with system_project_risk_framework_create. "+
					"'kind' is harm (default) or benefit. 'rights' holds the selected framework values and "+
					"'vulnerableGroups' the priority groups, whichever the framework."+riskScenarioKeysRule+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("title", mcp.Required(), mcp.Description("Short statement of the scenario.")),
			mcp.WithString("framework", mcp.Description(riskScenarioFrameworkDoc+" Defaults to \"rights\".")),
			mcp.WithString("kind", mcp.Description("harm (default) or benefit.")),
			mcp.WithString("severity", mcp.Description("low, medium, high or critical.")),
			mcp.WithString("aiSystemID", mcp.Description("ID of the project AI system the scenario concerns, as a string, when one exists.")),
			mcp.WithString("description", mcp.Description("What happens, to whom, and how.")),
			mcp.WithString("triggerTypes", mcp.Description("What sets it off — the framework's harm triggers, or benefit enablers for a benefit."+riskScenarioOptionsNote+listArgNote)),
			mcp.WithString("triggerDescription", mcp.Description("The trigger in prose.")),
			mcp.WithString("impactedParties", mcp.Description("Who is affected — the framework's parties."+riskScenarioOptionsNote+listArgNote)),
			mcp.WithString("vulnerableGroups", mcp.Description(riskScenarioGroupsDoc+riskScenarioOptionsNote+listArgNote)),
			mcp.WithString("vulnerableGroupsNotes", mcp.Description("Why those groups are exposed.")),
			mcp.WithString("rights", mcp.Description(riskScenarioRightsDoc+riskScenarioOptionsNote+listArgNote)),
			mcp.WithString("harmVectors", mcp.Description("How it reaches people — the framework's harm vectors, or benefit vectors for a benefit."+riskScenarioOptionsNote+listArgNote)),
			mcp.WithString("harmVectorsDescription", mcp.Description("The vectors in prose.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Create project risk scenario",
		h.riskScenarioCreate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_risk_scenario_update",
			mcp.WithDescription(
				"Change a risk scenario of a draft project."+mergeNote+" 'framework' is a framework handle "+
					"(\"rights\" or a custom one of this project), 'kind' harm|benefit, 'severity' "+
					"low|medium|high|critical."+riskScenarioKeysRule+" Changing 'framework' or 'kind' re-checks the "+
					"stored lists it reinterprets."+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("riskScenarioID", mcp.Required(), mcp.Description("Risk scenario ID as a string.")),
			mcp.WithString("title", mcp.Description("New title. Cannot be emptied.")),
			mcp.WithString("framework", mcp.Description(riskScenarioFrameworkDoc)),
			mcp.WithString("kind", mcp.Description("harm or benefit.")),
			mcp.WithString("severity", mcp.Description("low, medium, high or critical. Empty clears it.")),
			mcp.WithString("aiSystemID", mcp.Description("AI system ID as a string. Empty unlinks it.")),
			mcp.WithString("description", mcp.Description("What happens, to whom, and how. Empty clears it.")),
			mcp.WithString("triggerTypes", mcp.Description("Triggers, or benefit enablers."+riskScenarioOptionsNote+listArgNote)),
			mcp.WithString("triggerDescription", mcp.Description("The trigger in prose. Empty clears it.")),
			mcp.WithString("impactedParties", mcp.Description("Who is affected."+riskScenarioOptionsNote+listArgNote)),
			mcp.WithString("vulnerableGroups", mcp.Description(riskScenarioGroupsDoc+riskScenarioOptionsNote+listArgNote)),
			mcp.WithString("vulnerableGroupsNotes", mcp.Description("Why those groups are exposed. Empty clears it.")),
			mcp.WithString("rights", mcp.Description(riskScenarioRightsDoc+riskScenarioOptionsNote+listArgNote)),
			mcp.WithString("harmVectors", mcp.Description("Harm vectors, or benefit vectors."+riskScenarioOptionsNote+listArgNote)),
			mcp.WithString("harmVectorsDescription", mcp.Description("The vectors in prose. Empty clears it.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Update project risk scenario",
		h.riskScenarioUpdate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_risk_scenario_delete",
			mcp.WithDescription(
				"Delete a risk scenario from a draft project."+noUndeleteNote+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("riskScenarioID", mcp.Required(), mcp.Description("Risk scenario ID as a string.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Delete project risk scenario",
		h.riskScenarioDelete,
	)
}

// --- risk frameworks ---

const (
	riskFrameworkOptionsDoc = "[{\"label\":\"…\",\"blurb\":\"one line on what it means\"}]."

	riskFrameworkHandleDoc = "Handle scenarios name the framework by: lower-case letters, digits, '-' and '_', " +
		"unique within the project. \"rights\" is reserved for the built-in framework."
)

func (h *projectHandler) registerRiskFrameworkTools() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_risk_framework_lookup",
			mcp.WithDescription(
				"Look up the risk frameworks a project's scenarios are assessed against: the built-in "+
					"fundamental-rights framework (handle \"rights\", the EU Charter FRIA taxonomy, always available) "+
					"and the project's custom ones — a sector regulation, a biodiversity convention, a company code. "+
					"Send handle \"rights\" for the built-in framework in full, or 'riskFrameworkID' for a custom one; "+
					"omit both to list, the built-in framework first (marked builtIn, with no ID). In full, every "+
					"option (values, parties, groups, triggers, vectors) carries a 'key' and a 'label'; a scenario "+
					"stores the 'key' — a taxonomy key under \"rights\", the label itself under a custom framework. "+
					"Call this before writing a scenario's option lists.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("riskFrameworkID", mcp.Description("Risk framework ID as a string. Omit to list instead.")),
			mcp.WithString("handle", mcp.Description("\"rights\" returns the built-in framework in full; any other handle filters the list to that custom framework.")),
			mcp.WithString("query", mcp.Description("List filter: matches the name or handle.")),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup project risk framework",
		h.riskFrameworkLookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_risk_framework_create",
			mcp.WithDescription(
				"Create a custom risk framework in a draft project, for when the user's context calls for an "+
					"instrument other than the built-in fundamental-rights framework (\"rights\"). A framework "+
					"defines the vocabulary its scenarios pick from: the values it protects grouped by chapter, the "+
					"parties, the priority groups, harm triggers and vectors, and benefit enablers and vectors. "+
					"Propose it to the user and confirm before creating; then write scenarios with 'framework' set "+
					"to its handle."+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("handle", mcp.Required(), mcp.Description(riskFrameworkHandleDoc)),
			mcp.WithString("name", mcp.Required(), mcp.Description("Full name, e.g. \"Convention on Biological Diversity\".")),
			mcp.WithString("short", mcp.Description("Short name for chips and tabs, e.g. \"CBD\".")),
			mcp.WithString("subtitle", mcp.Description("One line on what the framework covers.")),
			mcp.WithString("chapters", mcp.Description("Chapter names the values are grouped under, in order."+listArgNote)),
			mcp.WithString("values", mcp.Description("Values the framework protects: [{\"chapter\":\"<one of chapters>\",\"label\":\"…\",\"ref\":\"Art. 8(j)\"}]."+listArgNote)),
			mcp.WithString("parties", mcp.Description("Parties a scenario can impact, as a list of names."+listArgNote)),
			mcp.WithString("groups", mcp.Description("Priority groups: [{\"label\":\"…\",\"note\":\"why they are exposed\"}]."+listArgNote)),
			mcp.WithString("triggersHarm", mcp.Description("What can set off a harm: "+riskFrameworkOptionsDoc+listArgNote)),
			mcp.WithString("vectorsHarm", mcp.Description("How a harm reaches people: "+riskFrameworkOptionsDoc+listArgNote)),
			mcp.WithString("triggersBenefit", mcp.Description("What enables a benefit: "+riskFrameworkOptionsDoc+listArgNote)),
			mcp.WithString("vectorsBenefit", mcp.Description("How a benefit reaches people: "+riskFrameworkOptionsDoc+listArgNote)),
			mcp.WithString("framingHarm", mcp.Description("The question a harm scenario answers, as the console frames it.")),
			mcp.WithString("framingBenefit", mcp.Description("The question a benefit scenario answers.")),
			mcp.WithString("labels", mcp.Description("Console wording keyed by label name, e.g. {\"valuesTitle\":\"Protected values\",\"partiesLabel\":\"Stakeholders\"}. A JSON object or the JSON text of one; replaced whole.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Create project risk framework",
		h.riskFrameworkCreate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_risk_framework_update",
			mcp.WithDescription(
				"Change a custom risk framework of a draft project."+mergeNote+" The handle cannot change while "+
					"scenarios name it."+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("riskFrameworkID", mcp.Required(), mcp.Description("Risk framework ID as a string.")),
			mcp.WithString("handle", mcp.Description(riskFrameworkHandleDoc+" Cannot be emptied.")),
			mcp.WithString("name", mcp.Description("New full name. Cannot be emptied.")),
			mcp.WithString("short", mcp.Description("Short name. Empty clears it.")),
			mcp.WithString("subtitle", mcp.Description("Subtitle. Empty clears it.")),
			mcp.WithString("chapters", mcp.Description("Chapter names, in order."+listArgNote)),
			mcp.WithString("values", mcp.Description("[{\"chapter\",\"label\",\"ref\"}]."+listArgNote)),
			mcp.WithString("parties", mcp.Description("Party names."+listArgNote)),
			mcp.WithString("groups", mcp.Description("[{\"label\",\"note\"}]."+listArgNote)),
			mcp.WithString("triggersHarm", mcp.Description(riskFrameworkOptionsDoc+listArgNote)),
			mcp.WithString("vectorsHarm", mcp.Description(riskFrameworkOptionsDoc+listArgNote)),
			mcp.WithString("triggersBenefit", mcp.Description(riskFrameworkOptionsDoc+listArgNote)),
			mcp.WithString("vectorsBenefit", mcp.Description(riskFrameworkOptionsDoc+listArgNote)),
			mcp.WithString("framingHarm", mcp.Description("Harm framing question. Empty clears it.")),
			mcp.WithString("framingBenefit", mcp.Description("Benefit framing question. Empty clears it.")),
			mcp.WithString("labels", mcp.Description("Console wording keyed by label name, a JSON object; replaced whole, {} clears it.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Update project risk framework",
		h.riskFrameworkUpdate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_risk_framework_delete",
			mcp.WithDescription(
				"Delete a custom risk framework from a draft project. Refused while any scenario names its "+
					"handle: move or delete those scenarios first."+noUndeleteNote+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("riskFrameworkID", mcp.Required(), mcp.Description("Risk framework ID as a string.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Delete project risk framework",
		h.riskFrameworkDelete,
	)
}

// --- members ---

func (h *projectHandler) registerMemberTools() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_member_lookup",
			mcp.WithDescription(
				"List the members of a project — the people an owner can be picked from. Each item is a user ID, "+
					"name, email and the roles the person holds on the project (one person can hold several). "+
					"Membership is shared by every revision of a project, so any revision's ID gives the same list. "+
					"Call this before setting 'ownerID' on a policy or a sensitive-data entry, and use a member's "+
					"userID; members are added in the console's Setup stage, not by a tool. Pages are cut per role, "+
					"so a person can appear on two pages with part of their roles on each: merge by userID.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description("Project ID as a string: any revision of the project.")),
			mcp.WithString("role", mcp.Description("Filter: project-owner, builder, governance-owner, executive-authority or data-protection-officer.")),
			mcp.WithString("limit", mcp.Description("Maximum role assignments, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup project member",
		h.memberLookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_member_role_lookup",
			mcp.WithDescription(
				"List a project's six roles with what each may do and who holds it. Each role carries "+
					"'capabilities' (in effect on this project), 'defaults', 'customised' and 'holders'. Capabilities "+
					"are read, edit, request and grant per area: a stage (setup, context, build, govern, manage, comply) "+
					"or a section of one ('build.dataLayer'), which otherwise inherits its stage. organisation-owner is "+
					"implicit — its holders are the organisation's super-admins — and has every capability. A person's "+
					"capabilities are the union of their roles'. Roles are shared by every revision of a project and "+
					"changed in the console's Setup stage, not by a tool.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description("Project ID as a string: any revision of the project.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup project member role",
		h.memberRoleLookup,
	)
}
