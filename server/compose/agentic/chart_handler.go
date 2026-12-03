package agentic

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/crusttech/human/server/system/agentic/iconargs"
	"github.com/crusttech/human/server/system/agentic/labelargs"
	"slices"
	"strconv"
	"strings"

	cmpService "github.com/crusttech/human/server/compose/service"
	cmpTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/mark3labs/mcp-go/mcp"
)

type chartHandler struct {
	reg toolRegistrar
}

// Declarations for these handlers are in chart_tools.go, in the same order.
func ChartHandler(reg toolRegistrar) *chartHandler {
	h := &chartHandler{reg: reg}
	h.register()
	return h
}

func (h *chartHandler) resolveNs(ctx context.Context, args map[string]any) (uint64, error) {
	ns, err := lookupNamespaceArg(ctx, args)
	if err != nil {
		return 0, err
	}

	return ns.ID, nil
}

func (h *chartHandler) lookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	nsID, err := h.resolveNs(ctx, args)
	if err != nil {
		return nil, err
	}

	// Single-item mode returns the raw service type, config included — that is
	// what the caller is after once they have picked a chart.
	if ref := toolkit.Str(args, "chart"); ref != "" {
		c, err := findChartByAny(ctx, nsID, ref)
		if err != nil {
			return nil, err
		}
		return chartLookupResult(ctx, c)
	}

	f := cmpTypes.ChartFilter{NamespaceID: nsID}
	if f.Labels, err = labelargs.Filter(args); err != nil {
		return nil, err
	}

	page := toolkit.Page(args)
	if f.Paging, err = filter.NewPaging(page.Limit, page.Cursor); err != nil {
		return nil, fmt.Errorf("invalid pageCursor: %w", err)
	}

	set, out, err := cmpService.DefaultChart.Search(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("chart list", err)
	}

	// List mode is a slim projection: a chart's config is incidental when the
	// caller is picking one out of a list, and a namespace's worth of configs
	// would swamp the result ceiling.
	items := make([]chartItem, len(set))
	for i, c := range set {
		items[i] = chartItem{src: c, ID: c.ID, Name: c.Name, Handle: c.Handle, Labels: labelargs.Keys(c.Labels)}
	}

	return toolkit.JSONResult(map[string]any{
		"charts": items,
		// The cursor marshals itself to the base64 form parseCursor accepts;
		// its String() is a debug rendering and does not round-trip.
		"nextPageCursor": out.NextPage,
	})
}

func (h *chartHandler) create(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	nsID, err := h.resolveNs(ctx, args)
	if err != nil {
		return nil, err
	}

	name, err := toolkit.ReqStr(args, "name")
	if err != nil {
		return nil, err
	}

	cfg, err := parseChartConfig(args["config"])
	if err != nil {
		return nil, err
	}

	if err = checkChartModules(ctx, nsID, cfg.Reports); err != nil {
		return nil, err
	}
	if err = checkChartColorSchemeIn(ctx, nsID, cfg.ColorScheme); err != nil {
		return nil, err
	}

	c := &cmpTypes.Chart{
		NamespaceID: nsID,
		Name:        name,
		Handle:      toolkit.Str(args, "handle"),
		Config:      cfg,
	}
	if d := toolkit.Str(args, "description"); d != "" {
		c.Meta = &cmpTypes.ChartMeta{Description: d}
	}
	if err = applyChartTile(c, args); err != nil {
		return nil, err
	}
	if c.Labels, err = applyLabels(ctx, args, nsID, c); err != nil {
		return nil, err
	}

	c, err = cmpService.DefaultChart.Create(ctx, c)
	if err != nil {
		return nil, toolkit.Errf("chart creation", err)
	}

	return chartResult(ctx, c)
}

