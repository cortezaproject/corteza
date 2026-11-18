package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

_project_runtime_enforcementDefs: {
	// Everything on an enforcement that is not a filterable column.
	ProjectRuntimeEnforcementMeta: {name: "ProjectRuntimeEnforcementMeta", fields: [
		// kind terms: one keyword or key term each.
		{name: "Terms", slice: true, type: "string", json: "terms,omitempty"},
		// kind regex: RE2 patterns, any of which matching is a hit.
		{name: "Patterns", slice: true, type: "string", json: "patterns,omitempty"},
		// kind pii: the built-in detectors run (email, phone, iban, card).
		{name: "Detectors", slice: true, type: "string", json: "detectors,omitempty"},
		// kind classifier: the Llama Guard provider asked, and the categories
		// that count as a hit; none listed counts any unsafe verdict.
		{name: "ClassifierProviderID", type: "uint64", json: "classifierProviderID,string,omitempty"},
		{name: "ClassifierCategories", slice: true, type: "string", json: "classifierCategories,omitempty"},
		// Shown in place of the withheld turn; empty uses the built-in notice.
		{name: "Message", type: "string", json: "message,omitempty"},
		// Whether the notice names the term that tripped.
		{name: "RevealTerm", type: "bool", json: "revealTerm,omitempty"},
		// text | file: how the terms were entered
		{name: "Source", type: "string", json: "source,omitempty"},
		// The attached list the terms were read from.
		{name: "FileName", type: "string", json: "fileName,omitempty"},
		{name: "Notes", type: "string", json: "notes,omitempty"},
		// The preset icon and palette colour of its tile wherever it is shown.
		{name: "Icon", type: "string", json: "icon,omitempty"},
		{name: "Color", type: "string", json: "color,omitempty"},
	]}
}

// Govern › Runtime Enforcement: a check run on one agent or chatbot of an AI
// system, at one stage of its turns: what the user sends, the tool calls it
// makes, what the tools return, or its reply.
project_runtime_enforcement: {
	features: {
		labels: false
	}

	types: {
		gen:  true
		defs: _project_runtime_enforcementDefs
	}

	model: {
		attributes: {
			id:        schema.IdField
			tenant_id: schema.TenantRefField
			project_id: schema.ProjectRefField & {
				// hand-written tag has no omitempty (owning project ref)
				json: {field: "projectID", string: true}
			}
			title: {
				goType:   "string"
				sortable: true
				dal: {type: "Text", length: 255}
			}
			// active | draft | paused; only an active one is checked
			status: {
				goType:   "string"
				sortable: true
				dal: {type: "Text", length: 32}
			}
			// input | toolCall | toolResult | output
			stage: {
				goType: "string"
				dal: {type: "Text", length: 32}
			}
			// terms | regex | pii | classifier
			kind: {
				goType: "string"
				dal: {type: "Text", length: 32}
			}
			// block | rephrase | redact | flag
			action: {
				goType: "string"
				dal: {type: "Text", length: 32}
			}
			// stem | exact; kind terms only
			matching: {
				goType: "string"
				dal: {type: "Text", length: 32}
			}
			ai_system_id: {
				ident:      "aiSystemID"
				goType:     "uint64"
				storeIdent: "rel_ai_system"
				dal: {type: "Ref", refModelResType: "corteza::system:project-ai-system"}
				json: {field: "aiSystemID", string: true}
				sortable: true
			}
			// The risk scenario the enforcement mitigates.
			risk_scenario_id: {
				ident:      "riskScenarioID"
				expIdent:   "RiskScenarioID"
				goType:     "uint64"
				storeIdent: "rel_risk_scenario"
				dal: {type: "Ref", refModelResType: "corteza::system:project-fria-scenario"}
				json: {field: "riskScenarioID", string: true}
				sortable: true
			}
			// The agent or chatbot whose turns are checked, as "<kind>/<id>"
			// like an AI system entry; empty while none is chosen.
			resource_ref: {
				ident:    "resourceRef"
				expIdent: "ResourceRef"
				goType:   "string"
				json:     "resourceRef,omitempty"
				dal: {type: "Text", length: 512}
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
				type: _project_runtime_enforcementDefs.ProjectRuntimeEnforcementMeta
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
			project_runtime_enforcement_id: {goType: "[]uint64", ident: "projectRuntimeEnforcementID", storeIdent: "id"}
			tenant_id:                      schema.TenantFilterField
			project_id:                     schema.ProjectFilterField
			status:                         {goType: "string"}
			ai_system_id:                   {goType: "uint64", ident: "aiSystemID", storeIdent: "rel_ai_system"}
			risk_scenario_id:               {goType: "uint64", ident: "riskScenarioID", storeIdent: "rel_risk_scenario"}
			resource_ref:                   {goType: "string", ident: "resourceRef"}
			owner_id:                       {goType: "uint64", ident: "ownerID", storeIdent: "rel_owner"}
			deleted:                        {goType: "filter.State", storeIdent: "deleted_at"}
		}

		query: ["title"]
		byValue: ["project_runtime_enforcement_id", "project_id", "status", "ai_system_id", "risk_scenario_id", "resource_ref", "owner_id"]
		byNilState: ["deleted"]
	}

	rbac: {
		operations: {
			read: description:   "Read runtime enforcement"
			update: description: "Update runtime enforcement"
			delete: description: "Delete runtime enforcement"
		}
	}

	envoy: {omit: true}

	service: {
		extraServices:       false
		genAccessController: true

		// Editors of Govern › Runtime Enforcement write it in a project draft.
		projectSections: ["govern.runtimeEnforcement"]

		// project-state lock: block writes unless the owning project is a draft
		guard: true

		filterProp: "search"

		undelete: false

		updateFields: ["Title", "Status", "Stage", "Kind", "Action", "Matching", "AiSystemID", "RiskScenarioID", "ResourceRef", "OwnerID", "UpdatedBy"]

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
						searches for runtime enforcement by ID

						It also returns deleted entries.
						"""
				},
			]
		}
	}
}
