package compose

import (
	"encoding/json"
	"strconv"
	"testing"
	"time"

	"github.com/crusttech/human/server/compose/agentic"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/require"
)

// A custom chart's create reply carries each report's first rows labelled the
// way the webapp chart draws them.
func TestChartToolSampleRows(t *testing.T) {
	h := newHelper(t)
	h.clearRecords()

	ns := h.makeNamespace("chart sample namespace")
	rep := h.makeModule(ns, "rep", &types.ModuleField{Name: "name", Kind: "String"})
	deal := h.makeModule(ns, "deal",
		&types.ModuleField{Name: "region", Kind: "Select", Options: types.ModuleFieldOptions{
			"options": []any{
				map[string]any{"value": "emea", "text": "EMEA"},
				map[string]any{"value": "americas", "text": "Americas"},
			},
		}},
		&types.ModuleField{Name: "account", Kind: "Record", Options: types.ModuleFieldOptions{
			"moduleID":   strconv.FormatUint(rep.ID, 10),
			"labelField": "name",
		}},
		&types.ModuleField{Name: "close_date", Kind: "DateTime"},
		&types.ModuleField{Name: "won", Kind: "Bool", Options: types.ModuleFieldOptions{"trueLabel": "Won"}},
		&types.ModuleField{Name: "amount", Kind: "Number"},
	)
	h.allowReports()
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "chart.create")
	helpers.AllowMe(h, types.ChartRbacResource(0, 0), "read", "update")

	ana := h.makeRecord(rep, &types.RecordValue{Name: "name", Value: "Ana"})
	ref := func(r *types.Record) *types.RecordValue {
		return &types.RecordValue{Name: "account", Value: strconv.FormatUint(r.ID, 10), Ref: r.ID}
	}
	val := func(name, v string) *types.RecordValue { return &types.RecordValue{Name: name, Value: v} }

	h.makeRecord(deal, val("region", "emea"), ref(ana), val("close_date", "2026-01-07T10:00:00Z"), val("won", "1"), val("amount", "10"))
	h.makeRecord(deal, val("region", "emea"), ref(ana), val("close_date", "2026-01-20T10:00:00Z"), val("won", "1"), val("amount", "5"))
	h.makeRecord(deal, val("region", "americas"), ref(ana), val("close_date", "2026-02-03T10:00:00Z"), val("won", ""), val("amount", "7"))
	h.makeRecord(deal, ref(ana), val("amount", "1"))

	tools := toolCapture{}
	agentic.ChartHandler(tools)
	create := tools["compose_chart_create"]
	require.NotNil(t, create)

	moduleID := strconv.FormatUint(deal.ID, 10)
	config := map[string]any{
		"reports": []any{
			map[string]any{
				"moduleID": moduleID,
				"dimensions": []any{
					map[string]any{"field": "region"},
					map[string]any{"field": "account"},
					map[string]any{"field": "close_date", "modifier": "MONTH"},
					map[string]any{"field": "won"},
				},
				"metrics": []any{map[string]any{"field": "amount", "aggregate": "SUM"}},
			},
			map[string]any{
				"moduleID": moduleID,
				"filter":   "owner = ${record.values.owner}",
				"metrics":  []any{map[string]any{"field": "count"}},
			},
		},
		"custom": map[string]any{"option": map[string]any{
			"series": []any{map[string]any{"type": "bar", "encode": map[string]any{"x": "dimension_0", "y": "sum_amount"}}},
		}},
	}

	req := mcp.CallToolRequest{}
	req.Params.Name = "compose_chart_create"
	req.Params.Arguments = map[string]any{
		"namespace":   strconv.FormatUint(ns.ID, 10),
		"name":        "Sample",
		"description": "Amounts in EUR",
		"config":      config,
	}
	res, err := create(h.secCtx(), req)
	require.NoError(t, err)

	text, ok := res.Content[0].(mcp.TextContent)
	require.True(t, ok)

	var out struct {
		Meta struct {
			Description string `json:"description"`
		} `json:"meta"`
		Sample []struct {
			Report int              `json:"report"`
			Rows   []map[string]any `json:"rows"`
			Total  *int             `json:"total"`
			Note   string           `json:"note"`
		} `json:"sample"`
	}
	require.NoError(t, json.Unmarshal([]byte(text.Text), &out))

	require.Equal(t, "Amounts in EUR", out.Meta.Description)
	require.Len(t, out.Sample, 2)

	// A false Bool is stored as "", and reads as its false label, as in the webapp.
	first := out.Sample[0]
	require.Empty(t, first.Note)
	require.NotNil(t, first.Total)
	require.Equal(t, 3, *first.Total)
	require.ElementsMatch(t, []map[string]any{
		{"dimension_0": "EMEA", "dimension_1": "Ana", "dimension_2": "2026-01-01", "dimension_3": "Won", "count": float64(2), "sum_amount": float64(15)},
		{"dimension_0": "Americas", "dimension_1": "Ana", "dimension_2": "2026-02-01", "dimension_3": "No", "count": float64(1), "sum_amount": float64(7)},
		{"dimension_0": "(empty)", "dimension_1": "Ana", "dimension_2": "(empty)", "dimension_3": "No", "count": float64(1), "sum_amount": float64(1)},
	}, first.Rows)

	second := out.Sample[1]
	require.Equal(t, 1, second.Report)
	require.Nil(t, second.Rows)
	require.Contains(t, second.Note, "${")
}

