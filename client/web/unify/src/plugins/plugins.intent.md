---
kind: folder
covers: recursive
owner: fe
depends-on:
  - lib/vue
touched-by:
  - client/web/unify/src/main.js
tests:
  - client/web/unify/src/plugins/setupAndAuthenticate.test.js
  - client/web/unify/src/plugins/trimOnBlur.test.js
  - client/web/unify/src/plugins/errorReporting.test.js
---

# Plugins / bootstrap sequence

## Intention

Own the entire app-setup pipeline (`setupAndAuthenticate`): auth handshake, API
plugin registration, settings, Pinia, router, i18n, theming, PrimeVue services.

## Contract

- Auth first; on `Unauthenticated` the auth flow starts and setup aborts silently — every other error propagates.
- API plugins registered here (`$SystemAPI`, `$ComposeAPI`, `$AutomationAPI`, `$DiscoveryAPI`, `$FederationAPI`) are the only API access path for the app.
- `$FederationAPI` is registered only once settings load and only when `federation.enabled` is on; with federation off nothing injects it and no federation endpoint is called. With federation off, a router guard (`leaveFederationRoutes`) sends every `federation.*` admin screen to the admin dashboard, since those screens need the client.
- i18n loads the single merged `human-webapp` bundle in the user's preferred language; missing translations fall back to `{}`, never block boot.
- PrimeVue theme preset comes from user meta + studio themes setting; CSS layer order `tailwind-base, primevue, tailwind-utilities` is load-bearing for styling.
- Corredor scripts are wired here and nowhere else (`corredor.js`): the script bus (`$ScriptBus`, the lib/js `EventBus`) and the manual-script registry (`$UIHooks`, for the apps `compose`, `admin` and `unify`) install with the other global plugins; after the router, `setupCorredor` registers every `onManual` server script from the union of the compose and the system automation lists (each list drops the other's resources) and loads the `compose`, `admin` and `unify` client bundles. The two lists are asked separately: listing the system catalogue asks for a permission an ordinary user does not have, and that refusal costs them the admin scripts alone. Any other failure warns and the app boots without scripts.
- Browser errors are reported only when the server's config.js carries `SentryDSN` (`errorReporting.js`, first step of setup and not awaited): the Sentry library is then loaded as its own chunk, and without the address nothing is loaded or sent. Errors only — no tracing, replay, page-view sessions or default PII. Errors seen while the library loads are kept (twenty at most) and sent once it is in; a library that cannot load leaves the app running. With reporting on, Vue's error handler reports a component's error and logs it as Vue would.
- A dev build publishes `window.__human` (`router`, `pinia`, `routes()`, `stores()`, `globals()`) so the running app can be inspected from a console or a UI check without editing a component to park state on `window`. Guarded by `import.meta.env.DEV`, so a production build drops it.

## When changing this

- Order is a contract (see `../src.intent.md`). Settings must be initialized before PrimeVue theming.
- New global plugins/services belong here, not in `main.js` or `App.vue`.
