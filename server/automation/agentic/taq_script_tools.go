package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// This file holds the declaration only. The implementation is in
// taq_script_handler.go.

func (h *taqHandler) registerScriptTest() {
	h.reg.RegisterTool(
		mcp.NewTool("automation_taq_script_test",
			mcp.WithDescription(
				"Test-run the source of a TAQ Script step (function scriptRun) once, as a dry run, before "+
					"putting it in a step or after changing it. Returns what the script returned, every line it "+
					"logged through ctx.log, its error with line and column when it threw, and how long it took. "+
					"A script that throws is a normal answer with 'error' set, not a failed call. "+
					"Nothing is written: ctx.Compose.saveRecord and deleteRecord and ctx.System.notify are only "+
					"logged as 'would save …', 'would delete …', 'would notify …'; finds run for real with your "+
					"permissions. "+
					"The source must define a function named exec: async function exec(args, ctx) { … }. ctx "+
					"offers ctx.Compose.findRecords(module, query?, {limit, sort}), findRecordByID(module, id), "+
					"saveRecord(record | {module, values}), deleteRecord(record), ctx.System.notify(user, {title, "+
					"description?, link?}), ctx.randomToken(bytes?) (a secret from a secure source, 32 bytes as 43 "+
					"URL-safe characters by default; Math.random is not safe for secrets), "+
					"ctx.log.info/warn/error, ctx.namespace and ctx.project. Modules are "+
					"named by handle and resolve in the project's namespace; outside a project every call names "+
					"its namespace with {namespace: '<handle>'}. "+
					"A run stops at its timeout (default 5 s, at most 30 s); memory is not limited, so avoid "+
					"building huge values. "+
					"The step itself is written with automation_taq_create or automation_taq_update: a function "+
					"step with ref scriptRun and the arguments source (the script, type String), args (Vars) and "+
					"timeout (Integer seconds).",
			),
			mcp.WithString("source", mcp.Required(), mcp.Description("The script: JavaScript defining async function exec(args, ctx).")),
			mcp.WithObject("args", mcp.Description("What exec receives as args, as a plain JSON object. Omit for {}.")),
			mcp.WithObject("records", mcp.Description("Records to load into args, by argument name: {\"deal\": {\"namespaceID\": \"…\", \"moduleID\": \"…\", \"recordID\": \"…\"}}. Each is read with your permissions and reaches the script as the same plain record object ctx.Compose.findRecordByID returns.")),
			mcp.WithNumber("timeout", mcp.Description("Seconds the run may take, 1 to 30. Default 5.")),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Test a TAQ script",
		h.scriptTest,
	)
}
