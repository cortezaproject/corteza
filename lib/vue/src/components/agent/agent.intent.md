---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on:
  - lib/vue/src/stores/useAgentChatStore.ts
touched-by: []
tests:
  - lib/vue/src/components/agent/CChatComposer.test.ts
  - lib/vue/src/components/agent/CAgentChat.approval.test.ts
  - lib/vue/src/components/agent/chatRun.test.ts
  - client/web/unify/e2e/sections/assistant/assistant-views.spec.ts
  - client/web/unify/e2e/sections/messaging/writing-assistants.spec.ts
---

# agent/

## Intention

The AI-agent chat UX, reused verbatim by every surface that talks to agents
(topbar sidebar, compose page block, agent preview). All conversation state
lives in `useAgentChatStore`; these components are the shared view over it.

## Map

- `CAgentChat.vue` — the full chat: a header naming the open conversation
  (its title, else its first question, else "New chat") over its agent's
  name, after its agent's `CAgentFace`, with no agent picker; the conversation list; messages; composer.
  While mounted, the conversation it shows counts as seen, a reply landing
  in it included, wherever the chat is.
- `CAgentFace.vue` / `agentFace.ts` — the tile that stands for an agent where
  it speaks: the shipped @Human Assistant (`meta.system` is
  `human_assistant`) wears the bundled @ on the app icon's cream
  (`ASSISTANT_LOGO_URL`), the same on both themes and on a rebranded
  instance; another agent its own icon in its own colour; an agent that
  picked neither the agent kind's violet sparkle. Square, save `round`
  among people's round faces: Messaging's thread, quotes and @ list.
- `CConversationList.vue` — the person's conversations with every agent the
  chat offers, grouped Today / Yesterday / Earlier, newest first: each row its
  title (its whole first question, wrapped, until it has one; the question on
  hover), never its agent (the chat's header names it), a spinner while its run goes, ⚠
  when its last turn did not finish, a dot for a reply nobody has seen, and an
  empty ring otherwise, all in one slot so every name starts in the same place. A ⋯ that shows on hover holds Delete, which
  asks first; with `deletable` false there is no ⋯. New chat on top asks which agent when there are several, the
  one a new chat starts with first and marked default; a chevron beside it
  folds the list.
- `CAgentSidebar.vue` / `CAgentSidebarButton.vue` — right-sidebar host + topbar
  toggle. The toggle spins a ring while any of the person's runs is going (on
  this screen or another) and shows a dot for a reply that ended while the
  drawer was closed, until the drawer opens. Whether the shell mounts them at
  all is the shell's call (unify: only where the Assistant application opens).
