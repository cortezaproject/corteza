package agentic

import (
	"context"
	_ "embed"
	"fmt"
	"math"
	"sort"
	"strings"

	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// Declarations for these handlers are in view_tools.go.

const uiViewShow = "ui://human/system/view"

//go:embed mcpui/view_show.gen.html
var uiViewShowHTML []byte

const (
	viewMaxColumns = 12
	viewMaxRows    = 200
	viewMaxLabels  = 100
	viewMaxSeries  = 8
	viewMaxMetrics = 6
	viewMaxText    = 200
)

type (
	viewRegistrar interface {
		RegisterTool(tool mcp.Tool, title string, handler server.ToolHandlerFunc, opts ...hmcp.RegisterOption)
		RegisterUIResource(ui hmcp.UIResource)
	}

	viewHandler struct {
		reg viewRegistrar
	}

	// viewSpec is what the view page draws: one of a table, a chart or
	// metrics, as the model described it.
	viewSpec struct {
		Kind      string           `json:"kind"`
		Title     string           `json:"title,omitempty"`
		Columns   []viewColumn     `json:"columns,omitempty"`
		Rows      []map[string]any `json:"rows,omitempty"`
		ChartType string           `json:"chartType,omitempty"`
		Labels    []string         `json:"labels,omitempty"`
		Series    []viewSeries     `json:"series,omitempty"`
		Metrics   []viewMetric     `json:"metrics,omitempty"`
	}

	viewColumn struct {
		Key   string `json:"key"`
		Label string `json:"label,omitempty"`
	}

	viewSeries struct {
		Name   string    `json:"name,omitempty"`
		Values []float64 `json:"values"`
	}

	viewMetric struct {
		Label string `json:"label"`
		Value string `json:"value"`
		Note  string `json:"note,omitempty"`
	}

	// viewShown is what the model reads back: what was drawn, not the figures
	// it sent.
	viewShown struct {
		Shown string `json:"shown"`
		Items int    `json:"items"`
		Note  string `json:"note"`
	}
)

func ViewHandler(reg viewRegistrar) *viewHandler {
	h := &viewHandler{reg: reg}
	h.register()
	return h
}

func (h *viewHandler) show(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	spec, err := viewSpecOf(args)
	if err != nil {
		return nil, toolkit.WithCode(err, toolkit.CodeInvalidArgument, "")
	}

	items := len(spec.Rows) + len(spec.Labels) + len(spec.Metrics)
	res, err := toolkit.JSONResult(viewShown{
		Shown: spec.Kind,
		Items: items,
		Note:  "The person sees this " + spec.Kind + " in the chat. Do not repeat its figures.",
	})
	if err != nil {
		return nil, err
	}
	return hmcp.WithViewData(res, spec), nil
}

// viewSpecOf reads and checks a view from the call's arguments.
func viewSpecOf(args map[string]any) (viewSpec, error) {
	spec := viewSpec{
		Kind:  toolkit.Str(args, "kind"),
		Title: clip(toolkit.Str(args, "title")),
	}

	switch spec.Kind {
	case "table":
		return spec, tableOf(&spec, args)
	case "chart":
		return spec, chartOf(&spec, args)
	case "metrics":
		return spec, metricsOf(&spec, args)
	}
	return spec, fmt.Errorf("kind must be table, chart or metrics")
}

func tableOf(spec *viewSpec, args map[string]any) error {
	rows, _ := args["rows"].([]any)
	if len(rows) == 0 || len(rows) > viewMaxRows {
		return fmt.Errorf("a table takes 1 to %d rows", viewMaxRows)
	}

	cols, _ := args["columns"].([]any)
	if len(cols) == 0 {
		cols = rowKeys(rows)
	}
	if len(cols) == 0 || len(cols) > viewMaxColumns {
		return fmt.Errorf("a table takes 1 to %d columns", viewMaxColumns)
	}
	keys := map[string]bool{}
	for i, raw := range cols {
		var key, label string
		switch c := raw.(type) {
		case string:
			key, label = strings.TrimSpace(c), c
		case map[string]any:
			key, label = strings.TrimSpace(toolkit.Str(c, "key")), toolkit.Str(c, "label")
		}
		if key == "" {
			return fmt.Errorf(`columns[%d] must be a row key, or {"key": a row key, "label": its heading}`, i)
		}
		if keys[key] {
			return fmt.Errorf("columns[%d]: key %q is used twice", i, key)
		}
		keys[key] = true
		spec.Columns = append(spec.Columns, viewColumn{Key: key, Label: clip(label)})
	}

	for i, raw := range rows {
		r, ok := raw.(map[string]any)
		if !ok {
			return fmt.Errorf("rows[%d] is not an object", i)
		}
		row := make(map[string]any, len(spec.Columns))
		for _, c := range spec.Columns {
			switch v := r[c.Key].(type) {
			case nil:
			case string:
				row[c.Key] = clip(v)
			case float64, bool:
				row[c.Key] = v
			default:
				return fmt.Errorf("rows[%d].%s must be a string, number or boolean", i, c.Key)
			}
		}
		spec.Rows = append(spec.Rows, row)
	}
	return nil
}

// rowKeys is the columns of a table sent without them: the first row's keys,
// sorted.
func rowKeys(rows []any) []any {
	first, _ := rows[0].(map[string]any)
	keys := make([]string, 0, len(first))
	for k := range first {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]any, len(keys))
	for i, k := range keys {
		out[i] = k
	}
	return out
}

