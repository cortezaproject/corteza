---
kind: file
covers: Editor.vue
backfilled: true
owner: fe
depends-on:
  - client/web/unify/src/sections/admin/components/Workflow/WorkflowTriggers.vue
  - lib/vue/src/composables/useDraftGuard.ts
touched-by:
  - client/web/unify/src/sections/admin/routes.js
tests: []
---

# Workflow Editor view

## Intention

Create a workflow or edit its admin-facing metadata (name, handle,
description, enabled) — not the visual workflow builder. Tracing is not a
workflow setting: a run is traced only when the exec asks for it (the builder's
test run).

## UX capabilities

- Validated form: name required, handle checked against the server handle regex; invalid submit warns and scrolls to the first error.
- Edit mode adds a read-only trigger listing (`WorkflowTriggers`), per-workflow permissions button, and delete (gated by `canDeleteWorkflow`, hidden once deleted).
- Save gated by `canUpdateWorkflow` on edit; create redirects into edit mode.
- Unsaved-changes guard: dirty = deep diff vs the loaded copy.

## Routes

`automation.workflows.create` at `/automation/workflows/new`; `automation.workflows.edit` at `/automation/workflows/:workflowID`. Back navigates to `automation.workflows`; session detail links here.

## Presence

While the screen is open it declares its resource's RBAC path through
`usePresence`, so the shell's presence avatars show who else has the same
resource open, at full strength beside the fainter people elsewhere in the
section; a second tab of the same person does not count. The same call hands the shell the screen's
loader, so when somebody else saves the resource the strip beneath the topbar
can reload it on request.

## Save conflicts

A save carries the resource's `updatedAt` (`createdAt` until the first update)
through `useSaveConflict`; when someone saved in between, the server's
`staleData` answer opens `CSaveConflictDialog` — Keep editing, Overwrite with
mine, or Reload (the screen's own loader) — instead of a failure toast. Every
other save error reaches the toast it always did.

## When changing this

- New editable fields must join both the update payload and the initial clone, or the dirty check breaks.
- Payload sends only handle/enabled/meta — never steps or triggers.
- Keep parity with `../Taq/Editor.vue`; handle regex must stay aligned with server rules.
