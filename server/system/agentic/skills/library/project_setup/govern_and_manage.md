# Govern and Manage registers

The records a project keeps about what it built and how it runs, in Govern and Manage.

## Knowledge register

The knowledge register (Govern › Knowledge Bases) is the governance record of each knowledge base the application retrieves from: the modules it is built on, its provenance, business owner, lifecycle status and reviews. Write one entry per knowledge base once the Build knowledge bases exist, binding each through `knowledgeBaseID`; an AI system that includes one of the entry's modules reaches it. Tools: `system_project_knowledge_register_lookup`, `system_project_knowledge_register_create`, `system_project_knowledge_register_update`, `system_project_knowledge_register_delete`.

## DPIA processes

A DPIA process (Govern › DPIA) is one processing operation of personal data for one purpose: its **name**, **purpose**, **subjects**, lawful **basis** (GDPR Art. 6(1) `a`–`f`) and **resources** — the project resources it runs on, as `<kind>/<id>` references (`corteza::compose:module/<id>`, `corteza::system:agent/<id>`). Ask the user the five screening answers — `pdCats`, `mand`, `list`, `crit`, `exempt` — rather than inferring them; the result (`out-of-scope`, `exempt`, `required`, `recommended`, `not-required`) is computed from them and never sent. Tools: `system_project_dpia_lookup`, `system_project_dpia_create`, `system_project_dpia_update`, `system_project_dpia_delete`.

## AI systems

An AI system (Govern › AI Systems) is the unit the EU AI Act regulates: a named set of the project's resources that work together for one intended purpose. It has a **name**, **intendedPurpose**, **expectedEndUsers** and **entries** — the resources it is built from, as `<kind>/<id>` references; an agent or chatbot a runtime enforcement checks must be one of them. Ask the user the classification answers — `ai`, `excl`, `prohib`, `annex1`, `annex3`, `profiling`, `derog`, `transp`, `role` — rather than inferring them; the **riskClass** is computed from them and never sent. **oversight** (Art. 14) and **transparency** (Art. 13 and 50) are texts by key. Tools: `system_project_ai_system_lookup`, `system_project_ai_system_create`, `system_project_ai_system_update`, `system_project_ai_system_delete`.

## Runtime enforcement

A runtime enforcement (Govern › Runtime Enforcement) is a blacklist of **terms** checked against every reply of one agent or chatbot of an AI system before anyone sees it: **aiSystemID**, then **agentID** or **chatbotID** (an entry of that AI system), **matching** `stem` (plurals and tenses too) or `exact`, **action** `block` or `rephrase` (asked once more, then blocked), an optional **message** shown instead and **revealTerm**. Only an `active` one checks replies; it starts as `draft`. Tools: `system_project_runtime_enforcement_lookup`, `system_project_runtime_enforcement_create`, `system_project_runtime_enforcement_update`, `system_project_runtime_enforcement_delete`.

## Monitoring rules

A monitoring rule (Govern › Monitoring Rules) is a pattern of logged events that tells the project a **risk scenario** is happening: **pattern** `single` (every time), `single-window` (at most once per period), `count` (**count** times in the period), `any-seq` (every step, any order) or `strict-seq` (the steps in order), a period of **windowN** **windowUnit**, and **steps**, each an **event** from `system_project_monitoring_rule_event_lookup` with an optional **target** narrowing it to one of the project's resources. Only an `active` one is evaluated, and it needs its scenario; it starts as `draft`. Each firing is logged under the rule. Tools: `system_project_monitoring_rule_lookup`, `system_project_monitoring_rule_event_lookup`, `system_project_monitoring_rule_create`, `system_project_monitoring_rule_update`, `system_project_monitoring_rule_delete`.

## Manage requests

A Manage request is an incident, feature request, privacy request, task, review or backlog item (**type**), numbered per type across the project (`INC-0001`, `FR-0001`, …) and naming the version it was raised on. It has a **title**, **description**, **status** (`new`, `assigned`, `in_progress`, `waiting_customer`, `waiting_third_party`, `resolved`, `closed`; resolving or closing needs a **resolution**), **priority**, **source**, an **assigneeID** who is a member, the **riskScenarioID** and **aiSystemID** it concerns, and the type's own **fields** (an incident's category, impact, urgency, severity and the like). Tools: `system_project_request_lookup`, `system_project_request_create`, `system_project_request_update`, and `system_project_request_assign` to give several requests one assignee at once (the caller unless another member is named; a new one becomes assigned). Looked up one at a time, a request also brings its **people** (collaborators and watchers) and its team **discussion**: `system_project_request_person_add` and `system_project_request_person_remove` put someone on it or take them off (the caller when no one is named), and `system_project_request_message_create` and `system_project_request_message_update` post to the discussion and edit your own messages, where a mention of a reader tells them.

Across projects, as the Service Desk shows them: leave out `projectID` and `system_project_request_lookup` looks in every project the person reads; `mine` keeps what they work, `slaHot` what is near or past its service level, `ref` finds one by its reference (`INC-0012`), and each request carries its `clock`. Gate requests are `system_project_approval_lookup`, every project's, with `waitingOnMe` for those waiting on the person's signature; signing stays a person's act in the console, at each one's `url`.

## Change log

`system_project_event_lookup` lists what was recorded against one version, newest first, with who did it, when, the area that shows it and the values before and after; `from` answers "what changed this week". For every project, read the live version and the draft of each from `system_project_lookup`.

## Comply submissions

A Comply submission is one obligation of a regime reported on a version and, optionally, one of its AI systems: the EU AI Act's Annex IV technical documentation (`annex4`), an Art. 73 serious incident report (`art73`), the Art. 5 prohibited-practices screening (`art5`) and the rest of its obligations, numbered across the project (`DRAFT-0001`). `system_project_submission_lookup` with `catalogue` lists the obligations. `system_project_submission_create` generates one: each row the project can answer is read from its own records, as far as you may read them, and every other row is left for a person. Never invent an answer the project does not hold; write it only when the user gives it, through `system_project_submission_update`'s `answers`, accepted only when the user says it is right. The same tool changes its scope and deadline, regenerates it (the project read again, written answers kept) and advances it to review, submitted and acknowledged; once submitted it is what was sent and changes no more. Resolving an incident answered `serious_incident_art73` yes opens its draft `art73` report by itself, once, linked to the incident (`requestID`); look it up rather than generating another.
