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

The page a signed-in person starts from: who they are greeted as, one place to
ask the assistant, every application they can see with a line on what it is
for, and what needs their attention.

## UX capabilities

- Greeting by time of day with the person's first name (name, else handle,
  else email), and today's date in the UI locale.
- The router's `denied` and `homeUnavailable` query values each show a notice
  under the greeting.
- The band (`band.js`), once permissions, applications and the instance facts
  are loaded: the setup checklist (headed as a welcome until the wizard is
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
- Ask bar: a question, typed or one of the suggestions, is queued for the
  assistant and the assistant sidebar opens; the button carries the send icon
  the assistant's own composer uses. Two suggestions, each with its preset's icon in its hue, on one line with
  the ⋯ chip, are drawn at random
  each visit from the presets the person can act on (`askPresets.js`), and a
  ⋯ chip beside them opens every one of those presets in groups.
- Your apps: a search and one `CAppList` tile grid per group (Build, Run,
  Administer), each with the tile menu that sets the person's own home page.
- Needs your attention: `CNotificationsDigest` over the shared notifications
  store; opening one marks it read and opens what it points at; See all opens
  the notifications sidebar.

## Routes

`home` at `/` (`meta.section: 'home'`); no params. The entry redirect to a home
application (`router/homeEntry.js`) runs before this page and is skipped by any
query.

## When changing this

- The page scrolls as a whole inside the shell; the panels have no scroller of
  their own.
- The greeting is a `div`: the topbar is the page's only `header`.
