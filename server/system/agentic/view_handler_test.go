package agentic

import (
	"context"
	"testing"

	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func showView(t *testing.T, args map[string]any) (any, *hmcp.ToolView, error) {
	t.Helper()
	reg := hmcp.NewRegistry()
	ViewHandler(reg)
	return reg.ExecuteToolWithView(context.Background(), "system_view_show", args)
}

// TL;DR: the assistant draws figures it already has as a table, a chart or
// metrics; the model reads back only what was shown, never the figures again.
func TestViewShow_DrawsWhatItWasGiven(t *testing.T) {
	res, view, err := showView(t, map[string]any{
		"kind":    "table",
		"title":   "Deals by owner",
		"columns": []any{map[string]any{"key": "owner", "label": "Owner"}, map[string]any{"key": "total"}},
		"rows":    []any{map[string]any{"owner": "Maja", "total": 84000.0, "extra": "dropped"}},
	})
	require.NoError(t, err)
	require.NotNil(t, view)
	assert.Equal(t, uiViewShow, view.Resource)

	spec := view.Data.(viewSpec)
	assert.Equal(t, "table", spec.Kind)
	assert.Equal(t, []map[string]any{{"owner": "Maja", "total": 84000.0}}, spec.Rows, "only the columns' keys are kept")

	assert.Equal(t, "table", res.(map[string]any)["shown"])
	assert.NotContains(t, res, "rows", "the model does not read its figures back")
}

// A model names columns by their keys, or leaves them out; the table is drawn
// either way.
func TestViewShow_TakesColumnsByName(t *testing.T) {
	row := map[string]any{"Opportunity": "Helios", "Weighted": "€129,500"}

	_, view, err := showView(t, map[string]any{
		"kind": "table", "columns": []any{"Weighted", "Opportunity"}, "rows": []any{row},
	})
	require.NoError(t, err)
	spec := view.Data.(viewSpec)
	assert.Equal(t, []viewColumn{{Key: "Weighted", Label: "Weighted"}, {Key: "Opportunity", Label: "Opportunity"}}, spec.Columns)
	assert.Equal(t, []map[string]any{row}, spec.Rows)

	_, view, err = showView(t, map[string]any{"kind": "table", "rows": []any{row}})
	require.NoError(t, err)
	spec = view.Data.(viewSpec)
	assert.Equal(t, []viewColumn{{Key: "Opportunity", Label: "Opportunity"}, {Key: "Weighted", Label: "Weighted"}}, spec.Columns,
		"without columns, the first row's keys in order")
	assert.Equal(t, []map[string]any{row}, spec.Rows)
}

func TestViewShow_TakesSeriesNumbersAsData(t *testing.T) {
	_, view, err := showView(t, map[string]any{
		"kind": "chart", "labels": []any{"x", "y"},
		"series": []any{map[string]any{"name": "Weighted", "data": []any{1.0, 2.0}}},
	})
	require.NoError(t, err)
	assert.Equal(t, []float64{1, 2}, view.Data.(viewSpec).Series[0].Values)
}

func TestViewShow_ChecksTheShape(t *testing.T) {
	for name, args := range map[string]map[string]any{
		"unknown kind":      {"kind": "map"},
		"table, no columns": {"kind": "table", "rows": []any{map[string]any{}}},
		"table, no rows":    {"kind": "table", "columns": []any{map[string]any{"key": "a"}}},
		"table, twice a key": {"kind": "table",
			"columns": []any{map[string]any{"key": "a"}, map[string]any{"key": "a"}},
			"rows":    []any{map[string]any{"a": 1.0}}},
		"table, a nested value": {"kind": "table",
			"columns": []any{map[string]any{"key": "a"}},
			"rows":    []any{map[string]any{"a": map[string]any{}}}},
		"chart, values short": {"kind": "chart", "labels": []any{"x", "y"},
			"series": []any{map[string]any{"values": []any{1.0}}}},
		"chart, a pie of two": {"kind": "chart", "chartType": "pie", "labels": []any{"x"},
			"series": []any{map[string]any{"values": []any{1.0}}, map[string]any{"values": []any{2.0}}}},
		"chart, unknown type": {"kind": "chart", "chartType": "radar", "labels": []any{"x"},
			"series": []any{map[string]any{"values": []any{1.0}}}},
		"metrics, no value": {"kind": "metrics", "metrics": []any{map[string]any{"label": "L"}}},
		"metrics, too many": {"kind": "metrics", "metrics": []any{
			map[string]any{"label": "a", "value": "1"}, map[string]any{"label": "b", "value": "1"},
			map[string]any{"label": "c", "value": "1"}, map[string]any{"label": "d", "value": "1"},
			map[string]any{"label": "e", "value": "1"}, map[string]any{"label": "f", "value": "1"},
			map[string]any{"label": "g", "value": "1"}}},
	} {
		t.Run(name, func(t *testing.T) {
			_, _, err := showView(t, args)
			assert.Error(t, err)
		})
	}
}

func TestViewShow_ChartAndMetrics(t *testing.T) {
	_, view, err := showView(t, map[string]any{
		"kind": "chart", "labels": []any{"Q1", "Q2"},
		"series": []any{map[string]any{"name": "Won", "values": []any{3.0, 5.0}}},
	})
	require.NoError(t, err)
	spec := view.Data.(viewSpec)
	assert.Equal(t, "bar", spec.ChartType, "a chart is a bar chart unless asked otherwise")
	assert.Equal(t, []viewSeries{{Name: "Won", Values: []float64{3, 5}}}, spec.Series)

	_, view, err = showView(t, map[string]any{
		"kind":    "metrics",
		"metrics": []any{map[string]any{"label": "Projected", "value": "€190k", "note": "pipeline × 46%"}},
	})
	require.NoError(t, err)
	assert.Equal(t, []viewMetric{{Label: "Projected", Value: "€190k", Note: "pipeline × 46%"}}, view.Data.(viewSpec).Metrics)
}

// Arguments a kind does not draw from are named back to the model, so it
// learns they were left out; a series' label is read as its name.
func TestViewShow_NamesWhatItIgnored(t *testing.T) {
	res, view, err := showView(t, map[string]any{
		"kind": "chart", "labels": []any{"x"},
		"series":  []any{map[string]any{"label": "Weighted", "values": []any{1.0}}},
		"rows":    []any{map[string]any{"x": 1.0}},
		"metrics": []any{},
	})
	require.NoError(t, err)
	assert.Equal(t, "Weighted", view.Data.(viewSpec).Series[0].Name)

	shown := res.(map[string]any)
	assert.Equal(t, []any{"metrics", "rows"}, shown["ignored"])
	assert.Contains(t, shown["note"], "does not use metrics, rows")

	res, _, err = showView(t, map[string]any{"kind": "metrics", "title": "T", "metrics": []any{map[string]any{"label": "a", "value": "1"}}})
	require.NoError(t, err)
	assert.NotContains(t, res, "ignored", "nothing ignored, nothing said")
}
