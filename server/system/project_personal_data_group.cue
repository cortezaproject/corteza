package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

_project_personal_data_groupDefs: {
	// Everything on a field group that is not a filterable column.
	ProjectPersonalDataGroupMeta: {name: "ProjectPersonalDataGroupMeta", fields: [
		{name: "Picks", slice: true, type: _project_personal_data_groupDefs.ProjectPersonalDataGroupPick, json: "picks,omitempty"},
		{name: "Purposes", slice: true, type: _project_personal_data_groupDefs.ProjectPersonalDataGroupPurpose, json: "purposes,omitempty"},
	]}

	// The fields of one module the group marks as personal data, by field
	// name.
	ProjectPersonalDataGroupPick: {name: "ProjectPersonalDataGroupPick", fields: [
		{name: "ModuleID", type: "string", json: "moduleID,omitempty"},
		{name: "Fields", slice: true, type: "string", json: "fields,omitempty"},
	]}

	// One purpose the group's fields are processed for, with its Art. 6(1)
	// basis and what GDPR asks to be recorded with it.
	ProjectPersonalDataGroupPurpose: {name: "ProjectPersonalDataGroupPurpose", fields: [
		{name: "ID", type: "string", json: "id,omitempty"},
		{name: "Purpose", type: "string", json: "purpose,omitempty"},
		// consent | contract | legal-obligation | vital-interests | public-task | legitimate-interests
		{name: "Basis", type: "string", json: "basis,omitempty"},
		{name: "Necessity", type: "string", json: "necessity,omitempty"},
		{name: "Transparency", type: "string", json: "transparency,omitempty"},
		{name: "Retention", type: "string", json: "retention,omitempty"},
	]}
}

// Govern › Data Governance › Personal data: a group of module fields the
// project declares as personal data, with the purposes they are processed
// for.
project_personal_data_group: {
	features: {
		labels: false
	}

	types: {
		gen:  true
		defs: _project_personal_data_groupDefs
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
			meta: {
				type: _project_personal_data_groupDefs.ProjectPersonalDataGroupMeta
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
			project_personal_data_group_id: {goType: "[]uint64", ident: "projectPersonalDataGroupID", storeIdent: "id"}
			tenant_id:                      schema.TenantFilterField
			project_id:                     schema.ProjectFilterField
			deleted:                        {goType: "filter.State", storeIdent: "deleted_at"}
		}

		query: ["name"]
		byValue: ["project_personal_data_group_id", "project_id"]
		byNilState: ["deleted"]
	}

	rbac: {
		operations: {
			read: description:   "Read personal data field group"
			update: description: "Update personal data field group"
			delete: description: "Delete personal data field group"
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

		updateFields: ["Name", "UpdatedBy"]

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
						searches for personal data field group by ID

						It also returns deleted entries.
						"""
				},
			]
		}
	}
}
