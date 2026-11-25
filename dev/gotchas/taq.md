# TAQ and automation gotchas

Traps in TAQs (Trigger Action Queries) and workflows: triggers, expressions, the scheduler, execution traces and the workflow canvas.

## Expressions

- **A bare gval function name is a variable.** gval is forked at `server/third_party/gval`; a name is a function only when `(` follows, in every gval language (`pkg/expr`, `pkg/dal/runner_gval.go`, `pkg/rbac/func_expr.go`). Bare `now` reads nil or errors `no such key`.
- **`strftime`'s `%b` is milliseconds** (`gvalfnc.StrfTime`); use `%B` or `%d.%m.%Y`. There is no `string()` cast.
- **A step argument's `source` resolves top-level names only**: `{source: "invoker.email"}` silently yields `""`; spell paths as `expr`. `FunctionForm.onReferenceSelect` stores references as `{scope, expr}`.
- **An argument's `expr` sees only its own scope** (`automation/types/expr.go`): with no scope it is the trigger's, so inside an iterator `record` is still the trigger's record; use `scope: "<iterator handle>"`. A formula needing both records cannot be written. `record.values.<refField>` is the target's ID as a string, and an iterator built from `.recordID` on it runs zero times with the execution `completed`.
- **`Vars.Dict()` turns a record into its RBAC dict**: a value whose `Get()` has a `Dict()` method (`*types.Record`, modules, namespaces) comes back as that permission dict, not the resource, so `args.record.values` is missing. Read typed values with `Vars.Each` and unwrap each `Get()` (`plainArg` in `compose/automation/ng_script_handler.go`).
- **A TAQ step argument is named by `argumentName`; `target` is the workflow field**: the builder saves `{argumentName: "agentID", target: ""}`. Code matching arguments by name (resource refs, validation, remaps) reads `Expr.ArgKey()`, which falls back to `target`; matching on `target` alone sees nothing in a builder-made TAQ and reports no error.
- **A nested expr-type struct needs a typed `SelectGVal`**: a field typed as another expr type (`meta: AgentMeta`) generates a selector returning the raw struct, so `agent.meta.short` fails `unknown parameter`. Set `customGValSelector: true` and hand-write it (`Agent` in `system/automation/expr_types.go`); a new expr type also needs `Clone()`, `CastTo…` and `Registry().AddTypes(...)`.

## Runs and triggers

- **Automation `input` takes only typed envelopes** (`{"@type":…,"@value":…}`); one bare value rejects the whole request as an HTTP 200 `cannot unmarshal … into expr.typedValueWrap`. A list is `{"@type":"Array","@value":[…]}` with raw items.
- **Delete and undelete events hand over their record as `oldRecord`**, with `record` empty (`compose/service/record.go`); user delete does the same with `oldUser`. The catalog (`legacy_triggers.go`) lists each event's own values, so a step on a delete trigger reads `oldRecord`.
- **The manual trigger's namespace and module decide nothing at run time.** A page button runs the TAQ by ID with an `input` built from the page; the constraints only scope the builder's Run modal and Reference panel (`useFlowEditor.ts`). When a manual TAQ lacks its module, read the button component.
- **Every manual TAQ is typed `compose:record`**: the builder's one Manual trigger (`legacy_triggers.go`) carries that resource type with every value optional, so a TAQ button's `resourceType` says nothing about whether it needs a record. Never gate or filter a TAQ on it; `AutomationButtons.vue` skips the record check for `automationID` buttons.
- **A multi-value argument is repeated Exprs sharing one `target`** with ascending `Place` (`compose/automation/ng_record_handlers.go`); keeping one Expr per target loses all but the last value. The values given for a field replace all of its values.
- **A TAQ writing to its own trigger module loops without a gateway**, and a per-field guard leaves derived values stale while runs report success; prefer a field value expression.
- **The TAQ catalog is hand-curated**: triggers come from `init()` in `automation/service/legacy_triggers.go`, functions only from the `Ng*Handler`s; adding to `events.yaml` alone does nothing for TAQs.
- **Only the trigger that started a run is a scope.** An argument scoped `trigger_X` reads that trigger's vars only when X fired; another trigger's handle reads as absent (optional argument left out, required one fails the step by name, a gateway sees empty vars). `global` reads whichever fired; the builder points a step's trigger references at `global` when several triggers reach it, and at the one trigger otherwise (a step on one trigger's lane).
- **A trigger constraint can name its resource by handle.** A TAQ made through the API, MCP or envoy may carry `{"@type":"Handle","@value":"crm"}` for namespace or module, while the builder's own trigger form writes IDs; anything that feeds a constraint value to an ID picker or a `*Read` call fails with `invalid ID` on those.
- **`manager: executable not found`** on a manual exec means the TAQ never registered (any validation issue); fix its steps.
- **A run's `startedBy` is its invoker, not its runner**: a scheduled TAQ shows `human-service` there even with run-as set; the runner is `executable.RunAs`, falling back to the invoker (`runtime_manager.go`). Read the runner from a step's `runner` variable.
- **The TAQ service tests share one in-memory SQLite**: every `newTAQProjectHarness` sees the rows the other tests wrote, so a test counting runs or TAQs filters by its own TAQ's ID; a count that passes alone and fails in the package run is this.
- **The exec ledger hears completion twice** (`runtime.go` and `runtime_manager.go`); a terminal-transition hook checks the previous status.
- **The scheduler's match window is one second**: `onInterval` requires the truncated tick to equal the cron's next occurrence, so the watch loop recomputes the delay each cycle; never loosen the matcher. A test of `OnInterval` spins until `Second() == 0`. The scheduler logs at Debug.
- **The construct library hands out its own slices**: `constructRegistry.Functions()` / `Triggers()` return the registry's slices, so rewriting a returned function's `Segments` rewrites the library for every caller. Copy the slice and every nested slice you change (`ScopeSegments` does).
- **Workflows**: a trigger is its own resource (POST `/automation/triggers/` separately) and its step field is `workflowStepID` — `stepID` is accepted and echoed back as `0`. `/automation/sessions/` lists unfinished sessions unless `completed=1`. A step or trigger without `meta.visual.id`/`xywh` does not render in the editor.
- **A Script step's memory is unbounded**: `scriptRun` (`pkg/jsenv/script.go`) runs in a fresh goja runtime guarded only by its timeout (5 s default, 30 s max) and a call-depth cap; a script building a huge array grows the server's heap until the timeout stops it. goja's `Interrupt` stops JavaScript only, never a Go helper mid-call, so every helper does its I/O on the run's context, whose deadline is the timeout.

