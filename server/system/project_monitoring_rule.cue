package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

_project_monitoring_ruleDefs: {
	// Everything on a monitoring rule that is not a filterable column.
	ProjectMonitoringRuleMeta: {name: "ProjectMonitoringRuleMeta", fields: [
		// The rolling period the pattern must complete in; 0 for a single event.
		{name: "WindowN", type: "int", json: "windowN,omitempty"},
		// minutes | hours | days | weeks
		{name: "WindowUnit", type: "string", json: "windowUnit,omitempty"},
		// Occurrences needed inside the period, for a count pattern.
		{name: "Count", type: "int", json: "count,omitempty"},
		// The events the pattern is made of, in order.
		{name: "Steps", slice: true, type: _project_monitoring_ruleDefs.ProjectMonitoringRuleStep, json: "steps,omitempty"},
		{name: "Notes", type: "string", json: "notes,omitempty"},
		// What the rule files in Manage each time it fires.
		{name: "Actions", slice: true, type: _project_monitoring_ruleDefs.ProjectMonitoringRuleAction, json: "actions,omitempty"},
		// The preset icon and palette colour of its tile wherever it is shown.
		{name: "Icon", type: "string", json: "icon,omitempty"},
		{name: "Color", type: "string", json: "color,omitempty"},
	]}
	// A Manage request the rule files when it fires: the template it is
	// filed from, who it is assigned to and who is told.
	ProjectMonitoringRuleAction: {name: "ProjectMonitoringRuleAction", fields: [
		// Stable within the rule.
		{name: "ID", type: "string", json: "id"},
		// A Manage request type ("incident", …).
		{name: "Type", type: "string", json: "type"},
		{name: "Title", type: "string", json: "title,omitempty"},
		{name: "Description", type: "string", json: "description,omitempty"},
		// The impact and urgency it files at; the priority they give
		// through the desk's table when it was saved, worked out again when it
		// files. An approval has neither.
		{name: "Impact", type: "string", json: "impact,omitempty"},
		{name: "Urgency", type: "string", json: "urgency,omitempty"},
		{name: "Priority", type: "string", json: "priority,omitempty"},
		// The type's canonical fields, by key.
		{name: "Fields", goType: "map[string]string", json: "fields,omitempty"},
		{name: "Tags", slice: true, type: "string", json: "tags,omitempty"},
		// The request falls due this long after it is filed; 0 for no due
		// date. Unit: hours | days | weeks
		{name: "DueN", type: "int", json: "dueN,omitempty"},
		{name: "DueUnit", type: "string", json: "dueUnit,omitempty"},
		// Files a new request on every firing; otherwise a firing while the
		// action's request is open is added to it.
		{name: "EveryFiring", type: "bool", json: "everyFiring,omitempty"},
		// A member of the project; the request is filed unassigned once they
		// are not.
		{name: "AssigneeID", type: "string", json: "assigneeID,omitempty"},
		// Members told, and the project roles ("builder", …) whose holders
		// are.
		{name: "NotifyUserIDs", slice: true, type: "string", json: "notifyUserIDs,omitempty"},
		{name: "NotifyRoles", slice: true, type: "string", json: "notifyRoles,omitempty"},
		// How they are told: "app" (in @Human) and "email"; empty means in-app.
		{name: "NotifyBy", slice: true, type: "string", json: "notifyBy,omitempty"},
		{name: "Message", type: "string", json: "message,omitempty"},
		// A backlog action's parent: the ID of the rule's other action whose
		// request it is filed under; filed nowhere without one.
		{name: "ParentActionID", type: "string", json: "parentActionID,omitempty"},
		// A backlog item that does not keep its parent from being resolved.
		{name: "Optional", type: "bool", json: "optional,omitempty"},
	]}
	// One event of a rule: what happened, optionally to which resource.
	ProjectMonitoringRuleStep: {name: "ProjectMonitoringRuleStep", fields: [
		// "<resource type>.<action>" from the event catalogue, e.g.
		// "compose:record.update".
		{name: "Event", type: "string", json: "event"},
		// A resource of the version the event must be about, as
		// "<resource type>/<id>"; empty matches any.
		{name: "Target", type: "string", json: "target,omitempty"},
		// A field of the target module whose value the event must write; a
		// record create or update only. Empty matches any.
		{name: "Field", type: "string", json: "field,omitempty"},
		// The one record of the target module the event must be about; a
		// record view, update, delete or undelete only. Empty matches any.
		{name: "RecordID", type: "string", json: "recordID,omitempty"},
		// What the step is meant to catch, in words.
		{name: "Scope", type: "string", json: "scope,omitempty"},
	]}
}

