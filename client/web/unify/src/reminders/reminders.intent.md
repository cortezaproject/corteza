---
kind: folder
covers: recursive
owner: fe
depends-on:
  - lib/vue
  - lib/js
touched-by:
  - client/web/unify/src/App.vue
  - client/web/unify/src/sections/compose/components/PageBlocks/Blocks/RecordListBlock.vue
  - client/web/unify/src/sections/compose/components/PageBlocks/Blocks/CalendarBlock.vue
tests:
  - client/web/unify/src/reminders/ReminderToastHost.test.js
  - client/web/unify/src/reminders/ReminderManager.test.js
  - client/web/unify/src/reminders/ReminderEdit.test.js
  - client/web/unify/src/reminders/reminderTime.test.js
  - client/web/unify/src/reminders/drawer-buttons.test.js
  - client/web/unify/e2e/sections/shell/reminders.spec.ts
---

# Reminders

## Intention

The person's reminders on every screen: a right-sidebar panel to browse,
write and finish them, and a card in the app's toast deck when one comes due.
They belong to the shell, not to a section; the panel's look follows the
Notifications panel beside it.

## Map

- `store.js` — the one source of truth: the person's reminders, the due ones
  shown as cards, the reminder being written, the open count. Bridges a REST
  fetch, realtime `reminder` messages and one due-time timer into one list.
- `ReminderSidebar.vue` — the drawer, toggled as the right sidebar's
  `reminders` panel; refetches when opened, closes the form when closed.
- `ReminderManager.vue` — the panel's content and the only place its list and
  form meet the store: a header (soft `system:reminder` tile, New, close),
  Upcoming (with the open count) and Done tabs, or the form. A new reminder
  belongs to the namespace on screen, else to the person (`system:user:<id>`).
- `ReminderList.vue` — one tab's reminders as cards: a round check marks one
  done (or not), the title wraps, notes, when it fires (`reminderTime.js`) and
  what it belongs to (the record its link names, else its namespace, as a
  `CEntityTag`); Edit, View record, Snooze (5 min, 15 min, 1 hour, 1 day,
  under a heading, only while it is open) and Delete in a ⋯ menu. An empty tab is a
  `CEmptyState`, Upcoming's with New reminder.
- `ReminderEdit.vue` — the form: Back, "New reminder" / "Edit reminder" and
  Save in its header; quick times (30 min, 1 hour, 3 hours, 1 day, 1 week)
  above When set it from now. Done is the list's and the card's, not the form's.
  It asks for no assignee: a reminder is always the person's own, the one
  `startCreate` assigns.
- `ReminderToastHost.vue` / `ReminderToastBody.vue` — each due reminder as a
  `reminder` card in the toast deck (lib/vue `useToastStackStore`): notes, due
  time, View record, Done, and "Snooze 15 min" with a ▾ menu of 5 min, 1 hour
  and 1 day, placed on the body above the deck. Closing hides it, never marks
  it done.
- `useSnooze.js` — the one way the card and the panel snooze: snooze, then a
  `success` card "Snoozed until <time>" with the reminder's title; no Undo.
- `reminderTime.js` — the quick and snooze times; "Due 3 minutes ago · 2:39 PM", "In 2 hours · 4:42 PM",
  "Done 5 minutes ago"; `reminderLinks.js` — a reminder's title and record route.

## When changing this

The shell mounts the sidebar and the toast host once, fetches on sign-in and
routes realtime `reminder` messages to the store; the profile menu's Reminders
entry, on every screen, carries the open count. "Done" is the person's word
for the API's dismiss. List and form stay store-free (props and emits); the
manager is the only place that binds them.

## Invariants

- Mutations go through the API then refetch (`fetchReminders`); the list is
  never optimistically edited except for delete and a realtime upsert.
- A card re-fires only when the reminder's version (remindAt, done, snooze
  count, payload text) changed since it was last shown; marking one not done
  resets the version so it can fire again.
- Exactly one timer is scheduled, for the earliest pending `remindAt`.
- With no API or an anonymous user, `fetchReminders` resolves to an empty list
  instead of throwing.
- A raw resource (`system:user:…`) is never shown; a reminder with no title
  or link label reads "Untitled reminder".
