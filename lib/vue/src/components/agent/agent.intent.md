---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on:
  - lib/vue/src/stores/useAgentChatStore.ts
touched-by: []
tests: []
---

# agent/

## Intention

The AI-agent chat UX, reused verbatim by every surface that talks to agents
(topbar sidebar, compose page block, agent preview). All conversation state
lives in `useAgentChatStore`; these components are the shared view over it.

## Map

- `CAgentChat.vue` — the full chat: agent picker, tabs, messages, composer, history.
- `CAgentSidebar.vue` / `CAgentSidebarButton.vue` — right-sidebar host + topbar toggle.
- `CChatMessages.vue` / `CChatComposer.vue` — message list and input; composer is
  also reused by chatbot/ (inbox reply box). An agent message may carry
  `thinking` (a collapsed block); links to this app's screens open in place.
  Its markdown is styled at chat size (`chat-md`) over the shared rich-text
  styles, which are sized for documents.
  While a run is in flight the list shows the thinking bubble and nothing of
  the run itself: no tool calls, no text as it is written.
- `CConversationTabs.vue` — multi-conversation tab strip.
- `translations.ts` — `AgentChatTranslations` contract + `makeAgentChatTranslations(t, prefix)`.
- `sidebarAgents.ts` — which agents the drawer offers: switched on, and listing one of the person's roles; a shipped agent (`meta.system`) listing none is for everyone signed in. With one agent the header shows its name instead of a picker.

## Contracts consumers rely on

- Zero i18n coupling: every caller passes a `translations` object built from
  its own key prefix via `makeAgentChatTranslations`. New strings extend the
  interface and every call-site prefix.
- CAgentChat props: `allowedAgentIDs` (allowlist — when set, agents resolve
  via API and bypass sidebar roles), `defaultAgentID`, `autoResume`, and
  `contextProvider` (callable whose result is sent as `context` on agentExec —
  how the page block attaches record/page IDs without UI changes).
- APIs arrive via inject (`$SystemAPI`, `$Auth`), never imports.
- CAgentChat runs a turn through `agentExecStream` when the injected client
  has it, for Stop and the conversation's ID as soon as it exists; the reply
  is added whole, when the run ends, to the conversation the run started in
  (switching tab or agent mid-run does not move it). Without the route it
  runs whole turns.
  The `run` translations (reasoning, stop, stopped) label this. A run that
  found no AI provider to use (none set up, or several and none chosen) shows
  a `setup` message instead of its error: a step and a link for someone the
  server says can fix it, "ask an administrator" for everyone else. The same
  message shows before anything is sent when the server reports the active
  agent's `setup` (an agent naming no provider carries one): it replaces the
  empty-chat text, and the composer is off with `setup.waiting` as its
  placeholder until the agent list is read again.
- A question queued in `useAgentChatStore` (`queuePrompt`) is sent by the
  sidebar chat, once it is mounted and has an agent, as a new conversation
  when the open one already has messages; the queue is then empty. A chat
  with `allowedAgentIDs` (a page block) never takes it.

## When changing this

Multiple surfaces share one store — verify sidebar, page block, and preview
after changes; a store-shape change breaks all three at once.
