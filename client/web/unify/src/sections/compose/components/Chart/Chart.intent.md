---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on:
  - client/web/unify/src/sections/compose/lib/charts.js
  - client/web/unify/src/sections/compose/lib/chart-color-schemes.js
  - client/web/unify/src/sections/compose/lib/custom-chart.js
  - client/web/unify/src/sections/compose/components/Common/InterpolationFootnote.vue
  - lib/vue/src/components/chart/registerAll.ts
touched-by:
  - client/web/unify/src/sections/compose/components/PageBlocks/Blocks/ChartBlock.vue
  - client/web/unify/src/sections/compose/views/Admin/Charts/Edit.vue
tests:
  - client/web/unify/src/sections/compose/components/Chart/ChartRenderer.colorScheme.test.js
  - client/web/unify/src/sections/compose/components/Chart/ChartRenderer.custom.test.js
  - client/web/unify/src/sections/compose/components/Chart/Report/CustomChart.test.js
---

# Chart components

## Intention

Everything chart-shaped in compose: the runtime renderer shared by the chart
page block and the chart builder preview, plus the builder's report/config
editors.

## Data touched

ChartRenderer never fetches report data itself — the consumer passes a
`reporter` function (so blocks and the builder can scope/filter differently).
Chart model classes and echarts option assembly come from
`lib/charts` (`chartConstructor`) and `CChart` from `@planetcrust/human-vue`.

It reads one setting: the instance's own colour schemes, through
`lib/chart-color-schemes`'s `readColorSchemes($Settings)`. The bundled palettes
are compiled into lib/js, so without this a chart naming a scheme an admin
defined resolves to none.

## Map

