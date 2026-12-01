# MCP resource-name table

The authoritative mapping from REST resource to tool resource segment. A tool
author does **not** derive the segment — they look it up here. Without this,
~170 fanned-out agents invent ~170 answers to the same question.

Tool names are `{app}_{resource}_{op}`; see `CONVENTIONS.md` §6 for the op
vocabulary.

## Rules

1. **All snake_case.** `userGroup` → `user_group`, never `userGroup` or
   `usergroup`. Consequence: a tool name cannot be split mechanically into
   app/resource/op, because the resource segment contains underscores. Nothing
   parses names — the structural test validates against this table.
2. **Singular.** `queues` → `queue`. `lookup` already covers fetch-one and
   list, so a plural would imply a distinction that does not exist.
3. **The table wins over the REST name.** Where @Human's vocabulary differs from
   the generated REST resource, the vocabulary wins. One case today:
   `ngAutomation` → `taq`.

## Table

42 codegen'd REST resources. This table fixes **names**, not coverage — how many
tools a resource has today is in `TOOLS.md`, which is generated from the
registry and asserted by a test. A hand-maintained count here drifted within a
day of being written.

### compose

| REST resource | Tool segment          | Notes                                            |
| ------------- | --------------------- | ------------------------------------------------ |
| `namespace`   | `compose_namespace`   |                                                  |
| `module`      | `compose_module`      |                                                  |
| `record`      | `compose_record`      | usage group; the rest of compose is configuring  |
| `page`        | `compose_page`        | includes `block_schema`, a legacy 4-segment name |
| `pageLayout`  | `compose_page_layout` | ⚠ prefix-shadows `compose_page_*`                |
| `chart`       | `compose_chart`       |                                                  |
| `attachment`  | `compose_attachment`  |                                                  |
| `icon`        | `compose_icon`        |                                                  |

### automation

| REST resource      | Tool segment                   | Notes                                                                                                           |
| ------------------ | ------------------------------ | --------------------------------------------------------------------------------------------------------------- |
| `ngAutomation`     | `automation_taq`               | **vocabulary divergence** — TAQ = Trigger Action Query, never "ngAutomation" or "Task Queue" in any description |
| `workflow`         | `automation_workflow`          |                                                                                                                 |
| `trigger`          | `automation_trigger`           |                                                                                                                 |
| `eventTypes`       | `automation_event_type`        | singularised                                                                                                    |
| `constructLibrary` | `automation_taq_construct`     | **vocabulary divergence** — named for what it is the vocabulary _of_. See below                                 |
| `function`         | `automation_workflow_function` | the workflow function registry, and not the construct library. See below                                        |

Note `taq_<numeric id>` and `workflow_<numeric id>` are reserved: the runtime
mints an agent's TAQ and workflow tools under those names. No static tool may
start with `taq_` or `workflow_`.

`constructLibrary` and `function` are two catalogues of step refs for two
different engines, and naming one from the other is the failure both authoring
tools warn about hardest — the definition stores, validates as far as anything
checks, and never runs. A single `automation_function_lookup` would have been
the one tool both callers reached for, so the segment carries the engine
instead: a TAQ author finds `automation_taq_construct_lookup` beside
`automation_taq_create`, a workflow author finds
`automation_workflow_function_lookup` beside `automation_workflow_create`, and
neither name reads as the other's. This is the prefix shadowing below used on
purpose.

### system

