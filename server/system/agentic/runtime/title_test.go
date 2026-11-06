package runtime

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The first reply in a conversation gets it a title, written by one more call
// to the agent's model; later turns keep that title.
func TestRun_WritesATitleOnce(t *testing.T) {
	agent, tools := manyTools(1)
	llm := &mockLLM{responses: []LLMResponse{
		{Text: "the answer"},
		{Text: "\"Coaster tracker.\"\nmore"},
		{Text: "the second answer"},
	}}
	store := &historyStore{}
	rt := newRuntimeWithStore(&mockRegistry{agent: agent}, llm, &mockMCP{tools: tools, result: "ok"}, store)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "build me a coaster tracker", Webapp: true})
	require.NoError(t, err)
	assert.Equal(t, "the answer", resp.Output)
	assert.Equal(t, "Coaster tracker", store.conv.Title)
	require.Len(t, llm.capturedPrompts, 2)
	assert.Equal(t, titlePrompt, llm.capturedPrompts[1])
	assert.Empty(t, llm.capturedTools[1], "the title call offers no tools")
	assert.Contains(t, llm.captured[1][0].Content, "build me a coaster tracker")
	assert.Contains(t, llm.captured[1][0].Content, "the answer")

	_, err = rt.Run(testCtx(), &AgentRequest{AgentID: 42, ConversationID: 9, Input: "add a ride log", Webapp: true})
	require.NoError(t, err)
	assert.Len(t, llm.capturedPrompts, 3, "a later turn asks for no title")
	assert.Equal(t, "Coaster tracker", store.conv.Title)
}

// A title call that fails leaves the conversation as the run wrote it.
func TestRun_KeepsTheReplyWhenTheTitleFails(t *testing.T) {
	agent, tools := manyTools(1)
	llm := &mockLLM{
		responses:  []LLMResponse{{Text: "the answer"}},
		callErrors: []error{nil, errors.New("provider down")},
	}
	store := &historyStore{}
	rt := newRuntimeWithStore(&mockRegistry{agent: agent}, llm, &mockMCP{tools: tools, result: "ok"}, store)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "a question", Webapp: true})
	require.NoError(t, err)
	assert.Equal(t, "the answer", resp.Output)
	assert.Empty(t, store.conv.Title)
	last := store.conv.Messages[len(store.conv.Messages)-1]
	assert.Equal(t, "the answer", last.Content)
}

// Only a run that asks for a title gets one: an automation's or a chatbot's
// does not.
func TestRun_NoTitleUnlessAsked(t *testing.T) {
	agent, tools := manyTools(1)
	llm := &mockLLM{responses: []LLMResponse{{Text: "the answer"}}}
	store := &historyStore{}
	rt := newRuntimeWithStore(&mockRegistry{agent: agent}, llm, &mockMCP{tools: tools, result: "ok"}, store)

	_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "a question"})
	require.NoError(t, err)
	assert.Len(t, llm.capturedPrompts, 1)
	assert.Empty(t, store.conv.Title)
}

func TestCleanTitle(t *testing.T) {
	for in, want := range map[string]string{
		"Coaster tracker":               "Coaster tracker",
		"  \"Coaster   tracker.\"  ":    "Coaster tracker",
		"**Leads this week**\nBecause…": "Leads this week",
		"# Šifrant strank":              "Šifrant strank",
		"":                              "",
	} {
		assert.Equal(t, want, cleanTitle(in), in)
	}
	assert.Equal(t, 200, len([]rune(cleanTitle(strings.Repeat("ž", 300)))))
}
