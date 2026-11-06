package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

_project_sensitive_dataDefs: {
	// Everything on a register entry that is not a filterable column.
	ProjectSensitiveDataMeta: {name: "ProjectSensitiveDataMeta", fields: [
		{name: "Subject", type: "string", json: "subject,omitempty"},
		{name: "Description", type: "string", json: "description,omitempty"},
		{name: "Purpose", type: "string", json: "purpose,omitempty"},
		{name: "Source", type: "string", json: "source,omitempty"},
		{name: "ReviewedAt", type: "time.Time", ptr: true, json: "reviewedAt,omitempty"},
		{name: "Locations", slice: true, type: _project_sensitive_dataDefs.ProjectSensitiveDataLocation, json: "locations,omitempty"},
		{name: "Roles", slice: true, type: "string", json: "roles,omitempty"},
		{name: "Retention", type: "string", json: "retention,omitempty"},
		{name: "Deletion", type: "string", json: "deletion,omitempty"},
		{name: "Controls", slice: true, type: "string", json: "controls,omitempty"},
		{name: "Recipients", slice: true, type: "string", json: "recipients,omitempty"},
		{name: "Countries", slice: true, type: "string", json: "countries,omitempty"},
		// The preset icon and palette colour of its tile wherever it is shown.
		{name: "Icon", type: "string", json: "icon,omitempty"},
		{name: "Color", type: "string", json: "color,omitempty"},
	]}

	// One place the data is held.
	ProjectSensitiveDataLocation: {name: "ProjectSensitiveDataLocation", fields: [
		{name: "ID", type: "string", json: "id,omitempty"},
		{name: "Kind", type: "string", json: "kind,omitempty"},
		{name: "Place", type: "string", json: "place,omitempty"},
		// The project module a database-field location names, so the field
		// keeps its level when the module is renamed; Field holds its name.
		{name: "ModuleID", type: "string", json: "moduleID,omitempty"},
		{name: "Field", type: "string", json: "field,omitempty"},
		{name: "Region", type: "string", json: "region,omitempty"},
		{name: "Persistence", type: "string", json: "persistence,omitempty"},
	]}
}

project_sensitive_data: {
	features: {
		labels: false
	}

	types: {
		gen:  true
		defs: _project_sensitive_dataDefs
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
			// personal | special-category | financial | credentials | derived | commercial
			category: {
				goType:   "string"
				sortable: true
				dal: {type: "Text", length: 64}
			}
			// public | internal | confidential | restricted
			level: {
				goType:   "string"
				sortable: true
				dal: {type: "Text", length: 32}
			}
			// draft | under-review | active | retired
			status: {
				goType:   "string"
				sortable: true
				dal: {type: "Text", length: 32}
			}
			// Accountable person; must be a member of the project.
			owner_id: {
				schema.AttributeUserRef
				ident:      "ownerID"
				storeIdent: "rel_owner"
				json:       "ownerID,string"
				sortable:   true
			}
			meta: {
				type: _project_sensitive_dataDefs.ProjectSensitiveDataMeta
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
			project_sensitive_data_id: {goType: "[]uint64", ident: "projectSensitiveDataID", storeIdent: "id"}
			tenant_id:                 schema.TenantFilterField
			project_id:                schema.ProjectFilterField
			category:                  {goType: "string"}
			level:                     {goType: "string"}
			status:                    {goType: "string"}
			owner_id:                  {goType: "uint64", ident: "ownerID", storeIdent: "rel_owner"}
			deleted:                   {goType: "filter.State", storeIdent: "deleted_at"}
		}
		query: ["name"]
		byValue: ["project_sensitive_data_id", "project_id", "category", "level", "status", "owner_id"]
		byNilState: ["deleted"]
	}

	rbac: {
		operations: {
			read: description:   "Read sensitive data register entry"
			update: description: "Update sensitive data register entry"
			delete: description: "Delete sensitive data register entry"
		}
	}

	envoy: {omit: true}

	service: {
		extraServices:       false
		genAccessController: true

		// Editors of its section write it in a project draft.
		projectSections: ["context.sensitiveData", "govern.sensitiveData"]

		// project-state lock: block writes unless the owning project is a draft
		guard: true

		filterProp: "search"

		undelete: false

		updateFields: ["Name", "Category", "Level", "Status", "OwnerID", "UpdatedBy"]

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
						searches for sensitive data register entry by ID

						It also returns deleted entries.
						"""
				},
			]
		}
	}
}
