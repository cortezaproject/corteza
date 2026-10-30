---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on:
  - lib/js/src/cast.ts
  - lib/js/src/guards.ts
touched-by:
  - lib/vue
  - client/web/unify
tests:
  - lib/js/src/compose/types/record.test.ts
  - lib/js/src/compose/types/module.test.ts
  - lib/js/src/compose/types/namespace.test.ts
  - lib/js/src/compose/types/page.test.ts
  - lib/js/src/compose/types/module-field/base.test.ts
  - lib/js/src/compose/types/chart/config-contract.test.ts
  - lib/js/src/compose/types/chart/empty-dimension.test.ts
  - lib/js/src/compose/types/chart/custom.test.ts
  - lib/js/src/compose/types/chart/dimension-modifiers.test.ts
  - lib/js/src/compose/types/page-block/schema-contract.test.ts
  - lib/js/src/compose/types/page-block/validate.test.ts
  - lib/js/src/compose/types/page-block/button.test.ts
---

# Compose resource classes

## Intention

Client-side model layer for the compose subsystem: `Record`, `Module`,
`Namespace`, `Page`, `PageLayout`, page blocks, module fields, charts, and
compose event constructors. Apps and corredor user scripts work with these
classes, never with raw API payloads.

## Map

- `types/record.ts` — `Record`: the central class; versatile ctor accepts Record/Module/partial/value combos in either argument order.
- `types/module.ts`, `types/module-field/` — `Module` + one field class per kind (String, Number, Record, User, …); field classes own default values and multi-value semantics. `ModuleFieldSelect` carries `options.optionMoves` (removed option → kept option, or `""` to clear) through a copy, so the configurator's re-make keeps what a consequences choice decided.
- `types/namespace.ts`, `types/page.ts`, `types/page-layout.ts`, `types/page-block/` — page tree; one block class per page-block kind, registered in `page-block/index.ts`. A class is the schema of its options: `apply`/`applyOptions` copy an explicit allowlist, and the page builder re-makes the draft through `PageBlockMaker` on open and on the dialog's Save, so a configurator field the class does not declare is dropped before any request is made — the control reverts on reopen with nothing in the network log. Options lists in a configurator read the model's constants (the calendar's `feedResources`) rather than a hand-kept list. A class also owns its kind's required options: `validate()` returns a `BlockIssue` per option the block cannot render without, and the page builder is the reader. An automation `Button` keeps every field its editor writes — what it runs (`script`, `workflowID` + `stepID`, or `automationID` + `triggerHandle`) and which of the three that is (`scriptType`) — because a field the class drops is a field the editor cannot read back after a save.
- `types/chart/` — chart config classes (generic, funnel, gauge, radar, custom). `chartUtil.dimensionFunctions.convert` turns a dimension's modifier into the reporter's group expression; the server builds the same expressions, and the shared fixture `server/compose/agentic/testdata/chart_dimension_modifiers.json` holds both to them. `BaseChart.meta.description` is the chart's blurb, separate from `config`, which stays the rendering definition.
- `types/chart/custom.ts` — `CustomChart`, a chart whose ECharts option the author writes (`config.custom.option`), and the pure functions the webapp and the server's validator agree on: `customChartColumns` (a report's columns: `dimension_0`..`n-1`, `dimension_0` even with no dimension, then `count`, then each other metric's `makeAlias`), `validateCustomChart` (`{ code, path, message, params }`, held to the server by the shared fixture `server/compose/agentic/testdata/custom_chart_cases.json`; besides columns, reports and series it refuses a shaper key its shape does not read — `unknown_shaper_param` — and anything that needs map data, which is not shipped: a top-level `geo`, a `map` series, a series on `geo` coordinates — `unsupported_map`), `resolveShapers` (`{ "$report", "as": rows|nodes|links|tree|pivot|series|items|boxplot|values|frames|fraction }` objects replaced by that report's rows in that shape; `links` drops a link from a node to itself, which a sankey refuses; `series` is one series per split value, named by it and zero-filled over every index value, and inside a list adds its series to that list; `items` is a `{name, value}` per row; `boxplot` is `[group, min, Q1, median, Q3, max]` per group; `values` is a column's distinct values as strings, first seen first; `frames` is a timeline frame per index value, first seen first, `{ title: { text }, series: [{ data }] }` with a value per split value in the order `values` lists that column, zero-filled, or running totals when `cumulative` is true; `fraction` is each row's value over `max`, a number above zero or a column, zero where either is not a number) and `buildCustomOption` (report i's rows as `dataset[i]`, its `dimensions` the report's columns in `customChartColumns` order so a dimension index counts them in that order, each column the caller labels as `{ name, displayName }` so echarts shows the label in tooltips and as a series name, the option's own datasets after them, theme defaults under the option, an array the option sets replacing the default's).
- `types/revision.ts` — record revision types.
- `events.ts` — compose event/trigger constructors for the eventbus; `helpers/idgen.ts` — `tempID-…` UID generator for not-yet-saved entities; `helpers/interpolate.ts` — `interpolateTemplate` evaluates a JS template literal against record/user variables.

