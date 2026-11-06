package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

_project_dpiaDefs: {
	// Everything on a DPIA process that is not a filterable column.
	ProjectDpiaMeta: {name: "ProjectDpiaMeta", fields: [
		// Why the personal data is processed, as written by the project.
		{name: "Purpose", type: "string", json: "purpose"},
		// Whose personal data it is.
		{name: "Subjects", type: "string", json: "subjects"},
		// The project resources the processing runs on, as "<kind>/<id>"
		// references, the form an AI system entry uses.
		{name: "Resources", type: "string", slice: true, json: "resources"},
		// The answers to the GDPR Art. 35 screening questions; the result is
		// worked out from them.
		{name: "Classification", type: _project_dpiaDefs.ProjectDpiaClassification, ptr: true, json: "classification,omitempty"},
		// The preset icon and palette colour of its tile wherever it is shown.
		{name: "Icon", type: "string", json: "icon,omitempty"},
		{name: "Color", type: "string", json: "color,omitempty"},
	]}
	// One answer per screening step, by the step's key. A step left
	// unanswered is empty; a multi-choice step holds every option picked,
	// "none" alone when none applies.
	ProjectDpiaClassification: {name: "ProjectDpiaClassification", fields: [
		{name: "PdCats", type: "string", slice: true, json: "pdCats,omitempty"},
		{name: "Mand", type: "string", slice: true, json: "mand,omitempty"},
		{name: "List", type: "string", json: "list,omitempty"},
		{name: "Crit", type: "string", slice: true, json: "crit,omitempty"},
		{name: "Exempt", type: "string", json: "exempt,omitempty"},
	]}
}

project_dpia: {
	features: {
		labels: false
	}

	types: {
		gen: true
		jsonTypesPtr: ["ProjectDpiaClassification"]
		defs: _project_dpiaDefs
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
			// GDPR Art. 6(1) lawful basis: a | b | c | d | e | f, empty while
			// not yet chosen.
			basis: {
				goType:   "string"
				sortable: true
				dal: {type: "Text", length: 8}
			}
			// Outcome of the Art. 35 screening, worked out from the answers:
			// out-of-scope | exempt | required | recommended | not-required,
			// empty while unsettled.
			result: {
				goType:   "string"
				sortable: true
				dal: {type: "Text", length: 32}
			}
			meta: {
				type: _project_dpiaDefs.ProjectDpiaMeta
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
			project_dpia_id: {goType: "[]uint64", ident: "projectDpiaID", storeIdent: "id"}
			tenant_id:       schema.TenantFilterField
			project_id:      schema.ProjectFilterField
			result:          {goType: "string"}
			deleted:         {goType: "filter.State", storeIdent: "deleted_at"}
		}
		query: ["name"]
		byValue: ["project_dpia_id", "project_id", "result"]
		byNilState: ["deleted"]
	}

	rbac: {
		operations: {
			read: description:   "Read DPIA process"
			update: description: "Update DPIA process"
			delete: description: "Delete DPIA process"
		}
	}

	envoy: {omit: true}

	service: {
		extraServices:       false
		genAccessController: true

		// Editors of Govern › DPIA write it in a project draft.
		projectSections: ["govern.dpia"]

		// project-state lock: block writes unless the owning project is a draft
		guard: true

		filterProp: "search"

		undelete: false

		updateFields: ["Name", "Basis", "Result", "UpdatedBy"]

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
						searches for DPIA process by ID

						It also returns deleted DPIA processes.
						"""
				},
			]
		}
	}
}
