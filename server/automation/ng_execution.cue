package automation

import (
	"github.com/crusttech/human/server/codegen/schema"
)

_ng_executionDefs: {
	NgExecutionStacktrace: {name: "NgExecutionStacktrace", elemGoType: "NgExecutionFrame", elemPtr: false}
}

// ng_execution is one TAQ run, stored from start to finish the way a workflow
// session is
ng_execution: {
	features: {
		labels: false
	}

	model: {
		ident: "automation_ng_executions"
		attributes: {
			id:         schema.IdField & {json: "executionID,string"}
			tenant_id:  schema.TenantRefField
			project_id: schema.ProjectRefField
			automation_id: {
				sortable:   true
				ident:      "automationID"
				goType:     "uint64"
				storeIdent: "rel_automation"
				dal: {type: "Ref", refModelResType: "corteza::automation:ng-automation"}
			}
			revision: {
				goType: "int"
				dal: {type: "Number", default: 0, meta: {"rdbms:type": "integer"}}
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
			entry_point: {
				goType: "string"
				dal: {length: 64}
			}
			trace_id: {
				ident:  "traceID"
				goType: "string"
				dal: {length: 32}
			}
			stacktrace: {
				type: _ng_executionDefs.NgExecutionStacktrace
				dal: {type: "JSON", defaultEmptyObject: true}
				omitSetter: true
				omitGetter: true
			}

			created_by:   schema.AttributeUserRef
			created_at:   schema.SortableTimestampNowField
			updated_at:   schema.SortableTimestampNilField
			completed_at: schema.SortableTimestampNilField
			purge_at:     schema.SortableTimestampNilField
			error: {
				dal: {}
			}
		}

		indexes: {
			"primary": {attribute: "id"}
			"automation_id": {attribute: "automation_id"}
			"completed_at": {attribute: "completed_at"}
			"created_at": {attribute: "created_at"}
			"purge_at": {attribute: "purge_at"}
			"status": {attribute: "status"}
		}
	}

	types: {
		gen:  true
		defs: _ng_executionDefs
	}

	envoy: {
		omit: true
	}

	filter: {
		struct: {
			execution_id: {goType: "[]string", storeIdent: "id", ident: "executionID"}
			tenant_id:    schema.TenantFilterField
			project_id:   schema.ProjectFilterField
			automation_id: {goType: "[]string", storeIdent: "rel_automation", ident: "automationID"}
			status: {goType: "[]string"}
			event_type: {goType: "string"}
			resource_type: {goType: "string"}
			created_by: {goType: "[]string"}
		}

		byValue: ["execution_id", "automation_id", "status", "event_type", "resource_type", "created_by"]
	}

	store: {
		ident: "automationNgExecution"

		api: {
			lookups: [
				{
					fields: ["id"]
					description: """
						searches for a TAQ execution by ID
						"""
				},
			]

			functions: [
				{expIdent: "DeleteExpiredAutomationNgExecutions"},
				{
					// the runs of both engines, TAQ executions and workflow sessions, newest first
					expIdent: "SearchAutomationRuns"
					args: [{ident: "f", goType: "types.RunFilter"}]
					return: ["types.RunSet", "types.RunFilter"]
				},
			]
		}
	}
}
