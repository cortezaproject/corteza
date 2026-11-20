package runtime

import (
	"context"
	"errors"
	"testing"

	"github.com/crusttech/human/server/system/agentic/guard"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type usageRows struct {
	rows []types.LlmUsage
	err  error
}

func (u *usageRows) Record(_ context.Context, r *types.LlmUsage) error {
	u.rows = append(u.rows, *r)
	return u.err
}

// Every model call of a run is stored once, with what it was for, the provider
// and model that answered and the four counts: the guard's check, each turn
// and the compaction between them.
func TestRun_RecordsEveryModelCall(t *testing.T) {
	store := &historyStore{conv: &types.AiConversation{ID: 9, AgentID: 42, ProjectID: 7, TenantID: 3, Messages: types.AiConversationMessages{
		{Role: "context", Content: "Current date and time: Friday."},
		{Role: "user", Content: "hello"},
		{Role: "assistant", Content: "Hi."},
	}}}
	llm := &mockLLM{
		caps: Capabilities{ContextWindow: 1000},
		responses: []LLMResponse{
			{ToolCalls: []ToolCall{{ID: "1", Name: "test_tool", Args: map[string]any{}}}, ProviderID: 5, Model: "opus",
				Usage: Usage{InputTokens: 900, CacheReadTokens: 600, CacheWriteTokens: 200, OutputTokens: 40}},
			{Text: "They asked for X; test_tool ran and returned ok.", ProviderID: 5, Model: "opus",
				Usage: Usage{InputTokens: 300, OutputTokens: 60}},
			{ToolCalls: []ToolCall{{ID: "2", Name: "test_tool", Args: map[string]any{}}}, ProviderID: 5, Model: "sonnet",
				Usage: Usage{InputTokens: 120, CacheReadTokens: 100, OutputTokens: 5}},
			{Text: "done", ProviderID: 5, Model: "sonnet", Usage: Usage{InputTokens: 130, CacheReadTokens: 110, CacheWriteTokens: 10, OutputTokens: 7}},
		},
	}
	rec := &usageRows{}
	rt := newRuntimeWithStore(&mockRegistry{agent: activeAgent()}, llm, &mockMCP{result: "ok"}, store)
	rt.SetUsageRecorder(rec)
	rt.SetProviderGuard(stubGuard{result: &guard.GuardResult{Safe: true,
		Usage: &guard.GuardUsage{ProviderID: 8, Model: "llama-guard", InputTokens: 33, OutputTokens: 2}}})

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, ConversationID: 9, Input: "do X"})
	require.NoError(t, err)
	assert.Equal(t, "done", resp.Output)

	kinds := make([]string, len(rec.rows))
	for i, r := range rec.rows {
		kinds[i] = r.Kind
		assert.Equal(t, uint64(9), r.ConversationID)
		assert.Equal(t, uint64(42), r.AgentID)
		assert.Equal(t, uint64(7), r.ProjectID)
		assert.Equal(t, uint64(3), r.TenantID)
		assert.Equal(t, uint64(1), r.CreatedBy, "the person the agent ran for")
	}
	require.Equal(t, []string{
		types.LlmUsageKindGuard, types.LlmUsageKindTurn, types.LlmUsageKindCompaction, types.LlmUsageKindTurn, types.LlmUsageKindTurn,
	}, kinds)

	assert.Equal(t, types.LlmUsage{Kind: types.LlmUsageKindGuard, LlmProviderID: 8, Model: "llama-guard", InputTokens: 33, OutputTokens: 2},
		strip(rec.rows[0]))
	assert.Equal(t, types.LlmUsage{Kind: types.LlmUsageKindTurn, LlmProviderID: 5, Model: "opus",
		InputTokens: 100, CacheReadTokens: 600, CacheWriteTokens: 200, OutputTokens: 40}, strip(rec.rows[1]),
		"input is what neither came from nor went into the cache")
	assert.Equal(t, types.LlmUsage{Kind: types.LlmUsageKindCompaction, LlmProviderID: 5, Model: "opus", InputTokens: 300, OutputTokens: 60},
		strip(rec.rows[2]))
	assert.Equal(t, "sonnet", rec.rows[4].Model)
	assert.Equal(t, 10, rec.rows[4].InputTokens)

	assert.Equal(t, 900+300+120+130, resp.Usage.InputTokens, "the run's input counts every call")
}

