---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on:
  - client/web/unify/src/sections/taq/utils/taq-parser.ts
  - lib/vue/src/stores/useAutomationStore.js
  - lib/js/src/automation/types/trace.ts
touched-by:
  - client/web/unify/src/sections/taq/views/Builder.vue
  - client/web/unify/src/sections/taq/components/builder/form/FunctionForm.vue
  - client/web/unify/src/sections/taq/components/builder/form/TriggerForm.vue
tests:
  - client/web/unify/src/sections/taq/composables/useFlowEditor.history.test.ts
  - client/web/unify/src/sections/taq/composables/useFlowEditor.settings.test.ts
  - client/web/unify/src/sections/taq/composables/useFlowEditor.returns.test.ts
---

# TAQ composables

## Intention

The builder's logic layer, kept out of the components.

## Map

- `useFlowEditor.ts` — the entire editor model: load/save/exec a TAQ (loading ensures the TAQ's project's catalog alongside its project status), node/edge mutation (add, replace, delete-with-reconnect, branch outputs, gateway type, edge conditions), snapshot undo/redo covering the TAQ's own settings (`updateSettings`: enabled, name, description, labels, run as), dirty tracking, save conflicts (the update carries the TAQ's `updatedAt` through `useSaveConflict`; a `staleData` answer opens the dialog `Builder.vue` mounts, with `handleOverwrite` beside it), trace state, `getUpstreamResults` (reference panel sources incl. always-present invoker/runner system-user fields, each with its category's hue and, for a connector's step, its connector; several triggers merge into one Trigger group on the `global` scope), adding another trigger (wired to the first node every trigger reaches), adding a step where the triggers' lanes join (every lane leads into it), and references rebound to each node's own triggers: reached by several → `global`, by one → that trigger's handle; the Trigger group merges only the triggers that reach the step, `getTriggerProperties` (RunModal inputs: the named trigger's, or every trigger's; a namespace, module, record or page picker is prefilled only from a constraint holding an ID, never a handle), `triggerChoices` (the triggers a run can start from, in canvas order) and `exec(input, entryPoint)`, which names the trigger the run starts from (the server takes the first when none is named).
- `useSegmentForm.ts` — shared segment-form processing for FunctionForm/TriggerForm: flattens catalog segments into renderable inputs, resolves `context.dependsOn` (disabled placeholders, cascade-clears dependents on change, design-time reference resolution) and passes `context.listFields` to the input as `listFields`, detects aggregate types (FieldValueMap/WorkflowInputMap/Array). An input's placeholder asks for what the field takes: a typed-value field reads "Enter …", a selector "Select …", decided by the input registry rather than by a list kept here.

## When changing this

- Save serializes nodes/edges → `triggers`/`steps`/`paths`: existing backend
  IDs are preserved and new IDs minted above the current max so stored scope
  references (`step_<id>`) never break; end nodes become `termination` steps,
  carrying what the run returns there as their arguments;
  gateway edge order is meaningful (last = Else) and conditions ride on paths.
  Arguments and path conditions go through `utils/reference-binding` on the way
  out, because the `invoker`/`runner` scopes the panel offers are not scopes the
  runtime can resolve.
- Save sends back `keepSessions`, `runAs` and `ownedBy` as loaded: the server's update copies
  them straight across, so one left out is reset.
- After save the flow is re-parsed from the server response — local-only node
  state does not survive; a new TAQ rewrites the URL to its id.
- Delete keeps every parent a non-leaf: terminations are re-added and orphans
  (no incoming edge, non-trigger) are recursively removed.
- History is JSON snapshots of nodes, edges and settings, capped at 100; `isDirty` compares history index to
  last-saved index — bump `lastSavedHistoryIndex` on any new save path.
  Loading a TAQ starts a fresh history, so undo never reaches into the TAQ
  shown before.
- Exec runs with `trace: true` then fetches frames; frames match nodes by
  `handle` first, `stepID` fallback.
