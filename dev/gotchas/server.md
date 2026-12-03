# Server gotchas

Traps in the Go backend: store and DAL, RBAC and auth, the REST surface, envoy and provisioning, settings, codegen, and integration tests.

## Store and DAL

### store.Search ignores the context scope

`store.Search<X>(ctx, s, filter)` does not apply the project/tenant scope from the context; that is a service-layer concern. The generated filters (`store/adapters/rdbms/filters.gen.go`, `filter.go` for roles) apply `ProjectID` and `NamespaceID` only when `> 0`. Direct store calls set them on the filter explicitly.

### A module update's `old` shares its fields

In `module.onUpdate`, `old := res.Clone()` copies the field pointers, and `updateModuleFields` stamps `DeletedAt` on the dropped ones. Anything that needs the dropped fields (consequences, the fix pass) takes them from `old.Fields` before that call; afterwards they look deleted and are skipped.

### A record filter reads system aliases, unless the model has the name

`dal.NormalizeAttrNames` turns `module`, `created_at`, `owned_by`, `record_id` and their kin into the system attributes (`moduleID`, `createdAt`, …). Record searches, a report's datasource filter and its dimensions use `NormalizeAttrNamesFor` against the model, so a user field named exactly so is the field. Join and link filters, and the cached gval converter, still alias without looking. A new alias in the normalizer shadows every field already named like it.

### An external model is registered, never created

`dal.SearchExternalData` registers the external table's model with `RegisterModelCache`, which only fills the connection's model cache: the table exists on the source and must not be created or altered. `CreateModel` and `ReplaceModel` issue DDL on the connection they are given, so a DML source connection must never see them; `dml/internal_conn.go` wires `RegisterModelCache` as a no-op for the internal connection for the same reason.

### A DAL connection ID reaches every connection, the primary included

`dal.Service.GetConnectionByID` resolves 0 to the primary connection and answers any registered ID, data sources and a publish's short-lived internal connection among them, so `SearchExternalModels` and `SearchExternalData` read @Human's own tables (`credentials` included) for whoever names the ID. A caller passing a user's ID resolves it first: the database import (DML) endpoints go through `DmlConnectionSvc.Allowed`, which takes only a stored, non-internal `dml_connections` row and checks `read`, `update` or `import` on it. The publish migration reads its own mappings through `DmlMappingSvc.LookupByID`, unchecked, since `publish` was checked before it.

### compose_record has two models

The generated `Record` model (`compose/model/models.gen.go`, from `record.cue`) creates the table; `moduleSystemFieldsToAttributes` (`compose/service/module.go`) builds the model that writes rows. Nothing syncs them: a NOT NULL column missing from the second fails every insert into a fresh table. Change both; `TestModuleSystemFieldsCarryScopeColumns` guards the scope columns.

### Schema changes need an upgrade fix

`createTablesFromModels` (`store/adapters/rdbms/upgrade.go`) creates absent tables and never diffs existing ones, so a new attribute fails boot on an existing database with `pq: column "<x>" does not exist`. Add an `addColumn` entry to `fixesPre`/`fixesPost` in `upgrade_fixes.go` and prove it on a cloned worktree DB. A fix that reads the table through the store (`SearchProjectRequests`, …) selects every model column, so the new `addColumn` goes ahead of it in the list, or an older database fails that fix. Indexes are only ever added: a renamed or dropped index needs a hand-written fix too. `TableLookup(...).Indexes` is always empty; Postgres `IndexLookup` works. A removed attribute is the same: its column stays, still `NOT NULL`, and every create fails with `pq: null value in column "<x>" … violates not-null constraint` while reads and updates keep working, so only a create test catches it. Drop it with a `dropColumns` fix.

### A struct-def field of a non-builtin type

A `types.defs` field's `type` accepts only `#GoBuiltin` or another def (`codegen/schema/type.cue`); a type from another package (`id.Uint64s`) goes in `goType`, with its package in the cue's `types.imports`, or the generated file does not compile. The generated `Clone` copies only `slice: true` fields deeply, so a `goType` slice is shared between a value and its clone.

### A new `byNilState` filter hides rows from every search

A cue `filter.byNilState` field is a `filter.State`, whose zero value is `StateExcluded`: rows where the column is set drop out of every search that does not name it, the user's own list included. For a nullable column only one caller filters on, add a hand-written field to the type's filter struct and an extension in `store/adapters/rdbms/filter.go` (`NotificationFilter.EmailDueBy`) instead.

### Paging cursors

`store/adapters/rdbms/cursor.go` has two builders, `CursorCondition` (raw SQL) and `CursorExpression` (`json:` sortables and the compose DAL); a new sort modifier touches `filter.SortExpr.SetModifier`, `generateSorting`, both builders and the collect switch in `rdbms.go.tpl`. Timestamps in cursors must be UTC (`filter.PagingCursor.SetModifier`): a zone with an LMT offset round-trips seconds off through RFC3339, and lists come back short or loop. Test paging by comparing a cursor walk with one big page. On the SQLite test store a time key only pages when stored in UTC and the cursor object is passed back directly: a cursor decoded from its base64 form carries the time as a string, which SQLite compares as text, so page 2 repeats page 1 (Postgres casts it and pages fine). The DAL sorts `NULLS FIRST`, which a default btree cannot serve.

### Virtual JSON sort attributes

Eleven resources keep their name in `meta` and declare a virtual `name` attribute (`sortableJSON`, `store: false`); a bare `"name"` in a `query:` list fails at SQL time. Filter structs are hand-written (`system/types/*.go`, `automation/types/*.go`), so a new `query` needs the struct field, a `rest.yaml` param and the `Query: r.Query` mapping in the handler.

### Events dispatched inside a transaction

Generated service wrappers own the transaction, so an event dispatched from a hand-written `onUpdate`/`onDelete` hook reaches handlers before the commit (for `onUpdate`, before the write). A dispatch whose handler re-reads the store goes in `store.AfterCommit(ctx, fn)` (`store/tx.go`). The SSE `observability.Bus` has no replay: anything emitted before a client's stream registers reaches nobody, so start emitters from the stream handler.

### SQLite tests hide Postgres behaviour

In-memory SQLite (`TxRetryLimit: -1`) runs `Tx` bodies without a transaction. The role filter's `id IN ((SELECT …))` matches one row on SQLite, so `SearchRoles(RoleFilter{Resource})` returns one role there. goqu binds a value-bearing expression as different placeholders in SELECT and GROUP BY, which Postgres rejects and SQLite accepts — group by a subquery alias (`custom_stats.go`). `'id' IN multiField` never matches on SQLite. Check such paths against the dev server.

### MySQL: unbounded Text is 64 KB, and an index needs a length

A DAL `Text` with no length is `TEXT` on MySQL — 65,535 bytes, and anything longer fails with "Data too long" under the default strict mode — while Postgres, SQLite and MSSQL store it unbounded. A column that must hold more gets a MySQL-only upgrade fix (`fix_2026_10_12_widenSourceOnApplicationsForMysql`). An unbounded Text inside an index fails table creation with Error 1170, which kept a fresh MySQL from booting until `role_members.rel_resource` got a length; give any indexed Text one. Check MySQL with Docker `mysql:8.0` on a spare port: `INTEGRATION_DSN=mysql://root:pw@tcp(127.0.0.1:PORT)/db?collation=utf8mb4_general_ci` for `server/tests`, `RDBMS_MYSQL_DSN` for `store/tests` and `upgrade_fixes_mysql_test.go`, each on a database of its own.

### Production masking keeps an error's `type` and nothing else of its meta

`pkg/api/response.go` serves errors masked unless the request is in debug, and `maskError` (`pkg/errors/http.go`) then keeps the translated message plus `meta.type` (`staleData`, `notFound`, …; and `title` for an automation error). The generated API clients expose it as `.type` on the thrown error; a client branches on that, never on the message, which is localised. Any other meta (resource IDs, stack) is gone outside debug, so a check that reads it only passes on a dev server.

### Stored times carry microseconds; a stale stamp is compared to the millisecond

Rows written by provisioning or a migration keep microseconds (`createdAt …50.581533+02:00`), while the API stores whole seconds and a browser's `Date` holds milliseconds. `isStale` (one copy each in system, compose, automation, federation `service/service.go`) truncates both sides to the millisecond; an exact `Equal` makes the first save of every built-in resource answer `staleData` and opens the conflict dialog for nobody's edit. A new stale check uses `sameMilli`, never `Equal`.

### Generated action errors are all KindInternal

`*_actions.gen.go` constructors (`NamespaceErrNotFound()` and the rest) are `errors.KindInternal`, with the real kind in their `type` meta; `errors.IsNotFound(err)` is false for all of them. Classify by `MetaValue("type")` first (`mcp.ClassifyError` does). They also carry no meta, so a `{{name}}` in their translation shows literally unless the value is attached with `.Apply(errors.Meta("name", v))`. `store.ErrNotUniqueOn` names the constraint on Postgres only.

### The construct library is empty in a unit test

TAQ step refs and trigger events are registered by the automation handlers when services boot; `service.ConstructLibrary()` in a plain `go test` is empty. Generate anything that needs the catalogue from `tests/automation`, whose `TestMain` boots the app.

### An open iterator locks SQLite for the writes inside it

