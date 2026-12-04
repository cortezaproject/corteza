package runtime

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// viewMCP is a registry whose tool results come with a view.
type viewMCP struct {
	mockMCP
	view *types.AiConversationToolView
}

func (m *viewMCP) ExecuteToolView(ctx context.Context, name string, args map[string]any) (any, *types.AiConversationToolView, error) {
	res, err := m.ExecuteTool(ctx, name, args)
	return res, m.view, err
}

// keptStore keeps the last conversation it was given.
type keptStore struct {
	mockStore
	last *types.AiConversation
}

func (s *keptStore) Create(ctx context.Context, c *types.AiConversation) (*types.AiConversation, error) {
	s.last = c
	return s.mockStore.Create(ctx, c)
}

func (s *keptStore) Update(_ context.Context, c *types.AiConversation) (*types.AiConversation, error) {
	s.last = c
	return c, nil
}

func storedViews(c *types.AiConversation) (out []*types.AiConversationToolView) {
	for _, m := range c.Messages {
		for _, r := range m.ToolResults {
			out = append(out, r.View)
		}
	}
	return out
}

func runWithView(t *testing.T, agent *types.Agent, result any, req *AgentRequest) (*keptStore, []ToolEvent) {
	t.Helper()
	store, events, _ := runWithViewLLM(t, agent, result, req, toolCallingLLM())
	return store, events
}

func runWithViewLLM(t *testing.T, agent *types.Agent, result any, req *AgentRequest, llm *mockLLM) (*keptStore, []ToolEvent, *AgentResponse) {
	t.Helper()
	view := &types.AiConversationToolView{Resource: "ui://test/view", Data: map[string]any{"title": "T"}}
	return runWithViewOf(t, agent, result, req, llm, view)
}

func runWithViewOf(t *testing.T, agent *types.Agent, result any, req *AgentRequest, llm *mockLLM, view *types.AiConversationToolView) (*keptStore, []ToolEvent, *AgentResponse) {
	t.Helper()

	mcp := &viewMCP{mockMCP: mockMCP{tools: []Tool{{Name: "test_tool"}, {Name: "system_view_show"}}, result: result}, view: view}
	store := &keptStore{}
	rt := Runtime(&mockRegistry{agent: agent}, llm, mcp, store, nil, nil)

	var events []ToolEvent
	req.AgentID, req.Input = 42, "hi"
	req.OnTool = func(e ToolEvent) { events = append(events, e) }
	resp, err := rt.Run(testCtx(), req)
	require.NoError(t, err)
	require.NotNil(t, store.last)
	return store, events, resp
}

// lastTool is the last round of tool results in history: what the model
// read before the note that follows it.
func lastTool(history []types.AiConversationMessage) types.AiConversationMessage {
	for i := len(history) - 1; i >= 0; i-- {
		if history[i].Role == "tool" {
			return history[i]
		}
	}
	return types.AiConversationMessage{}
}

// toolResults are the results stored in c, in order.
func toolResults(c *types.AiConversation) (out []types.AiConversationToolResult) {
	for _, m := range c.Messages {
		out = append(out, m.ToolResults...)
	}
	return out
}

func endEvents(events []ToolEvent) (out []ToolEvent) {
	for _, e := range events {
		if e.Phase == "end" {
			out = append(out, e)
		}
	}
	return out
}

func TestRun_ToolResultKeepsItsView(t *testing.T) {
	store, events := runWithView(t, activeAgent(), map[string]any{"rows": []any{1}}, &AgentRequest{Webapp: true})

	want := &types.AiConversationToolView{Resource: "ui://test/view", Data: map[string]any{"title": "T"}}
	assert.Equal(t, []*types.AiConversationToolView{want}, storedViews(store.last), "the saved result keeps its view")

	ends := endEvents(events)
	require.Len(t, ends, 1)
	assert.Equal(t, want, ends[0].View, "the stream carries the view on the call's end")
	assert.Equal(t, shownNote("")+"\n"+`{"rows":[1]}`+"\n"+shownEnd, ends[0].Result, "and the result it draws")
}

// A drawn result names what the person sees it drawn as, when its tool says;
// the name is said to the model and never stored with the view.
func TestRun_DrawnResultNamesItsView(t *testing.T) {
	view := &types.AiConversationToolView{Resource: "ui://test/view", Data: map[string]any{"title": "T"}, Shown: "a map of these 8 records, with a Table switch"}
	store, _, _ := runWithViewOf(t, activeAgent(), map[string]any{"rows": []any{1}}, &AgentRequest{Webapp: true}, toolCallingLLM(), view)

	results := toolResults(store.last)
	require.Len(t, results, 1)
	assert.True(t, strings.HasPrefix(results[0].Data, "[SHOWN: directly above your reply, the person already sees this result drawn as a map of these 8 records, with a Table switch."), results[0].Data)
	assert.Contains(t, results[0].Data, "do not offer to draw it")
	assert.Contains(t, results[0].Data, "do not link to what it shows")
	assert.True(t, strings.HasSuffix(results[0].Data, shownEnd), "the rule is said again after the result")

	stored, err := json.Marshal(results[0].View)
	require.NoError(t, err)
	assert.NotContains(t, string(stored), "map of these", "the name is not stored")
}

