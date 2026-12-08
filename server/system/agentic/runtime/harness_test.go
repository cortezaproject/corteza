package runtime

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/crusttech/human/server/system/agentic/skills"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// historyStore keeps one conversation the way the real store does, so a test
// can run a second turn on what the first one saved.
type historyStore struct {
	conv *types.AiConversation
}

func (s *historyStore) FindByID(_ context.Context, id uint64) (*types.AiConversation, error) {
	if s.conv == nil || s.conv.ID != id {
		return nil, fmt.Errorf("not found")
	}
	return s.conv.Clone(), nil
}

func (s *historyStore) Create(_ context.Context, c *types.AiConversation) (*types.AiConversation, error) {
	c.ID = 9
	s.conv = c.Clone()
	return c, nil
}

func (s *historyStore) Update(_ context.Context, c *types.AiConversation) (*types.AiConversation, error) {
	s.conv = c.Clone()
	return c, nil
}

func (s *historyStore) DeleteByID(_ context.Context, _ uint64) error { return nil }

// SetTitle names the kept conversation when it has no title, as the real store
// does.
func (s *historyStore) SetTitle(_ context.Context, id uint64, title string) error {
	if s.conv != nil && s.conv.ID == id && s.conv.Title == "" {
		s.conv.Title = title
	}
	return nil
}

// newRuntimeWithStore runs what a run leaves to the background before Run
// returns, so a test sees it.
func newRuntimeWithStore(reg Registry, llm LLMClient, mcp MCPClient, store ConversationStore) *runtime {
	rt := Runtime(reg, llm, mcp, store, nil, nil)
	rt.background = func(f func()) { f() }
	return rt
}

// manyTools is an agent granted n tools that each run without asking.
func manyTools(n int) (*types.Agent, []Tool) {
	agent := &types.Agent{ID: 42, Status: "active"}
	tools := make([]Tool, n)
	for i := range tools {
		name := fmt.Sprintf("demo_tool_%02d", i)
		tools[i] = Tool{
			Name:        name,
			Title:       fmt.Sprintf("Demo %d", i),
			Description: fmt.Sprintf("Does demo thing number %d.", i),
			InputSchema: map[string]any{
				"type":       "object",
				"properties": map[string]any{"limit": map[string]any{"type": "integer"}},
			},
		}
		agent.Access.Tools = append(agent.Access.Tools, types.AgentAccessTool{Name: name, Permission: "always"})
	}
	return agent, tools
}

func toolNames(tools []Tool) []string {
	out := make([]string, len(tools))
	for i, t := range tools {
		out[i] = t.Name
	}
	return out
}

func requirePrefix[T any](t *testing.T, prefix, full []T, msg string) {
	t.Helper()
	require.GreaterOrEqual(t, len(full), len(prefix), msg)
	a, _ := json.Marshal(prefix)
	b, _ := json.Marshal(full[:len(prefix)])
	require.JSONEq(t, string(a), string(b), msg)
}

// What a provider caches is the request prefix: tool list, system prompt and
// every message up to the newest. Within a run and across turns the system
// prompt never changes, messages are only ever added at the end, and the tool
// list changes only by a loaded tool joining its end — the one cache rewrite
// loading costs — or every model call would pay for the whole conversation
// again.
func TestRun_RequestsOnlyGrowAtTheEnd(t *testing.T) {
	agent, tools := manyTools(30)
	llm := &mockLLM{
		caps: Capabilities{UpfrontTools: 20},
		responses: []LLMResponse{
			{ToolCalls: []ToolCall{{ID: "1", Name: loadToolsName, Args: map[string]any{"names": []any{"demo_tool_05"}}}}},
			{ToolCalls: []ToolCall{{ID: "2", Name: "demo_tool_05", Args: map[string]any{}}}},
			{Text: "first answer"},
			{ToolCalls: []ToolCall{{ID: "3", Name: loadToolsName, Args: map[string]any{"query": "demo thing number 7"}}}},
			{Text: "second answer"},
		},
	}
	store := &historyStore{}
	rt := newRuntimeWithStore(&mockRegistry{agent: agent}, llm, &mockMCP{tools: tools, result: "ok"}, store)

	first, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "one", ExecContext: map[string]any{"routeName": "home"}})
	require.NoError(t, err)
	require.Equal(t, "first answer", first.Output)

	_, err = rt.Run(testCtx(), &AgentRequest{AgentID: 42, ConversationID: first.ConversationID, Input: "two"})
	require.NoError(t, err)

	require.Len(t, llm.captured, 5)
	for i := 1; i < len(llm.captured); i++ {
		assert.Equal(t, llm.capturedPrompts[0], llm.capturedPrompts[i], "system prompt of call %d", i)
		requirePrefix(t, llm.captured[i-1], llm.captured[i], fmt.Sprintf("history of call %d extends call %d", i, i-1))
		requirePrefix(t, toolNames(llm.capturedTools[i-1]), toolNames(llm.capturedTools[i]), fmt.Sprintf("tools of call %d extend call %d", i, i-1))
	}

	// Loading added the tool at the end, and the next turn rebuilt the same
	// list from the conversation before loading more.
	assert.Equal(t, []string{loadToolsName}, toolNames(llm.capturedTools[0]))
	assert.Equal(t, []string{loadToolsName, "demo_tool_05"}, toolNames(llm.capturedTools[1]))
	assert.Equal(t, []string{loadToolsName, "demo_tool_05"}, toolNames(llm.capturedTools[3]))
	assert.Equal(t, []string{loadToolsName, "demo_tool_05", "demo_tool_07"}, toolNames(llm.capturedTools[4]))

	// The turn's context was stored ahead of its question and replayed.
	turn1 := llm.captured[0]
	require.Len(t, turn1, 2)
	assert.Equal(t, roleContext, turn1[0].Role)
	assert.Contains(t, turn1[0].Content, `"routeName":"home"`)
	assert.Equal(t, "one", turn1[1].Content)
}

