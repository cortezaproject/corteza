package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

// A progressive web app built outside @Human that a project version's
// end-users install (Build › Progressive web apps): where it starts, who may
// open it, the auth client it signs people in through, what it stores on the
// device and how, the security controls in place, who maintains it and the
// source of the version. Per version, like the rest of Build.
_project_pwaDefs: {
	ProjectPwaMeta: {name: "ProjectPwaMeta", fields: [
		{name: "Description", type: "string", json: "description"},
		{name: "Controls", type: "string", slice: true, json: "controls"},
		{name: "Stores", slice: true, type: _project_pwaDefs.ProjectPwaStore, json: "stores"},
		{name: "Maintainer", type: _project_external_formDefs.ProjectExternalMaintainer, json: "maintainer"},
		{name: "Source", type: _project_external_formDefs.ProjectExternalSource, json: "source"},
	]}
	ProjectPwaStore: {name: "ProjectPwaStore", fields: [
		{name: "Name", type: "string", json: "name"},
		{name: "Kind", type: "string", json: "kind"},
		{name: "Encryption", type: "string", json: "encryption"},
	]}
}

project_pwa: {
	features: {
		labels: false
	}

	types: {
		gen:  true
		defs: _project_pwaDefs
	}

	model: {
		attributes: {
			id:        schema.IdField
			tenant_id: schema.TenantRefField
			project_id: schema.ProjectRefField & {
				json: {field: "projectID", string: true}
			}
			name: {
				goType:   "string"
				sortable: true
				dal: {type: "Text", length: 255}
			}
			url: {
				ident:    "url"
				expIdent: "URL"
				goType:   "string"
				dal: {type: "Text", length: 2048}
			}
			access: {
				goType:   "string"
				sortable: true
				dal: {type: "Text", length: 8}
			}
			client_id: {
				ident:      "clientID"
				expIdent:   "ClientID"
				goType:     "uint64"
				storeIdent: "rel_auth_client"
				dal: {type: "ID", default: 0}
				json: {field: "clientID", string: true}
			}
			meta: {
				type: _project_pwaDefs.ProjectPwaMeta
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
			project_pwa_id: {goType: "[]uint64", ident: "projectPwaID", storeIdent: "id"}
			tenant_id:                schema.TenantFilterField
			project_id:               schema.ProjectFilterField
			access: {goType: "string"}
			deleted: {goType: "filter.State", storeIdent: "deleted_at"}
		}
		query: ["name", "url"]
		byValue: ["project_pwa_id", "project_id", "access"]
		byNilState: ["deleted"]
	}

	rbac: {
		operations: {
			read: description:   "Read progressive web app"
			update: description: "Update progressive web app"
			delete: description: "Delete progressive web app"
		}
	}

	envoy: {omit: true}

	service: {
		extraServices:       false
		genAccessController: true

		projectBuild: true

		// project-state lock: block writes unless the owning project is a draft
		guard: true

		filterProp: "search"

		undelete: false

		updateFields: ["Name", "URL", "Access", "ClientID", "UpdatedBy"]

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
						searches for progressive web app by ID

						It also returns deleted progressive web apps.
						"""
				},
			]
		}
	}
}
