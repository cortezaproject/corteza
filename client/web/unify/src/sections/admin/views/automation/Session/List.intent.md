---
kind: file
covers: List.vue
backfilled: true
owner: fe
depends-on:
  - lib/vue/src/composables/useResourceList.ts
  - client/web/unify/src/sections/admin/views/automation/Session/runs.js
touched-by:
  - client/web/unify/src/sections/admin/routes.js
tests:
  - client/web/unify/e2e/sections/admin/automation-runs.spec.ts
---

# Session List view

## Intention

One place to see what automation ran and how it ended, across both engines:
TAQ (Trigger Action Query) runs and workflow sessions, in one list.

## UX capabilities

- One list of the runs of both engines (`runList`), newest first, paged 50 at a time on the server's cursor; the footer counts runs.
- Columns: automation (its name, linked to its TAQ or workflow editor in a new tab), type (a TAQ or Workflow chip), status, duration, trigger (event and resource type), started by, started at.
- One status vocabulary for both engines — running, waiting, completed, failed, cancelled — as status pills.
- Filters: type is one pick from a radio list led by Any type; status is checkboxes, any number ticked, none meaning all (no "All" option); automation is one pick (TAQs and workflows, disabled ones included). Each is mirrored into the URL. No text search.
- A type or status reads the same wherever it shows — row, filter menu, active-filter chip: the type chip (`RunKindChip`) and the status pill (`RunStatusPill`); an automation carries its engine's icon in the picker and its chip.
- A row opens its run: a TAQ run its own page (`TaqRun.vue`), a workflow run the session view.

## Routes

`automation.sessions` at `/automation/sessions`; rows navigate to `automation.sessions.taq` with `runID` or `automation.sessions.view` with `sessionID`.

## When changing this

- The server filters by one type, so the type filter holds at most one.

- The server maps each engine's statuses onto the shared five and filters by them; the list never sees an engine's own status.
- The runs are the stored ones (`automation_ng_executions`, `automation_sessions`): every run from its start, kept for its automation's `keepSessions` (forever when 0), so they outlive a restart. The server sorts them newest first and takes no sort.
