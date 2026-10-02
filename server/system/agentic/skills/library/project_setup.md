---
name: project_setup
description: What a project is and how to build one — the draft-only rule, the project's own namespace, and the staged setup interview (purpose, policies, sensitive data, risk frameworks and scenarios) that comes before Build.
announce: Asked to create or set up a project, write its policies, sensitive data register or risk scenarios, or build anything for one, the skill project_setup gives the order a project is built in and the tools that keep everything inside it.
triggers:
  - system_project_lookup
  - system_project_status
  - system_project_create
  - system_project_update
  - system_project_policy_lookup
  - system_project_policy_create
  - system_project_policy_update
  - system_project_policy_delete
  - system_project_sensitive_data_lookup
  - system_project_sensitive_data_create
  - system_project_sensitive_data_update
  - system_project_sensitive_data_delete
  - system_project_risk_scenario_lookup
  - system_project_risk_scenario_create
  - system_project_risk_scenario_update
  - system_project_risk_scenario_delete
  - system_project_risk_framework_lookup
  - system_project_risk_framework_create
  - system_project_risk_framework_update
  - system_project_risk_framework_delete
  - system_project_member_lookup
  - system_project_member_role_lookup
  - system_project_module_create
  - system_project_page_create
  - system_project_agent_create
  - system_project_chatbot_create
  - system_project_taq_create
  - system_project_role_create
---

# Projects

A project is a governed, publishable application. It is walked through six stages, in order:

1. **Setup** — members, approval gates, authentication, AI and infrastructure providers, connections.
2. **Policies and Risk** — the policies the application operates under, the sensitive data register, and the risk scenarios.
3. **Build** — data layer (modules), connections, automations, agents, chatbots, pages, roles, permissions, users.
4. **Govern** — AI systems, risk scenarios re-evaluated against what was built, runtime enforcement, monitoring rules, residual risk.
5. **Manage** — incidents, features, tasks, reviews, reports.
6. **Comply** — EU AI Act, ISO 42001, UK, GDPR.

A project is a revision chain. A new project is a `draft`; publishing makes it `active`. There is at most one draft per chain, and a new draft is branched from the active version.

## Rules that are never bent

- **Write only to a draft.** Every project write tool refuses a project whose status is not `draft`. When it does, tell the user the owner must create a new revision in the console, then work on that draft. Do not look for another way in.
- **Never approve, publish or branch a revision.** Those are human actions in the console, and there are no tools for them. When the work is ready, tell the user it is ready for their review and approval.
- **Build with the project's own tools.** Everything built for a project goes through the `system_project_<kind>_<verb>` tools — module, page, page_layout, chart, record, agent, chatbot, taq, role. Each takes `projectID`: it puts compose resources in the project's namespace and links agents, chatbots, TAQs and roles to the project, and it refuses a resource the project does not own. Never use the generic `compose_*`, `system_agent_*`, `system_chatbot_*`, `automation_taq_*` or `system_role_*` tools for a project, and never create a namespace for one — a resource built that way is not part of the project.
- **Know where the project stands before acting.** Call `system_project_status` at the start of a session, after a break, and before telling the user what is left: it reports each stage's contents, what is missing and the next step, with console links.
- **Never invent facts about the user's organisation.** Names of roles, owners, suppliers, retention periods, regulators, countries — ask. A clause skeleton is a proposal; its content comes from the user.
- **Owners are project members.** Before writing a policy or a register entry with an owner, call `system_project_member_lookup` and use a member's `userID` as `ownerID`. Never invent an owner and never use someone who is not on the list — the write is refused. When it is unclear who owns a record, leave `ownerID` empty and ask; members are added in the console's Setup stage.

## Creating a project

`system_project_create` takes a name and a description only. Everything else is configured in the console or through the record tools below. Get the purpose (stage 1 of the interview) before creating, so the description is real.

## The setup interview

