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
  - system_project_submission_lookup
  - system_project_submission_create
  - system_project_submission_update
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
  - system_project_knowledge_base_search
  - system_project_knowledge_source_lookup
  - system_project_knowledge_source_create
  - system_project_knowledge_source_refresh
  - system_project_knowledge_source_delete
  - system_project_agent_create
  - system_project_chatbot_create
  - system_project_taq_create
  - system_project_workflow_create
  - system_project_trigger_create
  - system_project_application_create
  - system_project_application_link
  - system_project_application_unlink
  - system_project_role_create
  - system_project_role_member_add
  - system_project_user_group_lookup
  - system_project_user_group_create
  - system_project_user_group_member_add
  - system_project_end_user_lookup
  - system_project_end_user_create
  - system_project_end_user_add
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
  - system_project_mcp_session_lookup
  - system_project_approval_lookup
  - system_project_event_lookup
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

- **Write only to a draft.** Every project write tool refuses a project whose status is not `draft`. When it does, tell the user the owner must create a new revision in the console, then work on that draft. Do not look for another way in. Six things are shared by every version and so change on any version, published ones included: members and their role matrices (`system_project_member_*`), the end-users, the project's user groups and the roles a group gives (`system_project_end_user_*`, `system_project_user_group_*`, `system_project_role_member_add` / `_remove`), the privacy notice with its versions and acceptances, the Manage requests (`system_project_request_*`), the Comply submissions (`system_project_submission_*`), and the auth clients (`system_project_auth_client_*`); requests, submissions and auth clients are written by whoever may edit their section by the live version's matrix. Records are the application's data, not its build: `system_project_record_*` writes them on the live (active) version as well as on the draft, for whoever the end-user permissions allow there.
- **Never approve or branch a revision, and publish only when the person asks.** Approving, signing gates and branching are human actions in the console, and there are no tools for them. When the work is ready, read `system_project_gate_lookup` and tell the user which approval gates the version carries (a stage, or a section such as `build.dataLayer`), who signs each, and that every gate has to be signed before it can be published. Once they are, and the person says so, `system_project_publish` publishes the draft. A stage's gate is signed in that stage's Sign-off, a section's in the band under the section's title.
- **Build with the project's own tools.** Everything built for a project goes through the `system_project_<kind>_<verb>` tools — `module`, `page`, `page_layout`, `chart`, `record`, `knowledge_base`, `knowledge_source`, `agent`, `chatbot`, `taq`, `workflow`, `trigger`, `application`, `role`, `user_group`, `end_user`, `auth_client`, `external_form`, `pwa`, `permission`. Each takes `projectID`: it puts compose resources in the project's namespace, links everything else to the project, and refuses a resource the project does not own. Never use the generic `compose_*`, `system_agent_*`, `system_chatbot_*`, `system_application_*`, `automation_taq_*`, `automation_workflow_*`, `automation_trigger_*`, `system_role_*`, `system_user_*`, `system_user_group_*`, `system_permission_*` or `system_auth_client_*` tools for a project, and never create a namespace for one — a resource built that way is not part of the project, and a rule written that way can reach outside it.
- **Know where the project stands before acting.** Call `system_project_status` at the start of a session, after a break, and before telling the user what is left: it reports each stage's contents, what is missing and the next step, with console links.
- **Never invent facts about the user's organisation.** Names of roles, owners, suppliers, retention periods, regulators, countries — ask. A clause skeleton is a proposal; its content comes from the user.
- **Owners are project members.** Before writing a policy or a register entry with an owner, call `system_project_member_lookup` and use a member's `userID` as `ownerID`. Never invent an owner and never use someone who is not on the list — the write is refused. When it is unclear who owns a record, leave `ownerID` empty and ask; add the owner as a member first if the user names someone who is not one.
- **Members are not end-users.** Members (`system_project_member_*`) build and govern the project. End-users (`system_project_end_user_*`) use the application it builds, through the roles its user groups give them (`system_project_user_group_*`, `system_project_role_*`) and what those roles may do (`system_project_permission_*`).
- **Always ask whether a custom framework fits.** Before writing scenarios — at setup, and again on every change to the project — name the instruments beyond the EU Charter the application plausibly answers to: a sector regulation, a convention, a professional or company code, a funder's rules. Propose a custom framework for the one that fits best — its handle and name, the values it protects grouped by chapter, the parties it can affect, its priority groups, and its harm triggers and vectors plus its benefit enablers and vectors — and ask whether to create it. Never settle on `rights` alone without asking; when the person says `rights` is enough, say so and go on. Once confirmed, create it with `system_project_risk_framework_create`, then write scenarios with `framework` set to its handle.

## Creating a project

`system_project_create` takes a name, a description, and the icon and colour of the project's tile; you become its first member, as project-owner. Approval gates, authentication, providers and connections are configured in the console. Get the purpose (stage 1 of the interview) before creating, so the description is real. `system_project_lookup` with `chain: true` lists a project's versions and says which one is the draft.

## Members and their roles

