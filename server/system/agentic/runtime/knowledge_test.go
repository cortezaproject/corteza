package runtime

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type kbStore map[uint64]*types.KnowledgeBase

func (s kbStore) FindByID(_ context.Context, id uint64) (*types.KnowledgeBase, error) {
	if kb, ok := s[id]; ok {
		return kb, nil
	}
	return nil, fmt.Errorf("not found")
}

// fakeKnowledge answers every search with the same passages and remembers
// what it was asked.
type fakeKnowledge struct {
	hits  []KnowledgeHit
	asked []string
}

func (f *fakeKnowledge) SearchForAgent(_ context.Context, ids []uint64, query string, limit int) ([]KnowledgeHit, error) {
	f.asked = append(f.asked, fmt.Sprintf("%v %q %d", ids, query, limit))
	if limit < len(f.hits) {
		return f.hits[:limit], nil
	}
	return f.hits, nil
}

var refundHits = []KnowledgeHit{
	{Kind: "file", KnowledgeBaseID: 7, SourceID: 70, AttachmentID: 700, Title: "refunds.pdf", Ref: "page 2", Text: "Refunds are paid within 14 days."},
	{Kind: "record", KnowledgeBaseID: 7, NamespaceID: 1, ModuleID: 2, RecordID: 3, Title: "Order 10423", Ref: "Orders", Text: "Notes: refund approved"},
}

func knowledgeAgent(citations *bool) *types.Agent {
	return &types.Agent{
		ID: 42, Status: "active",
		Behavior: types.AgentBehavior{
			KnowledgeBases: types.KnowledgeBaseIDList{7},
			PlatformRules:  types.AgentPlatformRules{Citations: citations},
		},
	}
}

func knowledgeRuntime(agent *types.Agent, kb *types.KnowledgeBase, llm *mockLLM, search *fakeKnowledge) (*runtime, *historyStore, *mockMCP) {
	store := &historyStore{}
	mcp := &mockMCP{result: "ok"}
	rt := Runtime(&mockRegistry{agent: agent}, llm, mcp, store, kbStore{7: kb}, nil)
	rt.SetKnowledgeSearcher(search)
	return rt, store, mcp
}

func lastAssistant(t *testing.T, s *historyStore) types.AiConversationMessage {
	t.Helper()
	for i := len(s.conv.Messages) - 1; i >= 0; i-- {
		if s.conv.Messages[i].Role == "assistant" {
			return s.conv.Messages[i]
		}
	}
	t.Fatal("no assistant message")
	return types.AiConversationMessage{}
}

// An agent with a knowledge base gets a search tool that searches that
// knowledge base, whatever the model asks; the prompt names the knowledge
// base and never lists module fields; a cited passage is kept on the reply.
func TestRun_KnowledgeSearchTool(t *testing.T) {
	kb := &types.KnowledgeBase{ID: 7, Title: "Support handbook", Description: "Refunds and shipping.", Context: &types.KnowledgeBaseContext{
		Namespaces: []types.KnowledgeBaseNamespaceContext{{NamespaceID: 1, ModuleIDs: types.KnowledgeBaseIDList{2}}},
	}}
	search := &fakeKnowledge{hits: refundHits}
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: knowledgeToolName, Args: map[string]any{"query": "refund time", "limit": float64(2), "knowledgeBases": "999"}}}},
		{Text: "Refunds take 14 days [1]."},
	}}
	rt, store, mcp := knowledgeRuntime(knowledgeAgent(nil), kb, llm, search)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "How long do refunds take?"})
	require.NoError(t, err)

	require.Contains(t, toolNames(llm.capturedTools[0]), knowledgeToolName)
	assert.Contains(t, llm.capturedPrompts[0], "### Support handbook\n\nRefunds and shipping.")
	assert.Contains(t, llm.capturedPrompts[0], "like [2]")
	assert.NotContains(t, llm.capturedPrompts[0], "Module:")

	assert.Equal(t, []string{`[7] "refund time" 2`}, search.asked, "the agent's own knowledge base, at the limit asked")
	assert.Empty(t, mcp.executed, "the search does not go through the tool registry")

	toolResult := llm.captured[1][len(llm.captured[1])-1].ToolResults[0].Data
	assert.Contains(t, toolResult, `"n":1`)
	assert.Contains(t, toolResult, `"where":"page 2"`)

	assert.Equal(t, "Refunds take 14 days [1].", resp.Output)
	reply := lastAssistant(t, store)
	require.Len(t, reply.Sources, 1, "only the cited passage")
	assert.Equal(t, 1, reply.Sources[0].N)
	assert.True(t, reply.Sources[0].Cited)
	assert.Equal(t, uint64(700), reply.Sources[0].AttachmentID)
	assert.Equal(t, "Refunds are paid within 14 days.", reply.Sources[0].Text)
	assert.Equal(t, reply.Sources, resp.Sources, "the response carries what the reply keeps")
}