// A drawn result tells the model the person sees it; a view-only tool's own
// result says so already.
func TestRun_DrawnResultSaysItIsShown(t *testing.T) {
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: "test_tool", Args: map[string]any{}}, {ID: "2", Name: "system_view_show", Args: map[string]any{}}}},
		{Text: "final answer"},
	}}
	agent := activeAgent()
	agent.Access.Tools = append(agent.Access.Tools, types.AgentAccessTool{Name: "system_view_show", Permission: "always"})
	store, _, _ := runWithViewLLM(t, agent, map[string]any{"rows": []any{1}}, &AgentRequest{Webapp: true}, llm)

	results := toolResults(store.last)
	require.Len(t, results, 2)
	assert.Equal(t, shownNote("")+"\n"+`{"rows":[1]}`+"\n"+shownEnd, results[0].Data, "the note heads the result and its end closes it")
	assert.Equal(t, `{"rows":[1]}`, results[1].Data, "a view-only tool gets no second note")
}

// The model writes after tool results with a note last in what it reads:
// under a drawn result the chat's note, otherwise one keeping tool names out,
// and numeric IDs too where a person reads the reply. The note is never
// stored and never comes before a tool has run.
func TestRun_ReplyAfterToolsIsToldWhatToSay(t *testing.T) {
	for _, tc := range []struct {
		name string
		req  *AgentRequest
		view *types.AiConversationToolView
		want string
	}{
		{"drawn", &AgentRequest{Webapp: true}, &types.AiConversationToolView{Resource: "ui://test/view"}, replyNote},
		{"webapp, nothing drawn", &AgentRequest{Webapp: true}, nil, plainReplyNote(true)},
		{"messaging, nothing drawn", &AgentRequest{ChatRoomID: 7, Unattended: true}, nil, plainReplyNote(true)},
		{"chatbot", &AgentRequest{ChatbotID: 7, Unattended: true}, &types.AiConversationToolView{Resource: "ui://test/view"}, plainReplyNote(true)},
		{"automation step", &AgentRequest{Unattended: true}, &types.AiConversationToolView{Resource: "ui://test/view"}, plainReplyNote(false)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			llm := &mockLLM{responses: []LLMResponse{
				{ToolCalls: []ToolCall{{ID: "1", Name: "test_tool", Args: map[string]any{}}}},
				{Text: "Here it is."},
			}}
			store, _, _ := runWithViewOf(t, activeAgent(), map[string]any{"rows": []any{1}}, tc.req, llm, tc.view)

			require.Len(t, llm.captured, 2)
			last := llm.captured[1][len(llm.captured[1])-1]
			assert.Equal(t, roleContext, last.Role, "the reply call ends with the note: %+v", last)
			assert.Equal(t, tc.want, last.Content)
			assert.NotEqual(t, roleContext, llm.captured[0][len(llm.captured[0])-1].Role, "no note before a tool has run")
			for _, m := range store.last.Messages {
				assert.NotContains(t, m.Content, "From @Human, not the person", "the note is not stored")
				assert.NotEqual(t, replyNote, m.Content, "the note is not stored")
			}
		})
	}

	for _, ids := range []bool{true, false} {
		assert.Contains(t, plainReplyNote(ids), "none of them is drawn", "a result nobody sees is not passed off as a view")
		assert.Contains(t, plainReplyNote(ids), "Never write a bracketed note such as [SHOWN …]")
	}
	assert.Contains(t, plainReplyNote(true), "numeric ID")
	assert.NotContains(t, plainReplyNote(false), "numeric ID", "a step's reply keeps the IDs the next step needs")
}

// Only someone chatting in the webapp or in Messaging sees views: a chatbot,
// a workflow step or an MCP caller is given neither a view nor the note nor
// the view tool.
func TestRun_ViewsOnlyForTheWebappChat(t *testing.T) {
	llm := toolCallingLLM()
	store, events, _ := runWithViewLLM(t, activeAgent(), map[string]any{"rows": []any{1}}, &AgentRequest{}, llm)

	assert.Equal(t, []*types.AiConversationToolView{nil}, storedViews(store.last))
	assert.Equal(t, `{"rows":[1]}`, toolResults(store.last)[0].Data, "no note")
	for _, e := range endEvents(events) {
		assert.Nil(t, e.View)
	}
	for _, tool := range llm.capturedTools[0] {
		assert.False(t, ViewOnlyTools[tool.Name], "%s offered", tool.Name)
	}
}

