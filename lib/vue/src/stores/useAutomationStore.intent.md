---
kind: file
covers: useAutomationStore.js
backfilled: true
owner: fe
depends-on:
  - lib/js
touched-by:
  - client/web/unify/src/sections/taq
tests: []
---

# useAutomationStore

## Intention

Shared cache for TAQ (next-gen) automations plus the construct-library catalog
of available functions and triggers the builder composes from.

## State owned

`list` — `NgAutomation` instances; one construct-library catalog per project
(`catalogs`, keyed by project ID, `'0'` for automations outside projects), of
which `catalogKey` is the current one, exposed as `functions` / `triggers` with
a `catalogReady` flag; `loading` / `error`.

## API surface consumed

`$AutomationAPI.ngAutomationList/Create/Delete`,
`constructLibraryFunctions/Triggers` (with `projectID` for a project's catalog).

## Consumers

TAQ section list views and builder; admin automation TAQ list/editor.

## Invariants

- Default `fetchList` filter includes disabled automations (`disabled: 1`).
- The catalog is per project: a project's TAQs choose from its own configured
  connections, automations outside projects from those outside projects.
  `loadCatalog(projectID)` reads one from the server and makes it current;
  `ensureCatalog(projectID)` makes it current, reading it only when not held;
  `clearCatalogs()` drops every held one. An answer for a catalog that is no
  longer current is kept but never shown as `functions` / `triggers`.
- The builder must not render steps until the current catalog is loaded;
  catalog load failures log but do not throw.
- Save/rename flows use `updateInList` (upsert) / `removeFromList` to keep the
  list fresh without refetching; `remove` is the API-backed delete.
