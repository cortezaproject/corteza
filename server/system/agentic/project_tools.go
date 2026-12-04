package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/system/agentic/iconargs"
	"github.com/crusttech/human/server/system/agentic/labelargs"
	"github.com/mark3labs/mcp-go/mcp"
)

// Project tools. A project is a governed application walked through six
// stages; its build lives in the compose namespace created with it. Claude may
// change only a draft revision, except for what every version shares (members,
// their role matrices, end-user membership), and approving, publishing and
// branching a new revision stay in the console — there are no tools for them.
//
// This file holds declarations only. Implementations are in project_handler.go,
// in the same order.

func (h *projectHandler) register() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_lookup",
			mcp.WithDescription(
				"Look up a project — a governed application with its own namespace, policies, sensitive-data "+
					"register and risk scenarios — or list projects. Provide 'projectID' or 'handle' to fetch one, "+
					"which returns its revision status, revision, icon, colour and the 'namespaceID' its "+
					"modules, pages, automations, agents and chatbots are built in. Omit both to list, which returns "+
					"a compact row per revision. A project is a revision chain: 'draft' is the one revision that can "+
					"still change, 'active' is the published one; set 'chain' with a project to list its versions. "+
					"Only a draft may be changed through these tools. 'status' here is only which version this is: "+
					"asked for a project's status or progress, find it here, then call system_project_status for its "+
					"stages, what is missing and its approval gates. "+
					"A project is not a Manage request — an incident, feature request, task and the like are system_project_request_*.",
			),
			mcp.WithString("projectID", mcp.Description("Project ID as a string, to prevent precision loss. Omit (with 'handle') to list instead.")),
			mcp.WithString("handle", mcp.Description("Project handle, to fetch one project by it. Most projects have none; prefer projectID.")),
			mcp.WithString("query", mcp.Description("List filter: matches the project's name or handle.")),
			mcp.WithString("status", mcp.Description("List filter: only revisions in this status — draft, active, deprecated, archived, suspended.")),
			mcp.WithBoolean("headsOnly", mcp.Description("List one row per revision chain: its newest revision, which is the draft whenever one exists.")),
			mcp.WithBoolean("chain", mcp.Description("With 'projectID' or 'handle': list every version of that project instead, oldest first, archived ones included — which one is the draft, which is live. The other list filters do not apply.")),
			mcp.WithString(labelargs.Arg, mcp.Description(labelargs.FilterDoc)),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupProject, hmcp.GroupSitePromotion),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup project",
		h.lookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_create",
			mcp.WithDescription(
				"Create a project: a new draft governed application, with its own compose namespace created "+
					"alongside it, and you as its first member (project-owner). Takes a name, a description, and the icon "+
					"and colour of its tile; approval gates, providers and connections are set in the console. "+
					"Build everything for it with the system_project_<kind>_* tools, which take this project's ID — "+
					"never the generic compose, agent, chatbot, knowledge base, role or automation tools. Read the "+
					"project_setup skill first (system_skill_lookup {\"skill\": \"project_setup\"}) — it is the order a "+
					"project is built in. Approving a project and signing its approval gates are human actions in "+
					"the console and have no tool; system_project_publish publishes a draft once every gate is signed.",
			),
			mcp.WithString("name", mcp.Required(), mcp.Description("Display name of the project.")),
			mcp.WithString("description", mcp.Description("What the application does and for whom, in a paragraph. Markdown, shown formatted.")),
			mcp.WithString("handle", mcp.Description("Optional unique handle, lower-case letters, digits, '-' and '_'. Also becomes the namespace slug, which a draft version carries as <handle>-revN. Omitted, it is derived from the name (numbered when taken).")),
			mcp.WithString("icon", mcp.Enum(iconargs.Icons...), mcp.Description("Icon of the project's tile. Left out, the project has none.")),
			mcp.WithString("color", mcp.Enum(iconargs.Colors...), mcp.Description("Colour of the project's tile. Left out, the project has none.")),
			mcp.WithString(labelargs.Arg, mcp.Description(labelargs.Doc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Create project",
		h.create,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_update",
			mcp.WithDescription(
				"Change a draft project's name, description, icon or colour. Omit a field to leave it unchanged. "+
					"Refused for any project that is not a draft: a published ('active') revision is changed by "+
					"its owner creating a new revision in the console, and these tools write only to that draft. "+
					"Status, approval and namespace cannot be changed here.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description("ID of the draft project, as a string.")),
			mcp.WithString("name", mcp.Description("New display name. Cannot be emptied.")),
			mcp.WithString("description", mcp.Description("New description. Markdown, shown formatted. Empty clears it.")),
			mcp.WithString("icon", mcp.Enum(iconargs.Icons...), mcp.Description("New icon of the project's tile.")),
			mcp.WithString("color", mcp.Enum(iconargs.Colors...), mcp.Description("New colour of the project's tile.")),
			mcp.WithString(labelargs.Arg, mcp.Description(labelargs.Doc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
			toolkit.WithUpdatedAt(),
		),
		"Update project",
		h.update,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_status",
			mcp.WithDescription(
				"A project's status: how far it has got, the answer whenever someone asks for the status or progress "+
					"of a project. One entry per stage, in the console's order — setup, "+
					"context (Policies and Risk), build, govern, manage, comply — each with its console 'url', "+
					"counts of what exists ('items'), what is still 'missing' in plain words, and the 'next' step. "+
					"Setup counts the members; build counts the modules, pages and charts in the project's namespace, "+
					"the automations, workflows, knowledge bases, agents, chatbots, custom apps and end-user roles "+
					"linked to this revision and the end-users holding those roles; manage counts open items across every "+
					"revision. A stage the product stores nothing for yet reports 'available': false rather than "+
					"zeros. The top-level 'next' is the single step to take now. A stage's 'gate' is the state of its "+
					"approval gate and 'sectionGates' those of gates on one of its sections (not-requested, awaiting, "+
					"signed, sent-back, lapsed); 'gates' tallies them and says whether the version is 'ready' to "+
					"publish. Gates you may not read are left out. Call it when resuming work on a "+
					"project or before telling the user it is ready. Counts only — use the lookup tools for the "+
					"records themselves.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description("ID of the project revision, as a string.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
			hmcp.WithUI(uiProjectStatus),
		),
		"Project status",
		h.status,
	)

	h.registerRecords()
	h.registerRequestTools()
	h.registerSubmissionTools()
	h.registerGovernance()
	h.registerMembers()
	h.registerGates()
	h.registerPublish()
	h.registerApprovals()
	h.registerEvents()
	h.registerKnowledgeBases()
	h.registerEndUsers()
	h.registerEndUserNotice()
	h.registerAuthClients()
	h.registerExternalForms()
	h.registerPwas()
	h.registerCdns()
	h.registerConnections()
	h.registerMcpSessions()
	h.registerPermissions()
	h.registerApplications()
}