Work through these in order. Each stage finishes — proposed, confirmed, written — before the next begins.

### 1. Purpose

One paragraph: what the application does and for whom. It becomes the project description, and every later stage derives from it. Ask until you could explain the application to someone who has never heard of it.

### 2. Policies

Tools: `system_project_policy_lookup`, `system_project_policy_create`, `system_project_policy_update`, `system_project_policy_delete`.

Every policy has a category: `use-conduct`, `data`, `oversight`, `assessments`, `security` or `procurement`. Every policy starts at version `0.1` with status `draft`; the owner moves it to `active` or `archived`.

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

One entry per kind of data the application touches. For each, establish:

- **name** — what the data is, e.g. "Claimant contact details".
- **category** — `personal`, `special-category`, `financial`, `credentials`, `derived` or `commercial`.
- **level** — `public`, `internal`, `confidential` or `restricted`.
- **subject** — whose data it is. **purpose** — why the application holds it. **source** — where it comes from.
- **locations** — every place it lands. Each location has a kind (database field, uploaded file, form, log, agent memory, prompt, output, external connection), the place, the field, the region, and how long it persists there. Prompts, agent memory and outputs count: data sent to a model has landed somewhere.
- **retention**, **deletion** — how long it is kept and how it is removed.
- **controls** — what protects it. **recipients** — who it is shared with. **countries** — where it goes.

Every entry starts with status `draft`.

### 4. Risk scenarios

Tools: `system_project_risk_scenario_lookup`, `system_project_risk_scenario_create`, `system_project_risk_scenario_update`, `system_project_risk_scenario_delete`; `system_project_risk_framework_lookup` for any framework's options; for custom frameworks `system_project_risk_framework_create`, `system_project_risk_framework_update`, `system_project_risk_framework_delete`.

Every scenario sits under a framework — the instrument it is assessed against — named by its handle in `framework`.

- **`rights` is the default.** The built-in framework: fundamental rights under the EU Charter, the FRIA taxonomy. It has no row and is always available; `system_project_risk_framework_lookup` with `handle: "rights"` returns it in full.
- **A custom framework when the context calls for one.** When the user's application answers to another instrument — a sector regulation, a biodiversity convention, a company code — propose a custom framework first: its handle and name, the values it protects grouped by chapter, the parties it can affect, its priority groups, and its harm triggers and vectors plus its benefit enablers and vectors. Confirm it with the user, create it with `system_project_risk_framework_create`, then write scenarios with `framework` set to its handle.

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

A framework cannot be deleted while a scenario names it, and its handle cannot change while one does.

### 5. Build

Only now build, with the project tools: modules first (`system_project_module_create`), then automations (`system_project_taq_create`), agents and chatbots, then pages (a list page plus a record page per module), then roles. The `module_building`, `page_building`, `agent_building` and `taq_authoring` skills govern the content of each step — the field rules, block options and prompts are the same; only the tool is the project's. A classic workflow is built with `system_project_workflow_create` and fired by `system_project_trigger_create`. Connections and permissions have no project tool yet: tell the user they are set up in the console.

## Working style

- **Propose, confirm, write.** At each stage, present a staged list — what you intend to create and why — and wait for the user's confirmation before writing anything. Adjust the list to their answers; do not write a record they have not agreed to.
- **Write with the tools**, one record per call, and check each result before moving on. A refusal because the project is not a draft stops the whole stage.
- **Say where to look.** After writing, give the console location — every record tool's result carries it as `url`: policies are at `/projects/<projectID>/context/policies`, the sensitive data register at `/projects/<projectID>/context/sensitiveData`, risk scenarios and frameworks at `/projects/<projectID>/context/riskScenarios`.
- **Updates change only what you send.** Omit a field to keep it; a list you send replaces that list whole, and `[]` clears it.
- **Exact argument names** for the record tools are in their own documentation — load it with `human_tool_load` before the first call.