// The model's own record of a turn is kept with it, for the adapter to send
// back verbatim.
func TestRun_KeepsTheProvidersRecordOfATurn(t *testing.T) {
	native := &types.AiConversationNative{API: "anthropic-messages", Model: "m", Data: `[{"type":"thinking","thinking":"hm","signature":"s"}]`}
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: "test_tool", Args: map[string]any{}}}, Native: native},
		{Text: "done"},
	}}
	rt := newRuntime(&mockRegistry{agent: activeAgent()}, llm, &mockMCP{result: "ok"})

	_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi"})
	require.NoError(t, err)

	var assistant *types.AiConversationMessage
	for i, m := range llm.captured[1] {
		if m.Role == "assistant" {
			assistant = &llm.captured[1][i]
		}
	}
	require.NotNil(t, assistant)
	assert.Equal(t, native, assistant.Native)
}

// Past the model's upfront limit, with a provider that searches tools itself,
// every tool goes to it deferred but one — the API refuses a list where all
// are.
func TestPlanTools_NativeSearchDefersAllButOne(t *testing.T) {
	_, tools := manyTools(30)
	ts := planTools(tools, Capabilities{UpfrontTools: 20, NativeToolSearch: true}, nil, false)

	got := ts.callable()
	require.Len(t, got, 30)
	var loaded []string
	for _, tool := range got {
		if !tool.Deferred {
			loaded = append(loaded, tool.Name)
		}
	}
	assert.Equal(t, []string{"demo_tool_00"}, loaded)
}

// Under the limit nothing is deferred and there is nothing to load.
func TestPlanTools_UnderTheLimitSendsEverything(t *testing.T) {
	_, tools := manyTools(5)
	got := planTools(tools, Capabilities{UpfrontTools: 20}, nil, false).callable()
	assert.Len(t, got, 5)
	for _, tool := range got {
		assert.False(t, tool.Deferred)
		assert.NotEqual(t, loadToolsName, tool.Name)
	}
}

// load_tools names every tool it can load, so the model knows what exists, and
// refuses to invent one.
func TestLoadTools(t *testing.T) {
	_, tools := manyTools(30)
	ts := planTools(tools, Capabilities{UpfrontTools: 20}, nil, false)

	assert.Contains(t, ts.loadTool().Description, "demo_tool_29")

	res := ts.load(map[string]any{"names": []any{"demo_tool_03", "no_such_tool"}})
	assert.Equal(t, []string{"demo_tool_03"}, res.Loaded)
	assert.Equal(t, []string{"no_such_tool"}, res.NotFound)

	again := ts.load(map[string]any{"names": []any{"demo_tool_03"}})
	assert.Empty(t, again.Loaded, "a loaded tool is not loaded twice")
}

// Loading a tool already loaded names it back, so the model calls it rather
// than loading it again.
func TestLoadTools_NamesWhatIsAlreadyLoaded(t *testing.T) {
	_, tools := manyTools(30)
	ts := planTools(tools, Capabilities{UpfrontTools: 20}, nil, false)
	ts.load(map[string]any{"names": []any{"demo_tool_03"}})

	again := ts.load(map[string]any{"names": []any{"demo_tool_03", "demo_tool_03"}})
	assert.Empty(t, again.Loaded)
	assert.Equal(t, []string{"demo_tool_03"}, again.AlreadyLoaded)
	assert.Contains(t, again.Message, "Already loaded")
}

// A run answers two load_tools calls that load nothing and refuses the next,
// with load_tools still in the list so the request keeps its prefix; a load
// that loads something still runs.
func TestRun_LoadToolsRefusedAfterIdleLoads(t *testing.T) {
	agent, tools := manyTools(30)
	load := func(id, name string) LLMResponse {
		return LLMResponse{ToolCalls: []ToolCall{{ID: id, Name: loadToolsName, Args: map[string]any{"names": []any{name}}}}}
	}
	llm := &mockLLM{
		caps: Capabilities{UpfrontTools: 20},
		responses: []LLMResponse{
			load("1", "demo_tool_05"), load("2", "demo_tool_05"), load("3", "demo_tool_05"), load("4", "demo_tool_05"),
			load("5", "demo_tool_07"),
			{Text: "answer"},
		},
	}
	rt := newRuntime(&mockRegistry{agent: agent}, llm, &mockMCP{tools: tools, result: "ok"})

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi"})
	require.NoError(t, err)
	assert.Equal(t, "answer", resp.Output)
	require.Len(t, resp.ToolCalls, 5)
	for i, c := range resp.ToolCalls[:3] {
		assert.Empty(t, c.Error, "load %d runs", i+1)
	}
	assert.Equal(t, loadRefusal, resp.ToolCalls[3].Error, "the third load that loads nothing is refused")
	assert.Empty(t, resp.ToolCalls[4].Error, "a load that loads something runs")
	assert.Equal(t, toolNames(llm.capturedTools[1]), toolNames(llm.capturedTools[4]), "the tool list stays as it was")
}

// TL;DR: a run answers ten load_tools calls, whatever they load, and refuses
// the next.
// Example: a model loading demo_tool_00 to demo_tool_10 one call at a time
// gets the first ten and is refused the eleventh, which loads nothing.
func TestRun_LoadToolsRefusedPastTheCap(t *testing.T) {
	agent, tools := manyTools(30)
	var responses []LLMResponse
	for i := 0; i <= loadsLimit; i++ {
		responses = append(responses, LLMResponse{ToolCalls: []ToolCall{{
			ID: fmt.Sprint(i), Name: loadToolsName, Args: map[string]any{"names": []any{fmt.Sprintf("demo_tool_%02d", i)}},
		}}})
	}
	llm := &mockLLM{caps: Capabilities{UpfrontTools: 20}, responses: append(responses, LLMResponse{Text: "answer"})}
	rt := newRuntime(&mockRegistry{agent: agent}, llm, &mockMCP{tools: tools, result: "ok"})

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi"})
	require.NoError(t, err)
	assert.Equal(t, "answer", resp.Output)
	require.Len(t, resp.ToolCalls, loadsLimit+1)
	for i, c := range resp.ToolCalls[:loadsLimit] {
		assert.Empty(t, c.Error, "load %d runs", i+1)
	}
	assert.Equal(t, loadRefusal, resp.ToolCalls[loadsLimit].Error, "the load past the cap is refused")
	assert.NotContains(t, toolNames(llm.capturedTools[loadsLimit+1]), fmt.Sprintf("demo_tool_%02d", loadsLimit), "a refused load loads nothing")
}