// TL;DR: a run answering in a Messaging conversation records that conversation
// on every model call it makes; any other run records none.
// Example: a run for room 77 makes a guard check, two turns with a compaction
// between them, and a title call, and all five rows name room 77; the same
// question asked outside Messaging names no room.
func TestRun_RecordsTheChatRoomOnEveryCall(t *testing.T) {
	store := &historyStore{conv: &types.AiConversation{ID: 9, AgentID: 42, Messages: types.AiConversationMessages{
		{Role: "context", Content: "Current date and time: Friday."},
		{Role: "user", Content: "hello"},
		{Role: "assistant", Content: "Hi."},
	}}}
	llm := &mockLLM{
		caps: Capabilities{ContextWindow: 1000},
		responses: []LLMResponse{
			{ToolCalls: []ToolCall{{ID: "1", Name: "test_tool", Args: map[string]any{}}}, Usage: Usage{InputTokens: 900}},
			{Text: "They asked for X; test_tool ran and returned ok.", Usage: Usage{InputTokens: 300}},
			{Text: "done", Usage: Usage{InputTokens: 130}},
			{Text: "Asking for X", Usage: Usage{InputTokens: 20}},
		},
	}
	rec := &usageRows{}
	rt := newRuntimeWithStore(&mockRegistry{agent: activeAgent()}, llm, &mockMCP{result: "ok"}, store)
	rt.SetUsageRecorder(rec)
	rt.SetProviderGuard(stubGuard{result: &guard.GuardResult{Safe: true, Usage: &guard.GuardUsage{InputTokens: 33}}})

	_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, ConversationID: 9, Input: "do X", ChatRoomID: 77, Titled: true})
	require.NoError(t, err)

	kinds := make([]string, len(rec.rows))
	for i, r := range rec.rows {
		kinds[i] = r.Kind
		assert.Equal(t, uint64(77), r.ChatRoomID, "the %s call", r.Kind)
	}
	require.Equal(t, []string{
		types.LlmUsageKindGuard, types.LlmUsageKindTurn, types.LlmUsageKindCompaction, types.LlmUsageKindTurn, types.LlmUsageKindTitle,
	}, kinds)

	rec.rows = nil
	_, err = rt.Run(testCtx(), &AgentRequest{AgentID: 42, ConversationID: 9, Input: "do Y"})
	require.NoError(t, err)
	require.NotEmpty(t, rec.rows)
	for _, r := range rec.rows {
		assert.Zero(t, r.ChatRoomID, "a run outside Messaging names no room")
	}
}

// A call that cannot be stored costs the record, not the run.
func TestRun_UnrecordedCallDoesNotFailTheRun(t *testing.T) {
	llm := &mockLLM{responses: []LLMResponse{{Text: "hello", ProviderID: 5, Model: "opus", Usage: Usage{InputTokens: 10, OutputTokens: 1}}}}
	rec := &usageRows{err: errors.New("database is down")}
	rt := newRuntimeWithStore(&mockRegistry{agent: activeAgent()}, llm, &mockMCP{result: "ok"}, &idStore{id: 9})
	rt.SetUsageRecorder(rec)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi"})
	require.NoError(t, err)
	assert.Equal(t, "hello", resp.Output)
	assert.Len(t, rec.rows, 1)
}

// strip keeps what a call itself decides: the kind, the provider, the model
// and the counts.
func strip(r types.LlmUsage) types.LlmUsage {
	return types.LlmUsage{Kind: r.Kind, LlmProviderID: r.LlmProviderID, Model: r.Model,
		InputTokens: r.InputTokens, CacheReadTokens: r.CacheReadTokens, CacheWriteTokens: r.CacheWriteTokens, OutputTokens: r.OutputTokens}
}
