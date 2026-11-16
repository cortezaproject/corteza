---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on:
  - lib/js
touched-by:
  - client/web/unify/src/App.vue
  - lib/vue/src/components
tests:
  - client/web/unify/src/sections/compose/stores/module.test.ts
  - client/web/unify/src/sections/compose/stores/record.test.ts
  - client/web/unify/src/sections/compose/stores/namespace.test.ts
---

# Shared stores

## Intention

These Pinia stores are THE app-wide source of truth for cross-section data.
The unify shell instantiates them and preloads the bounded ones once on mount
(applications, notifications, workflow prompts, RBAC, namespaces, first 500
users). Sections and lib components consume these stores and must never
re-create their own copies; per-store contracts live in the sidecar docs.

## Map

- useAgentChatStore.ts — per-agent chat tabs, server-persisted conversation history, and the person's agent runs in progress on any screen.
- useChatStore.ts — messaging between people: the person's rooms and private conversations, the messages of the ones opened, and what is unread.
- useAgentStore.js — AI agent list cache.
- useApplicationsStore.js — application list; unify menu visibility + enabled/disabled path checks.
- useAutomationStore.js — TAQ automations list + function/trigger catalog.
- useChartStore.js — compose charts per active namespace, cache-first picker loads.
- useChatbotStore.js — chatbot list cache.
- useModuleStore.js — compose modules, multi-namespace cache with one "active" namespace; modules carry their namespace when the namespace store holds it.
- useNamespaceStore.js — compose namespaces, preloaded by shell.
- useNotificationsStore.ts — notification list, unread counts, realtime message handling.
- usePresenceStore.ts — who else is on this tab's page: the shell keeps its place (`setPlace`: screen — the route path — and container RBAC path), screens `register` the RBAC resource paths they edit (`usePresence`) and `setEditing`, and the whole place — resources, screen, container, activity — is declared to the server over the websocket whenever it changes and again on every `connect`. `handleRealtime` takes each `presence` message as the new `people` (id, name, activity) — the server's list of the others on the same screen who have nothing open there the viewer may not read, keeps the names it hears (`nameOf`), and keeps the latest write by somebody else per open resource (`resource.changed`, surfaced as `latestChange`); a screen registers its loader with its resources so `reload(resource)` can take the stored version, `dismiss` drops a change, and a screen registering again or leaving clears its changes. `sendTyping(resource, thread, stop)` says this person is writing into a thread (a comment module, by RBAC path) on a resource open here, or stopped; each `typing` message the server passes on is kept per resource and thread until a stop or until `TYPING_HOLD` passes without another, and `typingOn` answers who is writing there, in the order they started. Nothing is stored.
- usePageLayoutStore.js — compose page layouts per namespace.
- usePageStore.js — compose pages per namespace, tree/reorder/reparent ops.
- useRecordStore.js — compose records + label cache for viewers (see sidecar: findByID vs resolveRecordLabels).
- useRightSidebarStore.ts — which right-sidebar panel is open (single-slot).
- useUserStore.js — user cache; dedup-aware resolveUsers, shell preload.
- useWorkflowPromptsStore.ts — pending workflow user-prompts, resume/cancel.
- useWorkflowStore.js — workflow list cache.

## When changing this

- Stores get API clients via `inject('$SystemAPI'|'$ComposeAPI'|'$AutomationAPI')`
  — they only work inside apps bootstrapped with the API plugins (tests provide
  mocks via Pinia).
- Cache-guarded loads (`loadFor`, preloads) are a contract: pickers rely on not
  refetching per open. Section-local state stays in section store folders.
- The compose stores (page, pageLayout, module, chart, namespace) load once,
  from `Namespace/View.vue`'s `prepareNamespace()`. Three read shapes:
  `getByID` / `getByPageID` are cache-only and answer `undefined` for anything
  created since; `findByID` / `findByPageID` are cache-first; `{ force: true }`
  always fetches. `load()` and `updateSet()` only add — `load({ clear: true })`
  or a forced fetch is what removes a deleted resource. An option a store does
  not declare is dropped in silence, so grep the store before believing a call
  site. Editors fetch their own resource and nothing else.
