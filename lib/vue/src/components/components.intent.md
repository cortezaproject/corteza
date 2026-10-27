---
kind: folder
covers: '.'
backfilled: true
owner: fe
depends-on: []
touched-by:
  - client/web/unify
tests: []
---

# components/ root

## Intention

Barrel + the few components too small to warrant a family folder. Each family
subfolder (agent, field, navigation, ...) carries its own intent doc; this doc
governs only `index.ts` and the loose root components.

## Map

- `index.ts` — the public component export surface. Everything re-exported here
  (family barrels + loose components + `emojiData`) is cross-app API; removing
  an export is a breaking change. New shared components must be added here to
  become importable by apps.
- `CEmojiPicker.vue` — virtual-scrolled emoji grid with search, quick reactions,
  and a frequently-used row persisted in localStorage (`human:emoji:frequently-used`).
- `CEmptyState.vue` — slot-only bordered placeholder for empty lists/tables;
  callers own the v-if deciding when it shows.
- `CResizeHandle.vue` — vertical drag handle emitting `mousedown`; pairs with
  useRightSidebarResize's drag-start handler.
- `CViewContainer.vue` — the one page wrapper for section views: a
  full-width column with the page padding (`p-4 md:p-6`), a container its
  children are centred in at a capped width — `form` 976px; `list` the card
  column a `CEditorSections` editor uses too, so a list and its editor line
  up (1392px, or up to 1296px with room for the rail once the column is
  1549px wide); `sections` leaves the width to the `CEditorSections` inside.
  `width` overrides, the default follows the shape. Default shape =
  fixed-height, content scrolls internally; `scroll` = a full-width scroller
  around the column, so a wheel over the gutters still scrolls, with `gap`
  (4 or 5). A `class` passed in lands on the column. Caps are px because the
  root font-size is 15px.
- `gallery.ts` — the block gallery's entries. A block may have a
  `<Name>.gallery.ts` beside it whose variants are render functions; they load
  lazily through a glob and stay out of `index.ts`, so only the dev-only
  `/dev/blocks` section bundles them. `gallery.test.ts` holds every public
  component (barrel exports and global registrations) to an entry or a place
  on `gallery.allow.json`, which may only shrink, and mounts every variant,
  failing on any Vue warning.
- `ui-ratchet.test.ts` — the UI ratchet (`test/ratchet.ts`, `test/uiRules.ts`)
  over lib/vue; today's offences are in `ui-ratchet.allow.json`.

## When changing this

This doc `covers: '.'`, so a family subfolder without its own doc (`tag/`,
`chip/`) falls through to `lib/vue/vue.intent.md`, not to here. Keep `index.ts`
additive; deprecate before deleting exports.
