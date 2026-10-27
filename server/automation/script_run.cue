package automation

import (
	"github.com/crusttech/human/server/codegen/schema"
)

_script_runDefs: {
	ScriptRunLogs: {name: "ScriptRunLogs", elemGoType: "string", elemPtr: false}
}

// script_run is one execution of a Corredor server script, whatever fired it
script_run: {
	features: {
		labels: false
	}

	model: {
		ident: "automation_script_runs"
		attributes: {
			id:         schema.IdField & {json: "runID,string"}
			project_id: schema.ProjectRefField
			script: {
				sortable: true
				goType:   "string"
				dal: {length: 512}
			}
			label: {
				goType: "string"
				dal: {length: 256}
			}
			kind: {
				sortable: true
				goType:   "string"
				dal: {length: 16}
			}
			status: {
				sortable: true
				goType:   "string"
				dal: {length: 16}
			}
			event_type: {
				sortable: true
				goType:   "string"
				dal: {length: 32}
			}
			resource_type: {
				sortable: true
				goType:   "string"
				dal: {length: 64}
			}
			trace_id: {
				ident:  "traceID"
				goType: "string"
				dal: {length: 32}
			}
			run_as: schema.AttributeUserRef & {ident: "runAs"}
			logs: {
				type: _script_runDefs.ScriptRunLogs
				dal: {type: "JSON", defaultEmptyObject: true}
				omitSetter: true
				omitGetter: true
			}
			result: {
				goType: "string"
				dal: {}
			}
			error: {
				dal: {}
			}
			stack: {
				goType: "string"
				dal: {}
			}

			created_by:   schema.AttributeUserRef
			created_at:   schema.SortableTimestampNowField
			completed_at: schema.SortableTimestampNilField
			purge_at:     schema.SortableTimestampNilField
		}

		indexes: {
			"primary": {attribute: "id"}
			"script": {attribute: "script"}
			"created_at": {attribute: "created_at"}
			"purge_at": {attribute: "purge_at"}
			"status": {attribute: "status"}
			"trace_id": {attribute: "trace_id"}
		}
	}

	types: {
		gen:  true
		defs: _script_runDefs
	}

	envoy: {
		omit: true
	}

	filter: {
		struct: {
			run_id:     {goType: "[]string", storeIdent: "id", ident: "runID"}
			project_id: schema.ProjectFilterField
			script: {goType: "string"}
			kind: {goType: "[]string"}
			status: {goType: "[]string"}
			trace_id: {goType: "string", ident: "traceID"}
			created_by: {goType: "[]string"}
		}

		byValue: ["run_id", "script", "kind", "status", "trace_id", "created_by"]
	}

	store: {
		ident: "automationScriptRun"

		api: {
			lookups: [
				{
					fields: ["id"]
					description: """
						searches for a script run by ID
						"""
				},
			]

			functions: [
				{expIdent: "DeleteExpiredAutomationScriptRuns"},
			]
		}
	}
}