func (h *chartHandler) update(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	nsID, err := h.resolveNs(ctx, args)
	if err != nil {
		return nil, err
	}

	ref, err := toolkit.ReqStr(args, "chart")
	if err != nil {
		return nil, err
	}

	c, err := findChartByAny(ctx, nsID, ref)
	if err != nil {
		return nil, err
	}

	// Absent leaves the field unchanged; present-and-empty clears it.
	if raw, ok := args["name"]; ok && raw != nil {
		v, ok := raw.(string)
		if !ok {
			return nil, fmt.Errorf("name must be a string")
		}
		c.Name = v
	}

	if raw, ok := args["handle"]; ok && raw != nil {
		v, ok := raw.(string)
		if !ok {
			return nil, fmt.Errorf("handle must be a string")
		}
		c.Handle = v
	}

	if raw, ok := args["description"]; ok && raw != nil {
		v, ok := raw.(string)
		if !ok {
			return nil, fmt.Errorf("description must be a string")
		}
		meta := cmpTypes.ChartMeta{}
		if c.Meta != nil {
			meta = *c.Meta
		}
		meta.Description = v
		c.Meta = &meta
	}
	if err = applyChartTile(c, args); err != nil {
		return nil, err
	}

	// Config deliberately replaces wholesale rather than merging: a report set
	// is a collection, and a partial merge would leave the caller unable to
	// remove a report or a metric.
	if raw, ok := args["config"]; ok && raw != nil {
		cfg, err := parseChartConfig(raw)
		if err != nil {
			return nil, err
		}
		if err = checkChartModules(ctx, c.NamespaceID, cfg.Reports); err != nil {
			return nil, err
		}
		if err = checkChartColorSchemeIn(ctx, c.NamespaceID, cfg.ColorScheme); err != nil {
			return nil, err
		}
		c.Config = cfg
	}
	if c.Labels, err = applyLabels(ctx, args, c.NamespaceID, c); err != nil {
		return nil, err
	}

	if c.UpdatedAt, err = toolkit.OptTime(args, toolkit.UpdatedAtArg); err != nil {
		return nil, err
	}

	c, err = cmpService.DefaultChart.Update(ctx, c)
	if err != nil {
		return nil, toolkit.Errf("chart update", err)
	}

	return chartResult(ctx, c)
}

func (h *chartHandler) del(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	nsID, err := h.resolveNs(ctx, args)
	if err != nil {
		return nil, err
	}

	ref, err := toolkit.ReqStr(args, "chart")
	if err != nil {
		return nil, err
	}

	c, err := findChartByAny(ctx, nsID, ref)
	if err != nil {
		return nil, err
	}

	if err = cmpService.DefaultChart.DeleteByID(ctx, nsID, c.ID); err != nil {
		return nil, toolkit.Errf("chart delete", err)
	}

	return toolkit.Done("chart %d deleted", c.ID), nil
}

func (h *chartHandler) undelete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	nsID, err := h.resolveNs(ctx, args)
	if err != nil {
		return nil, err
	}

	// An ID rather than the name-or-handle ref the other chart tools take:
	// findChartByAny goes through lookup and search, and both refuse a chart with
	// a deleted marker, so there is nothing left to resolve a name against.
	chartID, err := toolkit.ReqID(args, "chart")
	if err != nil {
		return nil, err
	}

	if err = cmpService.DefaultChart.UndeleteByID(ctx, nsID, chartID); err != nil {
		return nil, toolkit.Errf("chart undelete", err)
	}

	return toolkit.Done("chart %d restored", chartID), nil
}

// chartResult is the chart with its webapp link and, for a custom chart, the
// columns each report's rows carry — what the option's encode and shapers bind
// to — and a sample of those rows as the chart sees them.
func chartResult(ctx context.Context, c *cmpTypes.Chart) (*mcp.CallToolResult, error) {
	extra := map[string]any{}
	for k, v := range chartLinks(ctx, c) {
		if v != "" {
			extra[k] = v
		}
	}

	if c != nil && c.Config.Custom != nil {
		columns := make([][]string, len(c.Config.Reports))
		for i, r := range c.Config.Reports {
			columns[i] = customChartColumns(r)
		}
		extra["columns"] = columns
		extra["sample"] = chartSamples(ctx, c)
	}

	return toolkit.JSONResultWithAny(c, extra)
}

