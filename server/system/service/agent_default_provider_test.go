package service

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// TL;DR: a new agent naming no LLM provider is given the default one, where
// its project permits it; one naming a provider keeps it.
// Example: with a second provider registered, every agent created without one
// failed its first run with "several to choose from".
func TestAgentCreate_DefaultProvider(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	svc := &agent{store: s, ac: permissiveAgentAccess{}}

	withAgentToolRegistry(t)
	withTAQService(t, s)

	other := &types.LlmProvider{ID: nextID(), Provider: "other", Status: "active"}
	require.NoError(t, store.CreateLlmProvider(ctx, s, other))

	named := func(projectID uint64, providerID uint64) *types.Agent {
		a := &types.Agent{ProjectID: projectID, Meta: types.AgentMeta{Short: "Agent"}}
		a.Execution.Model.LLMProviderID = providerID
		return a
	}

	t.Run("with no default it stays unnamed", func(t *testing.T) {
		res, err := svc.Create(ctx, named(0, 0))
		require.NoError(t, err)
		require.Zero(t, res.Execution.Model.LLMProviderID)
	})

	def := &types.LlmProvider{ID: nextID(), Provider: "other", Status: "active", Config: types.LLMProviderConfig{Default: true}}
	require.NoError(t, store.CreateLlmProvider(ctx, s, def))

	// The store is shared across the package; a default left behind would
	// name a provider on every agent the other tests create.
	t.Cleanup(func() {
		require.NoError(t, store.DeleteLlmProviderByID(ctx, s, def.ID))
		require.NoError(t, store.DeleteLlmProviderByID(ctx, s, other.ID))
	})

	t.Run("an unnamed agent is given the default", func(t *testing.T) {
		res, err := svc.Create(ctx, named(0, 0))
		require.NoError(t, err)
		require.Equal(t, def.ID, res.Execution.Model.LLMProviderID)
	})

	t.Run("a named provider stays", func(t *testing.T) {
		res, err := svc.Create(ctx, named(0, other.ID))
		require.NoError(t, err)
		require.Equal(t, other.ID, res.Execution.Model.LLMProviderID)
	})

	t.Run("a project that does not permit the default leaves it unnamed", func(t *testing.T) {
		p := seedAgentProject(t, s, types.ProjectStatusDraft)
		res, err := svc.Create(ctx, named(p.ID, 0))
		require.NoError(t, err)
		require.Zero(t, res.Execution.Model.LLMProviderID)
	})

	t.Run("a project that permits the default gets it", func(t *testing.T) {
		p := seedAgentProject(t, s, types.ProjectStatusDraft)
		p.Config.ResourceManagement.AI = &types.ProjectAIProviders{Providers: []string{strconv.FormatUint(def.ID, 10)}}
		require.NoError(t, store.UpdateProject(ctx, s, p))

		res, err := svc.Create(ctx, named(p.ID, 0))
		require.NoError(t, err)
		require.Equal(t, def.ID, res.Execution.Model.LLMProviderID)
	})
}
