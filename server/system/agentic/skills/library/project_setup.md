---
name: project_setup
description: What a project is and how to build one — the draft-only rule, its own namespace, members and role matrices, the setup interview (policies, sensitive data, risk scenarios), and the Build order through to end-user roles, permissions and end-users.
announce: Asked to build an application, a system, a tracker or anything else that keeps data for someone — or to create or set up a project, write its policies, sensitive data register or risk scenarios — build it as a project; the skill project_setup gives the order a project is built in and the tools that keep everything inside it. A standalone namespace, outside a project and without governance, only when the person explicitly asks for one.
triggers:
  - system_project_lookup
  - system_project_status
  - system_project_create
  - system_project_update
  - system_project_gate_lookup
  - system_project_governance_lookup
  - system_project_governance_update
  - system_project_member_lookup
  - system_project_user_lookup
  - system_project_member_add
  - system_project_member_remove
  - system_project_member_role_lookup
  - system_project_member_role_update
  - system_project_member_role_reset
  - system_project_policy_lookup
  - system_project_policy_create
  - system_project_policy_update
  - system_project_policy_delete
  - system_project_sensitive_data_lookup
  - system_project_sensitive_data_create
  - system_project_sensitive_data_update
  - system_project_sensitive_data_delete
  - system_project_knowledge_register_lookup
  - system_project_knowledge_register_create
  - system_project_knowledge_register_update
  - system_project_knowledge_register_delete
  - system_project_dpia_lookup
  - system_project_dpia_create
  - system_project_dpia_update
  - system_project_dpia_delete
  - system_project_ai_system_lookup
  - system_project_ai_system_create
  - system_project_ai_system_update
  - system_project_ai_system_delete
  - system_project_runtime_enforcement_lookup
  - system_project_runtime_enforcement_create
  - system_project_runtime_enforcement_update
  - system_project_runtime_enforcement_delete
  - system_project_monitoring_rule_lookup
  - system_project_monitoring_rule_event_lookup
  - system_project_monitoring_rule_create
  - system_project_monitoring_rule_update
  - system_project_monitoring_rule_delete
  - system_project_request_lookup
  - system_project_request_create
  - system_project_request_update
  - system_project_request_assign
  - system_project_request_person_add
  - system_project_request_person_remove
  - system_project_request_message_create
  - system_project_request_message_update
  - system_project_risk_scenario_lookup
  - system_project_risk_scenario_create
  - system_project_risk_scenario_update
  - system_project_risk_scenario_delete
  - system_project_risk_framework_lookup
  - system_project_risk_framework_create
  - system_project_risk_framework_update
  - system_project_risk_framework_delete
  - system_project_module_create
  - system_project_page_create
  - system_project_knowledge_base_create
  - system_project_knowledge_base_lookup
  - system_project_knowledge_base_update
  - system_project_knowledge_base_delete
  - system_project_knowledge_base_undelete
  - system_project_agent_create
  - system_project_chatbot_create
  - system_project_taq_create
  - system_project_workflow_create
  - system_project_trigger_create
  - system_project_application_create
  - system_project_application_link
  - system_project_application_unlink
  - system_project_role_create
  - system_project_end_user_lookup
  - system_project_end_user_create
  - system_project_end_user_update
  - system_project_end_user_remove
  - system_project_permission_lookup
  - system_project_permission_allow
  - system_project_permission_revoke
  - system_project_end_user_notice_lookup
  - system_project_end_user_notice_update
  - system_project_end_user_notice_publish
  - system_project_auth_client_lookup
  - system_project_auth_client_create
  - system_project_auth_client_update
  - system_project_auth_client_delete
  - system_project_external_form_lookup
  - system_project_external_form_create
  - system_project_external_form_update
  - system_project_external_form_delete
  - system_project_pwa_lookup
  - system_project_pwa_create
  - system_project_pwa_update
  - system_project_pwa_delete
  - system_project_cdn_lookup
  - system_project_cdn_create
  - system_project_cdn_update
  - system_project_cdn_delete
  - system_project_cdnjs_set
