# The bridge

@Human prefixes this same block to every app it renders, and the snippet is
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

Inside @Human the shell's own copy is the one that runs; this one is what your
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

| call                   | args                                                 | result                                        |
| ---------------------- | ---------------------------------------------------- | --------------------------------------------- |
| `human.records.list`   | `{module, filter?, sort?, limit?, pageCursor?}`      | `{records, refs, nextPageCursor}`             |
| `human.records.read`   | `{module, recordID}`                                 | `{record, refs}`                              |
| `human.records.report` | `{module, dimension, metrics?, filter?}`             | `{rows, refs}`                                |
| `human.modules`        | —                                                    | the declared modules and their fields today   |
| `human.user`           | —                                                    | `{userID, name, email}`                       |
| `human.theme`          | —                                                    | `{dark, colors, vars}`                        |
| `human.records.create` | `{module, values}`                                   | `{record}`                                    |
| `human.records.update` | `{module, recordID, values}`                         | `{record}`                                    |
| `human.download`       | `(name, text)`                                       | `true` — @Human saves the file for the person |
| `human.resize`         | `height`                                             | `true` — the shell resizes the frame          |
| `human.context`        | —                                                    | where the page is shown — see below           |
| `human.navigate`       | `{page}`, `{page, recordID}` or `{module, recordID}` | `true` — @Human opens it                      |
| `human.open`           | `url`                                                | `true`, or `false` when the person stays      |
| `human.files.list`     | `{module, recordID, field}`                          | `[{attachmentID, name, mimetype, size}]`      |
| `human.files.read`     | `{module, recordID, field, attachmentID?}`           | the file, with `dataURL`                      |
| `human.automation.run` | `{automation, input?}`                               | `{ok: true, output?}`                         |
| `human.chatbot.open`   | `{chatbot}`                                          | `true` — @Human shows the chatbot             |
| `human.chatbot.close`  | `{chatbot}`                                          | `true`                                        |
| `human.refresh`        | —                                                    | `true` — the rest of the page catches up      |
| `human.records.delete` | `{module, recordID}`                                 | `true`                                        |
| `human.records.open`   | `{module, recordID, edit?}`                          | `true` — @Human shows the record              |
| `human.files.upload`   | `{module, recordID, field, name, dataURL}`           | the stored file                               |
| `human.users.search`   | `{query, limit?}`                                    | `[{userID, name, email}]`                     |
| `human.toast`          | `{message, severity?, title?}`                       | `true` — info, success, warn or error         |
| `human.confirm`        | `{message, title?, accept?, reject?}`                | `true` or `false`                             |
| `human.prompt`         | `{message, title?, value?}`                          | the text, or `null`                           |
| `human.setTitle`       | `text`                                               | `true` — shown over the block or app title    |
| `human.on`             | `(event, fn)`                                        | a function that stops listening               |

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
  - @Human asks the person once, while the app is open, before the first change.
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
  record page the record goes along. @Human asks the person once before the
  first run, apart from asking about changes, and it runs as them. The answer
  is `{ok: true}`, with `output` when the automation returns something: a
  TAQ's End step returns values by name (its Returns), a workflow returns the
  results its declared outputs name. On a public page that output reaches
  anyone with the link, so return only what the page shows.
- `human.chatbot.open({chatbot})` shows a @Human chatbot the page declared in
  `chatbots`, as @Human's own widget beside the page. It must be enabled and
  allow the @Human site's address in its allowed origins.
- After a change succeeds — a create, an update, an automation run — the rest
  of the page reloads what it shows. Call `human.refresh()` after anything else
  that changes what other blocks show.
- `human.records.delete({module, recordID})` soft-deletes one record of a
  module the page declared in `deletes` (every one must be in `modules`).
  @Human asks the person once before the first delete, apart from asking about
  changes; confirm with `human.confirm` first if the page should say what it
  is about to remove.
- `human.files.upload({module, recordID, field, name, dataURL})` stores a file
  in a record's File field — a module in `writes` — at most 10 MB. A
  single-value field then holds the new file instead of the old one.
- `human.records.open({module, recordID})` shows the record in @Human's own
  record view, over the page where it can — the place for details the page
  does not draw itself.
- `human.users.search({query})` finds people by name or email, at least two
  characters, for an assignee picker; write the chosen `userID` to a User
  field.
- `human.toast`, `human.confirm`, `human.prompt` and `human.setTitle` show
  plain text in @Human, at most 500 characters.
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
