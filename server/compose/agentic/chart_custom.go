package agentic

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	cmpTypes "github.com/crusttech/human/server/compose/types"
)

// A custom chart stores a raw ECharts option in config.custom.option; the
// webapp feeds each report's rows to it as dataset[i]. These checks mirror
// lib/js/src/compose/types/chart/custom.ts and share its fixture
// (testdata/custom_chart_cases.json).

const customChartOptionLimit = 64 * 1024

var (
	customChartAliasPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	customChartShapers      = []string{"rows", "nodes", "links", "tree", "pivot", "series", "items", "boxplot", "values", "frames", "fraction"}

	// The keys each shaper reads besides $report and as.
	customChartShaperParams = map[string][]string{
		"rows":     {"columns"},
		"nodes":    {"columns"},
		"links":    {"source", "target", "value"},
		"tree":     {"levels", "value"},
		"pivot":    {"index", "split", "value"},
		"series":   {"index", "split", "value", "template"},
		"items":    {"name", "value"},
		"boxplot":  {"group", "value"},
		"values":   {"column"},
		"frames":   {"index", "split", "value", "cumulative"},
		"fraction": {"value", "max"},
	}
)

const customChartNoMapData = "@Human ships no map data (GeoJSON), so a map or a geo coordinate system draws nothing; " +
	"use a bar, treemap or heatmap over the region column instead"

type customChartError struct {
	Code    string `json:"code"`
	Path    string `json:"path"`
	Message string `json:"message"`
}

// customChartColumns lists the columns of the rows the reporter returns for a
// report: one per dimension (at least one), count, then every other metric's
// alias.
func customChartColumns(r *cmpTypes.ChartConfigReport) []string {
	if r == nil {
		return []string{"dimension_0", "count"}
	}

	dims := len(r.Dimensions)
	if dims == 0 {
		dims = 1
	}

	out := make([]string, 0, dims+1+len(r.Metrics))
	for i := 0; i < dims; i++ {
		out = append(out, fmt.Sprintf("dimension_%d", i))
	}
	out = append(out, "count")

	for _, m := range r.Metrics {
		field, _ := m["field"].(string)
		if field == "" || field == "count" {
			continue
		}
		out = append(out, customChartMetricAlias(m))
	}

	return out
}

// customChartMetricAlias is makeAlias from lib/js/src/compose/types/chart/util.ts.
func customChartMetricAlias(m map[string]any) string {
	if alias, _ := m["alias"].(string); alias != "" {
		return alias
	}

	field, _ := m["field"].(string)
	prefix, _ := m["aggregate"].(string)
	if prefix == "" {
		prefix, _ = m["modifier"].(string)
	}
	if prefix == "" {
		prefix = "none"
	}

	return strings.ToLower(prefix + "_" + field)
}

// validateCustomChart returns every problem with a custom chart's reports and
// option; nil when it draws.
func validateCustomChart(reports []*cmpTypes.ChartConfigReport, option any) []customChartError {
	v := &customChartValidator{}

	v.columns = make([][]string, len(reports))
	for i, r := range reports {
		v.columns[i] = customChartColumns(r)
		if r == nil {
			continue
		}
		for j, m := range r.Metrics {
			alias, _ := m["alias"].(string)
			if alias != "" && !customChartAliasPattern.MatchString(alias) {
				v.add("invalid_alias", fmt.Sprintf("reports.%d.metrics.%d.alias", i, j),
					"alias %q must be a plain identifier (letters, digits and underscores, not starting with a digit)", alias)
			}
		}
	}

	opt, ok := option.(map[string]any)
	if !ok {
		v.add("option_not_object", "", "config.custom.option must be a JSON object, the ECharts option")
		return v.errs
	}

	if size := customChartOptionSize(opt); size > customChartOptionLimit {
		v.add("option_too_large", "", "config.custom.option is %d bytes serialized; the limit is %d", size, customChartOptionLimit)
		return v.errs
	}

	if _, ok := opt["geo"]; ok {
		v.add("unsupported_map", "geo", customChartNoMapData)
	}

	v.userDatasets = 0
	switch ds := opt["dataset"].(type) {
	case map[string]any:
		v.userDatasets = 1
	case []any:
		v.userDatasets = len(ds)
	}

	switch ss := opt["series"].(type) {
	case map[string]any:
		if len(ss) == 0 {
			v.missingSeries()
		} else {
			v.series("series", ss)
		}
	case []any:
		if len(ss) == 0 {
			v.missingSeries()
		}
		for k, s := range ss {
			if sm, ok := s.(map[string]any); ok {
				v.series(fmt.Sprintf("series.%d", k), sm)
			}
		}
	default:
		v.missingSeries()
	}

	v.shapers("", opt)

	return v.errs
}