// findChartByAny resolves a chart reference (numeric ID, handle, or name)
// within a namespace.
func findChartByAny(ctx context.Context, namespaceID uint64, ref string) (*cmpTypes.Chart, error) {
	if ref == "" {
		return nil, toolkit.Requiredf("chart reference is required")
	}

	if id, err := strconv.ParseUint(ref, 10, 64); err == nil {
		return cmpService.DefaultChart.FindByID(ctx, namespaceID, id)
	}

	if c, err := cmpService.DefaultChart.FindByHandle(ctx, namespaceID, ref); err == nil {
		return c, nil
	}

	// Name is not a filterable column, so the fallback is a scan.
	set, _, err := cmpService.DefaultChart.Search(ctx, cmpTypes.ChartFilter{NamespaceID: namespaceID})
	if err != nil {
		return nil, toolkit.Errf("chart lookup", err)
	}

	for _, c := range set {
		if strings.EqualFold(c.Name, ref) || strings.EqualFold(c.Handle, ref) {
			return c, nil
		}
	}

	return nil, toolkit.NotFoundf("chart %q not found", ref)
}

// parseChartConfig unmarshals a JSON string or object into ChartConfig, because
// models produce both.
func parseChartConfig(raw any) (cmpTypes.ChartConfig, error) {
	var data []byte

	switch v := raw.(type) {
	case nil:
		return cmpTypes.ChartConfig{}, toolkit.Requiredf("config is required")
	case string:
		data = []byte(v)
	default:
		var err error
		if data, err = json.Marshal(v); err != nil {
			return cmpTypes.ChartConfig{}, fmt.Errorf("cannot encode config: %w", err)
		}
	}

	// custom is read raw beside the typed config, so an option that is not an
	// object is reported by the custom checks rather than as a decode error.
	var aux struct {
		cmpTypes.ChartConfig
		Custom json.RawMessage `json:"custom"`
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		// moduleID decodes as a quoted uint64, so a module handle fails here
		// rather than in the checks below, and does it in encoding/json's words.
		if strings.Contains(err.Error(), "invalid use of ,string struct tag") {
			return cmpTypes.ChartConfig{}, fmt.Errorf(
				"config: moduleID must be the numeric module ID as a string, from compose_module_lookup, not a module handle (%w)", err,
			)
		}
		return cmpTypes.ChartConfig{}, fmt.Errorf("config must be a JSON object: %w", err)
	}
	cfg := aux.ChartConfig

	custom, option, err := parseChartCustom(aux.Custom)
	if err != nil {
		return cmpTypes.ChartConfig{}, err
	}

	if len(cfg.Reports) == 0 {
		return cmpTypes.ChartConfig{}, fmt.Errorf("config must contain at least one report")
	}

	if err := validateChartColorScheme(cfg.ColorScheme); err != nil {
		return cmpTypes.ChartConfig{}, err
	}

	if err := checkChartReportsOf(cfg.Reports, custom); err != nil {
		return cmpTypes.ChartConfig{}, err
	}

	if custom {
		if errs := validateCustomChart(cfg.Reports, option); len(errs) > 0 {
			return cmpTypes.ChartConfig{}, formatCustomChartErrors(errs)
		}
		cfg.Custom = &cmpTypes.ChartConfigCustom{Option: option.(map[string]any)}
	}

	return cfg, nil
}

// parseChartCustom reads config.custom: whether the chart is custom, and its
// option decoded as plain JSON (left to validateCustomChart to judge).
func parseChartCustom(raw json.RawMessage) (custom bool, option any, err error) {
	if len(raw) == 0 || string(raw) == "null" {
		return false, nil, nil
	}

	var c map[string]json.RawMessage
	if err = json.Unmarshal(raw, &c); err != nil {
		return false, nil, fmt.Errorf(`config.custom must be an object holding the ECharts option, {"option":{…}}: %w`, err)
	}

	if opt, ok := c["option"]; ok {
		if err = json.Unmarshal(opt, &option); err != nil {
			return false, nil, fmt.Errorf("config.custom.option: %w", err)
		}
	}

	return true, option, nil
}

