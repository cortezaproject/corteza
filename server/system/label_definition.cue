package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

// A label in the catalogue: the name, colour and icon a label key is shown
// with. Resources carry the key (pkg/label); a definition in no project (0) is
// global, one in a project applies only to that project's resources.
label_definition: {
	features: {
		labels: false
	}

	types: {
		gen: true
	}

	model: {
		attributes: {
			id:         schema.IdField
			tenant_id:  schema.TenantRefField
			project_id: schema.ProjectRefField
			key: {
				goType:   "string"
				sortable: true
				dal: {type: "Text", length: 64}
			}
			name: {
				goType:   "string"
				sortable: true
				dal: {type: "Text", length: 255}
			}
			// One of the catalogue hues (types.LabelHues).
			color: {
				goType: "string"
				dal: {type: "Text", length: 32}
			}
			// A PrimeIcons class, e.g. "pi pi-flag".
			icon: {
				goType: "string"
				dal: {type: "Text", length: 64}
			}
			description: {
				goType: "string"
				dal: {type: "Text"}
				json: {field: "description", omitEmpty: true}
			}

			created_at: schema.SortableTimestampNowField
			updated_at: schema.SortableTimestampNilField
			deleted_at: schema.SortableTimestampNilField
			created_by: schema.AttributeUserRef & {json: {field: "createdBy", "string": true}}
			updated_by: schema.AttributeUserRef
			deleted_by: schema.AttributeUserRef
		}

		indexes: {
			"primary": {attribute: "id"}
			"unique_key_per_project": {
				fields: [{attribute: "project_id"}, {attribute: "key", modifiers: ["LOWERCASE"]}]
				predicate: "deleted_at IS NULL"
			}
		}
	}

	filter: {
		struct: {
			label_definition_id: {goType: "[]uint64", ident: "labelDefinitionID", storeIdent: "id"}
			tenant_id:           schema.TenantFilterField
			project_id:          schema.ProjectFilterField
			// With projectID: the project's labels and the global ones.
			include_global: {goType: "bool", ident: "includeGlobal"}
			// Without projectID: only the global labels.
			global_only: {goType: "bool", ident: "globalOnly"}
			key: {goType: "[]string"}
			deleted: {goType: "filter.State", storeIdent: "deleted_at"}
		}

		query: ["key", "name"]
		byValue: ["label_definition_id"]
		byNilState: ["deleted"]
	}

	rbac: {
		operations: {
			read: description:   "Read label"
			update: description: "Update label"
			delete: description: "Delete label"
		}
	}

	service: {
		// Builders of a project create its labels in their draft.
		projectBuild: true

		// project-state lock: block writes unless the owning project is a draft
		guard: true

		extraServices:       false
		genAccessController: true

		undelete: false

		filterProp: "search"

		updateFields: ["Name", "Color", "Icon", "Description", "UpdatedBy"]

		hooks: {
			beforeCreate: true
			beforeUpdate: true
			beforeDelete: true
		}
	}

	envoy: {
		omit: true
	}

	store: {
		api: {
			lookups: [
				{
					fields: ["id"]
					description: """
						searches for label definition by ID

						It also returns deleted label definitions.
						"""
				},
			]
		}
	}
}
