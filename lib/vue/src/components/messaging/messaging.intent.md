---
kind: folder
covers: recursive
owner: fe
depends-on:
  - lib/vue/src/stores/useChatStore.ts
  - lib/vue/src/stores/useUserStore.js
  - lib/vue/src/stores/useRightSidebarStore.ts
  - lib/vue/src/components/agent/CChatComposer.vue
  - lib/vue/src/components/CEmojiPicker.vue
  - lib/vue/src/components/chip/CTypeChip.vue
  - lib/vue/src/composables/useMentionPicker.ts
  - lib/vue/src/stores/useNotificationsStore.ts
  - lib/vue/src/utils/mentions.ts
  - lib/vue/src/utils/links.ts
  - lib/vue/src/composables/useRBAC.ts
  - lib/vue/src/components/agent/CChatTrail.vue
  - lib/vue/src/components/agent/chatRun.ts
  - lib/vue/src/components/chat-views/CChatViews.vue
touched-by:
  - client/web/unify/src/App.vue
  - client/web/unify/src/sections/messaging/index.js
tests:
  - lib/vue/src/components/messaging/rooms.test.ts
  - lib/vue/src/components/messaging/messaging.a11y.test.ts
  - lib/vue/src/stores/useChatStore.test.ts
  - lib/vue/src/components/gallery.test.ts
  - client/web/unify/e2e/sections/messaging/reactions.spec.ts
  - client/web/unify/e2e/sections/messaging/attachments.spec.ts
  - client/web/unify/e2e/sections/messaging/mentions.spec.ts
  - client/web/unify/e2e/sections/messaging/links.spec.ts
  - lib/vue/src/utils/links.test.ts
  - lib/vue/src/components/messaging/starts.test.ts
  - client/web/unify/e2e/sections/messaging/configuration.spec.ts
  - lib/vue/src/components/messaging/CMessagingAssistantCard.test.ts
  - client/web/unify/e2e/sections/messaging/assistant.spec.ts
  - lib/vue/src/components/messaging/CMessagingRoomPanel.test.ts
  - client/web/unify/e2e/sections/messaging/details.spec.ts
  - client/web/unify/e2e/sections/messaging/roles.spec.ts
  - client/web/unify/e2e/sections/messaging/emoji.spec.ts
  - client/web/unify/e2e/sections/messaging/replies.spec.ts
  - client/web/unify/e2e/sections/messaging/receipts.spec.ts
  - lib/vue/src/components/messaging/CMessagingThread.openAt.test.ts
  - lib/vue/src/components/messaging/CMessagingThread.layout.test.ts
  - lib/vue/src/components/messaging/CMessagingThread.mentions.test.ts
  - client/web/unify/e2e/sections/messaging/close.spec.ts
---

# messaging/

## Intention

Messaging between people: rooms and private conversations, the same on every
surface that shows them (the topbar drawer, the Messaging page). All state
lives in `useChatStore`; these components are the shared view over it, and
the conversation picked in one (`activeRoomID`) is the one every other shows.

## Map

- `CMessagingRooms.vue` — the person's conversations under Rooms and
  Private, most recently written first: each row its name (a private
  conversation is named after the other people in it), its tile, its last message as
  one line of plain text behind its author ("Message deleted" for a deleted
  one), and its unread count. The open row is `aria-current`, and Space
  opens one as Enter does. The count comes after an outlined @ while the person has an
  unread mention bell for it (`useNotificationsStore`; the bell of an
  ordinary message, `chat.message`, draws no @). A room the person muted
  greys under a crossed bell, shows a grey dot instead of a count and no @,
  and one they marked unread shows a dot in the primary hue. A row that is
  hovered, holds focus or is open shows two buttons in place of those
  marks, the way Element's list does: ⋯ (a right click opens the same)
  for Mark as unread or as read, Invite for whoever may add people to the
  room (`canManageMembers`: an owner or a moderator, while the instance
  lets rooms change their people; it opens the details' People page
  through the store's `askDetails`) and Leave room in red (the details' own
  dialog), or in a private conversation Close conversation (`canClose`), which
  takes it out of the list at once, without asking, and says in a toast that
  it comes back when someone writes in it or the person starts it again; then
  the bell, for All messages, Mentions and replies or Muted
  with the current one ticked, and Also email me. All messages is greyed
  while the instance rings no bells, the email item while it sends no such
  emails or the room is muted. A muted room's crossed bell always shows
  and is that button. A link into @Human in that line reads as its chip's
  name, or its kind for something the person may not read. New conversation
  opens `CMessagingNewDialog`, and shows only to whoever may start a room or
  a private conversation; `collapseIcon` adds the control that folds the
  list away. Reads the rooms when nobody has yet.