// What the webapp's chart renderer accepts, mirrored from
// lib/js/src/compose/types/chart/util.ts (aggregateFunctions, dimensionFunctions
// and the ChartType enum). The renderer validates a chart only when it draws it,
// so a config it rejects is stored happily and fails in front of a person
// instead — which is why these are checked here.
var (
	// STD is deliberately absent: it was dropped from the webapp's aggregate
	// options, and only the MySQL store backend ever implemented it — the
	// postgres and sqlite QL handlers list it as unsupported.
	chartAggregates = []string{"SUM", "MAX", "MIN", "AVG"}
	chartTypes      = []string{"pie", "bar", "line", "doughnut", "funnel", "gauge", "radar", "scatter"}

	// The first one groups by the field's own values; the rest bucket a date
	// field. Its odd spelling is the literal value the renderer looks for.
	chartNoGrouping = "(no grouping / buckets)"
	chartModifiers  = []string{chartNoGrouping, "DATE", "WEEK", "MONTH", "QUARTER", "YEAR"}
)

// checkChartReports rejects the report configs that render as an error message
// where the chart should be, and fills in the one default that is unambiguous.
//
// Every rule here is the renderer's own (BaseChart.isValid / mtrCheck / dimCheck
// in lib/js). The names in the errors are the ones a person sees on the page —
// "Metrics aggregate not defined" is what a metric without an aggregate looks
// like once it is too late.
func checkChartReports(reports []*cmpTypes.ChartConfigReport) error {
	return checkChartReportsOf(reports, false)
}

// checkChartReportsOf is checkChartReports for a typed or a custom chart. A
// custom chart's option does the drawing, so its metrics carry no type and no
// gauge rules apply.
func checkChartReportsOf(reports []*cmpTypes.ChartConfigReport, custom bool) error {
	for i, r := range reports {
		if r == nil {
			return fmt.Errorf("report %d is empty", i+1)
		}

		// The renderer needs a module to query and only ever looks at the ID; a
		// handle here reads as "module not found" and the chart draws nothing.
		if r.ModuleID == 0 {
			return toolkit.Requiredf(
				"report %d: moduleID is required — pass the numeric ID from compose_module_lookup as a string, not a module handle",
				i+1,
			)
		}

		if len(r.Metrics) == 0 {
			return toolkit.Requiredf("report %d: at least one metric is required — what the chart plots", i+1)
		}

		gauge := false
		for j, m := range r.Metrics {
			if custom {
				if err := checkChartMetricField(i+1, j+1, m); err != nil {
					return err
				}
				continue
			}
			isGauge, err := checkChartMetric(i+1, j+1, m)
			if err != nil {
				return err
			}
			gauge = gauge || isGauge
		}

		for j, d := range r.Dimensions {
			if err := checkChartDimension(i+1, j+1, d, gauge); err != nil {
				return err
			}
		}
	}

	return nil
}

// checkChartModules confirms each report's module is really there, in this
// namespace.
//
// checkChartReports can only see that a moduleID is non-zero; it has no way to
// ask whether one exists. A chart pointed at a module that was never created,
// was deleted, or belongs to another namespace stores clean and draws "module
// does not exist" where the plot belongs — and only for whoever opens the page.
func checkChartModules(ctx context.Context, namespaceID uint64, reports []*cmpTypes.ChartConfigReport) error {
	for i, r := range reports {
		if r == nil || r.ModuleID == 0 {
			// checkChartReports has already spoken for these.
			continue
		}

		mod, err := cmpService.DefaultModule.FindByID(ctx, namespaceID, r.ModuleID)
		if err != nil {
			return fmt.Errorf(
				"report %d: moduleID %d does not exist — the chart would store cleanly and draw %q where the plot belongs: %w",
				i+1, r.ModuleID, "module does not exist", err,
			)
		}

		// FindByID answers with the module of that ID whatever namespace it is
		// in, so the namespace has to be compared here. The report endpoint the
		// chart draws from does scope, and refuses a foreign module with the
		// same "module does not exist".
		if mod.NamespaceID != namespaceID {
			return fmt.Errorf(
				"report %d: moduleID %d belongs to namespace %d, not %d — a chart can only report on a module in its own namespace, and draws %q otherwise",
				i+1, r.ModuleID, mod.NamespaceID, namespaceID, "module does not exist",
			)
		}

		if err = checkFilterValues(mod, fmt.Sprintf("report %d", i+1), r.Filter); err != nil {
			return err
		}

		if err = checkChartFields(mod, i+1, r); err != nil {
			return err
		}
	}

	return nil
}