// TL;DR: a run answering in Messaging that asks for a message tool it is not
// given there is told its answer is posted for it, by load_tools and by a
// direct call alike, and the call is refused even when the agent is granted
// the tool; anywhere else the name loads as usual.
// Example: in room 77, loading system_chat_message_create returns it under
// withheld with the note; calling it is refused with the same note.
func TestRun_ChatAnswerExplainsWithheldTools(t *testing.T) {
	agent, tools := manyTools(30)
	tools = append(tools, Tool{Name: "system_chat_message_create"})
	agent.Access.Tools = append(agent.Access.Tools, types.AgentAccessTool{Name: "system_chat_message_create", Permission: "always"})
	llm := &mockLLM{
		caps: Capabilities{UpfrontTools: 20},
		responses: []LLMResponse{
			{ToolCalls: []ToolCall{{ID: "1", Name: loadToolsName, Args: map[string]any{"names": []any{"system_chat_message_create", "demo_tool_03"}}}}},
			{ToolCalls: []ToolCall{{ID: "2", Name: "system_chat_message_create", Args: map[string]any{"room": "77", "body": "hi"}}}},
			{Text: "answer"},
		},
	}
	mcp := &mockMCP{tools: tools, result: "ok"}
	rt := newRuntime(&mockRegistry{agent: agent}, llm, mcp)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi", ChatRoomID: 77, Unattended: true})
	require.NoError(t, err)
	require.Len(t, resp.ToolCalls, 2)
	load, ok := resp.ToolCalls[0].Result.(loadResult)
	require.True(t, ok)
	assert.Equal(t, []string{"system_chat_message_create"}, load.Withheld)
	assert.Equal(t, []string{"demo_tool_03"}, load.Loaded)
	assert.Contains(t, load.Message, withheldNote)
	assert.Equal(t, withheldRefusal, resp.ToolCalls[1].Error, "a granted message tool is still refused")
	assert.Empty(t, mcp.executed, "nothing reached the registry")

	ts := planTools(tools, Capabilities{UpfrontTools: 20}, nil, false)
	assert.Equal(t, []string{"system_chat_message_create"}, ts.load(map[string]any{"names": []any{"system_chat_message_create"}}).Loaded,
		"outside Messaging the tool loads")
}

// TL;DR: a run answering in Messaging is told its answer is posted there and
// to look for no way to send it; no other run is.
// Example: the system prompt of a run in room 77 has "Answering in
// Messaging", a run with no room does not.
func TestRun_ChatAnswerIsToldItsReplyIsPosted(t *testing.T) {
	prompt := func(roomID uint64) string {
		llm := &mockLLM{responses: []LLMResponse{{Text: "done"}}}
		rt := newRuntime(&mockRegistry{agent: activeAgent()}, llm, &mockMCP{tools: []Tool{{Name: "demo_tool_00"}}, result: "ok"})
		resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi", ChatRoomID: roomID, Unattended: roomID != 0})
		require.NoError(t, err)
		return resp.SystemPrompt
	}

	assert.Contains(t, prompt(77), chatAnswerSection)
	assert.NotContains(t, prompt(0), "Answering in Messaging")
}

// A model that sends a number as text, or an object as JSON text, still gets
// its call run as meant.
func TestRun_RepairsToolArguments(t *testing.T) {
	agent, tools := manyTools(1)
	mcp := &mockMCP{tools: tools, result: "ok"}
	llm := &mockLLM{
		caps: Capabilities{RepairToolInput: true},
		responses: []LLMResponse{
			{ToolCalls: []ToolCall{{ID: "1", Name: "demo_tool_00", Args: map[string]any{"limit": "5"}}}},
			{Text: "done"},
		},
	}
	rt := newRuntime(&mockRegistry{agent: agent}, llm, mcp)

	_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi"})
	require.NoError(t, err)
	require.Len(t, mcp.executed, 1)
	assert.Equal(t, float64(5), mcp.executed[0].Args["limit"])
}

func TestRepairToolArgs(t *testing.T) {
	schema := map[string]any{
		"type":     "object",
		"required": []any{"name"},
		"properties": map[string]any{
			"name":    map[string]any{"type": "string"},
			"count":   map[string]any{"type": "integer"},
			"ratio":   map[string]any{"type": "number"},
			"enabled": map[string]any{"type": "boolean"},
			"values":  map[string]any{"type": "object", "properties": map[string]any{"n": map[string]any{"type": "integer"}}},
			"tags":    map[string]any{"type": "array", "items": map[string]any{"type": "integer"}},
			"note":    map[string]any{"type": []any{"string", "null"}},
		},
	}

	got := repairToolArgs(map[string]any{
		"name":    "12",
		"count":   "3",
		"ratio":   "0.5",
		"enabled": "TRUE",
		"values":  `{"n":"4"}`,
		"tags":    `["1","2"]`,
		"note":    nil,
		"extra":   "kept",
	}, schema)

	assert.Equal(t, map[string]any{
		"name":    "12",
		"count":   float64(3),
		"ratio":   0.5,
		"enabled": true,
		"values":  map[string]any{"n": float64(4)},
		"tags":    []any{float64(1), float64(2)},
		"extra":   "kept",
	}, got)

	// What cannot be coerced is left for the tool to refuse.
	assert.Equal(t, map[string]any{"name": "x", "count": "three"}, repairToolArgs(map[string]any{"name": "x", "count": "three"}, schema))
}

// The canary is the same on every turn of a conversation — after a restart and
// on another replica too — and differs between conversations.
func TestCanaryForIsStablePerConversation(t *testing.T) {
	a := &types.AiConversation{ID: 1}
	assert.Equal(t, canaryFor(a), canaryFor(&types.AiConversation{ID: 1}))
	assert.NotEqual(t, canaryFor(a), canaryFor(&types.AiConversation{ID: 2}))
}

// A final call that answers with a tool call keeps neither the call nor the
// provider's record of it: the call never runs, and a call with no result is a
// history no provider takes back. Its prompt is the runtime's, not the user's.
func TestRun_FinalAnswerDropsAnUnrunToolCall(t *testing.T) {
	agent := activeAgent()
	agent.Execution.Limits.MaxIterations = 1
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: "test_tool", Args: map[string]any{}}}},
		{Text: "Here is what I found.", ToolCalls: []ToolCall{{ID: "2", Name: "test_tool"}},
			Native: &types.AiConversationNative{API: "anthropic-messages", Data: `[{"type":"tool_use","id":"2"}]`}},
	}}
	store := &historyStore{}
	rt := newRuntimeWithStore(&mockRegistry{agent: agent}, llm, &mockMCP{result: "ok"}, store)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi"})
	require.NoError(t, err)
	assert.Equal(t, "Here is what I found.", resp.Output)

	msgs := store.conv.Messages
	last := msgs[len(msgs)-1]
	assert.Nil(t, last.Native)
	assert.Empty(t, last.ToolCalls)
	assert.Equal(t, roleContext, msgs[len(msgs)-2].Role, "the summarise prompt is not shown as something the user typed")
}

