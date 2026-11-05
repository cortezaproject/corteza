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
  `/app/<applicationID>` (see `deploying`);
- as a **Custom block** on a compose page, where it sits among the page's
  other blocks or, alone on a page, fills it (see `compose_page`).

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

## References

Read one with system_skill_lookup {"skill": "custom_app", "file": "<name>"} before the work it covers.

- `bridge` — the `human` bridge every app includes: the snippet, every operation with its arguments and results, and the preview mode with sample data. Read it before writing any code that reads or writes Human data.
- `deploying` — deploying the file as an application, an app for a project, and opening one to the public. Read it before creating or updating an application.
- `compose_page` — putting the file on a compose page as a Custom block. Read it before adding one.
