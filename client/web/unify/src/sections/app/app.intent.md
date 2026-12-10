---
kind: folder
covers: recursive
owner: fe
depends-on:
  - lib/vue/src/stores/useApplicationsStore.js
  - lib/vue/src/components/navigation/CAppList.vue
  - client/web/unify/src/utils/appReachable.js
  - client/web/unify/src/router/sectionAccess.js
  - server/system/rest/application.go
  - server/system/customapp/bridge.go
touched-by:
  - client/web/unify/src/sections/index.js
  - client/web/unify/src/public/main.js
tests:
  - client/web/unify/src/sections/app/bridge.test.js
  - client/web/unify/src/sections/app/remote.test.js
  - client/web/unify/src/sections/app/publicAccess.test.js
  - client/web/unify/src/sections/app/fullscreen.test.js
  - client/web/unify/e2e/sections/app/public.spec.ts
  - client/web/unify/e2e/sections/app/app.spec.ts
  - client/web/unify/e2e/sections/app/gotchas.spec.ts
---

# App section — custom applications

## Intention

An application of kind `custom` is one HTML document, written outside @Human —
by hand, or by an assistant over the MCP surface — and stored with the
application. This
section shows it at `/app/:applicationID` inside a sandbox that gives it no
network, no storage and no session, and hands it data through a message bridge
that runs every call as the viewer, under the viewer's permissions.

The same sandbox and bridge show a compose page's Custom block — an
application's page by `applicationID`, or the block's own `options.source` (see
`PageBlocks.intent.md`) — through one component, `components/CustomAppFrame.vue`.

The design goal is that a page previewed as a plain HTML artifact runs unchanged
in @Human, and that nothing an app author writes can reach the viewer's token.

Ruling: the boundary is for page source that does not come from a page editor's
own hands — written over MCP, by an assistant, or brought in by an import.
Whoever may update a compose page is trusted as a code author: a Content
block's body and a prefilter already run as code in the webapp, and a Custom
block's origins are theirs to set (see What a page declares). The sandbox does
not contain them.

## Contract (section values declared by index.js)

- `id: 'app'`; one route `app` at `/app/:applicationID`, `meta.section: 'app'`.
- `app: null`: no one registry application gates the section; the route guard
  asks `canAccessApplication` on the one the route names (see Access).
- `sidebar: null`; the app owns the whole content area, and the topbar's place
  too where `topbarHidden(route)` (`fullscreen.js`) finds `fullscreen` declared.

## Access

- A custom application's tile has `unify.url = app/<applicationID>`. Being
  local, `appReachable` would ask the section's own `app`; for this section it
  asks the named application's `canAccessApplication` instead, so each custom
  app is offered and admitted on its own `access` grant.
- `/app/:applicationID` for an application the user may not access, or that is
  not `kind: custom`, bounces to home with `denied` like any refused section.
- A deleted application opens for nobody: the tile goes from the menu and the
  route refuses it, so a link kept by someone stops working too.
- `enabled: false` lands on the disabled screen like every application, except
  for whoever may change the app's page (`canManageSourceOnApplication`): they
  get the app, with a banner saying it is a switched-off preview. The rule is
  `preview.js`; `App.vue` applies it.
- The app reads as its viewer, so a viewer needs the same rights to its
  declared namespace, modules and records that a page over them would need, and
  nothing beyond them: what the page declares is resolved to IDs when it is
  stored (`sourceMeta.namespaceID`, `sourceMeta.moduleIDs`) and read by ID
  afterwards. A page stored before that carries handles only, and the view
  falls back to looking them up, which does need `namespaces.search`. The same
  fallback carries an application brought in from another instance, whose
  stored IDs name nothing here: what it declared by name still does.

## Public

An application may also be opened by anyone with its link, logged in or not —
a survey, a contact form, a small portal.

- Its public settings are `enabled`, the user it runs as (`runAs`) and two
  limits per visitor address a minute (calls, and writes among them). They and
  the key are read and changed only through the application's own public
  endpoints, under `public.manage`; they never travel with the application,
  since the application list reaches every user.
