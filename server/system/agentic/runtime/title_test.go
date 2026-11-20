package runtime

import (
	"errors"
	"strings"
	"testing"

	"github.com/crusttech/human/server/pkg/auth"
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

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "build me a coaster tracker", Titled: true})
	require.NoError(t, err)
	assert.Equal(t, "the answer", resp.Output)
	assert.Equal(t, "Coaster tracker", store.conv.Title)
	require.Len(t, llm.capturedPrompts, 2)
	assert.Equal(t, titlePrompt, llm.capturedPrompts[1])
	assert.Empty(t, llm.capturedTools[1], "the title call offers no tools")
	assert.Contains(t, llm.captured[1][0].Content, "build me a coaster tracker")
	assert.Contains(t, llm.captured[1][0].Content, "the answer")

	_, err = rt.Run(testCtx(), &AgentRequest{AgentID: 42, ConversationID: 9, Input: "add a ride log", Titled: true})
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

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "a question", Titled: true})
	require.NoError(t, err)
	assert.Equal(t, "the answer", resp.Output)
	assert.Empty(t, store.conv.Title)
	last := store.conv.Messages[len(store.conv.Messages)-1]
	assert.Equal(t, "the answer", last.Content)
}

// Only a run that asks for a title gets one: an automation's does not.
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

// A run that ends without an answer still names its conversation, from the
// question alone, and the person's screens hear the name.
func TestRun_TitlesWithoutAnAnswer(t *testing.T) {
	type heard struct {
		user, conv uint64
		title      string
	}

	t.Run("a failed run", func(t *testing.T) {
		agent, tools := manyTools(1)
		llm := &mockLLM{
			responses:  []LLMResponse{{}, {Text: "Ride log question"}},
			callErrors: []error{errors.New("provider refused the request"), nil},
		}
		store := &historyStore{}
		rt := newRuntimeWithStore(&mockRegistry{agent: agent}, llm, &mockMCP{tools: tools, result: "ok"}, store)
		var got []heard
		rt.SetOnTitle(func(u, c uint64, title string) { got = append(got, heard{u, c, title}) })

		_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "how do I log a ride?", Titled: true})
		require.Error(t, err)
		require.NotNil(t, store.conv)
		assert.Equal(t, "Ride log question", store.conv.Title)
		last := llm.captured[len(llm.captured)-1][0].Content
		assert.Contains(t, last, "how do I log a ride?")
		assert.NotContains(t, last, "Reply:", "no reply to name it from")
		require.Len(t, got, 1)
		me := auth.GetIdentityFromContext(testCtx()).Identity()
		assert.Equal(t, heard{me, 9, "Ride log question"}, got[0], "the screens of whoever ran it")
	})

	t.Run("a run waiting for an approval", func(t *testing.T) {
		llm := toolCallingLLM()
		llm.responses = append(llm.responses[:1], LLMResponse{Text: "Approval needed"})
		store := &historyStore{}
		rt := newRuntimeWithStore(&mockRegistry{agent: askingAgent()}, llm, &mockMCP{}, store)

		resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "do it", Titled: true})
		require.NoError(t, err)
		require.Equal(t, StatusAwaitingApproval, resp.Status)
		assert.Equal(t, "Approval needed", store.conv.Title)
	})

	t.Run("a chatbot's run stores no webapp notice", func(t *testing.T) {
		agent, tools := manyTools(1)
		llm := &mockLLM{
			responses:  []LLMResponse{{}, {Text: "Opening hours"}},
			callErrors: []error{errors.New("provider refused the request"), nil},
		}
		store := &historyStore{}
		rt := newRuntimeWithStore(&mockRegistry{agent: agent}, llm, &mockMCP{tools: tools, result: "ok"}, store)

		_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "when are you open?", Titled: true})
		require.Error(t, err)
		assert.Equal(t, "Opening hours", store.conv.Title)
		for _, m := range store.conv.Messages {
			assert.Empty(t, m.Code, "a notice is the webapp's")
		}
	})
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
