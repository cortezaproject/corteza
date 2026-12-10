---
kind: file
covers: Builder.vue
owner: fe
depends-on:
  - client/web/unify/src/sections/compose/components/PageBlocks/Grid.vue
  - client/web/unify/src/sections/compose/components/PageBlocks/Configurators
  - lib/vue/src/stores/usePageStore.js
  - lib/vue/src/stores/usePageLayoutStore.js
  - client/web/unify/src/sections/compose/lib/resource-translations.ts
touched-by:
  - client/web/unify/src/sections/compose/routes.js
tests:
  - client/web/unify/e2e/sections/compose/block-preview.spec.ts
---

# Page Builder view

## Intention

Visually compose one page layout at a time: place, size, configure, clone, and
remove blocks on the same grid the public view renders, so the builder shows
exactly what users will see. Blocks belong to the page; the layout only
positions a subset of them.

## UX capabilities

- Editable `Grid` with per-block overlay: drag handle, edit, clone (offset below, blank ID), translate (saved blocks only), remove-from-layout (confirm; block stays on the page as an orphan).
- Layout switcher in the topbar when a page has several layouts; layout-level actions: save, save-as-copy, delete (falls back to the next layout or the "add layout" empty state), create when the page has none. Switching layout while there are staged edits confirms first — it rebuilds the working set from the saved page, discarding exactly what leaving would.
- Add-block dialog: block-type tiles (record-page-only kinds shown contextually) plus the page's orphan blocks, which can be re-placed or permanently deleted from the page (removes them from every layout too).
- New blocks are staged: they join the page/layout only on the first save of their configurator; cancelling discards them entirely.
- Block configurator dialog with three tabs: General (title and description as `${}` templates in the shared expression input, the header's icon tile through the one tile picker `ItemTileInput` into `meta.icon`/`meta.color`, custom ID/CSS class, header style, Appearance — one `CSegmented` of Card / Card without border / Outline / None into `style.wrap.kind`, an unknown value shown as Card and left as stored — magnify, folding, refresh rate, visibility expression + roles), a per-kind configurator (registry of ~18 kinds; draft shared via `blockDraft` provide), and Automation (RecordList selection buttons only; the editor gets the page, namespace and the block's module, and `canSupplyRecord` false, so record-bound scripts are not offered). Its Save refuses a malformed custom ID or CSS class, returning to the General tab where they are already marked.
- Beside the configurator, the block it edits is drawn from the unsaved settings in `BlockPreview` (see `Pages.intent.md`), so a change is seen before Save; the canvas keeps the saved block until then. At 1180px and wider the card stands in the dialog's mask, which lays the dialog and the card out in a row (the card goes there on the dialog's `show`), the two as equal halves of the window up to 72rem each, so a record list shows its columns; narrower, where a half would be under 36rem, there is no preview and no Show preview. The preview is hidden until Show preview in the dialog's header turns it on; the card's Hide preview removes it again and the dialog goes back to its own 56rem. Showing and hiding slide the card open and shut over 300ms, as the messaging drawer does, while the dialog's width moves with it (none under reduced motion). Hidden or shown is kept in this browser (`compose.builder.blockPreview.hidden`, `0` once shown) for every block and page.
- Tabs blocks manage child blocks through the provided `$pageBuilder` API (edit/remove/clone tab entries); children are kept `meta.hidden` in sync so they render only inside their tab.
- Saving a record page is blocked (error toast, no request) while required module fields are not covered by any Record block.
- Block-level requirements come from the block class (`PageBlock.validate()` in lib/js), read once here: the grid badges every block with an issue, and page save is blocked naming each unfinished block and what it needs. Marking a control `required` in a configurator is the visual half only — the rule that refuses the save lives on the model.
- While a block's settings are open, every route change is cancelled (`onBeforeRouteLeave` and `onBeforeRouteUpdate`), so nothing clicked in the preview card leaves the builder or opens a record over it.
- Leaving with staged edits — a block added, configured, cloned, removed, dragged or resized, or an orphan deletion staged — confirms first; an untouched builder leaves silently.

## Routes

`admin.pages.builder` at `admin/pages/:pageID/builder` under `namespace.view`. Topbar: module edit (record pages), view page (record pages open create-record), page edit, translator.

## Presence

While the screen is open it declares its resource's RBAC path through
`usePresence`; the shell's presence avatars show the others on the same page,
each only to people who may read what they have open there, and a second tab
of the same person does not count. The same call hands the shell the screen's
loader, so when somebody else saves the resource the strip beneath the topbar
can reload it on request.

## Save conflicts

A save carries the resource's `updatedAt` (`createdAt` until the first update)
through `useSaveConflict`; when someone saved in between, the server's
`staleData` answer opens `CSaveConflictDialog` — Keep editing, Overwrite with
mine, or Reload (the screen's own loader) — instead of a failure toast. Every
other save error reaches the toast it always did.

## When changing this

- Save contract: page blocks = preserved (not in this layout) first + working set tail; new blockIDs are mapped back by index from the response, Tabs children remapped in a second save if needed, then the layout is updated with `{blockID, xywh}` only. Breaking the preserved/tail order corrupts the ID mapping and can orphan or delete other layouts' blocks.
- Unsaved blockIDs are NoID (`'0'`); identity falls back to `meta.tempID` — all lookups must go through that fallback.
- A layout referencing the same blockID twice (older data) is loaded with the first reference only; duplicates would share a grid id.
- `?layoutID` deep link (passed by the page editor's layout-builder buttons) selects that layout on load; falls back to the previously selected, then first, layout when absent or unknown.
- Deleting an orphan block is staged like every other edit: applied on Save (dropped from the page payload and every referencing layout), discarded when leaving without saving.
- The dirty baseline (`useDraftGuard`) is captured on load, on layout switch and after a save reloads the page; staged orphan deletions ride in `extra`. Block positions are part of the compared draft — gridstack writes `xywh` back into the working set, so a drag is caught by the same comparison as a config edit.
- The layout picker (`CInputSelect`) is remounted (`layoutSelectKey`) when its confirm is refused: it keeps its own copy of the selection, so a switch backed out of would otherwise leave it displaying a layout the builder is not editing.
