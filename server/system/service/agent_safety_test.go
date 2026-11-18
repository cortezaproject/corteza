package service

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"

	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// TL;DR: an agent's safety lists the platform's input screening and the
// runtime enforcements of its project that name it, whatever their status,
// and only those the caller may read.
// Example: a draft PII check on the agent is listed with its stage and kind;
// a check on another agent, a deleted one and one in another project are not.
func TestAgentSafety(t *testing.T) {
	ctx, s := newScenarioTestStore(t)

	projectID := nextID()
	ag := &types.Agent{ID: nextID(), Handle: "triage", ProjectID: projectID, CreatedAt: *now()}
	require.NoError(t, store.CreateAgent(ctx, s, ag))

	ref := func(id uint64) string { return resourceref.KindAgent + "/" + strconv.FormatUint(id, 10) }
	pii := &types.ProjectRuntimeEnforcement{ID: nextID(), ProjectID: projectID, Title: "Mask cards", ResourceRef: ref(ag.ID),
		Status: "draft", Stage: types.RuntimeEnforcementStageInput, Kind: types.RuntimeEnforcementKindPII, Action: types.RuntimeEnforcementRedact, CreatedAt: *now()}
	legacy := &types.ProjectRuntimeEnforcement{ID: nextID(), ProjectID: projectID, Title: "No profanity", ResourceRef: ref(ag.ID),
		Status: types.RuntimeEnforcementActive, Action: types.RuntimeEnforcementBlock, CreatedAt: *now()}
	otherAgent := &types.ProjectRuntimeEnforcement{ID: nextID(), ProjectID: projectID, Title: "Other agent", ResourceRef: ref(nextID()),
		Status: types.RuntimeEnforcementActive, Action: types.RuntimeEnforcementBlock, CreatedAt: *now()}
	deleted := &types.ProjectRuntimeEnforcement{ID: nextID(), ProjectID: projectID, Title: "Deleted", ResourceRef: ref(ag.ID),
		Status: types.RuntimeEnforcementActive, Action: types.RuntimeEnforcementBlock, CreatedAt: *now(), DeletedAt: now()}
	elsewhere := &types.ProjectRuntimeEnforcement{ID: nextID(), ProjectID: nextID(), Title: "Elsewhere", ResourceRef: ref(ag.ID),
		Status: types.RuntimeEnforcementActive, Action: types.RuntimeEnforcementBlock, CreatedAt: *now()}
	require.NoError(t, store.CreateProjectRuntimeEnforcement(ctx, s, pii, legacy, otherAgent, deleted, elsewhere))

	readable := func(context.Context, rbac.Resource) bool { return true }
	got, err := agentSafetyOf(ctx, s, ag, readable)
	require.NoError(t, err)
	require.True(t, got.InjectionGuard)
	require.Empty(t, got.InputClassifier)
	require.ElementsMatch(t, []AgentSafetyEnforcement{
		{RuntimeEnforcementID: pii.ID, ProjectID: projectID, Title: "Mask cards", Status: "draft",
			Stage: types.RuntimeEnforcementStageInput, Kind: types.RuntimeEnforcementKindPII, Action: types.RuntimeEnforcementRedact},
		{RuntimeEnforcementID: legacy.ID, ProjectID: projectID, Title: "No profanity", Status: types.RuntimeEnforcementActive,
			Stage: types.RuntimeEnforcementStageOutput, Kind: types.RuntimeEnforcementKindTerms, Action: types.RuntimeEnforcementBlock},
	}, got.Enforcements)

	t.Run("an unreadable enforcement is skipped, not an error", func(t *testing.T) {
		got, err := agentSafetyOf(ctx, s, ag, func(context.Context, rbac.Resource) bool { return false })
		require.NoError(t, err)
		require.Empty(t, got.Enforcements)
	})

	t.Run("a global agent has the platform screening and no enforcements", func(t *testing.T) {
		got, err := agentSafetyOf(ctx, s, &types.Agent{ID: nextID(), Handle: "global"}, readable)
		require.NoError(t, err)
		b, err := json.Marshal(got)
		require.NoError(t, err)
		require.JSONEq(t, `{"injectionGuard":true,"enforcements":[]}`, string(b))
	})

	t.Run("an enabled Llama Guard provider is named as the input classifier", func(t *testing.T) {
		guard := &types.LlmProvider{ID: nextID(), Handle: "llama_guard", CreatedAt: *now(), Config: types.LLMProviderConfig{
			Guard: &types.LLMProviderGuardConfig{Enabled: true, Provider: "llama-guard"},
		}}
		require.NoError(t, store.CreateLlmProvider(ctx, s, guard))
		got, err := agentSafetyOf(ctx, s, ag, readable)
		require.NoError(t, err)
		require.Equal(t, "llama_guard", got.InputClassifier)
	})
}