A service that writes while it walks a DAL iterator (the Corredor record iterator's update, delete and undelete) fails under the SQLite test store with `database table is locked: compose_record`, and the cursor left open then fails every later test in the package the same way. In a test, make the script abort softly (`corredor.ScriptExecAborted`) so the records are walked and nothing is written; close the iterator in the service on every path. Postgres and MySQL do not lock this way. A cancelled context surfaces through `rows.Err` midway only on SQLite; `lib/pq` has usually buffered the rows already, so an "interrupted rows" test skips the other drivers.

A count built from `goqu.Case().When(cond, 1).Else(0)` fails on Postgres with `pq: function sum(text) does not exist`: goqu binds the 1 and 0 as parameters, which Postgres types as text. SQLite sums them, so a store test run only on SQLite passes. Write them as literals, `goqu.L("1")` and `goqu.L("0")` (`custom_mcp_tool_call.go`), and run the store test on Postgres too: `RDBMS_PGSQL_DSN=postgres://…/<scratch db>?sslmode=disable go test ./store/tests/ -run 'Test_RDBMS_PGSQL/<resource>'`, on a database of its own, since the suite truncates the tables it tests.

## RBAC and auth

### A sign-in form posts at most `maxPostFields` fields

`server/auth/handlers` refuses a POST with more fields than `maxPostFields` (CSRF token included) as `413 submitted form is too large`, before any handler runs; the browser shows a bare error page and nothing is saved. A field added to a sign-in template counts against it; `Test_authFormsFitTheFieldCap` reads every template and fails first.

The sign-in pages (`server/auth/assets`) are embedded at build time; `AUTH_ASSETS_PATH=./auth/assets/` with `AUTH_DEVELOPMENT_MODE=true` in `server/.env` reloads templates and CSS per request and serves `/auth/dev`, every page in every scene of `templates/scenarios.yaml`. They are always light, whatever the profile's theme or the browser prefers. They are served by the API origin, which `dev_ui_verify` cannot open (it prefixes the webapp's), so they are screenshotted with a Playwright script. The 404 and API pages (`server/assets/src`) link the same stylesheet. Their assets go through `assets.Cached`: embedded files are kept by the browser for a day, a year when the URL carries `?{{ buildtime }}`, and `no-cache` when read live from a directory. The cross-fade between pages (`@view-transition`) is switched on by the head script only when `navigator.webdriver` is false: after one cross-document view transition a Playwright-driven Chromium (149, headless and headed) stops producing frames, so every later click waits for a "stable" element until it times out. `Test_authTemplatesRenderEveryScenario` and `Test_authTemplatesTranslationsExist` fail a page without a scene or a `tr` key without English text.

### Sessions and the FE user are snapshots

The auth server gob-serialises the whole `types.User` into `auth_sessions.data` at login, so flag and role changes apply only after re-login (`delete from auth_sessions where rel_user = <id>`). `$Auth.user` (`lib/vue/src/plugins/auth.ts`) comes from the OAuth token response, and a user update replaces meta wholesale, so a meta field not in the token is wiped by an FE save; add it in `auth/handlers/handle_oauth2.go` and both mappings in `auth.ts`. `/auth/oauth2/info` returns the JWT's claims only (no name, email, language). Tokens from `TokenIssuer.Issue` (impersonation, tests) cannot be refreshed. Tokens need `scope=profile api`.

### What signs a user out

Suspending or deleting a user removes their OAuth tokens and their auth-server sessions, and the token endpoint refuses a suspended or deleted user on every grant. A password change removes the tokens only, so the session that changed it stays signed in. A user saving their own profile without `update` on themselves keeps the stored email, username, group, kind, labels and multi-factor settings (`ignoredOnSelfUpdate` logs what was dropped); the auth pages are the user's own way to change their second factor.

### A permission refusal is invisible to clients

REST handler errors are HTTP 200 (`pkg/errors/http.go`), and production strips `meta` and `stack`, so `notAllowedTo*` exists only in dev. Gate controls on `can*` flags in the payload, never on a caught error. Without `Accept: application/json` an error is plain text (`helpers.AssertError` then fails to decode it).

### Group-less users are denied

`rbac.service.Check` falls back to the user-group tree when rules give Inherit, and `MemberBranch` errors for `userGroupID = 0`, which becomes Deny. `POST /system/users/` leaves it 0 unless given; only provisioning backfills it. The tree counts only plain roles that exist (`svc.plain`, rebuilt by `UpdateRoles`): an archived, deleted, contextual or bypass role held by a group gives nothing, and a Deny on one of a group's roles voids that group's allows without denying.

### Rule resolution order and the baseline

`check()` walks `ContextRole, CommonRole, AuthenticatedRole, AnonymousRole` (`pkg/rbac/ruleset_checks.go`) and returns on the first Allow, so a `deny:` on `authenticated` revokes a stale baseline grant without overriding roles. Grant what everybody needs to a role. `rbac.Deny` is the zero value (`Allow = 1`, `Deny = 0`, `Inherit = -1`): a missed map lookup reads as Deny, so assert presence.

### Resource strings and wildcards

A resource needs one segment per ID in its `RbacResource()`, wildcards included (`corteza::compose:record/<ns>/*/*`); a short one is refused and `CPermissionsDialog` shows it as an empty dialog. A rule naming a nonexistent operation imports cleanly and never matches (`TestProvisionedRulesAreEvaluable`). `Can` and `/permissions/effective` refuse any resource containing `*` and report everything denied; `Trace` (`pkg/rbac/explain.go`) weighs a session as `Check` does, user groups included, records every step in `steps` (after the decision too; sent only with `explain=true`), and marks a wildcard resource `scope`: it evaluates wildcards (same or broader rules match), which `Check` never does, and answers `unknown-context` for context roles on a wildcard — trace a specific resource. `rbac.Access` JSON decodes every quoted value as inherit; a Go test reads a trace's `access` as a string. `GET …/permissions/{roleID}/rules` matches the resource string exactly and, without `resource`, returns only component and type-wildcard rules. Rule `PATCH` is per component (`corteza::compose/` with the slash). `GET /<component>/permissions/trace?roleID[]=<id>` audits a role without logging in; `accessControl.List()` is every evaluable pair.

### Every rule write passes the guard and the ceiling

Rule `PATCH`, clone-rules (`role.guardClonedRules`), workflow `rbacAllow`/`rbacDeny`/`rbacInherit` and the MCP permission tools run `rbac.EnforceRuleGuard` and `rbac.EnforceGrantCeiling`: the caller, or a workflow's runner, must hold every operation a rule grants or removes (an inherit removes, so dropping a deny counts), and `grant` on the component alone is not enough. A clone also removes the target's own rules. A test that writes rules through these paths gives its caller the operations first; with no `rbac.Global()` the ceiling is skipped.

The same ceiling holds what reaches those rules without writing one. `rbac.EnforceRoleCeiling` runs on every role member add and remove (`role.guardMembers`) and on every move into a user group (`checkGroupMove`, over the roles of the group and every group below it). A bypass role is changed only by a bypass member. Rules a package carries on resources outside the installed copy are checked too. A revise or branch is not, since it copies rules already on the chain. Acting on another person (`update`, `delete`, `suspend`, `unsuspend`, `impersonate`, `credentials.manage`) passes `rbac.EnforceUserCeiling` inside the system and automation access controls' `Can` (`rbac.WithUserCeiling`), so every run-as and every `can*` flag agrees. The refusal there is the plain "not allowed" error, and `Trace` and `/permissions/trace` do not apply it: a trace can say allow where the action is refused. A test that adds members or acts on users with roles RBAC knows (`helpers.UpdateRBAC`) gives its caller those roles' operations; a role RBAC does not know is skipped.

### An operation without a `Can*` caller can still be checked

A sweep for dead operations by generated `Can<Op><Kind>` callers misses the checks made by name: `CanBuildInProject` (`system/service/access_control.go`) asks `svc.can(ctx, "build", …)`, so `CanBuildProject` has no caller while `build` is live. Grep the operation string too. A check that runs as the service user (`chatbotSession.Open` creates the session as `auth.ServiceUser()`) passes for everyone and is as dead as one never called. The legacy workflow function registry (`queueWrite`, `Registry().AddFunctions`) is not the TAQ construct library: a TAQ step naming `queueWrite` is refused as an unknown function, so probe a registry function through a workflow (`POST /automation/workflows/{id}/exec`).

### The RBAC role registry refreshes only on role events

`getSessionRoles` skips a role missing from `rbac.service.roles`, which `UpdateRbacRoles` writes only at boot and on `system:role` events; `rbac.Watch` reloads rules, not roles. Anything writing roles straight to the store announces them after commit (`announceCopiedRoles`).

### Context roles and project role rules

A role with `meta.context.expr` has no members: the condition runs for every signed-in user on every check of a matching type, and an empty `resourceTypes` makes it inert. Project roles accept only the owner-role condition (`role_owner.go`); never write one by hand. Every generated `Grant` runs `projectRuleGuard` (`role_rules_guard.go`): a project role's rules change only on a draft and may name only that version's or global resources; a new project-owned RBAC kind needs an owner lookup in `ruleResourceOwner`.

### A check by path alone misses context roles

`rbac.Can` with a bare path (a type whose `RbacResource()` is the string) evaluates no context role, since those read the resource's `Dict()`: project members (`projectaccess.DictOfSections`), record owners, and the kinds listed by `grep -l "Dict()" */types`. Such a check denies a project member a policy they may read. Load the resource before checking, as `app/presence_gate.go` does with a service-user context; a path-only check is right only for kinds without a `Dict`.

### Undelete and automation execute

Only compose Record, automation Workflow and NgAutomation have an `undelete` op; every other resource authorises undelete with `CanDelete<Resource>`. Every TAQ run a caller starts (`Exec`, `ExecAndWait`: REST, the MCP tool, agents) requires `read` and `execute` on the TAQ, so an agent's TAQ grant does not help an invoker without them; only `ExecTriggered` — the TAQ's own triggers and chatbot hooks — runs without the check. Reading a TAQ's runs and their frames (`GetExecutions`, `GetExecutionTrace`, `GetAllExecutions`: REST and both MCP families) takes `executions.manage`, as a workflow's sessions take `sessions.manage`; `read` alone is refused, since a frame carries every step's input, output and args. The unified runs log (`service/run.go`, Admin › Sessions) takes `sessions.search` and lists only what each engine's own list would: a workflow's runs with `sessions.manage` on it, a TAQ's with `executions.manage`, deleted ones included, and script runs with `corredor-scripts.search`. The service collects those IDs first and passes them as `RunFilter.Scope`, which the store's union query applies, so paging and the total count only listed rows. A run whose workflow or TAQ no longer exists goes to whoever holds the operation on every one: `rbac.Can` refuses any wildcard resource (always false), so that breadth is asked through `Trace` (`holdsOnEvery`), which leaves user groups out.

### Reaching a unify section as a restricted user

