package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/system/agentic/iconargs"
	"github.com/mark3labs/mcp-go/mcp"
)

// Project record tools: the records of a project's Policies and Risk stage —
// policies, the sensitive-data register, risk frameworks and the risk
// scenarios written under them — and the Govern stage's knowledge register and
// DPIA processes. Owners are picked from the member list
// (project_member_tools.go).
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
		"creating a new revision in the console, and these tools write only to that draft."

	mergeNote = " Only the arguments you send change; every other field, list included, keeps its stored value."

	noUndeleteNote = " The delete is soft, but there is no undelete tool: treat it as final and confirm with the user first."
)

func (h *projectHandler) registerRecords() {
	h.registerPolicyTools()
	h.registerSensitiveDataTools()
	h.registerKnowledgeRegisterTools()
	h.registerAiSystemTools()
	h.registerRuntimeEnforcementTools()
	h.registerMonitoringRuleTools()
	h.registerDpiaTools()
	h.registerRiskScenarioTools()
	h.registerRiskFrameworkTools()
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
				"Create a policy in a draft project. Write 'text' policies: the body drafted as numbered "+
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
			mcp.WithString("icon", mcp.Description(iconargs.IconDoc)),
			mcp.WithString("color", mcp.Description(iconargs.ColorDoc)),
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
			mcp.WithString("icon", mcp.Description(iconargs.IconDoc)),
			mcp.WithString("color", mcp.Description(iconargs.ColorDoc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
			toolkit.WithUpdatedAt(),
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
					"form.",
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
			mcp.WithString("description", mcp.Description("What the data consists of. Markdown, shown formatted.")),
			mcp.WithString("purpose", mcp.Description("Why the application holds it. Markdown, shown formatted.")),
			mcp.WithString("source", mcp.Description("Where it comes from.")),
			mcp.WithString("reviewedAt", mcp.Description("When the entry was last reviewed, RFC3339.")),
			mcp.WithString("locations", mcp.Description(sensitiveDataLocationsDoc+listArgNote)),
			mcp.WithString("roles", mcp.Description("Roles that may access it, as a list of names."+listArgNote)),
			mcp.WithString("retention", mcp.Description("How long it is kept.")),
			mcp.WithString("deletion", mcp.Description("How it is removed: scheduled-hard-delete, archive-then-delete, secure-overwrite, anonymise, provider-deletion or manual.")),
			mcp.WithString("controls", mcp.Description("What protects it, as a list, e.g. [\"Encrypted at rest\",\"Access logged\"]."+listArgNote)),
			mcp.WithString("recipients", mcp.Description("Who it is shared with, as a list."+listArgNote)),
			mcp.WithString("countries", mcp.Description("Where it goes, as a list of country names or codes."+listArgNote)),
			mcp.WithString("icon", mcp.Description(iconargs.IconDoc)),
			mcp.WithString("color", mcp.Description(iconargs.ColorDoc)),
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
			mcp.WithString("description", mcp.Description("What the data consists of. Markdown, shown formatted. Empty clears it.")),
			mcp.WithString("purpose", mcp.Description("Why it is held. Markdown, shown formatted. Empty clears it.")),
			mcp.WithString("source", mcp.Description("Where it comes from. Empty clears it.")),
			mcp.WithString("reviewedAt", mcp.Description("Last review time, RFC3339. Empty clears it.")),
			mcp.WithString("locations", mcp.Description(sensitiveDataLocationsDoc+listArgNote)),
			mcp.WithString("roles", mcp.Description("Roles that may access it."+listArgNote)),
			mcp.WithString("retention", mcp.Description("How long it is kept. Empty clears it.")),
			mcp.WithString("deletion", mcp.Description("How it is removed: scheduled-hard-delete, archive-then-delete, secure-overwrite, anonymise, provider-deletion or manual. Empty clears it.")),
			mcp.WithString("controls", mcp.Description("What protects it."+listArgNote)),
			mcp.WithString("recipients", mcp.Description("Who it is shared with."+listArgNote)),
			mcp.WithString("countries", mcp.Description("Where it goes."+listArgNote)),
			mcp.WithString("icon", mcp.Description(iconargs.IconDoc)),
			mcp.WithString("color", mcp.Description(iconargs.ColorDoc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
			toolkit.WithUpdatedAt(),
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

// --- DPIA processes ---

const (
	dpiaResourcesDoc = "The project resources the processing runs on, as \"<kind>/<id>\" references, e.g. " +
		"[\"corteza::compose:module/<id>\",\"corteza::system:agent/<id>\"]. Kinds: corteza::compose:module, " +
		"corteza::compose:page, corteza::compose:chart, corteza::automation:ng-automation, corteza::automation:workflow, " +
		"corteza::system:agent, corteza::system:chatbot, corteza::system:configured-connection, corteza::system:knowledge-base."

	dpiaScreeningDoc = " The screening (GDPR Art. 35) is five answers, and the result is worked out from them — " +
		"out-of-scope, exempt, required, recommended or not-required, empty while unsettled; it is never sent. " +
		"Ask the user each answer rather than inferring it."

	dpiaPdCatsDoc = "Categories of personal data processed: identity (identity and contact details), ids (online " +
		"identifiers and device data), location, financial (financial and transaction data), employment (employment " +
		"and education records), media (images, audio, video), behaviour (behavioural, usage and preference data), " +
		"children (data about children), special (Art. 9 special category), criminal (Art. 10), or [\"none\"] when no " +
		"personal data is processed, which ends the screening as out-of-scope."
	dpiaMandDoc = "Art. 35(3) cases that always need a DPIA: a (systematic, extensive evaluation with legal or similar " +
		"effects), b (large-scale special-category or criminal data), c (large-scale systematic monitoring of a public " +
		"area), or [\"none\"]."
	dpiaListDoc = "Whether the processing is on the supervisory authority's Art. 35(4) list: yes or no."
	dpiaCritDoc = "The EDPB WP248 criteria that apply, \"1\" to \"9\" (1 evaluation or scoring, 2 automated decisions " +
		"with legal effect, 3 systematic monitoring, 4 sensitive data, 5 large scale, 6 matched or combined datasets, " +
		"7 vulnerable data subjects, 8 innovative technology, 9 prevents exercising a right), or [\"none\"]. Two or more " +
		"require a DPIA; one recommends it."
	dpiaExemptDoc = "Asked only when the criteria alone require a DPIA: list5 (on the authority's Art. 35(5) list of " +
		"exempt processing), law (Art. 35(10) legal basis with an assessment already made), similar (a DPIA of " +
		"similar processing covers it), or none."
)

func (h *projectHandler) registerDpiaTools() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_dpia_lookup",
			mcp.WithDescription(
				"Look up a project's DPIA processes (Govern › DPIA) — one processing operation of personal data for "+
					"one purpose each, screened for whether it needs a GDPR data protection impact assessment. Provide "+
					"'dpiaID' to fetch one in full (purpose, subjects, resources, screening answers); omit it to list "+
					"the project's processes with their results.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("dpiaID", mcp.Description("DPIA process ID as a string. Omit to list instead.")),
			mcp.WithString("result", mcp.Description("List filter: out-of-scope, exempt, required, recommended or not-required.")),
			mcp.WithString("query", mcp.Description("List filter: matches the name.")),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup project DPIA process",
		h.dpiaLookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_dpia_create",
			mcp.WithDescription(
				"Add a DPIA process to a draft project: one processing operation of personal data for one purpose, "+
					"the resources it runs on, its lawful basis and its screening answers."+dpiaScreeningDoc+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("name", mcp.Required(), mcp.Description("What the processing is, e.g. \"Claims triage\".")),
			mcp.WithString("purpose", mcp.Description("Why the personal data is processed. Markdown, shown formatted.")),
			mcp.WithString("subjects", mcp.Description("Whose personal data it is, e.g. \"Claimants\".")),
			mcp.WithString("basis", mcp.Description("GDPR Art. 6(1) lawful basis: a (consent), b (contract), c (legal obligation), d (vital interests), e (public task) or f (legitimate interests).")),
			mcp.WithString("resources", mcp.Description(dpiaResourcesDoc+listArgNote)),
			mcp.WithString("pdCats", mcp.Description(dpiaPdCatsDoc+listArgNote)),
			mcp.WithString("mand", mcp.Description(dpiaMandDoc+listArgNote)),
			mcp.WithString("list", mcp.Description(dpiaListDoc)),
			mcp.WithString("crit", mcp.Description(dpiaCritDoc+listArgNote)),
			mcp.WithString("exempt", mcp.Description(dpiaExemptDoc)),
			mcp.WithString("icon", mcp.Description(iconargs.IconDoc)),
			mcp.WithString("color", mcp.Description(iconargs.ColorDoc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Create project DPIA process",
		h.dpiaCreate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_dpia_update",
			mcp.WithDescription(
				"Change a DPIA process of a draft project."+mergeNote+" Vocabularies as in system_project_dpia_create: "+
					"basis a|b|c|d|e|f, pdCats identity|ids|location|financial|employment|media|behaviour|children|special|criminal|none, "+
					"mand a|b|c|none, list yes|no, crit 1-9|none, exempt list5|law|similar|none."+dpiaScreeningDoc+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("dpiaID", mcp.Required(), mcp.Description("DPIA process ID as a string.")),
			mcp.WithString("name", mcp.Description("New name. Cannot be emptied.")),
			mcp.WithString("purpose", mcp.Description("Why the personal data is processed. Markdown, shown formatted. Empty clears it.")),
			mcp.WithString("subjects", mcp.Description("Whose personal data it is. Empty clears it.")),
			mcp.WithString("basis", mcp.Description("Lawful basis a, b, c, d, e or f. Empty clears it.")),
			mcp.WithString("resources", mcp.Description(dpiaResourcesDoc+listArgNote)),
			mcp.WithString("pdCats", mcp.Description(dpiaPdCatsDoc+listArgNote)),
			mcp.WithString("mand", mcp.Description(dpiaMandDoc+listArgNote)),
			mcp.WithString("list", mcp.Description(dpiaListDoc+" Empty clears it.")),
			mcp.WithString("crit", mcp.Description(dpiaCritDoc+listArgNote)),
			mcp.WithString("exempt", mcp.Description(dpiaExemptDoc+" Empty clears it.")),
			mcp.WithString("icon", mcp.Description(iconargs.IconDoc)),
			mcp.WithString("color", mcp.Description(iconargs.ColorDoc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
			toolkit.WithUpdatedAt(),
		),
		"Update project DPIA process",
		h.dpiaUpdate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_dpia_delete",
			mcp.WithDescription(
				"Remove a DPIA process from a draft project."+noUndeleteNote+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("dpiaID", mcp.Required(), mcp.Description("DPIA process ID as a string.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Delete project DPIA process",
		h.dpiaDelete,
	)
}

// --- knowledge register ---

const knowledgeRegisterReviewsDoc = "The reviews of the knowledge base, planned or done: [{\"id\":\"r1\",\"title\":\"Content accuracy, Q3\",\"type\":\"content-accuracy\",\"frequency\":\"quarterly\",\"scope\":\"…\",\"reviewerID\":\"<user ID>\",\"status\":\"open\",\"due\":\"2026-12-01T00:00:00Z\",\"approverID\":\"\",\"revision\":\"v1.0\",\"backlog\":[\"…\"]}]. " +
	"Types: content-accuracy, bias-fairness, data-protection, security, regulatory-conformity, performance. " +
	"Frequencies: monthly, quarterly, six-monthly, annually, on-change. Statuses: open, in-progress, blocked, complete."

func (h *projectHandler) registerKnowledgeRegisterTools() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_knowledge_register_lookup",
			mcp.WithDescription(
				"Look up a project's knowledge register (Govern › Knowledge Bases) — the governance record of each "+
					"knowledge base the application retrieves from: the modules it is built on, its provenance, "+
					"owner, lifecycle status and reviews. Provide 'knowledgeRegisterID' to fetch one entry in full; "+
					"omit it to list the project's entries in a compact form. This is the governance record, not "+
					"the Build knowledge base an agent answers from (system_project_knowledge_base_*); an entry "+
					"may be bound to one through 'knowledgeBaseID'.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("knowledgeRegisterID", mcp.Description("Register entry ID as a string. Omit to list instead.")),
			mcp.WithString("status", mcp.Description("List filter: draft, approved, archived or deprecated.")),
			mcp.WithString("intendedUse", mcp.Description("List filter: informational, decision-support or automated-decision.")),
			mcp.WithString("knowledgeBaseID", mcp.Description("List filter: the Build knowledge base an entry governs, as a string.")),
			mcp.WithString("ownerID", mcp.Description("List filter: owner's user ID, as a string.")),
			mcp.WithString("query", mcp.Description("List filter: matches the name.")),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup project knowledge register",
		h.knowledgeRegisterLookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_knowledge_register_create",
			mcp.WithDescription(
				"Add an entry to a draft project's knowledge register: one knowledge base the application "+
					"retrieves from, the modules it is built on, where its material comes from, who owns it and how "+
					"it is reviewed. Status starts at 'draft'. Ask the user for provenance, ownership and review "+
					"plans rather than inventing them."+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("name", mcp.Required(), mcp.Description("What the knowledge base is, e.g. \"Supplier policy library\".")),
			mcp.WithString("status", mcp.Description("draft (default), approved, archived or deprecated.")),
			mcp.WithString("intendedUse", mcp.Description("informational, decision-support or automated-decision.")),
			mcp.WithString("knowledgeBaseID", mcp.Description("ID of the Build knowledge base this entry governs, as a string; one of this project's own. Omit for material held outside Build.")),
			mcp.WithString("ownerID", mcp.Description(ownerArgDoc)),
			mcp.WithString("moduleIDs", mcp.Description("IDs of the modules the knowledge base is built on, as a list of strings; an AI system that includes one of them reaches this entry."+listArgNote)),
			mcp.WithString("docTypes", mcp.Description("Document types stored, e.g. \"contracts, policies, FAQs\".")),
			mcp.WithString("thirdParty", mcp.Description("Whether a third-party connection feeds it: yes or no.")),
			mcp.WithString("thirdPartyCategory", mcp.Description("The third party's AI system category: high, limited, prohibited, minimal or not-applicable.")),
			mcp.WithString("provenance", mcp.Description("Where the material originates.")),
			mcp.WithString("createdOn", mcp.Description("When the material was created, RFC3339.")),
			mcp.WithString("updatedOn", mcp.Description("When the material was last updated, RFC3339.")),
			mcp.WithString("importDates", mcp.Description("When material was imported, as a list of RFC3339 timestamps."+listArgNote)),
			mcp.WithString("country", mcp.Description("Country the material is held in or governed by.")),
			mcp.WithString("businessUnit", mcp.Description("Business unit responsible, e.g. \"Customer Operations\".")),
			mcp.WithString("legalDomain", mcp.Description("Legal domain, e.g. \"EU GDPR, EU AI Act\".")),
			mcp.WithString("languages", mcp.Description("Languages of the material, as a list."+listArgNote)),
			mcp.WithString("notes", mcp.Description("Anything a reviewer should know. Markdown, shown formatted.")),
			mcp.WithString("reviews", mcp.Description(knowledgeRegisterReviewsDoc+listArgNote)),
			mcp.WithString("icon", mcp.Description(iconargs.IconDoc)),
			mcp.WithString("color", mcp.Description(iconargs.ColorDoc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Create project knowledge register entry",
		h.knowledgeRegisterCreate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_knowledge_register_update",
			mcp.WithDescription(
				"Change an entry of a draft project's knowledge register."+mergeNote+" Vocabularies: status "+
					"draft|approved|archived|deprecated, intendedUse informational|decision-support|automated-decision, "+
					"thirdParty yes|no, thirdPartyCategory high|limited|prohibited|minimal|not-applicable."+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("knowledgeRegisterID", mcp.Required(), mcp.Description("Register entry ID as a string.")),
			mcp.WithString("name", mcp.Description("New name. Cannot be emptied.")),
			mcp.WithString("status", mcp.Description("draft, approved, archived or deprecated.")),
			mcp.WithString("intendedUse", mcp.Description("New intended use. Empty clears it.")),
			mcp.WithString("knowledgeBaseID", mcp.Description("The Build knowledge base this entry governs, as a string. Empty unbinds it.")),
			mcp.WithString("ownerID", mcp.Description(ownerArgDoc)),
			mcp.WithString("moduleIDs", mcp.Description("IDs of the modules the knowledge base is built on."+listArgNote)),
			mcp.WithString("docTypes", mcp.Description("Document types stored. Empty clears it.")),
			mcp.WithString("thirdParty", mcp.Description("yes or no. Empty clears the answer.")),
			mcp.WithString("thirdPartyCategory", mcp.Description("high, limited, prohibited, minimal or not-applicable. Empty clears it.")),
			mcp.WithString("provenance", mcp.Description("Where the material originates. Empty clears it.")),
			mcp.WithString("createdOn", mcp.Description("Creation time of the material, RFC3339. Empty clears it.")),
			mcp.WithString("updatedOn", mcp.Description("Last update of the material, RFC3339. Empty clears it.")),
			mcp.WithString("importDates", mcp.Description("Import timestamps, RFC3339."+listArgNote)),
			mcp.WithString("country", mcp.Description("Country. Empty clears it.")),
			mcp.WithString("businessUnit", mcp.Description("Business unit. Empty clears it.")),
			mcp.WithString("legalDomain", mcp.Description("Legal domain. Empty clears it.")),
			mcp.WithString("languages", mcp.Description("Languages of the material."+listArgNote)),
			mcp.WithString("notes", mcp.Description("Reviewer notes. Markdown, shown formatted. Empty clears it.")),
			mcp.WithString("reviews", mcp.Description(knowledgeRegisterReviewsDoc+listArgNote)),
			mcp.WithString("icon", mcp.Description(iconargs.IconDoc)),
			mcp.WithString("color", mcp.Description(iconargs.ColorDoc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
			toolkit.WithUpdatedAt(),
		),
		"Update project knowledge register entry",
		h.knowledgeRegisterUpdate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_knowledge_register_delete",
			mcp.WithDescription(
				"Remove an entry from a draft project's knowledge register."+noUndeleteNote+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("knowledgeRegisterID", mcp.Required(), mcp.Description("Register entry ID as a string.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Delete project knowledge register entry",
		h.knowledgeRegisterDelete,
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
			mcp.WithString("aiSystemID", mcp.Description("List filter: only scenarios linked to this AI system, ID as a string; scenarios linked to none, which apply to every system, are left out.")),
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
			mcp.WithString("aiSystemIDs", mcp.Description("The project AI systems the scenario is considered against, as ID strings. None means every system, current and future."+listArgNote)),
			mcp.WithString("description", mcp.Description("What happens, to whom, and how. Markdown, shown formatted.")),
			mcp.WithString("triggerTypes", mcp.Description("What sets it off — the framework's harm triggers, or benefit enablers for a benefit."+riskScenarioOptionsNote+listArgNote)),
			mcp.WithString("triggerDescription", mcp.Description("The trigger in prose. Markdown, shown formatted.")),
			mcp.WithString("impactedParties", mcp.Description("Who is affected — the framework's parties."+riskScenarioOptionsNote+listArgNote)),
			mcp.WithString("vulnerableGroups", mcp.Description(riskScenarioGroupsDoc+riskScenarioOptionsNote+listArgNote)),
			mcp.WithString("vulnerableGroupsNotes", mcp.Description("Why those groups are exposed. Markdown, shown formatted.")),
			mcp.WithString("rights", mcp.Description(riskScenarioRightsDoc+riskScenarioOptionsNote+listArgNote)),
			mcp.WithString("harmVectors", mcp.Description("How it reaches people — the framework's harm vectors, or benefit vectors for a benefit."+riskScenarioOptionsNote+listArgNote)),
			mcp.WithString("harmVectorsDescription", mcp.Description("The vectors in prose. Markdown, shown formatted.")),
			mcp.WithString("icon", mcp.Description(iconargs.IconDoc)),
			mcp.WithString("color", mcp.Description(iconargs.ColorDoc)),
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
			mcp.WithString("aiSystemIDs", mcp.Description("The project AI systems the scenario is considered against, as ID strings. None means every system, current and future."+listArgNote)),
			mcp.WithString("description", mcp.Description("What happens, to whom, and how. Markdown, shown formatted. Empty clears it.")),
			mcp.WithString("triggerTypes", mcp.Description("Triggers, or benefit enablers."+riskScenarioOptionsNote+listArgNote)),
			mcp.WithString("triggerDescription", mcp.Description("The trigger in prose. Markdown, shown formatted. Empty clears it.")),
			mcp.WithString("impactedParties", mcp.Description("Who is affected."+riskScenarioOptionsNote+listArgNote)),
			mcp.WithString("vulnerableGroups", mcp.Description(riskScenarioGroupsDoc+riskScenarioOptionsNote+listArgNote)),
			mcp.WithString("vulnerableGroupsNotes", mcp.Description("Why those groups are exposed. Markdown, shown formatted. Empty clears it.")),
			mcp.WithString("rights", mcp.Description(riskScenarioRightsDoc+riskScenarioOptionsNote+listArgNote)),
			mcp.WithString("harmVectors", mcp.Description("Harm vectors, or benefit vectors."+riskScenarioOptionsNote+listArgNote)),
			mcp.WithString("harmVectorsDescription", mcp.Description("The vectors in prose. Markdown, shown formatted. Empty clears it.")),
			mcp.WithString("icon", mcp.Description(iconargs.IconDoc)),
			mcp.WithString("color", mcp.Description(iconargs.ColorDoc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
			toolkit.WithUpdatedAt(),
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
			mcp.WithString("projectID", mcp.Description(projectIDArgDoc+" Not needed with handle \"rights\".")),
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
					"scenarios name it, and a list sent cannot drop or rename an option a scenario holds — the "+
					"refusal names each scenario and value to change first."+draftRuleNote,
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
			toolkit.WithUpdatedAt(),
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

// --- runtime enforcement ---

const runtimeEnforcementTargetDoc = "An agent or chatbot that is part of the chosen AI system (aiSystemID), as a string; " +
	"take it from system_project_agent_lookup or system_project_chatbot_lookup. Send one of agentID or chatbotID; empty clears it."

const (
	runtimeEnforcementStageDoc = "Which part of each turn is checked. output (default): the agent's reply, before anyone sees it; " +
		"input: what the user sends, before the model does; toolCall: each tool call the agent makes, before it runs; " +
		"toolResult: what each tool returns, before the model reads it."
	runtimeEnforcementKindDoc = "What it checks for. terms (default): the keywords in 'terms'; regex: the regular expressions in " +
		"'patterns'; pii: the personal data the 'detectors' find; classifier: an unsafe verdict of the Llama Guard in 'classifierProviderID'."
	runtimeEnforcementActionDoc = "What a match does. block (default): a message or reply is withheld and the notice shown, a " +
		"tool call is refused, a tool result is withheld from the model; redact: the matched text is replaced with [redacted] " +
		"and the turn goes on (not on a tool call, nor with a classifier); flag: the hit is only logged; rephrase (output " +
		"only): the agent is asked once to answer without the match, and a second hit blocks."
	runtimeEnforcementPatternsDoc   = "Kind regex: RE2 regular expressions, one per item, case-sensitive unless they start with (?i)."
	runtimeEnforcementDetectorsDoc  = "Kind pii: any of email, phone, iban (checksum-validated), card (Luhn-validated)."
	runtimeEnforcementClassifierDoc = "Kind classifier: the LLM provider set up as a Llama Guard, as a string, from system_llm_provider_lookup. " +
		"Unreachable, a block classifier blocks; any other lets the turn through."
	runtimeEnforcementCategoriesDoc = "Kind classifier: the Llama Guard categories that count, e.g. violent_crimes, privacy, hate; " +
		"empty counts any unsafe verdict."
)

func (h *projectHandler) registerRuntimeEnforcementTools() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_runtime_enforcement_lookup",
			mcp.WithDescription(
				"Look up a project's runtime enforcements (Govern › Runtime Enforcement). Each is one check on "+
					"one agent or chatbot at one stage of its turns — what the user sends, the tool calls it makes, "+
					"what the tools return, or its reply — for terms, regular expressions, personal data or a "+
					"classifier's verdict; a match is blocked, redacted, flagged or (replies only) rephrased, and "+
					"every hit is logged under the enforcement. Provide 'runtimeEnforcementID' to fetch one in full, "+
					"with what it checks for and how often it has fired; omit it to list the project's "+
					"enforcements in a compact form.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("runtimeEnforcementID", mcp.Description("Runtime enforcement ID as a string. Omit to list instead.")),
			mcp.WithString("status", mcp.Description("List filter: active, draft or paused.")),
			mcp.WithString("aiSystemID", mcp.Description("List filter: the AI system, as a string.")),
			mcp.WithString("riskScenarioID", mcp.Description("List filter: the risk scenario, as a string.")),
			mcp.WithString("query", mcp.Description("List filter: matches the title.")),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup project runtime enforcements",
		h.runtimeEnforcementLookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_runtime_enforcement_create",
			mcp.WithDescription(
				"Add a runtime enforcement to a draft project: what one agent or chatbot is checked for, at "+
					"which stage of its turns, what happens on a match, and the risk scenario it mitigates. It "+
					"starts as a draft and checks nothing until its status is active. Ask the user for the terms "+
					"or patterns rather than inventing them. Resolve the agent with system_project_agent_lookup or "+
					"the chatbot with system_project_chatbot_lookup, and the scenario with "+
					"system_project_risk_scenario_lookup."+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("title", mcp.Required(), mcp.Description("What the enforcement prevents, e.g. \"Personal data in agent replies\"; hits are logged under it.")),
			mcp.WithString("status", mcp.Description("draft (default), active or paused. Only an active enforcement checks anything; active needs agentID or chatbotID and what its kind checks for.")),
			mcp.WithString("stage", mcp.Description(runtimeEnforcementStageDoc)),
			mcp.WithString("kind", mcp.Description(runtimeEnforcementKindDoc)),
			mcp.WithString("action", mcp.Description(runtimeEnforcementActionDoc)),
			mcp.WithString("matching", mcp.Description("Kind terms only. stem (default): plurals, tenses and hyphenated forms of each term match too; exact: only the phrase as written.")),
			mcp.WithString("aiSystemID", mcp.Description("The AI system the checked agent or chatbot belongs to, as a string: one of the project's own, from system_project_ai_system_lookup, or recorded first with system_project_ai_system_create.")),
			mcp.WithString("agentID", mcp.Description(runtimeEnforcementTargetDoc)),
			mcp.WithString("chatbotID", mcp.Description(runtimeEnforcementTargetDoc)),
			mcp.WithString("riskScenarioID", mcp.Description("The risk scenario it mitigates, as a string; one of this project's own.")),
			mcp.WithString("ownerID", mcp.Description(ownerArgDoc)),
			mcp.WithString("terms", mcp.Description("Kind terms: keywords or key phrases, one per item, matched case-insensitively on whole words."+listArgNote)),
			mcp.WithString("patterns", mcp.Description(runtimeEnforcementPatternsDoc+listArgNote)),
			mcp.WithString("detectors", mcp.Description(runtimeEnforcementDetectorsDoc+listArgNote)),
			mcp.WithString("classifierProviderID", mcp.Description(runtimeEnforcementClassifierDoc)),
			mcp.WithString("classifierCategories", mcp.Description(runtimeEnforcementCategoriesDoc+listArgNote)),
			mcp.WithString("message", mcp.Description("Shown to the user in place of a withheld message or reply. Markdown, shown formatted. Omit for the built-in notice.")),
			mcp.WithBoolean("revealTerm", mcp.Description("Whether the message names the term that tripped. Default false: naming it discloses the blacklist.")),
			mcp.WithString("notes", mcp.Description("Why this enforcement: what would go wrong without it. Markdown, shown formatted.")),
			mcp.WithString("icon", mcp.Description(iconargs.IconDoc)),
			mcp.WithString("color", mcp.Description(iconargs.ColorDoc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Create project runtime enforcement",
		h.runtimeEnforcementCreate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_runtime_enforcement_update",
			mcp.WithDescription(
				"Change a runtime enforcement of a draft project."+mergeNote+" Vocabularies: status "+
					"active|draft|paused, stage input|toolCall|toolResult|output, kind terms|regex|pii|classifier, "+
					"action block|rephrase|redact|flag, matching stem|exact."+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("runtimeEnforcementID", mcp.Required(), mcp.Description("Runtime enforcement ID as a string.")),
			mcp.WithString("title", mcp.Description("New title. Cannot be emptied.")),
			mcp.WithString("status", mcp.Description("active, draft or paused. Active needs agentID or chatbotID and what its kind checks for.")),
			mcp.WithString("stage", mcp.Description(runtimeEnforcementStageDoc)),
			mcp.WithString("kind", mcp.Description(runtimeEnforcementKindDoc)),
			mcp.WithString("action", mcp.Description(runtimeEnforcementActionDoc)),
			mcp.WithString("matching", mcp.Description("Kind terms only: stem or exact.")),
			mcp.WithString("aiSystemID", mcp.Description("The AI system, as a string. Empty clears it, and with it the checked agent or chatbot.")),
			mcp.WithString("agentID", mcp.Description(runtimeEnforcementTargetDoc)),
			mcp.WithString("chatbotID", mcp.Description(runtimeEnforcementTargetDoc)),
			mcp.WithString("riskScenarioID", mcp.Description("The risk scenario, as a string. Empty clears it.")),
			mcp.WithString("ownerID", mcp.Description(ownerArgDoc)),
			mcp.WithString("terms", mcp.Description("Kind terms: the keywords or phrases."+listArgNote)),
			mcp.WithString("patterns", mcp.Description(runtimeEnforcementPatternsDoc+listArgNote)),
			mcp.WithString("detectors", mcp.Description(runtimeEnforcementDetectorsDoc+listArgNote)),
			mcp.WithString("classifierProviderID", mcp.Description(runtimeEnforcementClassifierDoc+" Empty clears it.")),
			mcp.WithString("classifierCategories", mcp.Description(runtimeEnforcementCategoriesDoc+listArgNote)),
			mcp.WithString("message", mcp.Description("Shown in place of a withheld message or reply. Markdown, shown formatted. Empty uses the built-in notice.")),
			mcp.WithBoolean("revealTerm", mcp.Description("Whether the message names the term that tripped.")),
			mcp.WithString("notes", mcp.Description("Why this enforcement. Markdown, shown formatted. Empty clears it.")),
			mcp.WithString("icon", mcp.Description(iconargs.IconDoc)),
			mcp.WithString("color", mcp.Description(iconargs.ColorDoc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
			toolkit.WithUpdatedAt(),
		),
		"Update project runtime enforcement",
		h.runtimeEnforcementUpdate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_runtime_enforcement_delete",
			mcp.WithDescription(
				"Remove a runtime enforcement from a draft project; its agent is no longer checked for what it "+
					"checks for."+noUndeleteNote+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("runtimeEnforcementID", mcp.Required(), mcp.Description("Runtime enforcement ID as a string.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Delete project runtime enforcement",
		h.runtimeEnforcementDelete,
	)
}

// --- monitoring rule ---

const (
	monitoringRuleStepsDoc = "The events the pattern is made of, in order: " +
		"[{\"event\":\"system:project-runtime-enforcement.trigger\",\"target\":\"corteza::system:project-runtime-enforcement/123\",\"scope\":\"blocked replies\"}]. " +
		"event is \"<resource type>.<action>\" from system_project_monitoring_rule_event_lookup. target is optional and narrows the step " +
		"to one resource of this project, as \"<kind>/<id>\": of the event's own kind, or one that holds it (a module or namespace for " +
		"a record event); omit it to match the event on any of the project's resources. A target that is later deleted stays named and " +
		"matches nothing until the step names another; the rule's attention says which step. scope says in words what the step catches."

	monitoringRuleActionsDoc = "What the rule files in Manage each time it fires, one request per action and firing, at most 20: " +
		"[{\"type\":\"incident\",\"title\":\"Bulk ticket deletion\",\"impact\":\"medium\",\"urgency\":\"high\",\"fields\":{\"severity\":\"major\"}," +
		"\"tags\":[\"ai-behaviour\"],\"dueN\":3,\"dueUnit\":\"days\",\"assigneeID\":\"123\",\"notifyUserIDs\":[\"123\"],\"notifyRoles\":[\"governance-owner\"]," +
		"\"notifyBy\":[\"app\",\"email\"],\"message\":\"Check who deleted them.\",\"everyFiring\":false}]. " +
		"type is a request type (incident, feature_request, privacy_request, task, review, issue_backlog); fields are that type's canonical " +
		"fields, as system_project_request_create takes them; impact and urgency are high, medium (default) or low, and the request's priority is what they give through the Service Desk's impact × urgency table when it is filed; an action that names only a priority (critical, high, medium or low) is given the impact and urgency that give it. tags (at most 20) are " +
		"the request's; dueN with dueUnit (hours, days or weeks) sets its due date that long after filing, dueN 0 or omitted for none. " +
		"The request is filed on the rule's version with the rule's risk scenario and that scenario's AI system, assigned to assigneeID " +
		"while they are a member, and every member named or holding a named project role (project-owner, builder, governance-owner, " +
		"executive-authority, data-protection-officer) is told with message: notifyBy is app (in @Human), email or both, app when omitted. " +
		"While a request an action filed is open, anywhere in the project's versions, the rule firing again adds the firing to it instead " +
		"of filing another and tells only its assignee; everyFiring true files a new request every time. " +
		"assigneeID and notifyUserIDs must be project members. Keep an action's id to change it; an id the rule does not have is replaced " +
		"and the action is new. The list replaces the rule's actions; [] removes them."

	monitoringRulePatternDoc = "single (default): fires every time the one event occurs; single-window: fires on the event at most " +
		"once per period; count: fires when the events occur 'count' times within the period; any-seq: fires when every step " +
		"occurs within the period, in any order; strict-seq: fires when the steps occur in exactly their order within the period."
)

func (h *projectHandler) registerMonitoringRuleTools() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_monitoring_rule_lookup",
			mcp.WithDescription(
				"Look up a project's monitoring rules (Govern › Monitoring Rules). Each is a pattern of logged events "+
					"that tells the project one of its risk scenarios is happening: while active, every event the "+
					"project's resources log is checked against it, and each time the pattern completes the rule fires "+
					"and the firing is stored under it with the events that completed it. Provide 'monitoringRuleID' to fetch one "+
					"in full, with its steps, the requests it files in Manage when it fires (actions), how often it has fired and its latest firings; add 'firingID' for one firing's "+
					"evidence; omit it to list the project's rules in a compact form. A list also names, under "+
					"uncoveredScenarios, the harm scenarios no active rule is attached to and, under unwatchedEnforcements, the "+
					"runtime enforcements no active rule watches: a rule on the enforcement trigger watches the one it names, or "+
					"every one when it names none. A draft or paused rule covers nothing until it is active, and nor does a rule with a step "+
					"naming what the project no longer has.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("monitoringRuleID", mcp.Description("Monitoring rule ID as a string. Omit to list instead.")),
			mcp.WithString("firingID", mcp.Description("With monitoringRuleID: one of the rule's firings, as a string, to read "+
				"its evidence instead of the rule: the events that completed the pattern, each as it was logged and with the "+
				"step it filled (-1 for none), the names of the people who caused them, and the AI system of the rule's scenario "+
				"(aiSystemID, aiSystem; absent for none).")),
			mcp.WithString("around", mcp.Description("With firingID: also list everything the project logged within this many "+
				"minutes either side of the firing (1-30), the rule's own events marked matched.")),
			mcp.WithString("related", mcp.Description("With firingID: also list what the AI system of the rule's scenario did within "+
				"this many minutes either side of the firing (1-30): under related.system what its other components logged, the "+
				"rule's own events left out, and under related.runs every workflow or TAQ run that touched one of its components and "+
				"logged in that window, each run whole with the events outside the window marked inside: false. "+
				"related.noAiSystem is set when the scenario names no AI system.")),
			mcp.WithString("scope", mcp.Description("With related: both (default), system for the components' own events only, or "+
				"automation for the runs only.")),
			mcp.WithString("status", mcp.Description("List filter: active, draft or paused.")),
			mcp.WithString("pattern", mcp.Description("List filter: single, single-window, count, any-seq or strict-seq.")),
			mcp.WithString("riskScenarioID", mcp.Description("List filter: the risk scenario, as a string.")),
			mcp.WithString("query", mcp.Description("List filter: matches the name.")),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup project monitoring rules",
		h.monitoringRuleLookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_monitoring_rule_event_lookup",
			mcp.WithDescription(
				"Find the events a monitoring rule step can watch: every action the platform logs, as "+
					"\"<resource type>.<action>\" with the line it logs and its severity. Search by what happened, e.g. "+
					"\"record update\" or \"enforcement trigger\", and pass the event as a step's 'event'.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("query", mcp.Description("Words that must all appear in the event name or its log line, case-insensitive. Omit to list every event.")),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup monitoring rule events",
		h.monitoringRuleEventLookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_monitoring_rule_create",
			mcp.WithDescription(
				"Add a monitoring rule to a draft project: the pattern of logged events that tells it a risk scenario "+
					"is happening. It starts as a draft and watches nothing until its status is active; an active rule "+
					"needs its risk scenario, its period and the steps its pattern takes. Resolve the scenario with "+
					"system_project_risk_scenario_lookup and each event with system_project_monitoring_rule_event_lookup. The result "+
					"of an active rule lists under attention what keeps it from firing, such as a step on a runtime enforcement "+
					"that is not active."+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("name", mcp.Required(), mcp.Description("What the rule watches for, e.g. \"Repeated blocked replies\"; firings are logged under it.")),
			mcp.WithString("status", mcp.Description("draft (default), active or paused. Only an active rule is evaluated.")),
			mcp.WithString("pattern", mcp.Description(monitoringRulePatternDoc)),
			mcp.WithString("riskScenarioID", mcp.Description("The risk scenario it watches for, as a string; one of this project's own. Needed to activate it.")),
			mcp.WithNumber("windowN", mcp.Description("The rolling period every pattern but single must complete in, counted in windowUnit. At least 1.")),
			mcp.WithString("windowUnit", mcp.Description("minutes, hours (default), days or weeks.")),
			mcp.WithNumber("count", mcp.Description("For a count: occurrences needed inside the period, at least 2.")),
			mcp.WithString("steps", mcp.Description(monitoringRuleStepsDoc+" single and single-window take one step, count one or more, a sequence two or more."+listArgNote)),
			mcp.WithString("ownerID", mcp.Description(ownerArgDoc)),
			mcp.WithString("notes", mcp.Description("What the rule is for, and what to do when it fires. Markdown, shown formatted.")),
			mcp.WithString("actions", mcp.Description(monitoringRuleActionsDoc+listArgNote)),
			mcp.WithString("icon", mcp.Description(iconargs.IconDoc)),
			mcp.WithString("color", mcp.Description(iconargs.ColorDoc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Create project monitoring rule",
		h.monitoringRuleCreate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_monitoring_rule_update",
			mcp.WithDescription(
				"Change a monitoring rule of a draft project."+mergeNote+" Vocabularies: status active|draft|paused, "+
					"pattern single|single-window|count|any-seq|strict-seq, windowUnit minutes|hours|days|weeks. Changing the "+
					"pattern, period or steps drops what the rule had counted towards its next firing. The result of an active rule "+
					"lists under attention what keeps it from firing."+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("monitoringRuleID", mcp.Required(), mcp.Description("Monitoring rule ID as a string.")),
			mcp.WithString("name", mcp.Description("New name. Cannot be emptied.")),
			mcp.WithString("status", mcp.Description("active, draft or paused.")),
			mcp.WithString("pattern", mcp.Description(monitoringRulePatternDoc)),
			mcp.WithString("riskScenarioID", mcp.Description("The risk scenario, as a string. Empty clears it.")),
			mcp.WithNumber("windowN", mcp.Description("The period, counted in windowUnit.")),
			mcp.WithString("windowUnit", mcp.Description("minutes, hours, days or weeks.")),
			mcp.WithNumber("count", mcp.Description("For a count: occurrences needed inside the period.")),
			mcp.WithString("steps", mcp.Description(monitoringRuleStepsDoc+listArgNote)),
			mcp.WithString("ownerID", mcp.Description(ownerArgDoc)),
			mcp.WithString("notes", mcp.Description("What the rule is for. Markdown, shown formatted. Empty clears it.")),
			mcp.WithString("actions", mcp.Description(monitoringRuleActionsDoc+listArgNote)),
			mcp.WithString("icon", mcp.Description(iconargs.IconDoc)),
			mcp.WithString("color", mcp.Description(iconargs.ColorDoc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
			toolkit.WithUpdatedAt(),
		),
		"Update project monitoring rule",
		h.monitoringRuleUpdate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_monitoring_rule_delete",
			mcp.WithDescription(
				"Remove a monitoring rule from a draft project; its events are no longer watched for it."+noUndeleteNote+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("monitoringRuleID", mcp.Required(), mcp.Description("Monitoring rule ID as a string.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Delete project monitoring rule",
		h.monitoringRuleDelete,
	)
}
