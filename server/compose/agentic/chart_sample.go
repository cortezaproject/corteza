package agentic

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	cmpService "github.com/crusttech/human/server/compose/service"
	cmpTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/filter"
)

// chartDimensionExprs turns a dimension's field into the reporter's group
// expression, per modifier. It mirrors dimensionFunctions in
// lib/js/src/compose/types/chart/util.ts and shares its fixture
// (testdata/chart_dimension_modifiers.json).
var chartDimensionExprs = map[string]func(field string) string{
	chartNoGrouping: func(f string) string { return f },
	"DATE":          func(f string) string { return "DATE(" + f + ")" },
	"WEEK":          func(f string) string { return "WEEK(" + f + ")" },
	"MONTH":         func(f string) string { return "DATE_FORMAT(" + f + ", '%Y-%m-01')" },
	"QUARTER":       func(f string) string { return "QUARTER(" + f + ")" },
	"YEAR":          func(f string) string { return "DATE_FORMAT(" + f + ", '%Y-01-01')" },
}

// chartDimensionExpr is a dimension's group expression; an unknown modifier
// groups by the field's own values, as in the webapp.
func chartDimensionExpr(field, modifier string) string {
	if conv, ok := chartDimensionExprs[modifier]; ok {
		return conv(field)
	}
	return field
}

// chartBucketCall matches a dimension written as a chart modifier over a field,
// e.g. MONTH(close_date).
var chartBucketCall = regexp.MustCompile(`(?i)^(DATE|WEEK|MONTH|QUARTER|YEAR)\(\s*([A-Za-z_][A-Za-z0-9_]*)\s*\)$`)

// chartBucketDimensions rewrites each MODIFIER(field) dimension into the
// expression the chart groups by, so a report shows the chart's own buckets.
func chartBucketDimensions(dims []string) []string {
	out := make([]string, len(dims))
	for i, d := range dims {
		out[i] = d
		if m := chartBucketCall.FindStringSubmatch(strings.TrimSpace(d)); m != nil {
			out[i] = chartDimensionExpr(m[2], strings.ToUpper(m[1]))
		}
	}
	return out
}

// chartReportParams is what a custom chart sends the reporter for one report:
// every dimension joined with ", ", every metric but count as
// AGG(field) AS alias (CustomChart.formatReporterParams in lib/js).
func chartReportParams(r *cmpTypes.ChartConfigReport) (metrics, dimensions string) {
	mm := make([]string, 0, len(r.Metrics))
	for _, m := range r.Metrics {
		field, _ := m["field"].(string)
		if field == "" || field == "count" {
			continue
		}
		agg, _ := m["aggregate"].(string)
		mm = append(mm, fmt.Sprintf("%s(%s) AS %s", agg, field, customChartMetricAlias(m)))
	}

	dd := make([]string, 0, len(r.Dimensions))
	for _, d := range r.Dimensions {
		field, _ := d["field"].(string)
		if field == "" {
			continue
		}
		modifier, _ := d["modifier"].(string)
		dd = append(dd, chartDimensionExpr(field, modifier))
	}

	return strings.Join(mm, ","), strings.Join(dd, ", ")
}

const (
	chartSampleRows = 5

	// chartEmptyLabel is the webapp's chart.undefined, what a missing
	// dimension value reads as.
	chartEmptyLabel = "(empty)"
)

type chartSample struct {
	Report int              `json:"report"`
	Rows   []map[string]any `json:"rows,omitempty"`
	Total  *int             `json:"total,omitempty"`
	// Units are the prefix and suffix of the fields the report's metrics
	// aggregate, by field name.
	Units map[string]any `json:"units,omitempty"`
	Note  string         `json:"note,omitempty"`
}

// chartSamples runs each report of a custom chart as the caller and returns
// its first rows, labelled the way the chart draws them. A report that cannot
// run carries a note instead.
func chartSamples(ctx context.Context, c *cmpTypes.Chart) []chartSample {
	return chartReportsRows(ctx, c, chartSampleRows)
}

// chartReportsRows runs each report of c as the caller and returns up to
// limit of its rows, labelled the way the chart draws them; a report that
// cannot run carries a note instead.
func chartReportsRows(ctx context.Context, c *cmpTypes.Chart, limit int) []chartSample {
	out := make([]chartSample, len(c.Config.Reports))
	for i, r := range c.Config.Reports {
		out[i] = chartReportRows(ctx, c.NamespaceID, r, limit)
		out[i].Report = i
	}
	return out
}

