---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on:
  - lib/vue/src/stores/useNotificationsStore.ts
  - lib/vue/src/stores/useRightSidebarStore.ts
touched-by: []
tests:
  - lib/vue/src/components/notifications/types/NotificationSimple.test.ts
---

# notifications/

## Intention

In-app notification center: unread badge in the topbar, right-sidebar panel
with unread/all tabs, mute, mark-read, and per-kind rendering. State and
websocket delivery live in `useNotificationsStore`; this folder is the view.

## Map

- `CNotificationButton.vue` — topbar bell + unread badge; toggles the right
  sidebar via `useRightSidebarStore`.
- `CNotificationSidebar.vue` — right-sidebar host.
- `CNotificationsPanel.vue` — titled panel wrapper (with `actions` slot) around
  Notifications.
- `Notifications.vue` — tabs (unread/all), mark-all-read, mute toggle.
- `CNotificationsDigest.vue` — the newest unread notifications (`limit`, 4) as
  a short list for a page with other things on it. Presentational: the host
  passes `notifications` and handles `open` and `see-all`.
- `NotificationList.vue` / `NotificationItem.vue` — list + row; row emits
  `mark-read`/`mark-unread`/`delete` and resolves record links via `$ComposeAPI`.
- `types/` — per-kind bodies (NotificationSimple, NotificationRecord). Nothing
  renders them: NotificationItem draws the body itself and only branches on
  `kind === 'record'` for the open-record action. They show the description as
  HTML and therefore sanitise it: a notification is written by one person for
  another and the server stores what it was given, so whichever component
  draws it answers for what runs. `NotificationItem` shows it as text, which
  answers for itself. A `@mention` chip in the description wears its user's
  avatar (`useDecoratedMentions`); the server writes a comment mention's
  description as plain text, so this reaches a description that carries the
  chip markup, such as one a workflow wrote.

## When changing this

Barrel exports only Button/Sidebar/Panel/Notifications/Digest — inner list/item/types
are internal and safe to reshape. Store owns unread counts and pagination;
components must not fetch on their own except record-link resolution.
