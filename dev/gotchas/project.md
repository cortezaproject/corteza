# Project gotchas

Traps in the project section. How projects behave, and the rulings behind it,
is `server/devdocs/projects.md`.

## `NamespaceFilter.ProjectID` never reaches SQL

`ComposeNamespaceFilter` has no `rel_project` column filter, so a namespace search by `ProjectID` returns every namespace. Match `ProjectID` in Go. The other kinds' `ProjectID` filters do reach SQL.

## A migrated row can be rejected in `ValueError`

Publish's record migration reports value-level rejections in `ValueError`, not `Error`; a run that checks only `Error` counts rejected rows as processed. Record IDs change on migration, and record revisions are not carried. A File value is pointed at a new attachment row in the target namespace on the same stored file (`Migration.carryFiles`); one naming a missing or deleted attachment is kept as it was. No other attachment kind is carried. Record links are left out of the create and written through the DAL by `Migration.Finalize`; the create's required check passes a link the source record fills (`values.WithHeldBackLinks`, set only by the copy) and refuses one empty in the source. A copy that fails removes every record it copied (`Migration.Abort`), so the draft keeps none.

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

## A chain section has editors only when the index lists it

`CanEditChainSection` reads `ChainEditors`, which `project_access_index.go` fills for a fixed set of sections (request types, `AuthClientSections`, `ProjectPrivacyNoticeSections`, `UserGroupEditSections`, `EndUserEditSections`). A check against any other area compiles, passes a unit test with a faked access controller, and refuses everyone live. A new chain-wide section gets its own `*EditSections` list in `types/project_access_dict.go` and a loop in the index; `TestProjectAccessIndexEndUserEditors` is the pattern for its test.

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

`server/.env` points the template renderer at `http://localhost:3124` (`TEMPLATE_RENDERER_GOTENBERG_ADDRESS`), but no script here runs the container. The three export tests (`comply-eu`, `comply-iso`, `comply-gdpr`: "exports as a PDF") ask `pdfRendererDown()` in `e2e/fixtures.ts` first and skip with the command that starts it, so a run without the container is green and has not tested the export: read the skipped count. `docker start gotenberg` (Docker Desktop has to be running under WSL), `curl -s localhost:3124/health`.

## A pane header's description has two sources, both held to 85 characters

The shell draws `project.console.leads.<section>` (or `subLeads`) under the pane title, but a register mounting `SectionLead :text` replaces it with its own key while mounted — `gates.lead`, `aiProviders.blurb`, `infraProviders.blurb`, `connections.permits.blurb`, `eventLog.lead`, `changeLog.lead*`, `approvals.lead.*`, `signoff.lead`, `publishFlow.lead*`, `desk.settings.<tab>.lead`. Each must fit one line beside a count and the Cards/List switch at 1536px (1920×1080 at 125%); `config/headerLeads.test.js` lists the keys and fails past 85 characters. A new override key goes on that list.

## A project's handle and namespace slug come from its name, once

`onCreate` mints the handle (and the namespace slug, which is the same string) from `meta.short`; a project created unnamed gets `project[_N]`, and `nameFirstDraft` re-mints both from the first name it is given while it is still an unpublished root draft. Every later rename leaves them alone, so a page URL keeps the slug the project was first named with.

## A gate lapses only on what its fingerprint hashes

`gatePrints` (`server/system/service/project_approval.go`) hashes the graph's resources by their `GraphSource.Content`, modules, fields and page layouts by content, and the per-version kinds listed in `governanceLines`. A new kind that `project_revision_clone.go` copies into each version needs a line there too (with its areas in `governanceAreas`), or a signed gate stays signed while it changes. A field the system writes on its own, such as a poller's state, a save counter or a per-user flag, goes in `contentDrop` or is left out of the content value, or every gate lapses without anyone touching the draft. `TestSignOffLapsesWhenContentChanges` covers both directions.

## A deleted version still reads back to an administrator

