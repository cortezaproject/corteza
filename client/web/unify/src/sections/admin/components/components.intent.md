---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on: []
touched-by:
  - client/web/unify/src/sections/admin/views
tests: []
---

# Admin components

## Intention

Reusable editor sub-panels and dialogs that the admin views compose, one folder
per resource family (mirroring `views/`). Nothing here is routed directly; each
component is embedded by an Editor/Index view and receives its resource or IDs
via props.

## Map

- `User/` — user editor panels: UserAvatar (avatar preview/upload/remove), UserExternalAuth (the sign-in methods list: password and linked external providers), UserPasswordDialog (sets a password from the editor's action row, both entries matching, stored at once), UserRoles (role-membership editor; a role row reads like its picker option — name, then description), UserSecurity (MFA toggles; hosts the `user/editor` / `passwordFooter` Corredor script slot and re-emits a button click as `script` for the editor to dispatch).
- `Role/` — RoleMembers (role membership editor), RolePermissionClone (dialog that clones this role's permission rules onto another role, never a bypass role; emits `cloned`).
- `UserGroup/` — UserGroupMembers, UserGroupRoles: group membership and group-role assignment panels; a group's role rows read like the picker option — name, then description. A user is in exactly one group, so UserGroupMembers never removes anyone: a row moves its user to another group, and adding a user from another group moves them here. Every move is confirmed with a sentence naming both groups, and adding and moving both need `members.manage` on the group. UserGroupDeleteBlocked is the dialog the editor and list show instead of a delete confirm while a group still has members or child groups; `deleteBlockers.js` counts both the way the server does.
- `Template/` — template editor tooling: CTemplatePreview (live preview of the unsaved draft, re-rendered after a short pause in typing with any older render cancelled; a sample-data column of `CFormGroup` fields, one per variable `previewVariables.js` reads from the source, with a JSON view for lists and nesting, remembered per template in this browser; the output in a card whose toolbar carries the type chip, render status, refresh, open in new tab, and for PDF the page size/orientation/margin/scale; the PDF shows without the browser viewer's toolbar), CTemplateToolbox (snippet/partial helper), `templateTypes.js` (the template types with their label and icon). The code editor itself is `CCodeEditor` in lib/vue.
- `ApiGateway/` — CFilterParamsEditor (per-filter parameter form for gateway route filters: workflow picker, HTTP status, response type, …).
- `Workflow/` — WorkflowTriggers (trigger listing panel for the workflow editor).
- `Dashboard/` — the admin dashboard's cards, charts and dialogs; `eventLabel.js` words an event-log entry ("TAQ run and wait", "Record update") from the event log's own vocabulary, which the event log list and its chain tree share.
- `Permissions/` — CPermissionGrid (role × resource-operation permission matrix; the shared grid behind the system, compose, automation and federation permission pages). Its role and user pickers are the shared `CInputRole`/`CInputUser`. A bypass role's edit column is read-only and shows allow throughout. `permissionGroups.js` sets its cards: a part's General card under Platform, the System part's types under Access, AI, Chatbots, Data, Automation, Interfaces and Projects (a project type it does not list goes under Projects, any other under Other), Compose's under Interfaces and Data, Automation's and Federation's without headings. A component operation whose key names one of the part's types ("user.create", "users.search") is drawn in that type's card, under a "Creating and finding …" band above the type's own "Each …" rows, and still reads and writes its rule on the component; the System operations whose keys start with `messaging-` make a Messaging card under Interfaces. Each card and rail entry takes its icon from resourceKinds.ts; the icon of the card in view fills in the primary colour.

## Data touched

- Panels inject APIs directly (mostly `$SystemAPI`) to resolve names and manage memberships; they do not own Pinia stores.

## When changing this

- These are admin-local; promote a component to lib/vue only when a non-admin section needs it.
- CPermissionGrid changes affect four permission pages at once — verify all of them.
- The commit pattern is per-panel and mixed: UserGroup panels persist member/role changes immediately via `$SystemAPI`, while others (e.g. UserRoles via `initialMembershipIDs`) stage changes for the parent editor's save. Check which pattern a panel uses before reusing or refactoring it.
