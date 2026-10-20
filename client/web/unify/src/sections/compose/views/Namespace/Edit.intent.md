---
kind: file
covers: Edit.vue
backfilled: true
owner: fe
depends-on:
  - lib/vue/src/stores/useNamespaceStore.js
  - client/web/unify/src/sections/compose/components/Namespaces/NamespaceTranslator.vue
touched-by:
  - client/web/unify/src/sections/compose/routes.js
tests:
  - client/web/unify/src/sections/compose/views/Namespace/Edit.back.test.js
---

# Namespace Edit view

## Intention

Create a new namespace or configure an existing one: identity (name, slug,
labels), presentation (logo, subtitle, description), and behavior (enabled,
hide sidebar).

## UX capabilities

- Name is required; slug validated as a handle (letter first, then alphanumerics/underscores).
- Logo: opt-in toggle plus drop-zone upload to the namespace attachment endpoint; preview falls back to the instance logo for the active theme (`useBrandLogo('main')`); clearable.
- Edit mode adds topbar tools (visit — disabled while namespace is disabled, configure → `admin.modules`, translator) and export/permissions buttons.
- Save gated by `canUpdateNamespace` on edit; clone creates a copy with blank slug; delete returns to the list.
- Back reaches the previous screen, falling back to the namespace list when the editor is the first history entry — which it is whenever a deep link or a disabled namespace's redirect opened it.
- Unsaved-changes guard (deep compare against loaded snapshot); after create the user lands on the namespace's `pages` route so onboarding shows.

## Routes

`namespace.create` at `/namespaces/create` and `namespace.edit` at `/namespaces/edit/:slug` (both carry the namespace nav sidebar, `meta.sidebar: 'namespaces'`). Loads by slug-or-ID via `namespaceStore.getByUrlPart`; unknown slug bounces to `namespace.list`.

## Presence

While the screen is open it declares its resource's RBAC path through
`usePresence`, so the shell's presence avatars show who else has the same
resource open, at full strength beside the fainter people elsewhere in the
section; a second tab of the same person does not count. The same call hands the shell the screen's
loader, so when somebody else saves the resource the strip beneath the topbar
can reload it on request.

## Save conflicts

A save carries the resource's `updatedAt` (`createdAt` until the first update)
through `useSaveConflict`; when someone saved in between, the server's
`staleData` answer opens `CSaveConflictDialog` — Keep editing, Overwrite with
mine, or Reload (the screen's own loader) — instead of a failure toast. Every
other save error reaches the toast it always did.

## When changing this

- After create, navigate to the leaf route `pages` (not the parent `namespace.view`) so the empty-path child renders the onboarding screen.
- `meta.logo` stores a relative attachment URL; preview must prefix `$ComposeAPI.baseURL` unless it is already absolute.
- Call `markSaved()` before programmatic navigation or the unsaved guard blocks it.