- ChartRenderer.vue — props `chart` (model) + `reporter` (+ optional `record` for prefilter vars); renders via CChart, emits `updated` and `drill-down` on datapoint click; exposes `updateChart()` for a consumer whose change is outside the chart (a colour scheme edited in place), since the deep watcher on `chart` has nothing to fire on then
- Report/ReportEdit.vue — builder editor for one report: source module, preset/custom filters (renders Common's `InterpolationFootnote` with `dependsOnPlacement`, since a chart is namespace-level and may end up placed on a record or non-record page), and the per-chart-type option editor. The module, a dimension's field or bucket and a metric's field or function show as invalid wherever the chart class's own `dimCheck`/`mtrCheck` still refuses them (`missingChartInputs`), and the metric-options slot gets the metric's `missing` so GenericChart.vue marks a missing chart type
- Report/GenericChart.vue, FunnelChart.vue, GaugeChart.vue, RadarChart.vue — per-chart-type metric/dimension config editors, exported through Report/index.js and dispatched by chart type
- Report/CustomChart.vue — the custom chart's editor: any number of reports (one Report/CustomReport.vue each), the raw ECharts option as JSON in `CCodeEditor` under a "Chart option" label carrying an icon link to the ECharts option reference, a "Choose a template…" button opening Report/CustomStarterPicker.vue, every problem `customChartIssues` finds listed beside the option, and a "How to write the chart option" collapse, closed at first, in plain words — the steps, the datasets, every shaper with one example, how series and axes get the names people read, number formatting, and no scripts. It writes the option only when the text parses and shares the parse error through the injected `customOptionError`, so the chart always holds the last option that parsed and the editor view can refuse to save. It writes nothing on open, and a new chart whose report 1 is still untouched (`isUntouchedReport`) opens on the picker; a starter picked while report 1 is untouched gives it an empty dimension row (`newCustomDimension`) per dimension the starter reads, and an empty metric row per value when it reads more than one, or one for a starter without dimensions, for the author to pick their fields; a starter replacing an option the author wrote asks first, and picking one closes the picker. A starter is built over report 1's columns and their labels. An option still exactly as its starter wrote it is rebuilt whenever report 1's columns or their labels change, while the starter still fits them, so a new chart redraws its template over the module picked
- Report/CustomStarterPicker.vue — the template dialog: the starters as tiles grouped by `customChartStarterFamilies`, each a live picture of the starter (Report/CustomStarterThumb.vue: the starter over `starterPreview`'s made-up rows, through `makeOptions` and `thumbnailOption`, on canvas, redrawn when the theme turns dark or light; an image only — silent series and no pointer events, so the card around it takes every click and hover), its name, its description on hover and an icon link to its ECharts reference; within a family the ones that fit report 1's dimension count and number of value columns come first, and one that does not is greyed and disabled, with a warning icon beside the reference icon whose tooltip says why; while report 1 is untouched every starter is offered and the description says the report gets what the template reads
- Report/CustomReport.vue — one custom report, in a surface-coloured panel, its fields spaced well apart, titled with its `name`, else "Report <n>"; the pencil beside the title renames it in place, kept with the check icon or Enter and undone with the cross or Escape, and the name is stored on the report. A report still as it was added (`isUntouchedReport`) gets an empty dimension row once it has a module, for the author to pick; the module, a dimension's field and a metric's field or function show as invalid wherever `customChartIssues` names them missing. It holds: module, filter, any number of dimensions (field + modifier) and metrics (field + function + optional alias, no type, no post-processing), each list a `CFormList` table with its own column headers, remove action and empty message, every row's cells vertically centred. The lists are not draggable: a dimension's position names its column. A metric's alias error sits under its alias input. A dimension's column name (`dimension_<i>`) is in its info button's tooltip and label; a metric's is its alias, or the default the alias field shows. Under them, the "What the chart gets from this report" collapse, open at first, names every column in words (`customChartColumnLabels`) as chips that copy the column name, and lists the first five rows the preview drew for it (the injected `customChartRows`), counts and metrics formatted as the chart prints them

## Custom charts in the renderer

A chart is custom when `config.custom` is an object (`lib/charts`'
`isCustomChart`). The renderer registers every echarts module first
(`registerAllEchartsModules`, its own lazy chunk), shows the first validator
error in place of the chart, and otherwise draws `CustomChart.makeOptions` over
the reports' raw rows. Rows are put in Select option order first
(`orderRowsBySelectOptions`), and the labelled rows go out as a `rows` event,
which the chart editor provides to its report panels as `customChartRows`. Every `dimension_<i>` column of every report is labelled
the way a typed chart's one dimension is (Bool, Select and Record labels — a
false Bool, stored empty, as its false label — and a missing value as the
translated "empty" label), keeping each label's raw value
for drill-down. Every column of every report goes to `makeOptions` with its
label (`customChartColumnLabelMap`), so tooltips and unnamed series read
"Total of Amount", not `sum_amount`. Its option is handed to `CChart` with `replace`, so an edit that
drops a component drops it from the chart. The rows are kept while the chart
object and its reporter params stay the same, so editing only the option redraws
without a request. A click drills into report 1's first dimension, by the row it
landed on when the series reads one, and emits that dimension's expression as
`dimension`. Category-axis label wrapping leaves an axis whose formatter the
option wrote alone. What echarts throws while drawing an option (`CChart`'s `error`) shows in
place of the chart as `chart.notification.drawFailed` with echarts' message,
until the next draw. It draws in echarts' dark theme while the app is dark
(`useIsDark`, which follows `currentTheme`), and redraws from the rows it has
when the theme toggles.

## When changing this

The renderer/`reporter` split is the contract: keep data fetching outside this
folder. Drill-down emits must keep working from both the block and magnified
views. A new chart type touches lib/js (the model class and its export),
lib/charts (`chartConstructor`), a Report/ editor and the Report/index.js
export, the editor view's subclass dispatch and the type picker. A custom chart
is the one type whose reports send every dimension and come back as raw rows;
typed charts keep reading only `dimensions[0]` as processed labels and datasets.

Everything the option builders need beyond the report data is assembled here —
theme variables and custom colour schemes — and each has to survive settings
that have not answered yet: a block renders before then, and the builders reach
into what they are given without guarding it.
