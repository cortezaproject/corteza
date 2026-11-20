---
kind: file
covers: Index.vue
owner: fe
depends-on:
  - lib/vue
touched-by:
  - client/web/unify/src/sections/admin/routes.js
  - client/web/unify/src/sections/admin/sidebar/adminNav.js
tests:
  - client/web/unify/e2e/sections/messaging/configuration.spec.ts
  - client/web/unify/e2e/sections/messaging/assistant.spec.ts
  - client/web/unify/src/sections/admin/views/system/Messaging/Index.test.js
---

# Messaging settings view

## Intention

Messaging for the whole instance, on one page: whether it is on, whether
@room calls on a room's people, what answers @Human, and where who may start
a room or a private conversation, or choose a room's assistant, is decided.

## UX capabilities

- A Messaging section: a switch for Messaging itself (`messaging.disabled`,
  shown on when the setting is not true). Off hides Messaging for everyone
  and keeps every conversation.
- A Mentions section: a switch for @room (`messaging.room-mentions-disabled`,
  shown on when the setting is not true). Off, @room is plain text and tells
  nobody.
- An @Human in conversations section, one setting `messaging.assistant`
  (an object): a switch (`disabled`, shown on when not true); Default
  assistant, the instance's active agents with the shipped assistant as the
  empty choice (`agentID`); Earlier messages it is given, 0 to 100, 20 when
  unset (`contextMessages`); and Answers with the access of, a person or
  nobody for whoever asks (`runAs`), half a row wide like the two above.
  The server refuses a run-as person the
  saver is not and may not impersonate.
- A Who may start conversations and choose assistants section naming the
  three system-component operations, `chat-room.create`, `chat-direct.create`
  and `chat-room-assistant.manage`, by their
  Permissions titles, each with a link to Admin › Permissions › System for
  whoever may grant. The page itself writes no permission.
- The form holds what was loaded and opens clean: the shipped assistant and
  the count of 20 are shown for an unset value, never written into it. An
  assistant the setting holds that is not among those listed shows as an
  option of its own.
- Save writes the settings that changed, by their kebab `kv` names, keeping
  what `messaging.assistant` held otherwise; it is off until the form differs
  from what was loaded, and for whoever may not manage settings.
- A load that fails shows an error with Try again, and no form and no Save
  until one succeeds.

## Routes

- `system.messaging` → `/system/messaging`; its sidebar entry sits after
  Email under Interfaces, shown to whoever may read settings.

## When changing this

- Writes use the kebab names, reads elsewhere (`$Settings.get`) the camel
  ones (`messaging.roomMentionsDisabled`); a write under the camel name stores
  a row nothing decodes.
- Everyone signed in holds the two start operations from the base
  provisioning, so a deny on a role is what narrows them, and nobody holds
  `chat-room-assistant.manage` until it is granted; a page that wrote rules here would
  have to keep that reading.
