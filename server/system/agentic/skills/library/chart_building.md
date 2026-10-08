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

## Custom chart templates

These are the templates the chart editor offers, each written over example
columns: `dimension_0`… for the dimensions and `sum_amount`, `sum_units`,
`sum_margin`, `sum_cost` for metric aliases, with axis names in words such as
`Total of Amount`. Report 1 in a description is the first report,
`"$report":0`. To use one, swap in your report's own columns and its fields'
labels.

They are a floor, not a menu. Each shows wiring that works: which shaper
feeds a series, how an add-on series takes its data, what a timeline needs.
Pick the shape that answers the user's question, not the nearest template.
Combine series, mix shapers, add a second report, restyle, or write an option
none of these resembles; anything the validator accepts and echarts draws is
fair game. When a chart is the centrepiece of a page, try a bolder shape than
a bar before settling on one, and read the `sample` back to check it draws
what you meant.

<!-- Generated from customChartStarters (custom-chart.js): edit there, then run custom-chart.skill.test.js with HUMAN_UPDATE_DOCS=1. -->

### Compare values

- **Bar and line** (`barLine`, needs 1 dimension). A bar for the first metric and a line for each further metric, along the first dimension of report 1.

  ```
  {"tooltip":{"trigger":"axis"},"legend":{},"xAxis":{"type":"category"},"yAxis":{"type":"value"},"series":[{"type":"bar","encode":{"x":"dimension_0","y":"sum_amount"}},{"type":"line","encode":{"x":"dimension_0","y":"sum_units"}}]}
  ```

- **Stacked bar** (`stackedBar`, needs 2 dimensions). Bars stacked along the first dimension of report 1, one segment for each value of its second dimension.

  ```
  {"tooltip":{"trigger":"axis"},"legend":{},"xAxis":{"type":"category"},"yAxis":{"type":"value"},"series":{"$report":0,"as":"series","index":"dimension_0","split":"dimension_1","value":"sum_amount","template":{"type":"bar","stack":"total"}}}
  ```

- **Grouped bar** (`groupedBar`, needs 2 dimensions). Bars side by side, one series for each value of the second dimension of report 1, along its first dimension.

  ```
  {"tooltip":{"trigger":"axis"},"legend":{},"xAxis":{"type":"category"},"yAxis":{"type":"value"},"series":{"$report":0,"as":"series","index":"dimension_0","split":"dimension_1","value":"sum_amount","template":{"type":"bar"}}}
  ```

- **Horizontal bar, sorted** (`horizontalBar`, needs 1 dimension). One horizontal bar per value of the first dimension of report 1, sorted with the largest first and labelled with its value.

  ```
  {"tooltip":{"trigger":"axis"},"dataset":[{"id":"sorted","fromDatasetIndex":0,"transform":{"type":"sort","config":{"dimension":"sum_amount","order":"asc"}}}],"grid":{"top":10,"bottom":10,"left":16,"right":80,"containLabel":true},"xAxis":{"type":"value","axisLabel":{"show":false},"splitLine":{"show":false}},"yAxis":{"type":"category"},"series":[{"type":"bar","datasetId":"sorted","encode":{"y":"dimension_0","x":"sum_amount"},"label":{"show":true,"position":"right"}}]}
  ```

- **Bar and line on two axes** (`dualAxis`, needs 1 dimension). The first metric as bars on the left axis and the second (or the count) as a line on its own right axis, along the first dimension of report 1.

  ```
  {"tooltip":{"trigger":"axis"},"legend":{},"xAxis":{"type":"category"},"yAxis":[{"type":"value","name":"Total of Amount"},{"type":"value","name":"Total of Units"}],"series":[{"type":"bar","encode":{"x":"dimension_0","y":"sum_amount"}},{"type":"line","yAxisIndex":1,"encode":{"x":"dimension_0","y":"sum_units"}}]}
  ```

- **Radar** (`radar`, needs 1 dimension). One shape per value of the first dimension of report 1, with an axis for each metric (and the count).

  ```
  {"tooltip":{},"legend":{"bottom":0},"radar":{"radius":"62%","indicator":[{"name":"Total of Amount"},{"name":"Total of Units"},{"name":"Number of records"}]},"series":[{"type":"radar","areaStyle":{"opacity":0.1},"data":{"$report":0,"as":"items","name":"dimension_0","value":["sum_amount","sum_units","count"]}}]}
  ```