- The link is `/p/<key>`. The key is random and is made when the app is first
  made public; regenerating it ends every link given out before. Switching
  public off answers every old link the same way an unknown key is answered.
- `runAs` is a user whoever sets it may impersonate — the rule a chatbot
  scenario's run-as follows, because every visitor gets exactly that user's
  rights within what the page declares. It is checked again whenever the
  settings change, the user setting them included, and whenever the page of an
  app whose link is on is saved: only `runAs` or someone who may impersonate
  them changes what every visitor runs as that user.
- A visitor's every data call runs on the server, in the bridge
  (`server/system/customapp/bridge.go`), as `runAs`, held to what the page
  declares. A visitor who is logged in runs as `runAs` too: the page behaves
  the same for everyone, and nothing in it ever touches a viewer's session.
- The page is shown by its own small document, `public.html`, not by this
  section: the webapp mounts only for a signed-in user. It uses the same two
  frames and the same documents (`host.js`), and answers the page with the
  dispatcher in `remote.js`.
- A visitor is never asked anything before a change: pressing the page's own
  button is the agreement, and the shell's footer names whose data it is
  ("Powered by @Human · what you send on this page goes to <application>").
- The settings are set in the page editors' Public access group
  (`components/CustomAppPublicAccess.vue`, in `CustomAppBuilder.vue`), for
  whoever holds `public.manage`. Beside them it shows what the run-as user —
  or the one being picked — may do with each module the stored page declares,
  checked as that user on the server, and names every right the page needs and
  that user lacks: reading where it only reads (a module it writes to may be
  a form's, write-only), creating or changing where it writes, deleting
  where it deletes, and each field it cannot fill (`publicAccess.js`).
  Everything a visitor sends is owned and created by the run-as user, so what
  contextual roles such as owner or creator let that user do with its own
  records, every visitor may do with everybody's; the checklist says so where
  the page writes. Rights on records are checked module-wide, against a record
  that stands for any in the module — a record with no ID is a wildcard rules
  do not match the way they match a real one. Checking
  a user other than the stored one needs the right to impersonate them.
- Over MCP the same settings and the same check are
  `system_application_public_set` and `system_application_public_check`, with
  project forms; both go through the service and `customapp.CheckFor`, so they
  refuse what the editor refuses. The `custom_app` skill has an assistant show
  what the check finds missing and ask before granting it.
- A deleted, disabled or non-custom application is not public whatever its
  settings say.
- Ruling: what operates a live application works on a published project
  version too — switching its link off or on again, replacing the key,
  changing the limits — because an app open to the internet needs a stop that
  does not wait for a release. Who visitors run as was approved with the
  version; naming another user, or one for the first time, is a draft's
  change. Suspending the run-as user also stops every app that runs as them.

## What a page declares

A page names what it may reach, and the bridge holds it to that — an
application in `sourceMeta`, a Custom block in its options, both set with
`components/CustomAppDeclaration.vue`:

- `namespace` — an application picks it; a Custom block reads its page's.
- `modules`, `writes`, `deletes` — handles it reads, and those of them it
  may change and delete from; any outside `modules` is refused when stored. Each is stored beside its
  ID (`moduleIDs`) so a viewer reads by ID.
- `origins` — exact `https://host[:port]`, beyond cdnjs, it may load scripts,
  stylesheets, fonts and images from; no path, no wildcard, at most 20. Ruling:
  whoever may change the page sets them — for a Custom block, anyone who may
  update the page — accepted knowing a listed origin sees every URL requested
  from it. `connect-src` stays `'none'` whatever is listed.
  Ruling: a project's page (an application with a `projectID`, a Custom block
  in a project's namespace) lists only hosts its version approves in Setup ›
  Content Delivery Networks, refused when stored otherwise; a later decline
  holds from the next store. cdnjs stays unless the version switches it off,
  read at each serve.
- `automations`, `chatbots` — handles of what it may run and open.
- `links` — whether a link in the page opens when clicked; off (stored as
  nothing) is the default, and every link then does nothing.
- `askLinks` — with links on, whether the viewer is warned before a link opens
  another site: `always` (stored as nothing, the default) or `never`.
- `fullscreen` — an application's page opens without the topbar; off by default.
- A Custom block's `params` — the author's settings, read as
  `human.context().params`, so one page serves several blocks.

## Sandbox

The page is loaded with `applicationSourceRead` (Bearer auth; an iframe `src`
could not carry it) and shown as:

    outer <iframe srcdoc> — same origin, carries
      <meta http-equiv="Content-Security-Policy" content="frame-src 'none'">
      and the host script below
        inner <iframe sandbox="allow-scripts allow-forms" srcdoc> — the app, prefixed with
          <meta CSP: default-src 'none';
           script-src 'unsafe-inline' cdnjs <origins>;
           style-src 'unsafe-inline' <origins>; font-src data: <origins>;
           img-src data: <origins>; connect-src 'none'; form-action 'none'>
          and the in-page bridge script

`<origins>` are the page's declared origins (`cspInner` in `host.js`), and a
value that is not a bare https origin is dropped before it is written into the
attribute. A version with cdnjs off leaves it out of `script-src` (`cspInner`
`cdnjs: false`), by `noCdnjs` on served `sourceMeta`, the public payload and
the namespace.

Why two frames: the inner frame's opaque origin keeps it off the viewer's
storage and session; the outer frame's `frame-src 'none'` is what stops the
inner document navigating itself elsewhere (a CSP on the inner document cannot
block its own navigation). The outer frame's host script owns the port and the
API calls, and posts results to the shell only through `postMessage` with the
shell's own origin.

The inner frame is `sandbox="allow-scripts allow-forms"`. `allow-forms` is not
a way out: the inner CSP sets `form-action 'none'` and the script below cancels
every submit in the capture phase, so a form can reach nowhere. What it buys is
the submit event itself — without it the browser blocks submission before any
listener runs, and a page that saves the ordinary way, through a form's own
`submit` handler, renders perfectly and writes nothing.

The inner document starts with `<base href="about:srcdoc">` and a host script
that cancels every link and form navigation except a `#fragment`, before the
bridge and before any app script. Without the base a srcdoc document resolves
links against the shell's URL, so `#section` would load the shell again inside
the frame; without the script a stray link would end the app. The page's own
click handlers still run — only the navigation is cancelled.

Once the click is over, and unless the page's own handler cancelled it, the
script hands the link's address to the outer frame, which passes it to the
shell as `{type: 'human:link'}`. The shell drops it unless the page declares
`links`, and otherwise opens it as `open` does (`host.intent.md`). A
`javascript:` link is only the page's handler and goes nowhere. Ruling: a link
is a way out of the sandbox that the viewer takes — whatever its address
carries goes with it — so it is opt-in per page (`links`, off by default), and
the shell opens only full `https`, `http`, `mailto` and `tel` addresses,
another site in a new tab with no opener, after a @Human warning that shows the
address unless the page declares `askLinks: never`; the frame itself still
never navigates and `connect-src` stays `'none'`. The deploy guard refuses a
link that leaves the page, and `human.open`, in a page that does not allow
links, and a relative link in any page.

The host destroys the inner frame if it fires `load` a second time: that is
now only a page navigating itself by script.

The script after the reporter takes `RTCPeerConnection` and its prefixed names
off the window. A peer connection reaches the network through STUN and TURN,
which no policy directive covers (`connect-src` does not, and browsers ignore
`webrtc 'block'`); a child frame cannot hand one back, since inside the sandbox
every frame is an opaque origin of its own.

## Bridge

The app talks to @Human only through the bridge: one `MessagePort` to the
shell, whose data calls go on to one server bridge as the viewer or as a public
app's run-as user. The transport, the contract version, every operation and
the rule each is held to are `host.intent.md`; an operation is added there
first.

## Map

- `index.js` — section contract, route, per-app guard.
- `views/AppView.vue` — loads an application's source + meta and shows it in
  the frame; the disabled / refused / empty / error states.
- `components/CustomAppFrame.vue` — the two frames and the host end of the
  bridge for one page: resolves what it declares, builds the documents, answers
  calls, asks consent as the declaration says, mounts chatbots. Used by the
  app view and the Custom block.
- `components/CustomAppDeclaration.vue` — the declaration fields, shared by
  the application editor and the block configurator; holds IDs in its pickers
  and gives names back, and when the viewer is asked, `once` stored as nothing.
- `host.js` — the host script serialised into the outer frame (port
  handshake), the shell's own operations, value reshaping and the declaration
  checks a shell makes before asking anybody. Pure functions, unit-tested.
- `bridge.js` — the in-page bridge prefixed to the app source. The same text
  the MCP skill hands an app's author, so a page written to the skill needs
  nothing added; it is idempotent (`window.human = window.human || …`, sample
  data read lazily from `window.SAMPLE`) because the page usually carries its
  own copy too.
- `bridge.test.js` — the documents, the shell's operations, reshaping, error
  texts.
- `components/CustomAppPublicAccess.vue` — the Public access group of the page
  editors; `publicAccess.js` turns the server's check into the checklist and
  its gaps; `publicAccess.test.js`.
- `remote.js` — every shell's end of the data calls: asks the viewer where
  there is one, sends the call to the server bridge, shapes the answer with
  `host.js`; `remote.test.js`.
- `preview.js` — who sees a switched-off custom app; `preview.test.js`.
- `hints.js` — what the two page editors suggest inside JavaScript (a
  `<script>` or an `on…` attribute) and show on hover: every bridge call with
  its arguments and result, `human.context()`'s keys, the declared modules,
  automations and chatbots inside those strings, and a block's parameter
  names; plus the examples the Insert menu writes, with a declared module in
  them. Notes are `app.bridge.*` in the locale; `hints.test.js` holds the
  catalog to the members `bridge.js` defines.
- `components/CustomAppSnippets.vue` — that Insert menu, shared by the
  application editor and the block configurator.
- `components/CustomAppPreview.vue` — the application editor's Preview (a page
  block's inline page shows in the builder's preview card instead): the page as the
  editor holds it, saved or not, in a near-full-screen dialog over a fresh
  frame, against live data, which the dialog says. The declaration goes in by
  name and the frame resolves it.