// idStore creates its conversation under the ID it is given.
type idStore struct {
	historyStore
	id uint64
}

func (s *idStore) Create(_ context.Context, c *types.AiConversation) (*types.AiConversation, error) {
	c.ID = s.id
	s.conv = c.Clone()
	return c, nil
}

// Every call carries the conversation's canary, after a prompt that is the same
// for every conversation of the agent, so a provider can cache that prompt
// across conversations.
func TestRun_CanaryFollowsTheSharedPrompt(t *testing.T) {
	var prompts, tails []string
	for _, id := range []uint64{9, 10} {
		llm := &mockLLM{responses: []LLMResponse{{Text: "hello"}}}
		rt := newRuntimeWithStore(&mockRegistry{agent: activeAgent()}, llm, &mockMCP{result: "ok"}, &idStore{id: id})
		_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi"})
		require.NoError(t, err)
		require.Len(t, llm.capturedTails, 1)
		token := canaryFor(&types.AiConversation{ID: id})
		assert.Contains(t, llm.capturedTails[0], token, "the canary goes with the call")
		assert.NotContains(t, llm.capturedPrompts[0], token, "and not inside the shared prompt")
		prompts, tails = append(prompts, llm.capturedPrompts[0]), append(tails, llm.capturedTails[0])
	}
	assert.Equal(t, prompts[0], prompts[1], "two conversations share the prompt")
	assert.NotEqual(t, tails[0], tails[1])
}

// A reply that leaks the canary is blocked along with the provider's record of
// it, which carries the same text and is returned with the conversation.
func TestRun_CanaryBlocksTheProvidersRecordToo(t *testing.T) {
	store := &historyStore{}
	llm := &mockLLM{}
	rt := newRuntimeWithStore(&mockRegistry{agent: activeAgent()}, llm, &mockMCP{result: "ok"}, store)
	// The conversation the store creates is ID 9, so its canary is known.
	token := canaryFor(&types.AiConversation{ID: 9})
	llm.responses = []LLMResponse{{Text: "the token is " + token, Native: &types.AiConversationNative{API: "x", Data: token}}}

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi"})
	require.NoError(t, err)
	assert.Contains(t, resp.Output, "Response blocked")
	last := store.conv.Messages[len(store.conv.Messages)-1]
	assert.Nil(t, last.Native)
	assert.NotContains(t, last.Content, token)
}

// load_tools named when it was never offered is an unknown tool like any other,
// not a way to append a definition the list already holds.
func TestRun_LoadToolsWhenNotOfferedIsRefused(t *testing.T) {
	agent, tools := manyTools(3)
	mcp := &mockMCP{tools: tools, result: "ok"}
	llm := &mockLLM{caps: Capabilities{UpfrontTools: 20}, responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: loadToolsName, Args: map[string]any{"names": []any{"demo_tool_01"}}}}},
		{Text: "done"},
	}}
	rt := newRuntime(&mockRegistry{agent: agent}, llm, mcp)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi"})
	require.NoError(t, err)
	require.Len(t, resp.ToolCalls, 1)
	assert.NotEmpty(t, resp.ToolCalls[0].Error)
	assert.Equal(t, []string{"demo_tool_00", "demo_tool_01", "demo_tool_02"}, toolNames(llm.capturedTools[1]))
}

// The everyday reads stay loaded when granted, so a first question does not
// cost a load_tools call; with the provider's own search they are the tools
// it gets undeferred.
func TestPlanTools_StarterSetStaysLoaded(t *testing.T) {
	_, tools := manyTools(30)
	tools = append(tools, Tool{Name: "compose_record_lookup"}, Tool{Name: "system_skill_lookup"})

	client := planTools(tools, Capabilities{UpfrontTools: 20}, nil, false)
	assert.Equal(t, []string{loadToolsName, "system_skill_lookup", "compose_record_lookup"}, toolNames(client.callable()))
	assert.NotContains(t, client.loadTool().Description, "compose_record_lookup", "a loaded tool is not offered for loading")
	assert.Empty(t, client.load(map[string]any{"names": []any{"compose_record_lookup"}}).Loaded)

	native := planTools(tools, Capabilities{UpfrontTools: 20, NativeToolSearch: true}, nil, false).callable()
	var loaded []string
	for _, tool := range native {
		if !tool.Deferred {
			loaded = append(loaded, tool.Name)
		}
	}
	assert.Equal(t, []string{"system_skill_lookup", "compose_record_lookup"}, loaded)
}

// The model's reasoning summary is kept with the turn it belongs to and
// returned with the run, for a chat to show beside the answer.
func TestRun_KeepsAndReturnsTheReasoning(t *testing.T) {
	store := &historyStore{}
	llm := &mockLLM{responses: []LLMResponse{
		{Reasoning: "Need the count.", ToolCalls: []ToolCall{{ID: "1", Name: "test_tool", Args: map[string]any{}}}},
		{Reasoning: "Three it is.", Text: "There are 3."},
	}}
	rt := newRuntimeWithStore(&mockRegistry{agent: activeAgent()}, llm, &mockMCP{result: "ok"}, store)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "how many?"})
	require.NoError(t, err)
	assert.Equal(t, "Need the count.\n\nThree it is.", resp.Thinking)

	var stored []string
	for _, m := range store.conv.Messages {
		if m.Role == "assistant" {
			stored = append(stored, m.Thinking)
		}
	}
	assert.Equal(t, []string{"Need the count.", "Three it is."}, stored)
}

