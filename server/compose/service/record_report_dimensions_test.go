package service

import (
	"testing"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/stretchr/testify/require"
)

func TestSplitReportDimensions(t *testing.T) {
	for name, tc := range map[string]struct {
		in  string
		out []string
	}{
		"empty":            {"", nil},
		"blank":            {"   ", nil},
		"one field":        {"region", []string{"region"}},
		"two fields":       {"region,stage", []string{"region", "stage"}},
		"trimmed":          {"  region ,  stage  ", []string{"region", "stage"}},
		"empty parts drop": {"region,,stage,", []string{"region", "stage"}},
		"comma in call": {
			"region, DATE_FORMAT(createdAt, '%Y-%m-01')",
			[]string{"region", "DATE_FORMAT(createdAt, '%Y-%m-01')"},
		},
		"nested calls": {
			"DATE(COALESCE(closed_at, created_at)), stage",
			[]string{"DATE(COALESCE(closed_at, created_at))", "stage"},
		},
		"comma in top-level literal": {
			"region, 'a,b'",
			[]string{"region", "'a,b'"},
		},
		"paren and comma in literal": {
			"DATE_FORMAT(created_at, '%Y), %m'), region",
			[]string{"DATE_FORMAT(created_at, '%Y), %m')", "region"},
		},
		"double-quoted literal": {
			`region, "x,(y"`,
			[]string{"region", `"x,(y"`},
		},
		"escaped quote in literal": {
			`'it\'s, here', region`,
			[]string{`'it\'s, here'`, "region"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, tc.out, SplitReportDimensions(tc.in))
		})
	}
}

func TestRecordReportToDalPipelineDimensions(t *testing.T) {
	mod := &types.Module{
		ID:          10,
		NamespaceID: 42,
		Fields: types.ModuleFieldSet{
			{Name: "region", Label: "Region"},
			{Name: "tags", Label: "Tags", Multi: true},
		},
	}

	t.Run("each dimension is its own group key", func(t *testing.T) {
		_, agg, err := recordReportToDalPipeline(mod, "", "region, DATE_FORMAT(created_at, '%Y-%m-01')", "", filter.StateExcluded, nil)
		require.NoError(t, err)

		require.Len(t, agg.Group, 2)
		require.Equal(t, "dimension_0", agg.Group[0].Identifier)
		require.Equal(t, "region", agg.Group[0].RawExpr)
		require.Equal(t, "Region", agg.Group[0].Label)
		require.True(t, agg.Group[0].Key)

		require.Equal(t, "dimension_1", agg.Group[1].Identifier)
		require.Equal(t, "DATE_FORMAT(created_at, '%Y-%m-01')", agg.Group[1].RawExpr)
		require.True(t, agg.Group[1].Key)
	})

	t.Run("rows are ordered by every key in turn", func(t *testing.T) {
		_, agg, err := recordReportToDalPipeline(mod, "", "region, tags", "", filter.StateExcluded, nil)
		require.NoError(t, err)

		oo := agg.Filter.OrderBy()
		require.Len(t, oo, 2)
		require.Equal(t, "dimension_0", oo[0].Column)
		require.Equal(t, "dimension_1", oo[1].Column)
	})

	t.Run("fields are looked up per dimension", func(t *testing.T) {
		_, agg, err := recordReportToDalPipeline(mod, "", "region, tags", "", filter.StateExcluded, nil)
		require.NoError(t, err)

		require.False(t, agg.Group[0].MultiValue)
		require.True(t, agg.Group[1].MultiValue)
		require.Equal(t, "Tags", agg.Group[1].Label)
	})

	t.Run("one dimension is unchanged", func(t *testing.T) {
		_, agg, err := recordReportToDalPipeline(mod, "", "DATE_FORMAT(created_at, '%Y-%m-01')", "", filter.StateExcluded, nil)
		require.NoError(t, err)

		require.Len(t, agg.Group, 1)
		require.Equal(t, "DATE_FORMAT(created_at, '%Y-%m-01')", agg.Group[0].RawExpr)
		require.Len(t, agg.Filter.OrderBy(), 1)
	})

	t.Run("blank dimensions group everything into one bucket", func(t *testing.T) {
		_, agg, err := recordReportToDalPipeline(mod, "", "  ", "", filter.StateExcluded, nil)
		require.NoError(t, err)

		require.Len(t, agg.Group, 1)
		require.Equal(t, "'*'", agg.Group[0].RawExpr)
		require.IsType(t, &dal.TypeText{}, agg.Group[0].Type)
	})
}
