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
whoever holds `access` on it, and settable as someone's home. What a person
may do inside it is Messaging's own permissions on the system component,
which the server holds to. Its page is the person's rooms and private
conversations; the topbar's drawer shows the same conversations and stands or
falls with it.

## Contract

- `id: 'messaging'`, gated on the registry application `messaging/`
  (provisioned as Messaging where an instance has none).
- `/messaging/:roomID?` (`messaging`): the list in the section sidebar
  (`CMessagingRooms`, open on a first visit), the conversation beside it
  (`CMessagingThread`) across the whole page on the page's own background,
  not in a centred column and not in a panel. Its header (the conversation's
  name, without a count of its people, and ⓘ right after it) is the topbar's
  title (`headerTo`). The details open as a card at the conversation's end. The address names the
  conversation shown: opening one with an ID shows that conversation, and
  picking another replaces the address. `?message=<id>` (a mention's bell or
  email) opens the conversation at that message, and the address drops it
  once shown. An ID that is not one of the person's
  conversations shows nothing of it. The topbar's drawer button and the
  drawer are left out here. Once the person's permissions are read, one
  whose access leaves out reading messages (`messaging-messages.read`) is
  sent Home with `denied=messaging`, the way the section gate refuses.
- `access.js` — `forgetOnSignOut` resets the chat store when the person
  signs out. `messagingOpen` / `useMessagingOpen`: messaging is not
  switched off for the instance (`messaging.disabled` in the settings), and
  the application exists, is switched on, the section gate admits it
  (`$appReachable`), and the person's permissions, once read, include
  reading messages (`messaging-messages.read`). Listing is the app menu's
  only, by the application's own access. The shell mounts the drawer, shows
  its button and reads the person's conversations only while it holds, and
  leaves the button and the drawer out while the instance's Show Messaging
  is off (`ui.topbar.hideMessagingSidebar`).

## When changing this

- The conversations are the drawer's (`useChatStore`, `activeRoomID`
  included): a change to what this page shows of them is a change to the
  drawer too.
- Whether messaging is offered is decided here once; a screen that adds a
  way into a conversation asks `useMessagingOpen`.
