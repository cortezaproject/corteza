package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/system/agentic/iconargs"
	"github.com/crusttech/human/server/system/agentic/labelargs"
	"github.com/mark3labs/mcp-go/mcp"
)

// Declarations only. Implementations are in chart_handler.go, in this order.

// canonical config contract validated against the unify webapp renderer
// (client/web/unify/src/sections/compose/components/Chart/, lib/js chart types)
const chartConfigDoc = `JSON chart configuration. Canonical shape, counting records grouped by a Select field:
{"colorScheme":"tableau.Tableau10","reports":[{"moduleID":"<id from compose_module_lookup>","filter":"","dimensions":[{"field":"<grouping field>","modifier":"(no grouping / buckets)","conditions":{}}],"metrics":[{"field":"count","type":"doughnut"}]}]}

A metric needs "field" and "type", and needs "aggregate" as well whenever "field" is anything other than "count":
- "field":"count" counts records and takes no aggregate.
- any other field is a numeric module field being reduced, so it MUST carry "aggregate": one of SUM, MAX, MIN, AVG. Summing an amount is {"field":"amount","aggregate":"SUM","type":"bar"}. Leaving it out is the single most common way to end up with a chart that renders "Metrics aggregate not defined" instead of data.
- "type": pie, doughnut, bar, line, funnel, gauge, radar or scatter. This is also what shapes the chart, so a funnel is made by naming it here. A gauge additionally needs bands on its dimension: "meta":{"steps":[{"value":0},{"value":50},{"value":100}]}.

A dimension is what the metric is grouped by. "field" is a module field — a Select field groups well — and "modifier" is one of "(no grouping / buckets)" (the field's own values, and the default when omitted), DATE, WEEK, MONTH, QUARTER or YEAR, the last five for bucketing a date field.

moduleID is the numeric ID from compose_module_lookup; a handle here leaves the chart with nothing to query.

"colorScheme" is optional and takes a "<family>.<Name>" key from the webapp's tables — brewer, office or tableau, e.g. "tableau.Tableau10". Omit it for the default palette. The number in a name is its swatch count and is part of the name, so guessing it is the usual way to get this wrong: "tableau.ClassicOrangeBlue13" exists, "tableau.ClassicOrangeBlue7" does not. An unknown name is refused here, with the near matches, because the webapp resolves it to no palette at all and the chart then draws its legend with no visible series.

Custom chart — for a shape the types above cannot draw (heatmap, sankey, treemap, sunburst, stacked or mixed series, two dimensions): add "custom":{"option":{…}}, a raw ECharts option as plain JSON. Metric "type" is then not needed, and a report may have any number of dimensions. Report i's rows become dataset i, with columns dimension_0..dimension_{n-1} (dimension_0 even with no dimensions), count, then each other metric's alias (alias, else lower(<aggregate>_<field>), e.g. sum_amount). A series reads report 0 unless it sets "datasetIndex", and binds columns with "encode": {"type":"bar","encode":{"x":"dimension_0","y":"sum_amount"}}. For a series that wants data rather than a dataset, put a shaper object where the data goes: {"$report":0,"as":"rows"|"nodes"|"links"|"tree"|"items"|"boxplot"|"values"|"frames"|"fraction", …} — the chart_building skill has each one. Series split by a second dimension (stacked or grouped): put {"$report":0,"as":"series","index":"dimension_0","split":"dimension_1","value":"sum_days","template":{"type":"bar","stack":"total"}} where the series go — one series per split value, named by its label, each zero-filled over every index value so stacks line up; never write a series per value by hand, since the webapp names split values by their labels, not the values the rows hold. Formatters are ECharts string templates; there is no JavaScript. Over report rows name a column with {@column}, e.g. "{b}: {@sum_amount}": {c} prints the whole row ("[object Object]") and suits only data a shaper supplied.
Rows hold what the chart shows, not stored values: a Select dimension holds its option text, a Bool its trueLabel/falseLabel (else "Yes"/"No"), a Record the record's label; a missing value reads "(empty)". User and other dimensions stay raw. Date buckets read DATE "2026-01-07", WEEK the week number, MONTH "2026-01-01" (first of the month), QUARTER 1 to 4, YEAR "2026-01-01"; WEEK and QUARTER carry no year. A dataset filter transform compares against these values.
Maps cannot draw: @Human ships no map data (GeoJSON), so "geo", a "map" series and coordinateSystem "geo" are refused, as is a key a shaper does not take. A column the report does not have is refused with the columns it does have. A created or updated custom chart returns "columns" and "sample": each report's first 5 rows exactly as the chart sees them, with "total" rows; a looked-up one returns "columns" and the same rows as "figures" — read them before writing a filter or encode against real values.`

