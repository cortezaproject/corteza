# Projects

How projects behave and the rulings behind it: the status model, revisions and
branch copies, publish approval, AI systems and FRIA, deletion, isolation and
member access. The revision flow itself is `project-revisions.md`. The traps a
change here runs into are in `dev/gotchas/project.md`.

## Publish and the status model

- The live state is `active`, not `published`. `published` is a valid, accessible `ProjectStatus` value that no server code sets.
- Publishing a revision activates it and marks its parent `deprecated`. `archived`, `suspended` and `deprecated` projects are inaccessible; archiving lives on its own `archived_at` field, not on status.
- `ParentRevisionID == 0` marks an original. Its first publish only flips draft to active: no migration, no namespace swap, and an empty deployment plan.
- `RootProjectID()` falls back to the project's own ID.

## Lifecycle behaviour

- Lifecycle endpoints carry their own ops, `project.revise` and `project.publish`. The graph and the deployment plan are gated on read.
- `PUT /projects/{id}` cannot change status. Create forces `draft`, and archiving goes through `/archive` and `/unarchive`.
- One draft per chain. An archived draft still counts against the gate.
- Publishing over a deleted parent revision is refused.
- Publish fills every module the request leaves unmapped from the plan's suggested mappings (`resolveMappings`). `discardRecords: true` is the explicit opt-out.
- Record migration runs as one `dml.Migration` across all mappings. Record links are remapped in a second pass through an old-to-new id map. Each migrated row is stamped with its source id, so a retry clears only migrated rows and hand-typed draft records survive. `ownedBy`, `createdBy`, `createdAt` and `updatedAt` are written straight to the DAL.
- Value-level rejections land in `ValueError`, not `Error`. A run that only checks `Error` counts rejected rows as processed.
- Manage requests (`ProjectRequest`, one kind for incidents, features, privacy, tasks, reviews and backlog, told apart by `type`) are stored on the chain root through `rootProjectID` (`system/service/project.go`) and carry the version they were raised on (`RevisionID`, defaulting to the version the call names). A Manage section lists the selected version's. Raising and working one needs edit on its section by the live version's matrix, else the root's (`ChainEditors`, `CanEditChainSection`), on any version, published ones included.
- A compose resource belongs to its namespace's project. `rel_project` is inherited from the namespace and repointed when a revision is branched.

## Lifecycle rulings

1. Manage requests stay chain-wide: a new version neither copies nor hides them, and a request keeps the version it was raised on.
2. Members are chain-wide (keyed by `RootProjectID()`). Roles are per revision, copied on branch with their RBAC rules rewritten onto the clone's resource ids.
3. A copied role's handle is `proj_<newRevisionID>_<suffix>` (`projectRoleHandle`). `diffSources` compares project roles by suffix, so the plan reports no role churn.
4. Chain identity belongs to the root: the live namespace slug is always the root's handle and its name the project's name; a draft's handle carries `-revN` and its namespace name ` (revision N)`, neither compounding.
5. Migration stays outside the flip transaction. Retries are made safe by idempotent import, not by locking the revision.
6. Archiving disables the project's namespace. Unarchiving re-enables it only if archiving was what disabled it (`Config.RestoreNamespaceOnUnarchive`), so a draft's namespace stays off. Both write an action-log entry.
7. Record ids change on migration. Record revisions and attachments are not carried.

## Publish approval

- Approval state lives on the revision row, owned by the server like status: `approval_status` (draft, submitted, approved, rejected), the plan fingerprint, and who submitted and decided it, with when. History comes from the action log.
- `CanGrantApproval` decides, and the submitter can never approve their own request. Anything going live needs two people.
- Approval stores a fingerprint of the deployment plan. Publish recomputes it and refuses on mismatch (`ProjectErrApprovalStale`), so no write hook has to expire approvals.
- The first publish needs approval too.
- Publish needs both an approved revision and `project.publish`.
- A branch does not inherit its parent's approval.
- Multi-approver quorums are out of scope. A Manage review request is a scheduled-review work item, not an approval record.

## Branch copy