Opening `/workflow/:id/edit` needs the application's `read` and `access`, `applications.search`, `workflows.search`, `triggers.search`, and the workflow's `read` and `execute`. How the application gates a section is in frontend.md (a user granted `read` on one resource still lands on home); without a kind's `*.search` its nodes do not render.

## REST API

- Collection endpoints need the trailing slash (`/system/users/`).
  Not every one: a project is created by `POST /system/projects` without it, and the slashed path is a bare 405 that `api.sh --json` reports as `not_json`. The client's `<op>Endpoint()` in `lib/js/src/api-clients/system.ts` has the exact path.
- Compose updates are `POST` to the resource path and `PUT` is a bare 405; system updates are `PUT`.
- `*Undelete` handlers return `{success:{message:"OK"}}`, not the resource.
- `PUT /system/users/{id}` is optimistically locked: GET, patch and PUT in one go.
- `api.sh` always sends JSON, so multipart uploads take curl with the `/api` prefix and `-F upload=@file`; a tiny synthetic PNG fails `failedToProcessImage` as plain text. Settings attachments are not tracked and stay on disk after delete.
- An error reaches a REST caller (`api.sh`, the webapp) translated from `locale/en/human-server/` (`Accept-Language: en` with JSON), and a missing string shows as the raw key; an MCP tool caller reads the actions file instead. A new error needs its string there too — `api.sh` shows `project.errors.<key>` until it has one. The strings are read when the server starts: after an edit, `make -C server/pkg/locale` and rewrite a `.go` file (a `touch` is not a write) so the watcher restarts it. A value holding `: ` must be quoted, or the server refuses to start (dev-toolkit.md, the dev watcher).
- The OpenAPI documents and Swagger UI are at `/api/docs/`; `/docs/` answers the SPA with 200.
- The server CLI prints to stderr.

## Envoy and provisioning

### Envoy scope is compose-only

Outside compose, `getScopeNodes` is a stub, so a scoped decode reads every row, and `matchup<X>` matches identifiers against every project. `schema.ProjectRefField` is a plain ID that envoy never repoints. Narrow a non-compose decode with explicit `ResourceFilter.Identifiers`. `envoyx.Identifiers` drops `""`, `0` and `"0"`, so an "only these IDs" filter with a bad ID selects everything; carry such filters as `[]uint64`. Envoy YAML cannot build working pages (block refs never resolve — use `pagebuild.py`) or configure auth clients fully (use REST). CLI `import` bypasses the running server's DAL registry until models re-register, and CSV sources import only when the fixture directory is passed.

### Promoting between instances: what matches, what travels

- **Matching**: a compose node finds its namespace by slug first, then by ID. Modules, charts and pages match within that namespace only, fields within their module, and layouts within their page. Handles, slugs and field names match whatever their case, as the store's lookups and unique indexes do, and a case-only match keeps the stored spelling. A matched resource keeps the target's project, tenant and creation stamp, and a module's record model is rebuilt from all its stored fields, not only the imported ones. The YAML export writes the module and chart IDs as `moduleID:`/`chartID:`, which the decoder accepts as aliases of `id:`.
- **Workflows**: the dep graph cannot link an unscoped workflow to a scoped module, so step-argument and trigger-constraint references never resolve there. On export (`automation/envoy/portable_refs.go`) module and namespace IDs become handles. On import, `resolve<Workflow|Trigger>Refs` (the `envoy.store.refResolver` flag) looks each one up in the import, then in the store, and errors unless `allowUnresolved` is set. A workflow's run-as user travels by email (handle when it has none) and is resolved the same way; `ownedBy`, like the audit users, is written only when its user is in the export. A module, chart or page without a handle that a release made elsewhere gave another ID is matched by name (a page by title) among the namespace's handle-less ones; two sharing a name on either side refuse the import, and a rename on staging still duplicates. Prepare runs referenced types first and adds each matched ID to its dependants' references, so a field or record page follows its name-matched module.
- **Workflow matching**: the generated `matchupWorkflows` and `matchupTriggers` search with an empty filter, so they see only enabled, non-sub, undeleted rows, and every project's. Left alone, an import duplicates a disabled workflow under its handle (nothing indexes handles outside a project), updates a project's workflow that holds a file handle, and, triggers matching by ID only, adds a file's triggers again on every import from another instance. `automation/envoy` `WorkflowImport.Settle` runs between `Prepare` and `Encode` and puts each workflow under its own match among the workflows of no project (ID, then handle, any state) or a new ID; `ReplaceTriggers` then soft-deletes an updated workflow's stored triggers the file does not carry (`/workflows/import/run` even when it carries none, `human import` only when it carries some). The store decoder includes disabled triggers, and disabled and sub-workflows asked for by ID; a whole-store export still leaves disabled and sub-workflows out. `DefaultWorkflow.Load` reads only enabled workflows and would leave one an import disabled firing, so the endpoint calls `SyncWorkflows` with what it wrote.
- **Envoy YAML reads a camelCase key only through an alias**: the encoder writes the field's camelCase name (`keepSessions`), the decoder fills the struct by lowercased name (`keepsessions`), and only a field with `envoy: yaml: identKeyAlias` in its `.cue` gets a case for the camelCase spelling. A field without one is written and silently not read back.
- **A step that runs a workflow from the same file**: the generated encoder swaps the step's handle for the parent node's new ID before `resolveWorkflowRefs` runs, and the resolver finds an ID in the import only among node identifiers. `WorkflowImport.Settle` adds each workflow's ID to its node for that; without it a caller and its new sub-workflow in one file refuse the import.
- **The SQLite store has no transactions**: its `Tx` calls the function with the store itself (`TxRetryLimit: -1`), so nothing rolls back in `server/tests/envoy` or any other SQLite-backed test. A roll-back you rely on is proven on Postgres only. `tx != s` inside `store.Tx` tells the two apart.
- **A store may wrap the error its transaction ends with**: Postgres returns `failed to complete transaction: <err>`, so comparing against a sentinel with `==` works on SQLite and fails live. Set a flag before returning it.
- **A store decode adds its filter's identifiers to every node**: `Decode` with `ResourceFilter{Identifiers: …}` merges those identifiers into each node it returns, the nested ones included. Two workflow IDs in one filter make both workflows and every trigger answer to both, and the YAML then files each trigger under the last workflow. Decode one resource per call (`ExportWorkflows`).
- **Agent and chatbot blocks**: agents and chatbots are not envoy resources, and their handles are unique per project, not per instance. The export entry points (`human export`, the console's namespace export) call `compose/envoy.PortablePageBlockRefs`, which writes a handle where `defaultAgentID`, `allowedAgentIDs` and `chatbotIDs` hold an ID; `ImportNodes` calls `ResolvePageBlockRefs`, which looks a handle up among the agents of the project the target namespace belongs to (project 0 outside one) and reports what is missing. Both run on the nodes, outside the codec, because a store-to-store clone (a project branch, a package install) copies its agents after the namespace and remaps the blocks itself. The YAML decoder also puts those references on the page node, and nothing can resolve them in the graph, so `unresolvedRefs` skips the two types.
- **Console import in place**: `compose/service` cannot import `compose/envoy` (the dependency runs the other way), so `ImportCheck` and `ImportRun` take the review as a function, `NamespaceImportOptions.Inspect`, which `compose/rest` fills with `composeEnvoy.ReviewImport`. The session keeps the archive's documents, not its nodes: `envoyRun` rewrites the nodes to the chosen slug and a review prepares them, so every review and run decodes afresh. An update is refused for a namespace that belongs to a project (`human import` refuses it too, after `Prepare`, through `composeEnvoy.ProjectNamespaces`), and without `update` a taken slug is refused as before. Errors reach the client as their `namespace.errors.*` text from `locale/en/human-server`, so a new one needs its line there.
- **Deletions**: envoy never deletes on its own. `envoyx.Service.Prepare` runs the matching half of an encode without writing (an `Encode` of the same graph does not match again), and `compose/envoy.Leftovers` compares the matched IDs with what each updated namespace holds. A kind the import carries none of under a parent is not compared, so a bundle of modules only never lists pages. `ImportNodesReport` returns the list and, with `Prune`, removes it in the import's transaction: modules, pages, layouts and charts are marked deleted, a field is deleted for good, and the DAL models follow. The tests' `cleanup` must truncate page layouts, or a stale layout is exported with its namespace as a bare ID and the next import refuses it.
- **Transactions**: `system/commands.ImportNodes` saves in one `store.Tx`; only Postgres proves its rollback (the SQLite store has no transactions, above).
- **Roles, applications and templates outside a project**: the generated matchups search every project, so `system/commands/import_platform.go` puts each under its match among those of no project (`system/envoy/platform`) between `Prepare` and `Encode`, as `WorkflowImport.Settle` does for workflows, and drops a built-in role (`service.BuiltinRole`). Template handles are unique across the instance, a project's included: one a project holds refuses the import by name. `compose/service` reaches the matcher through `system/envoy/platform`, never `system/envoy`, whose tests import `compose/service`.
- **TAQs outside a project**: a TAQ's triggers, steps and paths are JSON inside the row, so there is no trigger node and no `ReplaceTriggers`: an update writes the file's triggers. The generated matchup is replaced (`customMatchup`) by `automation/envoy.InstanceTAQ`, which looks only among TAQs of no project, and `TAQImport.Settle` runs between `Prepare` and `Encode` to give IDs, keep the credentials the file leaves out (`KeepSecrets`) and point step and trigger values at this instance. The encoder's `resolveNgAutomationRefs` resolves again, so a missing reference refuses either place; on SQLite a check stops before `Encode`, so only `Settle` refuses it there. What a TAQ names is read from `types.NgAutomationStepParamKinds`, the same map the project revision copy uses; a new resource-bound step function goes there. Which step arguments are credentials is `automation/types/step_secrets.go`, shared by workflows, TAQs and project packages: the store decoders strip them (`WithoutSecrets`), so anything exporting through envoy or the package reader leaves them, and an update puts the stored ones back by step ID and function (`KeepSecrets`); a new credential-bearing function argument goes there. An API import registers the workflows and TAQs it wrote with the running server (`syncImportedAutomations` in `system/rest/bundle_import.go`); `human import` runs in its own process, so a running server fires what it wrote only after a restart.
- **Live checks**: a worktree's database is a copy of the primary, so importing a primary export there is a same-instance re-import. To simulate another instance, rename the slug and strip the IDs to seed a "production" copy, then import the renamed bundle with its IDs into it.
- **Running the binary**: `go build ./cmd/human` runs only with `ENVIRONMENT=dev`; without it the locale setup fails.

### IDs past 2^53 in JSON

@Human IDs exceed 2^53, so any decode into `any` or JavaScript rounds them; `rejectUnsafeNumbers` (`pkg/mcpkit/unsafe_numbers.go`) refuses such numbers in tool arguments. `,string` has no effect on a slice — use `id.Uint64s` — and cannot be added to a struct already stored as JSON (shadow `MarshalJSON`, as `pkg/wfexec/frame_json.go`). Decode untyped JSON with `UseNumber`.

### A role taken away stops working on tokens already issued

An access token carries the person's direct roles in its `roles` claim. `setMember` writes each removal into the `data` of every `auth_oa2tokens` row the person holds (`rbacRevokedRoles`, beside the OAuth library's own keys), the per-request token lookup reads it back, and `IdentityFromToken` leaves those roles out; adding the person back takes it off again. Roles through a user group are never in the token; the org tree answers them on every check. A membership written straight to the store (`store.DeleteRoleMember`) skips the record.

