---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on:
  - lib/js
touched-by:
  - client/web/unify
  - client/web/chatbot-widget
tests:
  - lib/vue/src/directives/tooltip.test.ts
  - lib/vue/src/components/chat-views
  - client/web/unify/e2e/sections/assistant/assistant-views.spec.ts
---

# lib/vue — @planetcrust/human-vue

## Intention

The shared Vue 3 library for all @Human web apps: components, composables,
Pinia stores, and app-bootstrap plugins that must behave identically across
apps. Consumed as source (`main: src/index.ts`), no build step.

## Core invariant

Dependency is strictly one-way: apps import from lib/vue; lib/vue NEVER
imports from any app. Anything app-specific reaches components via props,
provide/inject (`$SystemAPI`, `$ComposeAPI`, `$Auth`, `$Settings`, `$toast`,
...), or translation objects — never via direct app imports.

## Map of src/

- `components/` — shared components (see its own intent docs)
- `components/editor/` — `CEditorSections`, the section-card editor: a rail
  that names and jumps to each section, sitting in the left margin beside the
  card column (the `CViewContainer` list width) only when the stack is wide
  enough, hidden otherwise, and no taller than the visible page, scrolling on
  its own past that; with `fill` or a toolbar it fills a fixed-height
  page and scrolls rail, cards and page padding together, the toolbar sticky
  above the cards and level with the rail; a card jumped to lands below the
  toolbar whatever its height, and the section in view has its title in the
  primary colour on both the rail and its card. Each section is a
  `CEditorSection`: a `CPanel` that also registers its rail entry; a
  `CEditorSectionAnchor` lists any other block (a grid's rows) the same way,
  with its title, icon and rail heading. Given `views`, the rail adds
  an Operate group under the sections' Configure group, each entry swapping
  the cards and toolbar for its `view-<id>` slot (`v-model:view`, null for
  the sections). The rail then always shows: from a 1000px stack the rail
  sits at the page position it would have on a stack as wide as this one plus
  `aside` (the px width of the page's own column right of it, a preview or a
  chat), so it lines up with every other section editor, and the cards fill
  the room right of it up to 1296px; below 1000px a wrapping row above
  full-width cards, pinned with the toolbar pinned under it, so a card jumped
  to lands below both; on a phone (a viewport under 640px) that row is one
  line that scrolls sideways to keep the current entry in view, shadowing an
  edge only while entries lie past it. `CEditorAside` is that column right of the stack: docked,
  it is drawn by the classes it is given; not docked, the same element is a
  drawer from the right over a scrim, opened by `v-model:open` and closed by
  its close button, Escape or the scrim, its content mounted throughout. Beside it, `CSaveConflictDialog`: the one view of a `useSaveConflict` conflict (Keep editing / Overwrite with mine / Reload), mounted by every screen whose save carries an `updatedAt` stamp. And `CConsequencesDialog`: what a module save or delete costs, per dropped field, removed Select option, or for the module — records holding values (on a draft, the live version's too), and each configuration using it once with its places, Fix by hand or May use it; values go only by an explicit choice (a Drop/Keep choice when the save can keep the field, a checkbox otherwise), and remaining uses ask once more in place. A removed option's records Move to a kept option, Clear, or Keep the option when the save can; a move loses nothing and is not marked destructive. Uses the server marks `fixable` (a list entry in something the person may update) add one checkbox to take the dropped fields out of those lists; ticked, they read Fixed for you and no longer count as broken. Each configuration's name links, in a new tab, to where `linkOf` says it is edited; the screen supplies the routes, and a use with none stays plain. Confirm hands back the fields kept, the options kept, where each removed option's values go, and `fix` when the checkbox was offered.
- `components/page/` — `CPageHeader`, the card a screen opens with: an icon tile (muted, or solid in `hue`; a `resource` gives its kind's glyph; `bare` draws the glyph alone, for an item that picked an icon and no colour), the title and a one-line description, `#actions` at its right (wrapping below the title when it would get too narrow), and the `#toolbar` bands under them, each drawing its own top hairline; a `back` label puts an arrow before the tile that emits `back`, for an item opened from a list; the project panes' section and item headers (PaneHeader, PanelHeader) are two; a list's content follows it as a separate card or as cards on the page
- `components/dialog/` — `CDialog`, the dialog shell: a modal titled by `title` at one of five widths (`dialogSizes.ts`: `sm` 32rem, `md` 42rem, `lg` 56rem, `xl` 72rem, never wider than 95% of the screen; `full` 90vw × 90vh), or `fit`, as wide as its content from 32rem up to 95% of the screen each way. It cannot be dragged, nor can the app's one `ConfirmDialog`. Everything else — v-model:visible, `@hide`, `pt`, `closable`, the `#header` and `#footer` slots, the footer of small buttons with cancel before the primary action — passes through to PrimeVue's Dialog.
- `components/webcam/` — `CWebcamDialog`, the camera dialog: opens the rear camera first (any camera where there is none), Switch camera when the device has more than one, each Capture adds a thumbnail that can be dropped, and Add hands the kept photos over as `image/jpeg` files (one kept on a single-file input). The camera is released whenever the dialog closes. `capture.ts` holds the constraints and frame-to-file helpers.
- `components/card/` — `CPanel`, a titled card of related content: a header strip (optional icon tile, title, one-line description, `#actions`), a hairline, then a body whose children stack with a gap; untitled it is just the card, `flush` runs a table or tabs edge to edge, `fill` stretches it to its container's height with the body as a column; `CCard` (one item in a grid) and `CCardGrid`; `CIconTile`, the icon tile alone in its hue (`solid` or `soft`, `md` or `sm`), for a page or dialog heading that keeps its own structure; `CEntityLabel`, how a thing is named in a row, card, banner or menu — a `CIconTile`, a title and an optional caption, `md` for a card header and `sm` for a row — which `CCard` draws its header with; `CFileList`, files as one bordered list of `sm` labels, as wide as its longest name needs from 18rem up to 40rem and never wider than its column (`fill` its column's whole width, `compact` never under 16rem), a name wrapping between words, never letter by letter, — the file family's soft tile from `utils/files.ts` (or the picture itself), the whole name in medium weight, type and size — with each place's own actions at a row's end; a row whose file opens opens from a click anywhere on it but its actions, and no name is ever underlined; the one way a list of files is drawn; `CFileViewer`, one file opened in place: a picture fitted to the screen (a click shows it at 100%, a drag looks around), a PDF in the browser's own viewer, Open in new tab and Download at the foot, the one way an attached picture or PDF is opened; `CAttachments`, attached files as messaging shows them — pictures in their own shape (one inside 320 × 240, more as 128 px squares two to a row), every other file a `CFileList` row, a picture or PDF opened in `CFileViewer`, or with `rows` every file a row, a picture with its small copy; `size` `fill` spreads them over their column (the list its whole width, squares of 8rem or more growing to fill each row, a lone picture still in its own shape) and `compact` suits a table cell (every picture a 4rem square, the list `compact`); where the files come from (`pictureURL`, `fileURL`, `download`) is the caller's. `CEntityLabel` reads whether it has a caption at each render, so a caption that arrives later is drawn.
- `components/chip/` — `CCount` (how many of something: a pill holding a number, neutral unless the count is itself a state), `CStepNumber` (a step's number: `todo`, `current`, `done` as a tick, or `care` — done with something to look at — in amber), `CPill` (a state: rounded; `tone` is a meaning — positive, info, attention, negative, neutral — that `pillTones.ts` draws in one hue each, or a hue name), `CTypeChip` (a kind: square; `filled` tints the whole chip in its `hue`, for a link to another thing beside plain chips), `CChip`; `pillTones.ts` also reads a PrimeVue severity as a meaning (`severityMeaning`) for callers that still pass one
- `components/chat-views/` — a tool result drawn in an agent's reply, the
  same components the MCP Apps pages (`client/web/mcp-apps`) mount. A result
  is drawn only when its tool links a UI resource listed in `chatViews.ts`
  (`CHAT_VIEWS`): record lookup, record report, a saved chart looked up
  (`compose_chart_lookup`), the assistant's own figures
  (`system_view_show`), project status and a TAQ or workflow run.
  `toolResult.ts` reads the result as the model read it: note lines in
  brackets before it and anything after its leading JSON object (a skill)
  are skipped, and the view data the server put beside it
  (`human.dev/view`) rides in `_meta`. `CChatViews` draws a reply's views in
  call order, the last three with the rest behind "Show n more views"
  above them; `CChatView` picks the view by resource and draws nothing for a result
  with nothing to show (no records, no rows, no stages). Every view sits in
  `CChatViewPanel`: a flush card titled by what it shows, a square
  `CTypeChip` beside the title typing it (Module, Record, Project, TAQ or
  Workflow, Assistant's figures), its count, switch or status top right, and
  a footer saying where the figures come from with its one link on the right.
  Links open through `open`: a new tab beside the chat, the host in an MCP
  Apps page; a link is shown only when the server sent one, never built
  here. Tables (`viewColumn`, `VIEW_TABLE_PT`) keep each heading on one line
  in the resource list's header style in small letters (`LIST_HEADER_CELL_SMALL`),
  scroll sideways when narrow, and set number columns right in tabular
  figures.
  - Record lookup (`CRecordLookupView`, `recordLookup.ts`): one record is a
    card (its name as the title, its status as a pill top right, up to six
    more fields holding a value, "Showing n of m fields" when some were left
    out, Open record); several are a table of at most six columns: the name,
    the status, the fields the lookup's filter and sort use (`named`), then
    fields holding a value in module order. A record's name is its first
    String field holding a value; its status comes only from a single Select
    named or labelled Status, State or Stage, drawn in its option's colours
    (neutral without), and a record without one has none. Values are drawn by
    the field viewers that need no API (`CRecordValue`); a Record or User
    value by the name the result's `refs` give it, a location as "lat, lng".
    The footer opens all n records when nothing narrowed the lookup, else the
    module. A page that can fetch more (`loadable`, the MCP Apps page) shows
    Load more and keeps even one record a table. A caller that fills the
    `map` slot (only `CChatView`) gets the map: a lookup whose records hold a
    location opens on `CRecordMap` with a Map / Table switch in place of the
    count, which moves to the footer with "n without a location"; one located
    record is a card with a map strip under it. Pins (`recordMap.ts`) take the
    status option's colour (grey when the option sets none, coral without a
    status field) with a legend of the statuses beneath; the map fits its
    pins, the wheel scrolls the chat, and a pin opens its record. An MCP Apps
    page fills no slot, so it never loads the map.
  - Record report (`CRecordReportView`, `recordReport.ts`): a report over the
    whole set, or one asked for as metrics over dates, is headline figures
    (`CMetricTiles`, each tile at its natural width up to 16rem: the latest
    bucket's value, its change against the one before and a sparkline); metrics grouped by something else are a tile per
    group up to six, a chart beyond. Otherwise a chart per metric with a
    Chart / Table switch: a line over dates (WEEK and QUARTER buckets drawn as
    "Week n" / "Q n" categories), bars on their side when a label is long or
    there are many, never a skipped label, a count's axis in whole numbers.
    A metric is titled in words ("Total Amount (EUR)" from the server's
    `aggregate` and `label`), groups by their option's or record's name.
    A saved chart (`parseChart`) is drawn by the same view from the figures
    its view data names: titled by the chart's name with a square Chart
    chip, Open chart in the footer only when the server sent its editor
    link, and a custom chart opening on its table.
  - Assistant's figures (`CViewShowView`, `viewShow.ts`): a table, chart or
    metrics from figures the assistant supplied, always typed "Assistant's
    figures" with a footer saying so, so they are never taken for figures
    read from records; true and false cells read Yes and No.
  - Project status (`CProjectStatusView`, `projectStatus.ts`): one card for a
    `system_project_status` result: the project's tile, name and version
    pill, its six stages as the console's track (a check when nothing is
    missing, the gap count, a dash for a stage with nothing stored yet or
    nothing the person may read), "Next:" naming the first gap of the first
    stage with one (never the result's `next`, which names tools for the
    model), then a line per stage linking to it with its counts in the
    console's words, its gaps, its gate pill and its section gates. The gate
    pills and the footer's "Not ready to publish · n of m gates signed" show
    only when the result carries `gates` (the person may read them).
  - Run (`CRunTraceView`, `runTrace.ts`): a TAQ or workflow run from its
    execution trace's view data: its tile, name, kind and status pill, each
    step that ran on a rail with its time (the start row saying who started
    it), a step's repeats folded into one row ("ran n times"), a loop's steps
    indented under it with its rounds, and the error under the step that
    raised it. A run of more than twelve steps shows the first five and the
    failed one until Show n more, and says how many steps the server left
    out; the footer gives when it ran and how long it took, and opens the
    TAQ or workflow.
  - Change preview (`CRecordChangeView`, `recordChange.ts`): what a record
    update waiting for approval would change, field by field (Field / Now
    struck through / After), past four rows behind Show n more, with a line
    counting the changes and the fields left as they are ("Nothing changes"
    when every value sent is already set). The agent chat's
    approval card draws it (`agent/agent.intent.md`); it is not a reply view.
- `components/{card,chip,editor,page}/*.gallery.ts` — block gallery entries for families without a doc of their own (`components/gallery.ts`)
- `composables/` — reusable composition fns (useResourceList, usePermissions, useTheme, ...)
- `directives/` — `tooltip`, PrimeVue's tooltip held a gutter away from the viewport's sides; registered by `plugins/primevue-components`, and its width cap (`TOOLTIP_MAX_WIDTH`) is what the theme preset applies
- `stores/` — shared Pinia stores (user, record, module, notifications, agent chat, ...)
- `plugins/` — app bootstrap: auth, human-api, i18n, settings, toast, event-bus, primevue-components, primevue-locale
- `corredor/` — Corredor scripts in the browser: script bus, manual-script registry, script contexts, bundle loader (own intent doc); `components/corredor/` holds `CManualScriptButtons`, the buttons a page offers for those scripts
- `filters/` — date formatting helpers
- `libs/` — url + websocket helpers
- `utils/` — app icons, app urls, internal navigation helpers, user avatars, mention chips
- `assets/`, `test/` — static assets, test setup
- `index.ts` — package entry re-exporting the public surface; `vue.d.ts` — ambient types
- `tailwind.config.shared.js` (at the repo root) — the Tailwind preset every app extends; it adds the four text roles: `text-item-title` (a thing's name in a row or card), `text-body` (running text), `text-description` (a muted lead or explanation) and `text-caption` (the small line under a name), each wrapping rather than truncating

Subfolders carrying their own `*.intent.md` override this doc for their
subtree. `components/components.intent.md` covers only its direct children, so
component families without a doc of their own (`tag/`, `chip/`, `dialog/`) fall through
to this doc.

## When changing this

Exports from `src/index.ts` are cross-app API — removing or renaming one is a
breaking change for every consuming app. New externals must go into
package.json dependencies (apps do not hoist for the lib).

`pnpm typecheck` (vue-tsc, `tsconfig.typecheck.json`) checks every `.ts` and
`.vue` file under `src` except tests and `src/test`, and runs on pull
requests. Plain-JS files and components are read for their types, not
checked. A module that ships no types is declared in `src/modules.d.ts`.
