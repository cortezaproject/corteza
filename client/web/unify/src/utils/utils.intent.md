---
kind: folder
covers: recursive
owner: fe
depends-on: []
touched-by: []
tests:
  - client/web/unify/src/utils/listAll.test.js
  - client/web/unify/src/utils/bootSplash.test.js
---

# Utils

## Intention

Small app-wide helpers with no state and no section affiliation. Anything reusable
beyond this app belongs in `lib/vue` / `lib/js` instead.

## Map

- `appIcons.js` — maps application/section ids to their icon assets for the app list & topbar.
- `spotlightPlaces.js` — `spotlightPlaces`: the screens the spotlight search
  offers — Home, every listed application `appReachable` admits, every admin
  screen `reachableGroups` leaves in the drawer, and the account pages the
  profile menu shows — so the search never names a screen the menus would
  not. Each carries the words it answers to besides its name and a line
  saying what it is for (`navigation.search.places.words` / `.about`; an
  application's line is its Home description).
- `appReachable.js` — `appReachable` / `useAppReachable`: whether the app menu
  should offer a registry application. A `unify.url` this shell serves is
  judged by the section it lands in (the same rule the router's gate applies,
  so what is offered and what is admitted cannot drift); a url no section
  serves — an address elsewhere, or an app served outside the shell — has no
  section to speak for it and is judged by its own `canAccessApplication`. So
  is a custom application at `app/<id>`, whose section (`perApp`) is keyed to no
  application of its own. `enabled` is CAppList's own check and is applied on
  top of all three.
- `documentTitle.js` — the browser tab title; `useDocumentTitle` also returns the topbar heading's text as a ref.
- `favicon.js` — the browser tab icon: the configured app icon for the OS colour scheme, drawn as PNG with an unread dot over it; falls back to the built-in icon when the configured one cannot be drawn.
- `listAll.js` — `listAll(api, method, params)`: a whole list from an endpoint
  that answers a page at a time. It asks again with each `filter.nextPage`
  cursor until the server names no more, and resolves as one call would,
  `{ filter, set }`. Every list a screen reads to a fixed 500 or 1000 rows goes
  through it, so a longer register or picker is not cut without a word;
  `listAll.test.js` fails a call that names such a page directly. It stops at
  `MAX_PAGES` (50) with a console warning, and a failed page fails the read.
  One list is read to a single page on purpose: the project console's user
  directory, where a person past the page is fetched by ID.
- `bootSplash.js` — `useBootSplash`: the cover over the app while it starts.
  `covering` holds from the first moment until `done()`; `logo` turns on only
  when the start has taken longer than `LOGO_AFTER_MS` (0.4 s), and a logo that
  was shown keeps the cover up for `LOGO_AT_LEAST_MS` (0.5 s) so it never
  flickers. A quick start is uncovered at once, the logo never drawn.

## When changing this

- Keep this folder tiny; if a helper grows state or feature logic it belongs in a section or a store.
