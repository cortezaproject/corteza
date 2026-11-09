---
kind: file
covers: host.js
owner: fe
depends-on:
  - client/web/unify/src/sections/app/bridge.js
  - client/web/unify/src/sections/app/components/CustomAppFrame.vue
  - server/system/customapp/bridge.go
touched-by:
  - client/web/unify/src/sections/compose/components/PageBlocks/Blocks/CustomBlock.vue
  - client/web/unify/src/public/main.js
tests:
  - client/web/unify/src/sections/app/bridge.test.js
  - client/web/unify/src/sections/app/remote.test.js
  - client/web/unify/e2e/sections/app/public.spec.ts
  - client/web/unify/e2e/sections/app/gotchas.spec.ts
  - client/web/unify/e2e/sections/compose/custom-block.spec.ts
---

# Custom app bridge — the host end

## Intention

Every call a custom page makes reaches @Human here and is answered or refused,
whatever the page asks. Its data calls — the records, modules, files,
automations and users of the table below — are answered by one server bridge,
`server/system/customapp/bridge.go`, for every shell that shows a page: as the
signed-in viewer (`POST /api/system/application/bridge`, with the declaration
the shell resolved) or, for a page opened by its public link, as that app's
run-as user. The server is the gate, so a caller that skips the page meets
the same rules; the shell shapes what comes back (`remote.js` with the
functions in `host.js`) and does what only it can: ask the viewer, show
@Human's own dialogs, open records, mount chatbots. The sandbox around it, and
what a page declares, are `app.intent.md`.

## Transport

Transport: the app posts `{type: 'human:hello', v: <n>}` to its parent; the
host answers with `{type: 'human:port'}` carrying one `MessagePort`. Every call
after that goes over the port as `{id, op, args}` and is answered with
`{id, result}` or `{id, error}`; `error` is a string naming what was refused.

Contract version: `n` is the contract the page was written against. The shell
prefixes its own copy of the bridge, so the handshake that arrives always
carries the shell's number; the version is therefore read from the source (the
`human:hello` its own copy sends). A handshake with no number is 1; a page with
no copy of its own gets the current contract, 2. A page keeps the contract it
was written for — changing what an existing version returns breaks deployed
apps, so a change to a value's shape is a new version, never an edit to an old
one.
An operation added to the table is not a new version: a page that never calls
it is unchanged, and one written to the skill's copy of the bridge carries the
call with it.

## Operations

| op               | args                                                   | result                                                               |
| ---------------- | ------------------------------------------------------ | -------------------------------------------------------------------- |
| `records.list`   | `{module, filter?, sort?, limit?, pageCursor?}`        | `{records, refs, nextPageCursor}`                                    |
| `records.read`   | `{module, recordID}`                                   | `{record, refs}`                                                     |
| `records.report` | `{module, dimension, metrics?, filter?}`               | `{rows, refs}`, or the rows alone in contract 1                      |
| `modules`        | —                                                      | the declared modules, with their fields today                        |
| `user`           | —                                                      | `{userID, name, email}`                                              |
| `theme`          | —                                                      | `{dark: bool, colors: {primary, body-bg, ...}}`                      |
| `records.create` | `{module, values}`                                     | `{record}`                                                           |
| `records.update` | `{module, recordID, values}`                           | `{record}`                                                           |
| `download`       | `{name, text}`                                         | `true` — the shell saves the file                                    |
| `resize`         | `{height}`                                             | `true` — the shell sets the frame height                             |
| `context`        | —                                                      | `{namespaceID, namespace, pageID, moduleID, recordID, params, hash}` |
| `navigate`       | `{page}` or `{page, recordID}` or `{module, recordID}` | `true` — the shell opens it                                          |
| `files.list`     | `{module, recordID, field}`                            | `[{attachmentID, name, mimetype, size}]`                             |
| `files.read`     | `{module, recordID, field, attachmentID?}`             | `{attachmentID, name, mimetype, size, dataURL}`                      |
| `automation.run` | `{automation, input?}`                                 | `{ok: true, output?}`                                                |
| `chatbot.open`   | `{chatbot}`                                            | `true` — the shell shows the chatbot                                 |
| `chatbot.close`  | `{chatbot}`                                            | `true`                                                               |
| `refresh`        | —                                                      | `true` — the rest of the page catches up                             |
| `records.delete` | `{module, recordID}`                                   | `true`                                                               |
| `records.open`   | `{module, recordID, edit?}`                            | `true` — @Human shows the record                                     |
| `files.upload`   | `{module, recordID, field, name, dataURL}`             | the stored file, as `files.list` describes it                        |
| `users.search`   | `{query, limit?}`                                      | `[{userID, name, email}]`                                            |
| `toast`          | `{message, severity?, title?}`                         | `true` — @Human shows it                                             |
| `confirm`        | `{message, title?, accept?, reject?}`                  | `true` or `false`                                                    |
| `prompt`         | `{message, title?, value?}`                            | the text, or `null` when dismissed                                   |
| `title`          | `{text}`                                               | `true` — the block or top bar shows it                               |
| `open`           | `{url}`                                                | `true` once opened, `false` when the viewer stays                    |