| REST resource              | Tool segment                        | Notes                                                                                                                                                                                                              |
| -------------------------- | ----------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `user`                     | `system_user`                       | has `FindByAny`                                                                                                                                                                                                    |
| `userGroup`                | `system_user_group`                 | has `FindByAny`; there is no member removal to map — see below                                                                                                                                                     |
| `role`                     | `system_role`                       | has `FindByAny`; `role.Membership` is on the §8.6 deny-list                                                                                                                                                        |
| `authClient`               | `system_auth_client`                | `ExposeSecret` and `RegenerateSecret` excluded under §8.6b — they hand back a credential already in use. `create` mints one and returns it, which is ruled in: see §8.6b                                           |
| `application`              | `system_application`                |                                                                                                                                                                                                                    |
| `template`                 | `system_template`                   | has `FindByAny`                                                                                                                                                                                                    |
| `tenant`                   | `system_tenant`                     | out of scope while tenancy is single-instance                                                                                                                                                                      |
| `reminder`                 | `system_reminder`                   | **exemplar** — soft delete, domain ops, no handle, caller scoping                                                                                                                                                  |
| `notification`             | `system_notification`               |                                                                                                                                                                                                                    |
| `queues`                   | `system_queue`                      | singularised                                                                                                                                                                                                       |
| `agent`                    | `system_agent`                      |                                                                                                                                                                                                                    |
| `llmProvider`              | `system_llm_provider`               | read-only: creating one takes an API key, which §8.6b keeps out of a tool the same way it keeps a secret out of a result                                                                                           |
| `chatbot`                  | `system_chatbot`                    | `chatbotSession` and `chatbotPreview` are on the §8.6 deny-list                                                                                                                                                    |
| `labelDefinition`          | `system_label`                      | the label catalogue: lookup (with usage by kind), create, update, delete; a project's own labels are `system_project_label`. Resources take keys through their own `labels` argument                               |
| `knowledgeBase`            | `system_knowledge_base`             | no global tools; a project's knowledge bases are `system_project_knowledge_base` (lookup, create, update, delete, undelete), confined to the project's namespace                                                   |
| `aiConversation`           | `system_ai_conversation`            | lookup only: an agent's stored conversations and one conversation's messages                                                                                                                                       |
| `chat` (rooms)             | `system_chat_room`                  | lookup, create, `member_add`: the rooms the caller is a member of; people added by the room's owner or a moderator                                                                                                 |
| `chat` (messages)          | `system_chat_message`               | lookup, create (with a reply), update and delete of the caller's own messages, `react`; within a room the caller is in                                                                                             |
| `connection`               | `system_connection`                 | connectors: lookup (one returns its setup guide), install from the app store, resync; a project's permits are `system_project_connection`                                                                          |
| `configuredConnection`     | `system_configured_connection`      | connections: lookup, create (draft), update, delete, check, enable; settings only, a credential is entered by a person on the connection's screen. A project's own are `system_project_configured_connection`      |
| `dalConnection`            | `system_dal_connection`             | distinct from `connection`                                                                                                                                                                                         |
| `apigwRoute`               | `system_apigw_route`                |                                                                                                                                                                                                                    |
| `apigwFilter`              | `system_apigw_filter`               |                                                                                                                                                                                                                    |
| `project`                  | `system_project`                    | ⚠ prefix-shadows the 10 below                                                                                                                                                                                      |
| `projectAiSystem`          | `system_project_ai_system`          |                                                                                                                                                                                                                    |
| `projectFriaScenario`      | `system_project_risk_scenario`      | named for what the console calls it; the REST resource keeps the FRIA name                                                                                                                                         |
| `projectPolicy`            | `system_project_policy`             |                                                                                                                                                                                                                    |
| `projectSensitiveData`     | `system_project_sensitive_data`     |                                                                                                                                                                                                                    |
| `projectDpia`              | `system_project_dpia`               | Govern › DPIA: one processing operation for one purpose; its result is worked out from the screening answers                                                                                                       |
| `projectExternalForm`      | `system_project_external_form`      | Build › External Forms: a form built outside @Human, per version, reaching the application through a project auth client                                                                                           |
| `projectPwa`               | `system_project_pwa`                | Build › Progressive web apps: an app built outside @Human, per version, signing people in through a project auth client                                                                                            |
| `projectKnowledgeRegister` | `system_project_knowledge_register` | Govern › Knowledge Bases' knowledge register; the Build knowledge base an entry governs is `system_project_knowledge_base`                                                                                         |
| `projectRiskFramework`     | `system_project_risk_framework`     |                                                                                                                                                                                                                    |
| `projectMember`            | `system_project_member`             | lookup, add, remove; the six roles' capability matrices are `system_project_member_role` (lookup, update, reset). Chain-wide: any version, no draft guard                                                          |
| `bundleExport`             | `system_export`                     | `link` only: writes an export as the caller and mints a one-time link another instance fetches; ruled in like §8.6b, site-promotion group                                                                          |
| `bundleImport`             | `system_import`                     | an import session, not a stored resource: `fetch` opens one from an export link, `plan` compares, `apply` and `prune` run it, `discard` closes it; `upload` stays REST-only, since a model never carries the bytes |
| `node` (federation)        | `system_federation_node`            | federation on only; `pair_uri`, `pair`, `confirm` are the pairing handshake; `pair_uri` mints a one-time pairing link, ruled in like §8.6b                                                                         |
| `manageStructure` exposed  | `system_federation_exposed_module`  | federation on only; what this server sends a node: a compose module and the fields exposed; no undelete in the service                                                                                             |
| `manageStructure` shared   | `system_federation_shared_module`   | federation on only; lookup only — written by structure sync, never by hand                                                                                                                                         |
| `manageStructure` mapped   | `system_federation_module_mapping`  | federation on only; lookup, create, update — the service has no delete                                                                                                                                             |

The four `system_federation_*` families share one segment prefix, `federation`,
under `system`: federation is its own component with its own REST routes, but
the app segment is fixed to compose, automation and system (§6), and nodes are
server-wide like users and roles. Their tools are wired unconditionally and
listed only while the federation services exist (`hmcp.Available`); called by
name on a server without federation, each answers that federation is off.

Five more project segments map to no REST resource of their own, so they are
recorded here rather than derived:

