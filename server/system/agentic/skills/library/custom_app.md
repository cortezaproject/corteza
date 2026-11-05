---
name: custom_app
description: A custom app is one sandboxed HTML document, an application or a Custom block on a compose page — how to write one that runs in a preview and inside Human, how to deploy it, and why the data model comes before the page.
announce: Asked to build a page, dashboard, report view or small app for someone — even just a preview or an HTML artifact that uses Human data — the skill custom_app decides what that page may contain, what to do when the data it needs does not exist yet, and a page written without it cannot be deployed into Human.
triggers:
  - system_application_create
  - system_application_update
  - system_application_source_set
  - system_application_source_get
  - system_application_public_set
  - system_application_public_check
  - compose_module_create
  - compose_namespace_create
  - compose_page_create
  - compose_page_update
---

# Custom apps

A custom app is one HTML file shown inside a sandboxed frame. The frame has no
network, no storage and no login. Everything it knows about Human arrives
through the `human` bridge. The same file must also run in your own preview,
where there is no bridge — so every app carries sample data and says which mode
it is in.

It reaches people one of two ways, and the file is the same either way:

- as an **application** of its own, opened from the app selector at
  `/app/<applicationID>` (see Deploying);
- as a **Custom block** on a compose page, where it sits among the page's
  other blocks or, alone on a page, fills it (see On a compose page).

## Whether it wants a custom app at all

Human already shows records without one. A compose page lists them, filters and
sorts them, opens one to read or edit, and does it under the same permissions
with nothing to maintain — so a request that amounts to "somewhere to see and
enter these" is a compose page, and building a custom app for it is work
nobody needed.

A custom app earns its place when the answer is a picture of the data rather
than the data: a layout compose blocks do not have, figures worked out across
records, a comparison side by side, something drawn, or a way of moving through
it that a list cannot express. Asked for a dashboard, a report view, an
overview, or anything described by what it should look like, that is this.

Unsure, say which you think it is and why, in one line, and build that.

## Before writing

The tools below are named for a standalone namespace. For a project's app —
and a new build is a project — use each one's project form with `projectID`:
`system_project_status` to find the draft, then `system_project_module_lookup`,
`system_project_module_create`, `system_project_record_lookup` and
`system_project_record_create`. A `compose_*` tool aimed at a project's
namespace builds outside it.

0. Find out whether the data is there at all: `compose_namespace_lookup`, then
   `compose_module_lookup` for the namespace the app is about. A page is
   written against a module that exists, so if the namespace or the modules
   are missing, they come first — writing the page first means inventing field
   names, and every one of them is wrong the moment the real module appears.

   Say what the model is either way, in one short message: the modules, and
   each module's fields with the kind each one holds. Whether to build it or
   to wait turns on what it would cost to be wrong.
   - A new project — a standalone namespace only when they asked for one — or
     several modules pointing at each other, waits for the person to agree. A
     namespace is where their data lives from then on, and a module handle
     cannot be renamed later without breaking every app that declared it — a
     guess at that scale is expensive to undo.
   - One more module in a namespace they already have, for the thing they just
     asked for, is built. Say what was made and what each field holds; a
     single module nobody wanted is deleted in a moment, and the round trip
     costs more than it saves.

   Then:
   - Name fields the way the business says them, not the way a table would:
     `last_contacted`, not `dt2`.
   - Use the kind that fits, because the bridge and the page both read it: a
     `Select` with its real options rather than free text, a `Record` field to
     point at another module rather than a copied name, `Bool` for a flag,
     `DateTime` for a date, `Number` with the precision the figure needs.
   - Put a handful of real records in (`compose_record_create`) before writing
     the page. Sample data is built from records you have read, and a module
     holding nothing leaves you inventing what it looks like — which is the
     same mistake as inventing the fields, one step later.

1. Read the modules the app uses (`compose_module_lookup`) and ten or so real
   records (`compose_record_lookup`). Use the real field names. Real data is
   messy — empty values, duplicates, missing labels — and the app must render it
   without blank rows or "undefined".
2. Sample values must come from the module's real Select options, not from
   invented ones. A status the module cannot hold makes the preview a
   demonstration of something that will never appear.
3. Read the colours (`system_theme_lookup`) and use them as CSS custom
   properties. At run time `human.theme()` sends the live ones under the same
   names — `primary`, `secondary`, `success`, `warning`, `danger`, `black`,
   `white`, `light`, `extra-light`, `body-bg`, `sidebar-bg`, `topbar-bg`, and
   `content-bg`, `text`, `text-muted`, `border` besides — so the palette you
   read is the palette you get back. Yours are the fallback.
