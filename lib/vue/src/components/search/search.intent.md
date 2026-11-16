---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on: []
touched-by: []
tests: []
---

# search/

## Intention

The spotlight: one box, opened from the topbar or with Ctrl/⌘+K, that finds a
screen or a named thing as the person types and opens it from the keyboard.
Navigation only — it opens things, it does not act on them.

## Map

- `CTopbarSearch.vue` — the dialog: the box, a row of kind filters, the list
  (one group per filter, each group's best match first), recently opened items
  before anything is typed. Names come from `$SystemAPI.searchList`
  (`GET /system/search`), places from the `places` prop, record content from
  `$DiscoveryAPI` when `discovery` is set. It also owns record navigation,
  resolving a hit's namespace and record page via `$ComposeAPI`.
- `spotlight.ts` — the pure half: which kinds sit under which filter, how
  well a name answers a query, the order within a group, the highlighted parts of a name.

## Contracts consumers rely on

- Requires `$SystemAPI`; `$DiscoveryAPI` and `$ComposeAPI` only when
  `discovery` is set. An app that does not offer the search does not render
  the component — mounted, it owns Ctrl/⌘+K.
- `places` are screens the app already narrowed to what the person may
  reach (`{ name, link, icon, hue, keywords }`); the component filters them
  by name and never checks access itself. Everything else is whatever the
  server returned, which is only what the caller can read.
- A link is a router path. Enter opens it in place, Ctrl/⌘+Enter (or a
  modified click) in a new tab; arrows move the active row, Tab and
  Shift+Tab the kind filter; focus stays in the box.
- Names are searched as the person types, after a short pause. The list
  keeps showing the last loaded query until the typed one has answered, then
  changes once — places, hits, counts and the Records row together. Enter
  ahead of the answer waits for it. Record
  content is not: discovery runs when the Records filter is chosen and on
  Enter there, never per keystroke.
- Records is offered only when the discovery service answered one small
  record query made as the dialog opened; `discovery` alone does not show
  it. A record search that fails says record search is unavailable, never
  that no record holds the words.
- All labels come via the `labels` prop (with English defaults), including
  function-valued entries (`noResults`, `noRecords`, `searchRecords`) — no
  i18n inside.
- A row shows the tile its resource was given — a preset icon in its colour,
  or an image (a path resolves under the kind's API) — and no tile when it
  has none; text then starts at the row's edge. A place shows its screen's
  icon. A section holding one kind (Modules, Charts, Service desk, Records)
  shows that kind's glyph beside its title and no kind tag on its rows; a
  mixed section tags each row with its kind and the kind's glyph.
- Text wraps; nothing in the list is truncated.
- `defineExpose({ open, visible })` is what the topbar button drives.

## When changing this

A new searchable kind is registered on the server (`RegisterSearchKind`) and
needs its filter in `SPOTLIGHT_GROUPS`, its glyph in
`SPOTLIGHT_KIND_RESOURCE` and its label in `labels.kinds`. The list is built
so a group of commands can be added beside the kinds later.
