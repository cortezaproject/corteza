# The setup interview: policies, sensitive data and risk scenarios

Stages 2 to 4 of the project_setup interview. Each stage finishes — proposed, confirmed, written — before the next begins.

## 2. Policies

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

## 3. Sensitive data register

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

## 4. Risk scenarios

Tools: `system_project_risk_scenario_lookup`, `system_project_risk_scenario_create`, `system_project_risk_scenario_update`, `system_project_risk_scenario_delete`; `system_project_risk_framework_lookup` for any framework's options; for custom frameworks `system_project_risk_framework_create`, `system_project_risk_framework_update`, `system_project_risk_framework_delete`.

Every scenario sits under a framework — the instrument it is assessed against — named by its handle in `framework`.

- **`rights` is the default.** The built-in framework: fundamental rights under the EU Charter, the FRIA taxonomy. It has no row and is always available; `system_project_risk_framework_lookup` with `handle: "rights"` returns it in full.
- **Ask whether a custom framework fits** before writing scenarios — the rule is in project_setup's Rules that are never bent.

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
