---
kind: file
covers: Home.vue
owner: fe
depends-on:
  - client/web/unify/src/sections/home/builtinApps.js
touched-by:
  - client/web/unify/src/sections/home/index.js
tests:
  - client/web/unify/e2e/sections/home/home-app.spec.ts
---

# Home view

## Intention

The page a signed-in person starts from: setting the instance up, or a
welcome, at the top; under it, centred in the height left, who they are
greeted as, the assistant, and their recent conversations beside what needs
their attention. The applications are in the topbar's app selector.

## UX capabilities

- Under the top, the greeting, the Ask box and the row of recent
  conversations and attention sit together, centred in the height the page
  has left.
- Greeting by time of day with the person's first name (name, else handle,
  else email), and today's date in the UI locale.
- While the setup checklist is up (band `wizard` or `checklist`) it is the
  page, centred in the page's height under any notice, with the greeting and
  a line of welcome over it: no greeting, Ask box, recent conversations
  or attention column until every step is done or the checklist is hidden.
  Nothing besides the notices shows before the band is known, so the rest
  never appears only to leave.
- The router's `denied` and `homeUnavailable` query values each show a notice
  at the top of the page.
- The band (`band.js`), at the top under any notice, once permissions,
  applications and the instance facts are loaded: the setup checklist (headed as a welcome until the wizard is
  closed), the setup reminder, or the welcome card. A checklist step's
  action opens the setup guide on that step; the checklist's ✕ hides it once the
  person confirms, and also closes the wizard and the welcome. The reminder's
  "Continue setup" brings the checklist back and opens the guide on the first
  step still open; its close puts it off for the browser session.
- The setup guide (`components/wizard/WelcomeWizard`) opens by itself when the
  band is `wizard`, and from the checklist's "Open the setup guide" after
  that; it stays open until closed, whatever its steps do to the band. The
  first close records the wizard and the welcome as closed; a place picked on
  its last page closes it and goes there, as from the welcome.
- Ask box, centred under the greeting: a three-line text box with Ask (the
  send icon the assistant's own composer uses) beside it; Enter asks, Shift
  and Enter breaks the line. Inside the box under the text, two suggestions,
  each with its preset's icon in its hue, on one line with the ⋯ chip, are
  drawn at random each visit from the presets the person can act on
  (`askPresets.js`); the ⋯ chip opens every one of those presets in groups.
- Asking, typed or a suggestion, queues the question and turns the page into
  the conversation (`?chat=1`): the box slides down to the foot of the page
  while the rest fades (at once under reduced motion), then `CAgentChat` fades
  in at the Ask box's width, its conversation list beside it on the left (open
  from the start from a 1100 px window, as in the drawer, in room the page
  keeps for it), which sends the queued question as a new conversation. Its ✕, or the
  browser's Back, returns to the page; a page loaded on `?chat=1` opens the
  latest conversation. The drawer and this chat share the same conversations.
- Recent conversations, under the Ask box on the left of one row, headed like
  the attention panel beside it (its icon and title, the same height): the five
  newest across the agents the drawer offers (`sidebarAgents`, read here
  since the topbar's assistant button is not on Home), each opening in the
  middle. Without any, attention takes the whole row; under 768 px the two
  stack.
- Needs your attention, on the right of that row: `CNotificationsDigest` over the shared notifications store; opening one
  marks it read and opens what it points at; See all opens the notifications
  sidebar.

## Routes

`home` at `/` (`meta.section: 'home'`); no params. The entry redirect to a home
application (`router/homeEntry.js`) runs before this page and is skipped by any
query.

## When changing this

- The page scrolls as a whole inside the shell; the panels have no scroller of
  their own. The conversation fills the page's height instead, and its chat
  owns the scroller.
- The greeting is a `div`: the topbar is the page's only `header`.
