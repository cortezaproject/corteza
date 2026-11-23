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
@room calls on a room's people, whether people see how far the others have
read, what answers @Human, what rooms may change
about themselves, and where who may start a room or a private conversation
is decided.

## UX capabilities

- A Messaging section: a switch for Messaging itself (`messaging.disabled`,
  shown on when the setting is not true). Off hides Messaging for everyone
  and keeps every conversation.
- A Mentions section, about what reaches a person mentioned or replied to
  in a conversation: first a switch for @room
  (`messaging.room-mentions-disabled`, shown on when the setting is not
  true; off, @room is plain text and tells nobody), then a switch for the
  bell (`messaging.mention-bells-disabled`; off, conversations ring no bell
  and write no desktop notification, and the room's unread count is all
  there is), then a switch for emailing a bell still unread
  (`messaging.mention-emails-disabled`; shown off and held while the bell
  is off). While emails are on, Messaging's own minutes before an unread
  mention is emailed (`messaging.mention-email-delay`, 1 to 1440; unset
  shows the server default of 10, written only by Save) and the template
  the email body is rendered with (`messaging.mention-email-template-id`;
  unset is the built-in one, shown picked, with a link to open the picked
  template), independent of Admin › Email's for comments.
- Every switch's description says what holds while it is on, in at most
  100 characters.
- A Read receipts section: a switch (`messaging.read-receipts-hidden`, shown
  on when the setting is not true). Off, the server sends nobody how far the
  others in a conversation have read, and no conversation shows it.
- An @Human in conversations section, one setting `messaging.assistant`
  (an object): a switch (`disabled`, shown on when not true); Default
  assistant, the instance's active agents with the shipped assistant as the
  empty choice (`agentID`); Earlier messages it is given, 0 to 100, 20 when
  unset (`contextMessages`); and Answers with the access of, a person or
  nobody for whoever asks (`runAs`), half a row wide like the two above.
  The server refuses a run-as person the
  saver is not and may not impersonate.
- A What rooms may change section, three switches that hold in every room
  whatever role anyone has there: Rooms change their name and icon
  (`messaging.room-name-fixed`, shown on when not true); Rooms change their
  people (`messaging.room-people-fixed`, likewise; anyone can still leave);
  and Rooms choose their own assistant (`messaging.room-assistant`, off
  until set), off meaning every room answers with the default assistant and
  count above, whatever a room chose before. Within a room, owners and
  moderators rename it and change its people, owners alone give roles and
  choose its assistant.
- A Who may use Messaging section naming Messaging's seven system-component
  operations (`messaging-messages.read`, `messaging-message.create`,
  `messaging-message.update`, `messaging-message.delete`,
  `messaging-room.create`, `messaging-room.update`,
  `messaging-direct.create`) by their Permissions titles, with a link to
  Admin › Permissions › System for whoever may grant. The page itself writes
  no permission.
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
  provisioning, so a deny on a role is what narrows them; a page that wrote
  rules here would have to keep that reading.
