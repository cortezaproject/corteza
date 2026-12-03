---
kind: file
covers: Home.vue
backfilled: true
owner: fe
depends-on:
  - client/web/unify/src/sections/workflow/stores/labels.js
  - client/web/unify/src/sections/workflow/components/Import.vue
  - client/web/unify/src/sections/workflow/components/Export.vue
  - client/web/unify/src/sections/workflow/components/NamespaceModuleSelector.vue
  - lib/vue
touched-by: []
tests: []
---

# Workflow list view

## Intention

Find workflows and act on their lifecycle (enable/disable, delete/undelete,
export/import) without opening the editor; entry point to the canvas.

## UX capabilities

- Search/sort/paginate via `useResourceList`; filter popover: status
  (Active / Disabled / Deleted), tri-state subWorkflow radios + namespace/module label filter
  (`ref_namespace=[…]` / `ref_module=[…]` label queries); rows resolve
  namespace/module tags through the labels store.
- The last column is the shared "Last change" column (`changedAtField`): the most recent of deletedAt/updatedAt/createdAt, sorted by the same COALESCE expression.
- Create gated by automation `workflow.create`, Import by `workflows.import`;
  wildcard permissions gated by `grant`. Row actions: edit, enable/disable,
  permissions (`canGrant`), single export (`canExportWorkflow`, outside a project),
  delete with confirm, undelete.
- Export downloads the file the server writes (`workflows/export`): the
  workflows and their triggers as envoy YAML, modules and namespaces by
  handle. The server refuses a project's workflow, and the refusal is shown.
- Import reviews before it writes (`workflows/import/check`): each workflow
  in the file is New or already here, and one already here is updated,
  imported as a copy or skipped, chosen per workflow. References not found
  on the instance stop the import until "import anyway" is ticked. The server
  writes everything in one go (`workflows/import/run`).
- A JSON file the browser used to export still imports the old way: the
  browser creates workflows then triggers, owned by current user, `runAs`
  reset to `'0'`; per-handle failures reported as skipped, not fatal.

## Data touched

- `$AutomationAPI` workflow + trigger CRUD; labels store; shared `workflowStore` (`updateInList`/`removeFromList`) keeps the sidebar fresh.

## Routes

- `workflow.list` → `/workflow/list` (sidebar hidden). Row click / edit →
  `workflow.edit` with `workflowID`; create button → `workflow.create`.

## When changing this

- The export format is the server's (envoy YAML); the list never builds the
  file. The old JSON shape (handle/enabled/meta/keepSessions/steps/paths/
  triggers) must stay importable here.