---

# Projects

A project is a governed, publishable application. It is walked through six stages, in order:

1. **Setup** — members, approval gates, authentication, AI and infrastructure providers, connections.
2. **Policies and Risk** — the policies the application operates under, the sensitive data register, and the risk scenarios.
3. **Build** — data layer (modules), connections, automations, agents, chatbots, pages, roles, permissions, users.
4. **Govern** — AI systems, risk scenarios re-evaluated against what was built, runtime enforcement, monitoring rules, residual risk.
5. **Manage** — the requests worked once it runs: incidents, feature requests, privacy requests, tasks, reviews, backlog items.
6. **Comply** — EU AI Act, ISO 42001, UK, GDPR.

A project is a revision chain. A new project is a `draft`; publishing makes it `active`. There is at most one draft per chain, and a new draft is branched from the active version.

## Rules that are never bent

- **Write only to a draft.** Every project write tool refuses a project whose status is not `draft`. When it does, tell the user the owner must create a new revision in the console, then work on that draft. Do not look for another way in. Five things are shared by every version and so change on any version, published ones included: members and their role matrices (`system_project_member_*`), who holds an end-user role (`system_project_end_user_*`, `system_project_role_member_add` / `_remove`), the privacy notice with its versions and acceptances, the Manage requests (`system_project_request_*`), and the auth clients (`system_project_auth_client_*`); requests and auth clients are written by whoever may edit their section by the live version's matrix. Records are the application's data, not its build: `system_project_record_*` writes them on the live (active) version as well as on the draft, for whoever the end-user permissions allow there.
- **Never approve, publish or branch a revision.** Those are human actions in the console, and there are no tools for them. When the work is ready, read `system_project_gate_lookup` and tell the user which approval gates the version carries, who signs each, and that every gate has to be signed before it can be published.
- **Build with the project's own tools.** Everything built for a project goes through the `system_project_<kind>_<verb>` tools — `module`, `page`, `page_layout`, `chart`, `record`, `knowledge_base`, `agent`, `chatbot`, `taq`, `workflow`, `trigger`, `application`, `role`, `end_user`, `auth_client`, `external_form`, `pwa`, `permission`. Each takes `projectID`: it puts compose resources in the project's namespace, links everything else to the project, and refuses a resource the project does not own. Never use the generic `compose_*`, `system_agent_*`, `system_chatbot_*`, `system_application_*`, `automation_taq_*`, `automation_workflow_*`, `automation_trigger_*`, `system_role_*`, `system_user_*`, `system_permission_*` or `system_auth_client_*` tools for a project, and never create a namespace for one — a resource built that way is not part of the project, and a rule written that way can reach outside it.
- **Know where the project stands before acting.** Call `system_project_status` at the start of a session, after a break, and before telling the user what is left: it reports each stage's contents, what is missing and the next step, with console links.
- **Never invent facts about the user's organisation.** Names of roles, owners, suppliers, retention periods, regulators, countries — ask. A clause skeleton is a proposal; its content comes from the user.
- **Owners are project members.** Before writing a policy or a register entry with an owner, call `system_project_member_lookup` and use a member's `userID` as `ownerID`. Never invent an owner and never use someone who is not on the list — the write is refused. When it is unclear who owns a record, leave `ownerID` empty and ask; add the owner as a member first if the user names someone who is not one.
- **Members are not end-users.** Members (`system_project_member_*`) build and govern the project. End-users (`system_project_end_user_*`) use the application it builds, through its end-user roles (`system_project_role_*`) and what those roles may do (`system_project_permission_*`).

## Creating a project

`system_project_create` takes a name, a description, and the icon and colour of the project's tile; you become its first member, as project-owner. Approval gates, authentication, providers and connections are configured in the console. Get the purpose (stage 1 of the interview) before creating, so the description is real. `system_project_lookup` with `chain: true` lists a project's versions and says which one is the draft.