- **Radial bars** (`polarBar`, needs 1 dimension). One ring per value of the first dimension of report 1, as long as the first metric, with round ends.

  ```
  {"tooltip":{},"polar":{"radius":[24,"80%"]},"radiusAxis":{"type":"category","axisLabel":{"show":false},"axisTick":{"show":false},"axisLine":{"show":false}},"angleAxis":{"startAngle":90,"axisLabel":{"show":false},"splitLine":{"show":false}},"series":[{"type":"bar","coordinateSystem":"polar","roundCap":true,"barWidth":"60%","showBackground":true,"colorBy":"data","label":{"show":true,"position":"start","formatter":"{b}"},"encode":{"radius":"dimension_0","angle":"sum_amount"}}]}
  ```

- **Pictorial bar** (`pictorialBar`, needs 1 dimension). Columns of stacked blocks, one per value of the first dimension of report 1, cut off at the first metric.

  ```
  {"tooltip":{},"xAxis":{"type":"category"},"yAxis":{"type":"value","splitLine":{"show":false}},"series":[{"type":"pictorialBar","symbol":"roundRect","symbolRepeat":true,"symbolSize":["60%",10],"symbolMargin":2,"symbolClip":true,"encode":{"x":"dimension_0","y":"sum_amount"}}]}
  ```

### Over time

- **Stacked area** (`stackedArea`, needs 2 dimensions). Areas stacked along the first dimension of report 1, one for each value of its second dimension.

  ```
  {"tooltip":{"trigger":"axis"},"legend":{},"xAxis":{"type":"category","boundaryGap":false},"yAxis":{"type":"value"},"series":{"$report":0,"as":"series","index":"dimension_0","split":"dimension_1","value":"sum_amount","template":{"type":"line","stack":"total","areaStyle":{},"emphasis":{"focus":"series"}}}}
  ```

- **Calendar heatmap** (`calendar`, needs 1 dimension). One day square per date, coloured by the first metric. Needs report 1's dimension to be a date bucketed by day.

  ```
  {"tooltip":{},"visualMap":{"calculable":true,"orient":"horizontal","left":"center","bottom":0},"calendar":{"cellSize":["auto",16],"top":30,"left":50,"right":20},"series":[{"type":"heatmap","coordinateSystem":"calendar","data":{"$report":0,"as":"rows","columns":["dimension_0","sum_amount"]}}]}
  ```

- **Bar race** (`barRace`, needs 2 dimensions). Bars that grow and overtake each other as the chart plays through the first dimension of report 1, such as a month, with one bar per value of its second dimension. Each bar shows the running total of the first metric. The top 10 are shown.

  ```
  {"tooltip":{},"timeline":{"axisType":"category","autoPlay":true,"playInterval":1500,"left":20,"right":20,"bottom":0,"label":{"show":false},"data":{"$report":0,"as":"values","column":"dimension_0"}},"title":{"right":30,"bottom":70,"textStyle":{"fontSize":32,"opacity":0.5}},"grid":{"top":10,"bottom":60,"left":16,"right":100,"containLabel":true},"xAxis":{"type":"value","max":"dataMax","axisLabel":{"show":false}},"yAxis":{"type":"category","inverse":true,"max":9,"animationDuration":300,"animationDurationUpdate":300,"data":{"$report":0,"as":"values","column":"dimension_1"}},"series":[{"type":"bar","realtimeSort":true,"colorBy":"data","label":{"show":true,"position":"right","valueAnimation":true}}],"animationDuration":0,"animationDurationUpdate":1500,"animationEasing":"linear","animationEasingUpdate":"linear","options":{"$report":0,"as":"frames","index":"dimension_0","split":"dimension_1","value":"sum_amount","cumulative":true}}
  ```

- **Theme river** (`themeRiver`, needs 2 dimensions). Flowing streams along time, one per value of the second dimension of report 1, as wide as the first metric. Needs the first dimension to be a date.

  ```
  {"tooltip":{"trigger":"axis"},"legend":{"top":0},"singleAxis":{"type":"time","top":40,"bottom":30,"left":20,"right":20},"series":[{"type":"themeRiver","label":{"show":false},"emphasis":{"focus":"series"},"data":{"$report":0,"as":"rows","columns":["dimension_0","sum_amount","dimension_1"]}}]}
  ```

