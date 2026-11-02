package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

// A form built outside @Human that a project version's end-users fill in
// (Build › External Forms): where it is, who may open it, the auth client it
// reaches @Human through, the security controls in place, who maintains it
// and the source of the version. Per version, like the rest of Build.
_project_external_formDefs: {
	ProjectExternalFormMeta: {name: "ProjectExternalFormMeta", fields: [
		{name: "Description", type: "string", json: "description"},
		{name: "Controls", type: "string", slice: true, json: "controls"},
		{name: "Maintainer", type: _project_external_formDefs.ProjectExternalMaintainer, json: "maintainer"},
		{name: "Source", type: _project_external_formDefs.ProjectExternalSource, json: "source"},
	]}
	// Who maintains external software and its source; Progressive web apps
	// (project_pwa.cue) use them too.
	ProjectExternalMaintainer: {name: "ProjectExternalMaintainer", fields: [
		{name: "Type", type: "string", json: "type"},
		{name: "UserID", type: "uint64", json: "userID,string,omitempty"},
		{name: "Name", type: "string", json: "name"},
		{name: "Contact", type: "string", json: "contact"},
	]}
	ProjectExternalSource: {name: "ProjectExternalSource", fields: [
		{name: "Version", type: "string", json: "version"},
		{name: "Repo", type: "string", json: "repo"},
		{name: "Ref", type: "string", json: "ref"},
		{name: "Note", type: "string", json: "note"},
	]}
}

project_external_form: {
	features: {
		labels: false
	}

	types: {
		gen:  true
		defs: _project_external_formDefs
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
				type: _project_external_formDefs.ProjectExternalFormMeta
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
			project_external_form_id: {goType: "[]uint64", ident: "projectExternalFormID", storeIdent: "id"}
			tenant_id:                schema.TenantFilterField
			project_id:               schema.ProjectFilterField
			access: {goType: "string"}
			deleted: {goType: "filter.State", storeIdent: "deleted_at"}
		}
		query: ["name", "url"]
		byValue: ["project_external_form_id", "project_id", "access"]
		byNilState: ["deleted"]
	}

	rbac: {
		operations: {
			read: description:   "Read external form"
			update: description: "Update external form"
			delete: description: "Delete external form"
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
						searches for external form by ID

						It also returns deleted external forms.
						"""
				},
			]
		}
	}
}
