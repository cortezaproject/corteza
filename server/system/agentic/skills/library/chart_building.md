---
name: chart_building
description: Making a Compose chart and putting it on a page — what a report needs before it draws anything, the two omissions that render an empty frame, and custom ECharts charts for the shapes the metric types cannot draw.
triggers:
  - compose_chart_create
  - compose_chart_update
  - compose_chart_lookup
  - compose_chart_delete
  - compose_chart_undelete
---

# Charts

A chart is its own resource, not a page block. Two steps, always in this order:

1. `compose_chart_create` in the namespace, with the module the data comes from.
2. `compose_page_create` / `compose_page_update` with a Chart block naming it.

Charts are fully creatable through these tools. Never tell a user that charts
have to be made by hand.

## The shape of a report

A chart holds `reports`; each report is one module, one filter, its dimensions
and its metrics.

```
{"colorScheme":"tableau.Tableau10","reports":[{"moduleID":"<numeric ID>","filter":"","dimensions":[{"field":"stage","modifier":"(no grouping / buckets)","conditions":{}}],"metrics":[{"field":"count","type":"doughnut"}]}]}
```

- **`moduleID` must be the numeric ID, as a string.** A handle is refused, and
  so is an ID no module in the namespace has — the chart would store cleanly and
  draw nothing. Get the ID from `compose_module_lookup`.
- **A dimension is what the data is grouped by.** A Select field groups well.
  `modifier` is `(no grouping / buckets)` for the field's own values, or DATE,
  WEEK, MONTH, QUARTER or YEAR to bucket a date field.
- **A metric is what is measured.** `{"field":"count"}` counts records and
  takes no aggregate. Any other field is a numeric field being reduced and
  **must** carry `"aggregate"`: SUM, MAX, MIN or AVG. Leaving it out is the
  usual way to get "Metrics aggregate not defined" instead of a chart.
- **`type` on the metric is what shapes the chart** — pie, doughnut, bar, line,
  funnel, gauge, radar, scatter. There is no separate chart-type field.

`colorScheme` is optional and its swatch count is part of the name, so
`tableau.ClassicOrangeBlue13` exists and `…Blue7` does not. An unknown name is
refused with the near matches rather than stored, because the webapp would
resolve it to no palette and draw a legend with no visible series.

`compose_chart_color_scheme_lookup` lists the schemes a namespace's charts may
use — the instance's own (`custom-…` IDs) and, with `family`, a built-in
family's with its colours — so a palette can be chosen by how it looks.
`compose_chart_color_scheme_create` makes one from a name and hex colours; made
with a namespace in a project, it belongs to that project and only its charts
may use it. A chart naming a custom scheme it may not use is refused with the
ones it may.

## Custom charts

The metric types draw one series per metric over one dimension. When the ask
needs more — a heatmap, a sankey, a treemap or sunburst, stacked or mixed
series, two dimensions at once — write a custom chart: the same `reports`, plus
a raw ECharts option.

```
{"reports":[{"moduleID":"<numeric ID>","filter":"","dimensions":[{"field":"createdAt","modifier":"MONTH"},{"field":"region"}],"metrics":[{"field":"amount","aggregate":"SUM"}]}],"custom":{"option":{"xAxis":{"type":"category"},"yAxis":{"type":"category"},"visualMap":{"min":0,"max":50000},"series":[{"type":"heatmap","data":{"$report":0,"as":"rows","columns":["dimension_0","dimension_1","sum_amount"]}}]}}}
```

- **Metric `type` is not needed**, and a report may have any number of
  dimensions. Field, aggregate and module rules still apply.
- **Columns.** Report _i_'s rows are `dataset[i]`, and each row has, in order:
  `dimension_0` … `dimension_{n-1}` (one per dimension; `dimension_0` holds
  `*` when there are none), `count`, then each other metric's alias — its
  `alias`, else lower-case `<aggregate>_<field>` (`sum_amount`). An `alias`
  must be a plain identifier.
- **Binding.** A series reads report 0 unless it sets `datasetIndex`; `encode`
  maps its channels to columns (`"x"`, `"y"`, `"value"`, `"itemName"`,
  `"tooltip"`). Datasets the option declares itself come after the reports, so
  a sort or filter transform takes `"fromDatasetIndex": 0`.
- **Some series read by position, not `encode`.** A heatmap (cartesian or
  calendar) takes its value from its third column, a gauge from its first, and
  a `visualMap` colours by the last column unless its `"dimension"` names one.
  Feed those `data` through the `rows` shaper in the order they read —
  `[x, y, value]`, `[date, value]`, `[value]` — or the chart draws `-` and the
  wrong number without any error.