- `CChatMessages.vue` / `CChatComposer.vue` — message list and input. A
  question's files are a `CFileList` under its bubble, each name and row
  emitting `open-file` (`CAgentChat` opens a picture or PDF in `CFileViewer`
  and saves any other file); a question of files alone draws no bubble. The composer is
  also reused by chatbot/ (inbox reply box). The composer is drawn as Home's
  Ask box wherever it is used: one rounded box holding the borderless text
  (one line, growing to six) and the send or Stop button in its bottom-right
  corner. The text field is at least 35px tall from its first line, the size
  writing assistants such as Grammarly need to attach to it. `inline` (messaging) puts a round send button beside the text
  instead, plain until something is typed. ↑ in an empty box emits `up`
  (messaging edits the last message with it). `attachable` (messaging) adds a
  paperclip left of send that opens the device's own picker, several files
  of any type (a phone offers its camera and photos too), takes files pasted
  into the box, and shows the host's `files` above the box as a `CFileList`
  (a picture shows itself), each with its type and size, its progress or
  note, and ✕; with files the message may go without text, once they have
  all uploaded and none failed. The host uploads what `attach` hands it.
  `mentionable` (messaging) opens `CMentionList` over those people when "@"
  and letters are typed before the caret (`useMentionPicker`): ↑ ↓ move,
  Enter or Tab picks instead of sending, Esc closes. A pick puts "@Name " in
  the plain text, and `send` then also carries the picks, for the host to
  turn into mentions; without `mentionable`, `send` carries the text alone.
  `emojiPicker` (messaging) adds a smiley left of the paperclip that opens
  `CEmojiPicker` in a popover and puts the pick in at the caret, over any
  selection, the caret after it. `emojiShortcodes` (messaging) opens
  `CEmojiShortcodeList` when ":" and two letters or more are typed at a
  word's start (`useEmojiShortcodes`), picked as the @ list is, the pick put
  in place of the ":word" with a space; the @ list wins when both would
  open. The emoji data is loaded only by a composer offering either.
  Every link in the chat opens in a
  new tab, beside the chat. A link into @Human in a reply is drawn as a chip
  (`decorateLinks`) once the server has named it for this reader
  (`useLinkPreviews`): its kind's tile, its name, where it lives and, for a
  record, its status; something the reader may not read shows only its kind.
  A reply's tool results that have a view (`chat-views/`, see
  `lib/vue/vue.intent.md`) are drawn above its text, and the run going on
  draws them as their calls end; `hideViews` draws none of them. The
  server sends views for a run from the webapp's chat or answering in
  Messaging (drawn there by `CMessagingAssistantCard`), and none for an
  agent with Show views off. Its markdown is spaced and sized for chat (`chat-md`) over the shared
  rich-text styles, which are sized for documents and alone draw quotes,
  code and code blocks; on one's own message they turn translucent.
  A `run` prop shows the run going on as it happens: an activity block folded
  to "Working · m:ss · <the step it is on>" that a click opens to its trail,
  and under it, in the bubble, what the run said before each tool call, then
  the reply as it is written. Each run starts folded. The trail
  (`CChatTrail.vue`) is a rail in the order things happened: each thought as
  Markdown, then the tool call it led to (running, done, failed, waiting);
  the live trail leaves out what was said, which stays in the bubble.
  `hideThinking` leaves the thoughts out; `hideToolUsage` leaves the calls
  out, with every tool name, the folded line included ("Thinking · m:ss").
  With both the block is one line instead: "Working · m:ss". A chat that
  passes no run shows the thinking bubble while `executing`.
  A finished reply folds its trail (or, without one, its `thinking` then its
  `activity` steps) into a closed block ("Worked for 38s · 3 steps", the
  count left out with `hideToolUsage`), filtered the same way; with nothing
  left to show it has none. Every message with a `createdAt` shows its time under the bubble, the
  full timestamp as its tooltip, a reply adding how long it took; a day line
  ("Today", "Yesterday", a date) comes before the first timed message and
  wherever the day changes.
  Every reply's bubble (stored, live, thinking) carries `chat-reply`, the hook
  a host recolours it by (the Assistant page: the surface colour).
  Every reply has a ⋯ menu: Copy (its Markdown as written) and Copy as plain
  text, with "Copied" beside the time for two seconds. With `retryable`, the
  last reply's menu adds Ask again while nothing runs, which emits `retry`
  with the question it answered; the chat sends that as a new turn below it.
  A `notice` message is a turn that did not finish: `stopped` is a quiet line
  ("Stopped before finishing."); any other code is a card where the reply
  would be, saying by its code what happened in the person's words (the
  model, limit or budget named when the server stored it), with a link to
  fix it from `fixLinks`, Try again on the last one (with `retryable`, while
  nothing runs, emitting `retry`) unless retrying cannot help, New chat
  (`new-chat`) for a conversation too long or over budget, and the server's
  own text folded under Details. The `failure` translations word it.
- `chatRun.ts` — a run as the chat shows it (`newRun`, `applyRunEvent` folding
  the stream's events; text written before a tool call moves to the
  reasoning as a `said` thought of its own, never joined to another) and `toChatMessages`: a stored conversation as chat messages,
  each reply carrying the tool calls since its question (a call whose result
  carries an error has failed) and the time since it. A call whose result
  the server sent with a view (`view`: its UI resource and view data) that
  the chat draws keeps it (`views`, in call order), live or stored; a call's
  end lands on the first call of its tool still running, as calls end in the
  order they were made. Views
  that no text followed (a turn answered by its views alone, or cut short)
  are a reply of their own, with no text. Text stored alongside
  tool calls is reasoning, as it is while the run goes; the reply is the text
  with none. Both keep a `trail`, the thoughts and calls in the order they
  happened, the same either way; `trailOf` is a reply's trail. Context and tool messages are not shown; a stored `notice`
  (`noticeMessage`: its `code` and `detail`) is; messages stored before
  times have none. `endsInFailure` is a conversation whose last turn is a
  notice other than `stopped`. A question sent here carries the time it was sent until
  the stored one replaces it.
- `conversationList.ts` — `useConversationList`: the rows the list shows
  for a set of agents, the agents New chat offers (`choices`, the Assistant's
  `placeAgents('assistant')` for the drawer and the Assistant page; every
  agent of a chat scoped to its own), and what picking, starting and deleting one does to
  the store, opening another agent through the chat's own active agent when
  it is given one; `firstQuestion` and `conversationName`. Exported, for Home's
  Continue.
