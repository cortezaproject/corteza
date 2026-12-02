---
kind: folder
covers: '.'
backfilled: true
owner: fe
depends-on: []
touched-by:
  - client/web/unify
tests:
  - lib/vue/src/components/drawer-buttons.test.ts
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
  `itemSize` sets each emoji's square (30 px unless a host asks for more).
- `CEmptyState.vue` — the one empty state: the message, an optional `#detail`
  line and an optional `#action` (the next step). No icon, so it never repeats
  one the header beside it shows. Boxed by default; `bare` inside a card,
  table or block that draws its own; `size="sm"` is one line, for a list in a
  form. Callers own the v-if deciding when it shows.
- `CLoadingState.vue` — the one loading state: a centred spinner (`md`/`sm`)
  with an optional `label`, a `status` region; `fill` centres it in the
  parent's height. The only place a `ProgressSpinner` is bound for a pane.
- `CErrorState.vue` — content that failed to load: the message (a general one
  by default), `detail`, and Try again under `retry`, which emits `retry`.
- `CNotice.vue` — the one inline notice in a form, panel or dialog: a compact
  tinted box at the text's own size with the tone's icon; `tone` takes the
  pill meanings (info, attention, negative, positive) in the same hues, or
  `neutral`; an `#action` slot holds a control, and a one-line message
  centres on it. A line about one control's
  value is a `CFieldMessage`.
- `CValueUnset.vue` — what stands where a value would be when there is none
  to show (not set, not permitted): muted, upright, the caller's words.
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
- `drawer-buttons.test.ts` — the shell's right drawers (messaging, agent,
  notifications, the app list, the editor aside) draw no `rounded` Button,
  save the topbar triggers and the composer named in it; the reminders drawer
  has its own in the webapp.

## When changing this

This doc `covers: '.'`, so a family subfolder without its own doc (`tag/`,
`chip/`) falls through to `lib/vue/vue.intent.md`, not to here. Keep `index.ts`
additive; deprecate before deleting exports.
