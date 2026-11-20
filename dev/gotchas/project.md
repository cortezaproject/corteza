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

## A fingerprint line with no area lapses every gate

A gate is held to the part of the version it covers: `versionPrints.of` (`system/service/project_approval.go`) hashes only the lines `GateCovers` gives it, by the areas each line carries — a graph kind's from `graphKindAreas`, a governance line's from `governanceAreas` by the kind it is added under. A new kind or governance line without an entry belongs to no area, so any edit to it un-signs every gate on the draft. Comply always covers the whole version, and a request stored without `fingerprintScope` is held to the whole version too.

## A project's display name is `meta.short`

`Project.name` (lib/js) is `meta.short`, else the handle; `meta.name` is stored but never shown. A spec that creates a project with `meta: { name }` sees the handle in the top bar and the desk's project filter.

## A project's handle is also a namespace slug

Creating a project creates its namespace with the handle as slug, and refuses with "Another project already uses this handle" when any namespace has that slug (`system/service/project.go`). A spec that names its namespace and its project from the same stamp (`e2e_x_${STAMP}` for both) fails on the project; give them different prefixes.

## Publishing re-creates end-user roles

Each version has its own end-user roles, so a publish moves end-users to new role IDs. The publish revokes the access half of every token held by a member of the retired version's roles: the next request is a 401, and a refresh issues a token with the live roles (the webapp does this once and retries). A CLI-minted token has no refresh; mint a fresh one after a publish.

## Deleting a project deletes its whole chain

`DELETE /system/projects/<id>` on any version, a draft included, deletes every version of the chain; `POST /system/projects/<id>/undelete` brings them back. There is no endpoint that discards only a draft. A publish that fails partway leaves the records it did migrate in the draft.

## A draft version starts with no records

Branching a draft clones the namespace without its records; publish migrates them across. A check that asks whether a module holds data must ask the live version too on a draft: `module.HasRecords` (`compose/service/module.go`) does, through `parentModule`, which matches the live module by handle.

## A card's title is not the uppercase label

Field labels (`CFormGroup`, `dt`) are small uppercase; a card's title is `shared/PartHeading` and a group inside a card is `text-item-title`. A card titled with the uppercase label reads as one more field.

## `manage-incidents.spec.ts:276` can fail in a set run

"the next draft is an empty bench…" timed out on `requests-card-<id>` when run with `manage-desk` and `rule-actions`, then passed alone with and without the change. Re-run it alone before blaming a diff.

## A Manage ticket link on a non-draft version opens a blank form

Manage in the project console works the draft's requests only; on a live or archived version `DeskRequests` never loads its list (`benchClosed`), so `/projects/<id>/manage/<section>?panel=<requestID>` shows a new, read-only request instead of the ticket. Link a ticket from anywhere else to the Service Desk: `{ name: 'desk', params: { section: typeSection(type) }, query: { project: <root>, panel: <requestID> } }`, as Comply's linked records do.

## Comply's PDF export specs need gotenberg, which nothing in `dev/` starts

`server/.env` points the template renderer at `http://localhost:3124` (`TEMPLATE_RENDERER_GOTENBERG_ADDRESS`), but no script here runs the container. Without it the export tests time out waiting for a download: `comply-eu.spec.ts:166`, `comply-iso.spec.ts:80`, `comply-gdpr.spec.ts:81`. Check `curl -s localhost:3124/health` before reading those three as a regression. Where Docker is not reachable (WSL without Docker Desktop's integration), run the rest of the spec with `dev_e2e_run` `grep: ^(?!.*exports as a PDF)`: the specs are serial, so a timed-out export otherwise skips the tests after it.

## A pane header's description has two sources, both held to 85 characters

The shell draws `project.console.leads.<section>` (or `subLeads`) under the pane title, but a register mounting `SectionLead :text` replaces it with its own key while mounted — `gates.lead`, `aiProviders.blurb`, `infraProviders.blurb`, `connections.permits.blurb`, `eventLog.lead`, `changeLog.lead*`, `approvals.lead.*`, `signoff.lead`, `publishFlow.lead*`, `desk.settings.<tab>.lead`. Each must fit one line beside a count and the Cards/List switch at 1536px (1920×1080 at 125%); `config/headerLeads.test.js` lists the keys and fails past 85 characters. A new override key goes on that list.

## A project's handle and namespace slug come from its name, once

`onCreate` mints the handle (and the namespace slug, which is the same string) from `meta.short`; a project created unnamed gets `project[_N]`, and `nameFirstDraft` re-mints both from the first name it is given while it is still an unpublished root draft. Every later rename leaves them alone, so a page URL keeps the slug the project was first named with.

## A gate lapses only on what its fingerprint hashes

`gatePrints` (`server/system/service/project_approval.go`) hashes the graph's resources by their `GraphSource.Content`, modules, fields and page layouts by content, and the per-version kinds listed in `governanceLines`. A new kind that `project_revision_clone.go` copies into each version needs a line there too (with its areas in `governanceAreas`), or a signed gate stays signed while it changes. A field the system writes on its own, such as a poller's state, a save counter or a per-user flag, goes in `contentDrop` or is left out of the content value, or every gate lapses without anyone touching the draft. `TestSignOffLapsesWhenContentChanges` covers both directions.

## A due reminder of the e2e user covers the project top bar

The dev database can hold a due reminder assigned to the e2e user (e.g. "Call the auditor"). Its toast sits over the version picker, and the click in `start-version.spec.ts:70` and `packages.spec.ts:96` times out with "toast-stack subtree intercepts pointer events". The specs are serial, so the publish tests after it skip. In a worktree's own database, list them with `api.sh GET '/system/reminder/?excludeDismissed=true'` and dismiss with `PATCH /system/reminder/<id>/dismiss`; the specs themselves are backlog bd044b1ca.
