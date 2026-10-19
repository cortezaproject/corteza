---
kind: file
covers: TaqRun.vue
owner: fe
depends-on:
  - client/web/unify/src/sections/admin/views/automation/Session/runs.js
touched-by:
  - client/web/unify/src/sections/admin/routes.js
tests:
  - client/web/unify/e2e/sections/admin/automation-runs.spec.ts
---

# TAQ run view

## Intention

Inspect a single TAQ run — what ran, when, started by whom, and the step it
failed on.

## UX capabilities

- Read-only detail: the TAQ (linked to its editor), status pill, run ID, who started it, start and finish times with the duration, event and resource type.
- The run's error as its own panel when it has one.
- Its steps, each with its kind, duration and the error it stopped on, when the run kept them (a traced or a failed run); otherwise says there are none.
- Actions: open the TAQ in the builder (new tab), open the TAQ's editor.

## Routes

`automation.sessions.taq` at `/automation/sessions/taq/:runID`; back navigates to `automation.sessions`. A run of the workflow engine redirects to `automation.sessions.view`; a fetch failure back to the list.

## When changing this

- Steps are best-effort: a run without them still renders in full.
