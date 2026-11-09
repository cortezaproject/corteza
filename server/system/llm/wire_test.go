package llm

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"testing"

	rt "github.com/crusttech/human/server/system/agentic/runtime"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var update = flag.Bool("update", false, "rewrite the golden request files")

func temp(v float64) *float64 { return &v }

// sampleHistory is a conversation with every kind of message the runtime
// stores: a turn context, a question, an assistant turn with the provider's own
// record of it, parallel tool calls and their results, a refusal, and a reply.
func sampleHistory(nativeAPI string) []sysTypes.AiConversationMessage {
	native := map[string]string{
		APIAnthropicMessages: `[{"type":"thinking","thinking":"Look it up.","signature":"sig-1"},{"type":"text","text":"Checking."},{"type":"tool_use","id":"call_1","name":"compose_record_lookup","input":{"module":"lead"}},{"type":"tool_use","id":"call_2","name":"compose_module_lookup","input":{}}]`,
		APIOpenAIResponses:   `[{"type":"reasoning","id":"rs_1","encrypted_content":"enc-1","summary":[]},{"type":"function_call","id":"fc_1","call_id":"call_1","name":"compose_record_lookup","arguments":"{\"module\":\"lead\"}"},{"type":"function_call","id":"fc_2","call_id":"call_2","name":"compose_module_lookup","arguments":"{}"}]`,
	}[nativeAPI]

	assistant := sysTypes.AiConversationMessage{
		Role:    "assistant",
		Content: "Checking.",
		ToolCalls: []sysTypes.AiConversationToolCall{
			{CallID: "call_1", Name: "compose_record_lookup", Data: `{"module":"lead"}`},
			{CallID: "call_2", Name: "compose_module_lookup", Data: `{}`},
		},
	}
	if native != "" {
		assistant.Native = &sysTypes.AiConversationNative{API: nativeAPI, Model: "model-x", Data: native}
	}

	return []sysTypes.AiConversationMessage{
		{Role: "context", Content: "Current date and time: Friday, 2026-10-16 09:00 UTC."},
		{Role: "user", Content: "How many leads?"},
		assistant,
		{Role: "tool", ToolResults: []sysTypes.AiConversationToolResult{{CallID: "call_1", Data: `{"total":3}`}}},
		{Role: "tool", ToolResults: []sysTypes.AiConversationToolResult{{CallID: "call_2", Data: "Access denied", Error: "Access denied"}}},
		{Role: "assistant", Content: "There are 3 leads."},
	}
}

func sampleCall(api string, profile Profile) call {
	return call{
		model:       "model-x",
		profile:     profile,
		system:      "You are @Human's assistant.",
		systemTail:  "\n\n[TOKEN: CT-1]",
		history:     sampleHistory(api),
		temperature: temp(0.2),
		maxTokens:   4096,
		cacheKey:    "human-conversation-9",
		tools: []rt.Tool{
			{Name: "compose_record_lookup", Description: "Look up records.", InputSchema: map[string]any{"type": "object", "properties": map[string]any{"module": map[string]any{"type": "string"}}}},
			{Name: "compose_module_lookup", Description: "Look up modules.", Deferred: true},
		},
	}
}

func golden(t *testing.T, name string, v any) {
	t.Helper()
	got, err := json.MarshalIndent(v, "", "  ")
	require.NoError(t, err)

	path := filepath.Join("testdata", name)
	if *update {
		require.NoError(t, os.MkdirAll("testdata", 0o755))
		require.NoError(t, os.WriteFile(path, append(got, '\n'), 0o644))
	}
	want, err := os.ReadFile(path)
	require.NoError(t, err, "run with -update to write %s", path)
	assert.JSONEq(t, string(want), string(got))
}

