package types

import (
	"sort"
	"strconv"
	"testing"

	"github.com/crusttech/human/server/pkg/ast"
	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/stretchr/testify/require"
)

func refLines(rr []resourceref.FieldRef) []string {
	out := make([]string, len(rr))
	for i, r := range rr {
		mod := r.ModuleHandle
		if r.ModuleID != 0 {
			mod = strconv.FormatUint(r.ModuleID, 10)
		}
		out[i] = r.Path + " " + mod + "/" + r.Field + " " + r.Form
	}
	sort.Strings(out)
	return out
}

func TestNgAutomationFieldRefs(t *testing.T) {
	a := NgAutomation{
		Triggers: NgAutomationTriggerSet{{
			ResourceType: "compose:record",
			Constraints: []NgTriggerConstraint{
				{Name: "module", Values: []NgTriggerConstraintValue{{Value: "invoice"}}},
				{Name: "record.values.status", Values: []NgTriggerConstraintValue{{Value: "paid"}}},
			},
		}},
		Steps: NgAutomationStepSet{
			{Ref: "composeRecordsCreate", Arguments: []*Expr{
				{Target: "module", Value: "5"},
				{ArgumentName: "values", Target: "total", Expr: "record.values.amount * 2"},
			}},
			{Ref: "composeRecordsSearch", Arguments: []*Expr{
				{Target: "module", Value: "6"},
				{Target: "query", Value: "owner = 3 AND open = true"},
				{Target: "sort", Value: "due DESC"},
			}},
			{Ref: "notificationSendEmail", Arguments: []*Expr{{Target: "subject", Expr: `"Paid: " + record.values.number`}}},
		},
		Paths: NgAutomationPathSet{{Condition: &ast.ASTNode{Ref: "gt", Args: ast.ASTNodeSet{
			{Symbol: "record.values.amount"}, {Value: ast.MakeValueOf("Number", 1000)},
		}}}},
	}

	require.Equal(t, []string{
		"Paths.0.Condition invoice/amount expression",
		"Steps.0.Arguments.1.Expr invoice/amount expression",
		"Steps.0.Arguments.1.Target 5/total setting",
		"Steps.1.Arguments.1.Value 6/open filter",
		"Steps.1.Arguments.1.Value 6/owner filter",
		"Steps.1.Arguments.2.Value 6/due setting",
		"Steps.2.Arguments.0.Expr invoice/number expression",
		"Triggers.0.Constraints.1.Name invoice/status setting",
	}, refLines(a.FieldRefs()))
}

func TestWorkflowFieldRefs(t *testing.T) {
	w := Workflow{Steps: WorkflowStepSet{
		{Ref: "composeRecordsSearch", Arguments: []*Expr{
			{Target: "module", Value: "invoice"},
			{Target: "query", Value: "amount > 10"},
			{Target: "limit", Expr: "record.values.max"},
		}},
	}}

	require.Equal(t, []string{
		"Steps.0.Arguments.1.Value invoice/amount filter",
	}, refLines(w.FieldRefs()))
}

func TestTriggerFieldRefs(t *testing.T) {
	tr := Trigger{
		ResourceType: "compose:record",
		Constraints: TriggerConstraintSet{
			{Name: "module", Values: []string{"7"}},
			{Name: "record.values.stage", Values: []string{"won"}},
			{Name: "namespace", Values: []string{"crm"}},
		},
	}

	require.Equal(t, []string{
		"Constraints.1.Name 7/stage setting",
	}, refLines(tr.FieldRefs()))
}