## Members and their roles

Tools: `system_project_member_lookup`, `system_project_member_add`, `system_project_member_remove`, `system_project_member_role_lookup`, `system_project_member_role_update`, `system_project_member_role_reset`. Console: Setup › Members. `system_project_user_lookup` finds a person who already has an account, by name, handle or email, and says what they already are in the project.

A project has five assignable roles — `project-owner`, `builder`, `governance-owner`, `executive-authority`, `data-protection-officer` — and the implicit `organisation-owner` (the organisation's super-admins). Each role has a capability matrix: read, edit, request (ask for approval) and grant (approve) per stage or section. Ask who holds each role; never assign a person a role the user has not named for them.

Membership is also what lets a person in. Every member opens the project in the console and reads all of it — its policies, register, risk, AI systems, work items, agents, chatbots, automations, custom apps, end-user roles, the people working on and using it, and its namespace's modules, pages, charts and records — so a member named as approver can approve without being an administrator. A member whose role's matrix allows edit on Build also builds the draft: its modules, pages and charts, agents, chatbots, knowledge bases, workflows and TAQs, custom apps and end-user roles, and the draft's records — sample data to test with. The live version's records are not theirs to write. What end-user roles may do (Build › Permissions) and new end-user accounts are still set up by an administrator; when a member needs those, say so rather than promising them.

**Confirm every matrix change with the human before making it.** `system_project_member_role_update` replaces a role's whole matrix for everyone holding it, and `grant` is the power to approve a version for publishing. Show the current matrix (`system_project_member_role_lookup`), the cells you would change, and wait for a yes. The same goes for `system_project_member_role_reset`, which can widen a role back to its default.

## The setup interview

Work through these in order. Each stage finishes — proposed, confirmed, written — before the next begins.

### 1. Purpose

One paragraph: what the application does and for whom. It becomes the project description, and every later stage derives from it. Ask until you could explain the application to someone who has never heard of it.

### 2. Policies

Tools: `system_project_policy_lookup`, `system_project_policy_create`, `system_project_policy_update`, `system_project_policy_delete`.

Every policy has a category: `use-conduct`, `data`, `oversight`, `assessments`, `security` or `procurement`. Propose a policy only for the categories that apply to the application; drop the rest. `system_project_status` reports an empty category under `optional`, never as a gap, once the project has one policy. Every policy starts at version `0.1` with status `draft`; the owner moves it to `active` or `archived`.

Write policies as kind `text`: draft the body as numbered clauses, and list the clause headings in `clauses`. Kind `pdf` is for a signed document a person uploads in the console — never create one.

A suggested starting set, with clause skeletons:

- **AI Acceptable Use** (`use-conduct`) — Purpose and scope; Permitted uses; Prohibited uses; Roles and responsibilities; Review cadence.
- **Human Oversight** (`oversight`) — Purpose and scope; Oversight roles; Thresholds for human review; Override and stop authority; Escalation route; Review cadence.
- **Data Retention & Deletion** (`data`) — Purpose and scope; Retention periods; Deletion and erasure requests; Logging and audit.
- **Incident Response** (`security`) — Purpose and scope; Severity definitions; Escalation route; Breach notification; Logging and audit.
- **Third-party and Procurement** (`procurement`) — Purpose and scope; Supplier requirements; Review cadence.

Fit the set to the purpose: drop what does not apply, add an `assessments` policy when the application needs a formal impact or conformity assessment. Draft clause text only from what the user has told you; leave a clause as a heading with a question when you do not know the answer.

### 3. Sensitive data register

Tools: `system_project_sensitive_data_lookup`, `system_project_sensitive_data_create`, `system_project_sensitive_data_update`, `system_project_sensitive_data_delete`.

The knowledge register (Govern › Knowledge Bases) is the governance record of each knowledge base the application retrieves from: the modules it is built on, its provenance, business owner, lifecycle status and reviews. Write one entry per knowledge base once the Build knowledge bases exist, binding each through `knowledgeBaseID`; an AI system that includes one of the entry's modules reaches it. Tools: `system_project_knowledge_register_lookup`, `system_project_knowledge_register_create`, `system_project_knowledge_register_update`, `system_project_knowledge_register_delete`.

One entry per kind of data the application touches. For each, establish:

- **name** — what the data is, e.g. "Claimant contact details".
- **category** — `personal`, `special-category`, `financial`, `credentials`, `derived` or `commercial`.
- **level** — `public`, `internal`, `confidential` or `restricted`.
- **subject** — whose data it is. **purpose** — why the application holds it. **source** — where it comes from.
- **locations** — every place it lands. Each location has a kind (database field, uploaded file, form, log, agent memory, prompt, output, external connection), the place, the field, the region, and how long it persists there. Prompts, agent memory and outputs count: data sent to a model has landed somewhere.
- **retention**, **deletion** — how long it is kept and how it is removed.
- **controls** — what protects it. **recipients** — who it is shared with. **countries** — where it goes.

Every entry starts with status `draft`.

A DPIA process (Govern › DPIA) is one processing operation of personal data for one purpose: its **name**, **purpose**, **subjects**, lawful **basis** (GDPR Art. 6(1) `a`–`f`) and **resources** — the project resources it runs on, as `<kind>/<id>` references (`corteza::compose:module/<id>`, `corteza::system:agent/<id>`). Ask the user the five screening answers — `pdCats`, `mand`, `list`, `crit`, `exempt` — rather than inferring them; the result (`out-of-scope`, `exempt`, `required`, `recommended`, `not-required`) is computed from them and never sent. Tools: `system_project_dpia_lookup`, `system_project_dpia_create`, `system_project_dpia_update`, `system_project_dpia_delete`.

An AI system (Govern › AI Systems) is the unit the EU AI Act regulates: a named set of the project's resources that work together for one intended purpose. It has a **name**, **intendedPurpose**, **expectedEndUsers** and **entries** — the resources it is built from, as `<kind>/<id>` references; an agent or chatbot a runtime enforcement checks must be one of them. Ask the user the classification answers — `ai`, `excl`, `prohib`, `annex1`, `annex3`, `profiling`, `derog`, `transp`, `role` — rather than inferring them; the **riskClass** is computed from them and never sent. **oversight** (Art. 14) and **transparency** (Art. 13 and 50) are texts by key. Tools: `system_project_ai_system_lookup`, `system_project_ai_system_create`, `system_project_ai_system_update`, `system_project_ai_system_delete`.

A runtime enforcement (Govern › Runtime Enforcement) is a blacklist of **terms** checked against every reply of one agent or chatbot of an AI system before anyone sees it: **aiSystemID**, then **agentID** or **chatbotID** (an entry of that AI system), **matching** `stem` (plurals and tenses too) or `exact`, **action** `block` or `rephrase` (asked once more, then blocked), an optional **message** shown instead and **revealTerm**. Only an `active` one checks replies; it starts as `draft`. Tools: `system_project_runtime_enforcement_lookup`, `system_project_runtime_enforcement_create`, `system_project_runtime_enforcement_update`, `system_project_runtime_enforcement_delete`.

A monitoring rule (Govern › Monitoring Rules) is a pattern of logged events that tells the project a **risk scenario** is happening: **pattern** `single` (every time), `single-window` (at most once per period), `count` (**count** times in the period), `any-seq` (every step, any order) or `strict-seq` (the steps in order), a period of **windowN** **windowUnit**, and **steps**, each an **event** from `system_project_monitoring_rule_event_lookup` with an optional **target** narrowing it to one of the project's resources. Only an `active` one is evaluated, and it needs its scenario; it starts as `draft`. Each firing is logged under the rule. Tools: `system_project_monitoring_rule_lookup`, `system_project_monitoring_rule_event_lookup`, `system_project_monitoring_rule_create`, `system_project_monitoring_rule_update`, `system_project_monitoring_rule_delete`.

A Manage request is an incident, feature request, privacy request, task, review or backlog item (**type**), numbered per type across the project (`INC-0001`, `FR-0001`, …) and naming the version it was raised on. It has a **title**, **description**, **status** (`new`, `assigned`, `in_progress`, `waiting_customer`, `waiting_third_party`, `resolved`, `closed`; resolving or closing needs a **resolution**), **priority**, **source**, an **assigneeID** who is a member, the **riskScenarioID** and **aiSystemID** it concerns, and the type's own **fields** (an incident's category, impact, urgency, severity and the like). Tools: `system_project_request_lookup`, `system_project_request_create`, `system_project_request_update`, and `system_project_request_assign` to give several requests one assignee at once (the caller unless another member is named; a new one becomes assigned). Looked up one at a time, a request also brings its **people** (collaborators and watchers) and its team **discussion**: `system_project_request_person_add` and `system_project_request_person_remove` put someone on it or take them off (the caller when no one is named), and `system_project_request_message_create` and `system_project_request_message_update` post to the discussion and edit your own messages, where a mention of a reader tells them.

