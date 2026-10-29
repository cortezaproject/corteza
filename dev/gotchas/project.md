# Project gotchas

Traps in the project section. How projects behave, and the rulings behind it,
is `server/devdocs/projects.md`.

## `NamespaceFilter.ProjectID` never reaches SQL

`ComposeNamespaceFilter` has no `rel_project` column filter, so a namespace search by `ProjectID` returns every namespace. Match `ProjectID` in Go. The other kinds' `ProjectID` filters do reach SQL.

## A migrated row can be rejected in `ValueError`

Publish's record migration reports value-level rejections in `ValueError`, not `Error`; a run that checks only `Error` counts rejected rows as processed. Record IDs change on migration, and record revisions and attachments are not carried.

## A record saved without `ownedBy` changes owner

`CalcRecordOwner` gives a record saved without `ownedBy` to whoever saves it. The webapp sends the owner and a bulk `PATCH` keeps it; any other writer must carry the stored owner, or an edit takes the record from an end-user who may see only their own.

## `can*` flags do not know the status lock

The flags are RBAC-only, so they advertise deletes and edits that `project.errors.locked` then refuses on a non-draft project.

## A resource type without every member list denies everyone

The contextual roles read `resource.projectMembers`, `resource.projectBuilders`, `resource.projectContextEditors` and `resource.projectSetupEditors` from the type's `Dict()`. A type in `roles.yaml` whose `Dict()` lacks one of them makes the expression fail, which denies and logs a warning on every check. Go through `pkg/projectaccess` (`Dict`, `DictOfData`), which writes all four; `TestProjectMemberRoleTypesExposeMembers` reads the types from `roles.yaml`.

## Copy agents with `Clone()`

A shallow struct copy of a `types.Agent` shares its slices with the live agent, so editing the copy edits the original.

## `scopedTables()` is a hand-written list

`store/adapters/rdbms/upgrade_tenancy.go` must name every model that carries `rel_tenant` or `rel_project` scope columns; nothing derives it from the models.

## A connector step's ref names the connector

A connector step's function is `conn_{connectorID}_{operation}`: the ID is the global connector's, not a configured connection's. The configured connection the step calls is its `configurationID` argument (a webhook trigger's `configurationID` constraint), which branch copy repoints through `stepArgumentKinds`.

## Purging projects takes the dev fixtures

`agent-sandbox`, `awkward` and `contacts_crm` can end up linked to a project. Purging every project's data takes them too, and the Corredor fixture scripts then log `namespace does not exist` every minute; `dev/agent/seed.sh` brings them back.

## The console's nav ids double as a section list

`console-shell.mjs` reads the section order as every `[data-test-id^="section-"]` inside `section-nav`, so any new control in the nav whose id starts with `section-` shows up as a phantom section and fails the order checks. Name nav chrome outside that prefix (the fold row is `nav-fold-toggle`).

## A kind edited in its own section needs three server pieces

Giving a project-scoped kind to the editors of a console section (`DictOfSections`, `projectSections` in its cue) is not enough on its own. Its area must be listed in `projectSectionAreas` (`system/service/project_access_index.go`), or nobody is indexed as its editor and create is refused. Its grants in `provision/000_base` reach an existing install only through a `baseMarkers` row (`pkg/provision/partial.go`), and the `project-context-editor` role gains the new resource type on boot only because it is in `codeOwnedContextRoles` (`pkg/provision/context_roles.go`). `TestProjectSectionAreasCoverEveryGovernanceKind` holds the first.

## A stage's section list lives in four places

`config/stages.js` is mirrored by `ProjectStageSections` (`system/types/project_member.go`), held to the same keys in the same order by `TestProjectStageSectionsMatchTheConsole`. The member tool's description quotes that list, so `docs/reference/mcp-tools.gen.md` (`HUMAN_UPDATE_DOCS=1 go test ./tests/mcp/ -run TestToolReferenceIsCurrent` in `server/`) and `docs/llms-full.txt` (`make docs-llms`) move with it, and `dev/agent/checks/console/console-shell.mjs` pins each stage's order.

## A project's display name is `meta.short`

`Project.name` (lib/js) is `meta.short`, else the handle; `meta.name` is stored but never shown. A spec that creates a project with `meta: { name }` sees the handle in the top bar and the desk's project filter.

## A project's handle is also a namespace slug

Creating a project creates its namespace with the handle as slug, and refuses with "Another project already uses this handle" when any namespace has that slug (`system/service/project.go`). A spec that names its namespace and its project from the same stamp (`e2e_x_${STAMP}` for both) fails on the project; give them different prefixes.

## A branched module with record revisions cannot store records

A draft branched from a version whose module has `recordRevisions.enabled` answers every record write on that module with "cannot create data entry: model 0 does not exist" — the row is stored anyway — and publishing it fails with "N of N records could not be migrated". The migration keeps no per-row reason; switching revisions off on the draft module clears it.

## Publishing re-creates end-user roles

Each version has its own end-user roles, so a publish moves end-users to new role IDs. A token minted before the publish still carries the old ones and reads "namespace … not found" on the live version until the person signs in again; mint a fresh token before checking end-user access after a publish.

## Project exec tools are draft-only and members-only

`system_project_agent_exec`, `_taq_exec` and `_workflow_exec` go through the build wrapper, which treats any non-read tool as a write: the live version is refused as "not a draft", and an end-user is refused "not allowed to read this project". To run the live app, or run as an end-user, use `system_agent_exec` / `automation_taq_exec`.