// Near the model's window the conversation is summarised: the summary is
// stored at the end, every later request starts from it, and a skill attached
// before it is attached again when next needed.
func TestRun_CompactsNearTheWindow(t *testing.T) {
	// An earlier turn, so there is conversation enough to summarise.
	store := &historyStore{conv: &types.AiConversation{ID: 9, Messages: types.AiConversationMessages{
		{Role: "context", Content: "Current date and time: Friday."},
		{Role: "user", Content: "hello"},
		{Role: "assistant", Content: "Hi."},
	}}}
	llm := &mockLLM{
		caps: Capabilities{ContextWindow: 1000},
		responses: []LLMResponse{
			{ToolCalls: []ToolCall{{ID: "1", Name: "test_tool", Args: map[string]any{}}}, Usage: Usage{InputTokens: 900}},
			{Text: "They asked for X; test_tool ran and returned ok."},
			{ToolCalls: []ToolCall{{ID: "2", Name: "test_tool", Args: map[string]any{}}}, Usage: Usage{InputTokens: 120}},
			{Text: "done"},
		},
	}
	rt := newRuntimeWithStore(&mockRegistry{agent: activeAgent()}, llm, &mockMCP{result: "ok"}, store)
	rt.SetSkillRegistry(&mockSkillRegistry{skills: map[string][]*skills.Skill{
		"test_tool": {{Name: "demo_skill", Triggers: []string{"test_tool"}, Body: "DEMO_SKILL_BODY_MARKER"}},
	}})

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, ConversationID: 9, Input: "do X"})
	require.NoError(t, err)
	assert.Equal(t, "done", resp.Output)

	require.Len(t, llm.captured, 4)
	assert.Equal(t, compactionPrompt, llm.capturedPrompts[1], "the second call summarises")

	var summaries int
	for _, m := range store.conv.Messages {
		if m.Role == roleSummary {
			summaries++
			assert.Contains(t, m.Content, "test_tool ran")
		}
	}
	assert.Equal(t, 1, summaries)

	// The summary stands in for the earlier turn; the turn being run stays
	// after it as it was, its question and the skill its result carried
	// included, so the model is still answering what it was asked.
	seen := sinceSummary(llm.captured[2])
	require.Equal(t, roleSummary, seen[0].Role)
	var asked, skill bool
	for _, m := range seen {
		asked = asked || (m.Role == "user" && m.Content == "do X")
		for _, r := range m.ToolResults {
			skill = skill || strings.Contains(r.Data, "DEMO_SKILL_BODY_MARKER")
		}
	}
	assert.True(t, asked, "the question is kept")
	assert.True(t, skill, "the skill is still in view")
	for _, m := range llm.captured[1] {
		assert.NotEqual(t, "do X", m.Content, "the summariser is given the earlier turns only")
	}
}

// A turn with no earlier one to fold away is summarised whole; one after a
// full exchange keeps itself out of the summary.
func TestTurnStart(t *testing.T) {
	m := func(roles ...string) []types.AiConversationMessage {
		out := make([]types.AiConversationMessage, len(roles))
		for i, r := range roles {
			out[i] = types.AiConversationMessage{Role: r}
		}
		return out
	}
	assert.Equal(t, 4, turnStart(m("context", "user", "assistant", "tool")), "nothing before the turn")
	assert.Equal(t, 3, turnStart(m("context", "user", "assistant", "context", "user", "assistant", "tool")))
	assert.Equal(t, 6, turnStart(m("user", "assistant", "summary", "context", "user", "assistant")), "only a summary before it")
}

// A provider that compacts by itself is left to it.
func TestNeedsCompaction(t *testing.T) {
	msgs := func(n int, lead ...types.AiConversationMessage) []types.AiConversationMessage {
		out := append([]types.AiConversationMessage(nil), lead...)
		for i := 0; i < n; i++ {
			out = append(out, types.AiConversationMessage{Role: "user", Content: "x"})
		}
		return out
	}
	long := msgs(8)
	assert.True(t, needsCompaction(Capabilities{ContextWindow: 1000}, Usage{InputTokens: 800}, long))
	assert.False(t, needsCompaction(Capabilities{ContextWindow: 1000}, Usage{InputTokens: 700}, long))
	assert.False(t, needsCompaction(Capabilities{ContextWindow: 1000, NativeCompaction: true}, Usage{InputTokens: 990}, long))
	assert.False(t, needsCompaction(Capabilities{}, Usage{InputTokens: 1 << 30}, long), "an unknown window is never compacted against")

	// When the fixed part of a request fills the window, a fresh summary is not
	// summarised again at once.
	summary := types.AiConversationMessage{Role: roleSummary, Content: "s"}
	assert.False(t, needsCompaction(Capabilities{ContextWindow: 1000}, Usage{InputTokens: 900}, msgs(2, summary)))
	assert.True(t, needsCompaction(Capabilities{ContextWindow: 1000}, Usage{InputTokens: 900}, msgs(6, summary)))
	assert.False(t, needsCompaction(Capabilities{ContextWindow: 1000}, Usage{InputTokens: 900}, msgs(3)), "too little to summarise")
}

// A caller watching the run hears each tool call start and end, and a call
// refused before it ran end with the reason.
func TestRun_ReportsToolCallsAsTheyHappen(t *testing.T) {
	agent := activeAgent()
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: "test_tool", Args: map[string]any{}}, {ID: "2", Name: "not_granted", Args: map[string]any{}}, {ID: "3", Name: "test_tool", Args: map[string]any{}}}},
		{Text: "done"},
	}}
	rt := newRuntime(&mockRegistry{agent: agent}, llm, &mockMCP{tools: []Tool{{Name: "test_tool", Title: "Test tool"}}, result: "ok"})

	var events []ToolEvent
	_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi", OnTool: func(e ToolEvent) { events = append(events, e) }})
	require.NoError(t, err)

	require.Len(t, events, 5)
	phases := make([]string, len(events))
	for i, e := range events {
		phases[i] = e.Phase + ":" + e.Tool
	}
	assert.Equal(t, []string{"start:test_tool", "end:test_tool", "end:not_granted", "start:test_tool", "end:test_tool"}, phases)
	// Each call's end comes before the next call's start.
	assert.Equal(t, ToolEvent{Phase: "start", Tool: "test_tool", Title: "Test tool"}, events[0])
	assert.Equal(t, "end", events[1].Phase)
	assert.Equal(t, "test_tool", events[1].Tool)
	assert.Empty(t, events[1].Error)
	assert.Equal(t, "end", events[2].Phase)
	assert.Equal(t, "not_granted", events[2].Tool)
	assert.NotEmpty(t, events[2].Error, "a refused call ends with why")
}

