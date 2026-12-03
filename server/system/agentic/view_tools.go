package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// View tools: a table, chart or metrics the model draws in the chat from
// figures it already has. Nothing is read or written; the segment is named for
// what the person is shown.
//
// This file holds declarations only. Implementations are in view_handler.go.

func (h *viewHandler) register() {
	h.reg.RegisterUIResource(hmcp.UIResource{
		URI:         uiViewShow,
		Name:        "View",
		Description: "Draws the table, chart or metrics a system_view_show call describes.",
		HTML:        uiViewShowHTML,
		Chat:        true,
	})
	// The page system_project_status links to.
	h.reg.RegisterUIResource(hmcp.UIResource{
		URI:         uiProjectStatus,
		Name:        "Project status",
		Description: "Draws a project's stages, gaps and approval gates from a system_project_status call.",
		HTML:        uiProjectStatusHTML,
		Chat:        true,
	})

	h.reg.RegisterTool(
		mcp.NewTool("system_view_show",
			mcp.WithDescription(
				"Show the person a table, chart or metrics in the chat, drawn from figures you already have: "+
					"rows you combined from several lookups, a comparison, a figure you worked out. The view is "+
					"labelled as the assistant's figures. Records a single compose_record_lookup or "+
					"compose_record_report returned are already drawn: do not show them again. 'kind' picks "+
					"the view. table: 'rows' (objects keyed by column, at most 200) and 'columns' (each a "+
					"key and label, in order, at most 12; left out, the rows' keys). chart: 'chartType' (bar, line or pie), 'labels' (the categories, "+
					"at most 100) and 'series' (name and one number per label, at most 8 series; pie takes one). "+
					"metrics: 'metrics', at most 6, each a 'label', a 'value' as it should read (\"€190k\", "+
					"\"46%\") and an optional 'note' saying how it was worked out. 'title' heads the view. Returns "+
					"what was shown; the person sees the view, so do not repeat its figures in your answer.",
			),
			mcp.WithString("kind", mcp.Required(), mcp.Enum("table", "chart", "metrics"),
				mcp.Description("table, chart or metrics.")),
			mcp.WithString("title", mcp.Description("What the view shows, in a few words.")),
			mcp.WithArray("columns", mcp.Description("table: the columns, in order; left out, the first row's keys."),
				mcp.Items(map[string]any{
					"type": "object",
					"properties": map[string]any{
						"key":   map[string]any{"type": "string", "description": "The key each row holds the column's value under."},
						"label": map[string]any{"type": "string", "description": "The column's heading."},
					},
					"required": []string{"key"},
				})),
			mcp.WithArray("rows", mcp.Description("table: the rows, each an object keyed by the column keys; a value is a string, number or boolean."),
				mcp.Items(map[string]any{"type": "object"})),
			mcp.WithString("chartType", mcp.Enum("bar", "line", "pie"), mcp.Description("chart: bar (default), line or pie.")),
			mcp.WithArray("labels", mcp.Description("chart: the categories along the axis, or the slices of a pie."),
				mcp.Items(map[string]any{"type": "string"})),
			mcp.WithArray("series", mcp.Description("chart: each series' name and one number per label."),
				mcp.Items(map[string]any{
					"type": "object",
					"properties": map[string]any{
						"name":   map[string]any{"type": "string"},
						"values": map[string]any{"type": "array", "items": map[string]any{"type": "number"}},
					},
					"required": []string{"values"},
				})),
			mcp.WithArray("metrics", mcp.Description("metrics: the headline figures."),
				mcp.Items(map[string]any{
					"type": "object",
					"properties": map[string]any{
						"label": map[string]any{"type": "string"},
						"value": map[string]any{"type": "string", "description": "The figure as it should read."},
						"note":  map[string]any{"type": "string", "description": "How it was worked out, in a few words."},
					},
					"required": []string{"label", "value"},
				})),
			hmcp.InGroup(hmcp.GroupUsage),
			hmcp.WithRisk(hmcp.RiskRead),
			hmcp.WithUI(uiViewShow),
		),
		"Show a view",
		h.show,
	)
}
