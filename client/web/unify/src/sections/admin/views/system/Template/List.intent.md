---
kind: file
covers: List.vue
backfilled: true
owner: fe
depends-on:
  - client/web/unify/src/sections/admin/routes.js
  - lib/vue
touched-by: []
tests: []
---

# Template List view

## Intention

Browse rendering templates (documents, PDFs, emails), see their type and
whether each is a partial, and reach the editor, permissions, or delete.

## UX capabilities

- Columns: Name, Type, Last change. Search, sort (name, type, last change),
  paginate via `useResourceList`; status filter (Active / Deleted) in a
  popover.
- Name shows `meta.short`, a square "Partial" chip beside it for partials,
  and the description underneath (wrapped, never truncated).
- Type is a square type chip (HTML / Plain text / PDF with its icon), never
  the raw content type.
- Wildcard permissions button (`template/*`) gated by system `grant`;
  per-row permissions (row `canGrant`) and delete (`canDeleteTemplate`) in
  the action menu.
- Toolbar Export opens the export dialog on every listed template that may be exported (`listedSelectors`), greyed out when none may.

## Routes

- `system.templates` → `/system/templates`.
- Header button → `system.templates.create`; row click →
  `system.templates.edit` with `templateID`.

## When changing this

- Display name is `meta.short`, not a top-level name field — keep fallbacks
  (`meta.short || handle || templateID`) consistent across list, confirm
  dialogs, and permissions titles.
- The date column shows the latest of deletedAt/updatedAt/createdAt, and
  sorts by the same COALESCE expression (`changedAtField`).