// What each adapter sends is pinned whole: cache breakpoints, deferred tools,
// reasoning carried over, sampling parameters left out where the model refuses
// them. A change to any of it shows up here as a diff to review.
func TestRequestGoldens(t *testing.T) {
	t.Run("anthropic current", func(t *testing.T) {
		golden(t, "anthropic_current.json", anthropicRequest(sampleCall(APIAnthropicMessages, ResolveProfile("anthropic", "claude-opus-5-5", nil))))
	})
	t.Run("anthropic legacy", func(t *testing.T) {
		golden(t, "anthropic_legacy.json", anthropicRequest(sampleCall(APIAnthropicMessages, ResolveProfile("anthropic", "claude-3-5-sonnet", nil))))
	})
	t.Run("openai responses reasoning", func(t *testing.T) {
		golden(t, "openai_responses_reasoning.json", responsesRequest(sampleCall(APIOpenAIResponses, ResolveProfile("openai", "gpt-5.4", nil))))
	})
	t.Run("openai-compatible chat", func(t *testing.T) {
		golden(t, "openai_chat.json", chatRequest(sampleCall("", ResolveProfile("mistral", "mistral-large-latest", nil))))
	})
}

// stripCacheMarks removes cache breakpoints, which move forward with the
// conversation by design; everything else must stay put.
func stripCacheMarks(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, e := range x {
			if k == "cache_control" {
				continue
			}
			out[k] = stripCacheMarks(e)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = stripCacheMarks(e)
		}
		return out
	}
	return v
}

func asJSON(t *testing.T, v any) []any {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)
	var out []any
	require.NoError(t, json.Unmarshal(b, &out))
	return out
}

// A provider caches the request prefix. A turn that only adds messages must
// leave the system prompt, the tools and every earlier message exactly as the
// previous request sent them.
func TestRequestsOnlyGrowAtTheEnd(t *testing.T) {
	type build struct {
		name, api string
		profile   Profile
		req       func(call) map[string]any
		messages  string
		fixed     []string
	}
	for _, b := range []build{
		{"anthropic", APIAnthropicMessages, ResolveProfile("anthropic", "claude-opus-5-5", nil), anthropicRequest, "messages", []string{"system", "tools"}},
		{"responses", APIOpenAIResponses, ResolveProfile("openai", "gpt-5.4", nil), responsesRequest, "input", []string{"instructions", "tools"}},
		{"chat", "", ResolveProfile("mistral", "mistral-large", nil), chatRequest, "messages", []string{"tools"}},
	} {
		t.Run(b.name, func(t *testing.T) {
			before := sampleCall(b.api, b.profile)
			after := sampleCall(b.api, b.profile)
			after.history = append(after.history,
				sysTypes.AiConversationMessage{Role: "context", Content: "Current date and time: Friday, 2026-10-16 09:05 UTC."},
				sysTypes.AiConversationMessage{Role: "user", Content: "And deals?"},
			)

			r1, r2 := b.req(before), b.req(after)
			for _, k := range b.fixed {
				assert.Equal(t, stripCacheMarks(asJSON(t, []any{r1[k]})), stripCacheMarks(asJSON(t, []any{r2[k]})), k)
			}

			m1 := stripCacheMarks(asJSON(t, r1[b.messages])).([]any)
			m2 := stripCacheMarks(asJSON(t, r2[b.messages])).([]any)
			require.Greater(t, len(m2), len(m1))
			assert.Equal(t, m1, m2[:len(m1)], "earlier messages are sent exactly as before")
		})
	}
}

// Conversations of one agent differ in their canary and their messages only.
// The tools and the prompt before the canary carry the breakpoints a second
// conversation reads from cache; the canary comes after them, unmarked.
func TestAnthropicSharesThePrefixAcrossConversations(t *testing.T) {
	profile := ResolveProfile("anthropic", "claude-opus-5-5", nil)
	one, two := sampleCall(APIAnthropicMessages, profile), sampleCall(APIAnthropicMessages, profile)
	two.systemTail = "\n\n[TOKEN: CT-2]"
	two.history = two.history[:2]

	r1, r2 := anthropicRequest(one), anthropicRequest(two)
	assert.Equal(t, asJSON(t, r1["tools"]), asJSON(t, r2["tools"]), "tools, breakpoint included")

	tools := asJSON(t, r1["tools"])
	assert.Contains(t, tools[0], "cache_control", "the last tool sent in full is a breakpoint")
	for _, tool := range tools[1:] {
		assert.NotContains(t, tool, "cache_control", "deferred tools and the search tool are not")
	}

	s1, s2 := asJSON(t, r1["system"]), asJSON(t, r2["system"])
	require.Len(t, s1, 2)
	assert.Equal(t, s1[0], s2[0], "the shared prompt, breakpoint included")
	assert.Contains(t, s1[0], "cache_control")
	assert.Equal(t, map[string]any{"type": "text", "text": "\n\n[TOKEN: CT-1]"}, s1[1], "the canary follows, unmarked")
}

