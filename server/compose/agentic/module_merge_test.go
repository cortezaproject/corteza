package agentic

import (
	"testing"

	cmpTypes "github.com/crusttech/human/server/compose/types"
	"github.com/stretchr/testify/require"
)

// TL;DR: an update that resends a field without "expressions" keeps the
// field's stored sanitizers, validators and formatters.
// Example: an agent relabelled a field and, by sending it back without its
// expressions, deleted every rule the console had set on it.
func TestMergeModuleFieldsExpressions(t *testing.T) {
	stored := func() cmpTypes.ModuleFieldSet {
		return cmpTypes.ModuleFieldSet{{ID: 7, Name: "code", Kind: "String", Label: "Code",
			Expressions: cmpTypes.ModuleFieldExpr{Sanitizers: []string{"trim(value)"}}}}
	}

	t.Run("an omitted key keeps them", func(t *testing.T) {
		raw := `[{"name":"code","kind":"String","label":"Product code"}]`
		in, err := parseModuleFields(raw)
		require.NoError(t, err)
		with, err := fieldsCarrying(raw, "expressions")
		require.NoError(t, err)

		out := mergeModuleFields(stored(), in, with)
		require.Equal(t, "Product code", out[0].Label)
		require.Equal(t, []string{"trim(value)"}, out[0].Expressions.Sanitizers)
		require.Equal(t, uint64(7), out[0].ID)
	})

	t.Run("a sent key replaces them, empty included", func(t *testing.T) {
		raw := `[{"name":"code","kind":"String","expressions":{}}]`
		in, err := parseModuleFields(raw)
		require.NoError(t, err)
		with, err := fieldsCarrying(raw, "expressions")
		require.NoError(t, err)

		out := mergeModuleFields(stored(), in, with)
		require.Empty(t, out[0].Expressions.Sanitizers)
	})
}
