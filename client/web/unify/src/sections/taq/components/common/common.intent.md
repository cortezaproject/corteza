---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on:
  - lib/vue/src/stores/useAutomationStore.js
  - lib/js/src/automation/types/icon.ts
touched-by:
  - client/web/unify/src/sections/taq/views/List.vue
  - client/web/unify/src/sections/taq/views/Builder.vue
tests: []
---

# TAQ shared components

## Intention

Small components used by both TAQ views.

## Map

- `TaqConfigModal.vue` — create/edit dialog for TAQ metadata: name (required, `meta.short`), description, labels, run-as user. Create mode calls `ngAutomationCreate` (empty graph), registers the result in `useAutomationStore` and navigates into the builder; edit mode only emits `saved` with the form values from its Apply button — the Builder applies them as an unsaved edit that Save persists.
- `TaqIcon.vue` — renders an automation `IconDef` (`name` → PrimeIcon class, `url`/`attachment` → inline img) with an optional fallback icon.
- `TaqTile.vue` — a step, trigger or category as a `CIconTile` in a hue: soft, solid while picked or selected, `lift` on a group hover. A connector's (`connector`: name and logo) shows its logo on a white ringed tile, or its initial on the hue `hueForName` fixes to its name when it has no logo or the logo fails to load — the admin Connectors screen's rule; a connector's step carries its own glyph as a corner badge in its hue (none on an `xs` tile or a category's).

## When changing this

- Run-as '0'/0/empty must normalize to null in the form and back to '0' on
  save — the backend uses '0' as "nobody".
- Create sends `triggers`/`steps`/`paths` as empty arrays and never any graph
  content; the builder owns the graph from then on.
