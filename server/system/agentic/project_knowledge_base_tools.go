package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/system/agentic/labelargs"
	"github.com/mark3labs/mcp-go/mcp"
)

// Project knowledge bases: what a project's agents answer from. Each one
// belongs to one project version and holds files and web pages (its sources,
// project_knowledge_source_tools.go) and names modules of that version's
// namespace whose records it searches; an agent of the project lists it in
// behavior.knowledgeBases.
// There is no global knowledge base tool family: a knowledge base outside a
// project is managed in the admin.
//
// This file holds declarations only. Implementations are in
// project_knowledge_base_handler.go, in the same order.

const kbModulesDoc = `JSON array of the project modules whose records the knowledge base searches. ` +
	`Each entry is a module ID (as a string) or handle, or {"module": "ticket", "fields": ["subject","body"]} naming the text fields ` +
	`(String, Email, Url or Select) a search matches and shows: ["customer", {"module":"ticket","fields":["subject","body"]}]. ` +
	`A module listed without fields is recorded but not searched. Records are searched as the person asking, so a record or field ` +
	`they cannot read is never found. A module of another namespace cannot be named. ` +
	`On update, omit to keep the list; a list sent replaces it whole, fields included, and [] clears it.`

const kbAutoRetrieveDoc = `When true, the passages that best match each message are given to an agent using the knowledge base ` +
	`before it answers, as well as through its search tool. Default false.`

func (h *projectHandler) registerKnowledgeBases() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_knowledge_base_lookup",
			mcp.WithDescription(
				"Look up one of a project's knowledge bases, or list them. A knowledge base is what an agent naming "+
					"it in behavior.knowledgeBases answers from: files and web pages (system_project_knowledge_source_lookup "+
					"lists them), the records of project modules it searches, and a free-text description. Provide "+
					"'knowledgeBase' (an ID or handle) to fetch one with its modules and their searched fields; omit it "+
					"to list, one compact row each. Deleted ones are "+
					"hidden unless 'includeDeleted' is set, which is how to find the ID for "+
					"system_project_knowledge_base_undelete. Reads work on any version; each version has its own copies.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDParam)),
			mcp.WithString("knowledgeBase", mcp.Description("Knowledge base ID as a string, or handle. Omit to list instead.")),
			mcp.WithString("query", mcp.Description("List filter: matches the title or handle.")),
			mcp.WithBoolean("includeDeleted", mcp.Description("Include deleted knowledge bases alongside live ones.")),
			mcp.WithString(labelargs.Arg, mcp.Description(labelargs.FilterDoc)),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup project knowledge base",
		h.knowledgeBaseLookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_knowledge_base_create",
			mcp.WithDescription(
				"Create a knowledge base in a draft project: a title, a description and the project modules whose "+
					"records it searches. Add files and web pages with system_project_knowledge_source_create. It does "+
					"nothing on its own — an agent uses it once its ID is in the agent's behavior.knowledgeBases "+
					"(system_project_agent_create or system_project_agent_update), and a project agent may name only its "+
					"own project's knowledge bases or global ones. Module refs and field names come from "+
					"system_project_module_lookup. Refused unless the project is a draft.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDParam)),
			mcp.WithString("title", mcp.Required(), mcp.Description("Title, shown to people and given to the agent as the heading of this context.")),
			mcp.WithString("handle", mcp.Description("Optional handle, unique in the project: lower-case letters, digits, '-' and '_'.")),
			mcp.WithString("description", mcp.Description("Free text the agent is given verbatim: what the data means, how it is used, terms of art.")),
			mcp.WithString("modules", mcp.Description(kbModulesDoc)),
			mcp.WithBoolean("autoRetrieve", mcp.Description(kbAutoRetrieveDoc)),
			mcp.WithString(labelargs.Arg, mcp.Description(labelargs.Doc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Create project knowledge base",
		h.knowledgeBaseCreate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_knowledge_base_update",
			mcp.WithDescription(
				"Change a knowledge base of a draft project. Only the arguments sent change: omit a field to keep "+
					"it, send an empty description to clear it; 'modules' replaces the whole list, fields included. "+
					"Every agent naming the knowledge base uses the change on its next run. Refused unless the project is a draft. "+
					"Read it first with system_project_knowledge_base_lookup.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDParam)),
			mcp.WithString("knowledgeBase", mcp.Required(), mcp.Description("Knowledge base ID as a string, or handle.")),
			mcp.WithString("title", mcp.Description("New title. Cannot be emptied.")),
			mcp.WithString("handle", mcp.Description("New handle. Empty clears it.")),
			mcp.WithString("description", mcp.Description("New description. Empty clears it.")),
			mcp.WithString("modules", mcp.Description(kbModulesDoc)),
			mcp.WithBoolean("autoRetrieve", mcp.Description(kbAutoRetrieveDoc+" Omit to keep it.")),
			mcp.WithString(labelargs.Arg, mcp.Description(labelargs.Doc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
			toolkit.WithUpdatedAt(),
		),
		"Update project knowledge base",
		h.knowledgeBaseUpdate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_knowledge_base_delete",
			mcp.WithDescription(
				"Delete a knowledge base of a draft project. Agents naming it keep the ID in behavior.knowledgeBases "+
					"but no longer search it, so remove it from them too (system_project_agent_update). The "+
					"delete is soft: system_project_knowledge_base_undelete brings it back. Refused unless the project "+
					"is a draft.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDParam)),
			mcp.WithString("knowledgeBase", mcp.Required(), mcp.Description("Knowledge base ID as a string, or handle.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Delete project knowledge base",
		h.knowledgeBaseDelete,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_knowledge_base_undelete",
			mcp.WithDescription(
				"Restore a deleted knowledge base of a draft project. Find its ID with "+
					"system_project_knowledge_base_lookup and 'includeDeleted'. Agents that still name it search it "+
					"again. Refused unless the project is a draft.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDParam)),
			mcp.WithString("knowledgeBase", mcp.Required(), mcp.Description("ID of the deleted knowledge base, as a string.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Undelete project knowledge base",
		h.knowledgeBaseUndelete,
	)

	h.registerKnowledgeSources()
}
