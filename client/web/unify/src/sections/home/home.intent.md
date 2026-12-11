---
kind: folder
covers: recursive
owner: fe
depends-on:
  - lib/vue/src/components/agent/CAgentChat.vue
  - lib/vue/src/components/notifications/CNotificationsDigest.vue
  - lib/vue/src/stores/useAgentChatStore.ts
touched-by:
  - client/web/unify/src/sections/index.js
tests:
  - client/web/unify/e2e/sections/home/home-app.spec.ts
  - client/web/unify/e2e/sections/home/home-setup.spec.ts
  - client/web/unify/e2e/sections/home/home-today.spec.ts
  - client/web/unify/e2e/sections/assistant/assistant-app.spec.ts
  - client/web/unify/src/sections/home/chatRedirect.test.js
  - client/web/unify/src/sections/home/askPresets.test.js
  - client/web/unify/src/sections/home/band.test.js
  - client/web/unify/src/sections/home/builtinApps.test.js
  - client/web/unify/src/sections/home/composables/useOnboarding.test.js
  - client/web/unify/src/sections/home/components/SetupChecklist.test.js
  - client/web/unify/src/sections/home/components/SetupReminder.test.js
  - client/web/unify/src/sections/home/components/wizard/WelcomeWizard.test.js
  - client/web/unify/src/sections/home/greeting.test.js
  - client/web/unify/src/sections/home/today.test.js
  - client/web/unify/src/sections/home/yourWork.test.js
---

# Home section

## Intention

The landing page of the unified app at `/`, the same page for everyone: Today,
the person's work day — what waits on them in the order to do it, the one
thing first, with the assistant, what changed while they were away and their
recent conversations beside it; the assistant takes the work's place when
nothing waits, and asking opens the Assistant's page (/assistant). All of
the assistant is there only while the Assistant application opens for the
person; without it the search takes Ask's place, while the instance's Enable search is on. While the
setup checklist is up it is the whole page. At the top one band changes
with who the person is and where they and the instance stand: setting the
instance up for someone who can, a once-only welcome for everyone else.

## Map

- `index.js` — section registration: single `home` route at `/`, no gate (a
  user with no applications lands here), no sidebar; `/?chat=1`, where the
  conversation used to open in the page, redirects to `/assistant`. The topbar hides the home button, which would open this page; the
  assistant button, the app selector (whose tile menu picks the person's home
  application and orders the list) and notifications stay.
- `views/Home.vue` — the page (see `views/Home.intent.md`).
- `builtinApps.js` — which applications are built in, keyed by URL, and for
  one provisioned without a description, the shipped one-line description; a
  description on the application always wins. Nothing on Home lists the
  applications; the descriptions serve the welcome's starters.
- `band.js` — the band rule, pure and tested (`band.test.js`):
  - Setup steps (AI provider, email, sign-up, team, first project), each shown
    only to someone holding its permission (`llm-provider.create`,
    `settings.manage`, `user.create`, `project.create`) and left out when its
    fact cannot be read. The first three are essential.
  - `homeBand`: an essential step open and the wizard never closed → `wizard`;
    after it, anything open → `checklist` unless hidden since it was last
    brought back (`checklistHidden`); an essential step open
    after that → `needsSetup` unless put off for the browser session; else the
    welcome once (`welcome`, or `welcomeNoAccess` when nothing can be opened)
    until dismissed; else `none`. No account age is consulted: someone on an
    instance that predates this sees it once too.
  - `welcomeStarters`: up to four — what is waiting on them, then Projects and
    Service Desk, then the other openable applications in menu order, and Ask
    @Human when the Assistant opens and an assistant agent is available.
