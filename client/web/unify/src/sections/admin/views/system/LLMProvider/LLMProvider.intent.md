---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on:
  - client/web/unify/src/sections/admin/routes.js
  - lib/js
touched-by:
  - client/web/unify/src/sections/home/components/wizard/AiProviderStep.vue
tests:
  - client/web/unify/src/sections/admin/views/system/LLMProvider/providerKind.test.js
---

# LLMProvider

## Intention

Configure LLM providers the platform's AI features can call: provider kind,
connection config, status, and the API key.

## Data touched

- `$SystemAPI.llmProvider*`; class-based resource `system.LlmProvider`.

## Map

- `List.vue` — unpaginated provider list with status (see sidecar).
- `Editor.vue` — provider form + write-only API-key dialog (see sidecar).
- `providerKind.js` — the provider kinds with their prompt URLs, which kinds
  may go without a key, and `useProviderKind`: picking a kind fills its URL
  and a typed URL that matches a kind picks it. The home page's setup wizard
  uses the same.

## When changing this

- The API key is a secret: it rides along only on the explicit key-update
  call and is cleared from state afterwards — never echo it back into forms.