Rules the bridge enforces, whatever the app asks — on the server for data
calls, in the shell for its own:

- `module` must be one of `sourceMeta.modules`, in `sourceMeta.namespace`;
  anything else is refused with `module "<x>" is not declared for this app`.
- `limit` is capped at 500 here, but the store answers with at most 200 records
  a call and sets `nextPageCursor` when there are more, so the cap is not the
  page size and a page showing everything has to follow the cursor.
- A record arrives as `{recordID, values: {Field: value | [values]}, ownedBy,
createdAt, updatedAt}` — `values` is a plain object keyed by field name,
  multi-value fields as arrays, an empty value absent.
  - Contract 1: every value is the string the store holds.
  - Contract 2: a Bool is `true`/`false` and always present (the store keeps
    false as nothing, which an app cannot tell from unset); a Number is a
    number. Everything else is as in 1.
- `refs` maps user and record IDs to labels, in every contract (it only gains
  keys). A record's label follows the MCP tools and the webapp's viewers: the
  reference's `labelField`, else the target module's first field, one further
  level when that field is itself a reference; at most 500 per call, one list
  call per target module, as the viewer.
- A reference's target module need not be declared to be labelled. The
  reference is part of a declared record and @Human's own viewers show its label
  there; the app gets that label and nothing else from the target.
- A change (`records.create`, `records.update`) needs three things, and the
  order is the permission story: the module is in `sourceMeta.writes` (a subset
  of `modules`, declared when the page was deployed); the viewer agreed, as
  `askWrites` says, through a @Human dialog the app cannot draw or answer; and
  the viewer's own permissions allow it, since every call runs as them. A value names a field the module has, and is written the way the
  webapp's own editors write it (`true` as `'1'`, `false` as empty).
- `records.update` changes exactly the one record it names and only the fields
  it lists; it refuses to run without a `recordID`, because the endpoint under
  it changes every record a filter matches.
- A `recordID` is digits, or the call is refused with
  `"<x>" is not a record ID`: it is written into the request path, where `../`
  would reach another module, the namespace, or any endpoint the viewer may
  call.
- A report groups by one field, and the app names it `dimension` — what the
  API and its tools call it. The plural is taken as well, because a bridge that
  took only the plural dropped what an author wrote and left the server
  answering `field dimensions is empty`; naming neither is refused here.
- A report grouped by a Record or User field is keyed by bare IDs; from
  contract 2 its `refs` name them, by the same rule a listing follows.
- `modules` answers with what the app declared, as the modules stand now:
  each field's label, kind and Select options. A page that bakes those in goes
  stale the day somebody renames an option. An option carries its wording under
  both `text` and `label`: `text` is what the module calls it and what an author
  reading the module through the API is shown, so a bridge that renamed it left
  pages printing nothing where the option should be.
- An app that throws tells the shell, which says so over the page. Silence is
  the worst answer: a page that stops after its headings reads as a working app
  holding no data, and neither the guard nor the API can see the difference.
  The reporter is the first script in the document, ahead of the bridge, or it
  misses the errors that stop a page before anything else runs.
- `theme` answers with the instance's own palette under the names the API and
  its tools use — `primary`, `secondary`, `success`, `warning`, `danger`,
  `black`, `white`, `light`, `extra-light`, `body-bg`, `sidebar-bg`,
  `topbar-bg` — with `content-bg`, `text`, `text-muted` and `border` read off
  the running document besides. A page is told to read that palette through the
  API before it is written, so sending back a different set of names left every
  page keeping the hex values its author copied in.
- `download` hands the viewer a file the sandbox could not save itself: at most
  5 MB of text, under a name reduced to one file name.
- `context` is a plain copy of where the page is shown (a reactive object
  cannot be posted, and a block's options are a reactive draft in the
  builder): a Custom block's namespace, page, record page module and record,
  and `params`; the app view hands `hash`, the `#fragment` of its address.
- `navigate` opens a page of the namespace the app reads, by handle or ID, or a
  module's record page with a record — @Human routes only; the page asks its
  own permissions.
- `files.*` reach a file only through a File field of a record of a declared
  module, read as the viewer; `files.read` hands it as a `data:` URL the shell
  fetched by the attachment's signed address, at most 5 MB.
- `automation.run` follows the writes' story: declared; agreed as
  `askAutomations` says, in a @Human dialog of its own; run as the viewer through the endpoints a
  page's automation button uses. Input is flat strings, numbers and booleans;
  on a record page the record goes along — the shell sends which record
  beside the call, outside what the page can set, and the server reads it as
  the caller; a public page is shown on none. The answer carries `output`
  when the automation returned something: for a TAQ, what the End its run
  reached returns; for a workflow, only the results its declared outputs
  (`meta.output`) name. Whatever else either set stays on the server.
