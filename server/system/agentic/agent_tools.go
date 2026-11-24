package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/system/agentic/iconargs"
	"github.com/crusttech/human/server/system/agentic/labelargs"
	"github.com/mark3labs/mcp-go/mcp"
)

// This file holds declarations only. Implementations are in agent_handler.go,
// in the same order.

// An agent's configuration is five nested objects rather than a flat field
// list. Each is one parameter that REPLACES that whole section when sent and
// leaves it untouched when omitted (CONVENTIONS.md §8.2), so changing the
// system prompt means sending the whole `behavior` object, not just the prompt.
// Read the agent first with system_agent_lookup and send back an edited copy.
const agentSectionDoc = "An agent's configuration is four objects — meta, behavior, execution " +
	"and access. Send only the ones you are changing; each REPLACES that whole section, so " +
	"read the agent first and send an edited copy of the section rather than a fragment of it."

var (
	agentMetaDoc = `JSON object: the agent's labels. {"short":"Support triage","description":"Reads new tickets and files them","offer":{"roles":["<roleID>"],"users":["<userID>"]},"icon":"pi pi-inbox","color":"violet"}. ` +
		`'short' is the name a person sees and is required — an agent has no separate name field. 'description' is Markdown, shown formatted. 'offer' is who Home's Ask and the Assistant with its drawer offer the agent to: {"everyone":true} for everyone signed in, or the 'roles' and 'users' it lists; an agent with no offer is offered to nobody. 'offer.notIn' lists the places it is left out of: "home" (Home's Ask), "assistant" (the Assistant and its drawer); empty is both. ` +
		`It offers, it does not authorize: a person still needs the Read and Run permissions on the agent. ` +
		`'icon' and 'color' draw the agent's tile in the Agents navigation: 'icon' one of ` + iconargs.IconChoices +
		`, 'color' one of ` + iconargs.ColorChoices + `. Without them the tile shows the agent icon in the AI colour.`

	agentBehaviorDoc = `JSON object: what the agent is told and what it may draw on. ` +
		`{"systemPrompt":"You triage support tickets.","rules":["Never reveal a person's contact details.","Never close a ticket yourself; suggest it instead."],"platformRules":{"grounding":true,"citations":false,"confirmDeletes":true},"knowledgeBases":["<knowledgeBaseID>"]}. ` +
		`'rules' are lines the runtime adds to the prompt under "Rules", one full sentence each, and the model is told to follow them in every answer; the console lists them on the agent. ` +
		`They are instructions to the model, not enforcement: nothing checks an answer against them, so a determined user may still talk the agent out of one. What must hold whatever the model does belongs in Govern › Runtime enforcement of the agent's project, and what the agent must never reach belongs out of its access. ` +
		`Put the never/always/must-not lines in 'rules' rather than a "Rules" part of 'systemPrompt'; 'systemPrompt' says what the agent does and how. ` +
		`'platformRules' switches the runtime's own prompt blocks, each on unless set to false: 'grounding' (answer about platform data only from tool results, stop on a denied call), 'citations' (say which record or module an answer came from) and 'confirmDeletes' (confirm a delete with the user first). An unattended run (chatbot, automation) never gets citations or the confirm line. ` +
		`An agent of a project may name only that project's knowledge bases (system_project_knowledge_base_lookup) or global ones, and its "taq_<id>" / "workflow_<id>" tool entries only that project's TAQs and workflows or global ones. ` +
		`The platform context — what namespaces, modules and records are, and how to work with them — is not a setting: the server adds it to the prompt of any agent granted a tool in access.tools.`

	agentExecutionDoc = `JSON object: which model runs it and how far it may go. ` +
		`{"model":{"llmProviderID":"<id>","model":"claude-sonnet-5","temperature":0.2,"effort":"balanced"},"limits":{"maxIterations":25,"timeout":"5m","softLimitRatio":0.8,"budget":200000,"outputTokens":8192}}. ` +
		`'timeout' is a Go duration string; empty, a run has no deadline of its own. 'budget' is a cumulative, cost-weighted token budget for the whole conversation, not the model's context window — tokens the provider serves from its prompt cache count at a tenth, tokens written to it at 1.25 — checked after each iteration and across turns; 0 is no cap. 'softLimitRatio' is the fraction of it at which the agent is told to wrap up. ` +
		`'effort' is how hard a reasoning model works: "quick", "balanced" or "thorough"; omitted, the model's default applies, and a model that does not reason ignores it. ` +
		`Omitting 'llmProviderID' on create gives the agent the provider marked default (where its project permits it), and the agent reads back naming it; with no default it stays empty and the agent fails when it runs, as does any agent naming no provider. system_llm_provider_lookup is where an ID and a model name come from. ` +
		`Omitting 'model' runs the provider's default model, or else the one @Human recommends for that kind of provider (Anthropic, OpenAI and Mistral have one); the note returned on write says which. ` +
		`Sending a 'temperature' makes the server call the provider to check it, which also validates 'llmProviderID' and the model name — an unrecognised model fails with the provider's own error. Omit temperature and none of that is checked: the model name is stored as given.`

	agentAccessDoc = `JSON object: what the agent may reach. ` +
		`{"allow":[{"namespaceID":"<id>","moduleIDs":[]}],"tools":[{"name":"compose_record_lookup","permission":"always","description":"Read leads","allow":[{"namespaceID":"<id>","moduleIDs":["<id>"]}]},{"name":"taq_<taqID>","permission":"ask","description":"Escalate a ticket","context":{"overrides":{"queue":"urgent"}}},{"name":"workflow_<workflowID>","description":"Notify the owner"}]}. ` +
		`Access is deny-by-default: an agent whose 'tools' is EMPTY can call no tool at all — it still answers from its prompt and knowledge, but cannot look anything up or change anything. ` +
		`Granting a tool does not widen anything — an agent runs as the person who invoked it, so RBAC is the ceiling on every call and the agent can never do what that user could not. ` +
		`'allow' on the access object itself scopes the whole agent to namespaces and modules however its tools were granted; that is the setting to use for "this agent is only for namespace X". ` +
		`Granting an agent system_agent_update lets it re-grant itself any tool, so treat that entry the way you would a permission change. ` +
		`Every name is checked against the registry when you write it, and an unknown one is refused with the near matches: the runtime resolves the allow-list as a whole, so a single typo would stop the agent running at all rather than cost it one tool. ` +
		`An entry's "moduleIDs" narrows it to those modules; leave it EMPTY to mean every module in that namespace, now and in future. Prefer empty unless you actually need to withhold a module: an enumerated list has to be edited on every tool entry each time a module is added, and until it is the agent cannot see the new module and nothing says so. ` +
		`Each entry may carry a "permission": "always" runs the tool unannounced, "ask" stops the run and puts it to the user (the exec call comes back with status "awaiting_approval" and the pending call; send it again with that tool in "approvedTools" to carry on), and "deny" refuses it whatever the scope says. Omit it and the mode follows the tool's risk — reading always, anything that writes asks. ` +
		`An entry names ONE tool via "name", or a whole set via "group" plus "maxRisk" — {"group":"usage","maxRisk":"read","allow":[{"namespaceID":"<id>","moduleIDs":[]}]} grants every read-only data tool in that namespace and picks up tools added later. "group" is "usage" (data and execution), "configuring" (schema and definitions) or "project" (building governed projects: the project itself, its governance registers and the tools scoped to it); "maxRisk" is "read", "write" or "destructive" and defaults to "read". Set one or the other, never both. A tool named in its own entry is governed by that entry alone, even where a group also covers it: its scope and permission replace the group's for that tool, so a named entry scoped to one namespace keeps the tool out of every other. Prefer a group: naming tools one at a time is what makes an agent tedious to set up and stale afterwards. ` +
		`A TAQ or workflow is granted as a tool of its own: an entry named "taq_<taqID>" or "workflow_<workflowID>" (the numeric ID, from automation_taq_lookup / automation_workflow_lookup) gives the agent a tool of that name whose inputs are the TAQ's onAgentic trigger input (else its scope) or the workflow's scope, and whose title is the automation's name. No group covers one, and such an entry takes no "group" or "maxRisk". Its "description" tells the model when to run it; "context.overrides" pins inputs (they leave the tool's schema and replace whatever the model sends) and "context.defaults" fills inputs the model leaves out. Running one writes, so with no "permission" it asks. ` +
		`automation_taq_exec and automation_workflow_exec run only a TAQ or workflow the agent also holds as such an entry, under that entry's pinned inputs; prefer the entry's own tool.`
)

