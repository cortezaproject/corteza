package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

// Govern › Data Governance › Classification: the sensitivity level the
// project gives one field of one of its modules. A field with no row is
// unclassified.
project_field_classification: {
	features: {
		labels: false
	}

	types: {
		gen: true
	}

	model: {
		attributes: {
			id:        schema.IdField
			tenant_id: schema.TenantRefField
			project_id: schema.ProjectRefField & {
				// hand-written tag has no omitempty (owning project ref)
				json: {field: "projectID", string: true}
			}
			module_id: {
				ident:      "moduleID"
				expIdent:   "ModuleID"
				goType:     "uint64"
				json:       "moduleID,string"
				storeIdent: "rel_module"
				dal: {type: "ID", default: 0}
				sortable: true
			}
			field_name: {
				ident:    "fieldName"
				expIdent: "FieldName"
				goType:   "string"
				json:     "fieldName"
				sortable: true
				dal: {type: "Text", length: 255}
			}
			// public | internal | confidential | restricted
			level: {
				goType:   "string"
				sortable: true
				dal: {type: "Text", length: 32}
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
			"unique_field_per_project": {
				fields: [{attribute: "project_id"}, {attribute: "module_id"}, {attribute: "field_name"}]
				predicate: "deleted_at IS NULL"
			}
		}
	}

	filter: {
		struct: {
			project_field_classification_id: {goType: "[]uint64", ident: "projectFieldClassificationID", storeIdent: "id"}
			tenant_id:                       schema.TenantFilterField
			project_id:                      schema.ProjectFilterField
			module_id:                       {goType: "uint64", ident: "moduleID", storeIdent: "rel_module"}
			field_name:                      {goType: "string", ident: "fieldName"}
			level:                           {goType: "string"}
			deleted:                         {goType: "filter.State", storeIdent: "deleted_at"}
		}

		byValue: ["project_field_classification_id", "project_id", "module_id", "field_name", "level"]
		byNilState: ["deleted"]
	}

	rbac: {
		operations: {
			read: description:   "Read field classification"
			update: description: "Update field classification"
			delete: description: "Delete field classification"
		}
	}

	envoy: {omit: true}

	service: {
		extraServices:       false
		genAccessController: true

		// Editors of the sensitive data register write it in a project draft.
		projectSections: ["context.sensitiveData", "govern.sensitiveData"]

		// project-state lock: block writes unless the owning project is a draft
		guard: true

		filterProp: "search"

		undelete: false

		updateFields: ["Level", "UpdatedBy"]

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
						searches for field classification by ID

						It also returns deleted entries.
						"""
				},
			]
		}
	}
}