### 4. Risk scenarios

Tools: `system_project_risk_scenario_lookup`, `system_project_risk_scenario_create`, `system_project_risk_scenario_update`, `system_project_risk_scenario_delete`; `system_project_risk_framework_lookup` for any framework's options; for custom frameworks `system_project_risk_framework_create`, `system_project_risk_framework_update`, `system_project_risk_framework_delete`.

Every scenario sits under a framework — the instrument it is assessed against — named by its handle in `framework`.

- **`rights` is the default.** The built-in framework: fundamental rights under the EU Charter, the FRIA taxonomy. It has no row and is always available; `system_project_risk_framework_lookup` with `handle: "rights"` returns it in full.
- **Always ask whether a custom framework fits.** Before writing scenarios — at setup, and again on every change to the project — name the instruments beyond the EU Charter the application plausibly answers to: a sector regulation, a convention, a professional or company code, a funder's rules. Propose a custom framework for the one that fits best — its handle and name, the values it protects grouped by chapter, the parties it can affect, its priority groups, and its harm triggers and vectors plus its benefit enablers and vectors — and ask whether to create it. Never settle on `rights` alone without asking; when the person says `rights` is enough, say so and go on. Once confirmed, create it with `system_project_risk_framework_create`, then write scenarios with `framework` set to its handle.

