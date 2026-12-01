---
kind: file
covers: Index.vue
backfilled: true
owner: fe
depends-on: []
touched-by:
  - client/web/unify/src/sections/admin/routes.js
tests: []
---

# Files (compose Settings Index view)

## Intention

Admin › Files: the instance-wide upload limits, the largest size and the
mimetype whitelist for namespace logos, page and record attachments, and
icons. The governed-only rule is Admin › Projects (`../Projects/Index.vue`);
the Records sidebar and record-toolbar toggles are Appearance's.

## UX capabilities

- Max-size and mimetype-whitelist inputs per attachment kind; whitelists round-trip comma-separated strings to validated mimetype arrays (invalid entries silently dropped).
- Single save writes the whole loaded setting set back via `$SystemAPI.settingsUpdate`.

## Routes

`compose.settings` at `/compose/settings`; no params.

## When changing this

- Compose settings are stored as system settings (`$SystemAPI.settingsList({ prefix: 'compose.' })`), not via the compose API.
- Only the `compose.<kind>.attachments.*` keys are loaded, and Save writes back everything loaded — a key left in the load is overwritten from here, so `compose.ui.*` and `compose.namespace.governed-only` stay out of it. Parse values defensively (`@value` wrapper) when adding new setting types.
