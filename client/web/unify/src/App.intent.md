---
kind: file
covers: App.vue
owner: fe
depends-on:
  - client/web/unify/src/sections/index.js
  - lib/vue
touched-by:
  - client/web/unify/src/main.js
tests:
  - client/web/unify/e2e/sections/admin/application-custom.spec.ts
---

# App.vue — shell chrome

## Intention

Render the constant chrome around whatever section is active, and adapt it purely
from the section's declaration — App.vue must know no section specifics.

## UX capabilities

- Topbar (app menu, the spotlight search while the instance's Enable search (`ui.topbar.showSearch`) is on — its button, Ctrl/⌘+K and Home's box go together, and unset reads as off, the assistant's drawer button while the Assistant opens (`sections/assistant/access.js`: the application, and the instance's `assistant.disabled`), the messaging drawer button with its unread count while Messaging opens (`sections/messaging/access.js`; in the `right-tools` slot after search, left out where the section sets `hideMessagingSidebar` and while the instance's Show Messaging is off, which stores the same key in `ui.topbar`), profile menu incl. Reminders with its open count and section-contributed items, theme switch). Left out, with the live-change strip, on a route the active section's `topbarHidden(route)` names; the impersonation banner stays.
- Start-up: a plain cover hides the shell until the preload settles, with no fixed wait; the logo joins it only on a start slow enough to be noticed (`utils/bootSplash.js`). The cover keeps `data-test-id="boot-splash"` with or without the logo, which is what tests wait on.
- Branding follows the theme: the loader logo and the chrome read `useBrandLogo` against the app's current theme; the tab icon and desktop-notification icon read it against the OS colour scheme (`useOsColorScheme`), because the browser draws those on its own chrome.
- Per-section left sidebar: only when the section declares one; expand state remembered per section in localStorage, first visit uses `sidebarExpandedByDefault`; routes opt out via `meta.hideSidebar`.
- Global overlays: app-list sidebar, notifications, reminders (panel and due cards, `src/reminders/`), agent sidebar (only while the Assistant opens), messaging sidebar (only while Messaging opens, not on its own page, and not while Show Messaging is off), workflow prompts, permissions dialog, toasts, confirm dialog.
- A screen that throws while being drawn is replaced by a message in the content area (`components/ErrorBoundary.vue` around the routed view): the topbar, the sidebar and the overlays keep working, and moving to another route draws that route.
- Disabled-app gate: section whose registry application is disabled shows the "app disabled" screen instead of content. One exception: a switched-off custom application stays open, as a preview, to whoever may change its page (`canManageSourceOnApplication`) — the rule is `previewsSwitchedOffApp` in `sections/app/preview.js`.

## Data touched

- Stores: applications, notifications, presence, rightSidebar, workflowPrompts, rbac, users, namespaces (all from lib/vue), and reminders (`src/reminders/store.js`: fetched with the preload, `reminder` realtime messages routed to it, its open count on the profile menu's Reminders entry ahead of section items). The websocket's `onOpen` hands the presence store a sender, so what the tab has open is declared on every (re)connect; `presence` and `resource.changed` messages go to that store before the shell's own dispatch, and `agentRun` messages (one of the person's assistant runs starting or ending, on any screen) to the agent chat store, which also re-reads the runs in progress on every (re)connect, and which the shell hands the instance's `assistant.home` and `assistant.chat` at start (`setPlaces`); `chatMessage`, `chatRoom` and `chatRead` messages go to the chat store (`useChatStore`), whose rooms the shell reads once Messaging opens and which catches up on every (re)connect; and `CLiveChangeStrip` sits between the topbar and the page. The shell keeps the tab's presence place — screen (the route path) and container (the section's `presenceContainer`) — and mounts the one `CPresencePill` in the topbar's tools slot.
- `$Settings` (`ui.topbar`, `discovery.enabled`), `$Auth`, websocket, event bus.
- Provides `$appIconMap`, `$appReachable`, and `$search` (`available`, `open()`: the topbar's search, for a screen to open; `setPlaces(source, places)`: screens the section on show adds to the search's places, as the project shell does with its stages). The search's places are `utils/spotlightPlaces.js`: Home, the applications the app menu offers and the admin screens the admin drawer offers; agent context = route context + active section + `screen` (the page title and what open screens describe of themselves through `useAgentScreen`) (+ section `agentContext` enrichment).

## When changing this

- The realtime message dispatch and the search wiring live in `shell/` (`createRealtimeDispatch`, `useShellSearch`); the shell hands them its stores and keeps the websocket's lifecycle.
- Section adaptation goes through the section object (`sidebar`, `topbar`, `topbarHidden`, `profileItems`, `agentContext`) — never branch on section ids here.
- `currentWebapp` (route.meta.section) drives workflow-prompt visibility parity with the old standalone apps.
