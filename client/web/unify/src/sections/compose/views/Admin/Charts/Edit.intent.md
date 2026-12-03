---
kind: file
covers: Edit.vue
backfilled: true
owner: fe
depends-on:
  - lib/vue/src/stores/useChartStore.js
  - client/web/unify/src/sections/compose/components/Chart/ChartRenderer.vue
  - client/web/unify/src/sections/compose/components/Chart/Report
  - client/web/unify/src/sections/compose/lib/charts.js
  - client/web/unify/src/sections/compose/lib/chart-color-schemes.js
  - client/web/unify/src/sections/compose/lib/custom-chart.js
touched-by:
  - client/web/unify/src/sections/compose/routes.js
tests:
  - client/web/unify/src/sections/compose/views/Admin/Charts/Edit.colorScheme.test.js
  - client/web/unify/e2e/sections/compose/custom-chart.spec.ts
---

# Chart Edit view

## Intention

Define a chart: general settings (name, handle, description, color scheme,
animation, toolbox), the category-specific report (module, dimensions,
metrics), and see the result immediately in a live preview fed by real record
data.

## UX capabilities

- Report sub-editor chosen by chart class (custom/funnel/gauge/radar, else generic); the draft report is provided to it via `reportDraft`. The custom editor edits every report itself and ignores it.
- A new custom chart (`?category=custom`) starts with one report holding a count metric and no dimensions, and the bar starter as its option (`newCustomConfig`), so picking a module is all it needs to draw.
- A custom chart saves only while `customChartIssues` finds nothing: an option text that does not parse (the editor reports it through the provided `customOptionError`), a report without a module, a dimension or metric left incomplete, or any validator error. The resolver puts the refusal on the editor's `customOption` field; the problems themselves are listed beside the option. Save-as-copy reads the same verdict.
- The preview's `rows` event (a custom chart's labelled rows, per report) is kept and provided as `customChartRows`, so each report panel lists the rows the preview drew without asking the server again.
- Live preview renders through `ChartRenderer` with `$ComposeAPI.recordReport` as reporter; manual refresh disabled until every report has a module.
- Description is free text on `meta.description`, kept off `config` so the
  chart's blurb and its rendering definition stay separable.
- The colour scheme picker shows each palette as its colours alone, its name
  only as the hover text, and offers the schemes the chart may use first — those
  the chart colour scheme API lists for the namespace's project: the shared ones
  and the project's own — then the bundled tables. It offers to add one in a
  project's namespace, or anywhere with `system/` `settings.manage`, and the
  pencil on a project's own scheme, or on any with `settings.manage`; the
  server refuses what the caller may not do. A scheme made in a project's
  namespace is tied to that project. Each write goes through
  `$SystemAPI.chartColorSchemeCreate/Update/Delete`, then refetches `$Settings`
  (which the preview draws from) and the list.
- Saving a scheme selects it on the draft and stops there — the chart is the
  author's to save, and committing it here would take every other in-flight
  edit with it. Deleting the one in use clears the draft's selection the same
  way; charts elsewhere keep the dead id and fall back to the default palette.
- Editing a scheme in place changes nothing about the chart, so the preview is
  refreshed through `ChartRenderer`'s exposed `updateChart()`. Where the
  selection does change, its own watcher covers it and a second call races the
  first.
- Name required, handle validated; save hidden when the user lacks `canUpdateChart`; save-as-copy clones with blank handle; delete returns to the list.
- Edit mode extras: translator in the topbar, Export (the server's export dialog on the chart, offered with `mayExportChart`: namespace `canExportCharts` and the chart's `canExportChart`), per-chart permissions button; unsaved-changes guard throughout.

## Routes

`admin.charts.create` at `admin/charts/create` (`?category` selects the subclass) and `admin.charts.edit` at `admin/charts/:chartID/edit`. Create navigates to the edit route after saving; load failure bounces to `admin.charts`.

## Presence

While the screen is open it declares its resource's RBAC path through
`usePresence`; the shell's presence avatars show the others on the same page,
each only to people who may read what they have open there, and a second tab
of the same person does not count. The same call hands the shell the screen's
loader, so when somebody else saves the resource the strip beneath the topbar
can reload it on request.

## Save conflicts

A save carries the resource's `updatedAt` (`createdAt` until the first update)
through `useSaveConflict`; when someone saved in between, the server's
`staleData` answer opens `CSaveConflictDialog` — Keep editing, Overwrite with
mine, or Reload (the screen's own loader) — instead of a failure toast. Every
other save error reaches the toast it always did.

## When changing this

- Loaded charts must pass through `chartConstructor` — a plain object loses the subclass and the wrong report editor mounts.
- Report editors receive `modules` from the preloaded module store; they mutate the draft in place via the `editReport` computed.
- Manual preview refresh intentionally disables animation before re-keying the renderer.
- Nothing here validates a scheme's colours against the bundled tables: an id
  the picker cannot resolve is lib/js's to answer, and it answers with the
  default palette.
