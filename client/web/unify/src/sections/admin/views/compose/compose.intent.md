---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on:
  - client/web/unify/src/sections/admin/components/Permissions/CPermissionGrid.vue
touched-by:
  - client/web/unify/src/sections/admin/routes.js
tests: []
---

# Admin — Compose views

## Intention

Admin surface for the compose (low-code) component: instance-wide compose
settings and the component-wide compose permission matrix. Namespace/module
administration lives in the compose section itself, not here.

## Map

- `Settings/Index.vue` — Admin › Files, the upload limits (see `Settings/Index.intent.md`).
- `Projects/Index.vue` — Admin › Projects, `compose.namespace.governed-only` alone, at `compose.projects` (`/compose/projects`); its Save writes that one key.
- `Permissions/Index.vue` — `CPermissionGrid` wrapper (see `Permissions/Index.intent.md`).

## Data touched

- Settings: `$SystemAPI.settingsList({ prefix: 'compose.' })` / `settingsUpdate`
  — compose settings are stored as system settings, not via the compose API.
- Permissions: `$ComposeAPI` permission endpoints via `CPermissionGrid`.

## When changing this

- Permission grid behavior belongs in the shared `CPermissionGrid`.
- Setting-shape contracts (whitelist round-trips) live in the settings
  sidecar; the object-valued `compose.ui.sidebar` and
  `compose.ui.record-toolbar` toggles are edited on Appearance (see
  `../ui/ui.intent.md`).