### A project role is given only by who holds it, unless they own the project

Adding a project member, taking one away, widening a role's matrix and resetting it to a wider default pass `projectRoleCeiling`: every capability the role gives that it did not before must be one the caller holds on that version. A bypass holder and the project's owners are exempt, since an owner's own matrix leaves out capabilities other roles hold (the Data Protection Officer edits Comply, the owner does not) and an owner appoints them. RBAC `members.manage` on the project alone no longer lets a non-member add people. A unit test calling as `context.Background()` is a non-member; `adminCtx(t)` in `project_member_role_test.go` is an administrator.

A workflow's or TAQ's run-as is checked wherever it starts running again: creating, changing or restoring a trigger on a run-as workflow, enabling one, and restoring either takes impersonate on the run-as user (`trigger.mayRunAs`, `canRunAs`).

### Secret settings read back as a placeholder, and attachments are read by kind

`GET /settings/` and `/settings/{key}` return every `….secret`, `….client-secret` and `auth.external.saml.key` that holds a value as `service.SecretSettingPlaceholder`; `Set` and `BulkSet` drop a write of that placeholder, so a form or tool that saves what it read leaves the secret alone. The service's `FindByPrefix` and `Get` still return the real value: masking is at the REST boundary, and the settings CLI's export depends on that. `GET /attachment/{kind}/{id}`, the one call that issues a file's signed URL, passes `canRead`: settings images and avatars are public, a knowledge file takes read on its knowledge base (`Meta.Labels["knowledgeBaseID"]`), a chatbot file read on its chatbot, and anything else belongs to its `OwnerID`, or to whoever manages settings. A test file with no owner and a made-up kind is refused.

### Data sources and database imports read their credentials masked; a save puts them back

Every data source and database import (DML) connection a caller reads has its params passed through `types.MaskConnectionParams`: the password before a DSN's or URL's host and every credential passed as `key=value` (query, keyword DSN, `;Password=`) become `xxxxx`, and the auth params named in `connectionSecretAuthParams` become `********`, the OAuth `accessToken`/`refreshToken` the credential registry writes there included. A data source's save runs `UnmaskConnectionParams` against the stored row, piece by piece, so the editor's JSON round-trips and a changed host keeps the masked password; a mask with nothing stored behind it is saved as typed. The action log keeps the masked state, so a changed credential leaves no trace in its delta. The DAL itself and `DmlConnectionSvc.Allowed` hold the raw params: mask on the copy returned (`proc` swaps in a masked `Config.DAL`), never in place, since the registered connection shares the params map. A new credential-bearing auth param goes in `connectionSecretAuthParams`, a new DSN key in `dsnSecretParam`.

### A data source leaves envoy without its credentials and an import over it keeps them

The store decoder masks every data source it reads (`extendedDalConnectionDecoder` → `DalConnection.WithoutSecrets`), so any export that includes one writes `xxxxx`/`********` where its credentials were. No shipped export picks data sources today, and a module's YAML drops its `DAL.ConnectionID`. On import a data source that replaces a stored one gets its masked pieces back from the stored row (`keepSecrets: true` in `dal_connection.cue` → `keepDalConnectionSecrets` in the generated replace branch); a new one is saved with the mask as its password, to be entered on the instance. The codegen flag `envoy.store.keepSecrets` is the hook for any other credential-bearing kind; workflows and TAQs keep theirs in their own transfer code instead.

### A provisioned setting's value may be a map, and decode errors are swallowed

`settings:` in provision YAML takes scalars, lists and maps (`ui.topbar: {showSearch: true}`); a map that has a `name` key is read as the setting spelled out (`name`, `value`) instead. The generated decoder appends whatever nodes a custom handler returned and drops its error (`system/envoy/yaml_decode.gen.go`, the `default:` branch returns nil), so a setting that fails to decode is simply absent after a clean-looking import — pin a provisioned default with a test like `TestProvisionEnablesSearch`.

### Provisioning never corrects an existing install

A full import runs only on a store with zero RBAC rules. `provisionPartialBase` re-imports `000_base` only when a `baseMarkers` entry is missing, `002_templates` comes back only when a `templateMarkers` handle is missing (a new system template needs its handle there), every import uses `OnConflictSkip`, and a listed directory that is missing is logged as an error and skipped while the later ones still import. Only `contextRoleTypes` fills new resource types into existing roles. A change to an existing install's rules, rows or roles needs a migration or a widened gate.

A worktree's database is such an install, so it proves a new marker live. The re-import's "base config carries … re-importing it" line is logged at info, which the dev server's log does not show, so the rules are the evidence. Revoke them (`PATCH /system/permissions/<roleID>/rules` with `access: inherit`), restart without the marker and see they stay gone, then restart with it and see them back.

### `/version` answers before the store upgrade finishes

The listener is up while a first boot on an old database is still migrating, so a script that waits for `/version` and then stops the server kills the upgrade ("could not upgrade primary store: context canceled"); wait for `/healthcheck`. Provisioning reads `provision/*` relative to the working directory, so a server started anywhere but `server/` (or `/human` in the image) silently imports nothing. For a Corteza database, `corteza auth jwt` prints the token on stderr and bakes the user's roles in at mint time, so mint after role changes.

### Project packages: a project version as a document

`system/service/project_package.go` exports one version of a project as JSON and installs it as a draft: a project of its own, or with a project ID the next draft version of that project's chain. Envoy is not involved outside the namespace: the package is loaded into an in-memory SQLite store of its own (`newPackageStore`, a named `file:` DSN, since the plain in-memory DSN is one shared database) and the draft is built by `buildDraft`, the same code a revision branch runs, with `draftSpec.src` naming the store the parent is read from. So anything `cloneProjectResources` learns to copy travels in a package once it has an entry in `packageKinds` (`project_package_kinds.go`).

- A kind in `packageKinds` is read with the project's rows, written as JSON by its own `json` tags and created in the package store. A field tagged `json:"-"` does not survive: a module field's `Place` is restored from its position, an AI system entry gets a new ID.
- What stays behind is decided by field name in `packageRefs.walk`: `OwnerID`, `OwnedBy`, `RunAs`, `AssigneeID`, `DpoUserID` are users (found by email on install, else the installer; `RunAs` is cleared instead), `LLMProviderID` is found by handle or chosen in the request, `ClientID`/`AuthClientID` and the audit users are zeroed. A new user-reference field under another name is carried as a raw ID until it is added there.
- Connectors have per-instance IDs. A package names each by handle (`requires.connectors`), install resolves it, rewrites `conn_{id}_` in every resource and replaces the connection's snapshot; a connector or provider the instance lacks refuses the install before anything is written.
- Credentials: `CredentialParams()` reads the connector snapshot on the row; a connection without one has every param value blanked.
- `tests/compose/project_package_test.go` is the only test through the real namespace clone; the `system/service` tests use a cloner that copies modules alone.

## Settings

Writes (`PATCH /settings/`) use the kebab `kv:` name (`ui.main-logo`), reads (`/settings/current`, `$Settings.get`) the camel `json:` name (`ui.mainLogo`); a write under the read name stores a row nothing decodes and reports success.

Code snippets and the theme's custom CSS reach a page as `/code-snippets.js` and `/custom.css`, read from `CurrentSettings` on every request. Dev runs with `HTTP_WEBAPP_ENABLED=false`, so the server mounts only those two at its root (`webapp.MountSiteAssets`) for vite's proxy to fetch; `config.js` is vite's own `public/config.js`. Snippets come in on the next page load, not on a hot reload.

## Connector library