- **Category order is row order.** A category axis with no `data` lists its
  values in the order the rows first show them, and rows come sorted by
  `dimension_0`, then `dimension_1`. With two dimensions only the first is in
  order on its axis, so make the one whose order matters — a date bucket —
  `dimension_0`; months put second land on their axis out of order.
- **No JavaScript.** The option is JSON; formatters are ECharts string
  templates. Over report rows name a column with `{@column}`, as in
  `"{b}: {@sum_amount}"`: `{c}` prints the whole row (`[object Object]`) and
  suits only data a shaper supplied.
- **Rows hold what the chart shows.** A Select dimension holds its option
  text, a Bool its `trueLabel`/`falseLabel` (else `Yes`/`No`), a Record the
  record's label; a missing value reads `(empty)`. User and other dimensions
  stay raw. A dataset `filter` transform compares against these, not stored
  values.
- **Date buckets.** DATE reads `2026-01-07`, WEEK the week number, MONTH
  `2026-01-01` (the first of the month), QUARTER 1 to 4, YEAR `2026-01-01`.
  WEEK and QUARTER carry no year.
- **Select dimensions keep their option order.** The chart draws rows in the
  order the field lists its options (a stage reads Visit, Signup, Trial…), not
  alphabetically as the sample lists them; a value the field no longer offers
  comes last.
- **Numbers print grouped.** Where the option sets no formatter, value labels,
  mark points and lines, visual map ends, tooltips and a gauge's detail print
  `1,234.57` — at most two decimals. A formatter string replaces that.
- **Bound every piece of a line's visual map.** A piecewise `visualMap`
  colouring a line with an open-ended piece (`{"lte":20000}` or
  `{"gt":20000}` alone) stops echarts with an error instead of a chart; give
  each piece both ends, e.g. `{"gt":20000,"lte":1000000000}`.
- **Names people read are words, never column names.** The chart names each
  report column for its readers: a dimension by its field's label (`Created at,