4. Decide light and dark. Human has both, and the person picks. To follow it,
   colour the page only with the pairs Human sets on the root before your
   page draws, and again when the person switches: `--human-bg` with
   `--human-text` and `--human-text-muted` for the page, `--human-surface`
   with `--human-text` for cards, `--human-border`, `--human-primary` with
   `--human-on-primary` for filled buttons, and `--human-success`,
   `--human-warning`, `--human-danger`. `<html data-human-theme="dark|light">`
   says which mode it is, for anything else you style per mode. Give each a
   fallback (`var(--human-text, #18181b)`) for the preview. To keep your own
   colours instead, set every background and its text together yourself.
   Never put a live colour on a fixed one — `--human-text` or the `text`
   colour on a fixed `light`, `white` or hex background is unreadable as soon
   as the person switches mode.

## The file

- One plain HTML document. No React, no JSX, no `import`, no `export`, no build
  step. Scripts run inline.
- Libraries from `https://cdnjs.cloudflare.com`, pinned to an exact version.
  Scripts, stylesheets, fonts and images from anywhere else load only from an
  origin the page declares in `origins` — exact `https://host`, no path, no
  wildcard (a Google Fonts stylesheet needs `https://fonts.googleapis.com` and
  `https://fonts.gstatic.com`). Anything else: inline it or use `data:` URIs.
  Every listed origin can see what the page asks it for, so list only the CDN
  you load from.
- In a project, every origin the page lists or loads from has to be a host of
  one of the version's approved content delivery networks
  (`system_project_cdn_lookup`), and cdnjs works only while the version has it
  on. Anything else is refused when the page is stored: ask the human to add
  and approve the CDN in Setup › Content Delivery Networks first.
- No `fetch`, `XMLHttpRequest` or `WebSocket`. The sandbox is served with
  `connect-src 'none'`, so they fail with nothing to render. Data comes from
  `human.*` only.
- No `localStorage`, `sessionStorage`, cookies or IndexedDB — not even inside a
  `try` — the frame's origin is opaque and they throw. Keep state in variables.
- No `alert`, `confirm`, `prompt` (the sandbox suppresses them; `confirm` always
  answers false), no `window.open`, no `<a download>`.
  Use `human.toast`, `human.confirm` and `human.prompt` (Human draws them),
  in-page detail panes, `human.open(url)` for an address a script opens, and
  `human.download(name, text)` for an export — up to 5 MB of text, which Human
  saves for the person.
- Links do nothing unless the app allows them (`links: true`); without it a
  page with a link to another site, a mail address or a phone number, or a
  `human.open` call, is refused. Link only to `#anchors` then, and show an
  address or number as text. With `links: true` a link is a full address —
  `https://`, `http://`, `mailto:` or `tel:` — never a relative file, which
  does not exist in Human: another site opens in a new tab, after the person
  agreed unless `ask_links` is `never`; mail and phone links open the person's
  own app. Open a Human page or record with `human.navigate`.

`system_application_source_set` (and saving a page with a Custom block) refuses a document that breaks any rule above
and says which; writing to them from the start saves the round trip.

Asked for something in that list, build the page anyway with the nearest thing
that works inside Human and say in one line what you did instead — an address
shown as text rather than a mail link, a filter that resets when the page is
closed. Do not stop to ask; a page that does most of it is worth more than a
question.

- Keep it under 60 KB. Deploying sends the whole file as one tool argument, and
  the server refuses a page above the application's `unify.sourceMaxSize` (in
  KB; 4 MB when unset).

## The bridge