- A library connector's text (names, descriptions, operations, triggers) is not in this repo: `APPSTORE_URL` serves it from `human-appstore-api`, whose `catalog/` (e.g. `catalog/google/gmail/query-find-email.md`, the JSON block's `meta.description`) is embedded in the binary. A change goes live only by redeploying that service (its `DEPLOY.md`); there is no fetch or webhook. An installed connector then shows Update available and takes the new text only on Update (resync). Locally, `dev/agent/connector.sh appstore up`, `point` and `resync` put a worktree on the checkout's catalog.
- A connector operation is tested by `configured_connection_operation_test.go`: it loads the app store's served definition from `testdata/connectors/` (refreshed by `connector.sh snapshot`), runs it through `operationToFunction` and the Google wrapper, and `fakeGoogle` records every request at its real Google URL through `google.Transport`. A request with no reply queued fails the test. A connector's `conn_` functions exist only in the TAQ construct library, so a workflow step naming one is an unknown function; `connector.sh run` uses a manual TAQ.
- An Update (resync) takes only what `applyCatalogRefresh` lists from the app store: operations, resources, auth options, `service.probe` and `meta.setup`. Any other `service` field the catalog changes (`baseURL`, `params`) stays as it was installed, and `catalogDiffers` must list the same fields, or no Update is offered.
- The Google wrapper answers a non-2xx with a nil body and the response JSON inside `err` (`google API returned 403: {…}`); the REST runner returns the body with a nil error. A caller that reads Google's message reads it from `err`, as `checkProbe` does.
- The primary's `APPSTORE_URL` is the remote app store, so the primary's connectors show only what that deploy serves: no setup text (`meta.setup` null) and no check probes until it is redeployed. A worktree after `connector.sh point` reads the local catalog.
- A connector operation's request is built in two passes the catalog depends on. A `path` may be a full `https://` URL (Drive's `googleapis.com/upload` host), and the Google wrapper sends it only when it is on the connection's base host; a catalog `Content-Type` header replaces the wrapper's default rather than joining it. An optional `{{field}}` with no default that is missing or `""` is dropped from a JSON body, or from the JSON parts of a `multipart/*` body, together with an array that dropping emptied; elsewhere it resolves to `""`. A query parameter that is one `{{field}}` alone is left out when the field is missing or blank, whatever its placeholder says (Calendar Find Events' Text, From, To); a parameter mixing text and placeholders keeps the old rule. Calendar operations give a `timeMin`/`timeMax` with no UTC offset (the date-time picker's wall-clock value) the `timeZone` input's offset, UTC when empty, since `events.list` refuses a time without one. A `text/*`, XML or RTF reply becomes the outputs `content` and `contentType` (a leading byte-order mark dropped), any other non-JSON reply is an error. An output selector may hold `{{input}}` in a filter value (`items[title={{title}}]`, matched without regard to case). So may a step's `responseMap` path, whose values later steps read as `{{name}}` and a `when` compares (`"equals": ""` runs the step only when nothing was mapped: find-or-create). An output selector starting at `$name` reads such a mapped value instead of the last response, and a Boolean one is true when the value is there (the `found` flag). Sign in with Google from a worktree also needs `connection.oauth.redirect-url` on the worktree's own API port: the cloned DB keeps the primary's 1043, and the callback then lands on the primary with `no pending oauth2 connection`.
- A connector event is polled or pushed. One whose webhook declares `poll.list` is dispatched by the poll loop (`connector_poll.go`) and gets no gateway route; only a pushed one gets a route at enable (`webhookRoutes`). That route carries `eventDispatch` and no `webhookAuth`, so the gateway answers it 401 and logs `webhook route has no webhookAuth filter` at every load until the filter is added by hand: the connector definition has no field to declare webhook auth. A gateway filter stops the chain only by returning an error; one that writes a response and returns `nil` lets the next filter run.
- A Sheets operation (`configured_connection_sheets.go`) reads a values response as rows through the output selector `$rows`: every row below row 1, blank rows left out, each `{rowNumber, values, row}` with the cells padded to the headings and keyed by heading (a blank or repeated one by its column letter, counted from the range's first column). The headings are a step's mapped `headings` (Get rows reads `1:1` first, since its range may leave out row 1), else the response's own row 1. `$rows[{{column}}={{value}}]` is the first row whose cell under that heading, else that column letter, equals the value ignoring case and outer spaces, and may fill both sides from inputs, unlike other filters. A step's `when` takes `not`. Before the steps the engine sets `rowIndex` (rowNumber − 1, refusing a number below 1), looks up `sheetId` from `sheetName` only when a step that runs sends `{{sheetId}}` (so an append reads no tabs), and sends the blank cells of a `values` input marked `meta.blankCells: keep` as `null`, which `values.update` skips. An operation input named `range` is taken for the append target tab by `injectDiscoveredOptions` and drawn as a tab Select, so Get rows calls its input `cellRange`. Every Sheets operation with `sheetName` gets the tab picker, and one with an aggregate `values` the grid, whose runtime value is rebuilt from one argument per cell (`r<row>c<col>`): a whole `values` argument arrives empty. `connector.sh run` sends it that way, types each argument from the live definition and makes its TAQ in the connection's project, since a project's connection runs only there.
- A cursor-mode poll (`connector_poll.go`) reads its cursor off the last page that has one, since Google gives a sync token (Calendar `nextSyncToken`) only with the last page, and its baseline follows pages too. A `seed` call takes the baseline when the list call's cursor placeholder must not go out empty: an empty `{{cursor}}` query value is still sent (`syncToken=`). A 404 or 410 from the list call reseeds without firing. `poll.since` tells new from changed when the provider doesn't: the engine keeps the newest `track` time it has listed (`pollWatermark:<key>` beside `pollCursor:<key>` in the configured connection's discovery) and keeps an item whose `field` time is after it (`keep: newer`) or not (`older`), and whose `changed` time, when given, is after it (Drive's File Updated: an old file whose `modifiedTime` moved, so a view or a share fires nothing). A baseline that lists no items (an empty calendar, Drive's `startPageToken` seed) takes the time in Google's `Date` header as its watermark, else the server's clock. `poll.filter` nests: its own `field` test, every `all` and at least one `any`; a Boolean field matches `contains: "true"`/`"false"`. A polled event carries `""` for a payload field its item lacks, so a trigger constrained on that field does not match (a pushed event's missing field still matches). A trigger is polled once per scope, so each trigger keeps its own cursor and makes its own list call every minute; a poll with no scope placeholder (Drive) runs for every active configured connection whether or not a trigger uses it.
- A snapshot-mode poll (`cursorMode: snapshot`; Sheets, Google Tasks) reads every page of the list each pass and diffs it against the previous pass's snapshot (`pollSnapshot:<key>` in the configured connection's discovery): `emit` added, changed or removed, a removed item firing with its body from the snapshot. The first pass only takes the snapshot, and a failed page fails the pass, so items on an unread page never look removed. Without `compare` any difference in an item counts as a change; Google Tasks renumbers every sibling's `position` when a task is added or moved and leaves their `updated` alone, so Tasks compares on `updated` (tasks) and `title` (lists). Tasks needs `showHidden=true`: a task ticked off in the Tasks app is hidden, and a list call without it would make it look deleted. A snapshot that did not change is not written back. A Tasks connection's discovery keeps `tasklists`, the picker for `tasklistId`.
- A positional list (a snapshot without `key`, or `cursorMode: count`: Sheets rows) fires each item with its 1-based position and the list's first item, read by the payload selectors `$position` and `$byHeading` (cells keyed by the heading row, a blank or repeated heading by its column letter); `$item` is the whole item on any poll. An empty item counts as no item: Google lists a cleared row above the last filled one as `[]`, which fires as removed (Values Cleared, with its old cells) and not as changed, and a blank row that appears or drops off the bottom fires nothing. Positions are the keys, so a row deleted mid-sheet fires Values Updated for every row below it, and a row typed cell by cell across a poll fires Row Added with its first cells and Values Updated for the rest. An event var holding a Go `int` reaches the TAQ typed `Any` (`expr.Typify` knows `int64`, not `int`).
- A connector's trigger forms are registered from the definition the caller hands `registerWebhookTriggers`. A configured connection's embedded `Connection` is a copy from when it was saved and an Update (resync) does not touch it, so every caller swaps in the live definition (`loadConnection`) first, as startup does; a stale copy puts the old payload fields back in the form until the next restart. The discovery a picker reads is the configured connection's: Drive keeps `folders` (My Drive first), and Refresh on the connection re-registers the triggers too. A TAQ trigger's constraint values are `{"@type": …, "@value": …}`; `value` without the `@` is dropped and the form shows the field empty.
- A delegated-OAuth credential (Google) keeps its token URL in its `meta` (`tokenURL`), saved at connect; one without it asks `connection.oauth.apps.<handle>.token-url`, then the appstore, once, and saves the answer. So an appstore outage stops only credentials that never got a URL, and an update through the credentials API wipes `meta` until the next lookup. The poll logs `connector poll: connection skipped` once per connection with the cause, then backs off; the old `credential not found` line means the credential never loaded, not that it expired.
- A `mime_build` step (Gmail) resolves each field with a missing placeholder as empty, and writes its `headers` (`Cc`, `Bcc`) in name order, without line breaks, with a non-ASCII Subject RFC 2047 encoded. Its `reply` block (`headers`: the variable holding the original's `payload.headers`, mapped by an earlier step's `responseMap`; `all`; `me`: the account's address, from `users/me/profile`) fills To, Cc, Subject, In-Reply-To and References (`configured_connection_gmail.go`). An `http` step with no `bodyTemplate` on POST, PUT or PATCH sends the operation's inputs as its JSON body, so an action Google wants bodiless (Gmail `trash`) carries `bodyTemplate` `{}`. An input named `labelId` on Gmail is the label picker (discovery `labels`, filled by Refresh), and a name in it, any case, is turned into the label's ID before the steps run.
- A live Gmail check needs only the test account: a message sent to its own `+tag` addresses lands in its inbox with `SENT` and fires Email Received, and its reply goes to the original's To because the original is the account's own.
- A `mime_build` step with `html` sends multipart/alternative, a quoted-printable text part (the `body`, else `htmlToText` of the HTML) then the HTML; without `html` it stays one text/plain part, and an empty body is sent empty (Create Draft allows one). Quoted-printable writes text line breaks as CRLF, so a test decoding the text part compares after folding `\r\n`. A Gmail body is read through the selectors `$bodyText` and `$bodyHtml` (`configured_connection_gmail.go`, in operation outputs and poll payloads alike) off a `format=full` message: the first text/plain and text/html parts, nested multiparts walked, parts with a filename or an `attachmentId` and attached `message/rfc822` skipped, base64url padded or not, bytes that are not UTF-8 dropped; without a text part the text is the HTML's. The lint refuses either selector on a message not read with `format=full`.
- The poll loop backs a configured connection off for up to 15 minutes after its runner fails (`pollHealth`), as it does before an OAuth sign-in. After signing in, the next poll can be that far away and nothing is logged: restart the worktree (`worktree.sh down`/`up`; touching a `.go` file did not restart it). The poll state lives in the configured connection's `config.discovery` (`pollCursor:<event>`), which the API leaves out, so read it from the database.
- `GET /system/configured-connections/?incTotal=true` returns no `filter.total`, so a configured-connections pager reads "No connections" beside its rows.

## Codegen

`make codegen` runs `cue eval` over `codegen/assets/templates/` and regenerates the whole tree (`system/*.cue` feeds it); `make codegen-legacy` builds REST handlers, actions, expression types and events from `rest.yaml`/`*_actions.yaml`; `lib/js` codegen produces the API clients. Keep an unrelated change codegen produces rather than reverting it by hand.

- The rdbms aux `db:` tag uses the attribute key, not `storeIdent`; name the attribute after the column.
- `precision: 0` is falsy and omitted.
- The service constructor lives in the hand-written companion file; hand code never goes in `.gen.go`.
- Generated `Update` copies every field, zeroing omitted ones; guard with `service.omitUpdateFields`. The copy runs after `onUpdate`, so a field `onUpdate` sets on `res` is overwritten unless it is omitted; `UpdatedBy` is the exception, set on `upd` so the copy applies it.
- `store/tests/all_test.go` calls a hand-written `test<Resources>` per resource; a missing one stops the package compiling.
- Expr types need hand-written `CastTo<Type>` and `Clone()`. A create event carries a nil old resource and a workflow clones every scope variable into its frames, so `CastTo<Type>` turns a nil pointer into an empty value (`CastToComposePage`); a value-receiver `Clone` on nil panics the whole server.
- Never `cue fmt` `server/app/options/*.cue`; `defaultGoExpr: ""` is a no-op.
- CUE does not short-circuit `&&`: reading `attr.dal.type` when `dal` is optional fails to compile even behind `attr.dal != _|_ &&`. Guard with a separate `if`, as `codegen/server.options.cue` does, or pick with `[ if attr.dal != _|_ { attr.dal.type }, "" ][0]`.
- `resource_schema.gen.json` comes out reordered each run and holds duplicate `"-"` keys: add the new line by text and compare with `jq -S`, never a JSON load and dump.
- A `required` flag in `rest.yaml` is enforced only by the generated JS client; the Go parser accepts the absence.
- A `rest.yaml` parameter named after a JS reserved word (`default`, `delete`, `new`…) generates a destructuring `const { default } = a` in `lib/js/src/api-clients/*.ts`, and `lib` codegen fails in prettier with `':' expected`; name it `defaultProvider`-style instead.
- A sort key the table does not hold (a role's member count) is a model attribute with `sortableExpr: {expr: <key>}`: the SQL lives in `rdbms/sortable_expr.go`'s registry and gets the query's filter, and paging needs a hand-written `fill<Resource>SortValues` setting the struct field for the cursor. `store: false` attributes are exported by envoy unless `envoy: {yaml: {omitEncoder: true}}`.
- A `Text` model attribute's `default` never reaches the generated model (`codegen/server.dal_models.cue` emits `hasDefault` for ID, Ref, Number, Boolean, Enum and JSON only), so its column is `NOT NULL` with no default. An upgrade fix adding one to a table that has rows builds its own attribute with `dal.TypeText{HasDefault: true}`, or the upgrade fails on the existing rows.
- A JSON column whose type is a def from another resource's cue file gets `Scan`/`Value` generated twice, once per resource, and the build fails on duplicate methods. The resource that borrows the type lists it in `types.jsonTypesSkip` (`project_monitoring_rule.cue` borrows `ProjectMonitoringRuleFiringMatch`).
- A `store: {extendedRefDecoder: true}` envoy flag makes the generated decoder call a hand-written `decode<Resource>Refs`; drop the flag along with the function.
- `id.ID.Value()`, `id.ID.String()` and `id.StringifySlice` return JSON-quoted strings (`"\"123\""`), fit for logs and JSON only; a filter built from them matches nothing on SQLite and fails the query on PostgreSQL. Use `id.String(i.Num())`.

### An update's action-log diff starts from the row the wrapper loaded

The generated `Update` clones `old` straight after `load<X>`, before a hand-written `onUpdate` loads anything else, so state loaded there (a module's fields) is missing from the "before" side and reads as new. `onUpdate` hands the full state over with `aProps.setBefore(...)`. Lists are diffed by position (`fields.1.label`); a type that implements `actionlog.DiffStater` is diffed in its own shape instead (`Module.DiffState` keys fields by name), and its `old_state` is stored in that shape too, so `DiffState` is also where a field is kept out of the log (`AiConversation.DiffState` keeps a message count, not the messages).

### The generated wrapper records the action; a hook that records too logs it twice

Each generated service method calls `recordAction` once. A hand-written hook that reaches an older helper which records the same action itself (`page.updater`, `pageLayout.updater`) passes `nil` as the action, or every call lands in the log twice. A hook taking `_ *xActionProps` sets no props, so its message keeps the raw `{{x}}`: name the parameter and call `aProps.setX(...)`. A failure's severity is the error's own (`severity:` in `*_actions.yaml`, else `defaultErrorSeverity`), carried on the error under `<service>SeverityMetaKey{}`: another service's error passed through (a tool call's) keeps none of its own and logs at the default.

### An action that causes others reserves its ID before they run

The action log links an entry to its cause through `trace_id` and `rel_parent_action`, carried on the context. A cause is recorded after its effects (the wrapper records once the method returns), so a method whose work triggers more calls `ctx = aProps.begin(ctx)` before that work: the reserved ID becomes the parent of everything recorded with the returned context, and the entry's own ID and timestamp. One `begin` per `recordAction`, or two entries share a primary key. A REST record write reaches the service through `record.Bulk`, not `Create`/`Update`. A run started on `context.Background()` (TAQ `processQueue`, workflow `newExecSession`) copies the trace and parent across, or its entries start traces of their own, and marks the origin `automation`; the production policy drops Info entries whatever their origin.

### The request scope is not where a project is named for the log

`scope.SetScopeToContext` with a `ProjectID` switches on `scope.RequireCapability`, and nothing fills the capabilities: every generated `checkScope` on that context refuses, and the TAQ engine lookup keyed by the scope fails. To attribute log entries to a project, use `actionlog.WithProject`; it grants and restricts nothing.

### An action-log listener runs inside the write, before the policy

`actionlog.Listen` registers a function that `Record` calls synchronously, on the goroutine of the request that logged the action, before the policy decides whether the entry is stored: a listener sees entries the log never keeps (production drops Info), and a slow one slows every write. Filter in the listener and hand the rest to a worker (`monitoringEvaluator.Listen`). The event key, `compose:record.update`, is `Action.Event`, set by the generated `*_actions.gen.go`; it is `json:"-"`, so an entry read back from the store has none.

### A logged action's resource and project come from the service's own prop only

The generated `ToAction` takes `Resource` and `ResourceProjectID` from the props field named after the service (`record` for the record service) and from nothing else: an action whose props hold only a `filter`, `module` or `namespace` logs the bare type (`compose:record`) with no project, so no monitoring rule step ever matches it and a per-project log filter misses it. Module-wide record actions (search, report, export, import) pass `moduleRecords(m)`, the module's record path with no record ID (`…/record/<ns>/<module>/*`) in the module's project.

## Tests

- Integration suites under `server/tests/` truncate tables between tests and use in-memory SQLite unless `INTEGRATION_DSN` is set (then `go test -p 1`). Run with `LOCALE_DEVELOPMENT_MODE=true LOCALE_PATH=<repo>/locale`; a primary can hide a bad `LOCALE_PATH` with a gitignored `pkg/locale/src/en/`, so a suite green there can fail in a worktree with `could not find en in loaded languages`. With no locale loaded, `AssertError` compares the translation key.
- Integration suites never run activation, so `helpers.NewIntegrationTestApp` loads an empty org tree in its place; and `tests/system/user_group_test.go` truncates user groups, taking the provisioned `default-root` with it. A test that creates a user calls `h.defaultUserGroup()` first, or the create is refused with `noDefaultUserGroup`.
- The store suites in `server/store/tests` skip every test, green, when no DSN is set. Run them with `RDBMS_SQLITE_DSN='sqlite3://file:storetests?mode=memory&cache=shared' go test ./store/tests/ -run Test_RDBMS_SQLITE` and check with `-v` that it ran; a new store test that has never failed may never have run.
- `go build ./...` never compiles `_test.go`; `go vet ./...` finds test-only breaks after a rename.
- A workflow run's stacktrace comes back only when the exec asks for it (`WorkflowExecParams{Trace: true}`); `trace:` in scenario YAML is ignored. A traced trace is never stored: `LookupByID` reads it from memory for 30 min after the run ends (`traceRetention`), and the session row's `stacktrace` stays null. Only an untraced failed run stores frames.
- A response body read after its request context is cancelled fails only over HTTP/1.1 and only past the ~4 KB the transport has buffered; HTTP/2 hands over whatever already arrived, so a fast HTTPS endpoint (Wikimedia) reads fine locally and fails from a slower link. Reproduce against a local HTTP/1.1 server that holds the rest of the body back until the client has had time to cancel (`TestHttpRequestMaker`).
- This WSL2 clock steps back ~1.5 s every 30 s; time-based failures in 30 s bursts are the clock.
- `xss.RichText` decodes entities in text but keeps `<` escaped, so no depth of encoding becomes markup (`TestRichTextNeverTurnsTextIntoMarkup`). Probe a sanitiser with the payload encoded once through six times, read back through write, read and list.
- Federation needs two processes (`make test.federation-e2e`, `HUMAN_FEDERATION_E2E=1`); the origin's `federation` role needs `records.search` and field `record.value.read` per exposed module, or records sync empty without an error.
- Federation services initialise after the MCP registry is built and only with `FEDERATION_ENABLED`: an MCP handler reads `fedService.Default*` at call time. `hmcp.Available` hides a tool from listings but `ExecuteTool` still runs it, so the handler nil-checks too.
- With `FEDERATION_ENABLED=false` (the dev default, `server/.env`) the `/federation/*` REST routes are not mounted, and a request to one answers with the webapp's HTML, not a 404. Set the flag and restart to call them.
- The federation node search ignores `status` (the generated store filter only knows deleted and query), and a pairing link always says `https` — on plain-http dev servers pass the node's `baseURL` when pairing.
- `Store.Upgrade` runs `fixesPre`, then creates every table and every missing model index, then `fixesPost`. A model index on a column a fix adds to an existing table fails the whole upgrade unless that `addColumn` fix is in `fixesPre`; MySQL skips indexes with a `predicate` altogether and leaves uniqueness to the generated `constraintCheck` lookup.
- `auth.ServiceUser()` is nil in a unit test until `auth.SetSystemUsers` registers one (`system/service/connection_install_test.go`), and `auth.GetIdentityFromContext` panics on a context carrying that nil user. A test that drives code running "as the service user" registers it first.

### A new kind's service is generated only with a `store` block

`make codegen` writes `<comp>/service/<kind>.gen.go` for a resource only when its cue declares both `service: {…}` and `store: {…}` (`codegen/server.service.cue`: `if res.service != _|_ if res.store != _|_`). A kind copied from a sibling without the `store.api.lookups` block compiles its types, REST and actions, then fails the build with `undefined: <kind>` in `service.go` and `access_control.gen.go`; nothing in the codegen output says why.

### Action log meta keeps integers as strings

`actionlog.Meta.Set` stores every int and uint as its decimal string (`pkg/actionlog/types.go`), so a number logged as a prop (`events`, `firingID`) reads back from the store as `"3"`, never `int64` or `float64`. A reader that type-switches on numbers sees 0; parse the string (`metaID`/`metaInt` in `system/service/project_request_timeline.go`). A test against a fake recorder keeps the original types and hides this; run it through `actionlog.NewService` over the test store.

### Anything a rule's filing logs is of origin `project/monitoring`

`fileMonitoringActions` runs under `actionlog.RequestOrigin_Monitoring`, and the monitoring evaluator skips that origin. Without it, a rule watching `system:project-request.create` with a filing action fed itself (1325 requests in 20 s on a dev stack). Code that files or logs on a rule's behalf from elsewhere must carry the same origin.

### A workflow's run entry carries no project

`recordWorkflowRun` and `recordNgAutomationRun` log the `automation:workflow` / `automation:ng-automation` `run` entry with no project and no ID in its resource; the workflow or TAQ is only in its meta (`workflowID`/`sessionID`, `automationID`/`executionID`). A project workflow's steps carry the project, through `projectrun`. A query by `RootProjectID` therefore finds a run's steps but never its end; reach the run through its `trace_id` (the evidence's related runs do: `project_monitoring_rule_related.go`). The newest entries come first from the store.

### A suspended workflow session dies with the server

Sessions waiting on a `delay` step or a prompt live in memory (`session.resumeAll` is a `@todo`), so a devwatch rebuild in the middle of a delay drops the run without a `run` entry and leaves its row at status 2. To test a delayed workflow on a dev stack, make no Go edits until it has ended.

### `.env` does not set the log level

`cmd/human/main.go` calls `logger.Init()` before `--env-file` is loaded, so `LOG_LEVEL` and `HTTP_SERVER_WEB_CONSOLE_ENABLED` from `server/.env` never reach the logger: `build/dev.log` holds only warn and above, and `/console/server-log-feed.json` stays `[]`. To see an info or debug line, export the variable in the shell that starts the server, or assert it in a Go test with `zaptest/observer`.

### A Corredor run's log lines come back in gRPC trailer metadata

Corredor answers `Exec` with the script's `ctx.log` lines and, on a throw, its stack as `log` and `stack` trailer metadata; the result is in the body only on success. `pkg/corredor` reads both from `grpc.Trailer`, so a change to how Corredor raises errors (`HandleException` in `corredor/src/grpc-server/errors.ts`) can silently drop them again. The Node gRPC client folds a repeated metadata key into one comma-joined value, so a test in `corredor/` that reads the trailer back compares the joined string, while Go's `metadata.MD` keeps the lines apart.

### A manual record script sees only the values the caller sends

`record.TriggerScript` (`POST …/record/{recordID}/trigger`) loads the record and then replaces its values with the request's (`r.Values = values.Sanitizer().Run(m, rvs, nil)`), because a page button sends the form as it stands. A caller that sends no values hands the script an empty record, with no error. Anything firing a record script outside the webapp sends the stored values itself, as `system_script_exec` does.

### A filter that hides `true` by default needs a store filter of its own

The cue `byFalseState` filter (`stateFalseComparison`) reads its zero value, `StateExcluded`, as "only the rows where the column is true", so on a flag like `test` every default search would see tests only. `ProjectRequestFilter.Test` is a hand-written `filter.State` instead, applied by `f.ProjectRequest` in `store/adapters/rdbms/filter.go` `DefaultFilters`: excluded → `test IS FALSE`, exclusive → `test IS TRUE`, inclusive → both. Every search that must see tests (numbering, the cascade, clearing on publish) sets it.

### devwatch runs an upgrade fix the moment it compiles

The dev server rebuilds and restarts on every Go save, and every start runs all of `upgrade_fixes.go` against the worktree's database. A fix guarded by its own column (`addColumnExists`, returning when the column existed) does its backfill only on the start that adds the column: saved half-written (the column added, the backfill not yet there), it adds the column and is a no-op from then on. Write a fix whole before saving it; to rerun one, drop its column and restart.

### `LOCALE_DEVELOPMENT_MODE` reparses on a file fingerprint

With the flag on, every request compares a fingerprint of the files under `LOCALE_PATH` (count, total size, newest mtime) and reparses all languages under the locale service's write lock only when it changed. A burst of requests right after a locale edit queues once behind that lock; an edit that keeps a file's size and mtime (a `touch -r` restore) is not picked up until the next real change or a restart.

### Batch extras on list endpoints

`projectList` takes `incMembers` (each chain's members, a revision the root's) and `incLastAction` (newest action-log time per chain, only for a caller with `action-log.read`; others get no time, not an error); `roleList` takes `incMembers` (`memberIDs`, users and groups, as `roleMemberList` answers). Each is one grouped query, so a list screen reads them off its rows rather than calling per row. An empty list is omitted from the row (`omitempty`), so read `members || []`.

### A jsonpath filter answers a nested array

In the `tests/system` apitest assertions, `$.response.set[?(@.id=="1")].list` yields `[[…]]`, so `jsonpath.Contains` of one element fails while the data is right. Flatten first: `…list[*]` for values, `…list[*].field` for objects (a partial map does not match an element with more keys).

### Some component searches are denied to `authenticated`

`provision/000_base/system_access_control.yaml` ends in a `deny:` block that takes back `auth-clients.search`, `users.search` and `roles.search` from every logged-in user, so a project kind built on one of them cannot copy the "authenticated may search, each result filtered by read" pattern the other project kinds use: the deny wins for members too. Project auth clients admit the search in the service instead (`CanReadInProject` on the filter's project, `system/service/auth_client.go` Search) and keep the per-client read check.

### Every grant to `authenticated` is pinned by a test

`system/envoy/provision_baseline_test.go` (`TestProvisionBaseAccessControl`) decodes `system_access_control.yaml` and fails on any rule granted to `authenticated` it does not list. A new project kind's `project-<kind>s.search` grant goes into its list of project searches in the same change.

### An API error's words depend on the caller

A service error reaches a REST caller with its string from `locale/en/human-server/system/<x>.yaml`, and an MCP tool caller with the `message:` of its entry in `system/service/<x>_actions.yaml` behind the operation (`agent lookup failed: agent not found`). The two files word the same key differently. A check or test matching on an error's text takes its words from the file its caller reads.

### A label write only happens when the stored side was loaded

A service writes labels with `if label.Changed(res.Labels, upd.Labels) { label.Update(...) }`, and `label.Update` deletes every stored key the update does not carry. When `res` comes from a bare `load<X>` its labels are nil, so a clear (`{}`) compares equal and is dropped, and a `*res = *upd` in `onUpdate` makes the two sides one map, so nothing is ever written. A service loads `res` labels before the compare only when `upd.Labels != nil` (a REST update that omits labels must not wipe them); a lookup that skips `label.Load` returns a resource whose update then cannot see what it is replacing. MCP tools set labels through `system/agentic/labelargs`, which reads a stored resource's labels from the store to keep its bookkeeping keys (`human/…`, `installedByProject`) whatever the lookup loaded.

### Dropping `plain` from the OAuth server's PKCE methods breaks every login

go-oauth2's `ValidationAuthorizeRequest` defaults a missing `code_challenge_method` to `plain` even when no `code_challenge` is sent, then checks it against `AllowedCodeChallengeMethods`. Without `plain` in that list every authorize request without PKCE — the webapp's own login — fails with `invalid_request` (rendered as a 500). PKCE is held to S256 by `oauth2.CheckCodeChallengeMethod`, called in `auth/handlers/handle_oauth2.go` before the library sees the request; `plain` stays in the library's list.

### A chain's root row stores no root, and the service tests share one SQLite

A project chain's root row holds `root_project_id` NULL (Go reads 0), so `root_project_id NOT IN (subquery)` is never true for it and a `COALESCE(NULLIF(root_project_id, 0), id)` key matched rows it should not under SQLite; the `liveOrHead` list filter (`store/adapters/rdbms/filter.go`) uses a correlated `NOT EXISTS` on plain columns instead. The project service tests (`newTestProjectRevisionService`) all write into one in-memory SQLite, and a plain `SearchProjects` there is paged, so a list test filters by its own `ProjectID`s. `svc.DeleteByID` on a draft made with the fake namespace cloner also deletes its parent (they share the namespace); a test discarding a draft sets `DeletedAt` and calls `store.UpdateProject`.

### A user group without a parent becomes the org root, and role members mix users and groups

On activation the org tree (`pkg/rbac`) takes a user group whose `Config.Paths` is empty for its root, so a group created bare replaces the real root group; a project's group is placed under `rootUserGroup` by `placeProjectGroup` (`system/service/user_group.go`). In `tests/system` `rootUserGroup` is 0, so a group created with an explicit path there fails `invalidSelfID`; create it without a config. A person is in exactly one group (`User.UserGroupID`), so adding them to a group moves them out of the one they were in; a project group refuses anyone in an organisation group (`checkProjectMember`). `role_member.resource` holds both `corteza::system:user/<id>` and `corteza::system:user-group/<id>`: a member list that strips the prefix with `rbac.ResourceID` without checking it returns group IDs as user IDs. `RoleService.MembersOf` returns them apart.

## Deleting a setting row can leave `/settings/current` on the old value

`PATCH /system/settings/` with an entry that has no `value` deletes the row, but the in-memory current settings can keep what it held: after deleting `compose.ui.record-toolbar` and `compose.ui.sidebar` rows, `GET /system/settings/current` still returned the deleted flags, and the webapp acted on them. To turn a setting back off in a live check, write the off value (`{"hideNew": false}`), as the admin forms do, then delete the row if it should not stay. Backlog b3a5258ea. A `final` map (`desk.queues`) lingers the same way key by key: it is unmarshalled into the map already in `CurrentSettings`, so a key a write leaves out stays there until the server restarts while the stored row lost it. Clear an entry by writing it empty, never by omitting it.

## A query Postgres estimates above 100k cost pays ~20ms of JIT on every run

Postgres compiles any query whose estimated cost passes `jit_above_cost` (100000 by default), and the compile costs ~15–20ms even when the query then runs in 2ms. A correlated `NOT EXISTS` whose condition is an `OR` over unindexed columns is estimated as a seq scan per outer row, so a table of a thousand rows is enough: the project `LiveOrHead` filter spent ~170ms per list this way. Spot it with `EXPLAIN (ANALYZE)`, which prints a `JIT:` block with its timing, or compare against `SET jit=off`. The fix is a cheaper plan, not turning JIT off: split the `OR` into one `NOT EXISTS` per equality and give each column an index (`filter.go` `f.LiveOrHead`, `system/project.cue` indexes).

## Read on a project's item does not come from its project alone

A policy, request or AI system is read through the project roles (`project-member` and the like, whose expressions look at `resource.project…` lists), but also through the caller's own roles, a rule on one item's ID, or a contextual role that looks at the item (`owner`, `creator`). So "filter by the caller's projects" is exact only when none of the last three applies; the spotlight asks `searchScoper.scope` (`system/service/search_scope.go`), which narrows only then and otherwise searches as before. `rbac.CheckWithoutContextRoles` with an ID no rule names answers the own-roles part; `projectAccessIndex.versionsWorkedOn` lists a person's project versions without a query.

## A LIKE with an ESCAPE clause cannot be built from goqu's `ILike`

goqu wraps a boolean expression in parentheses, so `goqu.L("? ESCAPE '!'", col.ILike(p))` renders `("name" ILIKE $1) ESCAPE '!'`, which no database accepts. A name filter goes through `queryLike` (`store/adapters/rdbms/filter.go`): `LOWER(col) LIKE LOWER(?) ESCAPE '!'`, the same on every dialect, with `%`, `_` and `!` in the query escaped so they match themselves. The generated filters call it from `filters.go.tpl`; a hand-written `ILike("%"+q+"%")` brings the wildcards back.

## Codegen never deletes what a removed resource generated

Taking a resource out of its `.cue` and a group out of `rest.yaml` and running `make codegen` rewrites the shared generated files but leaves the resource's own outputs behind: `system/rest/handlers/<x>.go`, `rest/request/<x>.go`, `rest/<x>.gen.go`, `types/<x>.gen.go`, `store/tests/<x>s_test.go`. The service and actions `.gen.go` files stay too. Delete them with `git rm`, then `go build ./...`: the compiler names the hand-written callers. `pkg/envoy/resource/rbac_references_*.gen.go` and `rbac_rules_parse.gen.go` say "auto-generated" but nothing writes them any more (`server.envoy_rbac.cue` writes its rbac files to `pkg/envoyx/` and only `resource_translation*` there); they are trimmed by hand.

**`pkg/rbac` tree tests build differently from the server.** The unit tests make a tree with `mkOrgTree` and `AddNode`; the server makes it with `OrgTree` (through `UpdateUserGroups`), which builds twice on the same nodes. A bug that only shows on a rebuilt tree, such as a link counted twice, needs a test built with `OrgTree`. `RemoveNode` refuses a group with members or with a group under it, so whatever removes several groups moves members out first and goes children first.

## A list parameter of a REST endpoint is read only from a JSON body

Codegen comments out the form parsing for `[]string` parameters (`select`, `nameMatches`, `llmProviders`, …). Sent as form fields or a query string they are silently empty: an export link without `select` becomes a whole-instance export, a plan ignores its answers. Send the call with a JSON body (`Content-Type: application/json`). A test that sends them as form fields can pass by luck on an instance where the empty value happens to give the same result.

## An API path that reads like analytics is blocked in the browser

Ad and tracking blockers (uBlock Origin, AdBlock, Brave) apply EasyPrivacy's generic rules to the webapp's XHRs. A path containing `/stats/events` (rule `/stats/events$xmlhttprequest`) or `/event-log?` (rule `/event-log?`) never leaves the browser: devtools shows `net::ERR_BLOCKED_BY_CLIENT`, axios reports `Network Error`, the server logs nothing, and curl, `api.sh` and e2e all pass. Other generic rules in the same family: `/track/event/*`, `/tracking/events/*`, `/beacon/event/*`, `/stat/event/*`, `/api/event/collect|`. Name a new `rest.yaml` path clear of them; check against `https://easylist.to/easylist/easyprivacy.txt`. In playwright, `page.route(<pattern>, r => r.abort('blockedbyclient'))` reproduces the block.

## A member of the root user group holds every group's roles

A member's roles come from their own group and every group below it (`rbac` `MemberBranch` walks children, not parents), and project groups, `default-sub-root` and new organisation groups all sit directly under the root (`default-root`). So someone in `default-root` already holds every project's end-user roles, and a project group refuses to take them (`checkProjectMember`: moving them would drop the rest). Who lands there: users with no group at boot, provisioned super users included (`provision/user_groups.go` ignores the sub-group option), and sign-ups through a client whose group is the root, which the primary's `human-webapp` is. `GET /system/permissions/trace?userID=…&resource=…` shows it: a role on an empty group under the root traces `allow` for a root member and `inherit` for a `default-sub-root` one. The default group for project groups is `DefaultUserGroupID` (the default client's group, else the sub group), so which of the two counts as "default" differs between instances.

## A response is compressed only when its Content-Type is set before the first write

`compressResponses` (`pkg/api/server/middleware.go`) gzips every response under the base URL whose type is on its list, and decides at `WriteHeader`. A handler that writes a body and leaves the type for Go to sniff goes out uncompressed, with no error: set `Content-Type` first. Event streams, downloads and `Range` requests are left alone on purpose. The dev setup never serves the webapp from Go (`HTTP_WEBAPP_ENABLED=false`, vite does), so the webapp's own headers (`pkg/webapp/serve.go`: cache lifetime for `_assets/`, `nosniff` and the frame policy on the two pages) only show on a second server started with `HTTP_WEBAPP_ENABLED=true HTTP_WEBAPP_BASE_DIR=../client/web/unify/dist` on another `HTTP_ADDR`.

## Service tests share one store, so a list asserted whole needs its own tenant

The `system/service` tests run against one scenario store for the whole package, so a test that lists everything (`ManagedRooms`, `ManagedFiles`, `Overview`) also sees the rooms, messages and files every earlier test left. Give such a test its own tenant (`chatTenant(as)` in `chat_manage_test.go` puts it in the context) and scope the query by tenant. Attachments carry no tenant of their own (theirs is 0), so a tenant-wide file list goes through the tenant's room IDs, not `rel_tenant`.

## An action's resource reaches a recorder without the `corteza::` prefix

`chat_actions.gen.go` builds `actionlog.Action.Resource` from the yaml's `resource:` as written, `system:chat-room`, with no ID; the event log filters by the full `corteza::system:chat-room/<id>` that other services write. To make one room's history findable, `chat.go`'s `chatRoomLog` wraps the recorder and rewrites the resource from the action's room, comparing after `strings.TrimPrefix(…, "corteza::")`. A new service whose History tab filters the event log by resource needs the same wrapper.

## Every export checks each item it takes with that item's own `export`

Exports take `export` on each kind, never read or update; `commands.CallerExportAccess(ctx)` is the one builder, shared by the bundle export, the export link, the instance export and the namespace YAML export (`compose/rest/namespace.go` `Export`). A module needs `modules.export` on its namespace and `export` on itself, pages and charts likewise with `pages.export` and `charts.export`; a namespace's own `export` covers none of them. Layouts and fields are judged by the item that owns them, so a refusal names the module or page, not the layout. Namespace clone reaches the same `gatherNodes` and `exportCompose`, so the per-item check lives in `Export` only: put it lower and cloning breaks. The project package takes `export` on the project, record export `records.export` on the module (record and field read still filter what comes out), user export `users.export` (per-user read and the privacy mask still apply). An install from before these operations kept allows for `authenticated` under the same names; `000_base`'s deny block takes them back, and the base marker that re-imports it is admin's `records.export`.

## Every import takes the import operation of each kind it carries, first

`compose/service/namespace_import_rights.go` holds the one list (`importOps` on the components, `namespaceImportOps` on the namespace a module, page or chart lands in) and `importDenied`, which names every resource whose import operation is missing; `AuthorizeImport` (bundle import, CLI included) and the namespace import's check and run call it before the create, update and grant checks. A module bound for a namespace this instance does not have yet is judged on a namespace with a fresh ID, so only rules on every namespace count. Bundle upload and fetch refuse a caller holding no import operation at all (`MayImport`, which also looks at each namespace of no project, so a grant on one namespace is enough to open a session). Record import takes `records.import`, workflow import `workflows.import`, user import `users.import`, and the package endpoints `projects.import` in the handler, before the upload is read, and again in the service for promotion and the CLI. Namespace duplicate reuses `canImport` but takes `namespace.create` only: cloning is not an import. A test that imports needs the import operations granted (`grantImports` in tests/system, `grantNamespaceImport` in tests/compose).
