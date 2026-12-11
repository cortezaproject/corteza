# Compose gotchas

Traps in compose namespaces, modules, records, pages, blocks and charts.

## Records

### A record value has two empty states

Never set means no value row (`Field IS NULL`); set then cleared means a row holding `''`. `(Field != '')` is the "has a value" test, and only text-column kinds (String, Email, Url, Select) tolerate `= ''` — on Number, Bool, DateTime, User, Record and File it is a Postgres error (`getFieldFilter` in `sections/compose/lib/record-filter.js` keeps the allowlist). In expressions `isEmpty()` is the only correct test. The organizer's "Ungrouped" column lists `IS NULL` while the server's `organize` writes `''`, so a card dropped there is in no column on reload.

### Record save errors arrive on HTTP 200

Failures come in the body of a 200: validation as `{error:{message:"2 issue(s) found", details:[{kind,message,meta:{field}}]}}`, the rest as `{error:{message, meta, stack}}`. `{{value}}` in `duplicateValue` is filled client-side from `detail.meta.value` (`detailMessage()` in `sections/compose/lib/record-errors.js`). Non-strict duplicate warnings ride a successful save in `valueErrors`. Some upload failures are plain text (`apiError()`), and the server sniffs content, so a text file named `.png` passes the client and is refused.

### Value expressions and formatters

`RecordPreparer` (`compose/service/record.go`) runs sanitizer → value expression → sanitizer → validator → `GetClean` → kind normalisation, so computed values are validated and unique-checked like any other; the scope holds fields by name plus `new` and `old` (`old` is an empty record on create). `options.isUnique` compares across the whole module, including records the saver cannot read. Formatters never reach storage: `formatter.Display` adds `formatted` beside `values` in the REST payload, and filters, exports, dedup, automation and MCP tools see the stored value; to change what is stored, write a sanitizer.

### Which record values reach the client as raw HTML

A String value is sanitized by the server on every read (`RunXSS`, bluemonday), unless the field sets `sanitizeXSS: false`; a rich-text field always is. No other kind is: a Url value passes `vUrl` with markup in its path (`https://a.example/<img src=x onerror=…>`). To reproduce an HTML-injection bug in the webapp, use a Url field or a String field with sanitization off; a default String field comes back already stripped.

### Stale checks and protected fields

`isStale` (`compose/service/service.go`, same copy in system and automation) runs only when the update carries `updatedAt`; a never-updated resource is matched against its `createdAt`, so a client that wants the check sends `updatedAt ?? createdAt`. Values of fields the caller may not update are silently kept from the stored record — check by reading back.

### What a save, a bulk patch and an import leave alone

