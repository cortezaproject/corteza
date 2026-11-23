package runtime

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func off() *bool { v := false; return &v }
func on() *bool  { v := true; return &v }

// TL;DR: an agent's rules are prompt text it is asked to follow, and the
// runtime's own blocks can each be switched off.
// Example: an agent with "Never reveal salaries" gets that line under
// "## Rules", and nothing in the prompt claims the system enforces it.
func TestBuildSystemPrompt_RulesAndPlatformBlocks(t *testing.T) {
	const (
		grounding = "## Grounding"
		citations = "## Citations"
		confirmH  = "## Confirm deletes"
		confirm   = "Confirm a delete with the user first"
	)

	prompt := func(pr types.AgentPlatformRules, rules []string, unattended bool) string {
		a := &types.Agent{Behavior: types.AgentBehavior{Rules: rules, PlatformRules: pr}}
		out, _ := (&runtime{}).buildSystemPrompt(context.Background(), a, nil, nil, unattended, false, "CT-test")
		return out
	}

	t.Run("rules render as bullets under a Rules heading", func(t *testing.T) {
		out := prompt(types.AgentPlatformRules{}, []string{"Never reveal salaries.", "  ", "Answer in English."}, false)
		require.Contains(t, out, "## Rules\n\nFollow these rules in every answer.\n\n- Never reveal salaries.\n- Answer in English.")
	})

	t.Run("no rules, no Rules heading", func(t *testing.T) {
		require.NotContains(t, prompt(types.AgentPlatformRules{}, nil, false), "## Rules")
	})

	t.Run("the prompt claims no enforcement and names no domain", func(t *testing.T) {
		for _, unattended := range []bool{false, true} {
			out := prompt(types.AgentPlatformRules{}, []string{"Stay on topic."}, unattended)
			for _, banned := range []string{"enforced by the system", "NON-NEGOTIABLE", "TRK-456", "Shipment", "Package record"} {
				assert.NotContains(t, out, banned)
			}
		}
	})

	t.Run("nil keeps every block", func(t *testing.T) {
		out := prompt(types.AgentPlatformRules{}, nil, false)
		assert.Contains(t, out, grounding)
		assert.Contains(t, out, citations)
		assert.Contains(t, out, confirm)
		assert.NotContains(t, out, confirmH, "the confirm line rides in Grounding while it is on")
	})

	t.Run("true keeps every block", func(t *testing.T) {
		out := prompt(types.AgentPlatformRules{Grounding: on(), Citations: on(), ConfirmDeletes: on()}, nil, false)
		assert.Contains(t, out, grounding)
		assert.Contains(t, out, citations)
		assert.Contains(t, out, confirm)
	})

	t.Run("grounding off omits it, confirm deletes keeps its own heading", func(t *testing.T) {
		out := prompt(types.AgentPlatformRules{Grounding: off()}, nil, false)
		assert.NotContains(t, out, grounding)
		assert.NotContains(t, out, "Never fabricate platform data")
		assert.Contains(t, out, confirmH+"\n\n- "+confirm)
	})

	t.Run("citations off omits them", func(t *testing.T) {
		out := prompt(types.AgentPlatformRules{Citations: off()}, nil, false)
		assert.NotContains(t, out, citations)
		assert.NotContains(t, out, "reference which data source")
		assert.Contains(t, out, grounding)
	})

	t.Run("confirm deletes off omits the line", func(t *testing.T) {
		assert.NotContains(t, prompt(types.AgentPlatformRules{ConfirmDeletes: off()}, nil, false), confirm)
		out := prompt(types.AgentPlatformRules{Grounding: off(), ConfirmDeletes: off()}, nil, false)
		assert.NotContains(t, out, confirm)
		assert.NotContains(t, out, confirmH)
	})

	t.Run("an unattended run gets neither citations nor the confirm line", func(t *testing.T) {
		out := prompt(types.AgentPlatformRules{}, nil, true)
		assert.Contains(t, out, grounding)
		assert.NotContains(t, out, citations)
		assert.NotContains(t, out, confirm)
		assert.NotContains(t, prompt(types.AgentPlatformRules{Grounding: off()}, nil, true), confirmH)
	})
}

// TL;DR: every turn answers with the prompt it ran with, and the conversation
// keeps it, so one reopened from history shows what the agent was told.
func TestRun_ReturnsAndStoresTheCompiledPrompt(t *testing.T) {
	agent := activeAgent()
	agent.Behavior.SystemPrompt = "You help with tickets."
	agent.Behavior.Rules = []string{"Stay on topic."}
	store := &historyStore{}
	rt := newRuntimeWithStore(&mockRegistry{agent: agent}, &mockLLM{}, &mockMCP{}, store)

	first, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "one"})
	require.NoError(t, err)
	require.Contains(t, first.SystemPrompt, "You help with tickets.")
	require.Contains(t, first.SystemPrompt, "- Stay on topic.")
	require.NotContains(t, first.SystemPrompt, "INTERNAL SECURITY TOKEN")

	second, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, ConversationID: first.ConversationID, Input: "two"})
	require.NoError(t, err)
	require.Equal(t, first.SystemPrompt, second.SystemPrompt)

	require.Equal(t, second.SystemPrompt, store.conv.SystemPrompt)
	for _, m := range store.conv.Messages {
		require.NotContains(t, m.Content, "You help with tickets.", "the prompt is not a message")
	}
}