Human prefixes this same block to every app it renders, and the snippet is
written to be idempotent, so include it and the second copy is a no-op:

    window.human = window.human || (() => {
      let port = null, seq = 0; const waiting = new Map(), listeners = {}
      const ready = new Promise(resolve => {
        const t = setTimeout(() => resolve(false), 600)
        addEventListener('message', e => {
          if (e.source !== parent || e.data?.type !== 'human:port' || !e.ports[0]) return
          clearTimeout(t); port = e.ports[0]
          port.onmessage = m => { if (m.data.event) { (listeners[m.data.event] || []).forEach(f => f(m.data.payload)); return }
            const w = waiting.get(m.data.id); if (!w) return
            waiting.delete(m.data.id); m.data.error ? w.reject(new Error(m.data.error)) : w.resolve(m.data.result) }
          resolve(true)
        })
        try { parent.postMessage({ type: 'human:hello', v: 2 }, '*') } catch { resolve(false) }
      })
      const call = (op, args) => ready.then(live => {
        if (!live) {
          const sample = window.SAMPLE || {}
          return sample[op] ? sample[op](args) : Promise.reject(new Error('no sample data for ' + op))
        }
        return new Promise((resolve, reject) => { const id = ++seq
          waiting.set(id, { resolve, reject }); port.postMessage({ id, op, args }) })
      })
      return { ready, call,
        on: (event, fn) => { (listeners[event] ||= []).push(fn)
          return () => { listeners[event] = listeners[event].filter(f => f !== fn) } },
        records: { list: a => call('records.list', a), read: a => call('records.read', a),
                   report: a => call('records.report', a),
                   create: a => call('records.create', a), update: a => call('records.update', a),
                   delete: a => call('records.delete', a), open: a => call('records.open', a) },
        files: { list: a => call('files.list', a), read: a => call('files.read', a),
                 upload: a => call('files.upload', a) },
        users: { search: a => call('users.search', a) },
        toast: a => call('toast', a), confirm: a => call('confirm', a), prompt: a => call('prompt', a),
        setTitle: text => call('title', { text }),
        automation: { run: a => call('automation.run', a) },
        chatbot: { open: a => call('chatbot.open', a), close: a => call('chatbot.close', a) },
        modules: () => call('modules'), user: () => call('user'), theme: () => call('theme'),
        context: () => call('context'), navigate: a => call('navigate', a),
        open: url => call('open', { url }),
        refresh: () => call('refresh'), download: (name, text) => call('download', { name, text }),
        resize: height => call('resize', { height }) }
    })()

Inside Human the shell's own copy is the one that runs; this one is what your
preview has, so every call the page makes has to be in it.

It must stay a global property and never a `const` or `let` declaration: two
top-level `const human` blocks in one document is a syntax error and the page
never runs.

Define the fallback as `window.SAMPLE = { ... }` — an assignment, not
`const SAMPLE`, because `call` reads it off `window` at call time. It is an
object keyed by operation name, each entry a function returning what the live
call would, built from the real records you read. Five to fifteen rows; keep one
or two of the messy ones. End it with a semicolon: the line after it usually
opens with `(`, and JavaScript then reads the whole thing as calling the object,
so the page throws before it draws anything. Never begin a line with `(` or `[`.

Operations:

| call                   | args                                                 | result                                       |
| ---------------------- | ---------------------------------------------------- | -------------------------------------------- |
| `human.records.list`   | `{module, filter?, sort?, limit?, pageCursor?}`      | `{records, refs, nextPageCursor}`            |
| `human.records.read`   | `{module, recordID}`                                 | `{record, refs}`                             |
| `human.records.report` | `{module, dimension, metrics?, filter?}`             | `{rows, refs}`                               |
| `human.modules`        | —                                                    | the declared modules and their fields today  |
| `human.user`           | —                                                    | `{userID, name, email}`                      |
| `human.theme`          | —                                                    | `{dark, colors, vars}`                       |
| `human.records.create` | `{module, values}`                                   | `{record}`                                   |
| `human.records.update` | `{module, recordID, values}`                         | `{record}`                                   |
| `human.download`       | `(name, text)`                                       | `true` — Human saves the file for the person |
| `human.resize`         | `height`                                             | `true` — the shell resizes the frame         |
| `human.context`        | —                                                    | where the page is shown — see below          |
| `human.navigate`       | `{page}`, `{page, recordID}` or `{module, recordID}` | `true` — Human opens it                      |
| `human.open`           | `url`                                                | `true`, or `false` when the person stays     |
| `human.files.list`     | `{module, recordID, field}`                          | `[{attachmentID, name, mimetype, size}]`     |
| `human.files.read`     | `{module, recordID, field, attachmentID?}`           | the file, with `dataURL`                     |
| `human.automation.run` | `{automation, input?}`                               | `{ok: true, output?}`                        |
| `human.chatbot.open`   | `{chatbot}`                                          | `true` — Human shows the chatbot             |
| `human.chatbot.close`  | `{chatbot}`                                          | `true`                                       |
| `human.refresh`        | —                                                    | `true` — the rest of the page catches up     |
| `human.records.delete` | `{module, recordID}`                                 | `true`                                       |
| `human.records.open`   | `{module, recordID, edit?}`                          | `true` — Human shows the record              |
| `human.files.upload`   | `{module, recordID, field, name, dataURL}`           | the stored file                              |
| `human.users.search`   | `{query, limit?}`                                    | `[{userID, name, email}]`                    |
| `human.toast`          | `{message, severity?, title?}`                       | `true` — info, success, warn or error        |
| `human.confirm`        | `{message, title?, accept?, reject?}`                | `true` or `false`                            |
| `human.prompt`         | `{message, title?, value?}`                          | the text, or `null`                          |
| `human.setTitle`       | `text`                                               | `true` — shown over the block or app title   |
| `human.on`             | `(event, fn)`                                        | a function that stops listening              |

