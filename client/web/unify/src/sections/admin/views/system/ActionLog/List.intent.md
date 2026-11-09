---
kind: file
covers: List.vue
owner: fe
depends-on:
  - client/web/unify/src/sections/admin/views/system/ActionLog/vocab.js
  - client/web/unify/src/sections/admin/views/system/ActionLog/names.js
  - client/web/unify/src/sections/admin/views/system/ActionLog/params.js
  - client/web/unify/src/sections/admin/components/Dashboard/eventLabel.js
  - lib/vue
touched-by:
  - client/web/unify/src/sections/admin/routes.js
tests:
  - client/web/unify/e2e/sections/admin/event-log-chain.spec.ts
---

# Event log list

## Intention

Let an admin find an event and follow it: what happened, who did it and
through what, and what it set off. Strictly read-only.

## UX capabilities

- Four columns, newest first:
  - **When** — relative ("2 minutes ago") over the date, the full timestamp
    on hover.
  - **Event** — an icon for an error or a warning, the event in words
    ("Record update"), the name of what it acted on (a record by its module),
    and the description when it says more than the event and an ID.
  - **Who** — the user, and under it "via" the agent and auth client.
  - **Project**.
- Event, Who and Project wrap and take the room the other columns leave, so the table
  fits its view; a long name or handle breaks anywhere.
- The toolbar: a time range (any time, last hour, 24 hours, 7 days, 30 days,
  or a custom from–to) and a Filter button opening user, resource type,
  action, severity ("at least") and origin. With a resource type picked, the
  action list offers only the actions logged for that type.
- Every filter set shows as one removable chip above the table, the shared
  `CResourceList` chip row; one resource's chip adds its ID when its name is
  its parent's or unknown. A picked user, agent, client or project is read by
  its chip, so it shows a name even when no loaded event names it.
- Clicking a value in a row filters by it, and clicking it again clears it:
  the event's words by resource type and action, the resource's name by that
  one resource (its history), the user, agent, client or project by itself.
- Any filter change goes back to the first page. The table's own pager pages
  on the cursor (`useCursorPages`): First, Previous, Next while the last page
  came back full, a per-page choice, and the rows shown ("51 – 100") without a
  total; no page numbers, no search box.
- Expanding a row shows the event's details and its chain of causes
  (`EntryDetails`, `ChainTree`); the panel spans the visible width of the
  table, less its cell's padding, and never widens it.

## Routes

- `system.actionLog` → `/system/event-log`; `/system/action-log` redirects
  to it.

## When changing this

- Cursor = `beforeActionID` of the last loaded row; keep append semantics
  and the `loadSeq` stale-response guard when touching `load()`.
- One resource picked from a row is not in the type list; it is added as an
  option of its own, or the filter renders blank.
