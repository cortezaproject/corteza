---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on:
  - server
touched-by:
  - lib/vue
  - client/web/unify
  - client/web/chatbot-widget
tests:
  - lib/js/src/cast.test.ts
  - lib/js/src/guards.test.ts
  - lib/js/src/markdown.test.ts
---

# @planetcrust/human-js — shared JS/TS library

## Intention

Framework-agnostic core library for all @Human web clients: resource classes
(compose, system, automation), generated API clients, validation, formatting,
the browser eventbus, and corredor scripting support. `lib/vue` and the web
apps consume it (`workspace:*`); dependency is strictly one-way — nothing in
here may import from `lib/vue` or any app.

## Map

- `src/index.ts` — public surface: namespaced exports (`compose`, `system`, `automation`, `apiClients`, `eventbus`, `corredor`, `validator`, `shared`, `fmt`) plus `NoID`, `renderMarkdown`, `postEventStream`, `getEventStream` and the handle helpers.
- `src/cast.ts` — casting helpers (`Apply`, `HumanID`, `ISO8601Date`, `NoID`); every resource class builds on these.
- `src/handle.ts` — the one rule for a handle made from a name: `handleFrom` (accents dropped, lower snake case, a fallback in front of what is not a handle alone), `uniqueHandle` (`base`, `base_2`, … past the taken ones, without case) and `HANDLE_PATTERN`, the server's own (`server/pkg/handle`). Every handle or field name the UI suggests goes through it.
- `src/guards.ts` — structural type guards (`IsOf`, `AreObjectsOf`, …).
- `src/eventStream.ts` — `postEventStream`: a POST answered with server-sent events (agent runs), read with fetch because EventSource sends no body or Authorization header; takes base URL and credentials from a generated client's `api()`. `getEventStream` reads a GET the same way (following a run already going). `parseEvents` splits buffered text into events.
- `src/markdown.ts` — `renderMarkdown` (markdown-it), `renderChatMarkdown` (the chat set a Messaging message takes: no headings, tables, rules, pictures, indented code, raw HTML or bare-address links) and `sanitizeHtml` (HTML as written), both through one DOMPurify purifier: chat surfaces (agent chat, chatbot inbox, embeddable widget), authored markdown (policies, privacy notices), rich-text values, notifications and prompts. Beyond DOMPurify's defaults it drops `<style>`, form controls (a checkbox stays, for task lists), any link target but `_blank` (which always carries `noopener noreferrer`) and inline `position`.
- `src/api-clients/` — CODEGEN-OWNED (see below); each subsystem's axios client class.
- `src/corredor/helpers/*.gen.ts` — CODEGEN-OWNED by the same chain: the scripting helper layer over those clients, named through an append-only lock.
- Subfolders each carry their own intent doc (validator, corredor, compose, system, automation, eventbus, formatting, shared).

## api-clients regeneration rule

`src/api-clients/` is generated from the server's `rest.yaml` definitions via
`tools/codegen/human-api-client.js` (`pnpm codegen` here, driven by root
`make codegen`). Never hand-edit those files and never document them in the
intent system. Chain order matters: server codegen runs first (finalizing
`rest.yaml`), then lib codegen, so clients always derive from the final spec.
The shared client prologue lives in `tools/codegen/template.js`: an API error
rejects as a `HumanApiError` carrying the server's `message`, its validation
`details`, and its `type` (the stable name such as `staleData` that survives
production masking, the one thing a caller may branch on; the message is
translated). `src/api-clients.test.ts` holds that contract.

## When changing this

- `NoID = '0'` is a backend contract: IDs are uint64 serialized as strings; never treat IDs as numbers.
- Anything exported from `src/index.ts` is public API for both apps plus lib/vue — removing/renaming exports needs a consumer sweep.
- Endpoint changes start in server `rest.yaml` + codegen, never in `src/api-clients/`.
