---
kind: folder
covers: '.'
owner: fe
depends-on: []
touched-by:
  - client/web/unify/src/router/index.js
  - client/web/unify/src/App.vue
tests: []
---

# Sections — the section contract

## Intention

Feature areas of the unified app. Each section is a self-contained module the shell
consumes via a fixed contract; adding a section = drop a folder + register it in
`index.js`. Each section folder carries its own intent doc.

## Contract (what a section's `index.js` default export declares)

- `id` — unique section id; also used as `route.meta.section` on its routes.
- `app` — **required.** The `unify.url` of the registry application that gates entry: the router admits the user only if they hold `access` on it. `null` marks a section every authenticated user reaches (home alone, where a user with no applications lands). A section declaring neither is denied — the omission fails closed, and `sections.access.test.js` catches it.
- `perApp` — optional. Marks a section that serves one registry application per route rather than being keyed to one: it declares `app: null` and the gate asks the application named in the route instead (`app` alone). Both the router and the app menu take this branch, so a tile is offered on the same grant that admits it.
- `routes` — flat route list; paths prefixed with the section's base, route names namespaced (`<id>.` prefix). Uniqueness is convention-only, nothing enforces it.
- `sidebar` — optional left-sidebar component; routes may opt out with `meta.hideSidebar`.
- `topbar` — optional topbar setting overrides merged over `ui.topbar` settings.
- `topbarHidden(route)` — optional; true leaves the route without the topbar.
- `profileItems(t)` — optional extra profile-menu items.
- `agentContext(ctx)` — optional agent-context enrichment.
- `presenceContainer(route)` — optional: the RBAC path of the namespace or project a route is in, which presence shows somebody on the page only to those who may read (compose, project).

## Map

- `agent-screen.test.js` — every editor of something the Assistant works on registers a screen description.
- `index.js` — section registry: ordered `sections` list, flattened `routes`, `sectionById()`.
- `home`, `agentic`, `workflow`, `taq`, `admin`, `compose`, `chatbot`, `project`, `desk`, `compliance`, `assistant`, `messaging`, `app`, `one` — the sections (order = app-list order). `project` is WIP in parts; its locked contracts live in `project/project.intent.md`. `desk` (the Service Desk) and `compliance` (what a project owes its regulators) are applications of their own, opened like `project` to whoever works on some project. `assistant` is the assistant's own application (see `assistant/assistant.intent.md`). `messaging` is messaging between people, an application of its own (see `messaging/messaging.intent.md`). `app` is the per-application section (see `app/app.intent.md`). `one` ships switched off (see Access).
- `dev` — developer tools, registered only when `import.meta.env.DEV`, so a production build neither routes nor bundles it. `/dev/blocks` is the gallery of lib/vue's blocks, read from the `*.gallery.ts` beside each; gated on the Admin application like any section, and offered in no menu.

## Access

Two operations, two questions. `read` on the registry application decides whether
it appears in the app menu; `access` decides whether the section can be opened.
Granting `access` without `read` is a dead grant — the shell resolves the section
through the read-filtered list, so an application the user cannot see is one they
cannot enter.

The gate is the router's, not a view's: it resolves before the section's view
mounts, so a refused section issues no requests. It is a usability boundary, not
the security one — every endpoint behind it enforces its own permissions.

A `perApp` section has no registry application to ask either question of. Its
routes each name one, and that application answers both: `read` puts it in the
menu, `access` opens it. There is nothing to provision for such a section — the
applications it serves are created by users.

A third state is the application being switched off. `enabled: false` is not a
permission: the section stays registered and routable, and entry lands on the
disabled screen rather than the view. A section may therefore ship complete and
unreachable, which is how `one` exists for the installations that still want it
without offering it to the ones that do not.

## When changing this

- Contract changes here ripple into App.vue, the router, and every section — update all of them together.
- A new section must declare `app`, and its registry application must exist in `server/provision/101_applications/` — unless it is `perApp`, which provisions nothing.
