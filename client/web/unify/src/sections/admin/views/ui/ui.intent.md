---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on: []
touched-by:
  - client/web/unify/src/sections/admin/routes.js
tests: []
---

# Admin — UI settings views

## Intention

Instance-wide look-and-feel and chrome configuration for the whole webapp:
branding/theming, topbar/navigation visibility, and map/location provider
setup. Everything here edits `ui.*` system settings that the app shell and
map components consume at runtime, the sign-in screen's `auth.ui.*` and the Records pages' `compose.ui.*`.

## Map

- `Appearance/` — the one page admins edit the look on: Theme, Sign-in screen, Top bar, Records pages and Map search sections, each loading its own settings, one Save writing them in one call.
- `Theming/Index.vue` — branding + theme studio, `ui.studio` + logo settings (see `Theming/Index.intent.md`).
- `Navigation/Index.vue` — topbar chrome toggles + custom links/buttons, `ui.topbar` (see `Navigation/Index.intent.md`).
- `Location/Index.vue` — geosearch provider selection, `ui.location` (see `Location/Index.intent.md`).

## Data touched

- `$SystemAPI.settingsList` / `settingsUpdate` with prefixes `ui.studio`,
  `ui.topbar`, `ui.location`, `compose.ui.` for Records pages (the
  object-valued `compose.ui.sidebar` and `compose.ui.record-toolbar`; a new
  toggle joins those objects, never a flat key), and `auth.ui.` for the
  sign-in screen
  (Appearance's Sign-in screen section: `auth.ui.styles` saved with the page,
  `auth.ui.background-image-src` uploaded or cleared on its own); logo and
  background uploads stored as `attachment:`-prefixed setting values resolved
  via the `$Settings` plugin.

## When changing this

- These settings are consumed elsewhere (app shell topbar, theme runtime,
  section topbar overrides merge over `ui.topbar`) — renaming a setting key is
  a cross-app contract change. Appearance's Show Messaging stores the other way
  round, as `ui.topbar.hideMessagingSidebar`, the key a section sets to leave
  the Messaging button and drawer out. Per-screen storage-format traps live in the sidecars.
