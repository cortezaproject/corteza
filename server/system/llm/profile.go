package llm

import (
	"encoding/json"
	"strings"
)

// Wire APIs an adapter speaks.
const (
	APIAnthropicMessages = "anthropic-messages"
	APIOpenAIResponses   = "openai-responses"
	APIOpenAIChat        = "openai-chat"
)

// Profile is what the harness knows about one model on one provider: which API
// to speak and which of that API's features to use.
//
// The catalogue below is the shipped default; a provider's config.profile
// overrides any field by its JSON name.
type Profile struct {
	API string `json:"api"`

	// SendTemperature is false for models that reject sampling parameters.
	SendTemperature bool `json:"sendTemperature"`

	// MaxOutput is the output cap sent when the agent sets none; 0 sends none
	// where the API allows it.
	MaxOutput int `json:"maxOutput"`

	// Thinking turns on the model's own reasoning: "adaptive" (Anthropic),
	// "reasoning" (OpenAI Responses), or "" for none.
	Thinking string `json:"thinking"`

	// Effort is the reasoning effort sent with Thinking; "" leaves the model's
	// default.
	Effort string `json:"effort"`

	// Caching is how prompt caching is driven: "explicit" places cache
	// breakpoints, "key" sends a cache routing key, "" relies on the provider.
	Caching string `json:"caching"`

	// NativeToolSearch defers tool definitions to the provider's own tool
	// search; otherwise the runtime loads tools itself.
	NativeToolSearch bool `json:"nativeToolSearch"`

	// UpfrontTools is how many tool definitions are sent before the rest are
	// deferred.
	UpfrontTools int `json:"upfrontTools"`

	// StreamUsage asks an OpenAI-compatible stream to end with token usage.
	// Some compatible servers reject the option.
	StreamUsage bool `json:"streamUsage"`

	// RepairToolInput coerces tool arguments to their schema before a call
	// runs: numbers sent as strings, objects sent as JSON text.
	RepairToolInput bool `json:"repairToolInput"`

	// Fallbacks is the server-side refusal fallback mode ("default"), for the
	// models that support it.
	Fallbacks string `json:"fallbacks"`

	// ContextWindow is the most input the model takes, in tokens. Near it the
	// conversation is compacted.
	ContextWindow int `json:"contextWindow"`

	// NativeCompaction lets the provider compact the conversation itself;
	// otherwise the runtime summarises older turns.
	NativeCompaction bool `json:"nativeCompaction"`

	// OutputWeight, CacheReadWeight and CacheWriteWeight are what an output
	// token, a token read from the prompt cache and a token written to it cost
	// against one fresh input token. The conversation budget counts tokens at
	// these rates.
	OutputWeight     float64 `json:"outputWeight"`
	CacheReadWeight  float64 `json:"cacheReadWeight"`
	CacheWriteWeight float64 `json:"cacheWriteWeight"`
}

type profileRule struct {
	provider string
	prefixes []string
	profile  Profile
}

var (
	anthropicCurrent = Profile{
		API:              APIAnthropicMessages,
		MaxOutput:        32000,
		Thinking:         "adaptive",
		Caching:          "explicit",
		NativeToolSearch: true,
		UpfrontTools:     20,
		RepairToolInput:  true,
		ContextWindow:    1000000,
		NativeCompaction: true,
		OutputWeight:     5,
		CacheReadWeight:  0.1,
		CacheWriteWeight: 1.25,
	}

	anthropicLegacy = Profile{
		API:              APIAnthropicMessages,
		SendTemperature:  true,
		MaxOutput:        8192,
		Caching:          "explicit",
		UpfrontTools:     20,
		RepairToolInput:  true,
		ContextWindow:    200000,
		OutputWeight:     5,
		CacheReadWeight:  0.1,
		CacheWriteWeight: 1.25,
	}

	openaiReasoning = Profile{
		API:              APIOpenAIResponses,
		MaxOutput:        32000,
		Thinking:         "reasoning",
		Caching:          "key",
		UpfrontTools:     20,
		RepairToolInput:  true,
		ContextWindow:    128000,
		OutputWeight:     6,
		CacheReadWeight:  0.1,
		CacheWriteWeight: 1,
	}

	openaiClassic = Profile{
		API:              APIOpenAIResponses,
		SendTemperature:  true,
		MaxOutput:        16000,
		Caching:          "key",
		UpfrontTools:     20,
		RepairToolInput:  true,
		ContextWindow:    128000,
		OutputWeight:     4,
		CacheReadWeight:  0.25,
		CacheWriteWeight: 1,
	}

	compatible = Profile{
		API:              APIOpenAIChat,
		SendTemperature:  true,
		UpfrontTools:     20,
		StreamUsage:      true,
		RepairToolInput:  true,
		ContextWindow:    32000,
		OutputWeight:     4,
		CacheReadWeight:  0.1,
		CacheWriteWeight: 1.25,
	}

	mistral = Profile{
		API:              APIOpenAIChat,
		SendTemperature:  true,
		Caching:          "key",
		UpfrontTools:     20,
		RepairToolInput:  true,
		ContextWindow:    128000,
		OutputWeight:     3,
		CacheReadWeight:  0.1,
		CacheWriteWeight: 1,
	}
)

