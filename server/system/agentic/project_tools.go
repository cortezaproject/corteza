package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// Project tools. A project is a governed application walked through six
// stages; its build lives in the compose namespace created with it. Claude may
// change only a draft revision, and approving, publishing and branching a new
// revision stay in the console — there are no tools for them.
//
// This file holds declarations only. Implementations are in project_handler.go,
// in the same order.

func (h *projectHandler) register() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_lookup",
			mcp.WithDescription(
				"Look up a project — a governed application with its own namespace, policies, sensitive-data "+
					"register and risk scenarios — or list projects. Provide 'projectID' or 'handle' to fetch one, "+
					"which returns its status, revision, approval status and the 'namespaceID' its modules, pages, "+
					"automations, agents and chatbots are built in. Omit both to list, which returns a compact row "+
					"per revision. A project is a revision chain: 'draft' is the one revision that can still change, "+
					"'active' is the published one. Only a draft may be changed through these tools. "+
					"A project is not a project task, feature or incident — those are separate families.",
			),
			mcp.WithString("projectID", mcp.Description("Project ID as a string, to prevent precision loss. Omit (with 'handle') to list instead.")),
			mcp.WithString("handle", mcp.Description("Project handle, to fetch one project by it. Most projects have none; prefer projectID.")),
			mcp.WithString("query", mcp.Description("List filter: matches the project's name or handle.")),
			mcp.WithString("status", mcp.Description("List filter: only revisions in this status — draft, active, deprecated, archived, suspended.")),
			mcp.WithBoolean("headsOnly", mcp.Description("List one row per revision chain: its newest revision, which is the draft whenever one exists.")),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupConfiguring, hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup project",
		h.lookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_create",
			mcp.WithDescription(
				"Create a project: a new draft governed application, with its own compose namespace created "+
					"alongside it. Takes a name and a description only — every other setting is made in the console. "+
					"The result carries 'namespaceID': build the project's modules, pages, automations, agents and "+
					"chatbots inside that namespace, never in a new one. Read the project_setup skill first "+
					"(system_skill_lookup {\"skill\": \"project_setup\"}) — it is the order a project is built in. "+
					"Approving and publishing a project are human actions in the console and have no tool.",
			),
			mcp.WithString("name", mcp.Required(), mcp.Description("Display name of the project.")),
			mcp.WithString("description", mcp.Description("What the application does and for whom, in a paragraph.")),
			mcp.WithString("handle", mcp.Description("Optional unique handle, lower-case letters, digits, '-' and '_'. Also becomes the namespace slug.")),
			hmcp.InGroup(hmcp.GroupConfiguring, hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Create project",
		h.create,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_update",
			mcp.WithDescription(
				"Change a draft project's name or description. Omit a field to leave it unchanged. "+
					"Refused for any project that is not a draft: a published ('active') revision is changed by "+
					"its owner creating a new revision in the console, and Claude writes only to that draft. "+
					"Status, approval and namespace cannot be changed here.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description("ID of the draft project, as a string.")),
			mcp.WithString("name", mcp.Description("New display name. Cannot be emptied.")),
			mcp.WithString("description", mcp.Description("New description. Empty clears it.")),
			hmcp.InGroup(hmcp.GroupConfiguring, hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Update project",
		h.update,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_status",
			mcp.WithDescription(
				"Show how far a project has got: one entry per stage, in the console's order — setup, "+
					"context (Policies and Risk), build, govern, manage, comply — each with its console 'url', "+
					"counts of what exists ('items'), what is still 'missing' in plain words, and the 'next' step. "+
					"Build counts the modules, pages and charts in the project's namespace and the automations, "+
					"agents, chatbots and roles linked to this revision; manage counts open items across every "+
					"revision. A stage the product stores nothing for yet reports 'available': false rather than "+
					"zeros. The top-level 'next' is the single step to take now. Call it when resuming work on a "+
					"project or before telling the user it is ready. Counts only — use the lookup tools for the "+
					"records themselves.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description("ID of the project revision, as a string.")),
			hmcp.InGroup(hmcp.GroupConfiguring, hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Project status",
		h.status,
	)

	h.registerRecords()
}