// chartSystemFields are the record attributes a dimension may group by besides
// the module's own fields, with their kinds — the webapp's systemFields
// (lib/js/src/compose/types/module.ts).
var chartSystemFields = map[string]string{
	"recordID":  "String",
	"ownedBy":   "User",
	"createdBy": "User",
	"createdAt": "DateTime",
	"updatedBy": "User",
	"updatedAt": "DateTime",
	"revision":  "Number",
	"deletedBy": "User",
	"deletedAt": "DateTime",
}

// checkChartFields holds a report's dimensions and metrics to the module they
// read, the way the chart builder's pickers do: a dimension names a module or
// system field and buckets by date only on a DateTime, and a measured metric
// names a Number field. A name the module lacks stores cleanly and draws an
// empty frame; a sum over text draws zeros.
func checkChartFields(mod *cmpTypes.Module, report int, r *cmpTypes.ChartConfigReport) error {
	kindOf := func(name string) (string, bool) {
		if f := mod.Fields.FindByName(name); f != nil {
			return f.Kind, true
		}
		k, ok := chartSystemFields[name]
		return k, ok
	}

	names := func(keep func(kind string) bool) string {
		var out []string
		for _, f := range mod.Fields {
			if keep(f.Kind) {
				out = append(out, f.Name)
			}
		}
		if len(out) == 0 {
			return "none"
		}
		return strings.Join(out, ", ")
	}

	for j, d := range r.Dimensions {
		where := fmt.Sprintf("report %d, dimension %d", report, j+1)
		field, _ := d["field"].(string)
		kind, ok := kindOf(field)
		if !ok {
			return fmt.Errorf(
				"%s: module %q has no field %q — its fields are %s",
				where, mod.Handle, field, names(func(string) bool { return true }),
			)
		}

		if modifier, _ := d["modifier"].(string); modifier != "" && modifier != chartNoGrouping && kind != "DateTime" {
			return fmt.Errorf(
				"%s: modifier %q buckets a date, and %q is a %s field — use %q, or a DateTime field (%s, or createdAt / updatedAt)",
				where, modifier, field, kind, chartNoGrouping, names(func(k string) bool { return k == "DateTime" }),
			)
		}
	}

	for j, m := range r.Metrics {
		field, _ := m["field"].(string)
		if strings.EqualFold(field, "count") {
			continue
		}

		where := fmt.Sprintf("report %d, metric %d", report, j+1)
		f := mod.Fields.FindByName(field)
		if f == nil {
			return fmt.Errorf(
				`%s: module %q has no field %q — a metric is "count" or one of its Number fields: %s`,
				where, mod.Handle, field, names(func(k string) bool { return k == "Number" }),
			)
		}
		if f.Kind != "Number" {
			return fmt.Errorf(
				`%s: %q is a %s field, and an aggregate needs a Number field — one of %s, or "count" to count records`,
				where, field, f.Kind, names(func(k string) bool { return k == "Number" }),
			)
		}
	}

	return nil
}

// checkChartMetric validates one metric in place and reports whether it is a
// gauge, which changes what its dimensions must carry.
func checkChartMetric(report, idx int, m map[string]any) (bool, error) {
	if err := checkChartMetricField(report, idx, m); err != nil {
		return false, err
	}

	where := fmt.Sprintf("report %d, metric %d", report, idx)

	kind, _ := m["type"].(string)
	if kind == "" {
		return false, fmt.Errorf(
			`%s: "type" is required — one of %s. It is also what picks the chart's shape, so a funnel or gauge is made by naming it here`,
			where, strings.Join(chartTypes, ", "),
		)
	}

	normalized := strings.ToLower(strings.TrimSpace(kind))
	if !slices.Contains(chartTypes, normalized) {
		return false, fmt.Errorf(`%s: type %q is not one of %s`, where, kind, strings.Join(chartTypes, ", "))
	}
	m["type"] = normalized

	return normalized == "gauge", nil
}

