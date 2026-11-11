---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on:
  - client/web/unify/src/sections/compose/stores/reminder.js
touched-by:
  - client/web/unify/src/sections/compose/ComposeHost.vue
tests:
  - client/web/unify/src/sections/compose/components/Reminders/ReminderToastHost.test.js
---

# Reminders

## Intention

The reminder UI for compose: a sidebar to browse/create/edit reminders and
a card in the app's toast deck when a reminder fires. All state and persistence live in the
reminder Pinia store; these components are views over it.

## Data touched

Everything goes through `stores/reminder` (fetch, save, dismiss, delete,
snooze, toast queue). ComposeHost feeds realtime reminder messages from the
websocket into `store.handleRealtimeReminder`. New reminders default
`assignedTo` to the authenticated user and scope `resource` to the current
namespace when one is active.

## Map

- ReminderSidebar.vue — drawer host toggled app-wide; contains ReminderManager
- ReminderManager.vue — switches list ↔ edit based on `store.editing`; seeds new reminders (assignee, resource, payload)
- ReminderList.vue / ReminderEdit.vue — presentation + form; emit intents, never call the API
- ReminderToastHost.vue — renders nothing itself; puts each of `store.toasts` into the app's toast deck (lib/vue `useToastStackStore`) as a `reminder` card, re-pushed when its title changes and taken out on unmount; closing the card is `store.hideToast`, never a dismissal
- ReminderToastBody.vue — the card's body: notes, due time, record page link, dismiss, snooze (5m/15m/1h/1d); store-free, emits `open`, `dismiss`, `snooze`

## When changing this

Mounted once in ComposeHost — don't mount these per-view. Keep the
list/edit components store-free (props + emits only); the manager is the only
place that binds them to the store. Due reminders are cards in the shared toast deck,
never a position or z-index of their own; the deck keeps them until handled.
