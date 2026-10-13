---
kind: file
covers: Editor.vue
backfilled: true
owner: fe
depends-on:
  - client/web/unify/src/sections/admin/routes.js
  - lib/vue/src/components/input/CCodeEditor.vue
  - client/web/unify/src/sections/admin/components/Template/CTemplateToolbox.vue
  - client/web/unify/src/sections/admin/components/Template/CTemplatePreview.vue
  - lib/js
  - lib/vue
touched-by: []
tests: []
---

# Template Editor view

## Intention

Author one template: metadata, content (in a code editor with a partials
toolbox), composition — header/footer partials for full templates — and a
live preview of the unsaved draft.

## UX capabilities

- Basic info: name (`meta.short`, required), handle, content type
  (html/plain/pdf — drives editor syntax mode), partial toggle. The language
  is not edited here; a stored one is kept on save.
- Content: header/footer pickers (full templates only; empty shows a
  placeholder, not a clearable "None"), the partials toolbox on the left of
  the source editor.
- Preview section (edit mode only, partials included): `CTemplatePreview`
  renders the unsaved draft as you type — sample data on the left, the
  rendered output on the right in the template's own type (HTML, plain
  text, or PDF for `text/pdf`).
- Per-template permissions button; delete gated by `canDeleteTemplate`;
  unsaved-changes guard on leave; the editor opens clean.

## Routes

- `system.templates.create` → `/system/templates/new` (default type
  `text/html`); `system.templates.edit` → `/system/templates/:templateID`.
- Create redirects to `.edit`; back action → `system.templates`.

## When changing this

- Header/footer references live in `meta.headerTemplateID/footerTemplateID`;
  selecting "none" (`NoID`) must delete the key, not store the sentinel.
- The partial picker excludes the template itself — keep that filter or
  users can self-reference.
- The preview's draft render needs `update` on the template; the type
  options come from `components/Template/templateTypes.js`, shared with the
  list's type chips.
