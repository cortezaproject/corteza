package service

import (
	"testing"

	"github.com/crusttech/human/server/automation/types"
	"github.com/stretchr/testify/require"
)

// A trigger pair the construct library does not hold never fires, so it is an
// issue naming the event meant.
func TestUnknownTriggers(t *testing.T) {
	known := []types.ConstructTrigger{
		{ResourceType: "compose:record", EventType: "afterCreate"},
		{ResourceType: "compose:record", EventType: "afterUpdate"},
		{ResourceType: "automation:trigger:agentic", EventType: "onAgentic"},
	}

	ok := types.NgAutomationTriggerSet{{ID: 1, ResourceType: "compose:record", EventType: "afterCreate"}}
	require.Empty(t, unknownTriggers(known, ok))

	bad := types.NgAutomationTriggerSet{{ID: 2, ResourceType: "compose:record", EventType: "onAfterCreate"}}
	issues := unknownTriggers(known, bad)
	require.Len(t, issues, 1)
	require.Equal(t, types.IssueCodeTriggerUnknown, issues[0].Code)
	require.Contains(t, issues[0].Message, `unknown trigger "compose:record/onAfterCreate"`)
	require.Contains(t, issues[0].Message, `did you mean eventType "afterCreate"`)
	require.NotContains(t, issues[0].Message, "automation_taq_", "people read issue messages too")

	require.Empty(t, unknownTriggers(nil, bad), "no library, nothing to judge against")
}
