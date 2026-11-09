package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

// One tool call an MCP session made: the tool, its arguments as stored, how it
// ended and which project it named. Written once, when the call returns.
mcp_tool_call: {
	features: {
		labels:  false
		checkFn: false
	}

	types: {
		gen: true
	}

	model: {
		ident: "mcp_tool_calls"
		attributes: {
			id:        schema.IdField & {json: "callID,string"}
			session_id: {
				ident:      "sessionID"
				goType:     "uint64"
				storeIdent: "rel_session"
				dal: {type: "Ref", refModelResType: "corteza::system:mcp-session"}
				json: {field: "sessionID", string: true}
			}
			tool: {
				goType: "string"
				dal: {type: "Text", length: 128}
			}
			// The tool's declared risk: read, write or destructive.
			risk: {
				goType: "string"
				dal: {type: "Text", length: 16}
			}
			// How the call ended: read, write, denied or failed.
			outcome: {
				goType: "string"
				dal: {type: "Text", length: 16}
			}
			// The tool error code of a denied or failed call.
			error_code: {
				goType: "string"
				dal: {type: "Text", length: 32}
			}
			// The arguments as JSON, secrets masked and the whole capped.
			args: {
				goType: "string"
				dal: {type: "Text", length: 8192}
			}
			// A line saying what the call returned or why it did not.
			result: {
				goType: "string"
				dal: {type: "Text", length: 512}
			}
			// The project version the call named; 0 when it named none.
			project_id: schema.ProjectRefField
			// The chain that version belongs to.
			root_project_id: {
				ident:      "rootProjectID"
				goType:     "uint64"
				storeIdent: "rel_root_project"
				dal: {type: "ID", default: 0}
				json: {field: "rootProjectID", string: true}
			}
			// The console sections the tool works in, comma-separated.
			sections: {
				goType: "string"
				dal: {type: "Text", length: 512}
			}
			created_at: schema.SortableTimestampNowField
			duration_ms: {
				ident: "durationMs"
				goType: "int"
				dal: {type: "Number", meta: {"rdbms:type": "integer"}}
			}
		}

		indexes: {
			"primary": {attribute: "id"}
			"session": {fields: [{attribute: "session_id"}]}
			"root_project_session": {fields: [{attribute: "root_project_id"}, {attribute: "session_id"}]}
		}
	}

	filter: {
		struct: {
			session_id: {goType: "[]uint64", ident: "sessionID", storeIdent: "rel_session"}
		}
		byValue: ["session_id"]
	}

	envoy: {omit: true}

	store: {
		api: {
			lookups: [
				{fields: ["id"], description: "searches for an MCP tool call by ID"},
			]

			functions: [
				{
					// the sessions a history query picks, newest first
					expIdent: "McpSessionIDs"
					args: [ {ident: "q", goType: "types.McpSessionQuery"}]
					return: [ "[]uint64"]
				},
				{
					// the people, clients and chain roots in a history query's scope
					expIdent: "McpSessionFacets"
					args: [ {ident: "q", goType: "types.McpSessionQuery"}]
					return: [ "*types.McpSessionFacets"]
				},
			]
		}
	}
}