- `chatbot.open` mounts the declared chatbot's own widget in the shell
  (`mountChatbot`), under its settings: enabled, this site's origin allowed,
  and readable by the viewer. It goes when the page does.
- `records.delete` follows the writes' story with a list and a consent of its
  own: the module is in `deletes` (within `modules`); the viewer agreed, as
  `askDeletes` says, in a @Human dialog apart from the one for changes; and the
  viewer's permissions allow it. It soft-deletes the one record named.
- When the viewer is asked is declared per kind of call — `askWrites`,
  `askDeletes`, `askAutomations` — on the application's `sourceMeta` or the
  Custom block's options: `once` (or nothing) asks on the first call and keeps
  the answer, a refusal included, until the page is built again; `always` asks
  before every call; `never` asks nothing and leaves the declaration and the
  viewer's permissions as the whole gate. The server takes nothing else. Dialogs
  are shown one at a time, in the order asked; dismissing one refuses.
- `files.upload` is a change: a module in `writes`, a File field, the change
  consent, as the viewer. The shell stores the file (at most 10 MB, decoded
  from a `data:` URL) and the field then names it — beside what a multi-value
  field held, instead of what a single one did.
- `records.open` shows a record of a declared module in @Human's own record
  view: in the namespace's record modal, over the page, when the app is on a
  page of that namespace; on its own record page otherwise.
- `users.search` looks users up as the viewer, two characters at least, at
  most 50.
- `open` is refused unless the page declares `links`. It takes a full `https`,
  `http`, `mailto` or `tel` address, at most 2048 characters, and refuses
  anything else — a relative address included.
  The shell opens a page of this @Human the way `navigate` does, without a
  warning; another site in a new tab with no opener and no referrer, after the
  viewer agreed in a @Human dialog that shows the address, unless `askLinks` is
  `never`; a mail or phone address in the viewer's own app, without a warning.
  A link the viewer clicks reaches the shell the same way (`app.intent.md`,
  Sandbox), with nobody waiting on the answer: in a page that does not allow
  links it is dropped without a word, and any other refusal is said over the
  page.
- `toast`, `confirm`, `prompt` and `title` put plain text, at most 500
  characters, in @Human's own chrome. A confirm or prompt is one at a time and
  drawn by @Human, since the sandbox suppresses the browser's.
- A succeeded change (`records.create`, `records.update`, `records.delete`,
  `files.upload`, `automation.run`) or `refresh` tells the host; a Custom
  block then sends `refetch-records`.
- No owner change.

## The two shells

The page sees the same contract wherever it runs; what differs is who it runs
as and what is around it.

- Signed in, every call runs as the viewer. Before a change the shell asks as
  `askWrites`, `askDeletes` and `askAutomations` say — after refusing an
  undeclared change itself, so nobody is asked about one — and only then sends
  it. The declaration travels with each call, as the shell resolved it: an
  application's stored one, a Custom block's options, or what an editor's
  Preview holds unsaved. The page cannot reach the shell to change it, and a
  viewer who sends their own gains nothing beyond their own permissions.
- Opened by its public link (`app.intent.md`, Public), the page has no viewer:
  calls run as the run-as user, and a change is declaration and then that
  user's permissions, with nobody to ask. `records.open` and `navigate` are
  refused by name (there is no @Human around it), `user` answers `null`,
  `context` answers `{public: true, hash}`, `hash` being the link's `#fragment`
  as the visitor opened it (empty without one); `download`, `resize`, `title`, `toast`,
  `confirm`, `prompt`, `theme` and `open` are the public shell's own — `open`
  asks in its own dialog, and opens a page of this @Human in a new tab, as there
  is none around the page. Each visitor
  address gets a number of calls a minute, and of writes among them, from the
  app's public settings; over it the call is refused with `too many requests`
  and HTTP 429.
- `refs` are made on the server, as whoever the call runs as, by the rule
  above — a reference's target module is read for labels whether it is
  declared or not.

## Events

@Human also tells the app things: the shell posts `{type: 'human:event'}` to the
outer frame, which passes `{event, payload}` down the port, and the page
listens with `human.on(event, fn)` (it returns the call that stops listening).
One event so far, `refresh`: something else on the page changed data — another
block, an automation button. A Custom block forwards every `refetch-records`
except the one its own change sent.

## When changing this

- New operations are added to the table above first. Every write operation
  needs its own permission story before it exists; the one above is
  declaration, then the viewer's agreement, then the viewer's permissions, and
  a new one is measured against all three.
- The reshape of `values` is the app-facing contract; the MCP tool's
  `[{name, value}]` shape is not what apps see.
- An operation the page can call is in `bridge.js` and in the `custom_app`
  skill's copy of it, so a page written to the skill can call it in a preview.
