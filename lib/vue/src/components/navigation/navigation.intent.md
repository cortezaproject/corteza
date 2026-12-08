---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on:
  - lib/vue/src/plugins/settings.ts
  - lib/vue/src/composables/useInternalLink.ts
touched-by: []
tests:
  - lib/vue/src/components/navigation/CSidebarNav.expand.test.ts
  - lib/vue/src/components/navigation/CTopbar.version.test.ts
  - lib/vue/src/components/navigation/topbarIcons.test.ts
---

# navigation/

## Intention

The app chrome every @Human app shares: topbar, sidebar shell + nav tree, app
switcher, and toolbar. Behavior is driven by admin-configured `ui.*` settings
so branding/visibility changes need no code.

## Map

- `CLiveChangeStrip.vue` — the strip the shell mounts beneath the topbar when `usePresenceStore.latestChange` says somebody else wrote a resource a screen here has open: who (resolved, else the name the server sent with the change, else "Someone else"; an agent's run says so), what kind of thing (from the resource type: `corteza::system:project-policy` reads `general.editor.conflict.subject.projectPolicy`), and Reload (the screen's registered loader) or Keep editing (dismiss). One strip, the newest change.
- `CPresencePill.vue` — who else is on this page, in the topbar, mounted once by the shell into the `tools` slot: a bare avatar stack (`md`, the height of the other topbar controls, no frame around it) of the people `usePresenceStore` holds, overlapping by 8px. Each avatar's delayed tooltip reads "<name> is on this page", or "<name> is editing this <kind>" (the kind of the first resource the page has open, else "resource") while they are editing. Three, then a "+N" whose tooltip names the rest; nothing when alone.
- `CTopbar.vue` — header: title/tools teleport targets, page buttons, home /
  app-selector / agent / notifications / profile menus. The build version is
  a disabled last entry of the profile menu — the only place the UI states it. An
  app's profile items (`customProfileItems`) may carry `badge`, a count shown
  as a `CCount` pill after the label. A button that opens a drawer shows the
  glyph of the drawer's kind from `resourceKinds.ts`, the one the drawer's
  header tile shows (`topbarIcons.test.ts`); the Menu's is the application
  kind's.
- `CSidebar.vue` — collapsible sidebar shell (v-model expanded, theme-aware logo via `useBrandLogo('main')`, scaled down to the header slot whatever the uploaded image measures). `CTopbar` shows that same logo, capped to the bar's height, where the sidebar is disabled, with a short rule before the page title while a screen has teleported one into `#topbar-title`. The `#body` slot sits inside the shell's own `flex-1 overflow-auto`, so a section sidebar owns no scroller, only a column that must fit: keep the body root `h-full`, size children `flex-1 min-h-0`, and let one child own the single `overflow-auto`. A child that is also `h-full` beside a fixed-height sibling overflows the shell's scroller and shows two scrollbars, visible only at a short viewport. To bottom-align a block when content is short, wrap the scroller's contents in `flex flex-col min-h-full` and give the part above `flex-1`.
- `CSidebarNav.vue` / `CSidebarNavItem.vue` — generic nav tree; item id/parent/
  label/icon/weight fields are configurable via `*Key` props (defaults are the
  compose-page shape: `pageID`/`selfID`/`title`/`weight`); emits `select`.
  A trailing marker comes from `badgeKey` (`{ value, severity?, title? }`),
  overridable through the `#badge` slot — the tree never learns what the
  marker means (project's status chip is the live example).
- `CAppList.vue` / `CAppListSidebar.vue` — application switcher (grid / sidebar).
- `CGroupedNav.vue` / `CGroupedNavRow.vue` — a section's grouped navigation, drawn as a project step's menu: uncoloured headings, a tile per row in its hue, a rail between rows, an optional search. A row with `to` is a router link; one without is a plain `<button>` that emits `select` (never a registered `Button`); a `disabled` row is greyed and inert. A row's `image` sits small on a grey tile, or fills the tile edge to edge with `fill`, as the shipped assistant's logo does.
  An entry is openable when the application is `enabled` AND the host's injected
  `$appReachable` allows it; without that injection every entry is openable,
  which is what a registry with no access control means. An entry that is not
  openable is shown greyed and inert rather than hidden, so the menu is never
  silently shorter than the registry. Hrefs come from `resolveAppUrl`, so a
  `unify.url` naming a bare host links off-site instead of as a local path.
  Variants: `list` (sidebar rows), `grid` (large cards) and `tile` (compact
  cards in an auto-fill grid). The line under a name comes from the host's
  `describe` (default `meta.description`). Drag-reorder saves the whole order
  whatever the search hides.
- `CToolbar.vue` — slot-only bottom bar (`start`/`center`/`end`).
- `CRouterLinkButton.vue` — Button-styled router-link.
- `CNewTabLink.vue` — a router-link to another view that opens in a new tab (`target="_blank"`, `rel="noopener"`) and ends with the small arrow out of `c-new-tab` (`assets/css/new-tab.css`, which a button that opens a new tab takes too, read aloud as "opens in a new tab"). Records, rows and links within a project open in place and never use it.

## Contracts consumers rely on

- CTopbar consumes `ui.topbar` settings via `$Settings.get('ui.topbar')`,
  shallow-merged under the `settings` prop (prop wins): `hide*` flags,
  `profileLinks`, and `pageButtons`. Page buttons need `label`+`url` and are
  urlMatch-filtered: `urlMatch` shows the button when the current href contains
  it; no `urlMatch` → shown only at root path. Kept reactive across SPA
  navigation by patching `history.pushState/replaceState` (restored on unmount).
- `#tools` slot and the `#topbar-title` / `#topbar-tools` div ids are teleport
  targets apps mount page titles/actions into — ids are API.
  `topbarToolsShown` (`topbarTools.ts`) is whether a mounted bar draws
  `#topbar-tools`; a screen whose only way to something is a tool there reads
  it and draws that way itself while it is false.
- The bar owns the title's look on every screen: `#topbar-title` sets its size,
  weight, leading and the gap between its parts, and sizes a
  `[data-topbar-part="tile"]` child to one tile size. A teleported title is
  plain text (plus a tile marked that way); it sets no size, weight or margin of
  its own.
- Topbar rows wrap content-driven (ruled 2026-10-22): when the bar runs out of
  room the title shrinks first and its text wraps onto more lines, never
  truncated, down to a 12rem floor; only when the title cannot fit at its
  narrowest does the tools + right-icon cluster drop to its own right-aligned
  row. There is no forced layout switch at any width: the
  ≤550px container query (which measures the topbar's own width — window
  minus sidebar — not the viewport) applies mobile trims only: `#topbar-tools`
  hidden and a smaller title font. The bar is `min-height` sized, so wrapping
  grows it; fixed-position elements offset by `--topbar-height` (right
  sidebar, toasts, search overlay) accept the overlap on wrapped bars.
- All string labels come in via the required `labels` prop (no i18n inside).
- The chrome carries `data-testid` landmarks — `app-sidebar` on the sidebar
  drawer, `app-topbar` on the header — because everything else about them is a
  styling detail: the sidebar is a PrimeVue Drawer, so any structural selector
  for it is really a guess about PrimeVue's markup.
- `expandAll` is a standing instruction, not a starting state. Navs are fed by
  stores that are still loading at setup, so a group opens when its items
  arrive, and again whenever the prop turns back on (search toggles it); a
  group the user collapsed stays collapsed until then.

## When changing this

Chrome is shared by every app: test topbar/sidebar in unify at minimum, and
against settings-driven hide flags (each `hide*` toggle is admin-reachable).
