---
kind: folder
covers: recursive
owner: fe
depends-on:
  - lib/vue/src/components/agent/CAgentChat.vue
  - lib/vue/src/components/agent/CAgentConversations.vue
  - lib/vue/src/stores/useAgentChatStore.ts
touched-by:
  - client/web/unify/src/sections/index.js
  - client/web/unify/src/App.vue
  - client/web/unify/src/sections/home/views/Home.vue
  - client/web/unify/src/sections/home/components/NowActions.vue
tests:
  - client/web/unify/src/sections/assistant/access.test.js
  - client/web/unify/e2e/sections/assistant/assistant-app.spec.ts
  - client/web/unify/e2e/sections/assistant/assistant-settings.spec.ts
---

# Assistant section

## Intention

The assistant as an application of its own, so it is controlled like any
other: switched on or off, listed, opened only by whoever holds `access` on
it, and settable as someone's home. Its page is the person's conversations
with the assistant; the topbar's drawer and Home's Ask are the same
assistant and stand or fall with it.

## Contract

- `id: 'assistant'`, gated on the registry application `assistant/`
  (provisioned as Assistant, listed and switched on, with no rule of its own:
  the roles that open every application open it, anyone else is granted it).
- `/assistant` (`assistant`): the conversation list in the section sidebar
  (`CAgentConversations`, open on a first visit), the chat beside it
  (`CAgentChat` with `listPlacement: 'none'`) on the page's own background,
  in a centred column at most 860 px wide, not in a panel. Its header (the
  open conversation and its agent) is the topbar's title (`headerTo`). The
  assistant's replies are in the surface colour (`chat-reply`). Opened on its own it picks up the latest
  conversation; opened from Home (`history.state.resume === false`) it shows
  the question asked or the conversation chosen there. The topbar's drawer
  button is hidden here. While the instance has switched the assistant off,
  the page sends the person Home (`?denied=assistant`).
- Which agent answers: each agent says where it is offered (Home's Ask, the
  Assistant with its drawer: `meta.offer.notIn`) and to whom; the instance
  says what each place starts with and whether people pick another in the
  Assistant (`assistant.home`, `assistant.chat`), read by the shell into the agent chat
  store (`setPlaces`). New chat offers the agents offered in the Assistant;
  an agent offered on Home only still answers here when it was asked there.
- `access.js` — `assistantOpen` / `useAssistantOpen`: the instance has not
  switched the assistant off (`assistant.disabled`, Admin › Assistant), the
  application exists, is switched on, and the section gate admits it
  (`$appReachable`).
  Listing is the app menu's only. The shell mounts the drawer and shows its
  button only while it holds, and Home offers Ask, its presets, Continue,
  the welcome's Ask starter and the Now card's draft only while it holds.

## When changing this

- The conversations are the drawer's (`useAgentChatStore`): a change to what
  this page shows of them is a change to the drawer's list too.
- Whether the assistant is offered is decided here once; a screen that adds
  a way to the assistant asks `useAssistantOpen`, never the agents list.
