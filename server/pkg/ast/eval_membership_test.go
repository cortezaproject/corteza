package ast

import (
	"encoding/json"
	"testing"

	"github.com/crusttech/human/server/pkg/expr"
	"github.com/stretchr/testify/require"
)

// listOf is a literal list node, as the builder writes one for "is one of"
func listOf(t *testing.T, vv ...any) *ASTNode {
	items := make([]any, len(vv))
	for i, v := range vv {
		items[i] = v
	}
	raw, err := json.Marshal(map[string]any{"@type": "Array", "@value": items})
	require.NoError(t, err)
	tv := &TypedValue{}
	require.NoError(t, json.Unmarshal(raw, tv))
	return &ASTNode{Value: tv}
}

func TestEvalMembership(t *testing.T) {
	tags := expr.Must(expr.NewArray([]expr.TypedValue{
		expr.Must(expr.NewString("rain")),
		expr.Must(expr.NewString("go")),
	}))
	empty := expr.Must(expr.NewArray([]expr.TypedValue{}))
	scope := globalScope(makeVars(
		"notes", expr.Must(expr.NewString("leave at the door")),
		"total", expr.Must(expr.NewInteger(42)),
		"blank", expr.Must(expr.NewString("")),
		"tags", tags,
		"none", empty,
		"plain", expr.Must(expr.NewAny([]any{"a", "b"})),
	))

	cases := []struct {
		name string
		node *ASTNode
		want bool
	}{
		{"contains/text part", ref("contains", sym("notes"), strVal("door")), true},
		{"contains/text missing", ref("contains", sym("notes"), strVal("window")), false},
		{"contains/list item", ref("contains", sym("tags"), strVal("go")), true},
		{"contains/list no item", ref("contains", sym("tags"), strVal("snow")), false},
		{"contains/list no part match", ref("contains", sym("tags"), strVal("ra")), false},
		{"contains/plain slice", ref("contains", sym("plain"), strVal("b")), true},
		{"notContains/text", ref("notContains", sym("notes"), strVal("window")), true},
		{"notContains/list", ref("notContains", sym("tags"), strVal("rain")), false},
		{"in/text", ref("in", sym("notes"), listOf(t, "x", "leave at the door")), true},
		{"in/number", ref("in", sym("total"), listOf(t, 7, 42)), true},
		{"in/number missing", ref("in", sym("total"), listOf(t, 7, 8)), false},
		{"in/list overlaps", ref("in", sym("tags"), listOf(t, "snow", "go")), true},
		{"in/single value", ref("in", sym("total"), intVal(42)), true},
		{"notIn", ref("notIn", sym("total"), listOf(t, 7, 8)), true},
		{"in/linked list", ref("in", strVal("go"), sym("tags")), true},
		{"in/linked list missing", ref("in", strVal("snow"), sym("tags")), false},
		{"in/linked multi-value field", ref("in", strVal("b"), sym("plain")), true},
		{"in/linked empty list", ref("in", strVal("go"), sym("none")), false},
		{"isNull/empty text", ref("isNull", sym("blank")), true},
		{"isNull/empty list", ref("isNull", sym("none")), true},
		{"isNull/list", ref("isNull", sym("tags")), false},
		{"isNotNull/empty text", ref("isNotNull", sym("blank")), false},
		{"isNotNull/zero", ref("isNotNull", intVal(0)), true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.want, mustBool(t, c.node, scope))
		})
	}

	t.Run("wrong arity", func(t *testing.T) {
		_, err := EvalBool(ref("contains", sym("notes")), scope)
		require.Error(t, err)
	})
}

func TestTypedValueUnknownType(t *testing.T) {
	require.Error(t, json.Unmarshal([]byte(`{"@type":"Nope","@value":1}`), &TypedValue{}))
}

func TestTypedValueArrayRoundTrip(t *testing.T) {
	in := `{"@type":"Array","@value":["urgent",7]}`
	tv := &TypedValue{}
	require.NoError(t, json.Unmarshal([]byte(in), tv))

	out, err := json.Marshal(tv)
	require.NoError(t, err)
	require.JSONEq(t, in, string(out))
}