// compose_record_report takes a chart's bucket modifiers as dimensions, and
// refuses a list sent as a JSON array.
func TestRecordReportToolBuckets(t *testing.T) {
	h := newHelper(t)
	h.clearRecords()

	mod := h.repoMakeRecordModuleWithFields(
		"record report buckets module",
		&types.ModuleField{Name: "region", Kind: "String"},
	)
	h.allowReports()

	jan := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	feb := time.Date(2026, 2, 15, 12, 0, 0, 0, time.UTC)
	h.makeRecordAt(mod, jan, &types.RecordValue{Name: "region", Value: "north"})
	h.makeRecordAt(mod, feb, &types.RecordValue{Name: "region", Value: "north"})

	tools := toolCapture{}
	agentic.RecordHandler(tools)

	call := func(args map[string]any) (*mcp.CallToolResult, error) {
		args["namespace"] = strconv.FormatUint(mod.NamespaceID, 10)
		args["module"] = strconv.FormatUint(mod.ID, 10)
		req := mcp.CallToolRequest{}
		req.Params.Arguments = args
		return tools["compose_record_report"](h.secCtx(), req)
	}

	rows := func(res *mcp.CallToolResult) (out []reportDimRow) {
		var body struct {
			Rows []reportDimRow `json:"rows"`
		}
		text, ok := res.Content[0].(mcp.TextContent)
		require.True(t, ok)
		require.NoError(t, json.Unmarshal([]byte(text.Text), &body))
		return body.Rows
	}

	t.Run("MONTH and YEAR give the chart's buckets", func(t *testing.T) {
		res, err := call(map[string]any{"dimensions": "MONTH(created_at), YEAR(created_at)"})
		require.NoError(t, err)
		require.Equal(t, []reportDimRow{
			{"dimension_0": "2026-01-01", "dimension_1": "2026-01-01", "count": float64(1)},
			{"dimension_0": "2026-02-01", "dimension_1": "2026-01-01", "count": float64(1)},
		}, rows(res))
	})

	t.Run("QUARTER groups by quarter", func(t *testing.T) {
		res, err := call(map[string]any{"dimensions": "QUARTER(created_at)"})
		require.NoError(t, err)
		require.Equal(t, []reportDimRow{{"dimension_0": float64(1), "count": float64(2)}}, rows(res))
	})

	for _, key := range []string{"dimensions", "metrics", "dimension"} {
		t.Run(key+" as a JSON array is refused", func(t *testing.T) {
			_, err := call(map[string]any{key: []any{"region"}})
			require.Error(t, err)
			require.Contains(t, err.Error(), "comma-separated string, e.g.")
		})
	}
}

