---
kind: file
covers: Editor.vue
backfilled: true
owner: fe
depends-on:
  - client/web/unify/src/sections/chatbot/views/Editor
  - lib/vue/src/stores/useChatbotStore.js
touched-by:
  - client/web/unify/src/sections/chatbot/index.js
tests: []
---

# Chatbot Editor view

## Intention

Create or edit a single chatbot with immediate visual feedback: the config form
sits beside a live, fully functional widget preview.

## UX capabilities

- One `CEditorSections` stack, no outer card or tabs: its rail lists the `Editor/` panels (General, Scenarios, Styling) under Configure, each bound with `v-model:<name>` to one shared `system.Chatbot` instance and mutating it in place, and Sessions under Operate.
- Sessions (edit mode only), opened from the rail in place of the panels: `CChatbotInbox` scoped to this chatbot, 5s refresh, as wide as the panels.
- Right-hand live Preview column beside the panels (below `md` a drawer, `CEditorAside`, opened by the toolbar's Show preview button), kept while Sessions is open.
- Toolbar above the panels (edit mode, hidden while Sessions is open): an Enabled/Disabled status pill and the permissions button (`canGrant`).
- Save gated: a name or handle is required and every scenario needs a unique, non-empty id; create redirects to the edit route of the new chatbot.
- Unsaved-changes guard via deep compare against a post-load/post-save snapshot; delete gated by `canDeleteChatbot`; widget-key regeneration behind a confirm (`chatbotRegenerateWidgetKey`).
- Describes the chatbot to the Assistant while open (`useAgentScreen`), so "this" in a question means it.

## Routes

`chatbot.create` at `/chatbot/create`, `chatbot.edit` at `/chatbot/:chatbotID/edit`; watches the `chatbotID` param so sidebar navigation between chatbots reloads in place.

## When changing this

- Sub-panels mutate the chatbot object their `v-model` binds directly — the dirty check and the Preview's remount watcher both rely on that single shared reference.
- Save strips derived styling fields (`logoURL`, `launcher.iconURL`, empty attachment IDs) before submit; any new derived/display-only field must be stripped there too.
- The agent list loaded here feeds the Scenarios panel's agent picker.
