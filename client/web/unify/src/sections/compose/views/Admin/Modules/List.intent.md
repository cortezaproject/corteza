---
kind: file
covers: List.vue
backfilled: true
owner: fe
depends-on:
  - lib/vue/src/composables/useResourceList.ts
  - lib/vue/src/stores/useModuleStore.js
  - client/web/unify/src/components/transfer/ImportDialog.vue
  - client/web/unify/src/components/transfer/ExportDialog.vue
touched-by:
  - client/web/unify/src/sections/compose/routes.js
tests: []
---

# Module List view

## Intention

Browse the namespace's modules and reach their editors; create, import, export,
and delete modules, and open their permission dialogs.

## UX capabilities

- Paginated, searchable, sortable table (name/handle/changedAt) scoped to the namespace; rows open the editor only when the module is updatable or deletable. `changedAt` is the shared last column and sorts by COALESCE(deletedAt, updatedAt, createdAt).
- Federated modules (label `federation`) carry a badge.
- Header: create (`canCreateModule`); Import, the server's import dialog, shown with namespace `canImportModules` (the list and the module store re-read on success); Export, the server's export dialog on every listed module the caller may export (`listedSelectors('module')`), shown with namespace `canExportModules` and greyed when none may go; wildcard permissions (`compose/` `grant`).
- Row menu: per-module permissions (`canGrant`), export (the export dialog on that module, offered where the namespace has `canExportModules`, the module `canExportModule`, and the namespace is not a project's: `mayExportModule`), delete (store delete, refetch). Delete first asks the server what it costs (`useModuleConsequences`): a module with records or used elsewhere opens `CConsequencesDialog` and deletes with `confirmConsequences` once confirmed; any other takes the plain confirm. Each configuration the dialog names links to where it is edited (`consequenceUseLink`), in a new tab.

## Routes

`admin.modules` at `admin/modules` under `namespace.view`; navigates to `admin.modules.create` and `admin.modules.edit` (`:moduleID`).

## When changing this

- Deleting through `moduleStore` (not raw API) keeps the sidebar and page views consistent.
- Import and export go through the server's bundle dialogs, which check `modules.import` and `modules.export` on the namespace and `export` on each module; nothing is written or read as JSON in the browser.
