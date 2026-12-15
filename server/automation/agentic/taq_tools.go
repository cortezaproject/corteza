package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/system/agentic/iconargs"
	"github.com/crusttech/human/server/system/agentic/labelargs"
	"github.com/mark3labs/mcp-go/mcp"
)

// TAQ is Trigger Action Query. The service and REST resource behind these tools
// is ngAutomation; the tool surface never says so — see mcp/RESOURCES.md.
//
// This file holds declarations only. Implementations are in taq_handler.go, in
// the same order.

// The three graph params below carry the resource's own JSON, verbatim — the
// same shape automation_taq_lookup returns and the REST endpoint accepts — so a
// lookup result can be edited and sent straight back. A flattened tool-specific
// shape would have to be translated in both directions and would break that
// round trip.
//
// Checked against server/automation/types/ng_automation.gen.go (the wire types),
// server/automation/service/ng_automation_converter.go (what the runtime does
// with them) and the running construct library.

const taqTriggersDoc = `JSON array of triggers — what starts the TAQ. One trigger:
{"triggerID":"1001","handle":"onAgent","enabled":true,"resourceType":"automation:trigger:agentic","eventType":"onAgentic","meta":{"short":"Invoked by an agent"},"inputSchema":[{"name":"subject","type":"String","required":true}]}
resourceType and eventType are a pair from the trigger catalogue: automation_taq_construct_lookup with catalogue "triggers". automation_taq_exec starts a run from any trigger, the first one unless 'entryPoint' names another, and records the run under that trigger's pair. "automation:trigger:agentic" with "onAgentic" fires on nothing else, so it is the pair for a TAQ that only runs on demand; the compose:record and system:user pairs also fire on real events.
triggerID is a string of digits. Omit it on create and one is minted for you and returned. Supply it when a path references the trigger, and echo the existing triggerID on update — a trigger sent without one is replaced by a new trigger with a new ID, orphaning any path that pointed at the old one.
handle names the trigger: it is what automation_taq_exec takes as entryPoint, and what a step reads from as a scope.
enabled defaults to true, arming the trigger with its TAQ; send false to keep one trigger unarmed.
constraints narrow a trigger to one namespace and module — outside a project a compose:record trigger names both; a project's TAQ is held to its own namespace already, so its module is enough — and each value is a typed object, never a bare string:
"constraints":[{"name":"namespace","values":[{"@type":"ID","@value":"<namespace ID>"}]},{"name":"module","values":[{"@type":"ID","@value":"<module ID>"}]}]
"@type" is ID (the ID as a string of digits) or Handle (the namespace slug or module handle); the trigger catalogue names each constraint and the types it takes. A TAQ that belongs to a project fires only for events in that project's own namespace, whatever its constraints say. An enabled trigger missing one of those comes back with a 'trigger.constraintRequired' issue, one with a value of another @type or an op other than =, !=, like, not like, ~ or !~ with a 'trigger.constraintInvalid' issue, and neither is registered.
inputSchema declares the parameters automation_taq_exec accepts under "input"; it is the only place those names are written down.`