- `module` is a handle and carries no namespace: the app reads the namespace it
  declared when it was deployed. A module it did not declare is refused with
  `module "<x>" is not declared for this app`.
- A record arrives as `{recordID, values: {Field: value | [values]}, ownedBy,
createdAt, updatedAt}`. `values` is an object keyed by field name, multi-value
  fields as arrays — not the `[{name, value}]` list the MCP tools return, and
  not their string-only values:
  - a Bool field is `true` or `false` and always present;
  - a Number field is a number;
  - a DateTime is an ISO string (`YYYY-MM-DD` for a date-only field);
  - a Record or User field is the ID, and `refs` maps it to the label a person
    would see — look it up there rather than showing the ID;
  - any other field is a string, and absent when it is empty.
- Write `SAMPLE` in that same shape: `true`/`false` and numbers, not the `"1"`
  and `"12.50"` the MCP tools show you.
- The snippet's `v: 2` is the contract a page is written against. Keep it as it
  is; a page with `v: 1` gets the older, string-only values.
- One call answers with at most 200 records however large a `limit` asks for,
  and sets `nextPageCursor` when there are more. A page meaning to show
  everything follows that cursor until it comes back empty; one that does not
  shows the first 200 and looks complete, which is worse than saying so.
- A report groups by one field, named `dimension`, and every row comes back as
  `{dimension_0, count}` — the record count is there without asking for it:

      const { rows } = await human.records.report({ module: 'contacts', dimension: 'contact_type' })
      // rows: [{ dimension_0: 'billing', count: 1 }, { dimension_0: null, count: 3 }]

  `dimension_0` is the stored value, so a Select needs its option's wording
  looked up, and `null` means the records that hold nothing there — count them
  as "Not set" rather than dropping them. `metrics` is only for a sum or an
  average, and each one must say so: `'SUM(amount) AS total'`.

- A multi-value field reports one row per value: a record counts in each of
  its values' rows, and a record holding none has no row, `null` or otherwise.
  Count those with `filter: '<field> IS NULL'`, and never add the rows up as a
  record total.

- A report grouped by a Record or User field comes back keyed by bare IDs, with
  `refs` naming them — show the name, never the ID.
- `human.modules()` answers `[{handle, moduleID, writable, fields}]`, each field
  `{name, label, kind, multi, options?}` as the module stands now. A Select's
  options are `[{value, text, label}]`, where `text` and `label` are the same
  wording. Take a field's label and a Select's options from there rather than
  writing them into the page: an option renamed next month should not leave the
  page lying. A value the options do not cover still has to render — fall back
  to the value itself rather than printing nothing.
- Changing records is off unless the app was deployed with `writes` naming the
  modules it may change; every one of them must be in `modules` too. Leave
  `writes` out for a read-only app.
  - `human.records.create({module, values})` and
    `human.records.update({module, recordID, values})`. `values` is an object
    keyed by field name, in the same shape reading gives you — `true`/`false`
    and numbers, not strings. An update changes only the fields it lists, and
    always exactly one record.
  - Human asks the person once, while the app is open, before the first change.
    A refusal comes back as an error; say so in the page rather than retrying.
  - Every change runs as the person using the app, under their permissions, so
    a refusal from the server is theirs and its message is worth showing.
  - Give `window.SAMPLE` a `records.create` and `records.update` too, returning
    the record as if it had been saved, so the preview works.
- Deleting a record and changing its owner are not available. Do not write an
  app that needs them.
