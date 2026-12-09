package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/system/agentic/iconargs"
	"github.com/mark3labs/mcp-go/mcp"
)

// An LLM provider is the connection to a model vendor. Its configuration can
// be read and updated here; creating one and setting its key cannot: a tool
// that accepts a credential is the mirror image of one that returns it
// (CONVENTIONS.md §8.6b), so the key stays a person's job in the admin UI.
//
// The API key itself is never in reach: it lives in a separate credential row
// and the provider carries only its ID.
//
// This file holds declarations only. The implementation is in
// llm_provider_handler.go.

func (h *llmProviderHandler) register() {
	h.reg.RegisterTool(
		mcp.NewTool("system_llm_provider_lookup",
			mcp.WithDescription(
				"List the LLM providers configured on this instance, or fetch one. A provider is the "+
					"connection to a model vendor — its type (anthropic, openai, mistral, …), its endpoint "+
					"and its default model — and it is what 'execution.model.llmProviderID' on an agent "+
					"names. "+
					"Read this before system_agent_create or system_agent_update. The ID is not guessable "+
					"and there is no other way to discover one, so an agent gets its provider from here. "+
					"The provider marked 'default' is given to a new agent that names none, once, when it "+
					"is created; an agent naming no provider fails when it runs, however many providers "+
					"there are. "+
					"Set 'models' to fetch the models the provider itself advertises: each with its 'id', "+
					"which is what 'execution.model.model' takes, and, where the vendor gives them, its "+
					"'label', 'tier', 'description', 'contextWindow' and 'maxOutput' in tokens, "+
					"'capabilities', 'aliases' (other ids that reach the same model), 'deprecated' and "+
					"'notForAgents' (the vendor says it cannot chat, or no longer serves it). That calls the vendor over the network with the "+
					"stored credential, so it is slower than the rest of this tool and fails when the "+
					"credential is wrong — which is itself worth knowing before an agent is built on it. "+
					"'models' needs a single provider named. "+
					"No response here contains an API key. A provider carries only the ID of the "+
					"credential it uses, and nothing on this surface reads a credential. "+
					"Providers are created and their keys set by a person in the admin UI; there is no "+
					"tool for either. system_llm_provider_update changes an existing provider's configuration.",
			),
			mcp.WithString("llmProvider", mcp.Description("Provider ID as a string (to prevent precision loss), or its handle. Omit to list instead.")),
			mcp.WithString("provider", mcp.Description("List only providers of this vendor type, e.g. \"anthropic\", \"openai\", \"mistral\". Ignored when 'llmProvider' is given.")),
			mcp.WithString("status", mcp.Description("List only providers in this state, typically \"active\". A provider that is not active is not eligible to run an agent. Ignored when 'llmProvider' is given.")),
			mcp.WithBoolean("models", mcp.Description("Also return the models this provider advertises, with what the vendor says about each, fetched from the vendor. Requires 'llmProvider'. Slower, and it surfaces a bad credential as an error rather than a silent failure later.")),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupConfiguring, hmcp.GroupProject, hmcp.GroupSitePromotion),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup LLM providers",
		h.lookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_llm_provider_update",
			mcp.WithDescription(
				"Update an LLM provider's configuration: its name, handle and description, its default "+
					"model, prompt URL, timeout, and whether it is the default for new agents. "+
					"Omit a field to leave it unchanged. "+
					"'timeout' is how long the provider may send nothing — before it starts answering, or "+
					"between the pieces of a streamed answer — before the call fails. A reply that keeps "+
					"streaming is never cut by it; the whole run is limited by the agent's own "+
					"'execution.limits.timeout'. Raise it when runs fail with \"LLM provider sent nothing "+
					"for …\"; empty means 10 minutes. "+
					"Saving re-checks the provider against its vendor with the stored key, and the result "+
					"carries the status that check gave and, when it is not active, 'statusReason'. "+
					"This cannot read or set the API key, and cannot change the provider kind: both are a "+
					"person's job in the admin UI.",
			),
			mcp.WithString("llmProvider", mcp.Required(), mcp.Description("Provider ID as a string (to prevent precision loss), or its handle.")),
			mcp.WithString("name", mcp.Description("New display name.")),
			mcp.WithString("handle", mcp.Description("New handle. Empty clears it.")),
			mcp.WithString("description", mcp.Description("New description. Markdown. Empty clears it.")),
			mcp.WithString("model", mcp.Description("Default model for agents that name none, e.g. \"mistral-large-latest\". Empty clears it. system_llm_provider_lookup with 'models' lists what the vendor offers.")),
			mcp.WithString("promptURL", mcp.Description("Base URL of the vendor's API, e.g. \"https://api.mistral.ai/v1\".")),
			mcp.WithString("timeout", mcp.Description("How long the provider may stay silent before a call fails: a number with a unit, e.g. \"90s\" or \"5m\". Empty means 10 minutes. A value without a unit is rejected.")),
			mcp.WithBoolean("default", mcp.Description("Make this the provider a new agent naming none is given. At most one provider is the default; setting it clears the others. A guard provider cannot be the default.")),
			mcp.WithString("icon", mcp.Description(iconargs.IconDoc)),
			mcp.WithString("color", mcp.Description(iconargs.ColorDoc)),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Update LLM provider",
		h.update,
	)
}