type customChartValidator struct {
	columns      [][]string
	userDatasets int
	errs         []customChartError
}

func (v *customChartValidator) add(code, path, format string, args ...any) {
	v.errs = append(v.errs, customChartError{Code: code, Path: path, Message: fmt.Sprintf(format, args...)})
}

func (v *customChartValidator) missingSeries() {
	v.add("missing_series", "series", "the option needs a series, an object or a non-empty array; it is what draws")
}

// series checks where a series reads its data from and the columns its encode
// names.
func (v *customChartValidator) series(path string, s map[string]any) {
	if t, _ := s["type"].(string); t == "map" {
		v.add("unsupported_map", path, customChartNoMapData)
	}
	if cs, _ := s["coordinateSystem"].(string); cs == "geo" {
		v.add("unsupported_map", path+".coordinateSystem", customChartNoMapData)
	}

	idx := 0
	if raw, ok := s["datasetIndex"]; ok {
		n, isInt := customChartInt(raw)
		if !isInt || n < 0 || n >= len(v.columns)+v.userDatasets {
			v.add("report_out_of_range", path+".datasetIndex",
				"datasetIndex %v names no dataset: datasets 0..%d are the chart's reports, then the option's own datasets (%d)",
				raw, len(v.columns)-1, v.userDatasets)
			return
		}
		idx = n
	}

	// A user dataset, a dataset by id or inline data carries columns this
	// check cannot see.
	if idx >= len(v.columns) {
		return
	}
	if _, ok := s["datasetId"]; ok {
		return
	}
	if _, ok := s["data"]; ok {
		return
	}

	enc, _ := s["encode"].(map[string]any)
	for _, key := range customChartKeys(enc) {
		switch val := enc[key].(type) {
		case string:
			v.column(idx, path+".encode."+key, val)
		case []any:
			for i, item := range val {
				if c, ok := item.(string); ok {
					v.column(idx, fmt.Sprintf("%s.encode.%s.%d", path, key, i), c)
				}
			}
		}
	}
}

// column reports a name that is not a column of report idx.
func (v *customChartValidator) column(idx int, path, name string) {
	if slices.Contains(v.columns[idx], name) {
		return
	}
	v.add("unknown_column", path, "%q is not a column of report %d; its columns are %s",
		name, idx, strings.Join(v.columns[idx], ", "))
}

// shapers walks the option for {"$report": i, "as": …} objects.
func (v *customChartValidator) shapers(path string, node any) {
	switch n := node.(type) {
	case map[string]any:
		if _, ok := n["$report"]; ok {
			v.shaper(path, n)
			return
		}
		for _, k := range customChartKeys(n) {
			v.shapers(customChartPath(path, k), n[k])
		}
	case []any:
		for i, item := range n {
			v.shapers(customChartPath(path, strconv.Itoa(i)), item)
		}
	}
}

