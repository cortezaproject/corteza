---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on:
  - lib/vue/src/stores/useChartStore.js
  - client/web/unify/src/sections/compose/lib/charts.js
  - client/web/unify/src/sections/compose/lib/chart-color-schemes.js
  - client/web/unify/src/sections/compose/lib/custom-chart.js
  - client/web/unify/src/sections/compose/components/Chart
touched-by:
  - client/web/unify/src/sections/compose/routes.js
tests:
  - client/web/unify/src/sections/compose/views/Admin/Charts/Edit.colorScheme.test.js
  - client/web/unify/e2e/sections/compose/custom-chart.spec.ts
---

# Charts admin

## Intention

Manage a namespace's charts: list them, create one of five chart categories
(generic, funnel, gauge, radar, custom), and edit its report definition with an
immediate visual preview. A custom chart is the one whose ECharts option the
author writes as JSON over reports with any number of dimensions.

## Data touched

- `useChartStore` — findByID/create/update/delete keep the shared set in sync.
- `$ComposeAPI.chartListCancellable` (paginated list) and `recordReport` (the
  preview's data source).
- Chart classes from `@planetcrust/human-js` (`compose.Chart` and subclasses);
  `../../../lib/charts` `chartConstructor` re-types raw API charts.
- RBAC: namespace `canCreateChart`/`canExportCharts`, per-chart `can*` flags;
  permission resource `corteza::compose:chart/<namespaceID>/<id|*>`. Managing
  colour schemes is the one thing here gated on a component operation instead —
  `system/` `settings.manage`, because a scheme is a global setting.
- `$SystemAPI.settingsUpdate` + `$Settings` for `ui.charts.colorSchemes`.

## Map

- `List.vue` — paginated chart list + type-selector create dialog.
- `Edit.vue` — settings/report editor with live preview.

## When changing this

- Chart category is fixed at creation (query param → subclass); the editor
  picks its report sub-editor by instance type, so constructing with the wrong
  class silently degrades to the generic editor. A saved chart is custom when
  its `config.custom` is an object, so a server that drops that key hands the
  chart back as a generic one.
- Export is client-side JSON (`{ type: 'chart', list: [...] }`) — keep the shape
  importable.
