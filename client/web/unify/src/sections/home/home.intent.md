---
kind: folder
covers: recursive
owner: fe
depends-on:
  - lib/vue/src/components/agent/CAgentChat.vue
  - lib/vue/src/components/navigation/CGroupedNav.vue
  - lib/vue/src/components/notifications/CNotificationsDigest.vue
  - lib/vue/src/stores/useAgentChatStore.ts
touched-by:
  - client/web/unify/src/sections/index.js
tests:
  - client/web/unify/e2e/sections/home/home-app.spec.ts
  - client/web/unify/e2e/sections/home/home-setup.spec.ts
  - client/web/unify/src/sections/home/askPresets.test.js
  - client/web/unify/src/sections/home/band.test.js
  - client/web/unify/src/sections/home/builtinApps.test.js
  - client/web/unify/src/sections/home/composables/useOnboarding.test.js
  - client/web/unify/src/sections/home/components/SetupChecklist.test.js
  - client/web/unify/src/sections/home/components/SetupReminder.test.js
  - client/web/unify/src/sections/home/components/wizard/WelcomeWizard.test.js
---

# Home section

## Intention

The landing page of the unified app at `/`, the same page for everyone: the
applications the person can see, grouped, in the left sidebar; the assistant
in the middle under a greeting, where a conversation goes on once asked; the
notifications that need them on the right. While the setup checklist is up it is the whole page. Above the assistant one band changes
with who the person is and where they and the instance stand: setting the
instance up for someone who can, a once-only welcome for everyone else.

## Map

- `index.js` — section registration: single `home` route at `/`, no gate (a
  user with no applications lands here), the apps sidebar open by default.
  The topbar hides the home button and the assistant button, which this page
  makes redundant; the app selector (whose tile menu picks the person's home
  application and orders the list) and notifications stay.
- `sidebar/HomeSidebar.vue` — the applications in a `CGroupedNav` under the
  home page groups, with a search; one that cannot be opened is greyed. An
  application this app hosts is a link in place, any other a page load.
- `views/Home.vue` — the page (see `views/Home.intent.md`).
- `builtinApps.js` — the home page groups (`build`, `run`, `administer`) and,
  for a built-in application provisioned without them, its group and the
  shipped one-line description, keyed by its URL. A value on the application
  always wins; any other application without a group sits under build.
  `appTile`: the sidebar icon — the application's own icon and colour, else a
  built-in's resource kind in its sidebar concern's hue (automation orange,
  AI violet, data indigo) or the kind's own, else the application kind's.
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
    Human when an assistant agent is available.
- `askPresets.js` — the Ask bar's presets in groups (get around, build,
  automate, set up Human), each naming the resource kind it is about (its
  icon in the menu, from `resourceKind`, and on its chip, the glyph in the hue of the admin
  sidebar group that kind sits under, `CONCERN_HUES`, else the kind's own) and
  kept to whoever can act on it: building ones to `project.create`,
  automating ones to `ng-automation.create` or `workflow.create`, the
  projects question to someone who can open Projects, a setup one while that
  step is open for them; `pickSuggestions` takes two for the box in an order drawn once
  per visit.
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
  `StarterButtons` (the welcome's places to go, also the guide's last page).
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
    (`roleMemberAdd`), then `userSendInvite` when email is set up; the roles
    offered leave out system, bypass, context, project and archived ones.
  - `ProjectStep` — creates a draft project and links to it.

## Data touched

- `useApplicationsStore` (the sidebar); `useNotificationsStore` (loads unread
  notifications when the store holds none yet); `useAgentChatStore` (the
  agents when it holds none, each agent's history, `queuePrompt`, opening a
  past conversation) and `useRightSidebarStore` (opens `notifications`).

## When changing this

- The Ask box never runs the assistant itself: it queues the question and
  opens the page's conversation, whose `CAgentChat` sends it
  (`lib/vue/src/components/agent`).
- The wizard writes only through the admin APIs its steps' permissions already
  gate; it holds no rule of its own about what a setting means.
- A sidebar group, heading included, shows only when it lists something; a
  search that hides every application says so once.