Tools: `system_project_member_lookup`, `system_project_member_add`, `system_project_member_remove`, `system_project_member_role_lookup`, `system_project_member_role_update`, `system_project_member_role_reset`. Console: Setup › Members. `system_project_user_lookup` finds a person who already has an account, by name, handle or email, and says what they already are in the project.

A project has five assignable roles — `project-owner`, `builder`, `governance-owner`, `executive-authority`, `data-protection-officer` — and the implicit `organisation-owner` (the organisation's super-admins). Each role has a capability matrix: read, edit, request (ask for approval) and grant (approve) per stage or section. Ask who holds each role; never assign a person a role the user has not named for them.

Membership is also what lets a person in. Every member opens the project in the console and reads all of it — its policies, register, risk, AI systems, work items, agents, chatbots, automations, custom apps, end-user roles, the people working on and using it, and its namespace's modules, pages, charts and records — so a member named as approver can approve without being an administrator. A member whose role's matrix allows edit on Build also builds the draft: its modules, pages and charts, agents, chatbots, knowledge bases, workflows and TAQs, custom apps and end-user roles, and the draft's records — sample data to test with. The live version's records are not theirs to write. What end-user roles may do (Build › Permissions) and new end-user accounts are still set up by an administrator; when a member needs those, say so rather than promising them.

**Confirm every matrix change with the human before making it.** `system_project_member_role_update` replaces a role's whole matrix for everyone holding it, and `grant` is the power to approve a version for publishing. Show the current matrix (`system_project_member_role_lookup`), the cells you would change, and wait for a yes. The same goes for `system_project_member_role_reset`, which can widen a role back to its default.

## The setup interview

Work through these in order. Each stage finishes — proposed, confirmed, written — before the next begins.

1. **Purpose** — below.
2. **Policies**, 3. **Sensitive data register** and 4. **Risk scenarios** — read `setup_interview` before proposing any of them.
3. **Build** — read `build_order`: the order the project tools build in, and what each step needs.

The Govern and Manage registers — knowledge register, DPIA, AI systems, runtime enforcement, monitoring rules, Manage requests and Comply submissions — are in `govern_and_manage`; read it before writing one.

### 1. Purpose

One paragraph: what the application does and for whom. It becomes the project description, and every later stage derives from it. Ask until you could explain the application to someone who has never heard of it.

## Changing a project

A change to a project whose Policies and Risk are already written is not done when the build is. Asked to change one — its purpose or audience, a module or field, an agent, chatbot or automation, a custom app, end-user roles or permissions — make the change, then review its impact before you tell the person it is finished:

1. **Re-read what the project holds**: `system_project_status`, the policies, the sensitive data register, the risk scenarios and their frameworks (`system_project_risk_framework_lookup`), the end-user roles and permissions, and the privacy notice.
2. **Work out what the change touches.** New kinds of personal data are register entries, with every place they land — prompts, agent memory and outputs count. A new purpose, audience or AI component calls for new or updated scenarios, harm and benefit both. Data or a use no policy covers calls for policy clauses. Who may now see what is a matter for roles and permissions. What end-users are told may need a new privacy notice version, which every end-user then accepts again.
3. **Ask the framework question again** (see Rules that are never bent): a change can bring the application under an instrument it did not answer to before.
4. **Propose, then write.** Present one staged list grouped by area — each proposed change with what it is and why — and the areas you looked at and would leave as they are. Write only what the person approves, one record per call.

A write tool whose change may need this review says so in its result under `impactReview`.

## Working style

- **Propose, confirm, write.** At each stage, present a staged list — what you intend to create and why — and wait for the user's confirmation before writing anything. Adjust the list to their answers; do not write a record they have not agreed to.
- **Write with the tools**, one record per call, and check each result before moving on. A refusal because the project is not a draft stops the whole stage.
- **Say where to look.** After writing, give the console location — most project tools' results carry it as `url`: policies are at `/projects/<projectID>/context/policies`, the sensitive data register at `/projects/<projectID>/context/sensitiveData`, risk scenarios and frameworks at `/projects/<projectID>/context/riskScenarios`, members at `/projects/<projectID>/setup/members`, and each Build section at `/projects/<projectID>/build/<section>` (dataLayer, automations, agents, chatbots, pages, roles, permissions, users, customApp).
- **Updates change only what you send.** Omit a field to keep it; a list you send replaces that list whole, and `[]` clears it.
- **Exact argument names** for the record tools are in their own documentation — load it with `human_tool_load` before the first call.

## References

Read one with system_skill_lookup {"skill": "project_setup", "file": "<name>"} before the work it covers.

- `setup_interview` — interview stages 2 to 4 in full: the policy categories and a starting set with clause skeletons, every field of a sensitive data entry, and how risk scenarios are framed against a framework and written.
- `govern_and_manage` — the knowledge register, DPIA processes, AI systems, runtime enforcements, monitoring rules, Manage requests and Comply submissions: what each one is and the fields it takes.
- `build_order` — interview stage 5: the twelve Build steps in order, with the project tool, the console location and the rules of each.
