---
kind: folder
covers: recursive
owner: fe
depends-on:
  - client/web/unify/src/sections/index.js
touched-by:
  - client/web/unify/src/plugins/index.js
tests:
  - client/web/unify/src/router/chunkReload.test.js
---

# Router

## Intention

One `vue-router` instance for the whole app, assembled purely from section route
declarations — the router itself owns no feature routes.

## Contract

- Routes come only from `sections/index.js` (`routes` export); sections prefix their own paths and namespace their route names.
- Unknown paths redirect to `/` (home section) — never a 404 page.
- One `beforeEach` gate (`sectionAccess.js`) decides entry: the user must hold `access` on the section's registry application. A `perApp` section names none, and the gate reads the application in `to.params.applicationID` instead, admitting it only if it is `kind: custom` and the user may access it. Either refusal redirects to home with `?denied=<section>`.
- History mode with `BASE_URL`; deep links must survive the async boot in `main.js`.
- A screen file the server no longer has (a tab older than the last deploy) reloads the page once at the screen being opened (`chunkReload.js`): a failed navigation through `router.onError`, any other lazy import through `vite:preloadError`. A second failure within 10 s does not reload again.

## When changing this

- Adding feature routes here (instead of in a section) violates the section contract.
- Route-name collisions across sections surface here first — names are namespaced by convention only, nothing enforces them.
