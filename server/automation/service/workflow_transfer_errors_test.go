package service

import (
	"testing"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/locale"
	"github.com/stretchr/testify/require"
)

// Each refusal names its translation and fills what it refuses into the text
func TestWorkflowTransferRefusalsAreTranslated(t *testing.T) {
	cc := []struct {
		err  error
		key  string
		with string
	}{
		{WorkflowErrExportOfNothing(), "workflow.errors.exportNothingSelected", ""},
		{WorkflowErrExportOfDeleted("wf_gone"), "workflow.errors.exportDeleted", "wf_gone"},
		{WorkflowErrExportOfProjectWorkflows([]string{"wf_a", "wf_b"}), "workflow.errors.exportProjectWorkflows", "wf_a, wf_b"},
		{WorkflowErrImportOfInvalidFile("line 3"), "workflow.errors.importInvalidFile", "line 3"},
		{WorkflowErrImportMayNotCreate([]string{"wf_a"}), "workflow.errors.importNotAllowedToCreate", "wf_a"},
		{WorkflowErrImportMayNotUpdate([]string{"wf_a"}), "workflow.errors.importNotAllowedToUpdate", "wf_a"},
		{WorkflowErrImportMayNotSetRunAs([]string{"wf_a"}), "workflow.errors.importNotAllowedToSetRunAs", "wf_a"},
		{WorkflowErrImportOfUnresolved("wf_a, step 1"), "workflow.errors.importUnresolved", "wf_a, step 1"},
	}

	for _, c := range cc {
		t.Run(c.key, func(t *testing.T) {
			e, ok := c.err.(*errors.Error)
			require.True(t, ok)

			key, _ := e.MetaValue(locale.ErrorMetaKey{})
			require.Equal(t, c.key, key)
			require.Contains(t, e.Error(), c.with)

			tr := e.Translate(func(ns, key string, _ ...string) string {
				return "translated {{names}}{{reason}}"
			})
			require.Equal(t, "translated "+c.with, tr.Error())
		})
	}
}
