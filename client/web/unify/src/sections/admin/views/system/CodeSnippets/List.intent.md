---
kind: file
covers: List.vue
backfilled: true
owner: fe
depends-on:
  - client/web/unify/src/sections/admin/routes.js
  - lib/vue
touched-by: []
tests:
  - client/web/unify/e2e/sections/admin/code-snippets.spec.ts
---

# CodeSnippets List view

## Intention

See every code snippet in the order pages load them, change that order, and
reach the editor.

## UX capabilities

- Table of snippets (name, enabled) in stored order; dragging a row persists
  the new order at once.
- Row action Delete, confirmed in a dialog before the setting is written.
- New, reorder and delete appear only with system `settings.manage`.

## Routes

- `system.codeSnippets` → `/system/code-snippets`.
- New → `system.codeSnippets.create`; row click → `system.codeSnippets.edit`
  with `snippetID`.

## When changing this

- The table is keyed by `id`, not by name or index: names may repeat.
