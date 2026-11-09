---
kind: file
covers: Editor.vue
backfilled: true
owner: fe
depends-on:
  - client/web/unify/src/utils/appIcons.js
  - lib/vue
  - lib/js
touched-by:
  - client/web/unify/src/sections/admin/routes.js
tests:
  - client/web/unify/e2e/sections/admin/application-custom.spec.ts
---

# Application Editor view

## Intention

Create or edit one application: its name, description and enabled state plus
how it presents in the unified shell (display name, URL, listed flag, logo).

## UX capabilities

- Name is required; free-text description (`meta.description`, what the list
  shows under the name, and the line under its tile on the home page); enabled
  toggle; unify panel with display name, URL, "listed" visibility toggle, and
  the home page group (`unify.group`: build, run or administer; empty shows as
  build and stays empty until someone picks).
- Logo via drag-and-drop upload to the application attachment endpoint;
  preview resolves through `resolveAppLogoUrl` + the built-in icon map;
  only custom logos are clearable — built-in default icons are not.
- Delete, permissions, unsaved guard; create redirects to edit.
- Kind: "a section of @Human or a link" (`unify.kind` empty) or "custom app"
  (`'custom'`, its own HTML page). A custom app's URL is shown locked at
  `app/<applicationID>` — the server stores exactly that on every update, and
  creating one saves twice, since only the second save has an ID to put in it.
- Page size limit (custom kind): `unify.sourceMaxSize` in KB, empty for the
  server default of 4096 KB. It is saved with the application, so a page above
  the new limit is refused from the next page save on; anyone who may update
  the application may change it, here or over MCP.
- Custom app panel (custom kind, edit only): open the stored app in a new tab; what its page
  declares — namespace, the modules it reads, changes and deletes from, the automations it
  may run, when the viewer is asked before each of those three, the chatbots
  it may open, and the origins it may load from — set
  with `sections/app/components/CustomAppDeclaration.vue`, the same fields a
  Custom page block uses; the page's size and when it was last replaced; the
  page itself.
- What is stored is names — the namespace's slug and module handles — while the
  pickers hold IDs, so a page carried to another instance is read back by what
  it declared rather than by IDs that mean nothing there. A module dropped from
  the read list is dropped from the writable one with it. Whoever holds `source.manage` edits the page here, in
  `CCodeEditor` with the bridge's suggestions, the Insert example menu
  (`sections/app/hints.js`) and a Preview of the unsaved page. The form's one Save stores the application first and
  then the page, when it or the declaration changed — so an application just
  switched to a custom app gets its page in the same save — through the same
  endpoint and the same refusals as `system_application_source_set`; a refused
  page stays in the editor. A page the sandbox could not run is refused
  wherever it is written. Unsaved page edits count toward the leave warning. The declaration travels back untouched:
  sending the page alone would empty what the app may read.

## Routes

- `system.applications.create` → `/system/applications/new`; `.edit` →
  `/system/applications/:applicationID`; back lands on
  `system.applications`.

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

- All CRUD goes through `useApplicationsStore` (class `system.Application`)
  — keep the store in the loop so the app selector stays fresh.
- Uploaded logo URL is stored absolute (`$SystemAPI.baseURL` + path) with
  `logoID`; clearing resets logo to `''` and logoID to `'0'`.
