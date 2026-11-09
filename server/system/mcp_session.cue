package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

// One session an MCP client held with @Human's MCP server: who authorised it,
// which client it was and what it was granted. Written on the session's first
// tool call and touched by every later one; its calls are mcp_tool_call rows.
mcp_session: {
	features: {
		labels:  false
		checkFn: false
	}

	types: {
		gen: true
	}

	model: {
		ident: "mcp_sessions"
		attributes: {
			id:        schema.IdField & {json: "sessionID,string"}
			// The transport's own session ID (the Mcp-Session-Id header).
			transport_session: {
				ident: "transportSession"
				goType: "string"
				dal: {type: "Text", length: 128}
			}
			user_id: {
				ident:      "userID"
				goType:     "uint64"
				storeIdent: "rel_user"
				dal: {type: "Ref", refModelResType: "corteza::system:user"}
				json: {field: "userID", string: true}
			}
			// The auth client the session's token was issued to; 0 for a
			// personal token.
			auth_client_id: {
				ident:      "authClientID"
				goType:     "uint64"
				storeIdent: "rel_auth_client"
				dal: {type: "Ref", refModelResType: "corteza::system:auth-client"}
				json: {field: "authClientID", string: true}
			}
			// What the client called itself in its initialize request.
			client_name: {
				goType: "string"
				dal: {type: "Text", length: 256}
			}
			client_version: {
				goType: "string"
				dal: {type: "Text", length: 128}
			}
			// The scopes on the session's token, space-separated.
			scopes: {
				goType: "string"
				dal: {type: "Text", length: 1024}
			}
			transport: {
				goType: "string"
				dal: {type: "Text", length: 64}
			}
			server_name: {
				goType: "string"
				dal: {type: "Text", length: 128}
			}
			server_version: {
				goType: "string"
				dal: {type: "Text", length: 128}
			}
			// The action-log trace every action of the session is recorded in.
			trace_id: {
				ident: "traceID"
				goType: "string"
				dal: {type: "Text", length: 64}
			}
			created_at: schema.SortableTimestampNowField
			last_call_at: schema.SortableTimestampNowField & {json: "lastCallAt"}
		}

		indexes: {
			"primary": {attribute: "id"}
			"transport_user": {fields: [{attribute: "transport_session"}, {attribute: "user_id"}]}
		}
	}

	filter: {
		struct: {
			session_id: {goType: "[]uint64", ident: "sessionID", storeIdent: "id"}
			transport_session: {goType: "string", ident: "transportSession"}
			user_id: {goType: "uint64", ident: "userID", storeIdent: "rel_user"}
			trace_id: {goType: "[]string", ident: "traceID", storeIdent: "trace_id"}
		}
		byValue: ["session_id", "transport_session", "user_id", "trace_id"]
	}

	envoy: {omit: true}

	store: {
		api: {
			lookups: [
				{fields: ["id"], description: "searches for an MCP session by ID"},
			]
		}
	}
}