- `askPresets.js` — the Ask bar's presets in groups (get around, build,
  automate, set up @Human), each naming the resource kind it is about (its
  icon in the menu, from `resourceKind`, and on its chip, the glyph in the hue of the admin
  sidebar group that kind sits under, `CONCERN_HUES`, else the kind's own) and
  kept to whoever can act on it: building ones to `project.create` (the
  chatbot one to `chatbot.create`), the automation one to
  `ng-automation.create` or `workflow.create`, the projects questions to
  someone who can open Projects, the own-requests one to someone who can open
  the Service Desk, adding a colleague to `user.create`, a setup one while that
  step is open for them; `pickSuggestions` takes two for the box in an order drawn once
  per visit. `liveSuggestions` puts what waits first: summarise the most
  urgent request (late or near), what waits for approval, what is about to
  breach (more than one urgent). Every preset and live suggestion names the
  assistant tools it is answered with (`tools`), each in the generated tool
  reference (`docs/reference/mcp-tools.gen.md`); none sets up a recurring
  automation.
- `greeting.js` — the name Home greets a person by (`greetingName`) and the
  first name a sentence calls them by (`firstName`: the first word after any
  titles), tested (`greeting.test.js`).
- `today.js` — Today's rules, pure and tested (`today.test.js`):
  - `queue`: one list of requests, gate requests and reminders, in tiers —
    a request past its deadline (longest late first), a gate request waiting
    on the person (oldest first), a request near its deadline, what is due
    today by time (request deadlines and reminders), the rest by priority.
    Requests waiting on someone else (`waiting_customer`, `third_party`, or a
    paused clock) go apart. What the person put off goes after the rest,
    keeping its tier.
  - `dayLine`: the hours the line spans (`lineSpan`: half an hour before
    the first thing on it, now included, to half an hour after the last, on
    the half hour, at least
    eight hours, within the day) and a pin for each thing late, due today
    or done today with its state, drawn apart from the pin before it;
    `labelLanes`: which of two lanes each label takes from where it spans,
    measured on screen by `TodayHeader`.
  - `sentence`: the opening and the parts (see `views/Home.intent.md`).
  - `sinceLabel`: how far back the oldest unread update goes.
  - `doneToday`: requests the person works resolved today, gates they signed
    today, reminders they dismissed today.
- `yourWork.js` — the readers `today.js` builds on, tested
  (`yourWork.test.js`): `workRequests` (a request with its SLA clock),
  `isUrgent`, `waitingApprovals` (open gate requests whose signing roles the
  person holds and has not signed), `dueReminders`, and where each kind opens
  (`requestRoute`, `approvalRoute`, `reminderRoute`, `itemRoute`).
- `composables/useToday.js` — Today's reads, afresh on each visit, each on its
  own (one that fails stays empty): the open requests the person works and
  those resolved since the start of today, every gate request with each
  project's roles and the names of who asked, only when the person can open
  the Service Desk; their reminders up to the end of today, for everyone.
  `putOff` keeps what the person put off in `sessionStorage`
  (`home.today.later`).
- `composables/useItemTile.js` — a Today item's kind as the Now card, the
  After list and the day line draw it: its Service Desk section's icon and
  hue for a request, the project's for an approval, the reminder's, and the
  kind's name.
- `composables/useInstanceSetup.js` — the instance facts, each read only with
  its step's permission: an LLM provider exists, `smtp.servers` has a host,
  `auth.internal.signup.enabled` (never stored reads as closed) and
  `auth.internal.signup.decided` (an administrator chose to keep it open; the
  sign-up step is done for every administrator once it is set), more than one
  user, a project exists.
- `composables/useOnboarding.js` — `user.meta.onboarding`: when the person
  dismissed the welcome, closed the wizard, hid the checklist and last
  brought it back; saving a moment again records the new time. The session's user does not carry it, so it is read from
  the person's own user record and the band waits for it; each close saves
  the user (a self-update) and is undone if the save fails. The server keeps
  any moment an update leaves out (`keepOnboarding` in
  `server/system/service/user.go`), so the topbar's theme or the app list's
  home pick, which send the session's meta, never reopen anything.
- `components/` — `SetupChecklist`, `SetupReminder` (one row: progress over
  every step, the essential ones still open, and "Continue setup"),
  `WelcomeCard`, and
  `StarterButtons` (the welcome's places to go, also the guide's last page);
  Today's `TodayHeader`, `NowCard` with `NowActions`, `ThenList`, `SinceAway`, `AskBox` and `HomeSearchBox` (Ask's place without the Assistant).
- `components/wizard/` — the setup guide: `WelcomeWizard` is a dialog of one
  fixed height that walks a welcome page and then each step the person may
  do, with Back, Skip (Next once a step is done) and Finish later (not on the
  last step), and in the footer "Step N of M" over the setup steps alone; each step does its work in place and asks Home to read the
  instance facts again. When the last open step is saved, or Finish is
  pressed with nothing open, it ends on "You're set up" with the starters and
  only Close; Finish with a step still open closes it.
  - `AiProviderStep` — creates an active provider, made the default, from the
    kinds and URLs of `admin/views/system/LLMProvider/providerKind.js`.
  - `EmailStep` — `SmtpServerFields` (TLS folded) and `checkSmtpServer` from
    `admin/views/system/Email/`; saving writes `smtp.servers` as one server.
  - `SignupStep` — invite only writes `auth.internal.signup.enabled: false`;
    keeping sign-up open writes `auth.internal.signup.decided: true`.
  - `TeamStep` — per person `userCreate`, then the chosen role
    (`roleMemberAdd`), then `userSendInvite` when email is set up, unless
    the create answer says `invite: sent` (the Invite email setting already
    sent it); the roles offered leave out system, bypass, context, project
    and archived ones.
  - `ProjectStep` — creates a draft project and links to it.

## Data touched

- `useApplicationsStore` (the welcome's starters, the Ask presets, and
  whether Service Desk and the Assistant can be opened); `useNotificationsStore` (loads unread
  notifications when the store holds none yet; opening one marks it read);
  Today reads the Service Desk list (`workerID`, open statuses; and resolved
  ones with `resolvedAfter`), the gate requests, each project's roles, a
  request's messages, users by ID, and reminders (`assignedTo`,
  `scheduledUntil`). The Now card writes through the same APIs the Service
  Desk and approvals use: a request message, a request update (status only,
  the rest as listed), a gate signature, a reminder dismissed or snoozed; and
  runs the drawer's assistant once for a draft (`agentExec`, which keeps the
  conversation in the person's history); `useAgentChatStore` (the
  agents when it holds none, each agent's history, `queuePrompt`, opening a
  past conversation), `useConversationList` (Continue's rows) and
  `useRightSidebarStore` (opens `notifications`).

## When changing this

- The Ask box never runs the assistant itself: it queues the question and
  opens the Assistant's page, whose `CAgentChat` sends it
  (`lib/vue/src/components/agent`), to the agent picked on Home. Whether the assistant is offered at all is
  `sections/assistant/access.js`, the rule the shell's drawer follows too.
- The wizard writes only through the admin APIs its steps' permissions already
  gate; it holds no rule of its own about what a setting means.
