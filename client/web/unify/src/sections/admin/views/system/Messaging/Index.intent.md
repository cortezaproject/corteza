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
---

# Messaging settings view

## Intention

Messaging for the whole instance, on one page: whether it is on, whether
@room calls on a room's people, and where who may start a room or a private
conversation is decided.

## UX capabilities

- A Messaging section: a switch for Messaging itself (`messaging.disabled`,
  shown on when the setting is not true). Off hides Messaging for everyone
  and keeps every conversation.
- A Mentions section: a switch for @room (`messaging.room-mentions-disabled`,
  shown on when the setting is not true). Off, @room is plain text and tells
  nobody.
- A Who may start conversations section naming the two system-component
  operations, `chat-room.create` and `chat-direct.create`, by their
  Permissions titles, each with a link to Admin › Permissions › System for
  whoever may grant. The page itself writes no permission.
- Save writes both settings by their kebab `kv` names; it is off for whoever
  may not manage settings.

## Routes

- `system.messaging` → `/system/messaging`; its sidebar entry sits after
  Email under Interfaces, shown to whoever may read settings.

## When changing this

- Writes use the kebab names, reads elsewhere (`$Settings.get`) the camel
  ones (`messaging.roomMentionsDisabled`); a write under the camel name stores
  a row nothing decodes.
- Everyone signed in holds both operations from the base provisioning, so a
  deny on a role is what narrows them; a page that wrote rules here would
  have to keep that reading.