- `CMessagingThread.vue` — one conversation: header (its name,
  ⓘ for `CMessagingRoomPanel`, ☰ when the host's list is folded,
  `#actions`), messages oldest first as flat rows (picture, name or You,
  time, text) under day lines (the day, a hairline on both sides), and `CChatComposer` on one line (`inline`),
  or, where the person may not send (`canSend`), a muted line with a lock saying their access lets them read but not send.
  Messages one person writes within five minutes of each other, on one day,
  read as a run: the first names them, the rest are text only, with their
  hour and minute under the avatar's place on hover. A row lights up under the pointer,
  on the drawer's surface and the page's ground alike. Every sent message
  offers React and Reply while the person may send (`canSend`), and the person's own also Edit (`canEdit`) and Delete (`canDelete`), in a small bar at
  the row's top end, on hover or keyboard focus. React opens `CEmojiPicker`
  in a popover, its emoji drawn larger (40 px squares). Under the text, each emoji on the message is a rounded pill
  with its count, the person's own tinted primary; clicking a pill adds or
  takes back theirs, hovering names who reacted, and a faint add pill ends
  the row of pills on hover. Edit turns the text into a box in place (Enter saves, Esc
  cancels), ↑ in an empty message box edits their last message, and Delete
  asks in a popover first. An edited message ends with "(edited)", its time
  on hover; a deleted one keeps its row as "Message deleted". Reply puts
  a card above the message box, edged in the colour of the writer's face
  (violet for an assistant): "Replying to", their face and name, the start
  of what they wrote, and ✕; clicking the card leads to the original the
  way a reply's quote does. It stays until the message is sent (Esc lets
  it go too), and Reply focuses the box.
  A reply shows what it answers above its text, as that message is now: a
  thin rule in the colour of its writer's face, their face and name, and the
  start of what they wrote, or "Message deleted"; clicking it reads older
  pages until the original is held, scrolls to it and lights it up for a
  moment. While the room
  shows read receipts, the faces of who has read up to a message sit at the
  end of its last line, taking no room from a message nobody stopped at: the
  line keeps room for them and wraps under them only when full, and an
  assistant's card or a message of files alone keeps them beneath it (`CAvatarStack`, `xs`, 24px, three and a count, `plain`). The
  faces are one button: its tooltip and its name for a screen reader say
  "Seen by" and everyone's names, and pressing it opens a popover listing
  each of them with when they saw it (`readTimes`): the hour today,
  "Yesterday," and the hour, else the date and hour, and a dash for a receipt
  the room carries no time for. Hovered, focused or open, the button wears a
  tinted pill. The hover actions keep to the row's end on every row, faces or not. A message whose
  text is one to three emoji and nothing else (`isEmojiOnly`) draws them at
  2.25rem. The message box offers emoji (`CChatComposer`'s `emojiPicker`
  and `emojiShortcodes`): the smiley's picker, or ":" and two letters. The message box
  takes files (`CChatComposer`'s `attachable`): picked with the paperclip,
  pasted, or dropped anywhere on the conversation, up to 10 of at most 25 MB,
  each uploaded at once and taken back when removed, when the conversation
  changes or when the thread unmounts. A message's files show under its text
  (`CMessagingAttachments`). The message box and the edit box offer
  @Human first, then @room while `messaging.roomMentionsDisabled` is off, in
  a room or in a private conversation with two or more other people ("Everyone
  in this conversation"), then the room's other people, through `useMentionPicker`; a
  picked "@Name" still in the text is sent as a mention chip. A chip shows
  its person's picture or initials, the reader's own in the primary colour,
  and a message that names the reader or everyone, written by someone else,
  has a warm wash and a bar on its start side. Every web address in a message is
  a link; a link into @Human (one on the webapp's origin) is a chip named by
  the server for the reader (`useChatStore.nameLinks`): the kind's tile, the
  thing's name and where it lives (a record's module, a page's namespace),
  or, for something the reader may not read or that is not there, only its
  kind, muted and dashed. Every link in a message opens in a new tab, one
  into @Human as well as one to another site. `headerTo` draws the
  header elsewhere (the topbar's title). ⓘ follows the conversation's name
  in the header, one small square icon button named Room details or Conversation
  details, pressed and tinted like an open drawer's topbar button while the
  details show; pressing it again closes them. The host's `#actions` keep to
  the header's end. A muted conversation carries a crossed bell
  after ⓘ, which opens the details on Notifications. The details stand beside the conversation as a 440 px
  card at its end, the shell's drawers' own width, framed like them (border, rounded corners,
  shadow, a gap to the side and bottom edges and none to the topbar above), and stay open as the reader moves to another
  conversation; with `detailsSwap` (the drawer) they take the conversation's
  place instead, its scroll kept for the way back, and another conversation
  closes them.
- `CMessagingAssistantCard.vue` — an assistant's answer to a message that
  tagged @Human or replied to an answer (`meta.assistant` on a message nobody wrote): named like any
  message, with the assistant, the time and who asked, over a violet tinted
  box that holds the rest, as wide as what it holds, between 16rem and
  48rem and never wider than the row. While it works,
  one line with the step it is on, how many so far and the time so far
  ("Working…" and the time before the first step); once done, the answer,
  drawn from Markdown, under "Worked for 9s · 4 steps". The results it drew
  as views (`meta.assistant.views`, `chat-views/`'s `CChatViews`) sit in the
  box between that line and the text, as each call ends while it works,
  with no text block under views that came with none; a failed run draws
  none, and a wide view scrolls sideways inside the box. Either line ends in
  a chevron and opens every step (`CChatTrail`), each call its own row,
  scrolling inside the card past 13rem with the newest in view; open stays
  open when the answer arrives; a failed run says why instead (it broke,
  whoever it ran as may not run the assistant, none is set up, or the server
  restarted under it). The thread draws it in a row of its own, never in a
  run, with its agent's `CAgentFace` for a face, round as people's faces
  are (the reply's `system`,
  `icon` and `color`, which the server fills as the agent is now); a reply's
  quote and the Replying-to card draw the same face from the quote's
  `assistantFace`. It takes reactions and no Edit or
  Delete. The list's last line reads "Assistant: answer", "Working…" or
  "Could not answer".
- `CMessagingAttachments.vue` — a message's files: pictures in their own
  shape (one inside 320 × 240, at least 48 px a side; more as 128 px squares
  in a grid of two), opened with Open in new tab and Download in a dialog
  up to 95% of the screen, never enlarged, a larger one clicked to 100% and
  back; every other file in one `CFileList`: its family's tile, its whole
  name, its type and size (a PDF's name is a button, and its whole row a
  click target, that opens it in the same dialog, in the browser's own viewer, with Open in new tab) and a
  download button; a file an administrator deleted keeps its name, says it
  was removed and offers nothing. Each is fetched through `useChatStore.fileURL`; nothing
  is fetched for a message still being sent.
- `CMessagingNewDialog.vue` — a private conversation with up to 7 other
  people, or a named room, with an optional icon and colour
  (`CItemTileInput`); nothing is picked to start with. Each kind is offered
  only to whoever may start it, and the kind switch shows only when both are.
- `CMessagingRoomTile.vue` — what stands for a conversation in the list
  and in the header (page and drawer): a room's own icon in its colour (bare
  without one), else its name's initials (the avatars' rule) on a square in
  the avatars' look; a private conversation's other person, or its people
  stacked. Square for a room, round for people.
- `CMessagingRoomPanel.vue` — a conversation's details as a panel, the way
  Element shows a room's, headed like the topbar's sidebars with ⓘ on a soft
  tile in the hue the pressed ⓘ button wears: a summary of its tile and
  name, then a row for each of its pages — People; Notifications, the
  reader's own choice for the conversation, named on the row: All messages,
  Mentions and replies (the start) or Muted as radio cards, and Also email
  me, a switch held off with a line saying so while the instance sends no
  such emails; each saves as it is chosen (`setNotifications`), and
  `show` opens a page, or asks about leaving, from outside; @Human in this room,
  the assistant that answers here among those the person may run, or the
  instance's default, shown by that assistant's name and not listed again, and whether the room counts its own earlier messages
  (0 to 100), shown only while the server says the reader may set it
  (`canSetAssistant`) and @Human is on; Name and icon, a room's name and
  tile (`CItemTileInput`), offered only to a reader who may change them
  (`canUpdate`) — and Leave room in red, asked in a dialog
  first. People lists owners, then moderators, then members, each with
  their role as a rounded pill (Owner in the info tone, Moderator violet,
  Member neutral); ⋯ on a person offers Make owner / Make moderator / Make
  member to whoever may give roles (`canSetRoles`; on oneself only while
  another owner stays) and Remove from the room to whoever may change the
  people (`canManageMembers`), an owner for anyone, a moderator for members
  only. A person with nothing to offer has no ⋯. A page opens in the panel
  with ← back to the summary and starts on its fields, no line describing
  it; a reader who may not change the name reads why above Name and icon's:
  their role as a member, or the instance keeping rooms' names. @Human and
  Name and icon save from the panel's header,
  only once something changed. Beside a conversation the summary closes
  with ✕; in its place (`swap`) ← leads back to it. A private conversation
  has People only.
- `CMessagingSidebar.vue` — the drawer (right-sidebar panel `messaging`): one
  thread, with the list in a panel beside it over the page. Its header holds
  ⓘ, ↗ Open in Messaging, which shows the conversation on the Messaging
  page and closes the drawer, and ✕; the details take the thread's place
  (`detailsSwap`).
- `CMessagingSidebarButton.vue` — the topbar button, badged with the
  person's unread messages (99+ above 99); its name says the count, and the
  badge is hidden from a screen reader.
- `rooms.ts` — naming a conversation, a message as plain text (a files-only
  one as "📎 name" or "📎 n files"), typed Markdown as the rich text a message is
  stored as (links and picked mentions outside code) and back (for editing), whether a
  message calls on the reader (it names them or everyone, or replies to
  their message that is not an assistant's answer), a reply's quote as text
  (`quoteExcerpt`: the original's text, an assistant's Markdown as plain
  text, or its files, cut at a word near 140 characters), day grouping, a
  file's type tag and size (from `utils/files.ts`), and
  where each read receipt sits (`readReceipts`: the newest sent message at
  or before how far a person has read, never the reader's own, a person no
  longer active, or a place older than the first message held).
- `starts.ts` — `useMessagingStarts`: whether the person may start a room
  (`messaging-room.create`), a private conversation (`messaging-direct.create`), or
  either, from their effective permissions; both until those are read, the server refusing what they may not.
- `galleryFixture.ts` — two conversations and their people for the gallery
  entries; not exported.

## Invariants

- A message's body is rich text (HTML): what is typed is rendered as the chat
  set of Markdown (`renderChatMarkdown`), typed HTML as text, the server
  keeps that set (`xss.ChatText`) and `sanitizeHtml` runs on top of it.
- A thread opens at its newest message, or at one given (`openAt`: read back
  to, centred, lit up, `opened-at`), holds a page of 50, loads older near the
  top keeping the reader's place, and sits by the message box when short. A
  new message scrolls into view only when the reader is at the end or wrote it.
- A thread on screen counts its room as read (`useChatStore.watch`), a
  message arriving in it included, while the tab is visible; a thread that
  is not mounted reads nothing.
- A message someone else sends to the thread on screen is said once to a
  screen reader (a polite live region); the history, the reader's own
  messages and an assistant's answers are not.
- The drawer and its list mirror right to left.
- In a private conversation whose other person is `inactive` (deleted or
  suspended) a notice above the box says they will not see new messages; the
  box stays usable. Room details marks such a person Deactivated, a rounded pill.
- Names in a row are joined as the locale lists them (`listNames`), and the
  word for a file comes from the caller's translation.
- A message that failed to send stays in place, marked, with Try again and Discard.
- Edit and Delete are offered on the person's own sent messages only, never
  on one pending, failed or deleted; the server refuses the rest anyway.
  React is offered on every sent message, the person's own included, while they may send, and on none pending, failed or deleted; a deleted message shows no emoji. Picking
  an emoji the person already put there changes nothing.
  An edit starts from the message's Markdown (`htmlToMarkdown`), keeping its
  formatting. A failed edit or delete stays open with its error.
- What the person may do comes from the room as the server sent it
  (`canSend`, `canEdit`, `canDelete`, `canUpdate`, `canManageMembers`, `canSetRoles`,
  `canSetAssistant`, `canLeave`, `canClose`), which holds their Messaging permissions, their role in the room (owner, moderator or
  member) and what the instance fixes for every room: the controls are left
  out or disabled, never offered and then refused. Leaving asks in a dialog first
  (Leave this room?), and a refusal stays in it: only an owner or a
  moderator can add the person back.
- The drawer's list opens with the drawer when the window is at least
  1100 px wide or no conversation is picked yet, is placed once the drawer
  has finished sliding in (`afterSlide`), however long that takes, and on a
  narrower window folds once a conversation is picked.
- @Human is offered first in the @ list of every room and private
  conversation while `messaging.assistant.disabled` is off, and is sent as
  the chip `data-id="human"`, drawn violet. The server answers it once per
  message; typed without picking, it is text. A reply to an assistant's
  answer is answered the same way, with no chip. The card's answer is the
  message's body read back as text and rendered as Markdown with raw HTML
  off, no pictures and no classes, its links opening in a new tab; the
  card shows only the steps the server put in the message, and never the
  model's reasoning.
- A mention is a chip the server reads: only the room's people are offered,
  and the server tells only them, once each, an edit telling only those it
  newly names. Reading the room clears the person's bells for what they
  have read, and with them the list's @.
- A link's chip shows only what the server named for the reader; the
  message stores the link alone, so nothing of what it points at travels in
  the message, and a reader who may not read it sees its kind and nothing
  more.
- A file sent in a room is fetched only through the room, with the
  person's sign-in, and is held as a blob: only a picture as itself, every
  other file as bytes to download. A deleted message shows no files.
- Every component mounts without a server (the gallery): a failed read shows
  an error state with Try again, never an unhandled rejection.
