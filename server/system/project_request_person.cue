package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

// A person on a Manage request besides its assignee: a collaborator, who works
// it with the assignee, or a watcher, who follows it. One row per person and
// request. A row grants nothing: who may read or change the request is the
// request's own permissions.
project_request_person: {
	features: {
		labels:    false
		paging:    false
		sorting:   false
		checkFn:   false
		noIdField: true
	}

	types: {
		gen: true
	}

	model: {
		attributes: {
			request_id: {
				ident:      "requestID"
				expIdent:   "RequestID"
				goType:     "uint64"
				storeIdent: "rel_request"
				dal: {type: "ID"}
				json: {field: "requestID", string: true}
			}
			user_id: {
				ident:      "userID"
				expIdent:   "UserID"
				goType:     "uint64"
				storeIdent: "rel_user"
				dal: {type: "ID"}
				json: {field: "userID", string: true}
			}
			tenant_id: schema.TenantRefField
			// The request's chain root.
			project_id: schema.ProjectRefField & {
				json: {field: "projectID", string: true}
			}
			// collaborator or watcher
			kind: {
				goType: "string"
				dal: {type: "Text", length: 16}
			}
			created_at: schema.SortableTimestampNowField
			created_by: schema.AttributeUserRef & {json: "createdBy,string"}
		}

		indexes: {
			"primary": {attributes: ["request_id", "user_id"]}
			"user": {attribute: "user_id"}
		}
	}

	filter: {
		struct: {
			request_id: {goType: "[]uint64", ident: "requestID", storeIdent: "rel_request"}
			user_id: {goType: "uint64", ident: "userID", storeIdent: "rel_user"}
			tenant_id: schema.TenantFilterField
			kind: {goType: "string"}
		}

		byValue: ["request_id", "user_id", "tenant_id", "kind"]
	}

	envoy: {
		omit: true
	}

	store: {
		api: {
			lookups: []
		}
	}
}
