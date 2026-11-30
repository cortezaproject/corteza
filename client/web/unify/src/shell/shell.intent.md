---
kind: folder
covers: recursive
owner: fe
depends-on:
  - client/web/unify/src/utils/spotlightPlaces.js
  - client/web/unify/src/sections/admin/sidebar/adminNav.js
  - client/web/unify/src/sections/home/builtinApps.js
touched-by:
  - client/web/unify/src/App.vue
tests:
  - client/web/unify/src/shell/realtimeDispatch.test.js
  - client/web/unify/src/shell/useShellSearch.test.js
---

# Shell wiring

## Intention

The parts of the shell that are logic and not chrome, kept out of `App.vue` so
each can be read and tested alone. `App.vue` owns the stores and hands them in;
nothing here reaches for a store itself.

## Map

- `realtimeDispatch.js` — `createRealtimeDispatch`: where each realtime message
  goes. Every message is re-broadcast on the event bus first; then the first
  store that claims it has it, in this order: notifications (a new one also
  raises a toast and an OS notification), presence, the assistant's runs, the
  person's conversations. An unclaimed message is matched by type: `reminder`,
  `workflowSessionPrompt` (for the webapp on show at that moment) and
  `workflowSessionResumed`.
- `useShellSearch.js` — `useShellSearch`: the topbar search as the shell wires
  it. Available only while `ui.topbar.showSearch` is on, and offering no places
  otherwise. Its places are the ones the screen on show adds through
  `$search.setPlaces(source, places)`, ahead of `spotlightPlaces`; the admin
  screens are offered only to someone who can reach the admin application, and
  the account pages (`accountPages`) at the auth server's address, less those
  `ui.topbar.hideProfileLink` / `hideChangePasswordLink` hide. It provides `$search` (`available`, `open()`, `setPlaces`) and builds every text
  the search shows (`searchLabelsOf`).

## When changing this

- The order in `realtimeDispatch.js` is behaviour: a store earlier in it sees a
  message the later ones never do.
- `useShellSearch` calls `provide`, so it runs in the shell's setup and nowhere else.