const taqStepsDoc = `JSON array of steps — what the TAQ does. One step:
{"stepID":"1","handle":"notify","kind":"function","ref":"notificationSend","meta":{"short":"Notify the owner"},"arguments":[{"argumentName":"recipient","value":"507566326668132353","type":"ID"},{"argumentName":"title","value":"Hello","type":"String"}]}
stepID is a string of digits you choose, unique across steps AND triggers; paths reference steps by it.
kind is one of: function, iterator, gatewayExclusive, gatewayInclusive, termination, error. Those are the only six, and they are NOT the workflow step kinds — a TAQ has no "expressions" step. A kind outside the six is rejected before anything is written.
ref, on a function or an iterator, names a construct-library function. List them with automation_taq_construct_lookup — each with its parameters, their types and whether they are required; it is the authority on which refs exist. Do NOT use automation_workflow_function_lookup: that is the workflow function registry, and most of its entries do not exist here. A ref that is not in the construct library is stored anyway and comes back as a "function.unknown" issue that names the near matches.
arguments bind by argumentName, which must equal one of that function's parameter argumentNames exactly; every required parameter must be present with a value — one left out, or given an empty value or expression, comes back as a 'step.argumentRequired' issue naming it. "type" is compared literally against that parameter's "types" array and must be spelled as listed there (ID, String, Integer, Boolean, ComposeRecord, …) — omitting it is the same as sending "" and fails. Supply a literal with "value", copy an earlier step's output with "source" plus "scope" (the producing step's handle), or compute one with "expr".
An "expr" is evaluated INSIDE its own "scope", and without one that is the trigger's: so in an iterator body the record variable is still the trigger's record, and reaching the loop item means giving the argument the iterator's handle as "scope". One expression sees one scope, so a formula needing both the trigger's record and the loop item cannot be written as a single expr — split it across arguments, or derive the value with a module field value expression instead (compose_module_update, "fields[].expressions.value" — its scope is the record's own fields by bare name, documented on that parameter and in the field_expressions skill).
In an expression a Record-ref field holds the target's ID as a string, not a record: a filter over them reads "card = " + record.values.card (string concatenation). Writing record.values.card.recordID yields nothing, so the query matches nothing and an iterator over it runs ZERO times in silence — no error, no issue, and the execution still reports completed. The resolved query is recorded in that step's frame under "args", which is where a filter that came out wrong becomes obvious.
A step's results cannot be set: they are derived from the function definition and anything you send is overwritten. An error step fails the run with the text in its "meta":{"extra":{"message":"Invoice was not sent"}}; without one the run fails with "error step triggered".
A termination step is optional — every leaf step is wired to an auto-injected one.`

const taqPathsDoc = `JSON array of edges: [{"parentID":"<trigger or step ID>","childID":"<step ID>"}]. IDs are strings of digits.
Send [] for the common case. With exactly one unconnected trigger and exactly one unconnected step, the two are wired together for you; more than one of either and you get a graph.ambiguousEntry issue instead.
Order carries meaning, not presentation. A non-gateway step's second outbound path is its error handler rather than a second successor; an iterator's paths are its body first, then its exit.
A gatewayExclusive or gatewayInclusive step needs at least two outbound paths: each carries a "condition", except exactly one which carries none and is the else branch, always tested last. A condition is an AST object, not an expression string: {"ref":"eq","args":[{"symbol":"foo"},{"value":{"@type":"String","@value":"bar"}}]}. Operators: and, or, not, isNull, isNotNull (true also for an empty text or list), eq, ne, lt, gt, lte, gte, contains, notContains (a list holds the value, or a text holds it as a part), in, notIn (the value is one of a list: {"value":{"@type":"Array","@value":["a","b"]}}). Nothing checks a condition when it is written — a wrong operator, symbol or scope surfaces only when the TAQ runs.`

