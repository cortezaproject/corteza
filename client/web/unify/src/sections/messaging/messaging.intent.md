---
kind: folder
covers: recursive
owner: fe
depends-on:
  - lib/vue/src/components/messaging/CMessagingRooms.vue
  - lib/vue/src/components/messaging/CMessagingThread.vue
  - lib/vue/src/stores/useChatStore.ts
touched-by:
  - client/web/unify/src/sections/index.js
  - client/web/unify/src/App.vue
tests:
  - client/web/unify/src/sections/messaging/access.test.js
---

# Messaging section

## Intention

Messaging between the people of an instance as an application of its own, so
it is controlled like any other: switched on or off, listed, opened only by
whoever holds `access` on it, and settable as someone's home. Its page is the
person's rooms and private conversations; the topbar's drawer shows the same
conversations and stands or falls with it.

## Contract

- `id: 'messaging'`, gated on the registry application `messaging/`
  (provisioned as Messaging where an instance has none).
- `/messaging/:roomID?` (`messaging`): the list in the section sidebar
  (`CMessagingRooms`, open on a first visit), the conversation beside it
  (`CMessagingThread`) across the whole page on the page's own background,
  not in a centred column and not in a panel. Its header (the conversation's
  name, without a count of its people) is the topbar's title (`headerTo`), and the
  way to its details, ⓘ, sits among the topbar's tools
  (`toolsTo: '#topbar-tools'`) while the topbar draws its tools
  (`topbarToolsShown`); on a bar too narrow for them it shows in the title
  instead. The details open in a panel at the conversation's end, flush with
  the page's edge. The address names the
  conversation shown: opening one with an ID shows that conversation, and
  picking another replaces the address. An ID that is not one of the person's
  conversations shows nothing of it. The topbar's drawer button and the
  drawer are left out here.
- `access.js` — `forgetOnSignOut` resets the chat store when the person
  signs out. `messagingOpen` / `useMessagingOpen`: messaging is not
  switched off for the instance (`messaging.disabled` in the settings), and
  the application exists, is switched on, and the section gate admits it
  (`$appReachable`). Listing is the app menu's only. The shell mounts the
  drawer, shows its button and reads the person's conversations only while it
  holds.

## When changing this

- The conversations are the drawer's (`useChatStore`, `activeRoomID`
  included): a change to what this page shows of them is a change to the
  drawer too.
- Whether messaging is offered is decided here once; a screen that adds a
  way into a conversation asks `useMessagingOpen`.