by Month` when bucketed), `count` as `Number of records`, a metric as
  `<Total|Average|Highest value|Lowest value> of <field label>`. A series that
  reads a report through `encode` and has no `name` takes its value column's
  name in the legend and tooltip (`Total of Amount`); set `name` only to say
  something else. Everything else the reader sees is text you write — an axis
  `name`, a radar `indicator` name, a `title`, a formatter's words — so write
  the field's label there (`compose_module_lookup` has them), not `sum_amount`
  or `dimension_0`. Column names belong in `encode`, shapers and `{@column}`.
- **Legend and tooltip are opt-in.** Without `"legend":{}` the chart draws
  none: add it whenever more than one series or slice must be told apart (a
  `series` shaper, bar beside line, pie, funnel, radar), and leave it out for a
  single series. Without `"tooltip"` hovering shows nothing: use
  `{"trigger":"axis"}` on bar and line charts so one hover lists every series
  at that x, and `{"trigger":"item"}` for pie, funnel, scatter, heatmap,
  treemap, sunburst and sankey.
- **No maps.** Human ships no map data (GeoJSON), so `geo`, a `map` series and
  `coordinateSystem: "geo"` are refused; draw regions as bars, a treemap or a
  heatmap.
- **Six add-on series draw by name.** A `"type":"custom"` series with
  `"renderItem"` set to one of these draws it, its look in `"itemPayload"`;
  one without axes sets `"coordinateSystem":"none"`. Each reads its `data` by
  position, from a `rows` shaper unless said otherwise:
  `barRange` — `[x, low, high]` with `"encode":{"x":0,"y":[1,2]}`, e.g. a MIN
  and a MAX per category; `violin` — `[x, value]`, one per record, grouped by x;
  `stage` — `[start, end, stage]` on a time x axis and a category y axis;
  `wordCloud` — `[word, weight]`; `liquidFill` — a level from 0 to 1, from a
  `fraction` shaper; `segmentedDoughnut` — a value counted against
  `"itemPayload":{"segmentCount":5}`.

Series that take `data` rather than a dataset get it from a shaper — an object
put where the data goes, replaced by the report's rows when the chart draws:

- `{"$report":0,"as":"rows","columns":["dimension_0","count"]}` — arrays of
  those columns, e.g. a themeRiver's `data`.
- `{"$report":0,"as":"nodes","columns":["dimension_0","dimension_1"]}` — one
  `{name}` per distinct value: a sankey's `data`.
- `{"$report":0,"as":"links","source":"dimension_0","target":"dimension_1","value":"count"}`
  — the sankey's `links`, beside the nodes above. A link from a node to itself is
  dropped; a sankey still refuses any other cycle, so its two columns should not
  share values.
- `{"$report":0,"as":"tree","levels":["dimension_0","dimension_1"],"value":"sum_amount"}`
  — nested `{name, children}` for a treemap or sunburst's `data`.
- `{"$report":0,"as":"pivot","index":"dimension_0","split":"dimension_1","value":"sum_amount"}`
  — one row per `index` value, with a column per `split` value holding its
  `value` (0 where that pair has no row). Put it in a dataset of the option's
  own, `"dataset":[{"source":{…}}]`, and read it with `"datasetIndex"` equal
  to the number of reports.
- `{"$report":0,"as":"series","index":"dimension_0","split":"dimension_1","value":"sum_amount","template":{"type":"bar"}}`
  — one series per `split` value, named by it, each the `template` plus `data`
  of `[index, value]` pairs over every index value (0 where that pair has no
  row). Put it where the series go, alone or inside the `series` list beside
  others.
- `{"$report":0,"as":"items","name":"dimension_0","value":"count"}` — one
  `{name, value}` per row; `value` may be a list of columns for a series that
  reads an array, a radar's `data` or a parallel's. Named items give the
  legend and tooltip their names: ring gauges, radars.
- `{"$report":0,"as":"boxplot","group":"dimension_1","value":"sum_salary"}` —
  `[group, min, Q1, median, Q3, max]` per group over the rows' values: a
  boxplot's `data` with `"encode":{"x":0,"y":[1,2,3,4,5]}` on a category x
  axis. The rows need one per record, so group by a field each record holds
  alone (a name) as well as the grouping field.
- `{"$report":0,"as":"values","column":"dimension_1"}` — the column's distinct
  values, first seen first: a category axis's or a timeline's `data`.
- `{"$report":0,"as":"frames","index":"dimension_0","split":"dimension_1","value":"sum_amount","cumulative":true}`
  — one timeline frame per `index` value, `{"title":{"text":<index>},"series":[{"data":[…]}]}`,
  the data a value per `split` value in the order `values` lists that column
  (0 where the pair has no row; with `cumulative`, the running total). Put it
  at the option's `options`, beside a `timeline` whose `data` is `values` over
  the index, for a bar race: a category y axis whose `data` is `values` over
  the split, `"inverse":true`, and a bar series with `"realtimeSort":true`.
- `{"$report":0,"as":"fraction","value":"avg_satisfaction","max":5}` — each
  row's value over `max`, a number above zero or a column: a liquid fill's
  `data`, which draws a level from 0 to 1.

**Series split by a second dimension take the `series` shaper.** echarts adds
a stack up by row position, not by x value. One filtered dataset per series
gives each series different rows, so a month one series lacks takes another
month's total as its base, and the chart draws wrong numbers with no error.
The `series` shaper fills every series over the same index values, in the
same order, and names each by its label — nothing to type per value:

```
"xAxis":{"type":"category"},"yAxis":{"type":"value"},"legend":{},
"series":{"$report":0,"as":"series","index":"dimension_0","split":"dimension_1","value":"sum_days","template":{"type":"bar","stack":"days"}}
```

For a horizontal bar the template sets `"encode":{"x":1,"y":0}`.

A shaper key other than `$report`, `as` and that shaper's own is refused.

The chart is checked before it is stored: a column a report does not have is
refused with the columns it does have. A created, updated or looked-up custom
chart returns `columns` and `sample` — each report's first 5 rows exactly as
the chart sees them, labels and buckets included, with `total` rows. Read the
sample before writing a filter or an `encode` against real values. A report
whose filter reads `${…}` from the page has no sample, only a `note`.

## Putting it on a page

```json
[
  {
    "kind": "Chart",
    "title": "By stage",
    "options": {
      "chartID": "by_stage"
    }
  }
]
```

`chartID` takes the chart's name, handle or ID and the server resolves it. It
is required: a Chart block without one saves and draws an empty panel, and
`compose_page_create` says so in its returned note.

## Reading the result

`compose_chart_create` echoes the stored config with a `reportID`, `metricID`
and `dimensionID` minted for you. Send those back on `compose_chart_update` —
the whole `reports` array replaces, so an update that omits them re-creates the
report under new IDs.