## Traces

- **Only a traced run keeps its frames.** Every TAQ run is a row in `automation_ng_executions` from its start (the ledger's store hook writes each transition), but frames come back only for a run started with `trace: true` (in memory, 30 minutes, gone on restart), for a failed untraced run (its last 64 frames are stored on the row), and for about a minute after any run finishes, while the ledger still holds it. A trace read later that comes back empty usually means the run was not traced. A dev server restarts itself on every `.go` write, so run the TAQ again after an edit before reading its trace.
- A step frame holds resolved `args`, `error` and its scope under `input` (not `scope`); print whole frames. An iterator frame with no body frames after it matched nothing.
- A gateway's frame does not say which arm ran; parser-invented loop and End markers never get a frame; an iterator body emits one frame per pass with the same handle (`traceByHandle` keeps the last); `parentID` can name an unrecorded frame. `isEdgeTraversed` (`sections/taq/utils/trace-path.ts`) infers taken edges from these gaps.
- The run's trigger has a frame of its own: `kind: "trigger"`, its handle, and `stepID` `0`. It is the only record in the trace of which trigger started the run; the execution row also carries it as `entryPoint`, which the exec call takes to start from a trigger other than the first.

## Canvas

- **Saving in the builder renames every handle** to `trigger_<id>` / `step_<id>` (`composables/useFlowEditor.ts`). A TAQ made through MCP with handles of its own (`ask`, `end`) loses them on its first builder save, and an argument scoped to the old handle then fails as `scope.unknown`. Give MCP-built TAQs builder-style handles when they will be opened in the builder (backlog `b02275359`).
- **vue-flow connects by distance, not hit-testing**: starting a drag is a DOM event on the handle, ending one takes the closest handle within `connectionRadius` even when covered. To make connections easier to start, raise the handle and pad its hit area; do not gate `pointer-events`.

## Step form inputs

- **A step input can be handed an option object, not its value**: `form/DynamicInput.vue` passes `{ label, value }` as `modelValue` whenever the stored value matches one of the construct's `options` (the Interval trigger's presets), and also binds `placeholder` and `options` to every input. A lib input mapped in `inputs/registry.ts` must read `.value` out of an object (`CInputSchedule` does) and set `inheritAttrs: false` if it does not take those props; a string-only input throws in setup and the panel never opens, with only a Vue warning to show for it.

## A TAQ trigger's constraint reaches the event under its name plus a property

`prepConstraintBits` (`automation/service/ng_automation.go`) registers a typed constraint as `<name>.id`, `<name>.name` or `<name>.handle` (`TriggerConstraintMatchName`), and an event's `Match` returns true for a name it does not know. An event type that matches only the bare name therefore lets every trigger through, whatever its constraints say: `connectionWebhookEvent.Match` drops the property before matching. A connector's polled event is also only polled for a trigger whose constraints give every placeholder of its poll request (`PollScopeParams`, `system/service/connector_poll.go`); a connector's guide marks those `required`.
