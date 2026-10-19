---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on:
  - client/web/unify/src/sections/admin/routes.js
  - server/system/types/code_snippets.go
touched-by: []
tests:
  - client/web/unify/e2e/sections/admin/code-snippets.spec.ts
---

# CodeSnippets

## Intention

Where an admin maintains the code snippets injected into every page of the
webapp (analytics, chat widgets): a list in load order, and a full-page editor
per snippet. Not a CRUD resource — snippets are stored as system settings.

## Data touched

- `$SystemAPI.settingsList({ prefix: 'code-snippets' })` /
  `settingsUpdate` — all snippets live in the single `code-snippets` setting
  value, an array of `{ id, name, description, script, enabled, createdAt,
updatedAt }`.
- The server gives every snippet stored without an `id` one (settings writes
  and a boot-time provision step); snippets made in the editor bring their own.
- `createdAt`/`updatedAt` are the server's: on each write it stamps a snippet
  new to the setting with `createdAt` and one whose content changed with
  `updatedAt`, and ignores whatever the caller sent. Snippets stored before
  stamping existed carry neither until next edited.

## Map

- `List.vue` — the snippets in load order (own sidecar).
- `Editor.vue` — one snippet, create and edit (own sidecar).
- `snippets.js` — reads and writes the setting; every write re-reads it and
  changes only the snippet it is about, by `id`.
- `injection.js` — what a snippet's code puts on a page, mirroring the
  server's `<script>` extraction (`server/pkg/webapp/serve.go`).

## When changing this

- The `code-snippets` settings key is the contract with the server/consumer
  side; renaming it orphans existing stored snippets.
- Array order is injection order: `code-snippets.js` appends the enabled
  snippets' scripts to `<head>` in that order.
- Only `<script>` elements are injected, with an allow-list of attributes
  (`src`, `integrity`, `crossorigin`, `async`, `defer`, `type`, `nomodule`,
  `referrerpolicy`, `nonce`, `id`, `data-*`). `injection.js` repeats that list;
  change both together.
- Every write takes the system `settings.manage` operation; without it the
  list offers no create, reorder or delete, and the editor is read-only.
