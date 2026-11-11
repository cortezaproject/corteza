---
kind: folder
covers: recursive
owner: fe
depends-on:
  - lib/vue/src/utils/hues.ts
  - lib/vue/src/utils/resourceKinds.ts
touched-by:
  - client/web/unify/src/sections/taq/components/builder/NodePicker.vue
  - client/web/unify/src/sections/taq/components/builder/ConfigSidebar.vue
  - client/web/unify/src/sections/taq/components/flow/StepNode.vue
  - client/web/unify/src/sections/taq/composables/useFlowEditor.ts
tests:
  - client/web/unify/src/sections/taq/config/categories.test.js
---

# TAQ builder configuration

## Intention

The TAQ builder's step and trigger categories use the console's colour key:
they sit under the same concern headings as the admin drawer and the project
Build stage, each heading drawn in its concern's hue (`CONCERN_HUES`), so a
category reads the same colour wherever the console shows its concern.

## Map

- `categories.js` — `HEADINGS` (Data, Interface, Automation, AI, Access,
  Providers, Housekeeping, each listing its categories; headings and
  categories alike most used first, `byUsage` ordering a heading's categories
  with unlisted ones last by name),
  `CATEGORY_ICONS` (a category's glyph, its resource kind's where it has one),
  `categoryTile` (heading, hue and glyph of a category), and `stepHue` /
  `triggerHue` (a canvas node's hue from its catalog entry).

## When changing this

- A category the server adds lands under Automation until it is listed here;
  one whose steps carry a logo (a connector's) lands under Providers.
- Corredor's step sits in the Script category beside Run script: one place
  for running code, two steps.
- A step's own glyph is the server's `meta.icon`; within a category no two
  steps share one (`server/tests/automation/catalog_icons_test.go`).
