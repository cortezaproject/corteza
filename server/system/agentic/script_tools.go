package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// A Corredor server script is a JavaScript file an administrator deploys into
// Corredor's extension directory. These tools read the catalogue Corredor
// reports, run or test one script, and read the runs the server recorded. None
// of them writes a script: there is no surface for that, by construction.
//
// This file holds declarations only. The implementation is in
// script_handler.go.

func (h *scriptHandler) register() {
	h.reg.RegisterTool(
		mcp.NewTool("system_script_lookup",
			mcp.WithDescription(
				"Read Corredor server scripts and what their runs did. A server script is a JavaScript file "+
					"an administrator deployed into Corredor; it is named by its path and export, such as "+
					"\"/server-scripts/SystemPing.js:default\", and no tool creates, edits or deletes one. "+
					"Four modes, by what you pass: "+
					"nothing lists the scripts (name, label, description, triggers in short form, errors, and "+
					"whether it can be run on demand — 'manual' — or walks resources — 'iterator'); "+
					"'script' returns one script's full definition — triggers with their constraints, security "+
					"(runAs, allow, deny) and load errors — plus where it is referenced: Automation page-block "+
					"buttons naming it and TAQ steps running it through corredorExec; "+
					"'runs' lists recorded runs newest first (narrow with 'script', 'kind', 'status', 'traceID'); "+
					"'run' returns one run with every line it logged, its result, error and stack. "+
					"The listing holds only the scripts you may run: a script whose security denies one of "+
					"your roles is left out, so a missing script is not proof it is not deployed. A script with "+
					"'errors' failed to load and cannot run until the file is fixed. When Corredor is off or "+
					"unreachable the list is empty and 'corredor' in the response says which. "+
					"The reference search reads the namespaces, pages and TAQs you can read and stops at a cap; "+
					"'references.complete' false means it stopped early, not that nothing else exists. "+
					"Runs are kept for a retention period and then purged, so an old runID can be gone. "+
					"To run or test a script, use system_script_exec, whose result already carries the run's "+
					"logs; read a run here when something else fired it — a page button, a TAQ step, an event.",
			),
			mcp.WithString("script", mcp.Description("Script name, e.g. \"/server-scripts/SystemPing.js:default\". A name without the \":default\" export suffix is matched to its default export. Omit to list scripts. With 'runs', narrows the runs to this script.")),
			mcp.WithString("query", mcp.Description("List only scripts whose name, label or description contains this text, case-insensitively. Ignored when 'script' is given.")),
			mcp.WithString("resourceType", mcp.Description("List only scripts with a trigger on this resource type, e.g. \"compose:record\" or \"system\". Ignored when 'script' is given.")),
			mcp.WithString("eventType", mcp.Description("List only scripts with a trigger on this event type, e.g. \"onManual\" or \"beforeCreate\". Ignored when 'script' is given.")),
			mcp.WithBoolean("runs", mcp.Description("List recorded runs instead of scripts, newest first, without their log lines; read one with 'run' for those.")),
			mcp.WithString("kind", mcp.Description("With 'runs': only runs of this kind — manual (a button, the API, a TAQ step), event (a before/after trigger), scheduled (an interval or timestamp), iterator (one resource of an iterator's walk) or test.")),
			mcp.WithString("status", mcp.Description("With 'runs': only runs that ended this way — completed, failed or aborted (the script returned false and refused the operation).")),
			mcp.WithString("traceID", mcp.Description("With 'runs': only runs in this trace. A run's API calls and the run itself share a trace, as does everything one request set off.")),
			mcp.WithString("run", mcp.Description("Run ID as a string, from a runs listing or from system_script_exec. Returns that run with its logs.")),
			mcp.WithString("limit", mcp.Description("Maximum scripts or runs returned, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("With 'runs': the cursor from a previous runs response, for the next page. The script list is held in memory and is not paged; narrow it with 'query' or 'resourceType' instead.")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup Corredor scripts",
		h.lookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_script_exec",
			mcp.WithDescription(
				"Run or test one Corredor server script and get back what it returned and what it logged. "+
					"Find the script's name with system_script_lookup first. "+
					"'mode' is test (the default) or run. "+
					"test runs any script once, outside its trigger, with the event 'eventType' — for the "+
					"system target onManual, onInterval or onTimestamp; for a record onManual, beforeCreate, "+
					"beforeUpdate, beforeDelete, afterCreate, afterUpdate or afterDelete; onManual when "+
					"omitted. Whatever the script returns is shown and not applied: no record is saved and no "+
					"operation is refused because of it. What the script does itself through the API does "+
					"happen — a test of a script that saves records or sends mail saves and sends. Testing "+
					"needs the permission to test Corredor scripts. "+
					"run fires the script's manual trigger, as a page button does, and only works for a "+
					"script with an onManual trigger on the target: \"system\" for the system target, "+
					"\"compose:record\" for a record. On a record the script receives the record as stored, "+
					"and the record it hands back is returned in 'record' and is NOT saved — a page button "+
					"shows those values in the form and the person saves them; a script that must persist a "+
					"change saves the record itself. "+
					"The target is the system unless 'namespace', 'module' and 'record' are all given; resolve "+
					"them with compose_namespace_lookup and compose_record_lookup. "+
					"The response is {result, record, run}: 'result' is the arguments with what the script "+
					"returned merged in (system target), 'record' the record as the script left it, and 'run' "+
					"{runID, status, logs, error, stack, traceID, durationMs}. A script that throws is not a "+
					"failed call: the run comes back with status failed and its logs, error and stack, so read "+
					"them and fix the script file. The call itself fails only when the script could not start "+
					"— an unknown name, no manual trigger for the target, a script with load errors, a role "+
					"the script's security denies, or no permission to read the record. Every run, test "+
					"included, is recorded and can be read again with system_script_lookup 'run'.",
			),
			mcp.WithString("script", mcp.Required(), mcp.Description("Script name, e.g. \"/server-scripts/SystemPing.js:default\", from system_script_lookup.")),
			mcp.WithString("mode", mcp.Description("\"test\" (default): run once outside the trigger and apply nothing it returns. \"run\": fire its manual trigger as a button would.")),
			mcp.WithString("eventType", mcp.Description("The event the script is given. test: see the description for the types each target takes; default onManual. run: onManual only.")),
			mcp.WithString("args", mcp.Description("JSON object of extra arguments the script receives beside the event's own, e.g. {\"ping\": \"me\"}. Keys the event already sets, such as record, are not overridden.")),
			mcp.WithString("namespace", mcp.Description("Namespace ID as a string, or its slug, for a record target. Give it with 'module' and 'record'.")),
			mcp.WithString("module", mcp.Description("Module ID as a string, or its handle, for a record target.")),
			mcp.WithString("record", mcp.Description("Record ID as a string, for a record target.")),
			hmcp.InGroup(hmcp.GroupUsage),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Run or test a Corredor script",
		h.exec,
	)
}
