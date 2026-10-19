---
kind: file
covers: Editor.vue
backfilled: true
owner: fe
depends-on:
  - lib/vue
touched-by:
  - client/web/unify/src/sections/admin/routes.js
tests:
  - client/web/unify/e2e/sections/admin/code-snippets.spec.ts
---

# CodeSnippets Editor view

## Intention

Write one code snippet and see, before saving, what it will add to the pages
of the application.

## UX capabilities

- Snippet section: name (required), an optional description and an enabled
  switch.
- Code section: HTML code editor (`CCodeEditor`); a new snippet starts from a
  `<script>` skeleton.
- What loads section: each `<script>` the server will inject — external (host
  and src) or inline (line count), its module/async/defer mode and any
  attributes it drops — and the elements or loose text left out entirely; a
  warning when the code holds no `<script>`.
- Save creates or replaces the snippet by `id`; a created snippet opens on its
  edit route. Delete is confirmed. Leaving with unsaved changes is guarded.
- Without system `settings.manage` the fields are read-only, a read-only
  notice shows, and Save and Delete are absent.

## Routes

- `system.codeSnippets.create` → `/system/code-snippets/new`.
- `system.codeSnippets.edit` → `/system/code-snippets/:snippetID`; an unknown
  id returns to the list with a warning.
- Back → `system.codeSnippets`.