// checkChartMetricField validates a metric's field and aggregate in place.
func checkChartMetricField(report, idx int, m map[string]any) error {
	where := fmt.Sprintf("report %d, metric %d", report, idx)

	field, _ := m["field"].(string)
	if field == "" {
		return fmt.Errorf(
			`%s: "field" is required — "count" to count records, or the name of a numeric module field to aggregate`,
			where,
		)
	}

	// "count" is the one field the renderer computes itself; everything else is
	// a column it has to reduce, and it has no default for how.
	if !strings.EqualFold(field, "count") {
		aggregate, _ := m["aggregate"].(string)
		if aggregate == "" {
			return fmt.Errorf(
				`%s (field %q): "aggregate" is required for any field other than "count" — one of %s. `+
					`Without it the chart renders as "Metrics aggregate not defined"`,
				where, field, strings.Join(chartAggregates, ", "),
			)
		}

		normalized := strings.ToUpper(strings.TrimSpace(aggregate))
		if !slices.Contains(chartAggregates, normalized) {
			return fmt.Errorf(
				`%s (field %q): aggregate %q is not one of %s`,
				where, field, aggregate, strings.Join(chartAggregates, ", "),
			)
		}
		m["aggregate"] = normalized
	}

	return nil
}

// checkChartDimension validates one dimension in place. A dimension is what the
// metric is grouped by, so it needs a field and a way to group it.
func checkChartDimension(report, idx int, d map[string]any, gauge bool) error {
	where := fmt.Sprintf("report %d, dimension %d", report, idx)

	field, _ := d["field"].(string)
	if field == "" {
		return fmt.Errorf(
			`%s: "field" is required — the module field whose values the metric is grouped by (a Select field groups well; a date field pairs with a modifier)`,
			where,
		)
	}

	// An absent modifier means the plainest grouping there is, by the field's own
	// values, so it is filled in rather than refused. A wrong one is refused: the
	// renderer would silently fall back to this same default and quietly draw a
	// chart nobody asked for.
	modifier, _ := d["modifier"].(string)
	if modifier == "" {
		d["modifier"] = chartNoGrouping
	} else if !slices.Contains(chartModifiers, modifier) {
		if normalized := strings.ToUpper(strings.TrimSpace(modifier)); slices.Contains(chartModifiers, normalized) {
			d["modifier"] = normalized
		} else {
			return fmt.Errorf(
				`%s: modifier %q is not one of %s`,
				where, modifier, strings.Join(quoted(chartModifiers), ", "),
			)
		}
	}

	// A gauge draws its bands from the dimension, and renders as "Dimensions
	// steps not defined" without them.
	if gauge {
		meta, _ := d["meta"].(map[string]any)
		steps, _ := meta["steps"].([]any)
		if len(steps) == 0 {
			return fmt.Errorf(
				`%s: a gauge metric needs this dimension's meta.steps — e.g. "meta":{"steps":[{"value":0},{"value":50},{"value":100}]}`,
				where,
			)
		}
	}

	return nil
}

// quoted wraps values for an error message, since one chart modifier contains
// spaces and slashes and is unreadable bare.
func quoted(vv []string) []string {
	out := make([]string, len(vv))
	for i, v := range vv {
		out[i] = strconv.Quote(v)
	}
	return out
}

// applyChartTile sets the chart's tile from a tool's `icon` and `color`
// arguments; one not given is left as it is, and a chart given neither keeps
// the meta it has.
func applyChartTile(c *cmpTypes.Chart, args map[string]any) error {
	meta := cmpTypes.ChartMeta{}
	if c.Meta != nil {
		meta = *c.Meta
	}
	if err := iconargs.Apply(args, &meta.Icon, &meta.Color); err != nil {
		return err
	}
	if c.Meta != nil || meta.Icon != "" || meta.Color != "" {
		c.Meta = &meta
	}
	return nil
}

// chartItem is a chart in list mode.
type chartItem struct {
	src    toolkit.Resource
	ID     uint64   `json:"chartID,string"`
	Name   string   `json:"name"`
	Handle string   `json:"handle"`
	Labels []string `json:"labels,omitempty"`
}

func (i chartItem) ItemSource() toolkit.Resource { return i.src }
