---
kind: file
covers: useChatStore.ts
owner: fe
depends-on: []
touched-by:
  - client/web/unify/src/App.vue
  - lib/vue/src/components/messaging/CMessagingThread.vue
  - lib/vue/src/components/messaging/CMessagingRooms.vue
tests:
  - lib/vue/src/stores/useChatStore.test.ts
---

# useChatStore

## Intention

Messaging between people, as one tab holds it: the rooms and private
conversations the person is in, the messages of the ones opened, what is
unread, and the conversation the drawer and the Messaging page both show.

## State owned

`rooms` (each as the server's view of it for this person: members, `unread`,
`lastReadSeq`, `lastMessage`, what they may do), `loaded` / `loading`,
`threads` (per room: messages oldest first, the cursor to the page before,
`loading` / `loaded` / `failed`), `activeRoomID`, `links` (each link into
@Human a message holds, as the server named it for this person). Derived: `sortedRooms`
(most recently written first, an unwritten one by when it was started),
`activeRoom`, `unread` (the sum over the rooms, muted ones left out, one marked unread counting once).

## API surface consumed

System API: `chatRoomList`, `chatRoomRead`, `chatRoomCreate`,
`chatRoomUpdate` (name, icon and colour together), `chatRoomAssistant`, `chatMemberAdd`, `chatMemberRemove`, `chatMemberRole` (a person's role, answering with the room), `chatMessageList`
(50 a page, `pageCursor` for the page before), `chatMessageCreate`,
`chatRead`, `chatMessageUpdate`, `chatMessageDelete`, `chatReactionAdd`,
`chatReactionRemove` (each answering with the message's emoji, all of
them), `chatAttachmentUpload` (multipart, through the client's own `api()`),
`chatAttachmentDiscard`, `chatLinks` (at most 50 links a call), and the original and preview endpoints of
`chatAttachmentOriginal` / `chatAttachmentPreview`, read as blobs. Realtime: `chatMessage`, `chatMessageChanged` (a message edited or
deleted, as it now is), `chatReactions` (a message's emoji, all of them),
`chatRoom`, `chatRead`, handed in by the shell through `handleRealtime`.

## Consumers

The shell (reads the rooms once Messaging opens, routes realtime messages,
calls `resync` on every reconnect), `components/messaging/*`, the Messaging
section.

## Invariants

- A message is held once per room, in `seq` order; one still being sent, or
  that failed to send, stays last.
- `post` shows the message at once as pending and replaces it with the
  server's answer; a realtime message of the person's own waits while one of
  theirs is pending and is added, once, when that post settles. A failure
  leaves it marked `failed` and rethrows.
- A realtime message the thread does not hold is added whatever its `seq`;
  one that arrives before the thread's first page is kept and added when the
  page lands.
- A room's last-message markers only move forward. The person's own message
  reads the room to that point.
- `watch(roomID)` says a screen shows the room, until the function it
  returns is called: while one does and the tab is visible, an arriving
  message is marked read (`chatRead`); otherwise it adds to `unread`. A room
  opened while the tab is hidden is read when the tab shows.
  `markRead` is a no-op when nothing is unread, and a failed one is put right
  by the next room list.
- `post` takes the message it replies to (`replyTo`); the message shown at
  once quotes it from the thread, and keeps that quote once sent. A
  realtime message carries its `quote` beside it. A message edited or
  deleted changes the quote of every reply to it held (`quoteOf`, which
  keeps an answer's `assistantFace` as the server's quote does), and an
  edit of a reply keeps its quote. `loadUntil` reads older pages, ten at
  most, until a message is held.
- While a room shows read receipts (`readReceipts`), its members carry how
  far each has read (`lastReadSeq`) and when (`lastReadAt`), moved forward
  only: by a `chatRead` naming someone else (`userID`, with its
  `lastReadAt`), and by a message they write, at the time it was written. A `chatRead`
  naming the person, or naming nobody, is their own read on another screen.
- A realtime message that skips a `seq` re-reads the room's latest page, once
  the load under way ends when there is one. A latest page that does not reach
  the newest message held replaces the thread and its cursor, keeping only the
  person's unsent messages, so paging back reads what came between.
- A realtime message for a room not held, and every `chatRoom`, re-reads that
  room; a room the server answers `notFound` or `notAMember` for, or says
  the person closed (`closed`), is dropped, with its messages, and stops
  being the active one. Any other failure keeps the room as it is.
- `editMessage` and `deleteMessage` put the server's answer in place; so does
  a `chatMessageChanged`, in the thread and as the room's `lastMessage` when
  it is that one. Neither moves `seq`, the last-message markers or `unread`.
- An assistant's answer lands in place, with no new `seq`: the server counts
  it in the room's `answersUnread` (part of `unread`) for whoever had read
  past its card and sends them a `chatRoom`. A room re-read while a screen
  watches it is marked read at once; otherwise `unread` is the messages past
  `lastReadSeq` plus `answersUnread`. `markRead`, the person's own
  `chatRead` and their own message clear it.
  A deleted message keeps its place with no body; a delete is final, and an
  older edit never replaces a newer one. A blank edit is not sent.
- A message's emoji are `reactions`, one entry per emoji with its people,
  in the order the emoji first appeared. `react` and `unreact` show the
  change at once and put the server's answer in place, or put back what
  was there when the server refuses, and rethrow; they do nothing for a
  message pending, failed, deleted or not held. A `chatReactions` replaces
  the message's emoji. An edit keeps the emoji; a delete takes them away
  for good. None of it moves `seq`, the last-message markers, the room's
  place or `unread`.
- A message's files are `meta.attachments`, as the server sent them. `post`
  takes files already uploaded to the room (`upload`, which reports its
  progress; `discardUpload` takes one back) and sends their IDs; text or
  files, a message needs one. A message with files may be edited down to no
  text.
- A room's files are fetched with the person's sign-in and held as object
  URLs (`fileURL`, once per file and kind; a refusal, which comes back as
  JSON, is not held), so a link copied from the page opens nothing elsewhere.
  Only a picture and a PDF (`isPDF`, by the type the server found) are held
  as their own type (`safeFileType`); every other file
  is bytes to save, so nothing sent runs on the page. `downloadFile` saves a
  file under its own name. `reset` lets go of every object URL, a picture sent from this device included; the shell calls it on sign-out.
- `nameLinks` asks the server to name links, each once a session, batched
  50 to a call; a failed call leaves its links free to be asked again.
  `linkPreview` is a link as it was named: a link to something the person may
  not read carries its kind and nothing else. `reset` forgets them all.
- `createRoom` sends an icon and colour for a room only, never for a
  private conversation; `updateRoom` sends a room's name, icon and colour
  together, an empty one taking it away.
- `setNotifications` sends the person's own choice for a room (`all`,
  `mentions` or `muted`, and whether its bells are also emailed) and takes
  the room back as the server holds it (`notify`, `email`, `emailsOn`).
- `markUnread` shows a room as unread until `markRead` runs for it again,
  which it does for a marked room even with nothing new in it. It does not
  move how far the person has read.
- `closeRoom` closes a private conversation for the person and drops it as
  leaving does; the server brings it back with the next message in it, which
  arrives as a room not held.
- `askDetails` opens a conversation and leaves which page of its details
  was asked for in `detailsAsked`, for the conversation's screen to open
  and clear.
- `setRoomAssistant` sends the room's own assistant (none for the
  instance's) and its own count of earlier messages (null for the
  instance's), and puts the server's answer in place.
- An assistant's answer is a message like any other: it arrives as a
  `chatMessage` while still working and each step, and the answer, as a
  `chatMessageChanged` that replaces it in the thread and as the room's
  `lastMessage`.
- `resync` does nothing before the rooms were first read; after, it re-reads
  the rooms and the latest page of every thread opened.
- Nothing is persisted: a reload starts from the server.
