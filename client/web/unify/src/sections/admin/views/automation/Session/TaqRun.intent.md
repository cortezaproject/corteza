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
failed on — and stop it while it is still queued or running.

## UX capabilities

- Detail: the TAQ (linked to its editor), status pill, run ID, who started it, start and finish times with the duration, the trigger the run started from (its name, read from the TAQ, else its handle), event and resource type.
- The run's error as its own panel when it has one.
- Its steps, each with its kind, duration and the error it stopped on, when the run kept them (a traced or a failed run); otherwise says there are none.
- Actions: open the TAQ in the builder (new tab), open the TAQ's editor (its name, a new tab); stop the run — offered only while `completedAt` is unset and the TAQ's `canManageNgAutomationExecutions` is set, then the run is reloaded. A refusal (the run ended meanwhile) is the server's own message.

## Routes

`automation.sessions.taq` at `/automation/sessions/taq/:runID`; back navigates to `automation.sessions`. A run of the workflow engine redirects to `automation.sessions.view`; a fetch failure back to the list.

## When changing this

- Steps are best-effort: a run without them still renders in full.
- A run is stoppable only while `completedAt` is unset — keep it derived from that, not from status strings, as the workflow session view does.
- The TAQ is read only for a run that names its trigger or is unfinished — for the trigger's name and the permission flag; a failed read hides Stop, shows the trigger's handle, and leaves the rest of the page as it is.
