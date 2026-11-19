package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

_project_policyDefs: {
	// Everything on a policy that is not a filterable column: the clause list,
	// the version history and the attachment details of a signed PDF.
	ProjectPolicyMeta: {name: "ProjectPolicyMeta", fields: [
		// Version of the AI application the policy was written against.
		{name: "AppVersion", type: "string", json: "appVersion,omitempty"},
		{name: "Clauses", slice: true, type: "string", json: "clauses,omitempty"},
		{name: "History", slice: true, type: _project_policyDefs.ProjectPolicyHistoryEntry, json: "history,omitempty"},
		// Attachment details of a pdf-kind policy.
		{name: "FileName", type: "string", json: "fileName,omitempty"},
		{name: "FileSize", type: "string", json: "fileSize,omitempty"},
		// The preset icon and palette colour of its tile wherever it is shown.
		{name: "Icon", type: "string", json: "icon,omitempty"},
		{name: "Color", type: "string", json: "color,omitempty"},
	]}

	// One published version of a policy.
	ProjectPolicyHistoryEntry: {name: "ProjectPolicyHistoryEntry", fields: [
		{name: "Version", type: "string", json: "version,omitempty"},
		{name: "AppVersion", type: "string", json: "appVersion,omitempty"},
		{name: "At", type: "time.Time", ptr: true, json: "at,omitempty"},
		{name: "By", type: "uint64", json: "by,string,omitempty"},
		{name: "Note", type: "string", json: "note,omitempty"},
	]}
}

project_policy: {
	features: {
		labels: false
	}

	types: {
		gen:  true
		defs: _project_policyDefs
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
			// use-conduct | data | oversight | assessments | security | procurement;
			// a plain string, no DB enum.
			category: {
				goType:   "string"
				sortable: true
				dal: {type: "Text", length: 64}
			}
			// draft | active | archived
			status: {
				goType:   "string"
				sortable: true
				dal: {type: "Text", length: 32}
			}
			// text (drafted in the editor) | pdf (an uploaded signed document)
			kind: {
				goType: "string"
				dal: {type: "Text", length: 16}
			}
			// Accountable person; must be a member of the project.
			owner_id: {
				schema.AttributeUserRef
				ident:      "ownerID"
				storeIdent: "rel_owner"
				json:       "ownerID,string"
				sortable:   true
			}
			version: {
				goType: "string"
				dal: {type: "Text", length: 16}
			}
			body: {
				goType: "string"
				dal: {type: "Text", length: 0}
			}
			meta: {
				type: _project_policyDefs.ProjectPolicyMeta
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
			project_policy_id: {goType: "[]uint64", ident: "projectPolicyID", storeIdent: "id"}
			tenant_id:         schema.TenantFilterField
			project_id:        schema.ProjectFilterField
			project_ids:       {goType: "[]uint64", ident: "projectIDs", storeIdent: "rel_project"}
			category:          {goType: "string"}
			status:            {goType: "string"}
			kind:              {goType: "string"}
			owner_id:          {goType: "uint64", ident: "ownerID", storeIdent: "rel_owner"}
			deleted:           {goType: "filter.State", storeIdent: "deleted_at"}
		}
		query: ["title"]
		byValue: ["project_policy_id", "project_id", "project_ids", "category", "status", "kind", "owner_id"]
		byNilState: ["deleted"]
	}

	rbac: {
		operations: {
			read: description:   "Read policy"
			update: description: "Update policy"
			delete: description: "Delete policy"
		}
	}

	envoy: {omit: true}

	service: {
		extraServices:       false
		genAccessController: true

		// Editors of its section write it in a project draft.
		projectSections: ["context.policies"]

		// project-state lock: block writes unless the owning project is a draft
		guard: true

		filterProp: "search"

		undelete: false

		updateFields: ["Title", "Category", "Status", "Kind", "OwnerID", "Version", "Body", "UpdatedBy"]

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
						searches for policy by ID

						It also returns deleted policies.
						"""
				},
			]
		}
	}
}
