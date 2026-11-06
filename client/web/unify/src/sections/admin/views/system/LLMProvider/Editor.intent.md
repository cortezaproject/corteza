---
kind: file
covers: Editor.vue
backfilled: true
owner: fe
depends-on:
  - client/web/unify/src/sections/admin/routes.js
  - lib/js
  - lib/vue
touched-by: []
tests: []
---

# LLMProvider Editor view

## Intention

Create or reconfigure one LLM provider: identity, provider kind, prompt URL,
response timeout, and the API key — the credential AI features depend on.

## UX capabilities

- Provider kinds offered: Mistral, Anthropic, OpenAI, and "other" (any
  OpenAI-compatible server); the kind picks the server's model profile and so
  the API it speaks.
- Create mode requires provider + API key inline, except for "other", whose
  key is optional (a self-hosted server such as Ollama may need none); edit
  mode moves the key to a dedicated "update key" dialog (write-only — entered
  fresh, never shown). The dialog saves the provider as last stored plus the
  key, never the form's unsaved edits; with none pending the editor stays
  clean afterwards.
- The header tag shows the status the server's last check gave: active,
  unauthorized (no key, or the provider answered 401/403), unreachable (any
  other failure). "Check again" re-runs the check (needs update permission).
  A check made by this page — create, save, key update, check again — returns
  why it left the provider inactive (`statusReason`, never stored): a warning
  toast on create, a message above the form otherwise.
- The server stores the prompt URL without a trailing slash, and an Anthropic
  URL without `/v1` (the adapter adds it); it refuses a kind other than
  anthropic, openai, azure, mistral or other.
- Provider and prompt URL sync both ways: picking a provider prefills its
  default URL, but only over an empty field or another provider's default —
  a hand-edited URL survives a provider switch. Typing a known default URL
  switches the provider; any other URL leaves the kind as chosen, since a
  proxy or regional endpoint speaks its vendor's API. Both react to edits
  only, never to loading a record: a stored provider opens as stored and clean.
  The kinds, their URLs and both syncs are `providerKind.js`'s.
  Validation reads the kind from the record, since the watcher changes it
  without the form hearing of it.
- "Response timeout" (`config.timeout`): how long the provider may send
  nothing — before it answers, or between parts of a streamed answer —
  before a call fails. A reply that keeps arriving is never cut; the agent's
  own timeout bounds the run. Picked with `CInputDuration`: "Default (10
  minutes)" (empty), 30 seconds to 15 minutes, or Custom; the server rejects
  anything but a positive Go duration ("90s", "5m").
- "Default for new agents" (`config.default`): the provider a new agent naming
  none is given when it is created. At most one is the default; the server
  clears the others and refuses it on a guard provider.
- Delete (gated by `canDeleteLlmProvider`); unsaved-changes guard on leave.

## Routes

- `system.llmProviders.create` → `/system/llm-providers/new`;
  `system.llmProviders.edit` → `/system/llm-providers/:llmProviderID`.
- Successful create redirects to `.edit`; back action → `system.llmProviders`.

## When changing this

- The API key must stay out of the regular save payload on edit — it rides
  only on the explicit key-update call and is cleared afterwards.
- The two provider/URL watchers are a pair; changing one without the other
  causes prefill loops or stuck "other" state.
