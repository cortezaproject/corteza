---
kind: file
covers: useModuleStore.js
backfilled: true
owner: fe
depends-on:
  - lib/js
touched-by:
  - lib/vue/src/stores/useRecordStore.js
  - lib/vue/src/components/input/CInputModule.vue
tests:
  - client/web/unify/src/sections/compose/stores/module.test.ts
  - lib/vue/src/stores/useModuleStore.namespace.test.ts
---

# useModuleStore

## Intention

Shared compose module cache serving both the compose section (one "active"
namespace) and cross-namespace pickers, without either disturbing the other.

## State owned

`byNamespace` map (namespaceID → frozen Module[]) plus the active
`namespaceID`; `set` is a computed view of the active namespace's modules
(back-compat for compose nav/views).

## API surface consumed

`$ComposeAPI.moduleList/Read/Create/Update/Delete`. `update` and `delete` pass
the caller's `confirmConsequences` through: the server refuses a save or
delete that loses data or breaks what uses the module without it. `update`
passes `fixUses` too, which with it takes the dropped fields out of the lists
naming them.

## Consumers

Compose nav/admin/record views, record store (record construction requires the
module), module pickers, TAQ builder, agentic editor (resolves module names in
an agent's tool-access rules).

## Invariants

- `getByID` resolves across EVERY cached namespace (moduleID is globally
  unique) and re-runs when the cache changes — a component rendered before its
  namespace loaded will re-resolve.
- `load()` switches the active namespace; `loadFor()` caches a namespace
  WITHOUT switching (cache-first, no refetch per picker open).
- Cached modules are frozen; replace, never mutate.
- A module is built with the namespace the namespace store holds for it, so a
  record built from that module answers for its namespace — compose event
  constraint matching and the scripting context both read it there. When the
  namespace store has nothing for that id the module keeps its namespace unset
  rather than carrying a wrong one, so a caller that needs it either waits for
  the namespace or supplies its own matcher.
