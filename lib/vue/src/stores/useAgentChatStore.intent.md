---
kind: file
covers: useAgentChatStore.ts
backfilled: true
owner: fe
depends-on: []
touched-by:
  - lib/vue/src/components/agent/CAgentSidebar.vue
tests: []
---

# useAgentChatStore

## Intention

Session-local chat state for the agent sidebar: per-agent conversation tabs,
plus lazy-loaded server-persisted history — chats survive panel close and
section navigation.

## State owned

`availableAgents` (sorted, with an `activeAgentID` picked as the Assistant
starts: `startingAgent` for `assistant`; `updateAvailableAgent` puts a saved
agent in place of the one offered), `places` (what Home's Ask and the
Assistant start with and whether people pick another, handed over by the app
with `setPlaces` before the agents are read; `placeAgents(place)` and
`startingAgentID(place)` read them against the agents offered), per-agent
`conversations` tab lists + active tab index, per-agent `history` /
`historyLoading` / `historyLoadedAt`, and `queuedPrompt`: a question asked
somewhere else (the home page's Ask bar) waiting for the sidebar chat to send
it; `takeQueuedPrompt` returns it and empties the queue.

Runs: `running` (the person's runs in progress the server reports, by
conversation ID, from `syncRunning` and the `agentRun` websocket messages
`handleRealtime` takes), `unseenReply` (a run ended while the agent drawer was
closed; `markSeen` clears it), `unseen` (by conversation ID, a run that ended
while that conversation was not the one on screen in an open drawer;
`markConversationSeen` clears it, and a mounted chat showing it does) and `anyRunning`. A conversation tab showing a
run carries it as `run` while it goes. `attachRunning(agentID)` opens each of
the agent's runs no tab here shows and `followRun` reads its stream from the
start; `stopRun` asks the server to stop one, or, before it has a
conversation, marks it to be stopped once it does. `refreshConversation`
replaces a tab's messages with the stored ones.

## API surface consumed

`$SystemAPI.aiConversationList/Delete/Read/Running/Stop` and
`aiConversationStreamEndpoint` (message send is done by the sidebar component,
not the store).

## Consumers

`CAgentSidebar` and its conversation list, `CAgentSidebarButton`, and
the webapp shell (`App.vue`), which hands it the websocket's `agentRun`
messages and calls `syncRunning` on every (re)connect.

## Invariants

- Every agent always has at least one conversation tab; closing the last tab
  re-inits an empty one.
- Tab `id`s are monotonically increasing per agent (max+1) — used as keys.
- `openConversationFromHistory` focuses an already-open tab for the same
  conversationID, and reuses a single empty fresh tab instead of stacking.
- A conversation opened from history is `toChatMessages` of it: questions and
  replies with their times, each reply with its steps and duration as
  `activity` and its `thinking`. It carries the stored `title`, which
  `refreshConversation` brings in once the server has written one.
- A run started elsewhere is followed by one tab only: a conversation with a
  `run` is not attached again, and while a run this tab started waits for its
  conversation ID no run of that agent is attached.
- `deleteConversation` soft-deletes server-side, then prunes both history and
  any open tabs for that conversationID.
