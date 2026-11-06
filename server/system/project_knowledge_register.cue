package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

_project_knowledge_registerDefs: {
	// Everything on a register entry that is not a filterable column.
	ProjectKnowledgeRegisterMeta: {name: "ProjectKnowledgeRegisterMeta", fields: [
		// The modules the knowledge base is built on; an AI system that includes
		// one of them reaches this entry.
		{name: "ModuleIDs", slice: true, type: "string", json: "moduleIDs,omitempty"},
		{name: "DocTypes", type: "string", json: "docTypes,omitempty"},
		// yes | no, empty while unanswered
		{name: "ThirdParty", type: "string", json: "thirdParty,omitempty"},
		// high | limited | prohibited | minimal | not-applicable
		{name: "ThirdPartyCategory", type: "string", json: "thirdPartyCategory,omitempty"},
		{name: "Provenance", type: "string", json: "provenance,omitempty"},
		{name: "CreatedOn", type: "time.Time", ptr: true, json: "createdOn,omitempty"},
		{name: "UpdatedOn", type: "time.Time", ptr: true, json: "updatedOn,omitempty"},
		// RFC 3339 timestamps of each import of material
		{name: "ImportDates", slice: true, type: "string", json: "importDates,omitempty"},
		{name: "Country", type: "string", json: "country,omitempty"},
		{name: "BusinessUnit", type: "string", json: "businessUnit,omitempty"},
		{name: "LegalDomain", type: "string", json: "legalDomain,omitempty"},
		{name: "Languages", slice: true, type: "string", json: "languages,omitempty"},
		{name: "Notes", type: "string", json: "notes,omitempty"},
		{name: "Reviews", slice: true, type: _project_knowledge_registerDefs.ProjectKnowledgeRegisterReview, json: "reviews,omitempty"},
		// The preset icon and palette colour of its tile wherever it is shown.
		{name: "Icon", type: "string", json: "icon,omitempty"},
		{name: "Color", type: "string", json: "color,omitempty"},
	]}

	// One review of the knowledge base, planned or done.
	ProjectKnowledgeRegisterReview: {name: "ProjectKnowledgeRegisterReview", fields: [
		{name: "ID", type: "string", json: "id,omitempty"},
		{name: "Title", type: "string", json: "title,omitempty"},
		// content-accuracy | bias-fairness | data-protection | security | regulatory-conformity | performance
		{name: "Type", type: "string", json: "type,omitempty"},
		// monthly | quarterly | six-monthly | annually | on-change
		{name: "Frequency", type: "string", json: "frequency,omitempty"},
		{name: "Scope", type: "string", json: "scope,omitempty"},
		{name: "ReviewerID", type: "string", json: "reviewerID,omitempty"},
		// open | in-progress | blocked | complete
		{name: "Status", type: "string", json: "status,omitempty"},
		{name: "Due", type: "time.Time", ptr: true, json: "due,omitempty"},
		{name: "ApproverID", type: "string", json: "approverID,omitempty"},
		{name: "Revision", type: "string", json: "revision,omitempty"},
		{name: "Backlog", slice: true, type: "string", json: "backlog,omitempty"},
	]}
}

// Govern › Data Governance › Knowledge bases: the governance record of each
// knowledge base a project retrieves from, built on its modules and optionally
// bound to a knowledge base of Build › Agents.
project_knowledge_register: {
	features: {
		labels: false
	}

	types: {
		gen:  true
		defs: _project_knowledge_registerDefs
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
			// draft | approved | archived | deprecated
			status: {
				goType:   "string"
				sortable: true
				dal: {type: "Text", length: 32}
			}
			// informational | decision-support | automated-decision
			intended_use: {
				ident:    "intendedUse"
				expIdent: "IntendedUse"
				goType:   "string"
				json:     "intendedUse,omitempty"
				sortable: true
				dal: {type: "Text", length: 32}
			}
			// The Build knowledge base the entry governs; 0 for material held
			// outside Build.
			knowledge_base_id: {
				ident:      "knowledgeBaseID"
				expIdent:   "KnowledgeBaseID"
				goType:     "uint64"
				json:       "knowledgeBaseID,string,omitempty"
				storeIdent: "rel_knowledge_base"
				dal: {type: "ID", default: 0}
				sortable: true
			}
			// Business owner; must be a member of the project.
			owner_id: {
				schema.AttributeUserRef
				ident:      "ownerID"
				storeIdent: "rel_owner"
				json:       "ownerID,string"
				sortable:   true
			}
			meta: {
				type: _project_knowledge_registerDefs.ProjectKnowledgeRegisterMeta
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
			project_knowledge_register_id: {goType: "[]uint64", ident: "projectKnowledgeRegisterID", storeIdent: "id"}
			tenant_id:                     schema.TenantFilterField
			project_id:                    schema.ProjectFilterField
			status:                        {goType: "string"}
			intended_use:                  {goType: "string", ident: "intendedUse"}
			knowledge_base_id:             {goType: "uint64", ident: "knowledgeBaseID", storeIdent: "rel_knowledge_base"}
			owner_id:                      {goType: "uint64", ident: "ownerID", storeIdent: "rel_owner"}
			deleted:                       {goType: "filter.State", storeIdent: "deleted_at"}
		}

		query: ["name"]
		byValue: ["project_knowledge_register_id", "project_id", "status", "intended_use", "knowledge_base_id", "owner_id"]
		byNilState: ["deleted"]
	}

	rbac: {
		operations: {
			read: description:   "Read knowledge register entry"
			update: description: "Update knowledge register entry"
			delete: description: "Delete knowledge register entry"
		}
	}

	envoy: {omit: true}

	service: {
		extraServices:       false
		genAccessController: true

		// Editors of Govern › Knowledge Bases write it in a project draft.
		projectSections: ["govern.knowledgeBases"]

		// project-state lock: block writes unless the owning project is a draft
		guard: true

		filterProp: "search"

		undelete: false

		updateFields: ["Name", "Status", "IntendedUse", "KnowledgeBaseID", "OwnerID", "UpdatedBy"]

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
						searches for knowledge register entry by ID

						It also returns deleted entries.
						"""
				},
			]
		}
	}
}
