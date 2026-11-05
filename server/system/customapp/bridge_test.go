package customapp

import (
	"encoding/json"
	"testing"

	autoTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/stretchr/testify/require"
)

// What a page hands an automation arrives typed: a whole number as an
// Integer, any other number as a Float.
func TestAutomationInputTypes(t *testing.T) {
	vars, err := automationInput(json.RawMessage(`{"a":"x","n":2,"f":1.5,"b":true}`), nil)
	require.NoError(t, err)

	enc, err := json.Marshal(vars)
	require.NoError(t, err)
	require.JSONEq(t, `{
		"a": {"@type": "String", "@value": "x"},
		"n": {"@type": "Integer", "@value": 2},
		"f": {"@type": "Float", "@value": 1.5},
		"b": {"@type": "Boolean", "@value": true}
	}`, string(enc))

	empty, err := automationInput(nil, nil)
	require.NoError(t, err)
	require.Equal(t, 0, empty.Len())
}

// A workflow hands the page only what it declares as output; every other
// value it set, a record it loaded on the way included, stays with it.
func TestDeclaredOutputKeepsOnlyDeclaredNames(t *testing.T) {
	results := expr.Must(expr.NewVars(map[string]expr.TypedValue{
		"name":   expr.Must(expr.NewString("Ana")),
		"secret": expr.Must(expr.NewString("every client's code")),
		"found":  expr.Must(expr.NewBoolean(true)),
	})).(*expr.Vars)

	out := declaredOutput(results, []autoTypes.WorkflowIODef{{Name: "name"}, {Name: "found"}, {Name: "absent"}})
	if len(out) != 2 || out["name"] != "Ana" || out["found"] != true {
		t.Fatalf("want name and found only, got %v", out)
	}
	if _, leaked := out["secret"]; leaked {
		t.Fatal("an undeclared value reached the page")
	}

	if got := declaredOutput(results, nil); got != nil {
		t.Fatalf("a workflow declaring no output returns nothing, got %v", got)
	}
}

// automation.run answers ok, with output only when the automation returned something.
func TestAutomationReply(t *testing.T) {
	if got := automationReply(nil); len(got) != 1 || got["ok"] != true {
		t.Fatalf("want {ok: true}, got %v", got)
	}
	got := automationReply(map[string]any{"found": true})
	if got["ok"] != true || got["output"].(map[string]any)["found"] != true {
		t.Fatalf("want {ok: true, output: {found: true}}, got %v", got)
	}
}
