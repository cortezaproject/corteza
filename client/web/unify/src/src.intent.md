---
kind: folder
covers: '.'
owner: fe
depends-on:
  - lib/vue
touched-by: []
tests: []
---

# App shell & bootstrap

## Intention

Boot the app safely (config check → auth → plugins → mount) and render the shell
chrome (topbar, per-section sidebar, global overlays) around the active section.

## Map

- `config-check.js` — hard-fails boot when `window.HumanAPI` is missing (imported first by `main.js`)
- `main.js` — createApp → `setupAndAuthenticate` → mount on `#app`; nothing renders before auth resolves
- `App.vue` — shell chrome (own `App.intent.md`)
- `router/`, `plugins/`, `utils/`, `sections/`, `reminders/` — own intent doc each
- `ui-ratchet.test.js` — the UI ratchet (lib/vue `test/ratchet.ts`, `test/uiRules.ts`) over the webapp; today's offences are in `ui-ratchet.allow.json`, which may only shrink
- `brand-name.test.js` — every tracked file names the product @Human, and every webapp message compiles in vue-i18n (`{'@'}` for a literal @); its exceptions are `dev/mcp/tools/brand-name.json`, shared with `dev_commit_create`
- `plain-keys.test.js` — no template prints a resource or trigger key as stored (it goes through `plainKeys`), and no `locale/en` message holds the `corteza` prefix

## When changing this

- Boot order is a contract: config check, then auth, then API/plugins, then settings/theme, then mount. Reordering breaks auth redirects and theming.
- Unauthenticated users must end up in the auth flow, never on a broken page.
- The mount target is `index.html`'s `#app`, never `body`: mounting clears its
  container, and `body` is shared ground — the Vite devtools overlay and a
  deployment's `code-snippets.js` injections live there and would be wiped.