- **Candlestick** (`candlestick`, needs 1 dimension, 4 value columns (metrics)). A candle per value of the first dimension of report 1, from four metrics in this order: opening, closing, lowest and highest value, such as a daily price. Scroll on the chart to zoom.

  ```
  {"tooltip":{"trigger":"axis","axisPointer":{"type":"cross"}},"xAxis":{"type":"category"},"yAxis":{"type":"value","scale":true},"dataZoom":[{"type":"inside"}],"series":[{"type":"candlestick","encode":{"x":"dimension_0","y":["sum_amount","sum_units","sum_margin","sum_cost"]}}]}
  ```

- **Stage timeline** (`stage`, needs 3 dimensions). Coloured bars along time, one row per stage, from three dimensions of report 1: a start date and time, an end date and time, and the stage, such as a machine state or a ticket status.

  ```
  {"tooltip":{},"grid":{"left":16,"right":20,"top":10,"bottom":30,"containLabel":true},"xAxis":{"type":"time"},"yAxis":{"type":"category","axisLabel":{"show":false},"axisTick":{"show":false}},"series":[{"type":"custom","renderItem":"stage","encode":{"x":[0,1],"y":2,"tooltip":[0,1,2]},"data":{"$report":0,"as":"rows","columns":["dimension_0","dimension_1","dimension_2"]}}]}
  ```

### Parts of a whole

- **Pie** (`pie`, needs 1 dimension). One slice of the first metric for each value of the first dimension of report 1.

  ```
  {"tooltip":{"trigger":"item"},"legend":{},"series":[{"type":"pie","radius":["35%","60%"],"encode":{"itemName":"dimension_0","value":"sum_amount"}}]}
  ```

- **Funnel** (`funnel`, needs 1 dimension). One funnel stage per value of the first dimension of report 1, as wide as the first metric, in the order the rows come in.

  ```
  {"tooltip":{"trigger":"item"},"legend":{},"series":[{"type":"funnel","sort":"none","gap":2,"minSize":"18%","label":{"position":"inside","formatter":"{b}: {@sum_amount}","color":"#fff","textBorderColor":"rgba(0, 0, 0, 0.55)","textBorderWidth":2},"encode":{"itemName":"dimension_0","value":"sum_amount"}}]}
  ```

- **Sunburst** (`sunburst`, needs 1 or more dimensions). Rings from the centre out, one for each dimension of report 1, as wide as the first metric.

  ```
  {"tooltip":{},"series":[{"type":"sunburst","radius":[0,"90%"],"label":{"rotate":"radial","minAngle":12},"data":{"$report":0,"as":"tree","levels":["dimension_0"],"value":"sum_amount"}}]}
  ```

- **Treemap** (`treemap`, needs 1 or more dimensions). Nested rectangles, one level for each dimension of report 1, as large as the first metric.

  ```
  {"tooltip":{},"series":[{"type":"treemap","data":{"$report":0,"as":"tree","levels":["dimension_0"],"value":"sum_amount"}}]}
  ```

- **Nightingale rose** (`rose`, needs 1 dimension). One wedge per value of the first dimension of report 1. All wedges share the same angle, and each reaches as far out as the first metric.

  ```
  {"tooltip":{"trigger":"item"},"legend":{"type":"scroll","bottom":0},"series":[{"type":"pie","roseType":"area","radius":[20,"72%"],"itemStyle":{"borderRadius":4},"encode":{"itemName":"dimension_0","value":"sum_amount"}}]}
  ```

- **Tree** (`tree`, needs 1 or more dimensions). A branching diagram with one level per dimension of report 1, from one root out to the leaves, each leaf holding the first metric.

  ```
  {"tooltip":{},"series":[{"type":"tree","top":20,"bottom":20,"left":90,"right":110,"initialTreeDepth":-1,"label":{"position":"left","verticalAlign":"middle","align":"right"},"leaves":{"label":{"position":"right","align":"left"}},"data":[{"name":"Total of Amount","children":{"$report":0,"as":"tree","levels":["dimension_0"],"value":"sum_amount"}}]}]}
  ```