| Surface                                     | Tool segment                 | Notes                                                                                                                                                                          |
| ------------------------------------------- | ---------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `projects/{id}/end-users` + role membership | `system_project_end_user`    | lookup, create, update, remove: the people holding a version's end-user roles. Chain-wide like role membership; `remove` takes roles, never the user                           |
| Build › Permissions (RBAC rules)            | `system_project_permission`  | lookup, set: capabilities folded from rules (`project_permission_verbs.go`, pinned to the console's `permissions.js`). Draft only, version resources only, grant what you hold |
| `application/{id}/project`                  | `system_project_application` | `link` / `unlink` beside the generated `system_project_application_*` build variants                                                                                           |
| Service Desk › Approvals                    | `system_project_approval`    | lookup: the gate requests of every readable project (`DeskApprovals`), `waitingOnMe` by the roles the caller holds on each; one version's gates are `system_project_gate`      |
| `projects/{id}/event-log`                   | `system_project_event`       | lookup: what was recorded against a version, the console's Change log, paged by action ID                                                                                      |

`discovery_search` is not in this table: it is a legacy two-segment name in
package `system/agentic`, hardcoded in eight places in `executor.go`, and
grandfathered rather than renamed.

`system_theme` is not in the table either, for the opposite reason: there is no
`theme` REST resource to map from. The tools read and write one settings value,
`ui.studio.themes`, so the segment is named for what the caller is changing —
the webapp's theme — rather than derived from a resource that does not exist.
Any later settings-backed family should follow the same rule and be recorded
here, so the next author finds a precedent instead of inventing one.

`system_signup` and `system_email_server` follow it. `system_signup` reads and
writes the self sign-up settings (`auth.internal.signup.*`) and reads how
people sign in. `system_email_server` reads the outgoing mail servers
(`smtp.servers`) and is read-only: saving a server takes its password, and a
credential never passes through a tool (CONVENTIONS.md §8.6b), so it is set by
hand at Administration › Email. The password is not returned either, only
whether one is stored.

`system_topbar` reads and writes what the webapp's top bar shows, the one
value `ui.topbar`.

`system_link` has no resource either: `system_link_resolve` reads a webapp
link and names what it points at through the service that owns that thing
(`pkg/weblink`), so the segment is named for what the caller hands over.

A `system_user_group_member_remove` is absent because the operation does not
exist: `userGroup` has `memberAdd` and `memberList` and no removal, in the
service, in `rest.yaml` and in the JS client. A user carries one `UserGroupID`,
so removal would mean setting it to zero — and a group-less user has the org
tree turn Inherit into Deny, leaving them only what a role rule explicitly
allows. Moving a user is `member_add` on the new group. `system_role` is the
other shape and does have `member_remove`: a user may hold any number of roles.

`system_view` has no resource either: `system_view_show` draws a table,
chart or metrics in the chat from figures the model passes in, and reads or
writes nothing. The segment is named for what the person is shown.

`system_skill` follows that rule. It maps to no REST resource either: the
skills are markdown files embedded from `system/agentic/skills/library`, read
by the agentic runtime and — through `system_skill_lookup` — by any MCP client.
The segment is named for what the caller reads. It is a `lookup` only; a skill
is changed by editing the repository, not the instance.

`system_script` is a Corredor server script, read from the list Corredor
reports and run through the `automation` REST surface (`automation/`, `automation/trigger`,
`automation/test`, `automation/runs`) and the record's `trigger` and `test`
script endpoints. It has `lookup` (the catalogue, one
script with where it is referenced, and the recorded runs) and `exec` (run or
test, on the system or on a record). A script is a file an administrator
deploys, so there is no `create`, `update` or `delete`.

## Prefix shadowing

Two families produce names where one resource's prefix is another's:

- `compose_page_*` and `compose_page_layout_*`
- `system_project_*` and the twelve `system_project_<sub>_*`
- `automation_taq_*` and `automation_taq_construct_*`
- `automation_workflow_*` and `automation_workflow_function_*`

This is safe for dispatch — nothing parses names — but these are exactly the
pairs a model is most likely to confuse when selecting a tool. Descriptions in
both families must state what the tool is _not_: a page layout is not a page,
a project task is not a project.

## Not in this table

Non-resource REST surfaces with no codegen'd resource — `stats`, `dml`,
`expression`, `locales`, `sink`, `settings` — are out of scope
for the resource grammar. Where they need tools, the shape is decided case by
case and recorded here first.

`permissions` is the first of those to get tools, so its shape is recorded
here. The segment is `system_permission`, singular, under `system` even though
rules span three components — RBAC is one mechanism with one vocabulary, and a
`compose_permission_*` family beside a `system_permission_*` family would make
a caller pick a tool by the resource they happen to be granting on. The
component is a property of the resource string, resolved from it, never a tool
name. Four ops: `schema` (a domain op, the grantable catalogue, precedent
`compose_page_block_schema`), `lookup`, `grant` and `revoke` — the last two
domain ops rather than `update`/`delete`, because that is the product's own
word for them and because revoke is `destructive` while grant is `write`.

**The one rule that makes these tools safe to have: an agent may grant only
what it already holds.** The service layer's `Grant` checks a single
component-wide `grant` permission and then writes whatever rule it is handed —
that is what the admin UI needs and it is an escalation path for an agent, so
the tools add a per-rule check of the caller's own access on the same resource.
Any later tool that writes an RBAC rule inherits that rule; a tool that passes
a rule straight to `Grant` must not be written.

Federation resources are reached while `FEDERATION_ENABLED` is set. Its
services initialise conditionally and after the MCP registry is wired, so the
permission tools resolve the federation component at call time and add it to
the three only when it exists; without it a federation resource is refused by
name.