// A context message and the question after it are one user turn; the results
// of parallel calls are one message, as the Messages API wants them.
func TestAnthropicMergesTurnsOfOneRole(t *testing.T) {
	msgs := anthropicMessages(sampleCall(APIAnthropicMessages, ResolveProfile("anthropic", "claude-opus-5-5", nil)))
	require.Len(t, msgs, 4)

	roles := make([]string, len(msgs))
	for i, m := range msgs {
		roles[i] = m.(map[string]any)["role"].(string)
	}
	assert.Equal(t, []string{"user", "assistant", "user", "assistant"}, roles)

	results := msgs[2].(map[string]any)["content"].([]any)
	require.Len(t, results, 2)
	assert.Equal(t, true, results[1].(map[string]any)["is_error"])
}

// A turn the Messages API produced goes back verbatim, thinking signature and
// all; a turn from elsewhere is rebuilt from its text and tool calls.
func TestAnthropicReplaysItsOwnTurns(t *testing.T) {
	c := sampleCall(APIAnthropicMessages, ResolveProfile("anthropic", "claude-opus-5-5", nil))
	content := anthropicMessages(c)[1].(map[string]any)["content"].([]any)
	assert.Equal(t, "thinking", content[0].(map[string]any)["type"])
	assert.Equal(t, "sig-1", content[0].(map[string]any)["signature"])

	c = sampleCall(APIOpenAIResponses, ResolveProfile("anthropic", "claude-opus-5-5", nil))
	content = anthropicMessages(c)[1].(map[string]any)["content"].([]any)
	assert.Equal(t, "text", content[0].(map[string]any)["type"])
	assert.Equal(t, "tool_use", content[1].(map[string]any)["type"])
}

// Reasoning items are bound to the model that wrote them; another model gets
// the turn rebuilt.
func TestResponsesReplaysOnlyTheSameModel(t *testing.T) {
	c := sampleCall(APIOpenAIResponses, ResolveProfile("openai", "gpt-5.4", nil))
	assert.Equal(t, "reasoning", responsesInput(c)[2].(map[string]any)["type"])

	c.model = "gpt-5.5"
	assert.Equal(t, "assistant", responsesInput(c)[2].(map[string]any)["role"])
}

// An assistant turn with no text and no tool calls is not sent: compatible
// servers refuse it, and every later turn of the conversation with it.
func TestChatLeavesOutAnEmptyAssistantTurn(t *testing.T) {
	c := sampleCall(APIOpenAIChat, ResolveProfile("mistral", "mistral-large-latest", nil))
	c.history = []sysTypes.AiConversationMessage{
		{Role: "user", Content: "hi"},
		{Role: "assistant", Content: ""},
		{Role: "context", Content: "Please summarise."},
	}
	msgs := chatMessages(c)
	require.Len(t, msgs, 2)
	assert.Equal(t, "user", msgs[1].(map[string]any)["role"])
	assert.Equal(t, "hi\n\nPlease summarise.", msgs[1].(map[string]any)["content"])
}

