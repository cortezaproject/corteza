---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on:
  - lib/js
touched-by:
  - client/web/unify
  - client/web/chatbot-widget
tests:
  - lib/vue/src/directives/tooltip.test.ts
---

# lib/vue — @planetcrust/human-vue

## Intention

The shared Vue 3 library for all @Human web apps: components, composables,
Pinia stores, and app-bootstrap plugins that must behave identically across
apps. Consumed as source (`main: src/index.ts`), no build step.

## Core invariant

Dependency is strictly one-way: apps import from lib/vue; lib/vue NEVER
imports from any app. Anything app-specific reaches components via props,
provide/inject (`$SystemAPI`, `$ComposeAPI`, `$Auth`, `$Settings`, `$toast`,
...), or translation objects — never via direct app imports.

## Map of src/

- `components/` — shared components (see its own intent docs)
- `components/editor/` — `CEditorSections`, the section-card editor: a rail
  that names and jumps to each section, sitting in the left margin beside the
  card column (the `CViewContainer` list width) only when the stack is wide
  enough, hidden otherwise, and no taller than the visible page, scrolling on
  its own past that; with `fill` or a toolbar it fills a fixed-height
  page and scrolls rail, cards and page padding together, the toolbar sticky
  above the cards and level with the rail; a card jumped to lands below the
  toolbar whatever its height, and the section in view has its title in the
  primary colour on both the rail and its card. Each section is a
  `CEditorSection`: a `CPanel` that also registers its rail entry; a
  `CEditorSectionAnchor` lists any other block (a grid's rows) the same way,
  with its title, icon and rail heading. Given `views`, the rail adds
  an Operate group under the sections' Configure group, each entry swapping
  the cards and toolbar for its `view-<id>` slot (`v-model:view`, null for
  the sections). The rail then always shows: from a 1000px stack the rail
  sits at the page position it would have on a stack as wide as this one plus
  `aside` (the px width of the page's own column right of it, a preview or a
  chat), so it lines up with every other section editor, and the cards fill
  the room right of it up to 1296px; below 1000px a wrapping row above
  full-width cards, pinned with the toolbar pinned under it, so a card jumped
  to lands below both; on a phone (a viewport under 640px) that row is one
  line that scrolls sideways to keep the current entry in view, shadowing an
  edge only while entries lie past it. `CEditorAside` is that column right of the stack: docked,
  it is drawn by the classes it is given; not docked, the same element is a
  drawer from the right over a scrim, opened by `v-model:open` and closed by
  its close button, Escape or the scrim, its content mounted throughout. Beside it, `CSaveConflictDialog`: the one view of a `useSaveConflict` conflict (Keep editing / Overwrite with mine / Reload), mounted by every screen whose save carries an `updatedAt` stamp. And `CConsequencesDialog`: what a module save or delete costs, per dropped field, removed Select option, or for the module — records holding values (on a draft, the live version's too), and each configuration using it once with its places, Fix by hand or May use it; values go only by an explicit choice (a Drop/Keep choice when the save can keep the field, a checkbox otherwise), and remaining uses ask once more in place. A removed option's records Move to a kept option, Clear, or Keep the option when the save can; a move loses nothing and is not marked destructive. Uses the server marks `fixable` (a list entry in something the person may update) add one checkbox to take the dropped fields out of those lists; ticked, they read Fixed for you and no longer count as broken. Each configuration's name links, in a new tab, to where `linkOf` says it is edited; the screen supplies the routes, and a use with none stays plain. Confirm hands back the fields kept, the options kept, where each removed option's values go, and `fix` when the checkbox was offered.
- `components/page/` — `CPageHeader`, the card a screen opens with: an icon tile (muted, or solid in `hue`; a `resource` gives its kind's glyph), the title and a one-line description, `#actions` at its right (wrapping below the title when it would get too narrow), and the `#toolbar` bands under them, each drawing its own top hairline; a `back` label puts an arrow before the tile that emits `back`, for an item opened from a list; the project panes' section and item headers (PaneHeader, PanelHeader) are two; a list's content follows it as a separate card or as cards on the page
- `components/dialog/` — `CDialog`, the dialog shell: a modal titled by `title` at one of five widths (`dialogSizes.ts`: `sm` 32rem, `md` 42rem, `lg` 56rem, `xl` 72rem, never wider than 95% of the screen; `full` 90vw × 90vh), or `fit`, as wide as its content from 32rem up to 95% of the screen each way. Everything else — v-model:visible, `@hide`, `pt`, `closable`, the `#header` and `#footer` slots, the footer of small buttons with cancel before the primary action — passes through to PrimeVue's Dialog.
- `components/webcam/` — `CWebcamDialog`, the camera dialog: opens the rear camera first (any camera where there is none), Switch camera when the device has more than one, each Capture adds a thumbnail that can be dropped, and Add hands the kept photos over as `image/jpeg` files (one kept on a single-file input). The camera is released whenever the dialog closes. `capture.ts` holds the constraints and frame-to-file helpers.
- `components/card/` — `CPanel`, a titled card of related content: a header strip (optional icon tile, title, one-line description, `#actions`), a hairline, then a body whose children stack with a gap; untitled it is just the card, `flush` runs a table or tabs edge to edge, `fill` stretches it to its container's height with the body as a column; `CCard` (one item in a grid) and `CCardGrid`; `CIconTile`, the icon tile alone in its hue (`solid` or `soft`, `md` or `sm`), for a page or dialog heading that keeps its own structure; `CEntityLabel`, how a thing is named in a row, card, banner or menu — a `CIconTile`, a title and an optional caption, `md` for a card header and `sm` for a row — which `CCard` draws its header with.
- `components/chip/` — `CCount` (how many of something: a pill holding a number, neutral unless the count is itself a state), `CStepNumber` (a step's number: `todo`, `current`, `done` as a tick, or `care` — done with something to look at — in amber), `CPill` (a state: rounded; `tone` is a meaning — positive, info, attention, negative, neutral — that `pillTones.ts` draws in one hue each, or a hue name), `CTypeChip` (a kind: square; `filled` tints the whole chip in its `hue`, for a link to another thing beside plain chips), `CChip`; `pillTones.ts` also reads a PrimeVue severity as a meaning (`severityMeaning`) for callers that still pass one
- `components/{card,chip,editor,page}/*.gallery.ts` — block gallery entries for families without a doc of their own (`components/gallery.ts`)
- `composables/` — reusable composition fns (useResourceList, usePermissions, useTheme, ...)
- `directives/` — `tooltip`, PrimeVue's tooltip held a gutter away from the viewport's sides; registered by `plugins/primevue-components`, and its width cap (`TOOLTIP_MAX_WIDTH`) is what the theme preset applies
- `stores/` — shared Pinia stores (user, record, module, notifications, agent chat, ...)
- `plugins/` — app bootstrap: auth, human-api, i18n, settings, toast, event-bus, primevue-components, primevue-locale
- `corredor/` — Corredor scripts in the browser: script bus, manual-script registry, script contexts, bundle loader (own intent doc); `components/corredor/` holds `CManualScriptButtons`, the buttons a page offers for those scripts
- `filters/` — date formatting helpers
- `libs/` — url + websocket helpers
- `utils/` — app icons, app urls, internal navigation helpers, user avatars, mention chips
- `assets/`, `test/` — static assets, test setup
- `index.ts` — package entry re-exporting the public surface; `vue.d.ts` — ambient types
- `tailwind.config.shared.js` (at the repo root) — the Tailwind preset every app extends; it adds the four text roles: `text-item-title` (a thing's name in a row or card), `text-body` (running text), `text-description` (a muted lead or explanation) and `text-caption` (the small line under a name), each wrapping rather than truncating

Subfolders carrying their own `*.intent.md` override this doc for their
subtree. `components/components.intent.md` covers only its direct children, so
component families without a doc of their own (`tag/`, `chip/`, `dialog/`) fall through
to this doc.

## When changing this

Exports from `src/index.ts` are cross-app API — removing or renaming one is a
breaking change for every consuming app. New externals must go into
package.json dependencies (apps do not hoist for the lib).

`pnpm typecheck` (vue-tsc, `tsconfig.typecheck.json`) checks every `.ts` and
`.vue` file under `src` except tests and `src/test`, and runs on pull
requests. Plain-JS files and components are read for their types, not
checked. A module that ships no types is declared in `src/modules.d.ts`.
