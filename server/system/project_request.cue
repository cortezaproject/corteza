package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

_project_requestDefs: {
	// Everything on a request that is not a filterable column.
	ProjectRequestMeta: {name: "ProjectRequestMeta", fields: [
		// Provider-neutral labels.
		{name: "Tags", slice: true, type: "string", json: "tags,omitempty"},
		// The fields its type adds to the envelope, by their canonical key
		// ("incident_category", "severity", …).
		{name: "Fields", goType: "map[string]string", json: "fields,omitempty"},
		// How many it affects and how soon it must be dealt with (high,
		// medium or low); its priority comes from the two through the desk's
		// impact × urgency table. An approval has neither.
		{name: "Impact", type: "string", json: "impact,omitempty"},
		{name: "Urgency", type: "string", json: "urgency,omitempty"},
		// What was done and why it fixes it; required to resolve.
		{name: "Resolution", type: "string", json: "resolution,omitempty"},
		// The monitoring rule action that filed it.
		{name: "ActionID", type: "string", json: "actionID,omitempty"},
		// Times the rule fired again while it was open, and when it last did.
		{name: "Repeats", type: "int", json: "repeats,omitempty"},
		{name: "LastFiredAt", type: "time.Time", ptr: true, json: "lastFiredAt,omitempty"},
		// A backlog item its parent cannot be resolved without, while open.
		{name: "BlocksParent", type: "bool", json: "blocksParent,omitempty"},
		// The service level it is worked to and its targets in minutes, fixed
		// when it was raised; a due-date policy's resolve target is the time
		// from its start to its due date.
		{name: "SLAPolicy", type: "string", json: "slaPolicy,omitempty"},
		{name: "RespondMins", type: "int", json: "respondMins,omitempty"},
		{name: "ResolveMins", type: "int", json: "resolveMins,omitempty"},
		// The stage each clock was last told of (respond, resolve: warned or
		// breached), so the desk tells of each once.
		{name: "SLATold", goType: "map[string]string", json: "slaTold,omitempty"},
		// What the triage advisor recommended for it, or why it could not.
		{name: "Advice", goType: "*ProjectRequestAdvice", json: "advice,omitempty"},
		// Why a person gave it another priority than the advisor recommended.
		{name: "TriageReason", type: "string", json: "triageReason,omitempty"},
	]}
}