- `human.context()` answers `{namespaceID, namespace, pageID, moduleID,
recordID, params}`. On a record page `recordID` is the record shown — read it
  with `human.records.read` rather than asking for one. `params` are the
  block's own settings (see On a compose page). In the app view it is
  `{hash}` and on a public link `{public: true, hash}`: `hash` is the part of
  the link after `#`, `#` included, empty without one. A per-person code goes
  there, never in a `?query`: the browser never sends a fragment to the
  server, so it stays out of logs and of links to other sites. Give the
  public app's run-as user no read on the module the codes unlock, and let a
  TAQ that runs as another user find the record by the code and return only
  what the page shows.
- `human.navigate` opens a page of the namespace the page reads, by handle or
  ID, or the record page of a module: `{module: 'task', recordID}`. The page it
  opens asks its own permissions.
- `human.open(url)` opens a full address as a clicked link would, in an app
  with `links: true`: another site in a new tab, once the person agreed,
  unless `ask_links` is `never`. It answers `false` when they chose to stay.
- `human.files.read({module, recordID, field})` hands over a file a record's
  File field holds, as `dataURL` — set it as an `<img>` `src` or offer it with
  `human.download`. At most 5 MB; without `attachmentID` it is the field's
  first file, and `human.files.list` names the rest.
- `human.automation.run({automation, input})` runs a workflow or TAQ the page
  declared in `automations`, by handle; it needs a manual (`onManual`)
  trigger. `input` is a flat object of strings, numbers and booleans, and on a
  record page the record goes along. Human asks the person once before the
  first run, apart from asking about changes, and it runs as them. The answer
  is `{ok: true}`, with `output` when the automation returns something: a
  TAQ's End step returns values by name (its Returns), a workflow returns the
  results its declared outputs name. On a public page that output reaches
  anyone with the link, so return only what the page shows.
- `human.chatbot.open({chatbot})` shows a Human chatbot the page declared in
  `chatbots`, as Human's own widget beside the page. It must be enabled and
  allow the Human site's address in its allowed origins.
- After a change succeeds — a create, an update, an automation run — the rest
  of the page reloads what it shows. Call `human.refresh()` after anything else
  that changes what other blocks show.
- `human.records.delete({module, recordID})` soft-deletes one record of a
  module the page declared in `deletes` (every one must be in `modules`).
  Human asks the person once before the first delete, apart from asking about
  changes; confirm with `human.confirm` first if the page should say what it
  is about to remove.
- `human.files.upload({module, recordID, field, name, dataURL})` stores a file
  in a record's File field — a module in `writes` — at most 10 MB. A
  single-value field then holds the new file instead of the old one.
- `human.records.open({module, recordID})` shows the record in Human's own
  record view, over the page where it can — the place for details the page
  does not draw itself.
- `human.users.search({query})` finds people by name or email, at least two
  characters, for an assignee picker; write the chosen `userID` to a User
  field.
- `human.toast`, `human.confirm`, `human.prompt` and `human.setTitle` show
  plain text in Human, at most 500 characters.
- `human.on('theme', fn)` is called with `{dark, colors, vars}` when the person switches between light and dark; the `--human-*` properties are already updated by then.
- `human.on('refresh', fn)` is called when something else on the page changed
  data — another block, an automation button — so the page reloads what it
  shows. Its own changes do not call it.
- Give `window.SAMPLE` an entry for every call the page makes, the new ones
  included: a `context` with sample IDs and `params`, a `files.read` with a
  small `data:` image, an `automation.run` that resolves.

Two modes, and the app always says which one it is in. `await human.ready` is
`true` when the bridge answered within 600 ms and `false` in a preview. Show a
small badge — "live data" or "sample data" — in the same place either way, and
never hide it: an app quietly showing invented rows is how a decision gets made
on numbers nobody has.

## Deploying

When the user is happy with the preview:

1. `system_application_create` with the title and
   `unify: {"kind":"custom","listed":true}`. Leave `url` out — it is set to
   `app/<applicationID>` for you. Pass `enabled: true` for it to reach anyone.
2. `system_application_source_set` with `source` (the file exactly as
   previewed), `namespace` and `modules` — the allowlist the bridge enforces, so
   a module missing here makes the app refuse its own data — plus `writes` if
   the page changes records, `deletes` if it deletes them, and `origins`,
   `automations` and `chatbots` if it uses them.
3. Compare the returned `size` and `hash` with what you sent, then give the user
   the returned `url`.

### An app for a project