// profileRules are matched in order; the first provider and model-prefix match
// wins, and an empty prefix list matches any model of that provider.
var profileRules = []profileRule{
	{provider: "anthropic", prefixes: []string{"claude-fable-5-1"}, profile: withCacheRead(withFallbacks(anthropicCurrent), 0.025)},
	{provider: "anthropic", prefixes: []string{"claude-opus-5-5"}, profile: withCacheRead(withFallbacks(anthropicCurrent), 0.05)},
	{provider: "anthropic", prefixes: []string{"claude-opus-5", "claude-sonnet-5-5"}, profile: withFallbacks(anthropicCurrent)},
	{provider: "anthropic", prefixes: []string{"claude-fable-5", "claude-mythos", "claude-sonnet-5", "claude-haiku-5", "claude-opus-4-8", "claude-opus-4-7", "claude-opus-4-6", "claude-sonnet-4-6"}, profile: anthropicCurrent},
	{provider: "anthropic", profile: anthropicLegacy},
	{provider: "openai", prefixes: []string{"gpt-5", "o1", "o3", "o4"}, profile: openaiReasoning},
	{provider: "openai", profile: openaiClassic},
	{provider: "mistral", profile: mistral},
}

// recommendedModels are what an agent runs on when neither it nor its provider
// names a model — the case for every agent @Human ships.
var recommendedModels = map[string]string{
	"anthropic": "claude-sonnet-5-5",
	"openai":    "gpt-5.4",
	"mistral":   "zai-glm-5-3",
}

// RecommendedModel is the model @Human uses for a provider kind when nothing
// names one; "" for a kind it has no recommendation for.
func RecommendedModel(provider string) string {
	return recommendedModels[provider]
}

func withFallbacks(p Profile) Profile {
	p.Fallbacks = "default"
	return p
}

// withCacheRead is p for a model whose cache reads are priced apart from its
// line's.
func withCacheRead(p Profile, weight float64) Profile {
	p.CacheReadWeight = weight
	return p
}

// ResolveProfile is the profile for a model on a provider kind, with the
// provider's own overrides applied.
func ResolveProfile(provider, model string, overrides map[string]any) Profile {
	p := compatible
	for _, r := range profileRules {
		if r.provider != provider {
			continue
		}
		if len(r.prefixes) == 0 || hasAnyPrefix(model, r.prefixes) {
			p = r.profile
			break
		}
	}

	if len(overrides) > 0 {
		// Overrides are a partial profile by JSON name; decoding them over the
		// resolved one leaves every field they do not name as it was.
		if raw, err := json.Marshal(overrides); err == nil {
			_ = json.Unmarshal(raw, &p)
		}
	}

	return p
}

func hasAnyPrefix(s string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

// effortLevels map an agent's effort choice to the levels the reasoning APIs
// take; "" leaves the profile's.
var effortLevels = map[string]string{
	"quick":    "low",
	"balanced": "medium",
	"thorough": "high",
}

// withEffort applies an agent's effort choice to a profile that reasons.
func withEffort(p Profile, effort string) Profile {
	if level, ok := effortLevels[effort]; ok && p.Thinking != "" {
		p.Effort = level
	}
	return p
}