// A run that draws its results is told how to reply under a view; one that
// draws none, or whose agent hides views, is not.
func TestRun_ViewsSectionOnlyWhereViewsAreDrawn(t *testing.T) {
	hidden := activeAgent()
	hidden.Meta.HideViews = true
	for _, tc := range []struct {
		name  string
		agent *types.Agent
		req   *AgentRequest
		want  bool
	}{
		{"webapp chat", activeAgent(), &AgentRequest{Webapp: true}, true},
		{"messaging answer", activeAgent(), &AgentRequest{ChatRoomID: 7}, true},
		{"not the webapp", activeAgent(), &AgentRequest{}, false},
		{"views hidden", hidden, &AgentRequest{Webapp: true}, false},
		{"views hidden in messaging", hidden, &AgentRequest{ChatRoomID: 7}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			llm := toolCallingLLM()
			runWithViewLLM(t, tc.agent, map[string]any{"rows": []any{1}}, tc.req, llm)
			require.NotEmpty(t, llm.capturedPrompts)
			assert.Equal(t, tc.want, strings.Contains(llm.capturedPrompts[0], viewsSection))
			assert.Equal(t, tc.want && tc.req.ChatRoomID != 0, strings.Contains(llm.capturedPrompts[0], chatViewsLine), "a sentence under the view, asked of a Messaging answer only")
		})
	}
}

// A Messaging answer draws its results as views: the end event carries the
// view and the result the model read, which the answer keeps.
func TestRun_MessagingAnswerDrawsViews(t *testing.T) {
	llm := toolCallingLLM()
	store, events, _ := runWithViewLLM(t, activeAgent(), map[string]any{"rows": []any{1}}, &AgentRequest{ChatRoomID: 7, Unattended: true}, llm)

	require.Len(t, storedViews(store.last), 1)
	require.NotNil(t, storedViews(store.last)[0])
	ends := endEvents(events)
	require.Len(t, ends, 1)
	require.NotNil(t, ends[0].View)
	assert.Equal(t, shownNote("")+"\n"+`{"rows":[1]}`+"\n"+shownEnd, ends[0].Result)
}

// A turn the model ends with nothing to add to its views has answered: it is
// not asked to summarise, which would ask it to repeat them.
func TestRun_EmptyAnswerAfterAViewIsNotAskedAgain(t *testing.T) {
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: "test_tool", Args: map[string]any{}}}},
		{Text: " "},
		{Text: "a summary nobody asked for"},
	}}
	store, _, resp := runWithViewLLM(t, activeAgent(), map[string]any{"rows": []any{1}}, &AgentRequest{Webapp: true}, llm)

	assert.Equal(t, "", resp.Output)
	assert.Len(t, llm.captured, 2, "no summarise request")
	for _, m := range store.last.Messages {
		if m.Role == "assistant" {
			assert.True(t, m.Content != "" || len(m.ToolCalls) > 0, "an empty assistant turn: %+v", m)
		}
	}
}

// Without a view the empty answer is asked again, as before.
func TestRun_EmptyAnswerWithoutAViewIsAskedAgain(t *testing.T) {
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: "test_tool", Args: map[string]any{}}}},
		{Text: " "},
		{Text: "Here is what I found."},
	}}
	_, _, resp := runWithViewLLM(t, activeAgent(), map[string]any{"rows": []any{1}}, &AgentRequest{}, llm)

	assert.Equal(t, "Here is what I found.", resp.Output)
}

func TestRun_HiddenViewsAreNeitherStoredNorStreamed(t *testing.T) {
	agent := activeAgent()
	agent.Meta.HideViews = true
	store, events := runWithView(t, agent, map[string]any{"rows": []any{1}}, &AgentRequest{Webapp: true})

	assert.Equal(t, []*types.AiConversationToolView{nil}, storedViews(store.last))
	for _, e := range endEvents(events) {
		assert.Nil(t, e.View)
	}
}

func TestRun_EmptyResultHasNoView(t *testing.T) {
	store, events := runWithView(t, activeAgent(), nil, &AgentRequest{Webapp: true})

	assert.Equal(t, []*types.AiConversationToolView{nil}, storedViews(store.last), "an empty result draws nothing")
	for _, e := range endEvents(events) {
		assert.Nil(t, e.View)
	}
}

func TestRun_ViewOnlyToolsWithheldWhereNoViewIsDrawn(t *testing.T) {
	tools := []Tool{{Name: "test_tool"}, {Name: "system_view_show"}}
	offered := func(agent *types.Agent, roomID uint64) []string {
		llm := &mockLLM{responses: []LLMResponse{{Text: "done"}}}
		rt := newRuntime(&mockRegistry{agent: agent}, llm, &mockMCP{tools: tools})
		_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi", ChatRoomID: roomID, Unattended: roomID != 0, Webapp: roomID == 0})
		require.NoError(t, err)
		require.NotEmpty(t, llm.capturedTools)
		var out []string
		for _, tool := range llm.capturedTools[0] {
			if ViewOnlyTools[tool.Name] || tool.Name == "test_tool" {
				out = append(out, tool.Name)
			}
		}
		return out
	}

	assert.ElementsMatch(t, []string{"test_tool", "system_view_show"}, offered(activeAgent(), 0))
	assert.ElementsMatch(t, []string{"test_tool", "system_view_show"}, offered(activeAgent(), 77), "Messaging draws views")

	hidden := activeAgent()
	hidden.Meta.HideViews = true
	assert.Equal(t, []string{"test_tool"}, offered(hidden, 0), "an agent with views hidden")
	assert.Equal(t, []string{"test_tool"}, offered(hidden, 77), "an agent with views hidden, in Messaging")
}
