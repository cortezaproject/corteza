package runtime

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/pkg/weblink"
	"github.com/crusttech/human/server/pkg/weburl"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TL;DR: the model reads each link into @Human a person wrote with what it
// points at, on every call of the run and on later turns, while the
// conversation keeps the message as it was typed.
// Example: "can you see /agentic/12/edit" is what the conversation holds; the
// model reads `can you see /agentic/12/edit (agent 12, "Triage")`.
func TestRun_TheModelReadsWhatALinkPointsAt(t *testing.T) {
	weblink.Register("system:agent", func(_ context.Context, ref weburl.Ref) (string, string, error) {
		return "Triage", "", nil
	})
	agent, tools := manyTools(1)
	llm := &mockLLM{
		responses: []LLMResponse{
			{ToolCalls: []ToolCall{{ID: "1", Name: loadToolsName, Args: map[string]any{"names": []any{"demo_tool_00"}}}}},
			{Text: "first answer"},
			{Text: "second answer"},
		},
	}
	store := &historyStore{}
	rt := newRuntimeWithStore(&mockRegistry{agent: agent}, llm, &mockMCP{tools: tools, result: "ok"}, store)

	first, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "can you see /agentic/12/edit"})
	require.NoError(t, err)
	_, err = rt.Run(testCtx(), &AgentRequest{AgentID: 42, ConversationID: first.ConversationID, Input: "and https://elsewhere.example/agentic/12/edit?"})
	require.NoError(t, err)

	named := `can you see /agentic/12/edit (agent 12, "Triage")`
	require.Len(t, llm.captured, 3)
	for i, call := range llm.captured {
		assert.Equal(t, named, call[1].Content, "call %d", i)
	}
	last := llm.captured[2]
	assert.Equal(t, "and https://elsewhere.example/agentic/12/edit?", last[len(last)-1].Content)

	var typed []string
	for _, m := range store.conv.Messages {
		if m.Role == "user" {
			typed = append(typed, m.Content)
		}
	}
	assert.Equal(t, []string{"can you see /agentic/12/edit", "and https://elsewhere.example/agentic/12/edit?"}, typed)
}