When the app is about a project's data, it belongs to the project: build it
with the project's own tools — `system_project_application_create`, then
`system_project_application_source_set` — on the project's draft version
(`system_project_status` says which version that is). They take `projectID`
instead of a namespace: the app reads the draft's namespace, a published
version cannot be changed, and the app is copied into every later draft and
follows the project when it goes live. An app built with the plain tools
belongs to no project; `system_project_application_link` (or the console's
Build › Custom apps) brings it in, as long as its source declares that
project's namespace. End-users open a project app once a project role is
given `open` on it with `system_project_permission_allow`, alongside `app` →
`open` and `view` on the modules it reads.

To change an app later, read it with `system_application_source_get` (for a
project's app, `system_project_application_source_get`, and patch it with
`system_project_application_source_set`) and send a patch: `old_string`
copied exactly from what came back, with `new_string`. Somebody may have edited the page in Human since you wrote it, so patch what
the source tool returns rather than what you remember sending.
`old_string` must match exactly once, so include the surrounding lines. Sending
the whole file again is right only for a rewrite.
A page too large for one result comes back in parts: while the result carries
`nextOffset`, call again with `offset` set to it, and join the parts in order.

### Open to the public

When the page is for people who do not sign in — a survey, a sign-up or
contact form, a small portal — deploy it as above, then open it by its public
link. Every visitor runs as one user you choose, within what the page
declares.

1. A user for visitors to run as, made for this page and never a person's own:
   `system_user_create`, a role of its own (`system_role_create`,
   `system_role_member_add`). You may only name a user you may impersonate.
2. `system_application_public_set` with `enabled` true and `run_as`, and the
   limits when the defaults (30 calls and 10 changes per visitor a minute) do
   not fit. The result carries the link, `/p/<key>`.
3. `system_application_public_check`: what that user may do with each declared
   module, checked as them — read, list, create, change, delete — and which
   fields they may fill. A form needs create and every field it sends; it must
   not need read or list, which would let one visitor read everybody's answers.
4. For whatever the check says is missing, show the user the exact rules —
   resource and operation, as `system_permission_grant` takes them — and **ask
   before granting**: a rule granted here reaches anyone with the link. Check
   again afterwards.
5. Give the user the link.

A public page is written like any other, with three differences: there is no
viewer (`human.user()` answers null, so nothing greets or picks by it), no Human
around it (`records.open` and `navigate` are refused, so the page finishes on
its own, with a thank-you state), and nothing asks before a change (the page's
own button is the visitor's agreement, so its label says what happens).

Everything a visitor sends is owned and created by the run-as user. When the
check reports `ownRead`, `ownUpdate` or `ownDelete`, a contextual role such as
owner or creator lets every visitor reach what other visitors sent: say so to
the user rather than granting around it.

To stop a public app at once, `system_application_public_set` with `enabled`
false — it works on a published project version too — or `regenerate` true to
replace the link everywhere it was shared.

For a project's app the same two tools have a project form,
`system_project_application_public_set` and
`system_project_application_public_check`. Choosing who it runs as is a change
to the draft, carried into the live version when it is published; switching
the link off and on again, replacing it and the limits work on the live
version directly.

## On a compose page

A Custom block puts the page on a compose page, with `compose_page_create` or
`compose_page_update` — read `compose_page_block_schema` with kind `Custom` for
its options. It takes one of two sources:

- `{"applicationID": "<id>"}` — an application already deployed as above. It
  shows only to people allowed to open that application, and carries nothing
  else: what it reads is the application's declaration.
- `{"source": "<the HTML>", "modules": [...], "writes": [...], "deletes": [...], "origins": [...],
"automations": [...], "chatbots": [...], "params": {...}}` — the page
  written into the block. It always reads the namespace of the page it is on,
  so it names no namespace; every module must exist there.

Saving the page holds an inline source to the same rules as
`system_application_source_set`, and refuses the whole save with the block's
number and what to write instead. Prefer an application when the same page
belongs on several pages or in the app selector, and the block's own source
when it belongs to this page alone.

`params` is the block's own settings object, read with `human.context().params`
— one page used by several blocks, each with its own module filter, title or
colour. A block alone on a page fills it, which is how a page becomes a custom
page; on a record page, put it beside the Record block and read the record
from `human.context().recordID`.

A block's height is the grid's, not the page's: `human.resize` does nothing in
a block. Lay the page out to scroll inside whatever height it is given.
