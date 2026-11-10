---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on:
  - lib/js
touched-by:
  - client/web/unify/src/sections/compose/components
  - client/web/unify/src/sections/compose/views
tests:
  - client/web/unify/src/sections/compose/lib/record-filter.test.ts
  - client/web/unify/src/sections/compose/lib/record-sort.test.ts
  - client/web/unify/src/sections/compose/lib/record-toolbar.test.js
  - client/web/unify/src/sections/compose/lib/chart-color-schemes.test.js
  - client/web/unify/src/sections/compose/lib/script-events.test.js
  - client/web/unify/src/sections/compose/lib/custom-chart.test.js
  - client/web/unify/src/sections/compose/lib/custom-chart.skill.test.js
---

# Compose lib helpers

## Intention

Pure, component-free helper modules for the compose section: record-list
filtering/QL generation and sort expressions, chart subtype construction, and
applying resource translations to compose entities. No Vue reactivity, no stores — safe to unit
test in isolation.

## Map

- `record-filter.js` — record-list filter model ↔ @Human QL. Escaping
  (`escapeQlString` — QL knows only `\'` and `\\`; LIKE patterns need double
  backslash escaping plus `%`/`_`), filter→SQL (`getRecordListFilterSql`,
  `getFieldFilter`), query→filter groups (`queryToFilter` honoring
  `nonQueryableFieldNames`/`nonQueryableFieldKinds`), prefilter macro
  evaluation (`evaluatePrefilter` — signature/behaviour unchanged, delegates
  to lib/js's `compose.interpolateTemplate` so lib/vue can reuse the same
  template evaluation), the valueless `IS EMPTY`/`IS NOT EMPTY` operators, and
  the page-scoped storage-key helpers, plus small operator/format utilities.
  Three wrappers sit on `evaluatePrefilter`, each carrying the failure contract
  its callers need: `usesRecordVariables` reports whether a template reads the
  page record at all; `evaluatePlacementFilter` returns `undefined` for a filter
  that needs a record there is none of, so the caller reports nothing rather
  than everything; `interpolateDisplayString` returns the template as authored
  for the same case and for anything that will not evaluate, because a title or
  a label must not degrade into an error message.
- `record-filter.test.ts` — vitest spec for the above (escaping, grouping,
  empty-operators and storage keys; keep it green when touching escaping).
- `record-sort.js` — `sortExpression(multiSortMeta, presort)`: the sort a
  record list sends. The columns the user sorted by, in the order picked, as
  `field ASC|DESC` joined with `, `, so picked columns replace the presort
  rather than extend it. No list (`null`, the user has not sorted) means the
  presort; an empty list (the user cleared every column) means no sort at all.
  `parseSortExpression(raw)` reads a sort expression back into that
  `[{ field, order }]` shape (order `1`/`-1`, ascending unless `DESC`); the
  record list and its configurator both read a presort through it.
- `record-sort.test.ts` — vitest spec for the above.
- `record-toolbar.js` — `recordToolbarButtons(layoutButtons, setting)`: which record-page toolbar buttons show, each on unless the layout's `config.buttons` or the global `compose.ui.record-toolbar` `hide*` flag turns it off.
- `record-toolbar.test.js` — vitest spec for the above.
- `charts.js` — `missingChartInputs(chart, report)`: which of a typed report's inputs the chart class's own `dimCheck`/`mtrCheck` still refuses, input by input, for the builder to mark. `chartConstructor(c)`: picks the concrete chart class. A
  `config.custom` object (`isCustomChart`) makes `compose.CustomChart` and is
  checked first, since a custom report's metrics may still carry a type;
  otherwise report metric types decide (Funnel/Gauge/Radar, else base
  `compose.Chart`).