An update is the whole record: a value it leaves out is cleared, unless the caller cannot both read and update that field, and then it keeps its stored value (`procUpdate`'s `Merge`). An update without `ownedBy` keeps the owner; a create without one is the caller's. A bulk patch, delete or undelete naming `recordID`s fails, changing none, when one is unreadable (not found) or not updatable, deletable or undeletable (`namedAllowed`). Record rows are written through the DAL's own connection, outside the `store.Tx` that `BulkModifyByFilter` opens, so a refusal later in a batch (a duplicate, a before-script) leaves the rows before it written. A CSV import (`record/import`) takes create on the module; each row is checked like a save, and an updated row (an `id` column mapped) changes only the columns the import maps. `onError` is `SKIP` or `FAIL`, upper case: anything else fails the run on the first refused row. Envoy imports that pass no `RecordDatasource.Access` (package import, fixtures) write unchecked.

### Record queries are checked against field read access

`Search`, `FindN`, the automation iterator and export refuse a filter or sort naming a field the caller cannot read (`record_field_access.go`), matching case-insensitively because the DAL resolves identifiers that way; test a restriction with the upper-case spelling too. A block prefilter on such a field errors for those users. Export leaves unreadable values out.

### Query language

`\` escapes in literals (`'Urza\'s Saga'`); the SQL habit `''` closes the literal and matches nothing. Double quotes are not string delimiters. `'Blue' IN color` tests a multi-value field; on a multi-value field `=`, sort and a value list compare the first value only, and report grouping expands values (a doughnut double-counts). A dotted path through a Record or User field (`account.industry = 'Tech'`, `ownedBy.email = …`) is rewritten by `compose/service/record_refs.go` in `Search`, `FindN` and `Report`: one level, capped at 200 matches, refused when the caller cannot read the target field; `expand=` on the list returns the values as `response.expanded`.

### Fields: multi-value flips and retyping

Values are JSON arrays even for single fields, so `isMulti: true` reads old rows without migration. A field's name and kind are locked by field ID while the module has records (`renamedOrRetypedField`); to retype, back up values, save the module without the field, add a new one with the same name (ID 0), rewrite every record. `isUniqueMultiValue` with Select `multiple` makes selected options vanish and impossible to untick. `ModuleField` in lib/js keeps only option keys its kind class names, so an unknown server option is dropped on the next webapp save; `Record.cleanValues` is never filled.

### Creating a record needs update on each field written

Creating a record needs `record.value.update` on each field written (`corteza::compose:module-field/<ns>/<mod>/*`), not just `record.create` on the module. Without it the service says only `invalid record value input`; the per-field `updateDenied` set is wrapped in the error (`errors.As(err, &*RecordValueErrorSet)`, see `withValueIssues` in `compose/agentic/record_handler.go`).

### A field's name is a handle

A module field's `name` is a handle (`pkg/handle`: a letter first, two characters at least), so a field named `f` fails the module create with a bare `invalid handle` that names neither the field nor the module.

### Organize writes a position, not an index

`record.Organize` writes the moved record's position and renumbers siblings from `position + 1`; read siblings back after a move rather than trusting an optimistic list.

## Pages and blocks

### Block `options.fields` has two shapes

`["title", "qty"]` (what the unify pickers write) or `[{ "name": "title" }]` (`pagebuild.py`, envoy fixtures, Corteza). Touching a picker rewrites to names; the server never normalises. Read `options.fields`, `editFields`, `inlineEditFields`, `searchableFields` with `f.name ?? f`.

### A block keeps only the option keys its class declares

The builder commits a block through `compose.PageBlockMaker`, and a subclass's `options = cloneDefaults()` field initializer runs after the base constructor's merge, so any key the kind's class does not declare is dropped on save — a shared control (Magnify on AgentChat/ChatbotInbox) or a key only the server schema lists included. An empty array guarded by `.length` in `applyOptions` reverts to the default. Probe a class with `npx tsx` in `lib/js` before trusting a saved option.

### A block's option defaults are its class's, not its component's

The page views (`Pages/View.vue`, `Pages/RecordView.vue`) and the builder hand a block to its component through `compose.PageBlockMaker`, so the options arrive already filled from the defaults in `lib/js/src/compose/types/page-block/<kind>.ts`: a fallback written in the block's `.vue` or its configurator only ever runs in a unit test that mounts a plain object. The builder also saves what the class filled in, so a default becomes a stored value on the block's first save and a later change of default does not reach that block.

**How to apply:** change a default in the class, keep the component's fallback equal to it, and check the change on a page whose block stores no such key (one built through the API or `pagebuild.py`).

### Page layouts never adopt blocks

`createPrimaryLayout` gives a new page a layout from its blocks; a block added later renders nowhere until its `{blockID, xywh}` is appended to the layout (`pagebuild.py` `sync_layout` does on every run, appending new blocks; a plain REST page POST does not). A one-block page hides the gap. Layout and page POSTs are full replaces — GET, mutate, POST the whole object. One record page per module.

### Conditional visibility is one all-or-nothing batch

Layout `config.visibility`, block `meta.visibility` and RecordBlock `options.fieldConditions` POST one batch to `/system/expressions/evaluate`, which fails whole if any expression fails: layouts and blocks then read every expression `false`. An unknown one-level key is `false`, a two-level miss errors; `"false"` is truthy; `screen.*` is captured once per load. Clear-on-hide writes to the shared cached record, emptying the field in every block showing it.

### `pageReorder` errors for nested parents

The generated `ComposePageFilter` filters `parent_id`, a column `compose_page` does not have (it is `self_id`), so `store.ReorderComposePages` errors for any nested parent. Reorder nested pages by updating `weight` (and `selfID` to reparent).

### Opening a namespace takes four searches

`views/Namespace/View.vue` preloads modules, pages, charts and layouts in one `Promise.all`, needing `modules.search`, `pages.search`, `charts.search` and `namespaces.search`. One refused list rejects the batch and the page shows "Invalid configuration" while the sidebar lists it. `authenticated` is denied all four; a project role grants them (Build › Permissions › App access).

### Corteza is the regression oracle

@Human ports Corteza's vue2 compose (`client/web/compose/src/components/PageBlocks/<Kind>Base.vue`); stored block options are shared, so an option Corteza wrote must keep working. When a block behaves oddly, diff `Blocks/<Kind>Block.vue` against it. An option still using Bootstrap vocabulary (`pills`, `variant`, `b-*`) whose class is defined nowhere in unify or lib/vue is inert.

## Charts

### Data the chart reads

The record report puts records with no dimension value in their own row with `dimension_0: null` and null aggregates, distinct from `0`; handle `null` and guard folds with `Number.isFinite(parseFloat(v))`. Dimension columns are labelled before shapers run, so a pivot over a Select names columns `Hardware`, not `hardware`; split series with `{"as":"series"}`. An unknown colour scheme name silently renders the default palette; only the MCP chart tools refuse it, and valid keys are in `lib/js/src/shared/types/chart/colorschemes/tableau.ts`.

### echarts traps

- A series with an explicit `encode` and no `name` is named `series\u00000` (drawn blank), whatever `displayName` its dataset columns carry; echarts names it from a column only through `encode.seriesName`, which `withSeriesNames` fills. Over object rows (every report dataset) a multi-column tooltip prints values without column names, `displayName` or not.
- A heatmap reads its value from the third data column and a gauge from the first, ignoring `encode`; check `chart.getModel().getSeriesByIndex(0).getData()`, not that marks drew.
- A sankey with a cycle throws and draws nothing; two blank dimension columns label alike and make a self-loop.
- A line coloured by a piecewise `visualMap` needs every piece bounded on both ends, or `getVisualGradient` throws.
- A `setOption` from a `rendered` handler is refused silently; defer it (`scheduleFitLabels`).
- vue-echarts 8 puts a shrunken `color` array into `replaceMerge` and echarts throws; `CChart.vue` pins `replaceMerge` to `series`, `xAxis`, `yAxis`. Its exposed `setOption` is a no-op without `manual-update`; use `getInstanceByDom(el)`.
- A canvas font with family `inherit` falls back to `10px sans-serif`, and echarts 6 hard-codes `fontSize: 12`; size explicitly (`chartFontSize`). Measure drawn text by hooking `fillText`, not `getOption()`.
- A `"type": "custom"` series without axes needs `"coordinateSystem": "none"`, or echarts throws `xAxis "0" not found`. Text a custom series draws itself takes no theme: give its colour in `itemPayload` (`withThemeText`).
- The `@echarts-x` custom series are demo code: read the source before offering one. Their `barRange` printed every label with `℃` in `#333`, their `violin` drew density only for values 0 to 10, and `segmentedDoughnut` prints `{c}` raw. `barRange` and `violin` are ours (`lib/vue/.../chart/customSeries.ts`); a word cloud lays out on a canvas, so jsdom tests cannot draw it.

### A page block's ID is only unique within its page

The server numbers blocks 1, 2, 3… per page (`server/compose/service/page.go`, create and update), so block `2` exists on every page. Anything keyed by block ID alone — browser storage, a DOM id, a cache — collides across pages.

**How to apply:** key by page ID and block ID together; an unsaved block is `0`/NoID and has neither.

## Namespaces and builder resources

### A generated Update loads by ID alone

The generated module, page, chart and page-layout `Update` (`compose/service/*.gen.go`) loads the row by ID and copies `NamespaceID` (and a layout's `PageID`) from the request path. The lookup's namespace check does not run on it, so each hand-written `onUpdate` refuses a path that names another namespace or page; a new resource on that template needs the same line. Translation lists (`…/translation`) load through the locale service, which checks nothing, so the REST handler looks the item up first. A namespace export carries role rules only for a holder of compose `grant`, the right that reading rules takes everywhere else.

### Envoy YAML reads a module's config in lowercase keys

A module's `config:` in an envoy YAML fixture is decoded by yaml.v3 straight into `types.Module`, whose config structs carry only `json` tags, so a key matches the lowercased Go field name: `recordrevisions:`, not `recordRevisions:`. A camel-case key is dropped without an error and the module imports with the default. The rule for every other envoy key is in server.md (a camelCase key is read only through an alias).

**How to apply:** write config keys lowercase in fixtures under `server/tests/envoy/testdata/`, and assert the setting landed before testing what it drives.

### A namespace import checks what it writes outside compose

`ImportCheck` and `ImportRun` call `checkImportRights` (`compose/service/namespace_import_rights.go`) on the baked nodes, before anything is encoded: a system or automation resource needs update on the stored one it replaces (an application's `source` also `source.manage`), or its component's `<kind>.create`; a rule needs compose `grant` and a path whose every segment is a compose node of the same file. Clone and drafts reach `envoyRun` without it. Before encode a rule's `Resource` still holds handles, and its `Path.N` references point at the nodes they name, so that is where the path is judged. In a YAML fixture, rules on named resources go in the flat top-level form, `allow: { role: { "corteza::compose:namespace/slug": [read] } }`; the nested form under a resource takes `role: op`, one op per role, and a list there decodes to a rule with an empty operation.

**How to apply:** a test that imports rules creates its role with a unique handle; two tests sharing a handle resolve each other's role.

### A read-only role sees records without their values

A role holding `read` and `records.search` on a module but no `record.value.read` on its fields (`corteza::compose:module-field/<ns>/*/*`) gets the records with no values: a lookup comes back with the right count and empty `refs`, as if nothing were referenced. Grant the field read too when checking what a reader sees (a role's link or status rules in a chat view).