func (v *customChartValidator) shaper(path string, s map[string]any) {
	idx, isInt := customChartInt(s["$report"])
	if !isInt || idx < 0 || idx >= len(v.columns) {
		v.add("report_out_of_range", customChartPath(path, "$report"),
			"$report %v is not a report index; the chart has %d report(s), numbered from 0", s["$report"], len(v.columns))
		return
	}

	as, _ := s["as"].(string)
	if !slices.Contains(customChartShapers, as) {
		v.add("unknown_shaper", customChartPath(path, "as"),
			"as %q is not one of %s", s["as"], strings.Join(customChartShapers, ", "))
		return
	}

	params := customChartShaperParams[as]
	for _, k := range customChartKeys(s) {
		if k == "$report" || k == "as" || slices.Contains(params, k) {
			continue
		}
		v.add("unknown_shaper_param", customChartPath(path, k),
			"%q is not a parameter of the %q shaper and would be ignored; it takes %s", k, as, strings.Join(params, ", "))
	}

	list := func(key string) {
		items, _ := s[key].([]any)
		if len(items) == 0 {
			v.add("shaper_param_missing", customChartPath(path, key), "a %q shaper needs a non-empty %q list of columns", as, key)
			return
		}
		for i, item := range items {
			c, _ := item.(string)
			v.column(idx, customChartPath(path, fmt.Sprintf("%s.%d", key, i)), c)
		}
	}

	single := func(key string) {
		c, _ := s[key].(string)
		if c == "" {
			v.add("shaper_param_missing", customChartPath(path, key), "a %q shaper needs %q, a column name", as, key)
			return
		}
		v.column(idx, customChartPath(path, key), c)
	}

	switch as {
	case "rows", "nodes":
		list("columns")
	case "links":
		single("source")
		single("target")
		single("value")
	case "tree":
		list("levels")
		single("value")
	case "pivot":
		single("index")
		single("split")
		single("value")
	case "series":
		single("index")
		single("split")
		single("value")
		if t, ok := s["template"]; ok {
			if _, isObject := t.(map[string]any); !isObject {
				v.add("invalid_shaper_param", customChartPath(path, "template"),
					"a %q shaper's template must be an object, the series every split value gets", as)
			}
		}
	case "items":
		if _, isList := s["value"].([]any); isList {
			single("name")
			list("value")
		} else {
			single("name")
			single("value")
		}
	case "boxplot":
		single("group")
		single("value")
	case "values":
		single("column")
	case "frames":
		single("index")
		single("split")
		single("value")
		if c, ok := s["cumulative"]; ok {
			if _, isBool := c.(bool); !isBool {
				v.add("invalid_shaper_param", customChartPath(path, "cumulative"),
					"a %q shaper's cumulative must be true or false", as)
			}
		}
	case "fraction":
		single("value")
		switch m := s["max"].(type) {
		case float64, int, int64, json.Number:
			if n, _ := customChartFloat(m); !(n > 0) {
				v.add("invalid_shaper_param", customChartPath(path, "max"),
					"a %q shaper's max must be a number above zero, or a column name", as)
			}
		default:
			if c, _ := s["max"].(string); c != "" {
				v.column(idx, customChartPath(path, "max"), c)
			} else {
				v.add("shaper_param_missing", customChartPath(path, "max"),
					"a %q shaper needs \"max\", a number above zero or a column name", as)
			}
		}
	}
}

// customChartFloat reads a JSON number, decoded either way.
func customChartFloat(raw any) (float64, bool) {
	switch n := raw.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	}
	return 0, false
}

func customChartPath(prefix, key string) string {
	if prefix == "" {
		return key
	}
	return prefix + "." + key
}

// customChartInt reads an integral JSON number, decoded either way.
func customChartInt(raw any) (int, bool) {
	switch n := raw.(type) {
	case int:
		return n, true
	case int64:
		return int(n), true
	case float64:
		if n == math.Trunc(n) && !math.IsInf(n, 0) {
			return int(n), true
		}
	case json.Number:
		if i, err := n.Int64(); err == nil {
			return int(i), true
		}
	}
	return 0, false
}

// customChartOptionSize is the option's serialized length, without the HTML
// escaping JSON.stringify does not do either.
func customChartOptionSize(opt map[string]any) int {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(opt); err != nil {
		return 0
	}
	return len(bytes.TrimRight(buf.Bytes(), "\n"))
}

func customChartKeys(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// formatCustomChartErrors joins every error into one tool error.
func formatCustomChartErrors(errs []customChartError) error {
	lines := make([]string, len(errs))
	for i, e := range errs {
		path := e.Path
		if path == "" {
			path = "option"
		}
		lines[i] = path + ": " + e.Message
	}
	return fmt.Errorf("config.custom is not a chart that draws:\n- %s", strings.Join(lines, "\n- "))
}
