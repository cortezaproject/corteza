package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

_project_monitoring_rule_firingDefs: {
	ProjectMonitoringRuleFiringMeta: {name: "ProjectMonitoringRuleFiringMeta", fields: [
		// The events that completed the pattern, oldest first.
		{name: "Matches", slice: true, type: _project_monitoring_rule_firingDefs.ProjectMonitoringRuleFiringMatch, json: "matches"},
	]}
	// One matched event as it was logged, kept whole so the evidence does not
	// depend on the action log storing it.
	ProjectMonitoringRuleFiringMatch: {name: "ProjectMonitoringRuleFiringMatch", fields: [
		// The index of the step it filled; -1 for none.
		{name: "Step", type: "int", json: "step"},
		{name: "ActionID", type: "uint64", json: "actionID,string"},
		{name: "At", type: "time.Time", json: "at"},
		// "<resource type>.<action>", e.g. "compose:record.delete".
		{name: "Event", type: "string", json: "event"},
		{name: "Resource", type: "string", json: "resource,omitempty"},
		{name: "Description", type: "string", json: "description,omitempty"},
		{name: "Severity", type: "string", json: "severity,omitempty"},
		{name: "ActorID", type: "uint64", json: "actorID,string,omitempty"},
		{name: "AgentID", type: "uint64", json: "agentID,string,omitempty"},
		{name: "TraceID", type: "string", json: "traceID,omitempty"},
	]}
}

// One firing of a monitoring rule with the events that completed its pattern.
// Firings stay with the rule row that fired and are read through it.
project_monitoring_rule_firing: {
	features: {
		labels:  false
		checkFn: false
	}

	types: {
		gen:  true
		defs: _project_monitoring_rule_firingDefs
	}

	model: {
		attributes: {
			id: schema.IdField & {json: "firingID,string"}
			rule_id: {
				ident:      "ruleID"
				goType:     "uint64"
				storeIdent: "rel_rule"
				dal: {type: "Ref", refModelResType: "corteza::system:project-monitoring-rule"}
				json: {field: "ruleID", string: true}
			}
			fired_at: {
				goType:   "time.Time"
				sortable: true
				dal: {type: "Timestamp", timezone: true}
			}
			// How many events completed the pattern.
			events: {
				goType: "int"
				dal: {type: "Number", meta: {"rdbms:type": "integer"}}
			}
			meta: {
				type: _project_monitoring_rule_firingDefs.ProjectMonitoringRuleFiringMeta
				dal: {type: "JSON", defaultEmptyObject: true}
				omitSetter: true
				omitGetter: true
			}
		}

		indexes: {
			"primary": {attribute: "id"}
			"rule": {attribute: "rule_id"}
		}
	}

	filter: {
		struct: {
			rule_id: {goType: "uint64", ident: "ruleID", storeIdent: "rel_rule"}
		}
		byValue: ["rule_id"]
	}

	envoy: {omit: true}

	store: {
		identPlural:    "projectMonitoringRuleFirings"
		expIdentPlural: "ProjectMonitoringRuleFirings"
		api: {
			lookups: [
				{fields: ["id"], description: "searches for a firing by ID"},
			]
		}
	}
}
