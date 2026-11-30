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
  well a name answers a query, the order within a group, the highlighted parts
  of a name, and the recently opened list as it is read from and written to
  the browser.

## Contracts consumers rely on

- Requires `$SystemAPI`; `$DiscoveryAPI` and `$ComposeAPI` only when
  `discovery` is set. An app that does not offer the search does not render
  the component — mounted, it owns Ctrl/⌘+K.
- `places` are screens the app already narrowed to what the person may
  reach (`{ name, link | href, icon, hue, keywords, about }`); the component
  never checks access itself. A place answers a query by its name, else by a
  word of its `keywords` or its `about` starting with the query; one found
  that way comes after those found by name and shows its `about` as its
  second line. Everything else is whatever the server returned, which is
  only what the caller can read.
- A link is a router path. Enter opens it in place, Ctrl/⌘+Enter (or a
  modified click) in a new tab; a place's `href` is an address outside the
  app and always opens in a new tab; arrows move the active row, Tab and
  Shift+Tab the kind filter; focus stays in the box — a filter picked with
  the pointer leaves it there, and focus taken by the page behind while the
  dialog is open comes back.
- A search for names that fails says search is unavailable and that Enter
  tries again, never that nothing is named so. When the server answers but
  names kinds it could not search (`failed`), the results show with one line
  under them naming those kinds.
- Names are searched as the person types, after a pause of a quarter of a
  second: one request for every kind, and a second for the chosen filter's
  kinds when one is chosen. Choosing a filter for a query that has already
  answered asks for that filter's kinds alone. The box takes at most 100
  characters; the server searches nothing under 2 or over 100, and refuses
  one person's searches above 120 a minute (429), which shows as search
  being unavailable. The list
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
  function-valued entries (`noResults`, `noRecords`, `searchRecords`,
  `kindsFailed`) — no
  i18n inside.
- A row's tile is the one its resource was given — a preset icon in its
  colour, or an image (a path resolves under the kind's API) — else its
  kind's glyph in the kind's hue. A place shows its screen's icon.
- A hit that belongs to a project shows the project's name beside its kind,
  as the server sent it: only for a person who may read that project, and
  not when it is the hit's own name. Recently opened keeps it.
- The key hints under the list show only where there is a fine pointer; a
  touch screen gets none.
- Recently opened is one person's: it is kept in the browser under the
  signed-in user's own key, read for that user alone, and removed when they
  sign out (`$Auth.onLogout`). A tab acting as someone else keeps it for the
  visit only and stores nothing.
- Text wraps; nothing in the list is truncated.
- `defineExpose({ open, visible })` is what the topbar button drives.

## When changing this

A new searchable kind is registered on the server (`RegisterSearchKind`) and
needs its filter in `SPOTLIGHT_GROUPS`, its glyph in
`SPOTLIGHT_KIND_RESOURCE` and its label in `labels.kinds`. The list is built
so a group of commands can be added beside the kinds later.
