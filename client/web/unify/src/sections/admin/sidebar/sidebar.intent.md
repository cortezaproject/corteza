---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on:
  - client/web/unify/src/sections/admin/routes.js
  - lib/vue/src/components/navigation/CSidebarNav.vue
touched-by:
  - client/web/unify/src/sections/admin/index.js
tests: []
---

# Admin sidebar

## Intention

The admin section's navigation tree — the single place that decides what an
administrator sees in the left sidebar and how the flat admin route table is
grouped into a mental model.

## Contract

- `AdminSidebar.vue` builds a flat item list that `CSidebarNav` renders as a tree via `_id`/`_parentId` (root parent `'0'`), with `_label`/`_icon`/`_route`; all groups render expanded (`expand-all`).
- Top-level entries: a headless group (Dashboard, Event log), then the concern groups Access, AI, Data, Automation, Interfaces (`adminNav.js`). Group nodes carry no route; leaves navigate by route _name_ only — names must match routes.js.
- Every entry's icon is its resource kind's, in that kind's hue, and an entry sits in the group of that hue: Data holds Data sources, Connections, Email (the outgoing mail server is an outside service), Federation nodes, Files, Projects, Labels and Integration gateway. Files shows to whoever may read compose settings; Projects, whose settings are all system ones, to whoever may read system settings.
- Labels come from i18n `navigation.*` keys.
- Conditional visibility: the Federation group appears only when the `federation.enabled` setting is on (via injected `$Settings`). There is no per-item permission/RBAC filtering — every other item shows to anyone who can open /admin; the views enforce access themselves.

## Data touched

- Reads injected `$Settings` for `federation.enabled`. No API calls, no stores.

## When changing this

- Adding a route without a sidebar entry makes it reachable only by URL — decide that deliberately.
- Item `_route` names must stay in sync with routes.js; there is no dead-link check.
- If per-permission filtering is ever introduced, gate items the way federation is gated (inside the computed `navItems`), so the tree stays reactive.
