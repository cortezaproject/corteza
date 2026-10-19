---
kind: file
covers: List.vue
backfilled: true
owner: fe
depends-on:
  - lib/vue/src/composables/useResourceList.ts
touched-by:
  - client/web/unify/src/sections/admin/routes.js
tests: []
---

# Session List view

## Intention

One place to see what automation executed and with what status, across both
engines: TAQ (Trigger Action Query) executions and classic workflow sessions.

## UX capabilities

- Two tabs, each paged 50 at a time, newest first, and refetched on activation: TAQ executions (`ngAutomationAllExecutions`, cursor-paged on the server, filtered by string status and automationID) and workflow sessions (`sessionList`, filtered by numeric status code 0–5, sessionID, workflowID).
- The workflow tab mirrors its paging and filters into the URL; the TAQ tab keeps its own, so neither reads the other's query.
- Status tags with per-engine severity mapping; both tabs hide the text search.
- Workflow-session rows open the session detail view; TAQ rows are not clickable (no detail yet).

## Routes

`automation.sessions` at `/automation/sessions`; rows navigate to `automation.sessions.view` with `sessionID`.

## When changing this

- The two tabs have distinct status vocabularies — TAQ statuses are strings (created/running/…), workflow filter statuses numeric codes. Don't unify without a server-side contract change.
- TAQ executions have no detail view yet — deliberate; extend the TAQ tab, not the workflow path, when adding one.
- The TAQ list is the stored runs (`automation_ng_executions`): every run from its start, kept for its TAQ's `keepSessions` (forever when 0), so it outlives a restart. The server sorts it newest first and takes no sort.
