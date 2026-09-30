package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

project_member: {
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
			project_id: schema.ProjectRefField & {
				// hand-written tag has no omitempty (owning project ref)
				json: {field: "projectID", string: true}
			}
			user_id: {
				ident:      "userID"
				goType:     "uint64"
				storeIdent: "rel_user"
				dal: {type: "ID"}
				// hand-written tag has no omitempty
				json: {field: "userID", string: true}
			}
			role: {
				ident:      "role"
				type:       _projectDefs.ProjectMemberRole
				storeIdent: "role"
				dal: {length: 64}
				omitSetter: true
				omitGetter: true
			}
			invited_by: {
				ident:      "invitedBy"
				goType:     "uint64"
				storeIdent: "rel_invited_by"
				dal: {type: "ID", default: 0}
			}

			created_at: schema.SortableTimestampNowField
			updated_at: schema.SortableTimestampNilField
			deleted_at: schema.SortableTimestampNilField
		}

		indexes: {
			"primary": {attribute: "id"}
			// one membership record per user per role per project
			"unique_project_user_role": {
				fields: [{attribute: "project_id"}, {attribute: "user_id"}, {attribute: "role"}]
				predicate: "deleted_at IS NULL"
			}
		}
	}

	filter: {
		struct: {
			project_member_id: {goType: "[]uint64", ident: "projectMemberID", storeIdent: "id"}
			tenant_id:  schema.TenantFilterField
			project_id: schema.ProjectFilterField
			user_id: {goType: "uint64", ident: "userID", storeIdent: "rel_user"}
			role: {goType: "types.ProjectMemberRole", ident: "role", storeIdent: "role"}

			deleted: {goType: "filter.State", storeIdent: "deleted_at"}
		}

		byValue: ["project_member_id", "project_id", "user_id"]
		byNilState: ["deleted"]
	}

	envoy: {
		omit: true
	}

	store: {
		api: {
			lookups: [
				{
					fields: ["id"]
					description: "searches for project member by ID"
				}, {
					fields: ["project_id", "user_id", "role"]
					nullConstraint: ["deleted_at"]
					constraintCheck: true
					description: """
						searches for project member by project, user and role

						It returns only valid (not deleted) membership.
						"""
				},
			]
		}
	}
}
