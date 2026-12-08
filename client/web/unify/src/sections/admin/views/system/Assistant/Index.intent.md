---
kind: file
covers: Index.vue
owner: fe
depends-on:
  - lib/vue
touched-by:
  - client/web/unify/src/sections/admin/routes.js
  - client/web/unify/src/sections/admin/sidebar/adminNav.js
tests:
  - client/web/unify/e2e/sections/assistant/assistant-settings.spec.ts
  - client/web/unify/src/sections/admin/views/system/Assistant/Index.test.js
---

# Assistant settings view

## Intention

The assistant for the whole instance, on one page: whether it is on, and for
each place that asks @Human, the agent it starts with, and for the Assistant
whether people may pick another. Where and to whom an agent is offered stays
on the agent.

## UX capabilities

- Admin › AI › Assistant (`/admin/system/assistant`), under LLM providers in
  the drawer, shown to whoever may read settings; Save needs
  `settings.manage`.
- An Assistant section: a switch (`assistant.disabled`, shown on when the
  setting is not true). Off, Home has no Ask, the top bar no assistant
  button or drawer, and `/assistant` sends the person Home; conversations are
  kept. Under it, a line saying who may use the assistant is the Assistant
  application's access, with a link to that application in a new tab.
- A Home's Ask section and an Assistant and its drawer section, each one
  object setting (`assistant.home`, `assistant.chat`): Default agent, the
  instance's active agents offered to someone and offered in that place, the
  shipped assistant as the empty choice (`agentID`), half a row wide. The
  Assistant's section has beside it, in the same row, a switch for letting
  people choose another agent (`pickDisabled`, shown on when not true); Home's
  has none, and a `pickDisabled` already stored for Home is kept as it is. An
  agent the setting holds that is no longer offered there stays listed as
  the agent set now. Both are held while the assistant is off.
- The page opens clean and Save writes only the settings that changed, a
  place as its whole object holding only what is set.

## When changing this

- A person whose starting agent is not offered to them starts on the shipped
  assistant, else the first agent offered to them there
  (`lib/vue/src/components/agent/sidebarAgents.ts`).
- The switch hides the assistant; it does not stop agent runs on the server,
  which the agents' own permissions decide.
- @Human in conversations has its own setting in Admin › Messaging.
