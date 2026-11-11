---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on:
  - client/web/unify/src/sections/taq/utils/flow-constants.ts
  - client/web/unify/src/sections/taq/utils/taq-parser.ts
touched-by:
  - client/web/unify/src/sections/taq/views/Builder.vue
tests:
  - client/web/unify/src/sections/taq/components/flow/StepNode.tile.test.js
  - client/web/unify/src/sections/taq/components/flow/IssueBadge.test.js
  - client/web/unify/src/sections/taq/components/flow/EndNode.test.js
---

# TAQ flow canvas renderers

## Intention

Custom VueFlow node and edge components for the builder canvas. They render
graph structure and state only — all mutation goes back to the Builder via
events (`delete`, `replace`, edge `add`); nodes read the freshest data from
the passed `nodes` array, never from VueFlow's (possibly stale) props.

## Map

- A node with issues carries `IssueBadge` centred on its card's top right corner, clear of the menu, on a frame that grows with the card on hover and selection (the card is its `peer`): filled in the console's negative hue (`PILL_MEANINGS.negative`, as the dependency graph's problems pill), white warning glyph, its messages as the tooltip.
- Every node's icon is a `TaqTile` in its category's hue (`config/categories.js`), a connector's step's its connector's logo badged with the step's glyph: soft at rest, solid while the node is selected, top-aligned with the title and description beside it as in the console's header card, in the picker card's type, which the canvas shows at no more than its own size.
- `TriggerNode.vue` — flow root; shows trigger label and icon from the triggers catalog; context menu (replace, add another trigger, delete); the rightmost trigger carries the "Add trigger" card beside it. In a trace only the trigger the run started from is lit (`traceRan`); the others are dimmed like steps the run never reached.
- `StepNode.vue` — function step card; hover (or "show all") opens `StepPreviewPopover`; trace tint when executed.
- `BranchNode.vue` — gateway (exclusive/inclusive, each with its own icon) with N ordered outputs; per-path condition labels on edges.
- `IteratorNode.vue` — loop-over-collection step with two outputs: body (ends in a loop node) and done.
- `EndNode.vue` — leaf persisted as a termination step; a click opens its Returns form, and while open it wears the selected card's primary border and lift, as the step cards do.
- `LoopNode.vue` — non-selectable marker closing an iterator body.
- `AddableEdge.vue` — every edge type; a "+" emits `add {edgeId, source, target}` for mid-edge insertion, and stays available while a trace is on screen so a run can be read and edited at once; renders branch/iterator path labels, ancestor-highlight and trace-traversed styling. Edges from several triggers' runs into one node are lanes: each lane's "+" adds a step only that lane's trigger runs, and the first plain lane draws the join and, below it, the "+" that adds a step for every trigger (`add {join}`); the lanes' join line itself carries no "+". The drop from the join into the node is a path of its own, lit in a trace when that node ran (the injected `taq-node-ran`), whichever lane the run came down.
- `StepPreviewPopover.vue` — read-only config summary of a node: resolves the catalog definition and renders argument values via `form/viewers/registry` (references shown as chips, conditions via `conditionToSegments`).

## When changing this

- Trace props (`traceFrame`, `traceActive`) are display-only and gate styling
  alone, never whether an affordance is offered; which nodes and edges count as
  executed is decided by `utils/trace-path.ts`.
- Node dimensions must stay in sync with `NODE_DIMENSIONS` — dagre layout and
  viewport centering assume them.