func chartOf(spec *viewSpec, args map[string]any) error {
	spec.ChartType = toolkit.Str(args, "chartType")
	switch spec.ChartType {
	case "":
		spec.ChartType = "bar"
	case "bar", "line", "pie":
	default:
		return fmt.Errorf("chartType must be bar, line or pie")
	}

	labels, _ := args["labels"].([]any)
	if len(labels) == 0 || len(labels) > viewMaxLabels {
		return fmt.Errorf("a chart takes 1 to %d labels", viewMaxLabels)
	}
	for i, raw := range labels {
		l, ok := raw.(string)
		if !ok {
			return fmt.Errorf("labels[%d] is not a string", i)
		}
		spec.Labels = append(spec.Labels, clip(l))
	}

	series, _ := args["series"].([]any)
	max := viewMaxSeries
	if spec.ChartType == "pie" {
		max = 1
	}
	if len(series) == 0 || len(series) > max {
		return fmt.Errorf("a %s chart takes 1 to %d series", spec.ChartType, max)
	}
	for i, raw := range series {
		s, _ := raw.(map[string]any)
		vals, ok := s["values"].([]any)
		if !ok {
			// Chart.js names a series' numbers data.
			vals, _ = s["data"].([]any)
		}
		if len(vals) != len(spec.Labels) {
			return fmt.Errorf("series[%d] has %d values for %d labels", i, len(vals), len(spec.Labels))
		}
		out := viewSeries{Name: clip(toolkit.Str(s, "name")), Values: make([]float64, 0, len(vals))}
		for j, v := range vals {
			n, ok := v.(float64)
			if !ok || math.IsNaN(n) || math.IsInf(n, 0) {
				return fmt.Errorf("series[%d].values[%d] is not a number", i, j)
			}
			out.Values = append(out.Values, n)
		}
		spec.Series = append(spec.Series, out)
	}
	return nil
}

func metricsOf(spec *viewSpec, args map[string]any) error {
	metrics, _ := args["metrics"].([]any)
	if len(metrics) == 0 || len(metrics) > viewMaxMetrics {
		return fmt.Errorf("metrics takes 1 to %d figures", viewMaxMetrics)
	}
	for i, raw := range metrics {
		m, _ := raw.(map[string]any)
		label := strings.TrimSpace(toolkit.Str(m, "label"))
		value := strings.TrimSpace(fmt.Sprint(m["value"]))
		if label == "" || m["value"] == nil || value == "" {
			return fmt.Errorf("metrics[%d] needs a label and a value", i)
		}
		spec.Metrics = append(spec.Metrics, viewMetric{Label: clip(label), Value: clip(value), Note: clip(toolkit.Str(m, "note"))})
	}
	return nil
}

// clip keeps a text the view shows to a length it can lay out.
func clip(s string) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > viewMaxText {
		return string(r[:viewMaxText]) + "…"
	}
	return s
}
