package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

// A person added to a project's end-users, on the chain root and shared by
// every version. It holds no access: roles reach end-users through the
// project's user groups.
project_end_user: {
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
				json: {field: "projectID", string: true}
			}
			user_id: {
				ident:      "userID"
				goType:     "uint64"
				storeIdent: "rel_user"
				dal: {type: "ID"}
				json: {field: "userID", string: true}
			}
			// who added the person
			added_by: {
				schema.AttributeUserRef
				ident:      "addedBy"
				storeIdent: "rel_added_by"
				json:       "addedBy,string"
			}
			created_at: schema.SortableTimestampNowField
		}

		indexes: {
			"primary": {attribute: "id"}
			"unique_project_user": {
				fields: [{attribute: "project_id"}, {attribute: "user_id"}]
			}
		}
	}

	filter: {
		struct: {
			project_id: schema.ProjectFilterField
			user_id: {goType: "uint64", ident: "userID", storeIdent: "rel_user"}
		}

		byValue: ["project_id", "user_id"]
	}

	envoy: {
		omit: true
	}

	store: {
		api: {
			lookups: [
				{
					fields: ["id"]
					description: "searches for a project end-user by ID"
				}, {
					fields: ["project_id", "user_id"]
					constraintCheck: true
					description: "searches for a person among a project's end-users"
				},
			]
		}
	}
}