// A chart looked up by ID returns each report's rows as the chart shows them,
// and its first report drawn in the chat, titled by the chart. Its editor
// link is for a caller who can manage the namespace only, and reaches the
// model only through the view.
func TestChartLookupDrawsItsFigures(t *testing.T) {
	h := newHelper(t)
	h.clearRecords()

	ns := h.makeNamespace("chart lookup namespace")
	deal := h.makeModule(ns, "deal",
		&types.ModuleField{Name: "region", Label: "Region", Kind: "Select", Options: types.ModuleFieldOptions{
			"options": []any{
				map[string]any{"value": "emea", "text": "EMEA"},
				map[string]any{"value": "americas", "text": "Americas"},
			},
		}},
		&types.ModuleField{Name: "amount", Label: "Amount", Kind: "Number", Options: types.ModuleFieldOptions{"prefix": "€"}},
	)
	h.allowReports()
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "chart.create")
	helpers.AllowMe(h, types.ChartRbacResource(0, 0), "read", "update")

	val := func(name, v string) *types.RecordValue { return &types.RecordValue{Name: name, Value: v} }
	h.makeRecord(deal, val("region", "emea"), val("amount", "10"))
	h.makeRecord(deal, val("region", "emea"), val("amount", "5"))
	h.makeRecord(deal, val("region", "americas"), val("amount", "7"))

	tools := toolCapture{}
	agentic.ChartHandler(tools)

	call := func(name string, args map[string]any) *mcp.CallToolResult {
		args["namespace"] = strconv.FormatUint(ns.ID, 10)
		req := mcp.CallToolRequest{}
		req.Params.Name = name
		req.Params.Arguments = args
		res, err := tools[name](h.secCtx(), req)
		require.NoError(t, err)
		return res
	}

	created := call("compose_chart_create", map[string]any{
		"name": "Amount by region",
		"config": map[string]any{"reports": []any{map[string]any{
			"moduleID":   strconv.FormatUint(deal.ID, 10),
			"dimensions": []any{map[string]any{"field": "region"}},
			"metrics":    []any{map[string]any{"field": "amount", "aggregate": "SUM", "type": "bar"}},
		}}},
	})
	var made struct {
		ChartID string `json:"chartID"`
	}
	require.NoError(t, json.Unmarshal([]byte(created.Content[0].(mcp.TextContent).Text), &made))

	lookup := func() (map[string]any, map[string]any) {
		res := call("compose_chart_lookup", map[string]any{"chart": made.ChartID})
		var out map[string]any
		require.NoError(t, json.Unmarshal([]byte(res.Content[0].(mcp.TextContent).Text), &out))
		require.NotNil(t, res.Meta, "a looked-up chart with rows carries a view")
		raw, err := json.Marshal(res.Meta.AdditionalFields["human.dev/view"])
		require.NoError(t, err)
		var view map[string]any
		require.NoError(t, json.Unmarshal(raw, &view))
		require.Contains(t, res.Meta.AdditionalFields["human.dev/shown"], `the saved chart "Amount by region"`)
		return out, view
	}

	t.Run("figures and view, no editor link without manage", func(t *testing.T) {
		out, view := lookup()

		figures := out["figures"].([]any)
		require.Len(t, figures, 1)
		first := figures[0].(map[string]any)
		require.ElementsMatch(t, []any{
			map[string]any{"dimension_0": "EMEA", "count": float64(2), "sum_amount": float64(15)},
			map[string]any{"dimension_0": "Americas", "count": float64(1), "sum_amount": float64(7)},
		}, first["rows"])
		require.Equal(t, float64(2), first["total"])
		require.Equal(t, "€", first["units"].(map[string]any)["amount"].(map[string]any)["prefix"])

		require.NotContains(t, out, "url")
		require.Equal(t, map[string]any{"name": "Amount by region"}, view["chart"])
		require.Equal(t, "deal", view["module"].(map[string]any)["name"])
		require.Equal(t, "region", view["dimension"].(map[string]any)["name"])
		require.Equal(t, "sum_amount", view["metrics"].([]any)[0].(map[string]any)["key"])
		require.Equal(t, float64(0), view["report"])
		require.NotContains(t, view, "display")
	})

	t.Run("the editor link goes to the view for a caller who can manage", func(t *testing.T) {
		helpers.AllowMe(h, types.NamespaceRbacResource(0), "manage")
		out, view := lookup()
		url := view["chart"].(map[string]any)["url"].(string)
		require.Contains(t, url, "/admin/charts/"+made.ChartID+"/edit")
		require.Equal(t, url, out["url"], "the handler returns it; the run keeps it from the model")
	})
}
