---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on:
  - lib/vue/src/stores/usePageStore.js
  - lib/vue/src/stores/usePageLayoutStore.js
  - client/web/unify/src/sections/compose/components/PageBlocks
  - client/web/unify/src/sections/compose/components/Admin/Page/PageTranslator.vue
touched-by:
  - client/web/unify/src/sections/compose/routes.js
tests:
  - client/web/unify/src/sections/compose/views/Admin/Pages/BlockPreview.test.js
  - client/web/unify/e2e/sections/compose/block-preview.spec.ts
---

# Pages admin

## Intention

Author the namespace's pages: organize the page tree, edit page metadata and
layouts, and compose each layout's blocks visually in the builder. What is built
here is what `../../Pages/` renders for end users.

## Data touched

- `usePageStore` — tree load/reorder, page CRUD; mutations flow through the
  store so the sidebar and public views update immediately.
- `usePageLayoutStore` — per-page layouts: CRUD, reorder
  (`$ComposeAPI.pageLayoutReorder`), builder saves.
- `$ComposeAPI` — page icons (iconList/iconUpload/iconDelete/pageUpdateIcon),
  page translations.
- RBAC: namespace `canCreatePage`, per-page `canUpdatePage`/`canDeletePage`/
  `canGrant`; permission resource `corteza::compose:page/<namespaceID>/<pageID>`.

## Map

- `List.vue` — drag-and-drop page tree (order + parenting).
- `Edit.vue` — page metadata, icon, and layout list/config.
- `Builder.vue` — per-layout visual block builder (the core contract — see its
  sidecar).
- `BlockPreview.vue` — the builder's preview card: the block being configured,
  drawn through `resolveBlock` from a copy of the unsaved draft, redrawn from
  scratch 300ms after the last change (so a block that loads on mount loads
  again), laid out at the card's own width. It provides `blockPreview` (true)
  to the drawn block, which takes away its own writing controls
  (`PageBlocks/preview.js`); clicks reach the block, so a chart drills down and
  a list sorts, pages and filters. A link inside it that would replace the
  page is not followed (one that opens a new tab is) and a form is not
  submitted by the browser; the builder cancels any route change while the
  settings are open. Once drawn, a block whose scrolling areas hold more
  than fits at its page height grows by the difference, up to what the card's
  90% of the window leaves; a block that clips its content keeps its page
  height, as on the page. Its
  header's Hide preview asks the builder to hide it.
  Unsaved changes shows for a new block, and for a placed one once the draft
  differs from how it stood after the dialog opened (configurators fill in
  defaults on mount). On a record page it offers View and Edit, provided to the
  drawn block as `blockPreviewMode`, starting on View.

## When changing this

- Page/layout/block model: blocks are defined on the page; each layout
  references a subset by blockID with its own positions. Builder, Edit, and the
  public views all assume this — never let a save drop page blocks that other
  layouts reference.
- New pages (create, clone, record-page helpers in Modules) always get a seeded
  `primary` layout built from the `compose.PageLayout` type; a plain object
  persists all record-toolbar buttons disabled.