- **Word cloud** (`wordCloud`, needs 1 dimension). Each value of the first dimension of report 1 as a word, as large as the first metric. Suits a field with short text, such as a tag or a product.

  ```
  {"tooltip":{},"series":[{"type":"custom","renderItem":"wordCloud","coordinateSystem":"none","colorBy":"data","itemPayload":{"sizeRange":[14,56],"rotationRange":[0,0],"shrinkToFit":true},"data":{"$report":0,"as":"rows","columns":["dimension_0","sum_amount"]}}]}
  ```

### Flows and relationships

- **Scatter** (`scatter`, needs 1 or more dimensions). One point per row of report 1, the first metric across and the second (or the count) up. Group by a field each record holds alone to get one point per record.

  ```
  {"tooltip":{},"xAxis":{"type":"value","name":"Total of Amount","scale":true},"yAxis":{"type":"value","name":"Total of Units","scale":true},"series":[{"type":"scatter","encode":{"x":"sum_amount","y":"sum_units","tooltip":["dimension_0","sum_amount","sum_units"]}}]}
  ```

- **Heatmap** (`heatmap`, needs 2 dimensions). Colours the first metric across the first two dimensions of report 1.

  ```
  {"tooltip":{},"xAxis":{"type":"category"},"yAxis":{"type":"category"},"visualMap":{"calculable":true,"orient":"vertical","right":0,"top":"middle"},"grid":{"right":120,"bottom":40},"series":[{"type":"heatmap","label":{"show":true},"data":{"$report":0,"as":"rows","columns":["dimension_1","dimension_0","sum_amount"]}}]}
  ```

- **Sankey** (`sankey`, needs 2 dimensions). Flows from the first dimension of report 1 to its second, as wide as the first metric.

  ```
  {"tooltip":{},"series":[{"type":"sankey","data":{"$report":0,"as":"nodes","columns":["dimension_0","dimension_1"]},"links":{"$report":0,"as":"links","source":"dimension_0","target":"dimension_1","value":"sum_amount"}}]}
  ```

- **Network graph** (`graph`, needs 2 dimensions). Points for every value of the first two dimensions of report 1, linked where a row joins them, the link as thick as the first metric. The points pull apart by themselves; drag them or zoom with the wheel.

  ```
  {"tooltip":{},"series":[{"type":"graph","layout":"force","roam":true,"draggable":true,"force":{"repulsion":600,"edgeLength":[80,160]},"symbolSize":18,"label":{"show":true,"position":"right"},"lineStyle":{"opacity":0.6,"width":2},"data":{"$report":0,"as":"nodes","columns":["dimension_0","dimension_1"]},"links":{"$report":0,"as":"links","source":"dimension_0","target":"dimension_1","value":"sum_amount"}}]}
  ```

- **Chord diagram** (`chord`, needs 2 dimensions). Every value of the first two dimensions of report 1 around a circle, joined by ribbons as wide as the first metric where a row links them.

  ```
  {"tooltip":{},"series":[{"type":"chord","radius":["70%","80%"],"label":{"show":true},"lineStyle":{"color":"source","opacity":0.5},"data":{"$report":0,"as":"nodes","columns":["dimension_0","dimension_1"]},"links":{"$report":0,"as":"links","source":"dimension_0","target":"dimension_1","value":"sum_amount"}}]}
  ```

- **Bubble** (`bubble`, needs 1 or more dimensions, 3 value columns (metrics)). One bubble per row of report 1: the first metric across, the second up and the third as its size. Group by a field each record holds alone to get one bubble per record.

  ```
  {"tooltip":{},"xAxis":{"type":"value","name":"Total of Amount","scale":true},"yAxis":{"type":"value","name":"Total of Units","scale":true},"visualMap":{"show":false,"dimension":"sum_margin","inRange":{"symbolSize":[6,32]}},"series":[{"type":"scatter","itemStyle":{"opacity":0.6},"encode":{"x":"sum_amount","y":"sum_units","tooltip":["dimension_0","sum_amount","sum_units","sum_margin"]}}]}
  ```