// Callers ask for a report or a dashboard; @Human calls the thing a chart.
var chartKeywords = hmcp.WithKeywords("report", "dashboard", "graph", "analytics", "visualisation")

func (h *chartHandler) register() {
	defer h.registerColorSchemes()
	registerChartUIResource(h.reg)

	h.reg.RegisterTool(
		mcp.NewTool("compose_chart_lookup",
			mcp.WithDescription(
				"List charts in a namespace, or look one up by name, handle, or ID. Provide 'chart' to fetch "+
					"a single chart in full, including its config and its \"figures\": each report's rows as "+
					"the chart shows them (up to 50, with \"total\"), read as the caller may read them. The "+
					"person sees the chart drawn in the chat from these figures; omit 'chart' to list every chart in the "+
					"namespace. A listing is trimmed to chartID, name, handle and labels — it never carries the "+
					"config, so fetch the chart itself before changing its configuration. "+
					"Chart blocks on pages reference charts by chartID.",
			),
			mcp.WithString("namespace", mcp.Required(), mcp.Description("Namespace name, handle, slug, or ID (as string to prevent precision loss)")),
			mcp.WithString("chart", mcp.Description("Chart name, handle, or ID (as string to prevent precision loss). Omit to list all charts in the namespace.")),
			mcp.WithString(labelargs.Arg, mcp.Description(labelargs.FilterDoc)),
			mcp.WithString("limit", mcp.Description("Maximum charts to return when listing, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			// Reading a definition is what a data agent does before it can read the
			// data: a "usage" grant that cannot see a module has no way to name one
			// or to interpret the values it gets back. Writing one stays configuring.
			hmcp.InGroup(hmcp.GroupConfiguring, hmcp.GroupUsage),
			chartKeywords,
			hmcp.WithRisk(hmcp.RiskRead),
			hmcp.WithUI(uiChart),
		),
		"Lookup chart",
		h.lookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("compose_chart_create",
			mcp.WithDescription(
				"Create a chart in a namespace. The config names the module it reports on and the fields it "+
					"groups and measures by, so call compose_module_lookup first for their names and kinds: a "+
					"field the module lacks, a date bucket on a field that is not a DateTime, and an aggregate "+
					"over a field that is not a Number are refused. After creating, "+
					"place it on a page with a Chart block: {\"kind\":\"Chart\",\"options\":{\"chartID\":\"<created ID>\"}} "+
					"via compose_page_create or compose_page_update.",
			),
			mcp.WithString("namespace", mcp.Required(), mcp.Description("Namespace name, handle, slug, or ID (as string to prevent precision loss)")),
			mcp.WithString("name", mcp.Required(), mcp.Description("Chart name")),
			mcp.WithString("handle", mcp.Description("URL-friendly identifier. Use snake_case (lowercase letters, digits, underscores); a hyphen is the subtraction operator wherever an identifier is parsed.")),
			mcp.WithString("config", mcp.Required(), mcp.Description(chartConfigDoc)),
			mcp.WithString("description", mcp.Description("A note stored with the chart as meta.description: what it shows and any caveat a reader should know, e.g. \"Open deals only; amounts in EUR\". Markdown, shown formatted.")),
			mcp.WithString("icon", mcp.Description(iconargs.IconDoc)),
			mcp.WithString("color", mcp.Description(iconargs.ColorDoc)),
			mcp.WithString(labelargs.Arg, mcp.Description(labelargs.Doc)),
			hmcp.InGroup(hmcp.GroupConfiguring),
			chartKeywords,
			hmcp.WithRisk(hmcp.RiskWrite),
			hmcp.NeedsFullDocs(),
		),
		"Create chart",
		h.create,
	)

	h.reg.RegisterTool(
		mcp.NewTool("compose_chart_update",
			mcp.WithDescription(
				"Update an existing chart. A field you omit is left unchanged; passing an empty string for "+
					"'name' or 'handle' clears it. 'config' replaces the whole configuration rather than "+
					"merging into it, so send the complete config, not only the part you are changing — "+
					"call compose_chart_lookup with 'chart' first if you need the current one.",
			),
			mcp.WithString("namespace", mcp.Required(), mcp.Description("Namespace name, handle, slug, or ID (as string to prevent precision loss)")),
			mcp.WithString("chart", mcp.Required(), mcp.Description("Chart name, handle, or ID (as string to prevent precision loss)")),
			mcp.WithString("name", mcp.Description("New name")),
			mcp.WithString("handle", mcp.Description("New handle")),
			mcp.WithString("description", mcp.Description("New note, stored with the chart as meta.description: what it shows and any caveat a reader should know. Markdown, shown formatted. An empty string clears it.")),
			mcp.WithString("config", mcp.Description(chartConfigDoc)),
			mcp.WithString("icon", mcp.Description(iconargs.IconDoc)),
			mcp.WithString("color", mcp.Description(iconargs.ColorDoc)),
			mcp.WithString(labelargs.Arg, mcp.Description(labelargs.Doc)),
			hmcp.InGroup(hmcp.GroupConfiguring),
			chartKeywords,
			hmcp.WithRisk(hmcp.RiskWrite),
			toolkit.WithUpdatedAt(),
		),
		"Update chart",
		h.update,
	)

	h.reg.RegisterTool(
		mcp.NewTool("compose_chart_delete",
			mcp.WithDescription("Delete a chart by name, handle, or ID. Remove Chart blocks referencing it from pages first — they render empty otherwise. The delete is soft and compose_chart_undelete reverses it, but note the chart ID first: a deleted chart can no longer be found by name or handle."),
			mcp.WithString("namespace", mcp.Required(), mcp.Description("Namespace name, handle, slug, or ID (as string to prevent precision loss)")),
			mcp.WithString("chart", mcp.Required(), mcp.Description("Chart name, handle, or ID (as string to prevent precision loss)")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			chartKeywords,
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Delete chart",
		h.del,
	)

	h.reg.RegisterTool(
		mcp.NewTool("compose_chart_undelete",
			mcp.WithDescription(
				"Restore a soft-deleted chart, reversing compose_chart_delete. A delete only marks the chart — "+
					"its name, handle and full report configuration were retained — so it comes back unchanged "+
					"and Chart blocks that reference its chartID render again, without the page needing an edit. "+
					"'chart' must be the numeric ID: deleted charts are excluded from every lookup path, so "+
					"compose_chart_lookup can no longer resolve one by name or handle, and it exposes no "+
					"includeDeleted-style filter. Use the ID compose_chart_delete reported, or one from a "+
					"compose_chart_lookup taken before the delete. "+
					"Calling this on a chart that is not deleted is accepted and changes nothing.",
			),
			mcp.WithString("namespace", mcp.Required(), mcp.Description("Namespace name, handle, slug, or ID (as string to prevent precision loss)")),
			mcp.WithString("chart", mcp.Required(), mcp.Description("ID of the deleted chart (as string to prevent precision loss). A name or handle will not work — deleted charts are not resolvable by either.")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			chartKeywords,
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Undelete chart",
		h.undelete,
	)
}