// Auto-retrieve puts the best passages ahead of the question, as a context
// message, before the model is asked anything.
func TestRun_KnowledgeAutoRetrieve(t *testing.T) {
	kb := &types.KnowledgeBase{ID: 7, Title: "Handbook", AutoRetrieve: true}
	search := &fakeKnowledge{hits: append(append([]KnowledgeHit{}, refundHits...), KnowledgeHit{Kind: "url", Title: "Extra", Text: "x"}, KnowledgeHit{Kind: "url", Title: "More", Text: "y"})}
	llm := &mockLLM{responses: []LLMResponse{{Text: "Within 14 days [1], as Order 10423 shows [2]."}}}
	rt, store, _ := knowledgeRuntime(knowledgeAgent(nil), kb, llm, search)

	_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "refund time?"})
	require.NoError(t, err)

	assert.Equal(t, []string{`[7] "refund time?" 3`}, search.asked)
	sent := llm.captured[0]
	require.Len(t, sent, 3, "turn context, knowledge, question")
	assert.Equal(t, roleContext, sent[1].Role)
	assert.True(t, strings.HasPrefix(sent[1].Content, "## KNOWLEDGE"))
	assert.Contains(t, sent[1].Content, "Order 10423")
	assert.NotContains(t, sent[1].Content, "More", "three passages, not four")
	assert.Equal(t, "refund time?", sent[2].Content)

	reply := lastAssistant(t, store)
	require.Len(t, reply.Sources, 2)
	assert.Equal(t, uint64(3), reply.Sources[1].RecordID)

	t.Run("off, nothing is added", func(t *testing.T) {
		kb.AutoRetrieve = false
		search.asked = nil
		llm := &mockLLM{responses: []LLMResponse{{Text: "ok"}}}
		rt, _, _ := knowledgeRuntime(knowledgeAgent(nil), kb, llm, search)
		_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "refund time?"})
		require.NoError(t, err)
		assert.Empty(t, search.asked)
		assert.Len(t, llm.captured[0], 2)
	})
}

// With the Citations rule off the passages carry no numbers, the prompt asks
// for none, stray markers are taken out and the reply keeps no sources.
func TestRun_KnowledgeCitationsOff(t *testing.T) {
	off := false
	kb := &types.KnowledgeBase{ID: 7, Title: "Handbook"}
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: knowledgeToolName, Args: map[string]any{"query": "refund"}}}},
		{Text: "Refunds take 14 days [1]. See section [12] of the law."},
	}}
	rt, store, _ := knowledgeRuntime(knowledgeAgent(&off), kb, llm, &fakeKnowledge{hits: refundHits})

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "refund?"})
	require.NoError(t, err)

	assert.NotContains(t, llm.capturedPrompts[0], "like [2]")
	toolResult := llm.captured[1][len(llm.captured[1])-1].ToolResults[0].Data
	assert.NotContains(t, toolResult, `"n":`)

	assert.Equal(t, "Refunds take 14 days. See section [12] of the law.", resp.Output, "a number no passage had stays")
	reply := lastAssistant(t, store)
	assert.Equal(t, resp.Output, reply.Content)
	assert.Empty(t, reply.Sources)
	assert.Empty(t, resp.Sources)
}

// A reply that cites nothing keeps what it was given, marked uncited; an
// automation run and a chatbot's, whose widget shows no sources, cite nothing.
func TestCitations_Settle(t *testing.T) {
	c := newCitations(true)
	c.add(refundHits)
	c.add(refundHits[:1])
	require.Len(t, c.sources, 2, "a passage found twice keeps its number")

	_, sources := c.settle("Nothing cited.")
	require.Len(t, sources, 2)
	assert.False(t, sources[0].Cited)

	_, sources = c.settle("Both [1, 2], and a stray [9].")
	require.Len(t, sources, 2)
	assert.True(t, sources[0].Cited && sources[1].Cited)

	on := knowledgeAgent(nil)
	assert.True(t, citesKnowledge(on, &AgentRequest{}))
	assert.False(t, citesKnowledge(on, &AgentRequest{Unattended: true}))
	assert.False(t, citesKnowledge(on, &AgentRequest{Unattended: true, ChatbotID: 5}))
}