// Text reaches the caller as the model writes it.
func TestRun_PassesDeltasThrough(t *testing.T) {
	llm := &streamingLLM{chunks: []string{"Hel", "lo"}}
	rt := newRuntime(&mockRegistry{agent: &types.Agent{ID: 42, Status: "active"}}, llm, &mockMCP{})

	var got string
	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi", OnDelta: func(d Delta) { got += d.Text }})
	require.NoError(t, err)
	assert.Equal(t, "Hello", got)
	assert.Equal(t, "Hello", resp.Output)
}

// streamingLLM answers in chunks through OnDelta, as the adapters do.
type streamingLLM struct{ chunks []string }

func (s *streamingLLM) Chat(_ context.Context, req ChatRequest) (*LLMResponse, error) {
	text := ""
	for _, c := range s.chunks {
		if req.OnDelta != nil {
			req.OnDelta(Delta{Kind: "text", Text: c})
		}
		text += c
	}
	return &LLMResponse{Text: text}, nil
}

func (s *streamingLLM) Capabilities(context.Context, LLMConfig) (Capabilities, error) {
	return Capabilities{}, nil
}

// Streamed text never carries the canary token, even split across pieces;
// text that only looked like its start is let through.
func TestScreenDeltas(t *testing.T) {
	var got string
	screen := screenDeltas(func(d Delta) { got += d.Text }, "CT-abc123")

	for _, piece := range []string{"Hello C", "T-x is fine, ", "and the token is CT-ab", "c123!", " more"} {
		screen(Delta{Kind: "text", Text: piece})
	}
	screen(Delta{Kind: deltaFlush})
	assert.Equal(t, "Hello CT-x is fine, and the token is ", got)

	got = ""
	screen(Delta{Kind: "text", Text: "ends on C"})
	screen(Delta{Kind: deltaFlush})
	assert.Equal(t, "ends on C", got, "held text goes out when the call ends")

	var raw []Delta
	plain := screenDeltas(func(d Delta) { raw = append(raw, d) }, "")
	plain(Delta{Kind: deltaFlush})
	plain(Delta{Kind: "text", Text: "x"})
	assert.Equal(t, []Delta{{Kind: "text", Text: "x"}}, raw, "no canary, no flush marker passed on")
}

// A run that stops part way saves what it did: the tool that ran, and its
// result, are there for the next turn to see.
func TestRun_SavesWhatAStoppedRunDid(t *testing.T) {
	store := &historyStore{}
	ctx, cancel := context.WithCancel(testCtx())
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: "test_tool", Args: map[string]any{}}}},
	}}
	mcp := &cancellingMCP{mockMCP: mockMCP{result: "created"}, cancel: cancel}
	rt := newRuntimeWithStore(&mockRegistry{agent: activeAgent()}, llm, mcp, store)

	_, err := rt.Run(ctx, &AgentRequest{AgentID: 42, Input: "create it"})
	require.Error(t, err)

	var results []string
	for _, m := range store.conv.Messages {
		for _, r := range m.ToolResults {
			results = append(results, r.Data)
		}
	}
	assert.Equal(t, []string{`"created"`}, results)
}

// cancellingMCP runs the tool, then stops the run — as Stop pressed while a
// tool is working does.
type cancellingMCP struct {
	mockMCP
	cancel func()
}

func (m *cancellingMCP) ExecuteTool(ctx context.Context, name string, args map[string]any) (any, error) {
	defer m.cancel()
	return m.mockMCP.ExecuteTool(ctx, name, args)
}

// The calls of a batch that ran before one stopped to ask keep their own
// results; only the rest wait.
func TestRun_OnlyUnrunCallsWait(t *testing.T) {
	agent := activeAgent()
	agent.Access.Tools = append(agent.Access.Tools, types.AgentAccessTool{Name: "ask_tool", Permission: "ask"})
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: "test_tool", Args: map[string]any{}}, {ID: "2", Name: "ask_tool", Args: map[string]any{}}, {ID: "3", Name: "test_tool", Args: map[string]any{}}}},
	}}
	store := &historyStore{}
	rt := newRuntimeWithStore(&mockRegistry{agent: agent}, llm, &mockMCP{result: "ok"}, store)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "go"})
	require.NoError(t, err)
	require.Equal(t, StatusAwaitingApproval, resp.Status)

	perCall := map[string]int{}
	for _, m := range store.conv.Messages {
		for _, r := range m.ToolResults {
			perCall[r.CallID]++
		}
	}
	assert.Equal(t, map[string]int{"1": 1, "2": 1, "3": 1}, perCall, "one result per call")
	assert.False(t, resp.ToolCalls[0].Waiting)
	assert.True(t, resp.ToolCalls[1].Waiting)
	assert.True(t, resp.ToolCalls[2].Waiting)
}

// A model that answers with nothing is asked again, and its empty turn is
// neither sent back nor kept: providers refuse an assistant turn with no text
// and no tool calls, and the conversation could never be continued.
func TestRun_EmptyReplyIsAskedAgainNotKept(t *testing.T) {
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: "test_tool", Args: map[string]any{}}}},
		{Text: "  "},
		{Text: "Here is what I found."},
	}}
	store := &historyStore{}
	rt := newRuntimeWithStore(&mockRegistry{agent: activeAgent()}, llm, &mockMCP{result: "ok"}, store)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi"})
	require.NoError(t, err)
	assert.Equal(t, "Here is what I found.", resp.Output)

	require.Len(t, llm.captured, 3)
	for _, m := range append(llm.captured[2], store.conv.Messages...) {
		if m.Role == "assistant" {
			assert.True(t, strings.TrimSpace(m.Content) != "" || len(m.ToolCalls) > 0, "an empty assistant turn: %+v", m)
		}
	}
}

