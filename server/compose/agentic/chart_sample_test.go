package agentic

import (
	"context"
	"encoding/json"
	"os"
	"sort"
	"testing"

	cmpTypes "github.com/crusttech/human/server/compose/types"
	"github.com/stretchr/testify/require"
)

// TestChartDimensionModifiersContract is the Go half of the dimension modifier
// contract; the other is dimensionFunctions.convert in
// lib/js/src/compose/types/chart/util.ts, on the same fixture.
func TestChartDimensionModifiersContract(t *testing.T) {
	var fixture struct {
		Field       string            `json:"field"`
		Expressions map[string]string `json:"expressions"`
	}

	raw, err := os.ReadFile("testdata/chart_dimension_modifiers.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, &fixture))
	require.NotEmpty(t, fixture.Expressions)

	var fixed, table []string
	for m := range fixture.Expressions {
		fixed = append(fixed, m)
	}
	for m := range chartDimensionExprs {
		table = append(table, m)
	}
	sort.Strings(fixed)
	sort.Strings(table)
	require.Equal(t, fixed, table, "the Go table and the fixture name different modifiers")
	require.ElementsMatch(t, chartModifiers, table, "chartModifiers and the table name different modifiers")

	for m, want := range fixture.Expressions {
		require.Equal(t, want, chartDimensionExpr(fixture.Field, m), "modifier %s", m)
	}
}

func TestChartReportParams(t *testing.T) {
	metrics, dimensions := chartReportParams(&cmpTypes.ChartConfigReport{
		Dimensions: []map[string]any{
			{"field": "region", "modifier": chartNoGrouping},
			{"field": "close_date", "modifier": "MONTH"},
			{"field": ""},
		},
		Metrics: []map[string]any{
			{"field": "count"},
			{"field": "amount", "aggregate": "SUM"},
			{"field": "amount", "aggregate": "AVG", "alias": "avg_deal"},
		},
	})

	require.Equal(t, "SUM(amount) AS sum_amount,AVG(amount) AS avg_deal", metrics)
	require.Equal(t, "region, DATE_FORMAT(close_date, '%Y-%m-01')", dimensions)
}

func TestChartBucketDimensions(t *testing.T) {
	require.Equal(t,
		[]string{"region", "DATE_FORMAT(close_date, '%Y-%m-01')", "QUARTER(close_date)", "DATE_FORMAT(close_date, '%Y-01-01')", "DATE(x)", "WEEK(x)", "DATE_FORMAT(x, '%Y')"},
		chartBucketDimensions([]string{"region", "MONTH(close_date)", "quarter( close_date )", "YEAR(close_date)", "DATE(x)", "WEEK(x)", "DATE_FORMAT(x, '%Y')"}),
	)
}

// The kinds the chart labels, without the Record lookup (that needs a store;
// tests/compose covers it end to end).
func TestChartDimensionLabel(t *testing.T) {
	sel := &cmpTypes.ModuleField{Kind: "Select", Options: cmpTypes.ModuleFieldOptions{
		"options": []any{
			map[string]any{"value": "emea", "text": "EMEA"},
			map[string]any{"value": "apac", "text": ""},
			"plain",
		},
	}}
	require.Equal(t, "EMEA", chartDimensionLabel(sel, "emea", nil))
	require.Equal(t, "apac", chartDimensionLabel(sel, "apac", nil))
	require.Equal(t, "plain", chartDimensionLabel(sel, "plain", nil))

	plain := &cmpTypes.ModuleField{Kind: "Bool"}
	require.Equal(t, "Yes", chartDimensionLabel(plain, "1", nil))
	require.Equal(t, "No", chartDimensionLabel(plain, "0", nil))

	named := &cmpTypes.ModuleField{Kind: "Bool", Options: cmpTypes.ModuleFieldOptions{"trueLabel": "Won", "falseLabel": "Lost"}}
	require.Equal(t, "Won", chartDimensionLabel(named, "1", nil))
	require.Equal(t, "Lost", chartDimensionLabel(named, "0", nil))

	rec := &cmpTypes.ModuleField{Kind: "Record"}
	require.Equal(t, "Acme", chartDimensionLabel(rec, "42", map[string]string{"42": "Acme"}))
	require.Equal(t, "43", chartDimensionLabel(rec, "43", map[string]string{"42": "Acme"}))

	user := &cmpTypes.ModuleField{Kind: "User"}
	require.Equal(t, "42", chartDimensionLabel(user, "42", map[string]string{"42": "Acme"}))
}

func TestLabelChartRowsMarksEmpty(t *testing.T) {
	mod := &cmpTypes.Module{Fields: cmpTypes.ModuleFieldSet{
		{Name: "won", Kind: "Bool"},
		{Name: "note", Kind: "String"},
	}}
	rows := []map[string]any{
		{"dimension_0": nil, "dimension_1": "", "dimension_2": float64(0), "count": float64(1)},
		{"dimension_0": "1", "dimension_1": "x", "dimension_2": float64(3), "count": float64(2)},
	}
	labelChartRows(context.Background(), mod, &cmpTypes.ChartConfigReport{Dimensions: []map[string]any{
		{"field": "won"}, {"field": "note"}, {"field": "createdAt", "modifier": "QUARTER"},
	}}, rows)

	require.Equal(t, []map[string]any{
		// A false Bool is stored empty and reads as its false label.
		{"dimension_0": "No", "dimension_1": chartEmptyLabel, "dimension_2": float64(0), "count": float64(1)},
		{"dimension_0": "Yes", "dimension_1": "x", "dimension_2": float64(3), "count": float64(2)},
	}, rows)
}