// A Manage request: an incident, feature request, privacy request, task,
// review or backlog item. Requests belong to the whole revision chain and are
// tagged with every version from the one they were raised on to the last one
// they were carried over to.
project_request: {
	features: {
		labels: false
	}

	types: {
		gen:  true
		defs: _project_requestDefs
	}

	model: {
		attributes: {
			id:        schema.IdField & {json: "requestID,string"}
			tenant_id: schema.TenantRefField
			// The chain's root project.
			project_id: schema.ProjectRefField & {
				json: {field: "projectID", string: true}
			}
			// The version it was raised on.
			revision_id: {
				ident:      "revisionID"
				expIdent:   "RevisionID"
				goType:     "uint64"
				storeIdent: "rel_revision"
				dal: {type: "ID", default: 0}
				json: {field: "revisionID", string: true}
				sortable: true
			}
			// The newest version it is tagged with: the one it was raised on,
			// or the live version a publish last carried it over to.
			last_revision_id: {
				ident:      "lastRevisionID"
				expIdent:   "LastRevisionID"
				goType:     "uint64"
				storeIdent: "rel_last_revision"
				dal: {type: "ID", default: 0}
				json: {field: "lastRevisionID", string: true}
			}
			// Raised on the chain's draft, to try its setup out; numbered apart
			// and shown as "TEST-INC-0001".
			test: {
				goType: "bool"
				dal: {type: "Boolean", default: false}
			}
			// Filed by a rule, an agent, the API or an automation and not yet
			// confirmed or reclassified by a person; listed in Triage.
			untriaged: {
				goType: "bool"
				dal: {type: "Boolean", default: false}
			}
			// incident | feature_request | privacy_request | task | review | issue_backlog
			type: {
				goType:   "string"
				sortable: true
				dal: {type: "Text", length: 32}
			}
			// Numbered per chain, type and test flag; shown as "INC-0001".
			ref_no: {
				ident:    "refNo"
				expIdent: "RefNo"
				goType:   "int"
				sortable: true
				dal: {type: "Number", meta: {"rdbms:type": "integer"}}
			}
			title: {
				goType:   "string"
				sortable: true
				dal: {type: "Text", length: 255}
			}
			description: {
				goType: "string"
				dal: {type: "Text", length: 0}
			}
			// new | assigned | in_progress | waiting_customer | waiting_third_party | resolved | closed
			status: {
				goType:   "string"
				sortable: true
				dal: {type: "Text", length: 32}
			}
			// critical | high | medium | low
			priority: {
				goType:   "string"
				sortable: true
				dal: {type: "Text", length: 16}
			}
			// The Service Desk queue it is worked in, one of its type's
			// (ProjectRequestQueues); routed when raised.
			queue: {
				goType:   "string"
				sortable: true
				dal: {type: "Text", length: 32}
			}
			// desk | portal | api | email | monitoring | automation | agent | import
			source: {
				goType: "string"
				dal: {type: "Text", length: 32}
			}
			// The intake channel a request logged at the desk was received by,
			// by its ID in the desk's intake settings ("phone", "walk_in", …).
			channel: {
				goType: "string"
				dal: {type: "Text", length: 64}
			}
			// Who asked: the project end-user's user ID when they are one, or
			// a name and a way to reach them as the agent typed them.
			requester_id: {
				schema.AttributeUserRef
				ident:      "requesterID"
				expIdent:   "RequesterID"
				storeIdent: "rel_requester"
				json:       "requesterID,string"
			}
			requester_name: {
				ident:    "requesterName"
				expIdent: "RequesterName"
				goType:   "string"
				dal: {type: "Text", length: 255}
			}
			requester_contact: {
				ident:    "requesterContact"
				expIdent: "RequesterContact"
				goType:   "string"
				dal: {type: "Text", length: 255}
			}
			// Must be a member of the project.
			assignee_id: {
				schema.AttributeUserRef
				ident:      "assigneeID"
				expIdent:   "AssigneeID"
				storeIdent: "rel_assignee"
				json:       "assigneeID,string"
				sortable:   true
			}
			// A risk scenario of the version it was raised on.
			risk_scenario_id: {
				ident:      "riskScenarioID"
				expIdent:   "RiskScenarioID"
				goType:     "uint64"
				storeIdent: "rel_risk_scenario"
				dal: {type: "Ref", refModelResType: "corteza::system:project-fria-scenario"}
				json: {field: "riskScenarioID", string: true}
			}
			// An AI system of the version it was raised on.
			ai_system_id: {
				ident:      "aiSystemID"
				expIdent:   "AiSystemID"
				goType:     "uint64"
				storeIdent: "rel_ai_system"
				dal: {type: "Ref", refModelResType: "corteza::system:project-ai-system"}
				json: {field: "aiSystemID", string: true}
			}
			// The monitoring rule whose firing opened it; 0 when raised by hand.
			rule_id: {
				ident:      "ruleID"
				expIdent:   "RuleID"
				goType:     "uint64"
				storeIdent: "rel_rule"
				dal: {type: "Ref", refModelResType: "corteza::system:project-monitoring-rule"}
				json: {field: "ruleID", string: true}
			}
			firing_id: {
				ident:      "firingID"
				expIdent:   "FiringID"
				goType:     "uint64"
				storeIdent: "rel_firing"
				dal: {type: "ID", default: 0}
				json: {field: "firingID", string: true}
			}
			// The request a backlog item belongs to; 0 for none.
			parent_id: {
				ident:      "parentID"
				expIdent:   "ParentID"
				goType:     "uint64"
				storeIdent: "rel_parent"
				dal: {type: "ID", default: 0}
				json: {field: "parentID", string: true}
			}
			due_at:      schema.SortableTimestampNilField
			resolved_at: schema.SortableTimestampNilField
			// When its first response and its resolution are due: its start plus
			// the policy's targets, moved later by every pause. No first
			// response is due under a due-date policy.
			respond_by: schema.SortableTimestampNilField
			resolve_by: schema.SortableTimestampNilField
			// When it first left New.
			responded_at: schema.SortableTimestampNilField
			// When its clocks stopped for a waiting status; nil while they run.
			paused_at: schema.SortableTimestampNilField
			// When its running clock reaches the warning share of its target; nil
			// while paused, resolved or without a clock.
			sla_warn_at: schema.SortableTimestampNilField
			meta: {
				type: _project_requestDefs.ProjectRequestMeta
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
			"project": {attribute: "project_id"}
		}
	}

	filter: {
		struct: {
			project_request_id: {goType: "[]uint64", ident: "projectRequestID", storeIdent: "id"}
			tenant_id:          schema.TenantFilterField
			project_id:         schema.ProjectFilterField
			project_ids: {goType: "[]uint64", ident: "projectIDs", storeIdent: "rel_project"}
			revision_id: {goType: "uint64", ident: "revisionID", storeIdent: "rel_revision"}
			revision_ids: {goType: "[]uint64", ident: "revisionIDs", storeIdent: "rel_revision"}
			last_revision_ids: {goType: "[]uint64", ident: "lastRevisionIDs", storeIdent: "rel_last_revision"}
			type: {goType: "string"}
			status: {goType: "[]string"}
			priority: {goType: "[]string"}
			queue: {goType: "string"}
			channel: {goType: "string"}
			assignee_id: {goType: "uint64", ident: "assigneeID", storeIdent: "rel_assignee"}
			rule_id: {goType: "uint64", ident: "ruleID", storeIdent: "rel_rule"}
			firing_id: {goType: "uint64", ident: "firingID", storeIdent: "rel_firing"}
			parent_id: {goType: "uint64", ident: "parentID", storeIdent: "rel_parent"}
			deleted: {goType: "filter.State", storeIdent: "deleted_at"}
		}

		query: ["title"]
		byValue: ["project_request_id", "tenant_id", "project_id", "project_ids", "revision_id", "revision_ids", "last_revision_ids", "type", "status", "priority", "queue", "channel", "assignee_id", "rule_id", "firing_id", "parent_id"]
		byNilState: ["deleted"]
	}

	rbac: {
		operations: {
			read: description:   "Read request"
			update: description: "Update request"
			delete: description: "Delete request"
		}
	}

	envoy: {omit: true}

	store: {
		api: {
			lookups: [
				{
					fields: ["id"]
					description: """
						searches for request by ID

						It also returns deleted entries.
						"""
				},
			]
		}
	}
}
