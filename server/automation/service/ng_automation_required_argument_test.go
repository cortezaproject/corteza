package service

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/stretchr/testify/require"
)

// A function or iterator step that leaves a required argument out, or gives it
// no value, carries an issue naming the step and the argument; an optional
// argument left empty is no issue.
func TestNgAutomation_RequiredStepArguments(t *testing.T) {
	ConstructLibrary().AddFunctions(types.ConstructFunction{
		Ref:  "testRequiredArgFunction",
		Kind: "function",
		Meta: &types.ConstructFunctionMeta{Short: "test"},
		Parameters: types.ParamSet{
			{ArgumentName: "recipient", Required: true, Types: []string{"ID"}},
			{ArgumentName: "note", Types: []string{"String"}},
		},
		Handler: func(ctx context.Context, in *expr.Vars) (*expr.Vars, error) { return in, nil },
	})

	arg := func(name string, set func(*types.Expr)) *types.Expr {
		e := &types.Expr{ArgumentName: name, Type: "ID"}
		set(e)
		return e
	}
	value := func(v interface{}) func(*types.Expr) { return func(e *types.Expr) { e.Value = v } }
	expression := func(x string) func(*types.Expr) { return func(e *types.Expr) { e.Expr = x } }

	cases := []struct {
		name string
		args types.ExprSet
		want []string
	}{
		{"left out", nil, []string{"step 21 needs a value for recipient"}},
		{"an empty value", types.ExprSet{arg("recipient", value(""))}, []string{"step 21 needs a value for recipient"}},
		{"an empty expression", types.ExprSet{arg("recipient", expression(" "))}, []string{"step 21 needs a value for recipient"}},
		{"a value", types.ExprSet{arg("recipient", value("1001"))}, nil},
		{"an expression", types.ExprSet{arg("recipient", expression("invoker.ID"))}, nil},
		{"an empty optional argument", types.ExprSet{arg("recipient", value("1001")), arg("note", value(""))}, nil},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := &types.NgAutomation{Steps: types.NgAutomationStepSet{
				{ID: 21, Kind: "function", Ref: "testRequiredArgFunction", Arguments: c.args},
			}}

			var got []string
			for _, is := range requiredArguments(a) {
				require.Equal(t, types.IssueCodeStepArgumentRequired, is.Code)
				got = append(got, is.Message)
			}
			require.Equal(t, c.want, got)
		})
	}
}

// A TAQ saved with a required step argument left out is stored with that one
// issue, not a second one from preparing the step, and is not registered.
func TestNgAutomation_RequiredStepArgumentIsAnIssue(t *testing.T) {
	h := newTAQProjectHarness(t)

	ConstructLibrary().AddFunctions(types.ConstructFunction{
		Ref:        "testRequiredArgFunctionSaved",
		Kind:       "function",
		Meta:       &types.ConstructFunctionMeta{Short: "test"},
		Parameters: types.ParamSet{{ArgumentName: "recipient", Required: true, Types: []string{"String"}}},
		Handler:    func(ctx context.Context, in *expr.Vars) (*expr.Vars, error) { return in, nil },
	})

	a := validTAQ(0, "required_step_argument", true)
	a.Triggers[0].EventType = "onManual"
	a.Triggers[0].Constraints = nil
	a.Steps = types.NgAutomationStepSet{
		{ID: 21, Handle: "step_21", Kind: "function", Ref: "testRequiredArgFunctionSaved"},
		{ID: 22, Handle: "step_22", Kind: "termination"},
	}
	a.Paths = types.NgAutomationPathSet{{ParentID: 11, ChildID: 21}, {ParentID: 21, ChildID: 22}}

	res, err := h.svc.Create(h.ctx, a)
	require.NoError(t, err)
	require.Len(t, res.Issues, 1, "%v", res.Issues)
	require.Equal(t, types.IssueCodeStepArgumentRequired, res.Issues[0].Code)
	require.False(t, h.registered(res))
}