// Govern › Monitoring Rules: a pattern of logged events that tells the project a
// risk scenario is materialising.
project_monitoring_rule: {
	features: {
		labels: false
	}

	types: {
		gen:  true
		defs: _project_monitoring_ruleDefs
	}

	model: {
		attributes: {
			id:        schema.IdField
			tenant_id: schema.TenantRefField
			project_id: schema.ProjectRefField & {
				// hand-written tag has no omitempty (owning project ref)
				json: {field: "projectID", string: true}
			}
			name: {
				goType:   "string"
				sortable: true
				dal: {type: "Text", length: 255}
			}
			// active | draft | paused; only an active rule is evaluated
			status: {
				goType:   "string"
				sortable: true
				dal: {type: "Text", length: 32}
			}
			// single | single-window | count | any-seq | strict-seq
			pattern: {
				goType: "string"
				dal: {type: "Text", length: 32}
			}
			// The risk scenario the rule watches for.
			risk_scenario_id: {
				ident:      "riskScenarioID"
				expIdent:   "RiskScenarioID"
				goType:     "uint64"
				storeIdent: "rel_risk_scenario"
				dal: {type: "Ref", refModelResType: "corteza::system:project-fria-scenario"}
				json: {field: "riskScenarioID", string: true}
				sortable: true
			}
			// Must be a member of the project.
			owner_id: {
				schema.AttributeUserRef
				ident:      "ownerID"
				storeIdent: "rel_owner"
				json:       "ownerID,string"
				sortable:   true
			}
			meta: {
				type: _project_monitoring_ruleDefs.ProjectMonitoringRuleMeta
				dal: {type: "JSON", defaultEmptyObject: true}
				omitSetter: true
				omitGetter: true
			}
			created_at: schema.SortableTimestampNowField
			updated_at: schema.SortableTimestampNilField
			deleted_at: schema.SortableTimestampNilField
			created_by: schema.AttributeUserRef & {json: "createdBy,string"}
			updated_by: schema.AttributeUserRef
			deleted_by: schema.AttributeUserRef
		}

		indexes: {
			"primary": {attribute: "id"}
		}
	}

	filter: {
		struct: {
			project_monitoring_rule_id: {goType: "[]uint64", ident: "projectMonitoringRuleID", storeIdent: "id"}
			tenant_id:                  schema.TenantFilterField
			project_id:                 schema.ProjectFilterField
			status: {goType: "string"}
			pattern: {goType: "string"}
			risk_scenario_id: {goType: "uint64", ident: "riskScenarioID", storeIdent: "rel_risk_scenario"}
			owner_id: {goType: "uint64", ident: "ownerID", storeIdent: "rel_owner"}
			deleted: {goType: "filter.State", storeIdent: "deleted_at"}
		}

		query: ["name"]
		byValue: ["project_monitoring_rule_id", "project_id", "status", "pattern", "risk_scenario_id", "owner_id"]
		byNilState: ["deleted"]
	}

	rbac: {
		operations: {
			read: description:   "Read monitoring rule"
			update: description: "Update monitoring rule"
			delete: description: "Delete monitoring rule"
		}
	}

	envoy: {omit: true}

	service: {
		extraServices:       false
		genAccessController: true

		// Editors of Govern › Monitoring Rules write it in a project draft.
		projectSections: ["govern.monitoringRules"]

		// project-state lock: block writes unless the owning project is a draft
		guard: true

		filterProp: "search"

		undelete: false

		updateFields: ["Name", "Status", "Pattern", "RiskScenarioID", "OwnerID", "UpdatedBy"]

		hooks: {
			beforeCreate: true
			beforeUpdate: true
			beforeDelete: true
		}
	}

	store: {
		api: {
			lookups: [
				{
					fields: ["id"]
					description: """
						searches for monitoring rule by ID

						It also returns deleted entries.
						"""
				},
			]
		}
	}
}
