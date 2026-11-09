---
kind: folder
covers: recursive
owner: fe
depends-on:
  - client/web/unify/src/sections/app/host.js
  - client/web/unify/src/sections/app/remote.js
  - client/web/unify/src/sections/app/bridge.js
  - server/system/rest/publicapp/publicapp.go
touched-by:
  - client/web/unify/public.html
  - client/web/unify/vite.config.js
  - server/pkg/webapp/serve.go
tests:
  - client/web/unify/src/public/shell.test.js
  - client/web/unify/e2e/sections/app/public.spec.ts
---

# Public shell — a custom app opened by its public link

## Intention

The page a visitor reaches at `/p/<key>`: a custom application shown to anyone
with its link, with no sign-in. What a public app is and may do is
`sections/app/app.intent.md` (Public) and `host.intent.md` (Public apps); this
folder is only the document that shows it.

## Contract

- It is a second entry of the webapp (`public.html`), not a route of the SPA,
  which mounts only for a signed-in user. It loads none of the webapp's
  plugins, stores and no session; from `lib/vue` it takes the theme functions
  by file path.
- It shows the page in the same two frames as the app view, built by
  `host.js`, and answers the page with `remote.js`. Nothing here decides what a
  call may reach: the server bridge does.
- `GET /api/public/v1/apps/<key>/source` gives the page, its name, the parts of
  the declaration the shell acts on and the instance's saved palettes; an
  unknown, replaced or closed key, and any other refusal of the page itself,
  shows one notice: the page is not available.
- Its own words are the webapp's locale bundle (`app.public.*`), read from the
  public locale endpoint in the visitor's language, English otherwise.
- The palette is the instance's saved one in the visitor's preferred colour
  scheme, applied to the shell's own chrome and handed to the page as the
  `theme` it would get in @Human.
- Confirm, prompt and toast are drawn by the shell, one question at a time; a
  download is saved by the shell, and a link the page opens is opened by it
  when the page declares `links` (warning first as it declares `askLinks`, in
  the same dialog). A
  chatbot cannot be opened yet.
- The footer names the application the visitor's data goes to.
- `context` hands the page the link's `#fragment` as `hash`, read once as the
  visitor opened it. The browser never sends a fragment to the server, so a
  per-visitor code there reaches the page and no log; the shell sends it
  nowhere either.

## Map

- `main.js` — loads the page, builds the frames, answers the page's calls.
- `shell.js` — the parts with no browser in them: the key in the path, the
  locale lookup, how a refused call is worded; `shell.test.js`.
- `public.css` — the shell's own chrome.
