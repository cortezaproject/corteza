---
kind: file
covers: Editor.vue
owner: fe
depends-on:
  - lib/vue/src/components/agent/CAgentChat.vue
  - client/web/unify/src/sections/agentic/components/AiTrace.vue
  - client/web/unify/src/sections/agentic/components/AgentToolDialog.vue
  - client/web/unify/src/sections/agentic/composables/useEditorSplit.js
  - client/web/unify/src/sections/agentic/toolAccess.js
  - lib/vue/src/stores/useAgentStore.js
touched-by:
  - client/web/unify/src/sections/agentic/index.js
tests:
  - client/web/unify/src/sections/agentic/views/Editor.test.js
---

# Agentic Editor view

## Intention

The agent workbench: configure an agent and converse with it side-by-side,
inspecting every execution decision — so tuning and testing happen in one
screen without saving round-trips elsewhere.

## UX capabilities

- One `CEditorSections` stack, no outer card or tabs; the rail lists the config sections under Configure and Exec and History under Operate, each opened in place of the sections. Toolbar above the sections (edit mode, hidden while a view is open): an Active/Inactive status pill and the permissions button (`canGrant`).
- Config sections: general identity + labels; execution (LLM provider → model — both form-validated required, revalidated on selection change; with no provider to choose, a two-line warning under the provider field says none is available, then links to adding one in a new tab, or says to ask an administrator without `llm-provider.create`, and the dropdown's footer carries the same link — optional effort (quick / balanced / thorough, unset is the model's default), optional temperature toggle, iteration/context/output/timeout limits, the timeout a `CInputDuration` with "No limit" for empty); behavior (system prompt — form-validated required — and guardrails); knowledge bases; access (the namespace the agent works in, the tools it holds, and the TAQs and workflows it may set off — the namespace leads because it bounds the rest); TAQ and workflow access lists with per-entry descriptions (names resolved via `$AutomationAPI`); invocation (user chat + sidebar roles, system + service account).
- Exec view (Inspect): `AiTrace` for the conversation the chat has open, built per conversation ID from the chat's `turn` events (each turn's decisions, tool calls and token use, and the prompt it ran with); opens itself on the first trace. The server stores no trace, so a conversation reopened here shows the prompt it was stored with and no exchanges.
- History view (edit mode): past `aiConversation`s, row click opens one in the chat; Usage's conversation link does the same; a run made in Messaging has no conversation left to open, so its row is labelled Messaging and links to the room, in a new tab, for someone in it, and says only that it is a conversation they are not in for anyone else.
- Right: resizable, persisted chat column holding the Assistant's chat (`CAgentChat`) offering this agent alone (`allowedAgentIDs`), its conversation list a card beside it (`beside`), folded until ☰ (`listOpen: false`) so it never covers the form unasked; the agent's conversations are the drawer store's, but the chat keeps its own active agent, so testing here never moves the drawer. Placeholder in create mode; below a 1024px viewport it is a drawer (`CEditorAside`) opened by the toolbar's Open chat button, its conversation kept while closed.
- Unsaved-changes guard; delete gated by `canDeleteAgent`; create redirects to the edit route.
- Deployment opens with where and to whom the agent is offered: "Offered in"
  ticks Home's Ask and the Assistant with its drawer, stored as the places it
  is left out of (`meta.offer.notIn`, absent while it is offered in both, so
  the editor opens clean), then "Offered to" (everyone signed in, or the
  roles and people chosen). What each place starts with is Admin › Assistant.
- Deployment carries "Show thinking in chat" (`meta.hideReasoning`), "Show tool usage in chat" (`meta.hideToolUsage`) and "Show views in chat" (`meta.hideViews`), each stored inverted so an agent without it shows all three: turning one off stores true, turning it back on removes the key. Off, the chats leave out the agent's thoughts, its tool calls and every tool name, or the tables, charts and cards its tool results are drawn as (an approval's change table stays). Every save hands the saved agent to the chat drawer's store, so an open drawer follows it without a reload.
- A shipped agent (`meta.system`) is read-only except Status, Labels, Rules, Knowledge topics, Deployment, In chat (thinking, tool usage, views, files, scans) and the provider, model, effort, temperature and limits it runs with; its name, handle, icon, description, prompt, platform rules, works-in and tools are the release's, and a new release keeps what an admin set: a note says so, Delete is hidden, the provider is required as on any agent, and the model is not (a shipped agent with none runs on its provider's default model). The provider field shows only what the agent names, never a stand-in for an empty one. Describes the open agent to the Assistant (`useAgentScreen`).

## Access panel

- **Works in** — one namespace (`access.allow[0]`), every tool confined to it; empty means whatever the invoker can reach. Changing it runs `confineTo`, which drops tool narrowings naming the old namespace, and a warning says how many lost one.
- **Tools** — the catalog comes from `mcpListTools`; grants are edited in `AgentToolDialog` (a staged `draft`, applied on Apply, never written through) and read back as a readout beside it. Per-tool notes and namespace/module narrowings live in the dialog.
- The readout is a cross-tab from `summaryOf`: one row per subject, and two column groups over the same tools — permission (`Always allow` / `Needs approval`) and risk (`Reads` / `Writes` / `Deletes`) — separated by a rule, so each group sums to its row. Every column is a fixed width and centres its glyph and its count, so a highlight band is the same size whatever number sits in it. Each is headed by its glyph alone, tooltipped with the dialog's own `mode.*` and `risk.*` sentences, so the two surfaces share one notation. The box carries no fill and no padding of its own — the inset is on the cells, so a lit row reaches the border rather than floating inside it. A row lights under the pointer, and hovering a column's head lights that column down to the total.
- A column with nothing in it shows a dash, in the subject rows and in the total alike. The ruled `All tools` row is dropped where there is only one subject, which is already its own total.
- The readout is guarded on the catalog having loaded — a configured agent must not read as holding nothing while the fetch is in flight, or for good if it fails.
- Access is deny-by-default, so a total of zero is an agent that refuses every question; that state shows the `inheritsHelp` message instead of the table.

## Routes

`agentic.create` at `/agentic/create`, `agentic.edit` at `/agentic/:agentID/edit`; watching the `agentID` param resets the traces and dialog state before reloading; the chat is keyed by the agent, so it starts over too.

## Presence

While the screen is open it declares its resource's RBAC path through
`usePresence`; the shell's presence avatars show the others on the same page,
each only to people who may read what they have open there, and a second tab
of the same person does not count. The same call hands the shell the screen's
loader, so when somebody else saves the resource the strip beneath the topbar
can reload it on request.

## Save conflicts

A save carries the resource's `updatedAt` (`createdAt` until the first update)
through `useSaveConflict`; when someone saved in between, the server's
`staleData` answer opens `CSaveConflictDialog` — Keep editing, Overwrite with
mine, or Reload (the screen's own loader) — instead of a failure toast. Every
other save error reaches the toast it always did.

## When changing this

- Save serializes with a JSON replacer that strips `_moduleOptions`/`_loadingModules`, the UI-only keys `CInputKnowledgeBase` hangs on a knowledge-base namespace context — any new helper key stored on the agent must be stripped there too.
- `agent.access.tools` is the only tool state; the dialog stages its own copy and emits the whole list back on Apply. What a grant resolves to is `toolAccess.js`'s to say, never recomputed here.
- The provider/model `CFormGroup`s carry a `name` only for resolver error display; their inner selects are severed from PrimeVue form binding (`novalidate`, see the shared-input doc), so the resolver must read those values from `agent`, never from form `values`.