## When changing this

- The two-frame shape and the CSP strings are the security boundary. Loosening
  `connect-src`, adding `allow-same-origin`, or dropping the outer frame's
  `frame-src 'none'` each reopen a way for app code to reach the viewer's
  session or ship data out, and so does leaving a peer connection on the
  inner window; do it only with a ruling in this doc. Declared
  origins and links the shell opens are the two such rulings so far (see What
  a page declares, and Sandbox).
- What must reach @Human over the network for the page (a chatbot, a file) is
  done by the shell, never by opening the sandbox to it.

## Gotchas — where each kind is fixed

A custom app that breaks in @Human is sorted by what broke, and each kind has
one home. A gotcha with no test in that home is not written down anywhere else.

| Kind                                                                                     | Fixed in                                                                                                                 | Pinned by                                                                                                                                                                   |
| ---------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| API shape — what the store returns (a false Bool as nothing, `"12.5"`)                   | the bridge (shape in `host.js`, rules in `customapp/bridge.go`); a change to an existing shape is a new contract version | a probe in `e2e/sections/app/gotchas.spec.ts`                                                                                                                               |
| Sandbox — what the frame blocks (network, storage, dialogs, new windows, relative links) | the deploy guard (`checkApplicationSource`), refusing with what to write instead                                         | a case in `application_handler_test.go`                                                                                                                                     |
| Data — what a namespace holds (empty modules, invented Select values)                    | a rule in the `custom_app` skill, read before the page is written                                                        | the skill shape test (`server/system/agentic/skills`) and `server/tests/mcp/skills_test.go`, plus a hand review of the skill against the tools it names — never a model run |

The skill carries only what neither the bridge nor the guard can absorb; when
one of them takes a gotcha over, its line leaves the skill.
