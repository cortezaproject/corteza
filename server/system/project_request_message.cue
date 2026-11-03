package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

_project_request_messageDefs: {
	// Everything on a discussion message that is not a filterable column.
	ProjectRequestMessageMeta: {name: "ProjectRequestMessageMeta", fields: [
		// The users already told they were mentioned, as decimal IDs.
		{name: "Mentioned", slice: true, type: "string", json: "mentioned,omitempty"},
		// The bodies an edit replaced, oldest first.
		{name: "History", slice: true, type: _project_request_messageDefs.ProjectRequestMessageVersion, json: "history,omitempty"},
	]}

	// A body a message had before an edit replaced it.
	ProjectRequestMessageVersion: {name: "ProjectRequestMessageVersion", fields: [
		{name: "Body", type: "string", json: "body"},
		// When this body was replaced.
		{name: "ReplacedAt", type: "time.Time", json: "replacedAt"},
	]}
}

// A message in a Manage request's team discussion: rich text, staff only,
// editable by its author, never deleted.
project_request_message: {
	features: {
		labels:  false
		checkFn: false
	}

	types: {
		gen:  true
		defs: _project_request_messageDefs
	}

	model: {
		attributes: {
			id:        schema.IdField & {json: "messageID,string"}
			tenant_id: schema.TenantRefField
			// The request's chain root.
			project_id: schema.ProjectRefField & {
				json: {field: "projectID", string: true}
			}
			request_id: {
				ident:      "requestID"
				expIdent:   "RequestID"
				goType:     "uint64"
				storeIdent: "rel_request"
				dal: {type: "ID"}
				json: {field: "requestID", string: true}
			}
			// Rich text (HTML) with mention spans.
			body: {
				goType: "string"
				dal: {type: "Text"}
			}
			meta: {
				type: _project_request_messageDefs.ProjectRequestMessageMeta
				dal: {type: "JSON", defaultEmptyObject: true}
				omitSetter: true
				omitGetter: true
			}
			created_at: schema.SortableTimestampNowField
			updated_at: schema.SortableTimestampNilField
			created_by: schema.AttributeUserRef & {json: "createdBy,string"}
		}

		indexes: {
			"primary": {attribute: "id"}
			"request": {attribute: "request_id"}
		}
	}

	filter: {
		struct: {
			project_request_message_id: {goType: "[]uint64", ident: "projectRequestMessageID", storeIdent: "id"}
			tenant_id: schema.TenantFilterField
			request_id: {goType: "uint64", ident: "requestID", storeIdent: "rel_request"}
		}

		byValue: ["project_request_message_id", "tenant_id", "request_id"]
	}

	envoy: {
		omit: true
	}

	store: {
		api: {
			lookups: [
				{
					fields: ["id"]
					description: """
						searches for a discussion message by ID
						"""
				},
			]
		}
	}
}
