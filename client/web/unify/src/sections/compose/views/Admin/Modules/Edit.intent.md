---
kind: file
covers: Edit.vue
backfilled: true
owner: fe
depends-on:
  - lib/vue/src/stores/useModuleStore.js
  - lib/vue/src/stores/usePageStore.js
  - lib/vue/src/stores/usePageLayoutStore.js
  - client/web/unify/src/sections/compose/components/ModuleFields/Configurator/index.vue
  - client/web/unify/src/sections/compose/components/Admin/Module
  - client/web/unify/src/sections/compose/lib/resource-translations.ts
touched-by:
  - client/web/unify/src/sections/compose/routes.js
tests:
  - client/web/unify/src/sections/compose/views/Admin/Modules/Edit.field-translation.test.js
  - client/web/unify/src/sections/compose/views/Admin/Modules/Edit.field-lock.test.js
  - client/web/unify/e2e/sections/compose/translations.spec.ts
---

# Module Edit view

## Intention

The module editor: define fields and their kinds/config, storage and integrity
settings, and wire the module to its record pages. Central admin surface for a
module's whole lifecycle.

## UX capabilities

- Tabs: Fields (name/handle + draggable field list), DAL, unique values, record revisions, and an Issues tab shown only when the server reports module issues (opening it triggers the schema-alterations dialog).
- Per-field row: name/label/kind, required/multi flags, kind-specific configurator modal (shares the draft via `moduleDraft` provide), field permissions, and one translate button behind the translator gate covering every key the field has — label, descriptions, hints, validator messages, and its select options or bool labels; system fields shown read-only below. The two flags carry the configurator's own guards — a kind that cannot hold them, or a value expression that owns the field's value, disables the box and says why. A saved field's name and kind lock once the server reports `hasRecords` on the module (records exist, deleted ones included) and say why; fields not yet saved stay editable, and the server refuses the change regardless. Removing a saved field asks first (`confirmRemove`); a field added in this draft goes at once. A field's name fills from its label (`handleFrom`, lower snake case, unique in the module, never a reserved name) while it is empty or was filled that way; a name typed by hand, or a saved one, stays.
- Validation: module name required (free text — no pattern), handle matches the handle pattern, field names valid identifiers and unique, field labels required — errors surface on the Fields tab and block save.
- Related-page actions (`canManageNamespace`): open-or-create the module's record page and record-list page (created pages get a seeded `primary` layout; record page parents under the list page), edit in builder (a new tab).
- Discovery/federation settings modals gated by `$Settings` feature flags; Export, the server's export dialog on the module, offered with `mayExportModule` (namespace `canExportModules` and the module's `canExportModule`); permissions menu covering module, all fields, and all records wildcards.
- Save/clone/delete with unsaved-changes guard; create redirects into edit mode. A save carries the module's `updatedAt` (`createdAt` until the first update) through `useSaveConflict`; when someone saved in between, `CSaveConflictDialog` offers Keep editing, Overwrite with mine or Reload instead of a failure toast.
- Consequences: Save and Delete first ask the server what they cost (`useModuleConsequences`). A save dropping saved fields that hold values or are used — on a draft, values counted in the live version too — opens `CConsequencesDialog` with one section per such field: its record counts, Drop the values or Keep the field, and every page, layout, chart, module, TAQ, workflow, trigger, agent and register entry using it. A save removing Select options records hold adds a section per option: Move its values to a kept option, Clear them, or Keep the option. Where pages, layouts or other modules the person may update list a dropped field, one checkbox takes it out of those lists with the save (`fixUses`), and those uses read Fixed for you. A kept field or option goes back into the draft where the stored module has it, a move or clear goes into the field's `options.optionMoves`, and the rest saves; a drop over remaining uses asks once more. A delete with records or uses opens the same dialog in place of the plain confirm. Each configuration the dialog names links to where it is edited, in a new tab: the project console's screen for a project's namespace, compose admin or the automation and agent editors otherwise (`consequenceUseLink`). Only a confirmed save or delete carries `confirmConsequences`; the server refuses one that costs something without it. A drop or delete that costs nothing takes no dialog.

## Routes

`admin.modules.create` at `admin/modules/create`, `admin.modules.edit` at `admin/modules/:moduleID/edit`. Topbar links to `admin.modules.record.list` and the module translator. Load failure bounces to `admin.modules`.

## Presence

While the screen is open it declares its resource's RBAC path through
`usePresence`; the shell's presence avatars show the others on the same page,
each only to people who may read what they have open there, and a second tab
of the same person does not count. The same call hands the shell the screen's
loader, so when somebody else saves the resource the strip beneath the topbar
can reload it on request.

## When changing this

- Auto-created pages must use the `compose.PageLayout` type and seed `layout.blocks` from the page blocks — a plain object or empty layout persists disabled toolbar buttons / hides every block (see in-code comments).
- Record-list detection scans page blocks for a `RecordList` targeting this module; record-page detection is `page.moduleID` — creating the record page requires the list page decision first (`selfID`).
- Modules with issues auto-open the schema alterations dialog on load.
- The module name is a label, the handle is the identifier — never apply
  `isValidFieldName` (the field-name identifier regex) to it; the server validates
  `Handle` and field names, never `Name`. The name/handle inputs sit in a resolver
  `Form`, which paints them invalid and renders the message via `CFormGroup`: a
  hand-bound `:invalid` there is a second rule that `handleSubmit` never checks,
  so it can show red on something that saves fine.
