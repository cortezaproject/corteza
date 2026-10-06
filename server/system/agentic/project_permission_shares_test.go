package agentic

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TL;DR: using an agent grants starting a conversation, and revoking one agent
// leaves it for the others.
// Example: an applicant allowed to use the help agent was refused "not allowed
// to create AI conversations" — the cell granted only the agent's read.
func TestAgentUseSharesTheConversation(t *testing.T) {
	row := agentVerbs("40")
	conv := pop(permRes.systemComponent, "ai-conversation.create")
	none := func(permOp) (string, bool) { return permInherit, true }
	all := func(permOp) (string, bool) { return permAllow, true }

	require.Equal(t, []permRule{
		{Resource: "corteza::system:agent/40", Operation: "read", Access: permAllow},
		{Resource: conv.Resource, Operation: conv.Op, Access: permAllow},
	}, togglePlan(row, "use", true, none, ""))

	require.Equal(t, []permRule{
		{Resource: "corteza::system:agent/40", Operation: "read", Access: permInherit},
	}, togglePlan(row, "use", false, all, ""))

	readOnly := func(o permOp) (string, bool) {
		if o == conv {
			return permInherit, true
		}
		return permAllow, true
	}
	require.Equal(t, permPartial, verbState(row.verbs["use"], readOnly))

	r := ownedRow("agent", "40", "Help", row)
	require.True(t, r.globals[conv], "the shared op is a global of the row")
	require.False(t, r.owned[conv.Resource], "the system component is not the version's")
	require.NoError(t, planInVersion(togglePlan(row, "use", true, none, ""), 1, r))
}
