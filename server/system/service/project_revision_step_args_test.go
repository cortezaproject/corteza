package service

import (
	"testing"

	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/stretchr/testify/require"
)

// A step argument names its parameter by argumentName or, failing that, by
// target; a copy repoints it either way
func TestProjectClone_RepointsStepArgumentsByEitherKey(t *testing.T) {
	c := &projectClone{ids: make(projectCloneIDs)}
	c.ids.set(resourceref.KindComposeNamespace, 100, 900)
	c.ids.set(resourceref.KindComposeModule, 101, 901)

	args := func() []*automationTypes.Expr {
		return []*automationTypes.Expr{
			{ArgumentName: "namespace", Type: "ID", Value: "100"},
			{Target: "module", Type: "ID", Value: "101"},
		}
	}

	t.Run("TAQ", func(t *testing.T) {
		taq := &automationTypes.NgAutomation{Steps: automationTypes.NgAutomationStepSet{
			{Kind: "function", Ref: "composeRecordsLast", Arguments: args()},
		}}
		c.remapTAQSteps(taq)
		require.Equal(t, "900", taq.Steps[0].Arguments[0].Value)
		require.Equal(t, "901", taq.Steps[0].Arguments[1].Value)
	})

	t.Run("workflow", func(t *testing.T) {
		wf := &automationTypes.Workflow{Steps: automationTypes.WorkflowStepSet{
			{Kind: automationTypes.WorkflowStepKindFunction, Ref: "composeRecordsLookup", Arguments: args()},
		}}
		require.True(t, c.remapWorkflowSteps(wf))
		require.Equal(t, "900", wf.Steps[0].Arguments[0].Value)
		require.Equal(t, "901", wf.Steps[0].Arguments[1].Value)
	})
}