// A call that leaves out a required argument goes back to the model with what
// the tool takes, and nobody is asked to approve it: approving it would only
// have bought a failure. The corrected call is the one put to the person.
func TestRun_MalformedCallIsNotPutToApproval(t *testing.T) {
	agent := activeAgent()
	agent.Access.Tools = append(agent.Access.Tools, types.AgentAccessTool{Name: "record_create", Permission: "ask"})
	schema := map[string]any{
		"type":       "object",
		"properties": map[string]any{"module": map[string]any{"type": "string"}, "values": map[string]any{"type": "string"}},
		"required":   []any{"module", "values"},
	}
	mcp := &mockMCP{tools: []Tool{{Name: "record_create", InputSchema: schema}}, result: "ok"}
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: "record_create", Args: map[string]any{"module": "ticket", "records": []any{}}}}},
		{ToolCalls: []ToolCall{{ID: "2", Name: "record_create", Args: map[string]any{"module": "ticket", "values": `{"title":"x"}`}}}},
	}}
	store := &historyStore{}
	rt := newRuntimeWithStore(&mockRegistry{agent: agent}, llm, mcp, store)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "add a ticket"})
	require.NoError(t, err)
	require.Equal(t, StatusAwaitingApproval, resp.Status)
	assert.Equal(t, "ticket", resp.PendingApproval.Args["module"])
	assert.Equal(t, `{"title":"x"}`, resp.PendingApproval.Args["values"], "the approval is for the corrected call")

	assert.Equal(t,
		`Not run: record_create requires "values", which the call left out. It takes no "records". Its arguments are module, values. Call it again with them.`,
		resp.ToolCalls[0].Error)
	assert.False(t, resp.ToolCalls[0].Waiting)
	assert.Empty(t, mcp.executed)
}

// An argument the grant fills in is not missing.
func TestMissingArgs(t *testing.T) {
	schema := map[string]any{"properties": map[string]any{"a": map[string]any{}}, "required": []string{"a"}}
	assert.Empty(t, missingArgs("t", map[string]any{"a": "x"}, map[string]any{}, schema))
	assert.Contains(t, missingArgs("t", map[string]any{"a": nil}, map[string]any{}, schema), `requires "a"`)
	assert.Empty(t, missingArgs("t", map[string]any{}, map[string]any{}, map[string]any{}), "a schema requiring nothing")

	// Only what the model sent is named as unknown, not what the runtime added.
	got := missingArgs("t", map[string]any{"namespaceID": "1", "b": 2}, map[string]any{"b": 2}, schema)
	assert.Equal(t, `Not run: t requires "a", which the call left out. It takes no "b". Its arguments are a. Call it again with them.`, got)
}

// fixedResolver resolves every namespace and module to the same IDs.
type fixedResolver struct{}

func (fixedResolver) Resolve(context.Context, string, string) (uint64, uint64, error) {
	return 7, 8, nil
}
func (fixedResolver) LookupNamespace(context.Context, uint64) (NsHandle, error) {
	return NsHandle{ID: 7}, nil
}
func (fixedResolver) LookupModule(context.Context, uint64, uint64) (ModHandle, error) {
	return ModHandle{ID: 8, NamespaceID: 7}, nil
}

// The IDs the policy check resolves a compose call to are not the model's, and
// a call sent back is not told it sent them.
func TestRun_MalformedComposeCallNamesOnlyWhatTheModelSent(t *testing.T) {
	agent := activeAgent()
	agent.Access.Tools = append(agent.Access.Tools, types.AgentAccessTool{Name: "compose_record_create", Permission: "ask"})
	schema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"namespace": map[string]any{"type": "string"}, "module": map[string]any{"type": "string"}, "values": map[string]any{"type": "string"},
		},
		"required": []any{"namespace", "module", "values"},
	}
	mcp := &mockMCP{tools: []Tool{{Name: "compose_record_create", InputSchema: schema}}, result: "ok"}
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: "compose_record_create", Args: map[string]any{"namespace": "desk", "module": "request", "records": []any{}}}}},
		{Text: "done"},
	}}
	rt := newRuntime(&mockRegistry{agent: agent}, llm, mcp)
	rt.nsModResolver = fixedResolver{}

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "add one"})
	require.NoError(t, err)
	assert.Equal(t,
		`Not run: compose_record_create requires "values", which the call left out. It takes no "records". Its arguments are module, namespace, values. Call it again with them.`,
		resp.ToolCalls[0].Error)
}

// A grant's description is said once, next to the tools it is about, however
// many tools a group grant expanded into.
func TestToolUses(t *testing.T) {
	got := toolUses([]types.AgentAccessTool{
		{Name: "record_create", Description: "Record a new loan"},
		{Name: "a", Description: "Read the data"}, {Name: "b", Description: "Read the data"},
		{Name: "c", Description: "Read the data"}, {Name: "d", Description: "Read the data"},
		{Name: "e"},
		{Name: "taq_9", Description: "Refresh the totals"},
	}, map[string]string{"taq_9": "Refresh totals"})
	assert.Equal(t, "\n\n## What your tools are for\n\n"+
		"- record_create: Record a new loan\n"+
		"- Read the data (4 tools, a, b among them)\n"+
		"- Refresh totals: Refresh the totals", got)
	assert.Empty(t, toolUses([]types.AgentAccessTool{{Name: "x"}}, nil))
}

// Approving a paused call runs that call, with the arguments the person was
// shown, before the model is asked anything; the model then answers from its
// result rather than being told to make the call again.
func TestRun_ResumeRunsTheApprovedCall(t *testing.T) {
	agent := activeAgent()
	agent.Access.Tools = append(agent.Access.Tools, types.AgentAccessTool{Name: "ask_tool", Permission: "ask"})
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: "ask_tool", Args: map[string]any{"record": "42"}}}},
		{Text: "Cancelled booking 42."},
	}}
	mcp := &mockMCP{result: "deleted"}
	store := &historyStore{}
	rt := newRuntimeWithStore(&mockRegistry{agent: agent}, llm, mcp, store)

	first, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "cancel 42"})
	require.NoError(t, err)
	require.Equal(t, StatusAwaitingApproval, first.Status)
	require.Empty(t, mcp.executed)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, ConversationID: store.conv.ID, ApprovedTools: []string{"ask_tool"}})
	require.NoError(t, err)
	assert.Equal(t, "Cancelled booking 42.", resp.Output)

	require.Len(t, mcp.executed, 1)
	assert.Equal(t, "ask_tool", mcp.executed[0].Name)
	assert.Equal(t, "42", mcp.executed[0].Args["record"], "the call as it was approved")

	// The model's next request ends in the call's real result, once.
	last := lastTool(llm.captured[1])
	require.Len(t, last.ToolResults, 1)
	assert.Equal(t, "1", last.ToolResults[0].CallID)
	assert.NotContains(t, last.ToolResults[0].Data, waitingPrefix)
	results := 0
	for _, m := range store.conv.Messages {
		for _, r := range m.ToolResults {
			if r.CallID == "1" {
				results++
			}
		}
		if m.Role == "user" {
			assert.Equal(t, "cancel 42", m.Content, "no made-up approval message")
		}
	}
	assert.Equal(t, 1, results, "one result per call")
}