## Contract (what apps may rely on)

- `Record.values` is an **object keyed by field name** (`string | string[]` per field's `isMulti`); the raw API array shape (`[{name, value}]`) is normalized by the class both ways (`apply`/`toJSON`).
- A `Record` always has a `Module` with fields; module is frozen on set and cannot be swapped (moduleID/namespaceID mismatches throw).
- `Record.cleanValues` is the frozen snapshot from construction — dirty-checking in editors depends on it.
- IDs are strings (`NoID = '0'`); date fields are `Date` objects, cast from ISO8601 strings.
- `toJSON` emits the wire shape (values back to the raw array), so classes can be posted directly to the API.
- `interpolateTemplate(template, { record, user, recordID, ownerID, userID })` (exported from the barrel as `compose.interpolateTemplate`) evaluates `template` as a JS template literal via `new Function`; `template` must be trusted page-author configuration (a prefilter, URL, label, … typed into a page/field builder by an admin), never end-user input. The variables are passed as explicit function parameters rather than closed over from the enclosing scope: bindings referenced only inside the template string are invisible to bundlers and can be dropped or renamed when minified.

## Charts and the reporter

The reporter split is per class. Typed charts send only `dimensions[0]` and
turn the rows into labels and datasets, running each metric's `fx` (a JS
expression, evaluated); that stays exactly as it is. `CustomChart` sends every
dimension, joined with `, `, every metric but count under its alias, and hands
back each report's raw rows untouched: no labels, no datasets, and nothing
evaluated anywhere — its option is data, never code. Its metrics carry no type
and need none. A plain `Chart` made from a custom config gives a report without
dimensions the generic default dimension; A report may carry a `name`, what its author calls it, stored with the
chart and exported by envoy; nothing draws from it. `CustomChart` drops every dimension
without a field, and keeps `config.custom` as a deep copy, so merging again
replaces the option's arrays rather than merging them by index. `makeOptions` draws over a
transparent background, with `darkMode` set when the caller asks for echarts'
dark theme, and `withThemeSurfaces` fills the colours echarts hard-codes white or
black — the frame around heatmap, pie, sunburst and treemap cells, a calendar's
days, borders and month lines, a liquid fill's empty glass — from the theme's
surface and border colours, wherever the option left them unset;
`withThemeText` gives the text a custom series writes itself (a `barRange`'s
and a `segmentedDoughnut`'s `itemPayload.label`, a `stage`'s
`itemPayload.axisLabel`) the theme's text colour, where the option left it
unset. `withDataRanges` then gives a visual map
without `min`/`max` the range of the column it colours, and a gauge without
`max` one rounded up from its value, where echarts would assume 0 to 100, and a
calendar without `range` the span of the dates drawn on it, where echarts
would draw none.
`makeOptions` takes each report's column labels as `columnLabels`, and
`withSeriesNames` points an unnamed series that reads a report's dataset by
`encode` at its value column (`encode.seriesName`), so the legend and tooltip
name it by that column's label instead of leaving it blank.
`withNumberFormat` last gives every number echarts would print raw a grouped,
at-most-two-decimal form (`formatCustomNumber`) wherever the option set no
formatter: value labels of bar, line, scatter, effectScatter, pictorialBar and
heatmap series (the column on the value axis; a heatmap cell compact, as
`186.3K`), mark points and lines, visual map ends, the tooltip's values, a
gauge's detail, and the `{c}` a segmented ring's label template prints, which
it replaces with the ring's one value formatted.

## When changing this

- Value normalization in `Record` is the contract half of memory's "raw API array vs object" split — viewers/editors across lib/vue and the apps assume the object shape.
- New field kinds need a class in `module-field/` **and** matching editor/viewer registration in `lib/vue`'s field registry.
- New page-block kinds must be registered in `page-block/index.ts` or pages containing them fail to deserialize.
