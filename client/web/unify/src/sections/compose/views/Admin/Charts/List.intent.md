---
kind: file
covers: List.vue
backfilled: true
owner: fe
depends-on:
  - lib/vue/src/composables/useResourceList.ts
  - lib/vue/src/stores/useChartStore.js
touched-by:
  - client/web/unify/src/sections/compose/routes.js
tests: []
---

# Chart List view

## Intention

Browse the namespace's charts and reach their editors; start a new chart by
choosing its category; manage import, export, permissions, and deletion from the list.

## UX capabilities

- Paginated, searchable, sortable table (name/handle/changedAt) scoped to the namespace; rows open the editor only when the chart is updatable or deletable. `changedAt` is the shared last column and sorts by COALESCE(deletedAt, updatedAt, createdAt).
- Create opens a category picker dialog (generic, funnel, gauge, radar, custom) and forwards the choice as `?category` to the create route.
- Import, the server's import dialog, shown with namespace `canImportCharts` (the list and the chart store re-read on success); Export, the server's export dialog on every listed chart the caller may export (`listedSelectors('chart')`), shown with namespace `canExportCharts` and greyed when none may go; wildcard permissions button gated by `compose/` `grant`.
- Row menu: permissions (per-chart `canGrant`), export (the export dialog on that chart, offered where the namespace has `canExportCharts`, the chart `canExportChart`, and the namespace is not a project's: `mayExportChart`), delete (confirm + store delete + list refetch).

## Routes

`admin.charts` at `admin/charts` under `namespace.view`; navigates to `admin.charts.create` (with `?category`) and `admin.charts.edit` (`:chartID`).

## When changing this

- The category values must match the subclass switch in `Edit.vue` (`funnel`/`gauge`/`radar`/`custom`, empty = generic).
- Permission resource includes the namespace: `corteza::compose:chart/<namespaceID>/<chartID>`.
