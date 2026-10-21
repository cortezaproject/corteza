package agentic

import (
	"testing"

	autoTypes "github.com/crusttech/human/server/automation/types"
	"github.com/stretchr/testify/require"
)

// A TAQ stored with an unknown function or trigger points the agent at the
// catalogue in the note; the issue messages, which people read too, do not.
func TestTaqWriteResult_NotePointsAtTheCatalogue(t *testing.T) {
	taq := &autoTypes.NgAutomation{Enabled: true, Issues: autoTypes.NgAutomationIssueSet{
		{Code: autoTypes.IssueCodeFunctionUnknown, Message: `unknown function "noSuchFn"`},
		{Code: autoTypes.IssueCodeTriggerUnknown, Message: `unknown trigger "compose:record/onSave"`},
	}}

	note := taqWriteResultOf(taq, nil).Note
	require.Contains(t, note, "automation_taq_exec refuses it, listing the issues")
	require.Contains(t, note, `catalogue "functions" lists every ref`)
	require.Contains(t, note, `catalogue "triggers" lists every resourceType/eventType pair`)
	require.NotContains(t, note, "executable not found")

	taq.Issues = autoTypes.NgAutomationIssueSet{{Code: autoTypes.IssueCodeGraphCycle, Message: "cycle detected"}}
	require.NotContains(t, taqWriteResultOf(taq, nil).Note, "automation_taq_construct_lookup")
}