`projectRead` hands a soft-deleted version back with `deletedAt` set rather than refusing it, so a check that a version went reads `deletedAt`. An API error thrown inside the e2e `api.system` call reaches the spec as a bare object (`String(err)` is `[object Object]`), not as the message.

## Who may read a person is a cached snapshot

A project member reads a platform user through `project-member` on the user's `projectMembers`, which `DictOfUser` fills from `projectAccessIndex.coWorkers`: the members of every chain the user is a member or end-user of (an End users record, or a direct end-user role). It is one snapshot kept for a minute, so a write that changes who works on a project calls `forgetProjectAccess`, or the member is refused ("not allowed to read this user") until the TTL runs out and a test with a fresh index still passes. The members of a project's user groups count as its end-users too, so a user group's member add and remove forget it as well.

## A project payload leaves out what its sections guard

Every project the REST controller returns goes through `ProjectAsRead` (`system/service/project_read.go`) in `makePayload`: a member whose roles do not read a section gets the payload without what that section's own endpoint guards (`config.gates` and `approvals`, `config.resourceManagement.connections`, `.ai`, `.infra`, `config.cdnjsOff`). A save therefore often carries those parts empty, which is safe only because `beforeUpdate` copies each of them back from the stored row; a new config field written by its own endpoint needs both a line there and, when a section guards it, one in `ProjectAsRead`. The probe for a member's save needs RBAC `update` on the project, which no project role grants: a role with that rule added to the member, and a fresh `server_cli auth jwt` token, since the token carries the roles it was minted with.

## A person the reader cannot see is named through config/people.js

The console store gives a member it cannot read `name: ''` and `hidden: true` (`asUser`), so every member list built from `membersFor` or `orgMembers` carries no name for them. A screen names people through `personName` (a line leaves them out, with a `…Nameless` message), `listedName` ("Someone you cannot see") or `withNames` (which also sets `hidden`); all treat an empty name or one equal to the ID as no name. An avatar of such a person takes `hidden` (`CUserAvatar`, `HolderPill`, `userAvatarPerson`) and draws a '?': without it `CUserAvatar` falls back to the user ID for its label and initials once the read is refused, which is how IDs reach the screen through a name-less person. `CInputUser` keeps a picked user it cannot read as a `hidden` option named `general.hiddenPerson`. `people.test.js` fails a `?.name || id` fallback or a `name: id` stand-in anywhere in `sections/project`.

## A member's controls follow the matrix, save where the server also takes update

`userCan` decides a member's edit controls by the role matrix alone and lets project `update` count only for someone holding none of the roles, matching most server checks. End users (`canManageEndUsers`), the privacy notice (`noticeManageableProject`) and Custom apps (`application` create and link) also accept `update` from a member, so a global administrator with a read-only project role may manage them; those screens use `useEditOrUpdate`. Chart colour schemes take the same OR on the server, but the chart editor offers them in any project namespace, so nothing hides there. A new server check that ORs `CanUpdateProject` with a chain section needs the same on its screen, or the member sees a read-only line for what they may do. The probe: an Administrator added as a member with Executive authority, signed in through the form (`dev-toolkit.md` "Acting as another user"). A register a member cannot change says why with `useReadOnlyLine` and a `ReadOnlyNotice` under its header (`registerEditGate.test.js` asserts both); a register added to that test needs its own `readOnly` key. A section `CHAIN_WIDE` lists (`config/sectionBodies.js`) gets no lock band on a live version, so its line passes `true` for the draft flag and shows on every version, and so does its New, which never reads the shell's `editable` (Members, Auth clients, Privacy Notice, User groups); a section whose gate is not the matrix alone (Members' `canManageMembers`; Auth clients and User groups, where New also takes the platform `auth-client.create` / `user-group.create` the server accepts; End-user roles, where New role takes Build › Roles edit or the platform `role.create`, as the server takes `role.create` or build on the project) passes that gate as `mayEdit`.