- `CAgentConversations.vue` — that list on its own, over the drawer's agents,
  always open, for a host that shows it beside a chat of its own (the
  Assistant page's sidebar). Each
  row is one line that fades out at its end (`singleLine`), the whole name in
  a tooltip after half a second.
- `CConversationTabs.vue` — multi-conversation tab strip; no surface uses it.
- `translations.ts` — `AgentChatTranslations` contract + `makeAgentChatTranslations(t, prefix)`.
- `sidebarAgents.ts` — which agents Home's Ask and the Assistant with its drawer offer: switched on, runnable by the person, offered in at least one of the two places (`meta.offer.notIn` names the places an agent is left out of, `home` and `assistant`; empty is both), and offered to everyone signed in (`offer.everyone`), one of the person's roles or the person; a bypass role holder sees every agent offered to anyone. `startingAgent` is the agent a place starts with: the instance's (`assistant.home` / `assistant.chat`) when offered there, else the shipped @Human Assistant, else the first offered there; `placeChoices` is what a person may start with there, that one first, and only that one while the place lets nobody pick. The agent is chosen at New chat, never switched in the header.

## Contracts consumers rely on

- Zero i18n coupling: every caller passes a `translations` object built from
  its own key prefix via `makeAgentChatTranslations`. New strings extend the
  interface and every call-site prefix.
- CAgentChat props: `allowedAgentIDs` (allowlist — when set, agents resolve
  via API and bypass sidebar roles, and the chat keeps its own active agent:
  the store's is the drawer's, and a page block or the agent editor never
  moves it), `defaultAgentID`, `autoResume`, `readonly` (conversations
  are listed and read, but the composer is disabled, nothing is sent or
  retried, no approval is offered and none is deleted — the page builder's
  preview), and
  `contextProvider` (callable whose result is sent as `context` on agentExec —
  how the page block attaches record/page IDs without UI changes), and
  `listPlacement`: `beside` (the drawer) shows the conversation list as a
  panel left of the drawer, over the page, open from the start when the
  window is at least 1100px wide and staying open on a pick; its › folds it
  and ☰ in the header brings it back; with `listOpen` false it waits for ☰
  instead (the agent editor, where the card lands beside the chat column,
  over the form). `over` (the default, the page block)
  starts folded and slides the list over the chat's own left side; a pick,
  Escape or a click outside closes it again. `none` (the Assistant
  application's page) shows no list and no ☰: the host shows
  `CAgentConversations` beside it. `headerTo` names an element outside the
  chat that shows its header instead (the Assistant page: the shell's topbar
  title), at the size of a page title.
- CAgentChat emits `turn` when a turn ends: `{agentID, conversationID,
prompt, response}` with exec's whole response (decisions, tool calls,
  usage, the compiled prompt), or `{…, error}` when it failed. `prompt` is
  the question asked, empty for an approval. The agent editor's Inspect is
  built from it.
- APIs arrive via inject (`$SystemAPI`, `$Auth`), never imports.
- CAgentChat runs a turn through `agentExecStream` when the injected client
  has it. The run is kept on its conversation in the store (`run`), so closing
  the drawer or switching tab or agent does not lose it, and its events land in
  the conversation it started in. When it ends, the stored conversation
  replaces what it showed (times, steps). The server stores why a run
  stopped or failed as a notice, so it shows on every screen and after a
  reload; the chat adds the live note itself only when the stored
  conversation ends without one. Someone who may edit the agent gets fix
  links: the agent's settings for a timeout, budget, model or provider choice,
  the providers for a key or a missing provider. Stop asks the server
  (`aiConversationStop`), which owns the run: closing the drawer, the tab or
  the browser leaves it going. Without the route it runs whole turns.
  On mount, and whenever the store hears of one, the sidebar chat opens the
  active agent's runs going on elsewhere (another tab or device, or before a
  reload) in their own tabs and follows them from their start. A chat with
  `allowedAgentIDs` (a page block) does not. The active agent's
  `meta.hideReasoning` hides its thinking, `meta.hideToolUsage` its tool
  calls and `meta.hideViews` its views.
  The `run` translations (reasoning, stop, stopped, working, workedFor, steps,
  loadingTools, stepFailed, stepWaiting, today, yesterday) label this. Before
  anything is sent, an agent the server reports a `setup` for (no AI provider
  set up, or several and none chosen) shows a `setup` message: a step and a
  link for someone the server says can fix it, "ask an administrator" for
  everyone else. It replaces the
  empty-chat text, and the composer is off with `setup.waiting` as its
  placeholder until the agent list is read again.
- A run that stops to ask before a tool call (`useAgentTurn`'s `pending`)
  shows the approval card above the composer, not among the messages: the
  tool it wants to use, a red line when the call deletes data, and Don't
  allow, Allow once, and Allow the tool for this chat; when approving every
  change would cover the call (`allChanges`), also Allow all changes for this
  chat, noting that deletes still ask every time. When the tool previewed
  the call (`preview`: a record update), the card names the record and its
  module instead of the tool and draws the change table
  (`CRecordChangeView`) under them, whatever the agent's Show views switch
  says: it is part of the question. The `approval` translations word it.
- A question queued in `useAgentChatStore` (`queuePrompt`) is sent by the
  sidebar chat, once it is mounted and has an agent, as a new conversation
  when the open one already has messages; the queue is then empty. A chat
  with `allowedAgentIDs` (a page block) never takes it.

## When changing this

Multiple surfaces share one store — verify sidebar, page block, and preview
after changes; a store-shape change breaks all three at once.
