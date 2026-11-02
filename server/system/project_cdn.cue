package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

// A content delivery network a project version's own code may load files from
// (Setup › Content Delivery Networks): what it is and why the project needs
// it, the hosts it is reached on, the files it serves, whether what it serves
// is an AI system, and who approved it or why it was declined. Only an
// approved one's hosts may be named by the version's custom apps, Custom and
// Content blocks and templates. Per version, like the rest of Setup.
_project_cdnDefs: {
	ProjectCdnMeta: {name: "ProjectCdnMeta", fields: [
		{name: "Hosts", type: "string", slice: true, json: "hosts"},
		{name: "Operator", type: "string", json: "operator"},
		{name: "Description", type: "string", json: "description"},
		{name: "Purpose", type: "string", json: "purpose"},
		{name: "Nature", type: "string", json: "nature"},
		{name: "AI", type: "bool", json: "ai"},
		{name: "AIWhy", type: "string", json: "aiWhy"},
		{name: "Assets", slice: true, type: _project_cdnDefs.ProjectCdnAsset, json: "assets"},
		{name: "DataLeaves", type: "string", json: "dataLeaves"},
		{name: "Region", type: "string", json: "region"},
		{name: "ApproverID", type: "string", json: "approverID"},
		{name: "DecidedAt", type: "string", json: "decidedAt"},
		{name: "DeclineReason", type: "string", json: "declineReason"},
	]}
	ProjectCdnAsset: {name: "ProjectCdnAsset", fields: [
		{name: "Name", type: "string", json: "name"},
		{name: "Version", type: "string", json: "version"},
		{name: "Kind", type: "string", json: "kind"},
		{name: "Pin", type: "string", json: "pin"},
	]}
}

project_cdn: {
	features: {
		labels: false
	}

	types: {
		gen:  true
		defs: _project_cdnDefs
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
			status: {
				goType:   "string"
				sortable: true
				dal: {type: "Text", length: 16}
			}
			ai_system_id: {
				ident:      "aiSystemID"
				expIdent:   "AiSystemID"
				goType:     "uint64"
				storeIdent: "rel_ai_system"
				dal: {type: "ID", default: 0}
				json: {field: "aiSystemID", string: true}
			}
			meta: {
				type: _project_cdnDefs.ProjectCdnMeta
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
			project_cdn_id: {goType: "[]uint64", ident: "projectCdnID", storeIdent: "id"}
			tenant_id:                schema.TenantFilterField
			project_id:               schema.ProjectFilterField
			status: {goType: "string"}
			deleted: {goType: "filter.State", storeIdent: "deleted_at"}
		}
		query: ["name"]
		byValue: ["project_cdn_id", "project_id", "status"]
		byNilState: ["deleted"]
	}

	rbac: {
		operations: {
			read: description:   "Read content delivery network"
			update: description: "Update content delivery network"
			delete: description: "Delete content delivery network"
		}
	}

	envoy: {omit: true}

	service: {
		extraServices:       false
		genAccessController: true

		// Editors of Setup › Content Delivery Networks write it in a project draft.
		projectSections: ["setup.cdn"]

		// project-state lock: block writes unless the owning project is a draft
		guard: true

		filterProp: "search"

		undelete: false

		updateFields: ["Name", "Status", "AiSystemID", "UpdatedBy"]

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
						searches for content delivery network by ID

						It also returns deleted content delivery networks.
						"""
				},
			]
		}
	}
}
