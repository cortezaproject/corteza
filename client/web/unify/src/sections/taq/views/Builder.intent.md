---
kind: file
covers: Builder.vue
owner: fe
depends-on:
  - client/web/unify/src/sections/taq/composables/useFlowEditor.ts
  - client/web/unify/src/sections/taq/utils/taq-parser.ts
  - client/web/unify/src/sections/taq/utils/trace-path.ts
  - lib/vue/src/stores/useAutomationStore.js
touched-by:
  - client/web/unify/src/sections/taq/index.js
  - client/web/unify/src/sections/admin/views/automation/Taq/Editor.vue
tests:
  - client/web/unify/e2e/sections/taq/builder-edits.spec.ts
  - client/web/unify/e2e/sections/taq/builder-triggers.spec.ts
---

# TAQ Builder view

## Intention

The graph editor for one TAQ: compose triggers, action steps, branches and
iterators into an executable flow on a VueFlow canvas, then run it in place
and inspect the execution trace. This screen owns the whole
trigger/action/query building UX; all state and persistence logic lives in
`useFlowEditor` — the view wires canvas, panels and dialogs together.

## UX capabilities

- Auto-laid-out canvas (dagre): trigger, step, branch, iterator, end and loop nodes; every edge carries a "+" to insert a node mid-flow; empty state prompts for the first trigger. A TAQ may have several triggers: they sit in one row, and an "Add trigger" card beside the rightmost one (or a trigger's menu) adds another. Each trigger's lane leads down to where the lanes join; a lane's "+" adds a step only that trigger runs, and the "+" below the join adds one every run passes through. Layout is always automatic by design — nodes are never draggable or manually positioned; the graph's shape derives solely from flow structure.
- Node picker dialog (step palette): triggers and function steps grouped from the `useAutomationStore` catalog, searchable; also used to replace an existing node in place (trigger↔trigger, step↔any step kind) and to add another trigger.
- Selecting a node opens the resizable config sidebar (segment-driven forms, constraints, gateway type, branch conditions, metadata) and highlights the ancestor path; clicking an argument's link opens the reference panel to bind upstream outputs (`{scope, source}`) to arguments or condition sides — including condition rows addressed as `condition:<edgeId>:<side>:<rowIndex>`.
- Run: always a traced run, so it is offered on a TAQ that is turned off too (the server requires update permission for it); dirty flow forces save-first dialog; with several triggers the run starts from the one picked in RunModal (the first by default) and the modal always opens to pick it; trigger properties (or agent-trigger input schema) collected via RunModal, else executes directly. Trace overlay shows status/duration banner (naming the trigger the run started from when there are several), per-node executed tint, traversed edges, and a per-step I/O TracePanel for the selected node.
- Toolbar: back, zoom in/out/fit (`pi-expand`, as the dependency graph; also middle-mouse double-click): fitting places the flow, with the Add trigger card, in the part of the canvas the top-left cards and open side panels leave uncovered, zooming a small flow in up to 150% and a large one out to 20%; a TAQ opens fitted the same way but at no more than 100%, so its steps read at the picker's size, undo/redo, save (Ctrl/Cmd+S). Delete/Backspace removes selection (with confirm from node menus); unsaved-changes route guard.
- Header controls: enabled toggle, Run As user, per-TAQ permissions button, "show all configurations" preview toggle; topbar title click opens `TaqConfigModal` to edit name/description/labels/runAs. The TAQ's own settings — enabled, name, description, labels, run as — are edits like any change to the graph: they undo and redo, mark the TAQ unsaved, and reach the server only through Save; the dialog's Apply only edits.
- Describes the TAQ (name, state, steps, the selected step) to the Assistant while open (`useAgentScreen`), so "this" in a question means it.

## Data touched

`$AutomationAPI` `ngAutomationRead/Create/Update/Exec/ExecutionTrace` (through
`useFlowEditor`); `useAutomationStore` catalog of the TAQ's own project — the
held catalogs are cleared on mount, so each visit reads afresh, and the shell
does not preload one; `useRightSidebarStore` (`taq-config` panel key)
so only one right panel is open shell-wide.

## Routes

`taq.builder` at `/taq/builder` (new TAQ) and `taq.builder-edit` at
`/taq/builder/:id`. Loading an existing TAQ ensures its project's catalog
(through `useFlowEditor.load`); a new TAQ ensures the catalog of its
`?projectID`, or the one outside projects. `:id` is watched so sidebar
navigation between TAQs reloads in place. Saving a new TAQ
`router.replace`s to its id URL. The admin automation/Taq editor deep-links
here in a new tab; back returns to `/taq`.

## Presence

While the screen is open it declares its resource's RBAC path through
`usePresence`; the shell's presence avatars show the others on the same page,
each only to people who may read what they have open there, and a second tab
of the same person does not count. The same call hands the shell the screen's
loader, so when somebody else saves the resource the strip beneath the topbar
can reload it on request.

## Save conflicts

A save carries the resource's `updatedAt` (`createdAt` until the first update)
through `useSaveConflict`; when someone saved in between, the server's
`staleData` answer opens `CSaveConflictDialog` — Keep editing, Overwrite with
mine, or Reload (the screen's own loader) — instead of a failure toast. Every
other save error reaches the toast it always did.

## When changing this

- The catalog — the TAQ's project's — must be loaded before parsing a flow:
  icons, forms, upstream results and the configured connections a step may
  pick all resolve against it.
- End nodes are real termination steps on save; that is what lets a reached
  End resolve from its own trace frame (`utils/trace-path.ts` owns the rule —
  the view only supplies its reactive state). Selecting one opens the config
  sidebar with only what the run returns when it ends there (`EndReturnsForm`);
  an End is never renamed or deletable directly.
- `provide('activeReferenceArgument')` is the contract deep inputs
  (DynamicInput, CInputFieldValueMap, condition rows) rely on for active-link
  state — keep it when restructuring.
- Selection is VueFlow-owned but node data must be re-looked-up from
  `editor.nodes` (VueFlow selection refs go stale after updates).
