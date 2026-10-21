---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on:
  - lib/vue/src/composables/useResourceList.ts
touched-by:
  - client/web/unify/src/sections/admin/routes.js
tests:
  - client/web/unify/e2e/sections/admin/automation-runs.spec.ts
---

# Automation — Sessions / executions monitoring

## Intention

Observability for automation runs: one place to see what executed, its status,
and why it failed. Covers both engines — TAQ (Trigger Action Query) executions
and classic workflow sessions — in one list, with a detail view for each.

## Map

- `List.vue` — one list of the runs of both engines (see `List.intent.md`).
- `TaqRun.vue` — TAQ run detail with its steps, and stop while it runs (see `TaqRun.intent.md`).
- `View.vue` — read-only workflow-session detail with cancel (see `View.intent.md`).
- `runs.js` — a run's status severity, engine icon, duration, label and routes, shared by the list and the TAQ run view.
- `RunKindChip.vue`, `RunStatusPill.vue` — a run's engine and status as the runs screens show them.

## Data touched

- `$AutomationAPI`: runList/runRead (list, TAQ run), ngAutomationExecutionTrace (TAQ run steps), ngAutomationRead/StopExecution (stopping a TAQ run), ngAutomationList/workflowList (automation filter), sessionRead/Cancel (workflow detail).
- `$SystemAPI.userRead` — best-effort startedBy resolution.

## When changing this

- The engines' own statuses (strings vs numeric codes) are mapped onto five
  shared ones on the server (`types.RunStatuses`); the screens show only those.
- Both engines' runs are stored from their start and purged past their automation's
  `keepSessions`; a run's step frames are kept only when it was traced (in memory,
  30 minutes) or, for a TAQ, when it failed.
- Screen-level contracts (paging, filters, cancelability) live in the sidecars.