func TestResolveProfile(t *testing.T) {
	cur := ResolveProfile("anthropic", "claude-opus-5-5", nil)
	assert.Equal(t, APIAnthropicMessages, cur.API)
	assert.False(t, cur.SendTemperature, "current Claude models reject temperature")
	assert.Equal(t, "adaptive", cur.Thinking)
	assert.True(t, cur.NativeToolSearch)
	assert.Equal(t, "default", cur.Fallbacks)

	assert.True(t, ResolveProfile("anthropic", "claude-3-5-sonnet-20241022", nil).SendTemperature)
	assert.Empty(t, ResolveProfile("anthropic", "claude-sonnet-4-6", nil).Fallbacks)

	assert.Equal(t, APIOpenAIResponses, ResolveProfile("openai", "gpt-5.4", nil).API)
	assert.Equal(t, APIOpenAIChat, ResolveProfile("mistral", "mistral-large", nil).API)
	assert.Equal(t, APIOpenAIChat, ResolveProfile("vllm-local", "llama", nil).API, "an unknown kind speaks the compatible API")

	over := ResolveProfile("mistral", "mistral-large", map[string]any{"streamUsage": true, "upfrontTools": 40})
	assert.True(t, over.StreamUsage)
	assert.Equal(t, 40, over.UpfrontTools)
	assert.True(t, over.RepairToolInput, "fields an override does not name keep their value")
}

func TestOutputCap(t *testing.T) {
	assert.Equal(t, 8000, outputCap(8000, ResolveProfile("anthropic", "claude-opus-5-5", nil)))
	assert.Equal(t, 32000, outputCap(0, ResolveProfile("anthropic", "claude-opus-5-5", nil)))
	assert.Equal(t, 8192, outputCap(0, Profile{API: APIAnthropicMessages}), "the Messages API needs a cap")
	assert.Equal(t, 0, outputCap(0, ResolveProfile("mistral", "mistral-large", nil)), "a compatible API gets none")
}

// The budget counts tokens at what the model's profile says they cost against
// fresh input: on Opus 5.5 a cache read at a twentieth, a write at a quarter
// more and output at five times.
func TestSpend(t *testing.T) {
	opus := ResolveProfile("anthropic", "claude-opus-5-5", nil)
	assert.Equal(t, 10+50+250+5*42, spend(rt.Usage{InputTokens: 1210, CacheReadTokens: 1000, CacheWriteTokens: 200, OutputTokens: 42}, opus))
	assert.Equal(t, 300+5*20, spend(rt.Usage{InputTokens: 300, OutputTokens: 20}, opus), "nothing cached counts in full")
}

// Each line of models is priced apart: a model priced off its line's cache
// rate, the providers' own output ratios, and an unknown provider at a typical
// ratio. A provider's profile override reprices its calls.
func TestSpendWeights(t *testing.T) {
	u := rt.Usage{InputTokens: 2000, CacheReadTokens: 1000, OutputTokens: 100}
	cases := []struct {
		provider, model string
		want            int
	}{
		{"anthropic", "claude-fable-5-1", 1000 + 25 + 500},
		{"anthropic", "claude-opus-5-5", 1000 + 50 + 500},
		{"anthropic", "claude-opus-5", 1000 + 100 + 500},
		{"anthropic", "claude-sonnet-5-5", 1000 + 100 + 500},
		{"anthropic", "claude-3-5-sonnet", 1000 + 100 + 500},
		{"openai", "gpt-5.4", 1000 + 100 + 600},
		{"openai", "gpt-4.1", 1000 + 250 + 400},
		{"mistral", "mistral-large", 1000 + 100 + 300},
		{"ollama", "llama", 1000 + 100 + 400},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, spend(u, ResolveProfile(c.provider, c.model, nil)), c.provider+"/"+c.model)
	}

	free := ResolveProfile("ollama", "llama", map[string]any{"outputWeight": 0, "cacheReadWeight": 0})
	assert.Equal(t, 1000, spend(u, free), "a provider's override reprices its calls")
}

