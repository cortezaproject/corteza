---
kind: folder
covers: recursive
owner: fe
depends-on:
  - lib/vue/src/components/gallery.ts
  - lib/vue/src/composables/useTheme.ts
touched-by:
  - client/web/unify/src/sections/index.js
tests:
  - lib/vue/src/components/gallery.test.ts
---

# Dev section

## Intention

Developer tools inside the app, on a developer's own dev server. `/dev/blocks`
is the gallery of lib/vue's building blocks: the place to look before building
something by hand, showing each block's variants in the app's real theme.

## Contract (section values declared by index.js)

- `id: 'dev'`; the single route `dev.blocks` at `/dev/blocks` is tagged `meta.section: 'dev'`.
- `app: 'admin/'` — gated on the Admin application like any section; `home` stays the one section reachable without a permission.
- Registered by `sections/index.js` only when `import.meta.env.DEV`, so a production build neither routes nor bundles it. No menu offers it.
- The gallery renders whatever `loadGallery()` returns: one entry per `*.gallery.ts` beside a lib block, grouped by family, every variant on the page.
- The Light / Dark switch previews a theme through `useTheme` and puts back the user's own on leaving; nothing is saved.
- Labels are plain English: a developer tool that never ships carries no locale keys.

## Map

- `index.js` — section declaration.
- `views/Blocks.vue` — the gallery: block list on the left, entries and their variants on the right, title in the topbar.