func (h *taqHandler) register() {
	registerRunView(h.reg)

	h.reg.RegisterTool(
		mcp.NewTool("automation_taq_lookup",
			mcp.WithDescription(
				"List TAQs (Trigger Action Query automations), or fetch one whole. "+
					"Omit 'taq' to list: a list row is a compact form — automationID, handle, name, enabled, labels — "+
					"enough to pick a TAQ, not enough to run one, because a TAQ carries its entire trigger, "+
					"step and path graph and one graph per row would swamp the result. "+
					"Pass 'taq' — an ID or a handle — to fetch that single TAQ in full, including its triggers "+
					"with their entry-point handles and input schemas. Do this before automation_taq_exec: the "+
					"trigger's input schema is the only place the expected input parameter names are written "+
					"down. "+
					"'query' matches the handle or the name as a case-insensitive substring. A query "+
					"containing spaces that matches nothing is retried lowercased with spaces turned into "+
					"underscores, because handles are slugs. "+
					"Disabled TAQs are omitted from the list unless you set 'includeDisabled'; deleted ones are "+
					"always omitted.",
			),
			mcp.WithString("taq", mcp.Description("TAQ ID as a string (to prevent precision loss), or handle. Omit to list instead. 'taqID', 'automation' and 'automationID' are accepted as aliases, so a near-miss name fetches the one TAQ rather than silently returning a list.")),
			mcp.WithString("query", mcp.Description("Case-insensitive substring of the handle or the name. Ignored when 'taq' is given.")),
			mcp.WithBoolean("includeDisabled", mcp.Description("Also list disabled TAQs. Ignored when 'taq' is given.")),
			mcp.WithString(labelargs.Arg, mcp.Description(labelargs.FilterDoc)),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup TAQ",
		h.lookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("automation_taq_create",
			mcp.WithDescription(
				"Create a TAQ (Trigger Action Query automation) — its triggers, steps and paths in one "+
					"call. A TAQ is a graph: triggers say what starts it, steps say what it does, paths "+
					"connect them. "+
					"Find out what a step can do before writing one. automation_taq_construct_lookup "+
					"lists every function a step's 'ref' may name, each with its parameters, their exact "+
					"type names and whether they are required, and every resourceType/eventType pair a "+
					"trigger may use. Do not use automation_workflow_function_lookup "+
					"— that is the workflow function registry and most of its entries are unavailable to a TAQ. "+
					"The smallest TAQ that runs is one trigger, one function step, and no paths at all: a lone "+
					"unconnected trigger and a lone unconnected step are wired together for you, and termination "+
					"is added automatically. "+
					"Read the result, do not assume it worked. A TAQ whose graph fails validation is still "+
					"stored and still succeeds, and says what is wrong under 'issues' — a code, a severity, and "+
					"the exact step, parameter and legal types. Any issue at all, of any severity, stops the TAQ "+
					"being registered with the runtime: 'runnable' comes back false and automation_taq_exec "+
					"refuses it with 'the TAQ has unresolved issues and cannot run', followed by the issues. "+
					"No 'issues' key at all is the clean result. Fix issues with automation_taq_update. "+
					"'enabled' defaults to true, which arms the TAQ immediately — its triggers begin listening "+
					"for real events. Pass false to author without arming: a disabled TAQ refuses "+
					"automation_taq_exec unless the run is traced, so test it with 'trace' before you arm it. "+
					"Storing is not proof of working. Run it with automation_taq_exec and 'trace', then read "+
					"automation_taq_execution_trace, because exec reports the status and what the End returned, not what "+
					"each step did: a 'completed' status with "+
					"no working frames in the trace — nothing, or only frames of kind 'trigger' and "+
					"'termination' — is a failure, it means no step ran. A termination frame records the flow "+
					"reaching that end, which is how you tell which branch arm ran, but it is not work done. "+
					"A frame carries the arguments it resolved under 'args' and its results under "+
					"'output', so reading 'args' is how you confirm an expression evaluated to what "+
					"you meant — an iterator's resolved 'query' is right there, and a filter that came "+
					"out wrong is visible at a glance. It proves the step ran with those arguments and "+
					"nothing more, so where the step has a visible effect, check for that effect "+
					"separately. An iterator that matched no records still records its own frame; only "+
					"the absence of body frames after it shows that it looped zero times.",
			),
			mcp.WithString("handle", mcp.Required(), mcp.Description("URL-friendly identifier, unique among TAQs in the same project. Use snake_case (lowercase letters, digits, underscores); a hyphen is the subtraction operator wherever an identifier is parsed. This is what automation_taq_lookup searches and what automation_taq_exec resolves, so a TAQ without one can only ever be reached by its numeric ID.")),
			mcp.WithString("name", mcp.Required(), mcp.Description("Human-readable name, shown in listings.")),
			mcp.WithString("description", mcp.Description("What this TAQ is for. Markdown, shown formatted.")),
			mcp.WithString("icon", mcp.Description(iconargs.IconDoc)),
			mcp.WithString("color", mcp.Description(iconargs.ColorDoc)),
			mcp.WithBoolean("enabled", mcp.Description("Whether the TAQ is live. Defaults to true. False leaves its triggers unregistered AND makes automation_taq_exec refuse it, unless the run is traced.")),
			mcp.WithString("runAs", mcp.Description("User ID as a string (to prevent precision loss) whose permissions the TAQ's steps run with. Omit to run as whoever or whatever started it. A TAQ with an interval or timestamp trigger needs one: without it the TAQ is stored with the issue 'trigger.runAsRequired' and never runs. A user that does not exist is stored with the issue 'runAs.loadFailed'; naming one you may not impersonate fails the whole call.")),
			mcp.WithString("triggers", mcp.Description(taqTriggersDoc)),
			mcp.WithString("steps", mcp.Description(taqStepsDoc)),
			mcp.WithString("paths", mcp.Description(taqPathsDoc)),
			mcp.WithString(labelargs.Arg, mcp.Description(labelargs.Doc)),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskWrite),
			hmcp.NeedsFullDocs(),
		),
		"Create TAQ",
		h.create,
	)

	h.reg.RegisterTool(
		mcp.NewTool("automation_taq_update",
			mcp.WithDescription(
				"Update a TAQ (Trigger Action Query automation): rename it, enable or disable it, or replace "+
					"its trigger, step and path graph. This is also the tool for fixing the 'issues' "+
					"automation_taq_create reported. "+
					"A field you omit is left alone, so a rename does not disturb the graph and a graph change "+
					"does not disturb the name. 'triggers', 'steps' and 'paths' each replace their whole "+
					"collection rather than merging into it: send the complete array, not only the part you "+
					"changed, and send [] only when you mean to remove every one. A TAQ with no steps stores "+
					"clean and then executes as 'completed' having run nothing. "+
					"Read the TAQ first with automation_taq_lookup — it returns exactly the shape these params "+
					"accept, so the safe edit is lookup, change, send back. Echo each trigger's existing "+
					"triggerID when you resend triggers, or the trigger is replaced by a new one with a new ID "+
					"and any path pointing at the old one is orphaned. "+
					"Anything these params do not carry is preserved from the stored TAQ: the run-as user, owner, "+
					"labels and scope are never cleared by omitting them. "+
					"The write succeeds even when the graph is invalid. 'issues' says what is wrong, and any "+
					"issue at all unregisters the TAQ from the runtime — 'runnable' comes back false and "+
					"automation_taq_exec refuses it until the graph is clean. "+
					"Disabling stops the triggers firing and also makes automation_taq_exec refuse an untraced run. To "+
					"take one out of service reversibly, prefer enabled:false over automation_taq_delete — a "+
					"deleted TAQ can no longer be found by handle at all.",
			),
			mcp.WithString("taq", mcp.Required(), mcp.Description("TAQ ID as a string (to prevent precision loss), or handle. Find it with automation_taq_lookup.")),
			mcp.WithString("handle", mcp.Description("New handle. Omit to leave it alone; an empty string clears it, after which the TAQ is reachable only by its numeric ID.")),
			mcp.WithString("name", mcp.Description("New name. Omit to leave it alone; it cannot be cleared, because a TAQ must have a name.")),
			mcp.WithString("description", mcp.Description("New description. Markdown, shown formatted. Omit to leave it alone; an empty string clears it.")),
			mcp.WithString("icon", mcp.Description(iconargs.IconDoc)),
			mcp.WithString("color", mcp.Description(iconargs.ColorDoc)),
			mcp.WithBoolean("enabled", mcp.Description("Whether the TAQ is live. Omit to leave it alone. False unregisters its triggers AND makes automation_taq_exec refuse an untraced run.")),
			mcp.WithString("runAs", mcp.Description("User ID as a string (to prevent precision loss) whose permissions the steps run with. Omit to leave it alone; an empty string clears it, and a TAQ with an interval or timestamp trigger then stops running, with the issue 'trigger.runAsRequired'. A user that does not exist is stored with the issue 'runAs.loadFailed'; naming one you may not impersonate fails the whole call.")),
			mcp.WithString("triggers", mcp.Description("Replaces every trigger. Omit to leave the triggers alone. "+taqTriggersDoc)),
			mcp.WithString("steps", mcp.Description("Replaces every step. Omit to leave the steps alone. "+taqStepsDoc)),
			mcp.WithString("paths", mcp.Description("Replaces every path. Omit to leave the paths alone. "+taqPathsDoc)),
			mcp.WithString(labelargs.Arg, mcp.Description(labelargs.Doc)),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskWrite),
			hmcp.NeedsFullDocs(),
			toolkit.WithUpdatedAt(),
		),
		"Update TAQ",
		h.update,
	)

	h.reg.RegisterTool(
		mcp.NewTool("automation_taq_delete",
			mcp.WithDescription(
				"Delete a TAQ (Trigger Action Query automation). The delete is soft — its triggers, steps "+
					"and paths are all retained — and automation_taq_undelete restores the whole definition. "+
					"Deleting stops the TAQ running: its triggers are unregistered, so nothing it was "+
					"listening for fires it any more. "+
					"Prefer disabling a TAQ over deleting it when you only want to pause it, because a "+
					"disabled TAQ still appears in automation_taq_lookup with includeDisabled, whereas a "+
					"deleted one cannot be found at all — not by handle, not by search — and restoring it "+
					"needs an ID you must have kept.",
			),
			mcp.WithString("taq", mcp.Required(), mcp.Description("TAQ ID as a string (to prevent precision loss), or handle — the same reference automation_taq_lookup and automation_taq_update take.")),
			mcp.WithString("taqID", mcp.Description("Accepted as an alias for 'taq'.")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Delete TAQ",
		h.del,
	)

	h.reg.RegisterTool(
		mcp.NewTool("automation_taq_undelete",
			mcp.WithDescription(
				"Restore a deleted TAQ (Trigger Action Query automation). Deleting a TAQ is soft — its "+
					"triggers, steps and paths are all kept — so restoring puts the whole definition back, "+
					"re-registers its triggers, and makes it runnable again if it is enabled. "+
					"You cannot search for a deleted TAQ: automation_taq_lookup omits deleted TAQs from its "+
					"list and does not find them by handle either, so you must already hold the TAQ's numeric "+
					"ID — the 'automationID' automation_taq_lookup reported before the delete, or an ID from "+
					"an audit trail. That ID does still resolve: pass it as 'taq' to automation_taq_lookup to "+
					"see the TAQ, with 'deletedAt' set, before you restore it. "+
					"Restoring a TAQ that is not deleted succeeds and changes nothing.",
			),
			mcp.WithString("taq", mcp.Required(), mcp.Description("TAQ ID as a string (to prevent precision loss). A handle does not work here — a deleted TAQ cannot be resolved by handle.")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Undelete TAQ",
		h.undelete,
	)

	h.reg.RegisterTool(
		mcp.NewTool("automation_taq_exec",
			mcp.WithDescription(
				"Run a TAQ and wait for it to finish. Returns the execution result — executionID, status, "+
					"error, timings — and 'output', the values the End step the run reached returns (its "+
					"Returns, by name); a run whose End returns nothing has no 'output'. Run it with 'trace' to see each step's "+
					"input and output: pass the returned executionID to automation_taq_execution_trace. "+
					"Every run is stored with its status; its steps are kept only when traced, or when it fails. "+
					"This runs the automation for real, doing whatever its steps do. There is no dry run, so "+
					"read the TAQ with automation_taq_lookup first if you are unsure what it will do. "+
					"'entryPoint' names the trigger to start from, by trigger handle; omitted, the TAQ's first "+
					"trigger is used. 'input' must satisfy that trigger's input schema, which "+
					"automation_taq_lookup returns: keys are matched to the schema case-insensitively, and a "+
					"missing required parameter fails the call before the TAQ starts.",
			),
			mcp.WithString("taq", mcp.Required(), mcp.Description("TAQ ID as a string (to prevent precision loss), or handle.")),
			mcp.WithString("entryPoint", mcp.Description("Handle of the trigger to start from. Defaults to the TAQ's first trigger.")),
			mcp.WithString("input", mcp.Description("JSON object of input parameters, shaped by the entry-point trigger's input schema. Omit when the trigger takes no input.")),
			mcp.WithBoolean("trace", mcp.Description("Run it as a test: every step is kept with its arguments, input and output. Pass the returned executionID to automation_taq_execution_trace within 30 minutes; the trace is held in memory only and never stored. Needs update permission on the TAQ, and also runs a disabled one.")),
			hmcp.InGroup(hmcp.GroupUsage),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Execute TAQ",
		h.exec,
	)

	h.reg.RegisterTool(
		mcp.NewTool("automation_taq_executions",
			mcp.WithDescription(
				"List past runs of one TAQ: executionID, status, any error, start and end time and duration. "+
					"Use it to check whether a TAQ ran and whether it succeeded, then pass an executionID to "+
					"automation_taq_execution_trace for the step-by-step detail of one run. "+
					"Returns the newest 100 stored runs, newest first, so the run you just caused is the first "+
					"entry. A run is stored from the moment it starts and kept for the TAQ's keepSessions "+
					"(forever when 0), so runs from before a server restart are still listed. "+
					"Needs permission to manage the TAQ's runs, the same one that stops them; reading the TAQ is not enough.",
			),
			mcp.WithString("taq", mcp.Required(), mcp.Description("TAQ ID as a string (to prevent precision loss), or handle.")),
			hmcp.InGroup(hmcp.GroupUsage),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"List TAQ executions",
		h.executions,
	)

	h.reg.RegisterTool(
		mcp.NewTool("automation_taq_execution_trace",
			mcp.WithDescription(
				"Get the step-by-step trace of one TAQ run: a stack frame per executed step under 'frames', "+
					"with its handle, kind, arguments, input, output, timings and error. This is the tool for "+
					"diagnosing why a run failed or produced what it did. "+
					"Any step that recorded an error is also listed under 'failedSteps', with the exact "+
					"message, so a failure nested in a long frame is not something you have to scroll for. "+
					"A failed step does mark the run failed — but the action that triggered it still "+
					"succeeds: a record write that fires a failing automation saves and returns normally, "+
					"so the failure reaches nobody unless someone reads the executions or this trace. "+
					"Get the executionID from automation_taq_executions, or from the result of "+
					"automation_taq_exec. Only some runs have frames: a run started with 'trace' keeps every "+
					"step, in memory for 30 minutes; a failed run keeps its last steps, stored with it; any "+
					"other run has none. A long traced run can exceed the result size limit. "+
					"Needs permission to manage the TAQ's runs, the same one that stops them; reading the TAQ is not enough.",
			),
			mcp.WithString("taq", mcp.Required(), mcp.Description("TAQ ID as a string (to prevent precision loss), or handle.")),
			mcp.WithString("executionID", mcp.Required(), mcp.Description("Execution ID as a string (to prevent precision loss), from automation_taq_executions or automation_taq_exec.")),
			hmcp.InGroup(hmcp.GroupUsage),
			hmcp.WithRisk(hmcp.RiskRead),
			hmcp.WithUI(uiRunTrace),
		),
		"Get TAQ execution trace",
		h.executionTrace,
	)
}
