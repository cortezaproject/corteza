package agentic

import (
	"testing"

	autoTypes "github.com/crusttech/human/server/automation/types"
	"github.com/stretchr/testify/require"
)

// A trigger sent without "enabled" is armed with its TAQ; one that says false
// stays unarmed.
func TestEnableUnsaidTriggers(t *testing.T) {
	tt := autoTypes.NgAutomationTriggerSet{{}, {}, {Enabled: true}}
	enableUnsaidTriggers(`[{"eventType":"onAfterCreate"},{"enabled":false},{"enabled":true}]`, tt)
	require.True(t, tt[0].Enabled, "unsaid is armed")
	require.False(t, tt[1].Enabled, "false stays false")
	require.True(t, tt[2].Enabled)

	tt = autoTypes.NgAutomationTriggerSet{{}}
	enableUnsaidTriggers([]any{map[string]any{"eventType": "onManual"}}, tt)
	require.True(t, tt[0].Enabled, "a decoded array argument counts too")
}
