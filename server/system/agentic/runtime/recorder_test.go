package runtime

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type recordedKey struct{}

// recordingRecorder keeps what a run recorded, in order, and marks the
// contexts it hands out with the entry they run under.
type recordingRecorder struct {
	entries []string
	run     RunRecord
	toolErr []error
}

func (r *recordingRecorder) RunStarted(ctx context.Context, _ *types.Agent) (context.Context, func(RunRecord)) {
	r.entries = append(r.entries, "run")
	return context.WithValue(ctx, recordedKey{}, "run"), func(run RunRecord) {
		r.entries = append(r.entries, "run finished")
		r.run = run
	}
}

func (r *recordingRecorder) ToolCalled(ctx context.Context, _ *types.Agent, tool, risk string) (context.Context, func(error)) {
	r.entries = append(r.entries, "called "+tool+" ("+risk+") under "+ctx.Value(recordedKey{}).(string))
	return context.WithValue(ctx, recordedKey{}, tool), func(err error) {
		r.toolErr = append(r.toolErr, err)
	}
}

func (r *recordingRecorder) ToolRefused(_ context.Context, _ *types.Agent, tool, _ string) {
	r.entries = append(r.entries, "refused "+tool)
}

func (r *recordingRecorder) ToolHeld(_ context.Context, _ *types.Agent, tool, _ string) {
	r.entries = append(r.entries, "held "+tool)
}

func (r *recordingRecorder) GuardBlocked(_ context.Context, _ *types.Agent, _, source string) {
	r.entries = append(r.entries, "blocked "+source)
}

// A run leaves one entry, the cause of the tool calls it made; a tool runs
// under its own call's entry; a refused or held call is recorded as such.
func TestRun_RecordsWhatTheAgentDid(t *testing.T) {
	agent := activeAgent()
	agent.Access.Tools = append(agent.Access.Tools, types.AgentAccessTool{Name: "ask_tool", Permission: "ask"})
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: "test_tool", Args: map[string]any{}}, {ID: "2", Name: "secret_tool", Args: map[string]any{}}}},
		{ToolCalls: []ToolCall{{ID: "3", Name: "ask_tool", Args: map[string]any{}}}, ProviderID: 7, Model: "model-2026-10-01"},
	}}
	mcp := &mockMCP{result: "ok"}
	rt := newRuntimeWithStore(&mockRegistry{agent: agent}, llm, mcp, &historyStore{})
	rec := &recordingRecorder{}
	rt.SetRecorder(rec)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "go"})
	require.NoError(t, err)

	assert.Equal(t, []string{
		"run",
		"called test_tool (destructive) under run",
		"refused secret_tool",
		"held ask_tool",
		"run finished",
	}, rec.entries)

	require.Len(t, mcp.ctxs, 1)
	assert.Equal(t, "test_tool", mcp.ctxs[0].Value(recordedKey{}), "the tool runs under its call's entry")
	assert.Equal(t, []error{nil}, rec.toolErr)

	assert.Equal(t, resp.ConversationID, rec.run.ConversationID)
	assert.Equal(t, StatusAwaitingApproval, rec.run.Status)
	assert.NotEmpty(t, rec.run.TraceID)
	assert.NoError(t, rec.run.Err)
	assert.Equal(t, uint64(7), rec.run.ProviderID, "the provider that answered, not the one configured")
	assert.Equal(t, "model-2026-10-01", rec.run.Model, "the model that answered, not the one configured")
}

// A discovery search outside the agent's allow list is refused, and logged so.
func TestRun_RecordsADiscoverySearchRefusal(t *testing.T) {
	agent := activeAgent()
	agent.Access.Tools = append(agent.Access.Tools, types.AgentAccessTool{Name: "discovery_search", Permission: "always"})
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: "discovery_search", Args: map[string]any{"query": "tickets"}}}},
		{Text: "done"},
	}}
	mcp := &mockMCP{result: "ok"}
	rt := newRuntimeWithStore(&mockRegistry{agent: agent}, llm, mcp, &historyStore{})
	rec := &recordingRecorder{}
	rt.SetRecorder(rec)

	_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "go"})
	require.NoError(t, err)

	assert.Equal(t, []string{"run", "refused discovery_search", "run finished"}, rec.entries)
	assert.Empty(t, mcp.executed)
}