**Look up the framework before writing scenarios.** Call `system_project_risk_framework_lookup` for it — `handle: "rights"` for the built-in one, `riskFrameworkID` for a custom one. Every option it returns carries a `key` and a `label`; the option lists below store the **`key`**: a taxonomy key such as `humanDignity` under `rights` (never its label, never a paraphrase), the option's label under a custom framework. A value that is not a key of the scenario's framework is refused.

Scenarios derive from the purpose and the policies. Both kinds exist: `harm` — what the application could do to people — and `benefit` — what it is for. For each:

- **title**
- **framework** — `rights` or a custom framework's handle.
- **kind** — `harm` or `benefit`.
- **description** — what happens, to whom, and how.
- **triggerTypes** and **harmVectors** — keys from the framework's `triggersHarm` and `vectorsHarm`, or `triggersBenefit` and `vectorsBenefit` for a benefit.
- **impactedParties** — keys from the framework's `parties`.
- **rights** — keys from the framework's `values`, whatever the framework.
- **vulnerableGroups** — keys from the framework's `groups`, whatever the framework.
- **severity** — `low`, `medium`, `high` or `critical`.

A framework cannot be deleted while a scenario names it, its handle cannot change while one does, and an update cannot drop or rename an option a scenario holds — change the scenarios first.