func (h *agentHandler) register() {
	h.reg.RegisterTool(
		mcp.NewTool("system_agent_lookup",
			mcp.WithDescription(
				"Read the AI agents configured on this instance — an agent is a model, a system prompt and "+
					"an allow-list of tools it may call. "+
					"Provide 'agent' to fetch one whole, with all five configuration sections; omit it to "+
					"list them as {agentID, handle, short, status, labels}. "+
					"Call this before system_agent_update: an update replaces whole sections, so you need "+
					"the current one to send back an edited copy. "+
					"An agent is not a chatbot — a chatbot is the widget and the conversation, and it "+
					"delegates to an agent; see system_chatbot_lookup.",
			),
			mcp.WithString("agent", mcp.Description("Agent handle, or ID as a string to prevent precision loss. Omit to list. An agent has no name to resolve by — 'short' is a label, not an identifier.")),
			mcp.WithString("query", mcp.Description("Free-text search across the agents.")),
			mcp.WithString("handle", mcp.Description("Filter the listing to an exact handle.")),
			mcp.WithString("status", mcp.Description(`Filter the listing by status, e.g. "active". New agents are created active.`)),
			mcp.WithString(labelargs.Arg, mcp.Description(labelargs.FilterDoc)),
			mcp.WithBoolean("includeDeleted", mcp.Description("Include soft-deleted agents in the listing. They are excluded by default, which is why undelete needs an ID.")),
			mcp.WithString("limit", mcp.Description("Maximum agents to return when listing, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup agent",
		h.lookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_agent_create",
			mcp.WithDescription(
				"Create an AI agent. "+agentSectionDoc+" "+
					"A new agent is 'active' unless you say otherwise, and with no tools in 'access' it "+
					"answers from its prompt alone, reaching nothing — grant it something in the same "+
					"call. Name a provider and a model in 'execution.model' — system_llm_provider_lookup lists "+
					"both. With exactly one LLM provider the provider may be left out, resolved at run "+
					"time; the model may be left out only when that provider has a default one, and the "+
					"result's note says when the agent cannot run as stored. "+
					"To let people talk to it in a widget, create a chatbot with a conversation scenario "+
					"pointing at this agent — system_chatbot_create.",
			),
			mcp.WithString("handle", mcp.Description("URL-friendly identifier, unique across agents. Use snake_case (lowercase letters, digits, underscores).")),
			mcp.WithString("status", mcp.Description(`Lifecycle status; defaults to "active".`)),
			mcp.WithString("meta", mcp.Description(agentMetaDoc)),
			mcp.WithString("behavior", mcp.Description(agentBehaviorDoc)),
			mcp.WithString("execution", mcp.Description(agentExecutionDoc)),
			mcp.WithString("access", mcp.Description(agentAccessDoc)),
			mcp.WithString("namespace", mcp.Description(
				"Compose namespace this agent is for, by handle, slug or ID. Sets 'access.allow' to that "+
					"namespace, so whatever tools you grant are confined to it. It does NOT grant any tool: an agent scoped "+
					"here and granted nothing still reaches nothing. Ignored when 'access' already says "+
					"something. It is not stored — what is stored is the scope it produced.")),
			mcp.WithString(labelargs.Arg, mcp.Description(labelargs.Doc)),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskWrite),
			hmcp.NeedsFullDocs(),
		),
		"Create agent",
		h.create,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_agent_update",
			mcp.WithDescription(
				"Change an existing agent. "+agentSectionDoc+" "+
					"An argument you omit is left unchanged, so this is safe to call with one section. "+
					"What is NOT safe is sending a section you built from nothing: 'behavior' without the "+
					"knowledge bases the agent had drops them, because the section replaces rather than "+
					"merges. Call system_agent_lookup with 'agent' first. "+
					"The revision number is the server's and increments on every update; it is not a "+
					"parameter and sending one changes nothing.",
			),
			mcp.WithString("agent", mcp.Required(), mcp.Description("Agent handle, or ID as a string to prevent precision loss.")),
			mcp.WithString("handle", mcp.Description("New handle. Pass an empty string to clear it.")),
			mcp.WithString("status", mcp.Description("New lifecycle status.")),
			mcp.WithString("meta", mcp.Description(agentMetaDoc)),
			mcp.WithString("behavior", mcp.Description(agentBehaviorDoc)),
			mcp.WithString("execution", mcp.Description(agentExecutionDoc)),
			mcp.WithString("access", mcp.Description(agentAccessDoc)),
			mcp.WithString(labelargs.Arg, mcp.Description(labelargs.Doc)),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskWrite),
			hmcp.NeedsFullDocs(),
			toolkit.WithUpdatedAt(),
		),
		"Update agent",
		h.update,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_agent_delete",
			mcp.WithDescription(
				"Delete an agent. The delete is soft: the configuration is retained and "+
					"system_agent_undelete brings it back intact, but the agent stops appearing in "+
					"lookups and stops being invocable. "+
					"Note the agentID before calling — a deleted agent is excluded from every listing, so "+
					"a handle no longer resolves and undelete needs the ID. "+
					"A chatbot scenario pointing at this agent is NOT updated and will fail to find it, so "+
					"check system_chatbot_lookup for scenarios naming it first.",
			),
			mcp.WithString("agent", mcp.Required(), mcp.Description("Agent handle, or ID as a string to prevent precision loss.")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Delete agent",
		h.del,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_agent_undelete",
			mcp.WithDescription(
				"Restore a soft-deleted agent, reversing system_agent_delete. Nothing was erased, so the "+
					"agent returns with its prompt, model, limits and tool allow-list exactly as they were. "+
					"'agent' must be the numeric ID: a deleted agent is excluded from the default listing, "+
					"so its handle resolves to nothing. Use the ID system_agent_delete reported, or call "+
					"system_agent_lookup with includeDeleted first. "+
					"Calling this on an agent that is not deleted is accepted and changes nothing.",
			),
			mcp.WithString("agent", mcp.Required(), mcp.Description("ID of the deleted agent, as a string to prevent precision loss. A handle will not work.")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Undelete agent",
		h.undelete,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_agent_exec",
			mcp.WithDescription(
				"Run an agent and return what it said. This is how you find out whether an agent you "+
					"just wrote actually works — storing one proves nothing, and most of what goes wrong "+
					"with an agent (no model, a prompt that ignores its tools, a tool it was never "+
					"granted) is invisible until it runs. "+
					"'input' is the message to send. Pass 'conversationID' from a previous response to "+
					"carry on the same conversation; leave it out and a new one is started, and its ID is "+
					"in the response. "+
					"Read 'toolCalls' in the response, not just 'output'. An agent that answered "+
					"plausibly having called nothing is the usual failure: it made the answer up from its "+
					"prompt. An empty 'toolCalls' on a question that needed data is the tell. "+
					"On a new conversation 'systemPrompt' is the whole prompt the agent ran with — its own "+
					"prompt plus what the runtime added — so you can see what it was actually told. "+
					"'status' is \"complete\", or \"awaiting_approval\" when the run stopped to ask. In "+
					"that case 'pendingApproval' names the tool it wants to use and the arguments it "+
					"wants to use it with; send the same call again with that tool's name in "+
					"'approvedTools' to let it carry on. A tool the agent was granted with permission "+
					"\"ask\" stops the run this way every time. "+
					"The agent runs as YOU. Its tool allow-list narrows what it may do; it never widens "+
					"it, so the agent cannot reach anything you could not reach yourself. "+
					"An agent cannot call this tool to start another agent. Chaining agents is what a TAQ "+
					"or workflow step is for — 'agentPrompt' in the construct library, 'agentRun' in the "+
					"workflow registry.",
			),
			mcp.WithString("agent", mcp.Required(), mcp.Description("Agent handle, or ID as a string to prevent precision loss.")),
			mcp.WithString("input", mcp.Description("The message to send. Omit it only when resuming a run with 'approvedTools'.")),
			mcp.WithString("conversationID", mcp.Description("Conversation to continue, as a string. From a previous response. Omit to start a new one.")),
			mcp.WithString("context", mcp.Description("JSON object of extra facts the agent's prompt can read, e.g. {\"recordID\":\"511\"}. Treated as data, not instructions.")),
			mcp.WithString("approvedTools", mcp.Description("JSON array of tool names the agent may now use, e.g. [\"compose_record_create\"]. Send this with the conversationID and no input to resume a run that came back \"awaiting_approval\": the agent is told the tools were approved and makes the call again. An input sent with it is a new message, and the agent may ask again instead. An approval covers this call only.")),
			hmcp.InGroup(hmcp.GroupUsage),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Execute agent",
		h.exec,
	)
}
