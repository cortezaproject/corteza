package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

// A user's acceptance of one version of a project's privacy notice, on the
// chain root and shared by every version of the project.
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
			// the project_privacy_notice_version accepted
			version_id: {
				ident:      "versionID"
				goType:     "uint64"
				storeIdent: "rel_version"
				dal: {type: "ID", default: 0}
				json: {field: "versionID", string: true}
			}
			// when the user accepted; nil when no acceptance is recorded
			accepted_at: schema.SortableTimestampNilField
			// who recorded the acceptance: the user themselves, or an admin on
			// their behalf
			recorded_by: {
				schema.AttributeUserRef
				ident:      "recordedBy"
				storeIdent: "rel_recorded_by"
				json:       "recordedBy,string"
			}
			// self | recorded
			method: {
				goType: "string"
				dal: {type: "Text", length: 16}
			}
			// what an admin noted when recording on the user's behalf
			note: {
				goType: "string"
				dal: {type: "Text", length: 0}
			}
			created_at: schema.SortableTimestampNowField
			updated_at: schema.SortableTimestampNilField
		}

		indexes: {
			"primary": {attribute: "id"}
			"unique_project_user_version": {
				fields: [{attribute: "project_id"}, {attribute: "user_id"}, {attribute: "version_id"}]
			}
		}
	}

	filter: {
		struct: {
			project_id: schema.ProjectFilterField
			user_id: {goType: "uint64", ident: "userID", storeIdent: "rel_user"}
			version_id: {goType: "uint64", ident: "versionID", storeIdent: "rel_version"}
		}

		byValue: ["project_id", "user_id", "version_id"]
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
					fields: ["project_id", "user_id", "version_id"]
					constraintCheck: true
					description: "searches for a user's acceptance of a privacy notice version"
				},
			]
		}
	}
}
