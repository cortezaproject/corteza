---
kind: folder
covers: recursive
owner: fe
depends-on:
  - client/web/unify/src/components/eventChain/ChainTree.vue
  - client/web/unify/src/components/eventChain/chain.js
  - client/web/unify/src/sections/admin/routes.js
  - client/web/unify/src/sections/project/config/changelog.js
  - client/web/unify/src/sections/project/utils/time.js
  - lib/vue
touched-by:
  - client/web/unify/src/sections/admin/components/Dashboard/eventLabel.js
tests:
  - client/web/unify/e2e/sections/admin/event-log-chain.spec.ts
---

# Event log

## Intention

The audit trail people read as the **event log** (the code, API, permission
and tables keep the `actionlog` name). It lets an admin answer, for any event:
who acted, through what (an agent, an auth client, on whose behalf), in which
project, what changed, and what caused it — the chain of events it belongs to.
Strictly a viewer: no mutation of any kind.

## Data touched

- `$SystemAPI.actionlogList` — the list and its filters (time, user, origin,
  resource type or one resource, action, minimum severity, agent, auth client,
  project) and a whole trace by `traceID`.
- `$SystemAPI.actionlogReport` grouped by `action` — the actions logged for
  one resource type, for the action filter.
- Name reads for what an entry names by ID: users, agents, auth clients,
  projects, roles, and the resource acted on (`names.js`).

## Map

- `List.vue` — the screen (route target, own sidecar).
- `EntryDetails.vue` — an event's panel: who acted (user, on behalf of,
  through agent, through client, impersonated by, roles held), when and where
  (time, origin, project, IP address, request, trace and event IDs), what
  happened (type chip, action, severity pill, description, error, the
  resource's key without its `corteza::` prefix), what changed (before → after per field), the state before the
  change folded, and the remaining recorded details.
- `components/eventChain/ChainTree.vue` (shared with the project event log)
  — the event's trace as a timeline: a rail of dots in the order things
  happened, each entry timed from the first and saying what caused it, the
  event marked "This event" with its dot filled; picking an entry shows its
  details in the panel above. `List.vue` gives it the trace read and the
  wording. An event alone in its trace says nothing set it off and it set
  nothing off; one logged without a trace says so instead.
- `components/eventChain/chain.js` — builds the tree of causes from
  `parentActionID`; routine leaves (Info and quieter, nothing under them) fold
  into one row per cause, except the event and the path to it.
  `buildTimeline` lays the tree out in time order, each row keeping its cause
  and depth.
- `names.js` — reads and caches names per page; a record and a module field
  are named by their module.
- `params.js` — the list request and the time ranges.
- `vocab.js` — resource/action/origin/severity labels mirroring the server.

## When changing this

- Keep `vocab.js` in sync with server resources and actions — a new one
  otherwise shows as its key, without the `corteza::` prefix. It is the vocabulary beyond this folder too:
  the admin dashboard's `eventLabel.js` words events from it.
- An NG automation is a TAQ wherever this screen words it.
- The log can be huge: the list pages 50 at a time on the `beforeActionID`
  cursor, and a trace reads at most the store's 1000-entry ceiling, saying so
  when cut off.
- Names come from historical IDs: a failed read is silent and leaves the ID
  (a person, agent, client, project, role) or no name (a resource).
- The production log policy drops Info, so folded rows mostly show on
  instances that keep it.
