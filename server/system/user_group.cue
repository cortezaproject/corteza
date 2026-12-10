package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

_user_groupDefs: {
	UserGroupConfig: {name: "UserGroupConfig", fields: [
				{name: "Paths", goType: "[]UserGroupPath", json: "path"},
	]}
	UserGroupMeta: {name: "UserGroupMeta", fields: [
				{name: "Description", type: "string", json: "description"},
				{name: "Short", type:       "string", json: "short"},
	]}
	UserGroupPath: {name: "UserGroupPath", fields: [
				{name: "SelfID", type: "uint64", json: "selfID,string"},
				{name: "Name", type:   "string", json: "name"},
	]}
}

user_group: {
	features: {
		labelResourceType: "userGroup"
	}

	types: {
		gen: true
		// UserGroupMeta/UserGroupConfig keep hand-written pointer-returning
		// ParseUserGroupMeta/ParseUserGroupConfig (REST request controllers depend
		// on the *T return), incompatible with the value-returning generated
		// versions, so they are excluded from JSON helper generation.
		jsonTypesPtr: ["UserGroupMeta", "UserGroupConfig"]

		defs: _user_groupDefs
	}

	model: {
		attributes: {
			id:         schema.IdField
			tenant_id:  schema.TenantRefField
			project_id: schema.ProjectRefField
			handle:     schema.HandleField
			meta: {
				type: _user_groupDefs.UserGroupMeta
				ptr:  true
				dal: {type: "JSON", defaultEmptyObject: true}
				omitSetter: true
				omitGetter: true
			}
			// Virtual sortable mapped onto meta->>'short'.
			name: {
				sortableJSON: {json: "meta.short", accessor: "Meta.Short"}
				store:      false
				goType:     "string"
				omitSetter: true
				omitGetter: true
				envoy: {yaml: {omitEncoder: true}}
			}

			config: {
				type: _user_groupDefs.UserGroupConfig
				ptr:  true
				dal: {type: "JSON", defaultEmptyObject: true}
				omitSetter: true
				omitGetter: true
			}

			// Live users of the group; a sort key computed in SQL, filled on
			// the struct only while a list sorts by it.
			member_count: {
				sortableExpr: {expr: "userGroupMemberCount"}
				goType:       "int"
				store:        false
				omitGetter:   true
				omitSetter:   true
				json:         "-"
				envoy: {yaml: {omitEncoder: true}}
			}

			// Struct-only computed flag; not persisted, not a getter/setter target.
			is_root: {
				goType:     "bool"
				store:      false
				omitGetter: true
				omitSetter: true
				json:       "isRoot"
			}

			// Struct-only computed flag: the group a new user is placed in.
			is_default: {
				goType:     "bool"
				store:      false
				omitGetter: true
				omitSetter: true
				json:       "isDefault"
			}

			archived_at: schema.SortableTimestampNilField
			created_at:  schema.SortableTimestampNowField
			updated_at:  schema.SortableTimestampNilField
			deleted_at:  schema.SortableTimestampNilField
		}

		indexes: {
			"primary": {attribute: "id"}
		}
	}

	filter: {
		struct: {
			user_group_id: {goType: "[]uint64", ident: "userGroupID", storeIdent: "id"}
			tenant_id:  schema.TenantFilterField
			project_id: schema.ProjectFilterField
			member_id: {goType: "uint64"}
			handle: {goType: "string"}

			deleted: {goType: "filter.State", storeIdent: "deleted_at"}
			archived: {goType: "filter.State", storeIdent: "archived_at"}
		}

		query: ["handle", "name"]
		byValue: ["user_group_id", "handle", "project_id"]
		byNilState: ["deleted", "archived"]
	}

	envoy: {
		omit: true
	}

	rbac: {
		operations: {
			read: description:             "Read user group"
			update: description:           "Update user group"
			delete: description:           "Delete user group"
			"members.manage": description: "Manage members"
		}
	}

	service: {
		customFunctions: [
			{
				name: "Activate"
				cap:  "write"
				results: [{name: "err", goType: "error"}]
			},
			{
				name:   "MemberList"
				cap:    "read"
				action: "Members"
				args: [{name: "userGroupID", goType: "uint64"}]
				results: [{name: "mm", goType: "types.UserSet"}, {name: "err", goType: "error"}]
			},
			{
				name:   "MemberAdd"
				cap:    "write"
				action: "MemberAdd"
				args: [{name: "userGroupID", goType: "uint64"}, {name: "memberID", goType: "uint64"}]
				results: [{name: "err", goType: "error"}]
			},
			{
				name:   "MemberRemove"
				cap:    "write"
				action: "MemberRemove"
				args: [{name: "userGroupID", goType: "uint64"}, {name: "memberID", goType: "uint64"}]
				results: [{name: "err", goType: "error"}]
			},
		]

		lookup: false

		search: false

		update: false

		delete: false

		undelete: false

		// A project's groups belong to its whole chain: Build › User groups
		// editors make them on any version.
		projectChainSections: ["build.userGroups"]

		hooks: {
			validate:     true
			beforeCreate: true
			afterCreate:  true
		}
	}

	store: {
		api: {
			lookups: [
				{
					fields: ["id"]
					description: """
						searches for user group by ID

						It returns user group even if deleted or suspended
						"""
				}, {
					fields: ["handle"]
					nullConstraint: ["deleted_at"]
					constraintCheck: true
					description: """
						searches for user group by handle

						It returns only valid user group (not deleted, not suspended)
						"""
				},
			]

			functions: [
				{
					// live users of each group, deleted users left out
					expIdent: "CountUserGroupMembers"
					args: [
						{ident: "userGroupIDs", goType: "[]uint64"},
					]
					return: [ "map[uint64]uint"]
				},
			]
		}
	}
}