func chartReportRows(ctx context.Context, nsID uint64, r *cmpTypes.ChartConfigReport, limit int) chartSample {
	if r == nil || r.ModuleID == 0 {
		return chartSample{Note: "the report names no module"}
	}
	if strings.Contains(r.Filter, "${") {
		return chartSample{Note: "the filter reads ${…} from the page or record the chart is placed on, so it has no rows until then"}
	}

	metrics, dimensions := chartReportParams(r)

	raw, err := cmpService.DefaultRecord.Report(ctx, nsID, r.ModuleID, metrics, dimensions, r.Filter, filter.StateExcluded)
	if err != nil {
		return chartSample{Note: "the report could not run: " + err.Error()}
	}

	rows := reportRows(raw)
	total := len(rows)
	if len(rows) > limit {
		rows = rows[:limit]
	}
	if rows == nil {
		rows = []map[string]any{}
	}

	mod, _ := cmpService.DefaultModule.FindByID(ctx, nsID, r.ModuleID)
	labelChartRows(ctx, mod, r, rows)

	out := chartSample{Rows: rows, Total: &total}
	if mod != nil {
		if units := metricUnits(mod, metrics); len(units) > 0 {
			out.Units = units
		}
	}
	return out
}

// labelChartRows puts in each dimension column what the chart shows there
// (labelCustomRows in ChartRenderer.vue): a Select's option text, a Bool's
// label (a false one is stored empty), a Record's label field, and "(empty)"
// for no value. Other kinds stay raw.
func labelChartRows(ctx context.Context, mod *cmpTypes.Module, r *cmpTypes.ChartConfigReport, rows []map[string]any) {
	for i, d := range r.Dimensions {
		col := "dimension_" + strconv.Itoa(i)
		name, _ := d["field"].(string)

		var f *cmpTypes.ModuleField
		if mod != nil {
			f = mod.Fields.FindByName(name)
		}

		var records map[string]string
		if f != nil && f.Kind == "Record" {
			records = chartRecordLabels(ctx, mod.NamespaceID, f, rows, col)
		}

		for _, row := range rows {
			v := row[col]
			if (v == nil || v == "") && (f == nil || f.Kind != "Bool") {
				row[col] = chartEmptyLabel
				continue
			}
			if f != nil {
				row[col] = chartDimensionLabel(f, v, records)
			}
		}
	}
}

func chartDimensionLabel(f *cmpTypes.ModuleField, v any, records map[string]string) any {
	switch f.Kind {
	case "Bool":
		if v == "1" {
			return firstNonEmpty(f.Options.String("trueLabel"), "Yes")
		}
		return firstNonEmpty(f.Options.String("falseLabel"), "No")

	case "Select":
		s, ok := v.(string)
		if !ok {
			return v
		}
		opts, _ := f.Options["options"].([]any)
		for _, o := range opts {
			om, _ := o.(map[string]any)
			if om == nil || om["value"] != s {
				continue
			}
			if text, _ := om["text"].(string); text != "" {
				return text
			}
		}
		return v

	case "Record":
		if l, ok := records[fmt.Sprint(v)]; ok {
			return l
		}
	}
	return v
}

// chartRecordLabels resolves the record IDs in one dimension column through
// the refs logic the record tools use.
func chartRecordLabels(ctx context.Context, nsID uint64, f *cmpTypes.ModuleField, rows []map[string]any, col string) map[string]string {
	refMod, err := strconv.ParseUint(f.Options.String("moduleID"), 10, 64)
	if err != nil || refMod == 0 {
		return nil
	}

	ids := map[uint64]struct{}{}
	for _, raw := range dimensionValues(rows, col) {
		if id, err := strconv.ParseUint(raw, 10, 64); err == nil && id > 0 {
			ids[id] = struct{}{}
		}
	}

	out := map[string]string{}
	addRecordLabels(ctx, out, nil, nil, nsID, refMod, &refTarget{
		ids:              ids,
		labelField:       f.Options.String("labelField"),
		recordLabelField: f.Options.String("recordLabelField"),
	})
	return out
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}
