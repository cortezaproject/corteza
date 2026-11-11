---
kind: folder
covers: recursive
owner: fe
depends-on:
  - client/web/unify/src/sections/admin/routes.js
  - lib/vue
  - lib/js
touched-by: []
tests: []
---

# Connection

## Intention

Manage integration connections (system `connection` resource): definitions
plus the configured instances users have set up. Distinct from DataSource,
which manages DAL/database connections.

## Data touched

- `$SystemAPI.connection*` (class-based `system.Connection`, incl.
  `connectionEnable`) and `$SystemAPI.configuredConnection*` (raw objects).
- Permission buttons target `corteza::system:connection/<ID>`.

## Map

- `List.vue` — connection list, routes rows by source (sidecar).
- `Editor.vue` — local-definition editor + enable flow (sidecar).
- `Configure.vue` — configured-instances page, catalog/active (sidecar).
- `ConfiguredConnectionsPanel.vue` — non-route sub-component owning one
  connection's configured instances end to end (list, create/edit dialog,
  connectivity check, enable, delete); embedded by Editor and Configure, and
  by the project console's Build › Connections. With a `projectID` it is that
  project's: listed and saved with the project, a change told through
  `changed` instead of a route, no permissions button, and its list stays
  off the page URL. `readOnly` leaves viewing and checking; `canCreate`
  false offers no new instance.
- `ConnectorLogo.vue` — a connector's logo, or its initial on the hue
  `hueForName` fixes to its name; the TAQ builder draws a logo-less connector
  the same way.
- `tags.js` — a connector tag's readable name: its `system.connections.tags`
  translation, else the tag in words; never the raw slug on screen.

## When changing this

- Connection source/status drives which screen applies: Editor and
  Configure redirect to each other — keep the pairing symmetric.
- ConfiguredConnectionsPanel changes must work in every host; with no
  `projectID` it behaves as the admin screens have always had it.
