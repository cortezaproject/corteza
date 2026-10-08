# Compose gotchas

Facts about compose namespaces, modules, records, pages, blocks and charts that the code does not make obvious.

## Block `options.fields` has two shapes

A page block's `options.fields` is either `["title", "qty"]` (what the unify field pickers write: `CFieldPicker` emits names and `RecordConfigurator`/`RecordListConfigurator` `onFieldPickerUpdate` pass them straight on) or `[{ "name": "title" }]` (pages from `dev/agent/pagebuild.py`, envoy fixtures, the vue2-era compose). Touching a block's picker rewrites it to the name shape; the server never normalises.

**Why:** a reader assuming objects passes review and fails only on blocks whose picker was used (issue #41: the page builder's required-field guard refused every save).

**How to apply:** read `options.fields`, `editFields`, `inlineEditFields`, `searchableFields` with `f.name ?? f`; don't change the writers.

## Conditional visibility is one all-or-nothing batch

Layout `config.visibility`, block `meta.visibility` (both `usePageVisibility.ts`) and RecordBlock `options.fieldConditions` all POST `/system/expressions/evaluate`. `Evaluate` in `server/system/service/expression.go` returns `nil, err` if any expression fails, so one typo fails every expression in the request. Layouts and blocks then fail closed: every expression reads `false`, and a page with layouts but no match shows a warning and leaves. Field conditions keep their previous answer or show the field.

Evaluation: an unknown one-level key is `false`, a two-level miss (`record.values.x.y`) errors; `record.values.x == ""` is false for a never-set field but true for a cleared one, so `isEmpty()` is the only correct emptiness test. Results are not coerced: `"false"` is truthy. `screen.*` is captured once per page load. Clear-on-hide (per-condition `clearOnHide` OR block `clearConditionalFieldsOnHide`) runs only in edit/create mode and writes to the shared cached record, so it empties the field in every block showing it.

## Organize places the moved record at the requested position

`record.Organize` (`server/compose/service/record.go`) writes the moved record's position field to `position`, then renumbers records matching `filter AND posField >= position AND recordID != <id>` from `position + 1`. The client's `positionFor` in `RecordOrganizerBlock.vue` sends one past the card it was dropped behind (Corteza's `calcNewPosition`).

**How to apply:** a stored position is a sort key, not a list index; read siblings back from the server after a move rather than trusting an optimistic list.

## Page layouts: server-made, never adopting, fully replaced

`createPrimaryLayout` (`server/compose/service/page.go`) gives every new page a layout seeded from its blocks, in the page-create transaction. A layout never adopts a page's existing blocks: a block added later to `page.blocks` renders nowhere until its `{blockID, xywh}` is appended to the layout (`pagebuild.py` `sync_layout` does this; a plain REST page POST does not). A one-block page hides the gap because Grid takes its single-block path. List layouts with `GET /compose/namespace/{ns}/page-layout?pageID={id}` (no trailing slash).

Layout and page POSTs are full replaces: a partial body blanks handle, `meta.title`, `config` and `blocks`. GET, mutate, POST the whole object. One record page per module: a second fails `uniqueCheck` with `recordPageNotUnique`. `pagebuild.py` does not send a block's `description`; set it with a follow-up page POST.

## `pageReorder` errors for nested parents

The generated `ComposePageFilter` (`server/store/adapters/rdbms/filters.gen.go`) appends `parent_id = ParentID` when `ParentID > 0`, but `compose_page` has no `parent_id` column (it is `self_id`). The custom `f.ComposePage` in `filter.go` calls the generated filter first and only then adds `self_id`, so `store.ReorderComposePages` errors for any nested parent. Root reorder works (it sets `Root`).

**How to apply:** reorder nested pages via page update with a changed `weight` (and `selfID` to reparent); the update path honours both.

## Record save errors arrive on HTTP 200

Compose record endpoints put failures in the body of a 200: validation as `{error:{message:"2 issue(s) found", details:[{kind,message,meta:{field,id}}]}}`, everything else as `{error:{message, meta:{resource,type}, stack}}`. The summary is only a count; `details[].meta.field` names the field. `{{value}}` in `duplicateValue` is never substituted server-side; the fill is in `detail.meta.value` and `detailMessage()` in `client/web/unify/src/sections/compose/lib/record-errors.js` interpolates it.

Non-strict duplicate warnings ride a successful save in `valueErrors` (`compose.Record` copies them). A value-expression field has no editor, so its complaint belongs in the alert, not inline. Attachment uploads bypass `stdResolve`; read the body with `apiError()` (same file) — some upload failures are plain text. The server sniffs content (`extractMimetype`), so a text file named `.png` passes the client and is refused.

## A record value has two empty states

Never set means no value row (`Field IS NULL`); set then cleared means a row holding `''`, which counts as NOT NULL. `(Field != '')` alone is the correct "has a value" test. Only text-column kinds (String, Email, Url, Select) tolerate `= ''`; Number, Bool, DateTime, User, Record and File are typed columns where `= ''` is a hard postgres error. `getFieldFilter` in `sections/compose/lib/record-filter.js` keeps that list as an allowlist. Geometry cannot be queried at all.

The organizer disagrees with itself: its ungrouped column lists with `IS NULL`, while the server's `organize` writes `''` for an empty group, so a card dropped into "Ungrouped" is in no column on reload.

**How to apply:** test empty kind-aware; fix the ungrouped case on the server by clearing the value.

## The record report returns null for the no-value group

`GET .../module/{mod}/record/report` puts records with no dimension value in their own row with `dimension_0: null` and null aggregates (`recordReportCorrectTypes` in `server/compose/service/record.go`), distinct from records holding `0`.

**Why:** chart `skipMissing` and the dimension's `default` label (`pickLabel` in `lib/js/src/compose/types/chart/base.ts`) depend on that distinction.

**How to apply:** handle `null` in dimension and metric slots; never pass metrics through the dimension default; guard numeric folds with `Number.isFinite(parseFloat(v))` (`isNaN(null)` is false). Check `ChartBlock`, `MetricBlock`, `page-block/progress.ts`.

## Value expressions run through the full record pipeline

`RecordPreparer` (`server/compose/service/record.go`) runs sanitizer → `values.Expression` → sanitizer again → validator → `GetClean` → kind normalisation (`formatter.Run`: Bool to `1`/empty, DateTime to its internal layout), so computed values are sanitized (refs resolved), validated, required-checked and unique-checked like any other. The scope (`ValueExprScope` in `values/expr.go`) holds each field by name plus `new` and `old`; on create `old` is an empty record of the module. `options.isUnique` compares the typed value across the whole module, including records the saver cannot read, and skips multi-value fields (those use `isUniqueMultiValue`). Build › Data Layer sets `isUnique` for an exact match and a strict one-constraint `recordDeDup` rule for the other modes; lib/js keeps `isUnique` through `Module.clone()` (it used to drop it, so any webapp save cleared it).

## Formatters only change what is shown

A field's `expressions.formatters` never reach storage: `formatter.Display` runs them when the REST record payload is built (`makePayload`/`makeBulkPayload` in `compose/rest/record.go`) and returns `formatted: {field: [shown…]}` beside the stored `values`. Filters, exports, dedup, automation and the MCP record tools see the stored value. In the webapp `Record.shownValue(name)` gives the formatted value while the value is the one the server formatted, and the String, Email, Url, Number and Select viewers use it (`viewers/shown.js`); editors read `values`.

**Why:** run before storage, a formatter rewrote the data after validation — `ES` stored as `es`, and an uppercase formatter on a Select refused every save because `TECHNOLOGY` is not an option.

**How to apply:** to change what is stored, write a sanitizer; a viewer that should honour formatters reads through `shownValues(record, field)` and still links or looks up options by `raw`.

## An unknown chart colour scheme is silent

`getColorschemeColors` (`lib/js/src/shared/types/chart/helper.ts`) falls back to the default palette when a name resolves to nothing, so a misspelt scheme renders without error in the wrong colours. The MCP `compose_chart_create`/`_update` refuse an unknown name (`server/compose/agentic/chart_color_scheme.go`); REST, `pagebuild.py` and envoy do not. Valid keys are those in `lib/js/src/shared/types/chart/colorschemes/tableau.ts`; near-misses bite (`ClassicOrangeBlue13` exists, `ClassicOrangeBlue7` does not, `OrangeBlue7` does).

**How to apply:** grep the key before using it outside the MCP.

## Aggregate at read time, not in a stored rollup

A rollup stored on a parent record has nothing to keep it true: the TAQ construct library has no aggregate function and a value expression sees only its own record. A Chart with `{"aggregate":"SUM"}` over the child module is always live, and a Record-ref dimension renders the parent's label, so no denormalised name field is needed. A Metric block does the same for one number. Value expressions suit within-record derivations (`quantity > owned ? quantity - owned : 0`).

## Query literals escape with a backslash

`TokenConsumerString.Consume` (`server/pkg/ql/token_consumers.go`) treats `\` as the escape: `name = 'Urza\'s Saga'`. The SQL habit `'Urza''s Saga'` closes the literal and matches nothing, with no error. Double quotes are not string delimiters (`illegal token`). `IN` tests membership in a multi-value field (`'Blue' IN color`, the order `getFieldFilter` writes), or a field against a value list (`stage IN ('open', 'won')`; a multi-value field compares its first value, as with `=`). Both `x BETWEEN a AND b` and the webapp's `(x BETWEEN a b)` parse to `between(x, a, b)`. No subqueries or joins; a dotted path is rewritten before SQL by the record service (`server/compose/service/record_refs.go`) in `Search`, `FindN` and `Report`, so REST lists, charts and the agent tools all take it: `account.industry = 'Tech'` (or LIKE) through a Record field becomes one `field IN ('id', …)` list over the matching target IDs, or an OR-chain of `'id' IN field` on a multi-value field (where a list compares only the first value) — the IN list costs about the same at 1 or 175 IDs, the OR-chain about 4 ms per ID per 10k rows; `ownedBy.email = '…'` / `.handle` through a User or system user field, `=` only. Capped at 200 matches, one level deep, and refused when the caller cannot read the target field. On SQLite (the service tests) `'id' IN multiField` never matches a literal, so multi-value paths are verified on Postgres. The list endpoint's `expand=account.industry,ownedBy.email` returns the values behind each path as `response.expanded` (record ID → path → raw values), one search per referenced module plus one user lookup per page.

## Corteza is the regression oracle

Human is a port of Corteza; the vue2 original is the Corteza checkout (path per machine). Block sources there are `client/web/compose/src/components/PageBlocks/<Kind>Base.vue`, shared types `lib/js/src/compose/types/`. Stored block options are shared, so an option Corteza wrote must keep working in Human.

The Bootstrap tell: Corteza was BootstrapVue, Human is Tailwind + PrimeVue. Where an option keeps Bootstrap vocabulary (`tabs`/`pills`/`justified`, a `variant`, `b-*`), grep the class across `client/web/unify/src` and `lib/vue/src`; written but never defined means inert.

**How to apply:** when a compose block behaves oddly, diff Human's `Blocks/<Kind>Block.vue` against Corteza's `<Kind>Base.vue` before theorising.

## Canvas fonts in echarts

A canvas rejects a font string whose family is `inherit` or empty whole, size included, and draws `10px sans-serif`; `ChartRenderer` passes `getComputedStyle(document.body).fontFamily` (PrimeVue defines no `--p-font-family`). echarts 6 hard-codes `fontSize: 12` on axis labels, legends and gauge text, so size each explicitly (`chartFontSize` in `lib/js/src/compose/types/chart/util.ts`). To measure what was drawn, hook `CanvasRenderingContext2D.prototype.fillText` in a playwright init script; `getOption()` shows only what was asked. vue-echarts 8's exposed `setOption` is a no-op without `manual-update`; use `getInstanceByDom(el)` from `echarts/core`. A radar's default radius is `'50%'`.

## vue-echarts puts the colour array in `replaceMerge`

vue-echarts 8 treats every top-level array that shrank as a component list, so a palette switch to fewer colours put `color` into `replaceMerge`; echarts throws `"color" is not valid component main type`, then `setOption should not be called during main process`. `CChart.vue` (`lib/vue/src/components/chart/`) pins `replaceMerge` to `series`, `xAxis`, `yAxis`.

**How to apply:** keep that explicit list when touching `CChart`; add a new component array to it rather than dropping it.

## A setOption from a `rendered` handler is refused

echarts can emit `rendered` from inside its own `setOption` (a `notMerge` rebuild flushes there), and a second `setOption` in that handler is refused with `setOption should not be called during main process`, silently dropping the patch. `ChartRenderer`'s label fitting runs on a microtask (`scheduleFitLabels`) for this.

**How to apply:** defer any `setOption` made in response to `rendered`; a "before" screenshot taken on code without the deferral shows charts as if no patch were applied.

## A sankey refuses a cycle, and blank labels make one

echarts throws `Sankey is a DAG, the original data has cycle!` as an uncaught page error, and the block draws nothing. In a custom chart two blank dimension columns both label as the translated "empty" value, so one row becomes a self-loop; the `links` shaper drops those, but two columns sharing real values can still close a cycle.

**How to apply:** check a sankey against data with blanks in both columns, through `verify-ui.mjs`, which reports the page error.

## A chart that draws marks may still draw the wrong column

A heatmap (cartesian or calendar) takes its value from its third data column and a gauge from its first, ignoring `encode` for it; a `visualMap` colours by the last column unless `dimension` names one. Bound through `encode` over report rows they render cells, labels `-` and the wrong number, with no error, and an SSR check that counts paths passes them.

**How to apply:** check what a series reads, not that it drew: `chart.getModel().getSeriesByIndex(0).getData()` and `data.get(data.dimensions[i], row)`; feed position-reading series through the `rows` shaper.

## A line's piecewise visual map needs every piece bounded

echarts 6 throws `Cannot read properties of undefined (reading 'coord')` from `getVisualGradient` when a line series is coloured by a piecewise `visualMap` whose pieces are open-ended (`{lte: 20000}`, `{gt: 20000}`); the block shows the renderer's error in place of the chart. Raw echarts does it too, not only `CustomChart.makeOptions`. Bounded pieces (`{gte: 0, lte: 20000}`, `{gt: 20000, lte: 1e9}`) draw.

**How to apply:** give both ends to every piece on a line's visual map. A chart's option is easiest to bisect under vitest with the SVG renderer (as `custom-chart.test.js` does); `console.log` is swallowed there, so write findings to a file.

## A pivot's columns are labels, not stored values

The webapp labels dimension columns before shapers run, so a `pivot` over a Select dimension names its columns `Hardware`, not `hardware`. A series encoding `y: "hardware"` names no column, and echarts falls back to the first value column without an error: every series draws the same numbers. The `series` shaper writes the series from the split values itself.

**How to apply:** for series split by a dimension, use `{"as":"series"}`; to check an option drew what it meant, compare each series' `encode` names against `getOption().dataset[i].dimensions` in the browser.

## A required flag in `rest.yaml` is enforced only by the generated JS client

The Go request parser accepts an absent parameter whatever `required` says, so an API call or MCP tool works while the webapp throws `field <name> is empty` from `lib/js/src/api-clients/`. The record report's `dimensions` was one, and a dimensionless chart failed only in the browser.

**How to apply:** when the server handles a parameter's absence, mark it `required: false` and regenerate (`make -C server codegen-legacy`, then `pnpm codegen` in lib/js; prettier the regenerated `server/docs/*.yaml`).

## Multi-value flips, retyping and select display

Values live as JSON arrays even for single fields (`{"color":["Blue"]}`), so setting `isMulti: true` reads old rows without migration. On a multi-value field, `field = 'X'` and sorting use the first value only, and report grouping expands values, so a doughnut double-counts rows with several. A stored field's name and kind are locked by field ID while the module has records (`renamedOrRetypedField` in `server/compose/service/module.go`); to retype, back up values, save the module without the field, save again with a new field of the same name (ID 0), rewrite every record.

Select `selectType: multiple` is one MultiSelect (a set); `each` is one dropdown per value (repeats, ordered). `displayType: badge` with option `style` colours `#RRGGBBAA`; `multiDelimiter` `'\n'` stacks badges. Don't combine `isUniqueMultiValue` with `multiple`: selected options vanish from the list and cannot be unticked.

### Record queries are checked against field read access

`Search`, `FindN`, the automation record iterator and export refuse a filter or sort that names a field the caller cannot read (`server/compose/service/record_field_access.go`), matching the name case-insensitively because the DAL resolves identifiers that way (`strings.EqualFold`, `pkg/dal/model.go`). A block prefilter or presort on such a field therefore errors for users who cannot read it. Export also leaves out unreadable values and records; fields loaded with an envoy module may carry no namespace ID, and the permission check needs it set first (`compose/envoy/record_datasource.go`).

**How to apply:** a test of a query restriction must try the upper-case spelling; an exact-name check passes `SALARY > 1`.

## Opening a namespace takes four searches

`views/Namespace/View.vue` preloads modules, pages, charts and layouts with one `Promise.all`; the lists need `modules.search`, `pages.search` and `charts.search` on the namespace (layouts by namespace need no search op), and finding the namespace by slug needs `namespaces.search` on `corteza::compose/`. One refused list rejects the batch before the pages arrive, so the page view reads an empty store and shows "Invalid configuration" while the sidebar lists the page. The authenticated role is denied all four, so a project role has to grant them (Build › Permissions › App access does).

## A record update with updatedAt = createdAt is refused as stale

`isStale` (`compose/service/service.go`) treats a never-updated record's `updatedAt` sent as its `createdAt` as stale ("modified by someone else"); with no `updatedAt` at all it skips the check. Values of fields the caller may not update are kept from the stored record without an error (`record.go`, `Values.Merge`).

**How to apply:** send `updatedAt` only when the record has one; check a protected field by reading it back, not by expecting an error.