- **Parallel coordinates** (`parallel`, needs 1 or more dimensions, 2 value columns (metrics)). One line per row of report 1, crossing an upright axis for each metric. Group by a field each record holds alone to get one line per record.

  ```
  {"tooltip":{},"parallel":{"left":40,"right":60,"top":40,"bottom":30},"parallelAxis":[{"dim":0,"name":"Total of Amount"},{"dim":1,"name":"Total of Units"}],"series":[{"type":"parallel","lineStyle":{"opacity":0.4,"width":1},"data":{"$report":0,"as":"rows","columns":["sum_amount","sum_units"]}}]}
  ```

### How values spread

- **Box plot** (`boxplot`, needs 2 dimensions). For each value of the second dimension of report 1, a box from the lower to the upper quartile of the first metric, with its median and its lowest and highest values. Make the first dimension a field each record holds alone, such as a name, so there is one row per record.

  ```
  {"tooltip":{"trigger":"item"},"xAxis":{"type":"category","axisLabel":{"interval":0}},"yAxis":{"type":"value","name":"Total of Amount","scale":true},"series":[{"type":"boxplot","encode":{"x":0,"y":[1,2,3,4,5]},"data":{"$report":0,"as":"boxplot","group":"dimension_1","value":"sum_amount"}}]}
  ```

- **Violin** (`violin`, needs 2 dimensions). For each value of the second dimension of report 1, the shape of how the first metric spreads: wide where many rows have that value. Make the first dimension a field each record holds alone, such as a name, so there is one row per record.

  ```
  {"tooltip":{},"xAxis":{"type":"category"},"yAxis":{"type":"value","name":"Total of Amount","scale":true},"series":[{"type":"custom","renderItem":"violin","colorBy":"data","itemPayload":{"symbolSize":4,"areaOpacity":0.4},"encode":{"x":0,"y":1,"tooltip":1},"data":{"$report":0,"as":"rows","columns":["dimension_1","sum_amount"]}}]}
  ```

- **Bar range** (`barRange`, needs 1 dimension, 2 value columns (metrics)). A floating bar per value of the first dimension of report 1, from the first metric to the second, such as the lowest and the highest salary of each department.

  ```
  {"tooltip":{},"xAxis":{"type":"category"},"yAxis":{"type":"value","scale":true},"series":[{"type":"custom","renderItem":"barRange","itemPayload":{"barWidth":"50%","borderRadius":6},"encode":{"x":0,"y":[1,2],"tooltip":[1,2]},"data":{"$report":0,"as":"rows","columns":["dimension_0","sum_amount","sum_units"]}}]}
  ```

### One number

- **Gauge** (`gauge`, needs no dimensions). A dial showing the first metric of report 1. Works best with no dimensions, so the report returns one row.

  ```
  {"series":[{"type":"gauge","startAngle":210,"endAngle":-30,"progress":{"show":true,"width":16,"roundCap":true},"axisLine":{"lineStyle":{"width":16}},"pointer":{"show":false},"axisTick":{"show":false},"splitLine":{"show":false},"axisLabel":{"show":false},"title":{"show":false},"detail":{"offsetCenter":[0,0],"fontSize":28},"data":{"$report":0,"as":"rows","columns":["sum_amount"]}}]}
  ```

- **Liquid fill** (`liquidFill`, needs no dimensions). A glass of waving liquid, filled to the first metric of report 1 as a share of its second metric, or of 100 without one. Works with no dimensions, so the report returns one row.

  ```
  {"series":[{"type":"custom","renderItem":"liquidFill","coordinateSystem":"none","itemPayload":{"radius":"80%"},"data":{"$report":0,"as":"fraction","value":"sum_amount","max":"sum_units"}}]}
  ```

- **Segmented ring** (`segmentedDoughnut`, needs no dimensions). A ring of 5 segments, as many filled as the first metric of report 1, such as an average rating out of 5. Works with no dimensions, so the report returns one row.

  ```
  {"series":[{"type":"custom","renderItem":"segmentedDoughnut","coordinateSystem":"none","itemPayload":{"segmentCount":5,"radius":["55%","75%"],"label":{"show":true,"formatter":"{c}","fontSize":28}},"data":{"$report":0,"as":"rows","columns":["sum_amount"]}}]}
  ```

<!-- End of generated templates. -->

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
