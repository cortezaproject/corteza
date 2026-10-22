package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

// One logged event that matched a step of an active monitoring rule, kept for
// as long as the rule's period so the pattern can be evaluated over it.
project_monitoring_rule_match: {
	features: {
		labels:  false
		paging:  false
		sorting: false
		checkFn: false
	}

	types: {
		gen: true
		// Its Scan/Value come with the firing's types.
		jsonTypesSkip: ["ProjectMonitoringRuleFiringMatch"]
	}

	model: {
		attributes: {
			id: schema.IdField
			rule_id: {
				ident:      "ruleID"
				goType:     "uint64"
				storeIdent: "rel_rule"
				dal: {type: "Ref", refModelResType: "corteza::system:project-monitoring-rule"}
				json: {field: "ruleID", string: true}
			}
			// The index of the matched step.
			step: {
				goType: "int"
				dal: {type: "Number", meta: {"rdbms:type": "integer"}}
			}
			action_id: {
				ident:  "actionID"
				goType: "uint64"
				dal: {type: "ID", default: 0}
				json: {field: "actionID", string: true}
			}
			occurred_at: {
				goType: "time.Time"
				dal: {type: "Timestamp", timezone: true}
			}
			// The action as it was logged, carried into the firing it completes.
			snapshot: {
				type: _project_monitoring_rule_firingDefs.ProjectMonitoringRuleFiringMatch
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
		identPlural:    "projectMonitoringRuleMatches"
		expIdentPlural: "ProjectMonitoringRuleMatches"
		api: {
			lookups: []
		}
	}
}
