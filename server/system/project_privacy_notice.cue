package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

// A user's acceptance of a project's privacy notice, one row per user on the
// chain root, shared by every version of the project.
project_privacy_notice: {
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
			// when the user accepted; nil when no acceptance is recorded
			accepted_at: schema.SortableTimestampNilField
			// who recorded the acceptance
			recorded_by: {
				schema.AttributeUserRef
				ident:      "recordedBy"
				storeIdent: "rel_recorded_by"
				json:       "recordedBy,string"
			}
			created_at: schema.SortableTimestampNowField
			updated_at: schema.SortableTimestampNilField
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
					description: "searches for a privacy notice record by ID"
				}, {
					fields: ["project_id", "user_id"]
					constraintCheck: true
					description: "searches for the privacy notice record of a user on a project"
				},
			]
		}
	}
}
