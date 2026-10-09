---
kind: file
covers: List.vue
backfilled: true
owner: fe
depends-on:
  - lib/vue
touched-by:
  - client/web/unify/src/sections/admin/routes.js
tests: []
---

# Connection List view

## Intention

Find integration connections and route the admin to the right screen: the
definition editor for local ones, the configure page for catalog ones.

## UX capabilities

- Search, sort (default by status), paginate via `useResourceList`;
  deleted-state filter popover; status tag (suppressed for catalog drafts)
  and source tag (catalog vs local). A catalogue card's tags show by their
  readable names (`tags.js`).
- An installed catalogue card that a project installed (Setup › Connections,
  label `installedByProject`) names that project, linked to it; the name
  loads once per project and falls back to its ID.
- "Create custom" button gated on `connection.create` RBAC; wildcard
  and per-connection permissions; delete via row actions.
- Row click: catalog → configure view; local → editor, but only when the
  admin can update or delete it (otherwise inert).
- The last column is the shared "Last change" column (`changedAtField`): the most recent of deletedAt/updatedAt/createdAt, sorted by the same COALESCE expression.
  A catalog entry that is not a stored record yet carries no timestamp, so its
  cell is blank and it sorts to the empty end.

## Routes

- `system.connections` → `/system/connections`; navigates to
  `system.connections.create`, `.edit`, and `.configure` (`:connectionID`).

## When changing this

- The source-based row-click branching is the screen's core contract
  (Editor/Configure redirect between each other as a safety net).
- Permission resources use the `connection` kind, matching the `connection`
  API (historically pointed at `dal-connection` — fixed as a bug).
