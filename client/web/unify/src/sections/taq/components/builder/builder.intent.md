---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on:
  - client/web/unify/src/sections/taq/composables/useSegmentForm.ts
  - lib/vue/src/stores/useAutomationStore.js
  - lib/vue/src/components/field
touched-by:
  - client/web/unify/src/sections/taq/views/Builder.vue
tests:
  - client/web/unify/src/sections/taq/components/builder/NodePicker.disabled.test.js
  - client/web/unify/src/sections/taq/components/builder/NodePicker.search.test.js
  - client/web/unify/src/sections/taq/components/builder/NodePicker.tiles.test.js
  - client/web/unify/src/sections/taq/components/builder/form/EndReturnsForm.test.js
  - client/web/unify/src/sections/taq/components/builder/form/end-returns.test.js
  - client/web/unify/e2e/sections/taq/corredor-step.spec.ts
---

# TAQ builder panels & forms

## Intention

Everything around the canvas: picking nodes, configuring the selected node,
binding upstream references, running and tracing. Forms are catalog-driven:
the server's function/trigger definitions carry `segments → sections →
elements` whose `input.type` picks a component from the input/viewer
registries — new argument types are added by registering a component, not by
editing forms.

## Map

- `NodePicker.vue` — the step palette dialog: triggers and function steps from the catalog, grouped (`groups[0]`) under the console's concern headings (`config/categories.js`), each group and step a `TaqTile` in its heading's hue — soft at rest, solid for the active group and the highlighted step; an installed connector's steps under Connectors, one group per connector drawn with its logo, each step badged with its own glyph; branches and loops pinned under the search box; search lists matches from every group at once, each group under its own heading with its match count, its cards two to a row once the pane has room; the group pane stays clickable while searching, each group narrowing the list to its own matches and All results bringing every match back; a key hint under the search box names the arrow keys and Enter; no list starts with a row highlighted, browsed or searched, so Enter adds nothing until an arrow key or a moving pointer lands on a row (a pointer resting where the dialog opened highlights nothing); the dialog is the widest preset with a fixed-width group pane, so the room goes to the step descriptions, each card's tile top-aligned; emits the chosen node type. A construct the catalog marks `disabled` (today only `corredorExec`, while `CORREDOR_ENABLED` is off) is listed greyed with a hint, after the steps that can be added, and cannot be picked, so a step's absence is never mistaken for a missing feature.
- `ConfigSidebar.vue` — right drawer for the selected node, headed as the console's header card — its tile, solid as on the canvas, with the label and description beside it, both edited inline — over a body inset to the tile's edge; `TriggerForm`/`FunctionForm` dispatch, agent-trigger `InputSchemaEditor`, End `EndReturnsForm` (an End has no rename and no delete), gateway type switch, drag-reorderable branch list with per-path `ConditionBuilder`; relays all changes as events and exposes `applyReference()`.
- `ReferencePanel.vue` — accordion of upstream sources (invoker/runner, trigger properties, step results), each under its tile in its category's hue; expandable typed values (e.g. ComposeRecord loads module fields) emit `{scope, source}` selections. A step several triggers reach sees their properties as one Trigger group, each marked with the triggers that do not provide it; a step one trigger reaches sees that trigger alone.
- `RunModal.vue` — pre-run input: renders only supported trigger property types, prefills from constraint values, emits the run scope. A TAQ with several triggers gets a "Start from" choice of them (`v-model:entryPoint`); the inputs are the picked trigger's and start over when it changes.
- `TracePanel.vue` — input/scope/output tabs for one executed step's frame, searchable, error display (parses JSON errors).
- `TraceValueTree.vue` / `TraceValueRow.vue` — recursive typed-value tree (unwraps `{@type,@value}`), search auto-expands matches.
- `condition/ConditionBuilder.vue` — edits a branch-path condition AST: single comparison or and/or group of rows.
- `condition/ConditionRow.vue` — one comparison: variable side (reference), operator, value side (literal via `CFieldEditor` or reference); emits toggleReference per side. The operators offered follow the checked value's type (`utils/condition-operators.js`): text, numbers, dates (order read as before and after), yes/no, choices, and lists (a multi-value field or an Array), every operator when the type is unknown; a saved operator the type does not offer stays, last. A variable changed to another type moves to an operator it offers, a typed one also starting with an empty value. "Is one of" saves a plain list (`{"@type":"Array","@value":[…]}`, numbers kept as numbers), entered as chips (`CInputTags`), or in the field's own editor taking several values for a select, record or user.
- `form/DynamicForm.vue` — renders `useSegmentForm.processedSegments` as sections of `DynamicInput`s.
- `form/DynamicInput.vue` — one argument: resolves editor from `inputs/registry`, reference chip toggle, disabled/dependency placeholders.
- `form/FunctionForm.vue` — step arguments ↔ `Expr[]` (`value` vs `expr`/`source` reference mode, aggregate targets for map/array types); a constraint read through the Trigger group resolves only when every trigger gives the same value.
- `form/TriggerForm.vue` — trigger constraints ↔ catalog constraint defs (`values[0]['@value']` encoding).
- `form/InputSchemaEditor.vue` — agent/manual trigger declared input params (name/type/required/description; duplicate-name validation).
- `form/EndReturnsForm.vue` — what the run returns when it ends at this End: rows of name and value-or-reference, stored as the termination step's arguments `{argumentName: 'returns', target: <name>}`; a typed-in `true`/`false` is a Boolean and a plain number a number (`form/end-returns.js`), anything else text. Names are unique on one End. It is its own form, not a registry input type, so no viewer is owed.
- `form/CReferenceChip.vue` — the "bound to upstream value" chip: click re-opens panel, clear unbinds.
- `form/inputs/registry.ts` — `input.type` → editor component map (lib CInput\* + local aggregates); fallback InputText.
- `form/inputs/CInputArray.vue` — multi-row list argument; per-row value-or-reference (`toggleRowReference` with stable row targets).
- `form/inputs/CInputFieldValueMap.vue` — record field→value rows (module fields + system fields); per-field value-or-reference. With `listFields` (the catalog's `context.listFields`, on Create Record's Values only) every field of the module is a row in the module's order, labelled and starred when required, with no field picker, delete or Add field value, and an empty row writes nothing; a set field the module no longer has stays listed after them. Without it (Update and Clone Record) rows are added one by one, since there a missing row keeps the field and an empty one clears it.
- `form/inputs/CInputWorkflowInputMap.vue` — Run Workflow step: the selected workflow's declared inputs as value-or-reference rows (registered as `WorkflowInputMap`, alongside `Workflow`/`WorkflowSelector` → lib `CInputWorkflow`).
- `form/viewers/registry.ts` — `input.type` → read-only viewer map used by `StepPreviewPopover`; falls back to `CViewText`.
- `form/viewers/CView*.vue` — one viewer per input type: `Text`, `Select` (label lookup), `Namespace`/`Module`/`Agent` (ID → display name), `User` (ID → avatar and display name), `Reference` (chip), `FieldValueMap` (row summary), `CorredorScript` (the script's label over its stored name, one fetch shared by every row).

## When changing this

- Keep `inputs/registry.ts` and `viewers/registry.ts` type keys in sync — an
  editable type without a viewer degrades step previews to raw text.

> **DRIFT:** the two registries are NOT in sync today. Nine of 24 editable
> types have no viewer — `Record`, `RecordSelector`, `Workflow`,
> `WorkflowSelector`, `WorkflowInputMap`, `Array`, `Boolean`, `Cron`,
> `Interval` — so those step previews render raw text.

- Reference bindings must stay `{scope, source}` end-to-end (panel → chip →
  saved `Expr`); condition references address rows as
  `condition:<edgeId>:<side>:<rowIndex>`.
- `activeReferenceArgument` is injected from Builder.vue; inputs must tolerate
  its absence (default null ref) for reuse outside the builder.
