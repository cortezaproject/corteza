---
name: corredor_scripting
description: Corredor server scripts — what can be inspected, tested and run over MCP, how to read what a run logged, how to wire a script to a button or a TAQ, and how to hand a person a script file to deploy.
triggers:
  - system_script_lookup
  - system_script_exec
---

# Corredor scripts

A Corredor script is a JavaScript file that runs inside Corredor, the script
runner beside the server. A **server script** runs there when its trigger
matches — a record about to be created, a page button, an interval — and
calls the API with the token of whoever triggered it, or of its `runAs` user.
(Client scripts run in the browser and are not reached by these tools.)

A script is named by its path in the extension and its export:
`/server-scripts/SystemPing.js:default`. That name is what a page button, a
TAQ step and both tools take.

**A script is a file an administrator deploys. No tool creates, edits or
deletes one.** What you can do over MCP is read the scripts Corredor has
loaded, test or run one, read what its runs logged, wire it into a page or a
TAQ, and write a script file for a person to deploy.

## Find it first

`system_script_lookup` with no arguments lists the server scripts you may
run: name, label, triggers in one line each, `manual` (it has an `onManual`
trigger, so a button, a TAQ step or a `run` can fire it), `iterator`, and
`errors`.

- A script with `errors` failed to load and never runs. The error is the
  file's, so the fix is a new file, not a retry.
- The list holds only what your roles may run. A script whose `security`
  denies one of your roles is left out, so a missing name is not proof that
  nothing is deployed.
- `corredor` in the response says whether Corredor is enabled and connected.
  An empty list with `enabled: false` means scripts are off on this server.

With `script`, the lookup returns the whole definition — triggers with their
constraints, `security` (`runAs`, `allow`, `deny`) — and `references`: the
Automation buttons that name it and the TAQ steps that run it. The reference
search reads at most 100 namespaces, 2000 pages and 500 TAQs that you can read;
`complete: false` means it stopped early, not that there is nothing more.

## Test before you run

`system_script_exec` defaults to `mode: test`. A test runs any script once,
outside its trigger, and applies nothing it returns: no record is saved and no
save is refused because of it. Give it the event the script expects:

- system target (the default): `onManual`, `onInterval` or `onTimestamp`;
- a record (`namespace`, `module` and `record` together): `onManual`,
  `beforeCreate`, `beforeUpdate`, `beforeDelete`, `afterCreate`, `afterUpdate`
  or `afterDelete`. The script gets the record as stored and the response's
  `record` is the record as the script left it.

**A test is not a sandbox.** What the script does through the API itself —
`Compose.saveRecord`, `Compose.sendMail`, a role change — happens for real.
Read the script's description, and its `exec` if a person can show it to you,
before testing one that writes.

Testing needs the `corredor-scripts.test` permission; listing and reading runs
need `corredor-scripts.search`.

## Run

`mode: run` fires the script's manual trigger, the way a page button does, so
the script needs an `onManual` trigger on the target:

- system target: a trigger for `system` — `on('manual')` with no `for(…)`
  binds there. This is the same call a TAQ `corredorExec` step makes.
- record target: a trigger for `compose:record`. The record it hands back is
  returned in `record` and **is not saved**. On a page, the button shows those
  values in the form and the person saves them; a script that has to persist a
  change calls `Compose.saveRecord` itself.

A script bound to `compose` alone (the trigger a button on a non-record page
uses) cannot be `run` here; `test` it at system level instead.

`args` (system target only) is a JSON object the script receives beside the
event's own arguments. A system-level `result` is those arguments with what the
script returned merged in, so `return { pong: … }` comes back as
`result.pong`.

## Read what happened

Every run and test answers with `run`: `runID`, `status`, `logs`, `error`,
`stack`, `traceID`, `durationMs`.

- **A script that throws is not a failed call.** The call succeeds with
  `status: failed`, the lines it logged before it failed, the error and the
  stack. Read them and fix the file.
- `aborted` means the script returned `false`: on a `before…` trigger that
  refuses the save, which is a result, not a fault.
- The call itself fails only when the script never started: an unknown name,
  no manual trigger for the target, load errors, a role the script denies, or
  a record you cannot read.
- `logs` are the lines the script wrote with `ctx.log` (or `ctx.console`),
  oldest first, cut at 500 lines, 2 KB a line and 64 KB in all.

Runs fired by anything else — a button, a TAQ step, a record event, an
interval — are recorded too. `system_script_lookup` with `runs: true` lists
them newest first (narrow by `script`, `kind`, `status`, `traceID`), and
`run: <runID>` returns one with its logs. Kinds: `manual`, `event`,
`scheduled`, `iterator`, `test`. A completed run is kept for 14 days and a
failed one for 90 by default, then purged.

## Wire it in

**A page button.** An Automation block button names the script in `script`.
Add the block with `compose_page_update` (see `page_building`):

**Automation**: `{"buttons": [{"label": "Activate", "enabled": true, "resourceType": "compose:record", "script": "/server-scripts/agent-sandbox/ContactActivate.js:default", "scriptType": "script", "variant": "primary"}]}`

`resourceType` is the resource the script's manual trigger is bound to:
`compose:record` needs a record page of a module its constraints allow, and
`compose` fits any page. The webapp offers a script only on a page that can
hand it that resource.

**A TAQ step.** The `corredorExec` function runs a script with a `system`
manual trigger and returns everything the script returned under `results`:

```json
{
  "kind": "function",
  "ref": "corredorExec",
  "arguments": [
    {
      "argumentName": "script",
      "type": "String",
      "value": "/server-scripts/SystemPing.js:default"
    },
    { "argumentName": "args", "type": "Vars", "value": { "ping": "from a TAQ" } }
  ]
}
```

The construct is listed disabled when Corredor is off on the server. See
`taq_authoring` for the rest of the TAQ.

## Hand a person a script to deploy

When the script that is needed does not exist, write the file and say where it
goes. It is an ES module with a default export:

```js
export default {
  label: 'Activate contact',
  description: 'Marks the contact active',

  triggers({ on }) {
    return on('manual')
      .for('compose:record')
      .where('module', 'contact')
      .where('namespace', 'crm')
      .uiProp('app', 'compose')
  },

  exec({ $record }, { log }) {
    $record.values.status = 'active'
    log.info('activated %s', $record.recordID)
    return $record
  },
}
```

- `triggers({ on, before, after })` returns one trigger or an array:
  `before('create')` is `beforeCreate`, `for(…)` names the resource,
  `where(…)` constrains it, and `on('manual')` without `for(…)` binds to
  `system`. `every('* * * * *')` and `at(…)` make it scheduled.
- `label`, `description`, `security` and `triggers` are read on their own,
  before the module runs: they cannot use an import or a constant from outside
  the export, or the script loads with an error. `exec` can.
- What `exec` returns is what the event gets back: `return $record` writes the
  record on a `before…` event or hands it to the button, `false` aborts, a
  plain object is merged into the arguments.
- `security: { runAs: 'user@example.com', allow: ['role'], deny: ['role'] }`
  is optional. A scheduled script has no triggering user and reaches nothing
  without `runAs`.

The file goes under `server-scripts/` in a directory on Corredor's
`CORREDOR_EXT_SEARCH_PATHS`. Corredor reloads a changed file in a directory it
already watches; the server picks the new list up on its next refresh. Then
check it with `system_script_lookup` — no `errors` — and test it with
`system_script_exec` before wiring it in.
