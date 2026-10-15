---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on:
  - lib/vue/src/composables/usePermissions.ts
touched-by: []
tests: []
---

# permissions/

## Intention

The shared RBAC editing UX: any screen drops in a button that opens the one
global permissions dialog for a resource. Open-state plumbing lives in
`usePermissions`; the dialog is mounted once per app.

## Map

- `CPermissionsButton.vue` — opens the dialog for its `resource`; PrimeVue
  Button passthrough props for styling.
- `CPermissionsDialog.vue` — per-role rule editor: loads effective rules,
  diffs against initial state, saves per role. A user can be added as a
  read-only _evaluation_ column (`permissionsTrace`) — rules are never
  written for a user, only for roles. A bypass role (`isBypass`, e.g.
  super-admin) can be picked but not edited: RBAC allows its members every
  operation before reading a rule, so its rows show allow, locked.

## Contracts consumers rely on

- Button props: `resource` (RBAC resource string, e.g.
  `corteza::system:role/12345`) is the contract; `title`/`target` feed i18n
  interpolation, `allSpecific` switches to the "all-specific" wording.
- Dialog resolves the owning API client from the resource string — inject
  `$SystemAPI`/`$ComposeAPI`/`$AutomationAPI` (all optional); a component kind
  from a service whose API isn't provided cannot be edited in that app.
- Chrome strings come from `permissions.ui.*`; the dialog title and every
  operation title/description come from `permissions.resources.<kind>.*` —
  a resource kind with no entry there renders unlabelled operations.

## When changing this

One dialog instance serves the whole app via usePermissions state — keep it
resource-agnostic; per-resource behavior belongs in the resource string
parsing, not in call sites.
