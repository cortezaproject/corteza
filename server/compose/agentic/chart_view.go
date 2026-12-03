package agentic

import (
	"context"
	"strconv"

	cmpService "github.com/crusttech/human/server/compose/service"
	cmpTypes "github.com/crusttech/human/server/compose/types"
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// The chat's page for a looked-up chart: its first report drawn as the record
// report view draws a report. Chat only; no MCP client is offered it, so the
// HTML is the report page's until a page of its own is built.
const uiChart = "ui://human/compose/chart"

// chartFigureRows is how many rows of each report a looked-up chart returns.
const chartFigureRows = 50

type (
	// chartView is what the chat draws a looked-up chart with: the report
	// view of the report at index Report of the result's figures, titled by
	// the chart.
	chartView struct {
		reportView
		Chart  chartViewRef `json:"chart"`
		Report int          `json:"report"`
	}

	// chartViewRef names the chart and, for a caller who can open its
	// editor, where it is edited.
	chartViewRef struct {
		Name string `json:"name"`
		URL  string `json:"url,omitempty"`
	}
)

func registerChartUIResource(reg toolRegistrar) {
	reg.RegisterUIResource(hmcp.UIResource{
		URI:         uiChart,
		Name:        "Chart",
		Description: "Draws the figures of a chart a compose_chart_lookup call returned.",
		HTML:        uiRecordReportHTML,
		Chat:        true,
	})
}

// chartLookupResult is one looked-up chart with each report's figures as the
// caller may read them, drawn in the chat from the first report that has
// rows. The editor link reaches the model only through the view.
func chartLookupResult(ctx context.Context, c *cmpTypes.Chart) (*mcp.CallToolResult, error) {
	extra := map[string]any{}
	url := chartLinks(ctx, c)["url"]
	if url != "" {
		extra["url"] = url
	}
	if c.Config.Custom != nil {
		columns := make([][]string, len(c.Config.Reports))
		for i, r := range c.Config.Reports {
			columns[i] = customChartColumns(r)
		}
		extra["columns"] = columns
	}

	figures := chartReportsRows(ctx, c, chartFigureRows)
	extra["figures"] = figures

	res, err := toolkit.JSONResultWithAny(c, extra)
	if err != nil {
		return nil, err
	}

	i := firstFigures(figures)
	if i < 0 {
		return res, nil
	}
	r := c.Config.Reports[i]
	mod, _ := cmpService.DefaultModule.FindByID(ctx, c.NamespaceID, r.ModuleID)
	if mod == nil {
		return res, nil
	}

	v := chartViewOf(c, mod, i, url)
	res = hmcp.WithViewData(res, v)
	res = hmcp.WithViewShown(res, chartShown(c, v))
	if url != "" {
		res = hmcp.WithViewOnly(res, "url")
	}
	return res, nil
}

// firstFigures is the index of the first report holding rows; -1 for none.
func firstFigures(ff []chartSample) int {
	for i, f := range ff {
		if len(f.Rows) > 0 {
			return i
		}
	}
	return -1
}

// chartViewOf is the view of report i of c over mod, grouped by its first
// dimension in the chart's own bucket. A custom chart's report opens on its
// table: its option draws what the report view cannot.
func chartViewOf(c *cmpTypes.Chart, mod *cmpTypes.Module, i int, url string) chartView {
	r := c.Config.Reports[i]
	metrics, _ := chartReportParams(r)

	display := ""
	if c.Config.Custom != nil {
		display = "table"
	}

	return chartView{
		reportView: reportViewOf(mod, chartViewDimension(r), metrics, display),
		Chart:      chartViewRef{Name: c.Name, URL: url},
		Report:     i,
	}
}

// chartViewDimension is the report's first dimension as compose_record_report
// names it: the field, or its bucket around it (MONTH(close_date)).
func chartViewDimension(r *cmpTypes.ChartConfigReport) string {
	if len(r.Dimensions) == 0 {
		return ""
	}
	field, _ := r.Dimensions[0]["field"].(string)
	modifier, _ := r.Dimensions[0]["modifier"].(string)
	if modifier != "" && modifier != chartNoGrouping {
		if _, ok := chartDimensionExprs[modifier]; ok {
			return modifier + "(" + field + ")"
		}
	}
	return field
}

// chartShown is what the chat draws a looked-up chart as, in words for the
// model.
func chartShown(c *cmpTypes.Chart, v chartView) string {
	var what string
	switch {
	case v.Display == "table":
		what = "a table of its first report's rows, with a Chart switch"
	case v.Dimension == nil:
		what = "headline figures"
	default:
		what = "a chart of these groups (a tile per group when there are only a few), with a Table switch"
	}
	if len(c.Config.Reports) > 1 {
		what += ", from report " + strconv.Itoa(v.Report) + " of the chart's figures"
	}
	if t := chartSavedType(c.Config.Reports[v.Report]); t != "" {
		what += "; the chat draws it in its own style, not as the " + t + " it is saved as"
	}
	return "the saved chart \"" + c.Name + "\" as " + what
}

// chartSavedType is the type a report's metrics are saved as when the chat
// draws it otherwise: anything but a bar or a line; "" for those.
func chartSavedType(r *cmpTypes.ChartConfigReport) string {
	for _, m := range r.Metrics {
		if t, _ := m["type"].(string); t != "" && t != "bar" && t != "line" {
			return t
		}
	}
	return ""
}
