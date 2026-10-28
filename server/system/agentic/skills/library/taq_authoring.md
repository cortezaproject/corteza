---
name: taq_authoring
description: Writing a TAQ — where the function and trigger vocabularies come from, what a stored-but-not-running TAQ looks like, and how expression scope and map literals go wrong.
triggers:
  - automation_taq_create
  - automation_taq_update
  - automation_taq_lookup
  - automation_taq_delete
  - automation_taq_undelete
  - automation_event_type_lookup
  - automation_taq_construct_lookup
  - automation_taq_script_test
---

# Authoring a TAQ

TAQ is Trigger Action Query. It is a graph: **triggers** say what starts it,
**steps** say what it does, **paths** connect them. `automation_taq_create`
takes all three in one call.

Executing one is a different skill — see `automation`.

## Look the vocabulary up first, from the right place

`automation_taq_construct_lookup` is the authority and returns both halves in
one call:

- `functions` — every `ref` a function or iterator step may name, with its
  parameters, their exact type names, and which are required.
- `triggers` — every legal `resourceType`/`eventType` pair.

**Do not use `automation_workflow_function_lookup`.** That is the workflow
function registry; most of its 93 entries do not exist in a TAQ, and a step
naming one stores fine and never runs. It also keys its parameters by `name`
where the construct library keys them by `argumentName`, so an argument list
carried across is wrong even where the ref exists in both.

A ref that is not in the library comes back as a `function.unknown` issue that
names the near matches, so a singular/plural slip corrects itself.

`automation:trigger:agentic` + `onAgentic` is the pair `automation_taq_exec`
runs, so give the TAQ one if you want to be able to test it. The
`compose:record` and `system:user` pairs fire on real events.

## Trigger constraints are typed values

A `compose:record` trigger names its namespace and module in `constraints`.
Every value is an object with a type, never a bare string:

```json
"constraints": [
  {"name": "namespace", "values": [{"@type": "ID", "@value": "<namespace ID>"}]},
  {"name": "module", "values": [{"@type": "ID", "@value": "<module ID>"}]}
]
```

`@type` is `ID` (the ID as a string of digits) or `Handle` (the namespace slug
or module handle); the `triggers` catalogue lists each constraint and the types
it takes. A TAQ that belongs to a project fires only for events in that
project's own namespace whatever its constraints say, and a constraint naming
another project's namespace or module is refused.

## The smallest thing that runs

One trigger, one function step, `"paths": []`. A lone unconnected trigger and a
lone unconnected step are wired together for you and termination is added.
More than one of either without paths gives a `graph.ambiguousEntry` issue.

## Stored is not running, and running is not working

- A TAQ whose graph fails validation is **still stored and still returns
  success**. What is wrong comes back under `issues`. Any issue at all, of any
  severity, leaves `runnable` false, and `automation_taq_exec` then answers
  "manager: executable not found" — which means the TAQ has issues, not that
  the ID is wrong. **No `issues` key at all is the clean result.**
- `enabled` defaults to true, which arms the triggers immediately. `false`
  authors without arming, but a disabled TAQ also refuses `automation_taq_exec`.
- After running, read `automation_taq_execution_trace`. `exec` reports status
  only, and a `completed` status with no working frames — nothing, or only
  `trigger` and `termination` frames — means no step ran.

A frame carries what it resolved under `args`. That is where you confirm an
expression evaluated to what you meant, and it is the fastest way to see a
filter that came out wrong.

## Arguments

Bind by `argumentName`, spelled exactly as the construct library lists it, and
supply every required parameter. `type` is compared literally against that
parameter's `types` array — omitting it is the same as sending `""` and fails.

Three ways to give a value:

- `"value"` — a literal.
- `"source"` + `"scope"` — an earlier step's output, `scope` being the
  producing step's handle. `source` is a bare variable name; a dotted path
  there yields `""` without an error, so a path is an `expr`.
- `"expr"` + `"scope"` — computed.

**An `expr` is evaluated inside its own `scope`, and without one that is the
trigger's.** So inside an iterator body the record variable is still the
trigger's record; reaching the loop item means giving that argument the
iterator's handle as `scope`. One expression sees one scope, so a formula
needing both the trigger's record and the loop item cannot be one expression —
split it across arguments, or compute it in a module field value expression
instead (see `field_expressions`).

The trigger scope also carries `invoker` and `runner`, so `invoker.email` is an
expression, not a parameter name.

## Map literals: quote the keys

A `values` argument for `composeRecordsCreate` is a KV, and the obvious literal
is wrong:

```
{"full_name": full_name, "stage": "applied"}   ✅ {"full_name":"Grace","stage":"applied"}
{full_name: full_name}                          ❌ {"Grace":"Grace"}
```

An unquoted key is evaluated as an expression like any other term, so the key
becomes the value. The run then fails with `no such field Grace` — the error
names the _value_ where you expect a field name, which is the tell.

A plain JSON object under `"value"` works too, when the contents are static.

## Record references in a filter

A Record-ref field holds the target's ID as a string, not a record, so a query
over them is string concatenation: `"card = " + record.values.card`. Writing
`record.values.card.recordID` yields nothing, the query matches nothing, and an
iterator over it runs **zero times in silence** — no error, no issue, and the
execution still reports completed. Only the absence of body frames after the
iterator's own frame shows it.

## Script steps

When expressions and the record functions cannot say it, a `scriptRun` step
runs JavaScript: `async function exec(args, ctx) { … }`, with `source`
(String), `args` (Vars) and `timeout` (Integer seconds, default 5, at most 30).
Its `result` and `logs` are outputs for later steps.

- Write the source with `automation_taq_script_test` first. It is a dry run:
  finds are real, while saves, deletes and notifies come back as `would …`
  log lines. A script that throws answers with `error` set, not a failed call.
- In a project, modules are handles resolved in the running version's
  namespace, so the step survives a clone into a new draft. Outside a project
  every call names `{namespace: '<handle>'}`.
- A failed step's error carries the lines it logged, so `ctx.log` before the
  risky part is how a failure explains itself in the trace.
- Only the timeout guards a run; memory is not limited. A result over 16 KB
  fails the step rather than being cut.
