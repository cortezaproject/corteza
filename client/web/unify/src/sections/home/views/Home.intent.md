---
kind: file
covers: Home.vue
owner: fe
depends-on:
  - client/web/unify/src/sections/home/builtinApps.js
  - client/web/unify/src/sections/home/today.js
  - client/web/unify/src/sections/home/composables/useToday.js
touched-by:
  - client/web/unify/src/sections/home/index.js
tests:
  - client/web/unify/e2e/sections/home/home-app.spec.ts
  - client/web/unify/e2e/sections/home/home-setup.spec.ts
  - client/web/unify/e2e/sections/home/home-today.spec.ts
  - client/web/unify/e2e/sections/assistant/assistant-app.spec.ts
---

# Home view

## Intention

The page a signed-in person starts the work day from: setting the instance
up, or a welcome, at the top; under it Today — a sentence about the day, the
assistant the width of the page, then the one thing to do first with the
rest in order under it, and what changed while they were away and their
recent conversations beside it.
The applications are in the topbar's app selector.

## UX capabilities

- While the setup checklist is up (band `wizard` or `checklist`) it is the
  page, centred in the page's height under any notice, with the instance's
  logo, the greeting and a line of welcome over it: no Today until every step
  is done or the checklist is hidden. Nothing besides the notices shows
  before the band is known, so the rest never appears only to leave. The
  everyday page has no logo.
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
- Today shows once its reads have answered (`useToday`), so the layout never
  swaps under the person. Its header (`components/TodayHeader`):
  - the date and time in the UI locale;
  - the sentence (`sentence` in `today.js`): an opening by time of day with
    the first name (`firstName` in `greeting.js`: the first word after any
    titles ending in a full stop, of the name, else handle, else email) — "Nearly there" with one
    thing left after 15:00, "You're clear" with nothing left and something
    done today — then up to three parts, joined the way the locale lists
    things: how many requests are late, who waits on the person's signature
    (or how many approvals), what is due today (named when one, "was due"
    once its time has passed). Each part is a link to the first thing it
    names, in medium weight and underlined on hover; late reads in orange. With nothing
    waiting it says so, or how much was done today;
  - the day line, from half an hour before the day's first thing (now
    included) to half an hour after its last, on the half hour, at least eight hours and within the day,
    inset from the ends of its track: every second, third or fourth hour
    inside it above it as the locale writes a time, the time now as a tick, and on it
    a pin per thing late (its kind's tile at its deadline, or the line's
    start when that was before today, its label in orange), due today (its kind's tile, faded once past) and
    done today (a green square check, when it was done); each pin opens its
    item and names it in a tooltip, its label under the line (centred on
    its pin, or near either end flush with the tile's outer edge) in one of two
    lanes by its measured width (a label that fits in neither is left out,
    and on a phone every one is), and a pin and its label answer each
    other's hover.
- Under the header, the Ask box the width of the page. Under that, on the
  left (`lg` and up; one column under it, the work first):
  - **Now** (`components/NowCard`): the first thing in the queue, its kind's
    icon in a soft tile (`CIconTile`, the icon and hue of its Service Desk
    section, of the project, or of reminders) beside its title, and under it
    the kind, a request's reference with its status and priority (and its due time when no
    clock shows it), who asked for an approval and when, or a reminder's
    time; a request's
    latest message (else its description) and its SLA bar; an approval's
    signatures so far. What the person can do about it in place
    (`components/NowActions`), each saved at once, with a toast, and Today
    read again:
    - a request: a note to the people who work it, posted to its discussion
      (never shown to whoever raised it, which the box says); **Draft it with
      @Human** asks the drawer's assistant for a first draft from the request
      and its five latest messages and puts it in the box to edit; **Start
      work** on a new request saves it as listed with In progress, its first
      response;
    - an approval: **Sign**, with what was checked in a note — required unless
      the gate's settings ask for no evidence;
    - a reminder: **Done**, or moved to in an hour or to 9:00 tomorrow;
    - any of them: **Not now** puts it after everything else for the browser
      session.

    The card's top right corner opens it where it is worked: the request's
    Service Desk panel, the gate request's, a reminder's link.

  - **After** (`components/ThenList`): the rest of the queue in order, each a
    row with its kind's soft icon tile and title, and under the title the
    kind, a request's reference with its status or who asked, and its time or priority in a pill;
    requests waiting on someone else (a customer, a third
    party, or a paused clock) folded under a count with Show, and unfolded as the
    same rows (`components/ThenRow`).

- On the right: what changed while the person was away
  (`components/SinceAway`), then Continue.
- With nothing in the queue the Ask box (`components/AskBox`) is larger and
  marked as the centre, and Since and Continue sit side by side under it.
- Ask box: a text box with Ask (the send icon the assistant's own composer
  uses); Enter asks, Shift and Enter breaks the line. Under the text two
  suggestions, each with its preset's icon in its hue, and the ⋯ chip with
  every preset the person can act on in groups (`askPresets.js`). What waits
  comes first (`liveSuggestions`): summarise the most urgent request when one
  is late or near, what waits for approval, what is about to breach; random
  presets drawn once per visit fill the rest. With more than one agent
  offered to the person on Home and picking on (`placeAgents('home')`), a
  chip before the suggestions names the agent Ask asks, the one Home starts
  with until another is picked from its menu.
- Asking, typed or a suggestion, makes that agent the chat's, queues the question and opens the
  Assistant's page (`/assistant`, `sections/assistant`): the box slides down
  to the foot of the page while the rest fades (at once under reduced motion),
  then the page opens on that question, whose chat sends it as a new
  conversation. A refused page brings the box back. The drawer and that page
  share the same conversations.
- Ask, its presets, Continue, the welcome's Ask starter and the Now card's
  draft are there only while the Assistant opens for the person
  (`sections/assistant/access.js`: switched on and admitted). Without it the
  search box (`components/HomeSearchBox`) takes Ask's place, the same size
  and as large when nothing waits, and opens the shell's search; an instance
  without search shows neither.
- Since: the unread notifications, one row per thing they are about
  (`CNotificationsDigest` grouped, three rows), headed by how far back they go
  (this morning, earlier today, yesterday, a weekday, a date); opening a row
  marks every notification it groups read and opens what it points at; See
  all opens the notifications sidebar.
- Continue: the three newest conversations across the agents the drawer
  offers (`sidebarAgents`, read here as the topbar's assistant button reads
  them), as the Assistant's list has them (`useConversationList`),
  each with when and that list's marker: a spinner while its run goes, ⚠
  when its last turn did not finish, a dot for a reply nobody has seen. A
  row opens its conversation on the Assistant's page; Open in the header
  opens the page on its latest one.

## Routes

`home` at `/` (`meta.section: 'home'`); no params. The entry redirect to a home
application (`router/homeEntry.js`) runs before this page and is skipped by any
query.

## When changing this

- The page scrolls as a whole inside the shell; the panels have no scroller of
  their own.
- The greeting is a `div`: the topbar is the page's only `header`.
- Today reads afresh on each visit and after each action, and stores nothing
  on the server of its own: "since you were away" is the unread
  notifications, not a saved last-visit time, and "Not now" lives in the
  browser session.
