package runtime

import (
	"context"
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

	view := &types.AiConversationToolView{Resource: "ui://test/view", Data: map[string]any{"title": "T"}}
	mcp := &viewMCP{mockMCP: mockMCP{tools: []Tool{{Name: "test_tool"}}, result: result}, view: view}
	store := &keptStore{}
	rt := Runtime(&mockRegistry{agent: agent}, toolCallingLLM(), mcp, store, nil, nil)

	var events []ToolEvent
	req.AgentID, req.Input = 42, "hi"
	req.OnTool = func(e ToolEvent) { events = append(events, e) }
	_, err := rt.Run(testCtx(), req)
	require.NoError(t, err)
	require.NotNil(t, store.last)
	return store, events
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
	store, events := runWithView(t, activeAgent(), map[string]any{"rows": []any{1}}, &AgentRequest{})

	want := &types.AiConversationToolView{Resource: "ui://test/view", Data: map[string]any{"title": "T"}}
	assert.Equal(t, []*types.AiConversationToolView{want}, storedViews(store.last), "the saved result keeps its view")

	ends := endEvents(events)
	require.Len(t, ends, 1)
	assert.Equal(t, want, ends[0].View, "the stream carries the view on the call's end")
	assert.JSONEq(t, `{"rows":[1]}`, ends[0].Result, "and the result it draws")
}

func TestRun_HiddenViewsAreNeitherStoredNorStreamed(t *testing.T) {
	agent := activeAgent()
	agent.Meta.HideViews = true
	store, events := runWithView(t, agent, map[string]any{"rows": []any{1}}, &AgentRequest{})

	assert.Equal(t, []*types.AiConversationToolView{nil}, storedViews(store.last))
	for _, e := range endEvents(events) {
		assert.Nil(t, e.View)
	}
}

func TestRun_EmptyResultHasNoView(t *testing.T) {
	store, events := runWithView(t, activeAgent(), nil, &AgentRequest{})

	assert.Equal(t, []*types.AiConversationToolView{nil}, storedViews(store.last), "an empty result draws nothing")
	for _, e := range endEvents(events) {
		assert.Nil(t, e.View)
	}
}

func TestRun_ChatAnswerHasNoView(t *testing.T) {
	store, _ := runWithView(t, activeAgent(), map[string]any{"rows": []any{1}}, &AgentRequest{ChatRoomID: 77, Unattended: true})

	assert.Equal(t, []*types.AiConversationToolView{nil}, storedViews(store.last), "Messaging draws no views")
}

func TestRun_ViewOnlyToolsWithheldWhereNoViewIsDrawn(t *testing.T) {
	tools := []Tool{{Name: "test_tool"}, {Name: "system_view_show"}}
	offered := func(agent *types.Agent, roomID uint64) []string {
		llm := &mockLLM{responses: []LLMResponse{{Text: "done"}}}
		rt := newRuntime(&mockRegistry{agent: agent}, llm, &mockMCP{tools: tools})
		_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi", ChatRoomID: roomID, Unattended: roomID != 0})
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
	assert.Equal(t, []string{"test_tool"}, offered(activeAgent(), 77), "Messaging draws no views")

	hidden := activeAgent()
	hidden.Meta.HideViews = true
	assert.Equal(t, []string{"test_tool"}, offered(hidden, 0), "an agent with views hidden")
}