// An agent that names no model, on a provider that names none, runs on the
// model @Human recommends for the provider's kind.
func TestModelFor(t *testing.T) {
	p := &sysTypes.LlmProvider{Provider: "mistral"}
	assert.Equal(t, "zai-glm-5-3", modelFor(p, ""))
	p.Config.Model = "mistral-small-latest"
	assert.Equal(t, "mistral-small-latest", modelFor(p, ""))
	assert.Equal(t, "codestral-latest", modelFor(p, "codestral-latest"))
	assert.Equal(t, "", modelFor(&sysTypes.LlmProvider{Provider: "vllm-local"}, ""), "no guess for an unknown kind")
	assert.Equal(t, "claude-sonnet-5-5", modelFor(&sysTypes.LlmProvider{Provider: "anthropic"}, ""), "a Claude provider naming no model runs Sonnet")
}

func TestWithEffort(t *testing.T) {
	assert.Equal(t, "high", withEffort(ResolveProfile("anthropic", "claude-opus-5-5", nil), "thorough").Effort)
	assert.Equal(t, "low", withEffort(ResolveProfile("openai", "gpt-5.4", nil), "quick").Effort)
	assert.Empty(t, withEffort(ResolveProfile("anthropic", "claude-opus-5-5", nil), "").Effort, "no choice leaves the model's default")
	assert.Empty(t, withEffort(ResolveProfile("mistral", "mistral-large", nil), "thorough").Effort, "a model that does not reason takes none")
}

// A model is sent the conversation from its latest summary on.
func TestSinceSummary(t *testing.T) {
	h := []sysTypes.AiConversationMessage{
		{Role: "user", Content: "one"},
		{Role: "summary", Content: "first summary"},
		{Role: "user", Content: "two"},
		{Role: "summary", Content: "second summary"},
		{Role: "user", Content: "three"},
	}
	got := sinceSummary(h)
	require.Len(t, got, 2)
	assert.Equal(t, "second summary", got[0].Content)
	assert.Equal(t, h[:1], sinceSummary(h[:1]), "no summary, everything")
}

// Current Claude models compact on the provider's side: the request asks for
// it, under its beta.
func TestAnthropicNativeCompaction(t *testing.T) {
	cur := ResolveProfile("anthropic", "claude-opus-5-5", nil)
	req := anthropicRequest(sampleCall(APIAnthropicMessages, cur))
	assert.Equal(t, map[string]any{"edits": []any{map[string]any{"type": "compact_20260112"}}}, req["context_management"])
	assert.Equal(t, "server-side-fallback-2026-07-01,compact-2026-01-12", anthropicBetas(cur))

	legacy := ResolveProfile("anthropic", "claude-3-5-sonnet", nil)
	_, asked := anthropicRequest(sampleCall(APIAnthropicMessages, legacy))["context_management"]
	assert.False(t, asked)
	assert.Empty(t, anthropicBetas(legacy))
}

// A stored turn's tool search and compaction blocks go back only to a request
// that has those features on; elsewhere they would be refused.
func TestAnthropicReplayLeavesOutFeaturesTheRequestLacks(t *testing.T) {
	native := `[{"type":"compaction","content":"earlier"},{"type":"server_tool_use","id":"s1","name":"tool_search_tool_bm25","input":{"query":"records"}},{"type":"tool_search_tool_result","tool_use_id":"s1","content":{}},{"type":"text","text":"Found it."}]`
	c := sampleCall(APIAnthropicMessages, ResolveProfile("anthropic", "claude-opus-5-5", nil))
	c.history = []sysTypes.AiConversationMessage{
		{Role: "user", Content: "find"},
		{Role: "assistant", Content: "Found it.", Native: &sysTypes.AiConversationNative{API: APIAnthropicMessages, Data: native}},
	}

	types := func(c call) []string {
		var out []string
		for _, b := range anthropicMessages(c)[1].(map[string]any)["content"].([]any) {
			out = append(out, b.(map[string]any)["type"].(string))
		}
		return out
	}

	// Deferred tools and compaction on: everything goes back.
	assert.Equal(t, []string{"compaction", "server_tool_use", "tool_search_tool_result", "text"}, types(c))

	// No deferred tools, and an older model without compaction: only the text.
	c.tools = []rt.Tool{{Name: "compose_record_lookup"}}
	c.profile = ResolveProfile("anthropic", "claude-3-5-sonnet", nil)
	assert.Equal(t, []string{"text"}, types(c))
}
