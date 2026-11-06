---
kind: folder
covers: recursive
owner: fe
depends-on:
  - lib/vue/src/components/navigation/CAppList.vue
  - lib/vue/src/components/notifications/CNotificationsDigest.vue
  - lib/vue/src/stores/useAgentChatStore.ts
touched-by:
  - client/web/unify/src/sections/index.js
tests:
  - client/web/unify/e2e/sections/home/home-app.spec.ts
  - client/web/unify/src/sections/home/builtinApps.test.js
---

# Home section

## Intention

The landing page of the unified app at `/`, the same page for everyone: a
greeting, an Ask bar for the assistant, the applications the person can see,
grouped, and the notifications that need them.

## Map

- `index.js` — section registration: single `home` route at `/`, no gate (a
  user with no applications lands here), no sidebar. The topbar hides the app
  selector and the home button, which this page makes redundant; the assistant
  and notifications buttons stay.
- `views/Home.vue` — the page (see `views/Home.intent.md`).
- `builtinApps.js` — the home page groups (`build`, `run`, `administer`) and,
  for a built-in application provisioned without them, its group and the
  shipped one-line description, keyed by its URL. A value on the application
  always wins; any other application without a group sits under build.

## Data touched

- `useApplicationsStore` through `CAppList`; `useNotificationsStore` (loads
  unread notifications when the store holds none yet); `useAgentChatStore`
  (`queuePrompt`) and `useRightSidebarStore` (opens `agent` or
  `notifications`).

## When changing this

- The Ask bar never runs the assistant inline: it queues the question and
  opens the sidebar, whose chat sends it (`lib/vue/src/components/agent`).
- A group, heading included, shows only when it lists something; a search that
  hides every application says so once, below the groups.