- `CreateRevision` clones the compose namespace (modules, pages, layouts, charts) through envoy. `project_revision_clone.go` copies the project-scoped system resources by hand, because envoy has no scope resolution or matchup outside compose.
- Copy order is connections, workflows (with triggers), TAQs, knowledge bases, agents, chatbots, AI systems (with entries and FRIA scenarios), reviews, custom applications, roles. TAQs' agent refs are repointed after agents; workflows' step refs are remapped again after roles (agents, roles and exec-workflow targets are copied after them).
- Every reference falls into one of three cases:
  - Copied with the revision: remapped through `projectCloneIDs`. The compose clone's own ID map (`CloneFromStoreWithIDs`: modules, module fields, pages, page layouts, charts) is seeded first; modules are also matched by handle.
  - Shared (knowledge bases, LLM providers, users, service accounts): left untouched.
  - Owned by the parent with no copy (a module the namespace clone did not match): dropped and logged.
- An agent access entry with an empty `ModuleIDs` covers every module in its namespace (`checkAllow`, `system/agentic/policy`). An entry whose modules all drop out must be removed whole.
- A shallow struct copy of an agent shares slices with the live agent, so use `types.Agent.Clone()`.
- A copied chatbot gets a fresh widget key, because a widget key is the public embed id.
- A custom application (`applications.rel_project`, custom kind only) is copied disabled, never the home, with its source declaration moved onto the draft's namespace and module copies (a module with no copy is dropped). At publish `swapApplications` gives the incoming copies the live slug and, matched by name, the outgoing one's enabled state, weight and home, and disables the outgoing one. Global roles' grants on the outgoing app are not carried to the copy; project roles' are, through the ID map. Linking (`POST /system/application/{id}/project`) takes a custom app in no project whose declaration names a namespace of the chain, or none, onto a draft. A builder also creates one straight in a draft (`projectID` on create; Build › Custom apps › New app) and writes its page in the console, where the declaration is bound to the version's namespace.
- Pages, page layouts and charts are paired with their copies only through the clone's ID map (`namespace.envoyRun` reads each node's ID before and after the encode): console pages have no handle. A copied role's rules on them, and on module fields, are remapped through it.
- The draft namespace is created disabled.
- A TAQ copy's trigger constraints are remapped: namespace and module IDs through the ID map, the namespace slug to the draft's (and to the root's handle again at publish, `retargetTAQNamespaceSlug`). A trigger on a parent module with no copy is disabled. Page blocks' TAQ, agent, chatbot, custom application and project-role IDs (and layout visibility roles), and a Custom block's resolved `moduleIDs`, are repointed at the copies in `repointPageReferences`, after every kind is copied.
- The envoy namespace clone repoints compose refs (block module/chart/page/layout IDs, chart report modules, Record field `moduleID`) only because `toEnvoyRefs` keys each ref by its `resourceref.Ref.Path`, which the resource's `SetValue` must understand. A ref with no `Path` is a dependency only and is copied verbatim.
- Which TAQs fire is decided in `registerAutomation` (`automation/service/ng_automation.go`): never one whose project is deleted, deprecated, archived or shelved. CreateRevision, Publish, Archive, Unarchive, Delete and Undelete call `SyncProject` afterwards; boot applies the same rule.
- Publish migrates records through the record service's `Bulk` on an `eventbus.WithoutAutomation` context (`dml.Migration.Run`): handlers registered with `eventbus.Automation()` (TAQs, workflow triggers, Corredor scripts) skip the migrated writes; other handlers (discovery activity) still see them.
- A workflow copy keeps its handle and step IDs. Its triggers' ID constraints (`id`, `module.id`, `moduleID`, `namespace.id`, `namespaceID`, `configuredConnectionID`) follow the ID map, a namespace slug constraint becomes the draft's (and the root's handle again at publish, `retargetWorkflowNamespaceSlug`), and a `proj_<parent>_` role handle becomes the copy's. Which workflows fire is decided in `trigger.registerWorkflow`, by the same retired-revision rule as TAQs; `workflow.SyncProject` runs where `SyncProject` runs for TAQs.
- A project's TAQs and workflows fire for an event carrying a compose namespace only when it is their revision's own (`config.namespaceID`), whatever their constraints say: `loadProjectScope` (`automation/service/guard.go`) adds an `eventbus.Filter` at registration. Events with no namespace (schedules, system) are not limited, and automations outside a project still match by handle in every namespace. The namespace slug rewrite at publish is still needed, because explicit constraints are ANDed on top.

## AI systems and FRIA

1. The regulated unit is the "AI system" (Art. 3(1)), never a "group". In Art. 27, "groups" means groups of persons, which is the `vulnerableGroups` taxonomy.
2. Storage is `ProjectAiSystem` and its entries (`server/system/project_ai_system.cue`, `project_ai_system_entry.cue`). AI systems are per revision and copied on branch.
3. An AI system is a Govern-tab entity, not a resource kind: it has no graph node and no permission-matrix row.
4. A FRIA scenario has exactly one AI system (`aiSystemID`, required).
5. The three deployer questions sit at revision level. Intended purpose and risk class are per AI system.
6. `risk_class` holds the outcome of the system's EU AI Act classification: out-of-scope, prohibited, high, not-high (an Art. 6(3) derogation), limited or minimal, empty while unclassified. It is a filterable column. The answers live in `ProjectAiSystemMeta.Classification`, and once any is saved the server derives the class from them (`ProjectAiSystemClassification.RiskClass`); the webapp's copy of the rules (`config/aiClassification.js`) is held to the same cases (`system/types/testdata/ai_classification_cases.json`). Intended purpose lives in `ProjectAiSystemMeta`.
7. `resource_ref` is `<kind>/<id>` (`corteza::compose:module/<id>`), and adding one requires a module, page, chart, TAQ, workflow, agent, chatbot, configured connection or knowledge base of the system's own project (`checkEntryRef`). A revision copy also reads the older `<kind>/<namespaceID>/<id>` spelling. The webapp never adds a knowledge-base entry: the Components tab derives a system's knowledge bases from the modules it includes (a knowledge base's `context` module IDs).
8. When a member resource is deleted its entry stays in the table; the webapp shows only entries the version's graph still holds, so a stale entry is invisible until removed through the API.
9. Human oversight (Art. 14) and transparency (Art. 13 instructions for use, Art. 50 notices) are prose in `ProjectAiSystemMeta.Oversight` and `.Transparency`, one string per point of the article, parsed from JSON request params (`ParseProjectAiSystemOversight`, `ParseProjectAiSystemTransparency`); nothing about them is derived or enforced, and an entry never stands for an overseer.
10. An AI system and its entries are written only on a draft (`guardProjectWritable`), by whoever may edit Govern › AI Systems (`govern.aiSystems`, `DictOfSections`). An update takes the meta as sent, so an emptied field is cleared.

Not enforced yet:

- The server does not require `aiSystemID` on a FRIA scenario.
- `prohibited` does not block publish.

## Knowledge bases and sensitive data

1. Nothing stores whether a version retrieves from knowledge bases or holds personal data: the console reads it from the knowledge register and the Sensitive Data Registry. A role matrix stored before Govern was split names `govern.dataGovernance`; it reads as `govern.knowledgeBases`, and `govern.foundation` is dropped (`retiredProjectAreas`). A database-field location in the Sensitive Data Registry names its module by id (`ModuleID`, remapped on branch) and its field by name.
2. The knowledge register (`ProjectKnowledgeRegister`, `system/project_knowledge_register.cue`) is one row per knowledge base the application retrieves from: the governance record (status, intended use, provenance, owner, reviews), not the Build knowledge base an agent answers from. A row may bind one of the project's own Build knowledge bases (`knowledge_base_id`, `checkKnowledgeBase`); its modules (`Meta.ModuleIDs`) are what an AI system is matched on. Rows are per revision, copied on branch with the knowledge base and module ids remapped, and soft-deleted with the project.
3. The register is written only on a draft by whoever may edit Govern › Knowledge Bases (`govern.knowledgeBases`, `ProjectKnowledgeRegisterSections`); the owner, when set, must be a chain member. An update takes the meta as sent.

## DPIA processes

1. Storage is `ProjectDpia` (`system/project_dpia.cue`): one row per processing operation of personal data for one purpose, with the name, the GDPR Art. 6(1) lawful basis (`a`–`f`) and the derived result as columns, and the purpose, subjects, resources and screening answers in `ProjectDpiaMeta`. Resources are `<kind>/<id>` refs of the kinds an AI system entry may name; the server checks their form, not that the project holds them.
2. Rows are written only on a draft by whoever may edit Govern › DPIA (`govern.dpia`, `ProjectDpiaSections`). An update takes the meta as sent.
3. Rows are per revision, copied on branch with each resource ref remapped (`remapResourceRef`; a ref the copy does not own is dropped), soft-deleted with the project, and part of the approval fingerprint (`dpia`).
4. `result` is never taken from a request: the server works it out from `Meta.Classification` (`ProjectDpiaClassification.Result`, `types/project_dpia_classification.go`) and refuses an answer outside its step's options. The webapp's copy of the rules is held to the same cases (`system/types/testdata/dpia_classification_cases.json`).

## Runtime enforcement

1. Storage is `ProjectRuntimeEnforcement` (`system/project_runtime_enforcement.cue`): one blacklist per row, with the status (`active` | `draft` | `paused`), action (`block` | `rephrase`), matching (`stem` | `exact`), AI system, risk scenario and checked resource as columns, and the terms, message, reveal flag, source and notes in `ProjectRuntimeEnforcementMeta`. The checked resource is an agent or chatbot ref (`<kind>/<id>`) that must be an entry of the row's AI system; the AI system, scenario and owner must be the version's own.
2. Rows are written only on a draft by whoever may edit Govern › Runtime Enforcement (`govern.runtimeEnforcement`, `ProjectRuntimeEnforcementSections`). An update replaces the meta as sent; terms are trimmed and deduplicated case-insensitively.
3. Rows are per revision, copied on branch after the AI systems and scenarios with every reference remapped (one the copy does not own is cleared), soft-deleted with the project, and part of the approval fingerprint (`rte`). Deleting an AI system or a risk scenario clears it from the rows that name it, and removing an agent or chatbot from an AI system clears it as the checked resource; the rows stay, and a row with no checked resource checks nothing.
4. The agent runtime (`system/agentic/runtime/enforcement.go`) loads the active rows that name the run's agent, or the chatbot that started it, before the first model call, and checks each final reply before it is stored or returned; a load error fails the run. While any row checks a run, nothing streams. `block` replaces the reply with the row's message or the built-in notice and drops its reasoning and provider state; `rephrase` asks the model once more with a context note naming the terms (removed afterwards), and blocks a second hit. A reply that trips both kinds is blocked. Tool-call arguments and text that accompanies a tool call are not checked.
5. Each hit is an action-log entry `trigger` on the row (terms, outcome, AI system, conversation), never the reply text; `fires` in the REST and MCP payloads counts them.

## Monitoring rules

1. Storage is `ProjectMonitoringRule` (`system/project_monitoring_rule.cue`): one rule per row, with the name, status (`active` | `draft` | `paused`), pattern (`single` | `single-window` | `count` | `any-seq` | `strict-seq`), risk scenario and owner as columns, and the period, count, steps and notes in `ProjectMonitoringRuleMeta`. A step is an event key (`<component>:<resource>.<action>`), an optional target ref and a free scope note. An active rule needs a scenario, a period when the pattern takes one, a count of at least 2 for `count`, and one step for `single`/`single-window`, two or more for the sequences. Any rule's period is at most a year and its count at most 1000.
2. The events a step may name are `actionlog.Catalogue` (`pkg/actionlog/catalogue.gen.go`), generated from every `*_actions.yaml` and held to them by `TestCatalogueIsCurrent`. `service.MonitoringEvents` is the part a step may name, for validation, `GET …/monitoring-rules/events` and the MCP lookup alike: no federation events, none of the rule's own, and none of the tenant's (`monitoringTenantResources`). A target narrows a step to one resource of the event's kind or a parent kind (`projectMonitoringRuleParentKinds`): a module for record events, an enforcement for its `trigger`, and it must be the version's own.
3. Rows are written only on a draft by whoever may edit Govern › Monitoring Rules (`govern.monitoringRules`). They are per revision, copied on branch after the scenarios and enforcements with the scenario and targets remapped (an unmapped target is cleared), soft-deleted with the project, and part of the approval fingerprint (`mr`). Deleting a scenario clears it from the rows and turns an active one to draft; deleting an enforcement clears it from the step targets that name it.
4. `monitoringEvaluator` (`service/project_monitoring_rule_eval.go`) listens on the system, automation and compose action logs. The listener only filters and queues (1024, one worker; a full queue drops the action); errored actions, the rules' own events and entries of origin `project/copy` (the records a publish migrates, the namespace a branch clones) are skipped. It reloads the active rules after a rule action, after a write that logs none (`invalidateMonitoringRules`: branch copy, cascade, detach) and once a minute. An action counts for the active rules of the version its resource belongs to, matched on `Action.Event` and, for a targeted step, on the target's ID in the resource path. Partial matches are stored as `ProjectMonitoringRuleMatch` rows, each with a `snapshot` of the action as logged, at most 200 per step of a sequence, and cleared when a rule's pattern, period, count or a step's event or target change (not its scope note) — on the update, and again on the reload that first sees the change — or the rule is deleted; the pattern logic is `evalMonitoringPattern`, pure and table-tested.
5. A completed pattern is stored as a `ProjectMonitoringRuleFiring` (`system/project_monitoring_rule_firing.cue`) on the rule row that fired, with every action that completed it whole in `meta.matches` (oldest first, each with the step it filled), and logged as `fire` on the rule (severity warning) with its `firingID`. The snapshot is the evidence: the listener runs before the actionlog policy, so a firing on Info events holds even though production keeps only Notice and worse. `fires` in the REST and MCP payloads counts the firings; firings stay with their version and are not copied on branch.
6. Firings are read through their rule, by anyone who may read it: `GET …/monitoring-rules/{id}/firings` (latest first, at most 200) and `GET …/firings/{firingID}?around=N`, which adds everything the action log kept for the root project within ±N minutes (at most 30; 200 entries, then `truncated`). Actors are named by name or handle, never email. The MCP lookup lists a rule's latest 10 firings and takes `firingID` (+ `around`) for one firing's evidence.

## Connections

- A connector (`types.Connection`) is global. An app-store entry not yet installed carries a synthetic high-bit ID. A project permits connectors in Setup › Connections (`PUT /projects/{id}/connections`, Edit on `setup.connections`, drafts only): any installed one, an administrator's local drafts among them, or an app-store one, which the permit installs as the service user (`connection.installForProject`) and labels `installedByProject` with the root project. Installing a handle an administrator uninstalled revives the same record, so its configured connections work again. The permits are the version's `Config.ResourceManagement.Connections`, kept by a plain project update and copied on branch. A permit whose connector was uninstalled stays until it is withdrawn; when the app store still has it, its row carries the `installID` to install it again from.
- A configured connection with `rel_project` is made only from a connector its project permits (`projectConnector`), never by importing from the catalogue, and the permit stands in for reading the connector. A connector cannot be withdrawn while the project has configured connections of it.
- A project automation uses only its own project's configured connections, global ones included: refused at save (`ownOnlyKinds`, `projectref.CheckOwn`) and at run time (`runnableInProject` against `projectrun.From`). The construct library offers each project only its own as `configurationID` options (`?projectID=`; none means the ones outside projects).
- Builders hold read, update and delete on their project's configured connections and create through `build`. Enabling one provisions its DAL connection and webhook routes as the service user. `listConnections` strips the connector's header templates; a configured connection's params are not masked from members yet.
- `listConnections` also gives each installed connector its provider sign-in: `oauthApp`, the OAuth app it signs in with (`findOAuthOption`), and `oauthReady`, whether that app is registered in instance settings. Builders cannot read settings, so Build › Connections learns from this whether "Sign in with …" can work; someone with `settings.manage` registers the app from there (`ConnectionAuthSetup`).

## Deletion and restore

1. A bound namespace cannot be deleted while it is bound. It goes only with its project. Standalone namespaces (`ProjectID` 0) delete normally.
2. Only a draft project can be deleted. A non-draft project is archived instead, and archive is terminal for a published project.
3. Deleting a project soft-deletes its sub-records and every built resource it owns. Each cascaded row gets the project's exact `DeletedAt`, and undelete clears only rows with that timestamp.
4. Records, attachments, sessions, conversations and translations stay out of the cascade.
5. The project-delete permission covers the whole cascade.
6. `can*` flags stay RBAC-only. They can advertise a delete that the status lock then refuses.
7. Compose create, update and delete on a non-draft project fail with `project.errors.locked`. Records stay writable.

Implemented: 3 to 5 in `system/service/project_cascade.go` — deleting any version deletes the whole chain and everything each version owns, restoring brings back only what was stamped with the same deletion time, and something deleted on its own earlier stays deleted; records and rules held by other roles on the project's resources are left in place, so a restore finds them, and only a hard purge removes them. 7 in `guardProjectWritable` / `guardNamespaceWritable` (`compose/service/guard.go`; create calls the guard by hand).

Not implemented: 1 and 2. `onDelete` (`system/service/project.go`) checks the delete permission and no status, so any version's delete takes the chain; a draft's bound namespace deletes like a standalone one, since only the status lock guards it. The delete confirmation in `project.yaml` says "can't be undone", although the delete is soft.

## Isolation rulings

Status: decided. Implemented: copying role members on branch (`cloneRoleMembers`, `project_revision_clone.go`) and the default "End user" role seeded on root project create (`seedProjectRoles`, `system/service/project.go`; no RBAC rules). The role service mints a project role's handle as `proj_<projectID>_<suffix>` and refuses writes to it unless its project is a draft (`guard`, `system/service/role.go`). Its members are chain-wide: a member change on any version is made on the role with the same handle suffix in every live version of the chain (`memberMirrors`), and `guardMembers` lets it through on published versions. Privacy notice acceptances are one `project_privacy_notice` row per user on the chain root; `POST /projects/{id}/end-users` creates a platform user in the default sign-up group (`authClient.DefaultUserGroupID`). Handles are unique per project today (`unique_handle_per_project`, `system/agent.cue`).

- RBAC is the single authority. Non-members get a 404 by default, but an explicit system rule can open parts of a project (to an auditor, say).
- Project roles are contextual-style roles. They apply only to that project's resources and only to users assigned to them. Membership means holding at least one project role, and every project gets default roles that include "End user".
- Only bypass roles (`pkg/rbac/ruleset_checks.go:25`) skip the gate. `admin` keeps its wildcard rules.
- The gate checks the resource's own `rel_project`, not the URL, so background paths are covered too.
- Ownership is a property (`rel_project`, where 0 means global), never part of a URL or RBAC path. A project uses its own resources and global ones, never another project's.
- Handles are unique across a project and global, with no shadowing. Externally addressed names (API gateway endpoint, queue name, widget key) stay instance-unique.
- Background runs carry the project of the thing being run. The run-as user must hold a role in that project. Cross-project triggers work when that identity's RBAC can read the target.
- Revisions copy role members at branch time.
- Project mail goes through an SMTP project connection only, with no system SMTP fallback. Login, identity providers and sessions stay global.
- Branding, upload limits and record and chart UI become per-project resources or properties, not a settings table. Branding reaches the project's pages only.
- In-project pickers show the project's own resources, with global ones behind a toggle. Global resources are managed in admin only.

## Member access

- Members reach a project through two provisioned contextual roles, `project-member` (`has(resource.projectMembers, userID)`) and `project-builder` (`has(resource.projectBuilders, userID)`). The lists come from `Dict()` via `pkg/projectaccess`, whose lookups the system service registers (`project_access_index.go`, cached per chain root, dropped on member and matrix writes, one-minute TTL). A builder is a member whose role's matrix allows edit on the build stage.
- Read follows the role matrix, edit and grant including it, and governs members only: someone outside the chain who reads a resource by other rules is not narrowed by it. A kind shown in sections of the matrix lists as members only who read one of them: `DictOfSections` by its version's matrix, `DictOfChainSections` (the Manage kinds) by the live version's, `DictOfBuildSections` (agents, chatbots, knowledge bases, configured connections, end-user roles, workflows, TAQs) by its version's, its builders the builders among those readers. Modules, pages, charts, custom apps, permissions and the guide are only hidden from the navigation. The approvals inbox needs `manage.approvals`; the gates list needs read on `setup.gates` or request or grant on one of the gates; Setup's connector list needs either Connections section; the graph leaves out the nodes and references of a kind the caller cannot read, but the deployment plan stays whole. The changelog drops entries of a kind the caller cannot read (gate and end-user actions on the project by their section), and the status tool reports a hidden register as restricted rather than as a gap. Organisation owners bypass all of it.
- A resource type joins only with a `Dict()` carrying both lists — `TestProjectMemberRoleTypesExposeMembers` reads the types from `roles.yaml`. A `Dict()` without the keys makes the expression fail, which denies and logs a warning on every check.
- The Projects registry application (`unify.url` `project/`, matched like the webapp does: case and surrounding slashes aside) lists everybody who is a member of some project, so the section opens to them; a project's custom apps list its members; every other application lists nobody. A user lists their co-workers — the members of every project they are a member or end-user of — so members read the people they work with. The index answers all of this from one snapshot of memberships and project end-user role holders, dropped on member, matrix and role-member writes.
- Component-level gates cannot be met by a contextual role. The list gates (`projects.search`, the project sub-kinds', `agents.search`, `chatbots.search`, `knowledge-bases.search`, `workflows.search`, `ng-automations.search`, `triggers.search`) go to `authenticated`, and each list filters per item by read — triggers by their workflow (`VisibleWorkflowIDs`). Creating goes through `build` on the project: a service generated with `projectBuild: true` (agent, chatbot, knowledge base, role, application), and workflows and TAQs by hand, admit it in place of the component create. A resource's own labels are written with its write (`UpsertOwn`), not behind `resource-translations.manage`. `users.search` and `roles.search` stay denied to `authenticated`; the console reads co-workers one by one, and a role search naming a project admits whoever reads it (`projectSearch: true`). A builder starts conversations with the project's agents (`projectBuild` on `ai_conversation`, the runtime stamping the agent's project) and lists LLM providers (`CanBuildInSomeProject`). `system_theme_lookup` reads the served palette (`CurrentSettings`), not the setting. A builder reads their workflows' runs through `sessions.manage` on the workflow: a session search naming only workflows the caller manages needs no `sessions.search`. Permissions (`grant`) and new end-user accounts (`user.create`) are still admin-only.
- Every member reads all of the project's records and field values, the live version's included; a field hidden in the end-user permission matrix is hidden from end-user roles, not from members. Builders write a draft's records (sample data) and not the live version's: modules, fields and records list builders only while their version is a draft (`projectaccess.DictOfData`, the index's version status, dropped at publish and revise). A draft's records go live at publish beside the migrated live ones.
- A base re-import adds a provisioned role's new rules but keeps the stored role row. Every boot `contextRoleTypes` (`pkg/provision/context_roles.go`) adds the declared resource types `project-member` and `project-builder` lack; a changed expression or description still reaches new installs only (`PUT /system/roles/<id>` on an existing one).

## Projects webapp: server versus client state

- The server owns project CRUD, members, approval, AI systems, the resource graph and `ProjectConfig`.
- Creating a project also creates its compose namespace (slug = handle, `config.namespaceID`) and makes the creator a developer member (`system/service/project.go`). A project created without a handle gets one minted from its name (`mintProjectHandle`, numbered when a project or namespace slug holds it), so its namespace has a slug an agent can name.
- A project resource may reference its own project's resources and global ones, never another project's: `pkg/projectref.Check`, called by the module service (Record field targets), the agent service (knowledge bases, TAQs, workflows, `access.allow` namespaces), the chatbot service (scenario agents) and the TAQ, workflow and trigger services (constraint and step-argument IDs).
- Wizard modules are real compose modules in the project namespace.
- Sensitivity levels are real global `dalSensitivityLevel` resources. Each level needs a unique `level` int. Only fields carry sensitivity. Modules do not.

## End-user runtime

- A compose record saved without `ownedBy` goes to whoever saves it (`CalcRecordOwner`). The webapp sends the owner and a bulk `PATCH` keeps it; any other writer must carry the stored owner, or an edit takes the record from an end-user who may see only their own.
- Automations and agents run as the person who set them off. What an end-user needs beyond the permission matrix is granted elsewhere: `use` on an agent shares `ai-conversation.create` (a share stays on revoke, other agents may rely on it); a conversation's starter reads, continues and lists it without conversation permissions; a project's TAQ or workflow notifies the project's members and end-users on its own authority (`projectrun` on the run context).
- A project record tool finds its project without the permission to read the project (`findRecordsProject`); every other project tool needs it.
- App `open` carries `read` on every chart of the namespace (`compose:chart/<ns>/*`); without it a page an end-user may view draws "not allowed to read this chart" in each Chart block. What a chart draws still follows module and field view: a chart aggregating a hidden field reads "not allowed to read this record". A role granted app `open` before the chart op existed shows the row `partial` until it is ticked again.
