package agentic

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// An agent that names no model, on a provider with no default one, is said to
// be unable to run where it is written; a model on either side settles it.
func TestAgentModelNote(t *testing.T) {
	ctx := context.Background()
	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	prev := sysService.DefaultStore
	sysService.DefaultStore = s
	t.Cleanup(func() { sysService.DefaultStore = prev })

	bare := &sysTypes.LlmProvider{ID: 61, Provider: "mistral", Status: "active"}
	require.NoError(t, store.CreateLlmProvider(ctx, s, bare))

	// A kind Human recommends a model for runs on it, and the note says which.
	agent := &sysTypes.Agent{}
	require.Contains(t, agentModelNote(ctx, agent), "runs on mistral-large-latest")
	require.NotContains(t, agentModelNote(ctx, agent), "cannot run")

	// A kind it has nothing to recommend for cannot run.
	bare.Provider = "vllm-local"
	require.NoError(t, store.UpdateLlmProvider(ctx, s, bare))
	require.Contains(t, agentModelNote(ctx, agent), "cannot run yet")
	require.Contains(t, agentModelNote(ctx, agent), "LLM provider 61 (vllm-local)")

	agent.Execution.Model.Model = "mistral-small-latest"
	require.Empty(t, agentModelNote(ctx, agent), "a model on the agent settles it")

	agent.Execution.Model.Model = ""
	bare.Config.Model = "mistral-small-latest"
	require.NoError(t, store.UpdateLlmProvider(ctx, s, bare))
	require.Empty(t, agentModelNote(ctx, agent), "and so does a default on the provider")
}

// An update to a shipped agent says what it could and could not change.
func TestSystemAgentNote(t *testing.T) {
	require.Empty(t, systemAgentNote(&sysTypes.Agent{}))
	require.Contains(t, systemAgentNote(&sysTypes.Agent{Meta: sysTypes.AgentMeta{System: "human_assistant"}}), "only its status and meta.sidebarRoles can change")
	require.Empty(t, agentModelNote(context.Background(), &sysTypes.Agent{Meta: sysTypes.AgentMeta{System: "human_assistant"}}), "nothing to tell anyone to set")
}