- `custom-chart.js` — what the custom chart editor needs beyond lib/js:
  `customChartStarters`, the starter options (bar and line, stacked bar,
  grouped bar, horizontal sorted bar, stacked area, bar and line on two axes,
  scatter, pie, heatmap, funnel, radar, sunburst, calendar heatmap, sankey,
  treemap, gauge, radial bars, pictorial bar, bar race, theme river,
  candlestick, stage timeline, nightingale rose, tree, word cloud, network
  graph, chord diagram, bubble, parallel coordinates, box plot, violin, bar
  range, liquid fill, segmented ring), each built from report 1's actual columns and their
  labels, which it writes only where echarts cannot name a column itself (an
  axis name, a radar indicator) and leaving every series unnamed, and
  naming how many dimensions it needs, as `maxDimensions` how many it can
  show before rows draw over each other, and as `values` how many value
  columns it reads when more than one (the editor disables a starter outside
  those and says why); the bar race plays a timeline of `frames` over `values`
  with running totals, the liquid fill reads a `fraction` of its second value
  or of 100, and the add-on series (stage, word cloud, violin, bar range,
  liquid fill, segmented ring) are `"type": "custom"` series naming their
  `renderItem`; the heatmap, gauge and calendar leave their ranges to the data; series split by the second dimension come from the `series` shaper; `newCustomConfig`/`newCustomReport`/`newCustomDimension`, the
  shape a new chart, an added report and an empty dimension row start from; `customChartIssues`, every
  reason a custom chart cannot save, in the validator's `{ code, path }` shape;
  `customChartStarterFamilies` (the picker's groups, in order; each starter names its `family` and `docs`, its ECharts reference anchor, which `echartsOptionDocs` turns into a link), `starterPreview` and `thumbnailOption` (made-up rows a starter draws its template picture from — dates, records, frames, words or a level where one row per value would not show it — with as many metrics as it reads values, and an option cut down to a picture: no legend, tooltip, labels or axis text, no animation, a timeline standing on its first frame), `starterMisfit` (why a starter does not fit report 1's dimension count or its number of value columns, long or as a one-line chip, '' when it fits), `isUntouchedReport` (a report still as `newCustomReport` made it: no dimensions, only the count), `customChartColumnLabels` (every column a report's rows carry, in order, with what it holds in words: a field and its bucket, the record count, a function of a field), `customChartColumnLabelMap` (the same by column name) and `customChartFields` (a module's fields and system fields, the system ones under their translated labels, which the labels are read from); `orderRowsBySelectOptions`, a report's raw rows with each Select dimension in its field's option order (values it does not offer last) and every other dimension in the order its values first came; `customChartErrorText`, a code as the author reads it (the translated
  `chart.edit.custom.error.<code>`, else the validator's own message); and
  `parseCustomOption`. The `chart_building` skill carries every starter, its
  label, description and option over example columns, in a block generated
  from `customChartStarters` and the en locale; the skill spec fails when the
  two differ and rewrites the block with `HUMAN_UPDATE_DOCS=1`. Every starter passes the validator and draws its rows,
  which the spec checks against real echarts. The heatmap and gauge starters
  feed `data` through the `rows` shaper, since echarts reads their value by
  column position and ignores `encode` for it; the spec checks they draw the
  value column.
- `chart-color-schemes.js` — the instance's own chart palettes, as against the
  tables lib/js compiles in. Names the one setting they live in
  (`COLOR_SCHEMES_SETTING` = `ui.charts.colorSchemes`), which the server's chart
  colour scheme API writes, and `readColorSchemes`, which answers with a list
  whatever the setting holds or whether settings loaded at all.
  `colorSchemeOptions` builds the picker's list — the instance's own first,
  keeping a scheme's `projectID`, then every built-in family named
  `Family: Label (n colors)` by `builtinColorSchemes`.
  `isCustomScheme` names the substring lib/js selects a custom scheme by, and
  `newCustomScheme` mints an id carrying it.
- `script-events.js` — `scriptConstraintMatcher({ namespace, module })`: the
  trigger-constraint matcher a Corredor script event is dispatched with —
  namespace slug/name and module handle/name, the names the server's compose
  events match on — supplied by the dispatcher because a record's module
  carries no namespace here. `isScriptAbort(e)` recognises a script refusing
  the action (`Aborted`). `pageScriptResourceTypes(page)` /
  `pageFitsResourceType(page, resourceType)` say which trigger resources a
  page can hand a script (`compose:record` only on a record page), and
  `triggerCanApply(trigger, { namespace, module })` whether its constraints
  can ever match there; constraint chips come from lib/vue's
  `constraintChips`. The dispatcher supplies the namespace and module rather
  than reading them off the record, because a module knows its namespace only
  when the namespace store held it as the module was cached.
- `resource-translations.ts` — applies fetched resource-translation sets
  in-place onto modules/fields/pages/layouts/namespaces (`apply*Translations`).
  Owns the resource-ID string formats (`compose:module/{ns}/{mod}`,
  `compose:module-field/...`, `compose:page/...`, `compose:page-layout/...`,
  `compose:namespace/{ns}`) and the translation key names per entity.
  `moduleFieldKeyLabel`, `pageKeyLabel`, `chartKeyLabel` and
  `namespaceKeyLabel` name one of those keys for display, each returning `''`
  for a key outside its entity so the translator falls back to its own
  formatting. One mapper per resource rather than one that reads the key alone:
  `name` is both a module's key and a namespace's, and `meta.description` is
  both a namespace's and a layout's. Key names must match what
  the server's locale keys emit — a layout's title is `meta.title`, a page's is
  `title`, and the page never carried a `recordToolbar.*` key.

## When changing this

- Escaping in `record-filter.js` mirrors the server-side QL lexer + SQL LIKE
  semantics; changing it silently corrupts saved prefilters — extend the test
  first.
- The template-evaluation logic behind `evaluatePrefilter` (`${record.values.x}`,
  `${recordID}`, `${ownerID}`, `${userID}`, `${user.name}`) lives in
  `lib/js/src/compose/helpers/interpolate.ts`, not here — change semantics
  there, not by re-wrapping `eval`/`Function` locally.
- A block's `blockID` counts from 1 within its page (the server assures them per
  page), so it is unique only inside that page and the first block of every
  page is `1`. Per-block client state keys on `pageID` + `blockID` through
  `recordListFilterStorageKey` / `recordListPresetsStorageKey` /
  `recordListRecordStateStorageKey` (the existing-or-deleted choice, kept
  beside the filter so the stored filter stays a plain group array); keyed on
  `blockID` alone, the first record list of every page shares one filter and
  silently hides another module's records. The page builder passes
  `pageID: '0'` for its synthetic page.
- Translation resource-ID/key formats must match what the server's resource
  translation endpoints emit; they are shared with the Translator components.
- A custom colour scheme is recognised by `custom` appearing in its id, and the
  decision is lib/js's (`getColorschemeColors`), not this module's —
  `isCustomScheme` and `newCustomScheme` exist so the two cannot drift. An id
  minted without it is looked up in the built-in tables and found nowhere.
- The setting is written only by the server's chart colour scheme API, which
  checks who may change which scheme; the webapp never writes it whole.