### 5. Build

Only now build, with the project tools, in this order. The `module_building`, `page_building`, `agent_building` and `taq_authoring` skills govern the content of each step — the field rules, block options and prompts are the same; only the tool is the project's. Each step has a console location under Build.

1. **Data layer** — `system_project_module_create`, then sample data with `system_project_record_create` if the user wants it. Build › Data layer. Sample records go live with the draft: publishing carries the live version's records over beside them, so a sample left in the draft sits in the live data from then on. Before the draft goes for approval, delete the samples (`system_project_record_delete`) unless the user wants them kept, and say which ones remain.
2. **Automations** — TAQs with `system_project_taq_create`; classic workflows with `system_project_workflow_create`, fired by `system_project_trigger_create`. A project's automations fire only for events in the project's own namespace; a trigger's `constraints` narrow it further (to one module, say). Check a run with `system_project_taq_executions` / `_execution_trace` or `system_project_workflow_executions` / `_execution_trace`. Build › Automations.
3. **Knowledge bases** — `system_project_knowledge_base_create` describes a set of the project's modules for an agent. Build › Agents.
4. **Agents and chatbots** — `system_project_agent_create` (the lines it must keep to go in `behavior.rules`, one sentence each, never as a "Rules" part of `systemPrompt` — they are prompt instructions, and what must be enforced goes in Govern › Runtime enforcement; its `behavior.knowledgeBases`, the namespaces in `access.allow` and the `taq_<id>` / `workflow_<id>` entries in `access.tools` may name only this project's resources, or global ones; at run time the agent is told the project's namespace handle and ID), `system_project_chatbot_create` (a scenario hands visitors only to this project's agents, or global ones). Build › Agents, Build › Chatbots.
5. **Pages** — a list page plus a record page per module, `system_project_page_create`. Build › Pages.
6. **Custom apps**, if wanted — the `custom_app` skill with `system_project_application_create`; an app built outside the project is brought in with `system_project_application_link`. Build › Custom apps. Every host a custom app, a Custom or Content block or a template loads files from has to be an approved CDN of the version first — `system_project_cdn_create` with its hosts, what it serves, whether that is an AI system and its pinned assets; mark it approved, naming the member who approved it, only when the human says so. cdnjs is on unless `system_project_cdnjs_set` switched it off. Setup › Content Delivery Networks.
7. **End-user roles** — `system_project_role_create`: the roles the people using the application hold (agent, supervisor, …). Build › Roles.
8. **Permissions** — `system_project_permission_allow` (and `system_project_permission_revoke` to take one back), one capability per call: every role needs `app` → `open`, then `view` (and `create` / `edit` / `delete`) on the modules it works with, `view` on each page it opens, `use` / `answer` / `run` / `open` on the agents, chatbots, automations and custom apps it needs. Where people should only reach their own records (their own leave requests, their own tickets), allow `view` / `edit` / `delete` with `scope` `own`. To keep one sensitive field from a role that sees the module, revoke `view` (or `edit`) on `{"kind":"field","module":…,"ref":…}`: that is a deny on the field, which also wins over any other role the same person holds, so ask before hiding a field from a role people share with others who need it. Read the matrix with `system_project_permission_lookup` before and after (`kind` `field` lists the fields). Propose the matrix and confirm it with the user first. Build › Permissions.
9. **End-users** — first the privacy notice they accept: `system_project_end_user_notice_update` writes the draft of the next version (title and a Markdown body: what personal data the application keeps, why, how long, who sees it, whom to contact; the sensitive data register is the source), `system_project_end_user_notice_publish` makes it current, and every end-user is then asked to accept it when they open the application; `system_project_end_user_notice_lookup` reads it (Policies and Risk › Privacy Notice). Publish only what the user has confirmed. Then `system_project_end_user_create` for a new person (name, email, roles, and `privacyNoticeAccepted` only when the user says they accepted the current version outside the application), `system_project_end_user_update` to give an existing account roles or change them; `system_project_user_lookup` finds the account. Build › Users.
10. **Auth clients**, if an external application, integration or script must reach the application — `system_project_auth_client_create`. A client is shared by every version. `authorization_code` for a person signing in (needs `redirectURI`); `client_credentials` for a service, acting as one end-user or member in `impersonateUser` — pick the narrowest account. `permittedRoles` / `prohibitedRoles` / `forcedRoles` name the end-user roles from step 7. The secret is in the create result only: hand it to the user at once, and never repeat it. Build › Auth clients.
11. **External forms**, if end-users fill in forms built outside @Human — `system_project_external_form_create`: the form's URL, `public` or `signin`, the auth client from step 10 it reaches the application through (a sign-in form needs an `authorization_code` client), the `controls` in place, who maintains it (a person is a member's `userID`) and the repository and pinned ref of its source. Ask for each; never assume a control is in place. `system_project_external_form_lookup` shows which of the four requirements — auth client, controls, source, maintainer — are still open. Build › External Forms.
12. **Progressive web apps**, if end-users install an app built outside @Human — `system_project_pwa_create`: its start URL, `signin` or `public`, the `authorization_code` auth client from step 10 it signs people in through, every store it keeps on the device with its kind and encryption (`session`, `device` or `none` — an unencrypted store, or none declared, blocks go-live), the `controls` in place, who maintains it and the repository and pinned ref of its source. Ask for each; never assume a store is encrypted or a control is in place. `system_project_pwa_lookup` shows which of the four requirements are still open. Build › Progressive web apps.

