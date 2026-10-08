package values

import (
	"testing"

	"github.com/crusttech/human/server/compose/types"
	"github.com/stretchr/testify/require"
)

// TL;DR: a formatter changes how a value is shown, never what is stored.
// Example: a lowercase formatter on Code stored "ES" as "es", and an uppercase
// one on a Select refused every save because "TECHNOLOGY" is not an option.
func TestFormatterDisplayOnly(t *testing.T) {
	m := &types.Module{Fields: types.ModuleFieldSet{
		{Name: "code", Kind: "String", Expressions: types.ModuleFieldExpr{Formatters: []string{"toLower(value)", `value + "!"`}}},
		{Name: "tags", Kind: "String", Multi: true, Expressions: types.ModuleFieldExpr{Formatters: []string{"toUpper(value)"}}},
		{Name: "done", Kind: "Bool", Expressions: types.ModuleFieldExpr{Formatters: []string{`value == "1" ? "Yes" : "No"`}}},
		{Name: "plain", Kind: "String"},
	}}
	vv := func() types.RecordValueSet {
		return types.RecordValueSet{
			{Name: "code", Value: "ES"},
			{Name: "tags", Value: "a", Place: 0},
			{Name: "tags", Value: "b", Place: 1},
			{Name: "done", Value: "true"},
			{Name: "plain", Value: "Kept"},
		}
	}

	t.Run("storage keeps the value and only normalises its kind", func(t *testing.T) {
		out := Formatter().Run(m, vv())
		require.Equal(t, "ES", out.FilterByName("code")[0].Value)
		require.Equal(t, "a", out.FilterByName("tags")[0].Value)
		require.Equal(t, "", out.FilterByName("done")[0].Value, "a bool is stored as 1 or empty")
	})

	t.Run("display runs the formatters in order, per value", func(t *testing.T) {
		shown := Formatter().Display(m, vv())
		require.Equal(t, []string{"es!"}, shown["code"])
		require.Equal(t, []string{"A", "B"}, shown["tags"])
		require.NotContains(t, shown, "plain")
	})

	t.Run("a failing formatter shows the value as it was", func(t *testing.T) {
		bad := &types.Module{Fields: types.ModuleFieldSet{
			{Name: "code", Kind: "String", Expressions: types.ModuleFieldExpr{Formatters: []string{"nope(value"}}},
		}}
		require.Equal(t, []string{"ES"}, Formatter().Display(bad, types.RecordValueSet{{Name: "code", Value: "ES"}})["code"])
	})

	t.Run("nothing to show for a module without formatters", func(t *testing.T) {
		require.Nil(t, Formatter().Display(&types.Module{Fields: types.ModuleFieldSet{{Name: "plain", Kind: "String"}}},
			types.RecordValueSet{{Name: "plain", Value: "x"}}))
	})
}
