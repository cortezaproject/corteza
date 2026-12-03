package agentic

import (
	"testing"

	cmpTypes "github.com/crusttech/human/server/compose/types"
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type uiCapture struct {
	tools map[string]mcp.Tool
	ui    map[string]hmcp.UIResource
}

func (c *uiCapture) RegisterTool(t mcp.Tool, _ string, _ server.ToolHandlerFunc, _ ...hmcp.RegisterOption) {
	c.tools[t.Name] = t
}

func (c *uiCapture) RegisterUIResource(ui hmcp.UIResource) { c.ui[ui.URI] = ui }

func TestChartLookupLinksAChatOnlyView(t *testing.T) {
	reg := &uiCapture{tools: map[string]mcp.Tool{}, ui: map[string]hmcp.UIResource{}}
	ChartHandler(reg)

	assert.Equal(t, uiChart, hmcp.UIOf(reg.tools["compose_chart_lookup"]))
	for _, name := range []string{"compose_chart_create", "compose_chart_update"} {
		assert.Empty(t, hmcp.UIOf(reg.tools[name]), "%s draws nothing", name)
	}

	ui, ok := reg.ui[uiChart]
	require.True(t, ok)
	assert.True(t, ui.Chat, "the chat draws it")
	assert.False(t, ui.Public, "no MCP client is offered it")
}

func TestChartViewOf(t *testing.T) {
	mod := &cmpTypes.Module{
		Name: "Deals",
		Fields: cmpTypes.ModuleFieldSet{
			{Name: "closed", Label: "Closed", Kind: "DateTime"},
			{Name: "amount", Label: "Amount", Kind: "Number"},
		},
	}
	report := func(modifier string) *cmpTypes.ChartConfigReport {
		return &cmpTypes.ChartConfigReport{
			Dimensions: []map[string]any{{"field": "closed", "modifier": modifier}},
			Metrics:    []map[string]any{{"field": "amount", "aggregate": "SUM"}},
		}
	}
	chart := &cmpTypes.Chart{Name: "Won by month", Config: cmpTypes.ChartConfig{
		Reports: []*cmpTypes.ChartConfigReport{report("(no grouping / buckets)"), report("MONTH")},
	}}

	v := chartViewOf(chart, mod, 1, "/edit")
	assert.Equal(t, chartViewRef{Name: "Won by month", URL: "/edit"}, v.Chart)
	assert.Equal(t, 1, v.Report)
	assert.Equal(t, "MONTH", v.Bucket, "the chart's bucket is the view's")
	require.NotNil(t, v.Dimension)
	assert.Equal(t, "closed", v.Dimension.Name)
	require.Len(t, v.Metrics, 1)
	assert.Equal(t, reportMetric{Key: "sum_amount", Field: "amount", Aggregate: "SUM", Label: "Amount"}, v.Metrics[0])
	assert.Empty(t, v.Display)
	assert.Contains(t, chartShown(chart, v), "from report 1 of the chart's figures")

	assert.Empty(t, chartViewOf(chart, mod, 0, "").Bucket, "no grouping is the field's own values")
	assert.NotContains(t, chartShown(chart, v), "saved as", "a bar chart is drawn as bars")

	chart.Config.Reports[1].Metrics[0]["type"] = "doughnut"
	assert.Contains(t, chartShown(chart, v), "not as the doughnut it is saved as")

	chart.Config.Custom = &cmpTypes.ChartConfigCustom{}
	custom := chartViewOf(chart, mod, 0, "")
	assert.Equal(t, "table", custom.Display, "a custom chart opens on its table")
	assert.Contains(t, chartShown(chart, custom), "a table of its first report's rows")
}
