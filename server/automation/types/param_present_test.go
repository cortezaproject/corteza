package types

import (
	"testing"

	"github.com/crusttech/human/server/pkg/expr"
	"github.com/stretchr/testify/require"
)

// TL;DR: an argument read from a trigger that did not start the run is left out; a required one fails the step.
// Example: "Mark within budget" reads record from the created trigger and oldRecord from the updated one;
// a run started by the created trigger leaves oldRecord out, but a required record from the updated
// trigger cannot be left out.
func TestPresentArguments(t *testing.T) {
	scope := map[string]*expr.Vars{"": expr.EmptyVars(), "on_create": expr.EmptyVars(), "on_update": nil}
	params := ParamSet{
		{Name: "record", Required: true},
		{Name: "oldRecord"},
	}

	t.Run("nothing absent keeps every argument", func(t *testing.T) {
		ee := ExprSet{{ArgumentName: "record", Scope: "on_create"}, {ArgumentName: "oldRecord"}}
		out, err := params.PresentArguments(ee, scope)
		require.NoError(t, err)
		require.Equal(t, ee, out)
	})

	t.Run("an optional absent argument is left out", func(t *testing.T) {
		ee := ExprSet{{ArgumentName: "record", Scope: "on_create"}, {ArgumentName: "oldRecord", Scope: "on_update"}}
		out, err := params.PresentArguments(ee, scope)
		require.NoError(t, err)
		require.Len(t, out, 1)
		require.Equal(t, "record", out[0].ArgumentName)
	})

	t.Run("a required absent argument fails", func(t *testing.T) {
		ee := ExprSet{{ArgumentName: "record", Scope: "on_update"}}
		_, err := params.PresentArguments(ee, scope)
		require.EqualError(t, err, "parameter record is required, but on_update did not start this run")
	})

	t.Run("a required parameter another argument still gives passes", func(t *testing.T) {
		ee := ExprSet{{ArgumentName: "record", Scope: "on_update"}, {ArgumentName: "record", Scope: "on_create"}}
		out, err := params.PresentArguments(ee, scope)
		require.NoError(t, err)
		require.Len(t, out, 1)
	})
}