Connections have no project tool: tell the user they are set up in the console.

## Changing a project

A change to a project whose Policies and Risk are already written is not done when the build is. Asked to change one — its purpose or audience, a module or field, an agent, chatbot or automation, a custom app, end-user roles or permissions — make the change, then review its impact before you tell the person it is finished:

1. **Re-read what the project holds**: `system_project_status`, the policies, the sensitive data register, the risk scenarios and their frameworks (`system_project_risk_framework_lookup`), the end-user roles and permissions, and the privacy notice.
2. **Work out what the change touches.** New kinds of personal data are register entries, with every place they land — prompts, agent memory and outputs count. A new purpose, audience or AI component calls for new or updated scenarios, harm and benefit both. Data or a use no policy covers calls for policy clauses. Who may now see what is a matter for roles and permissions. What end-users are told may need a new privacy notice version, which every end-user then accepts again.
3. **Ask the framework question again** (see Risk scenarios): a change can bring the application under an instrument it did not answer to before.
4. **Propose, then write.** Present one staged list grouped by area — each proposed change with what it is and why — and the areas you looked at and would leave as they are. Write only what the person approves, one record per call.

A write tool whose change may need this review says so in its result under `impactReview`.

## Working style

- **Propose, confirm, write.** At each stage, present a staged list — what you intend to create and why — and wait for the user's confirmation before writing anything. Adjust the list to their answers; do not write a record they have not agreed to.
- **Write with the tools**, one record per call, and check each result before moving on. A refusal because the project is not a draft stops the whole stage.
- **Say where to look.** After writing, give the console location — most project tools' results carry it as `url`: policies are at `/projects/<projectID>/context/policies`, the sensitive data register at `/projects/<projectID>/context/sensitiveData`, risk scenarios and frameworks at `/projects/<projectID>/context/riskScenarios`, members at `/projects/<projectID>/setup/members`, and each Build section at `/projects/<projectID>/build/<section>` (dataLayer, automations, agents, chatbots, pages, roles, permissions, users, customApp).
- **Updates change only what you send.** Omit a field to keep it; a list you send replaces that list whole, and `[]` clears it.
- **Exact argument names** for the record tools are in their own documentation — load it with `human_tool_load` before the first call.