// A conversation starts with one pair of record tools, chosen on its first
// turn and kept: the project pair when it began on a project's screen, the
// compose pair otherwise and always for a project agent, which reads its
// project's namespace with the compose tools.
func TestPlanTools_StartsWithOneRecordPair(t *testing.T) {
	_, tools := manyTools(30)
	for _, n := range append(append([]string(nil), composeRecordTools...), projectRecordTools...) {
		tools = append(tools, Tool{Name: n})
	}
	caps := Capabilities{UpfrontTools: 20, NativeToolSearch: true}
	at := func(execCtx map[string]any) types.AiConversationMessage {
		return turnContextMessage(testCtx(), activeAgent(), execCtx, time.Now())
	}
	onProject := at(map[string]any{"routePath": "/projects/42/build/modules", "routeParams": map[string]any{"projectId": "42"}})
	elsewhere := at(map[string]any{"routePath": "/compose/ns/crm/pages"})
	loaded := func(ts *toolSet) (out []string) {
		for _, tool := range ts.callable() {
			if !tool.Deferred {
				out = append(out, tool.Name)
			}
		}
		return out
	}

	assert.Equal(t, composeRecordTools, loaded(planTools(tools, caps, []types.AiConversationMessage{elsewhere}, false)))
	assert.Equal(t, composeRecordTools, loaded(planTools(tools, caps, nil, false)), "no context is no project")

	later := []types.AiConversationMessage{onProject, {Role: "user", Content: "hi"}, {Role: "assistant", Content: "Hi."}, elsewhere}
	assert.Equal(t, projectRecordTools, loaded(planTools(tools, caps, later, false)),
		"the pair is the first turn's, wherever the person is now")

	assert.Equal(t, composeRecordTools, loaded(planTools(tools, caps, []types.AiConversationMessage{onProject}, true)),
		"a project agent reads its namespace with the compose tools")
}

// A skill reaches a tool's result as its own text, which names its references;
// an agent that cannot call system_skill_lookup to read them gets them inline.
func TestAttachSkills_SendsTheSkillAndNamesItsReferences(t *testing.T) {
	lib, err := skills.LoadLibrary()
	require.NoError(t, err)

	attach := func(tool string, inline bool) string {
		results := []types.AiConversationMessage{{Role: "tool", ToolResults: []types.AiConversationToolResult{{CallID: "1", Data: "ok"}}}}
		attachSkills(results, []ToolCall{{ID: "1", Name: tool}}, lib, map[string]bool{}, inline)
		return results[0].ToolResults[0].Data
	}

	for _, tool := range []string{"compose_chart_create", "system_project_create", "system_application_source_set"} {
		got := attach(tool, false)
		assert.LessOrEqual(t, len(got), 20000, tool+": a skill's own text, not its references")
		assert.Contains(t, got, "\n## References\n", tool)
		assert.NotContains(t, got, referenceHeader, tool)
	}
	assert.NotContains(t, attach("compose_chart_create", false), "### Compare values", "the chart templates are a reference")

	inline := attach("compose_chart_create", true)
	assert.Contains(t, inline, referenceHeader+"chart_templates\n\n# Custom chart templates")
	assert.Contains(t, inline, referenceHeader+"custom_charts\n\n# Custom charts")
	assert.Equal(t, map[string]bool{"chart_building": true}, skillsIn([]types.AiConversationMessage{{Role: "tool", ToolResults: []types.AiConversationToolResult{{Data: inline}}}}),
		"an inline reference is not read back as a skill of its own")
}

// Modelling a namespace and building its pages carry the skills for that
// work, not custom_app's: a custom app is read about when one is built.
func TestAttachSkills_BuildToolsLeaveCustomAppOut(t *testing.T) {
	lib, err := skills.LoadLibrary()
	require.NoError(t, err)

	for _, tool := range []string{"compose_namespace_create", "compose_module_create", "compose_page_create", "compose_page_update"} {
		results := []types.AiConversationMessage{{Role: "tool", ToolResults: []types.AiConversationToolResult{{CallID: "1", Data: "ok"}}}}
		attachSkills(results, []ToolCall{{ID: "1", Name: tool}}, lib, map[string]bool{}, false)
		got := results[0].ToolResults[0].Data
		assert.NotContains(t, got, skillHeader+"custom_app", tool)
		assert.LessOrEqual(t, len(got), 15000, tool)
	}
}

// Every message a run saves carries the time it was saved: the question when
// the turn starts, the reply when it ends. Messages saved before times existed
// keep none.
func TestRun_StampsItsMessages(t *testing.T) {
	agent, tools := manyTools(1)
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: "demo_tool_00", Args: map[string]any{}}}},
		{Text: "the answer"},
	}}
	store := &historyStore{conv: &types.AiConversation{ID: 9, AgentID: 42, Messages: types.AiConversationMessages{
		{Role: "user", Content: "an old question"},
		{Role: "assistant", Content: "an old answer"},
	}}}
	rt := newRuntimeWithStore(&mockRegistry{agent: agent}, llm, &mockMCP{tools: tools, result: "ok"}, store)

	before := time.Now()
	_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, ConversationID: 9, Input: "a new question"})
	require.NoError(t, err)

	msgs := store.conv.Messages
	assert.Nil(t, msgs[0].CreatedAt, "an old message stays without a time")
	assert.Nil(t, msgs[1].CreatedAt)

	var question, reply *time.Time
	for _, m := range msgs[2:] {
		require.NotNil(t, m.CreatedAt, "a %s message of this run has a time", m.Role)
		assert.False(t, m.CreatedAt.Before(before.Truncate(time.Second)))
		if m.Role == "user" {
			question = m.CreatedAt
		}
		if m.Role == "assistant" && m.Content == "the answer" {
			reply = m.CreatedAt
		}
	}
	require.NotNil(t, question)
	require.NotNil(t, reply)
	assert.False(t, reply.Before(*question), "the reply comes no earlier than the question")
}
