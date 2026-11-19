package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

// One model call @Human made: who it was for, which provider and model answered,
// and the tokens the provider counted. Written by the agent runtime and never
// changed; read back only as sums.
llm_usage: {
	features: {
		labels:  false
		checkFn: false
	}

	types: {
		gen: true
	}

	model: {
		ident: "llm_usages"
		attributes: {
			id:         schema.IdField & {json: "llmUsageID,string"}
			tenant_id:  schema.TenantRefField
			project_id: schema.ProjectRefField
			agent_id: {
				ident:      "agentID"
				goType:     "uint64"
				storeIdent: "rel_agent"
				dal: {type: "Ref", refModelResType: "corteza::system:agent"}
				json: {field: "agentID", string: true}
			}
			conversation_id: {
				ident:      "conversationID"
				goType:     "uint64"
				storeIdent: "rel_conversation"
				dal: {type: "Ref", refModelResType: "corteza::system:ai-conversation"}
				json: {field: "conversationID", string: true}
			}
			// The Messaging conversation the call answered in; 0 elsewhere.
			chat_room_id: {
				ident:      "chatRoomID"
				goType:     "uint64"
				storeIdent: "rel_chat_room"
				dal: {type: "Ref", refModelResType: "corteza::system:chat-room", default: 0}
				json: {field: "chatRoomID", string: true, omitEmpty: true}
			}
			llm_provider_id: {
				ident:      "llmProviderID"
				goType:     "uint64"
				storeIdent: "rel_llm_provider"
				dal: {type: "Ref", refModelResType: "corteza::system:llm-provider"}
				json: {field: "llmProviderID", string: true}
			}
			// The model the provider reports having answered with.
			model: {
				goType: "string"
				dal: {type: "Text", length: 256}
			}
			// What the call was for: "turn", "compaction", "guard" or "title".
			kind: {
				goType: "string"
				dal: {type: "Text", length: 32}
			}
			// Input tokens read neither from nor into the prompt cache.
			input_tokens: {
				goType: "int"
				dal: {type: "Number", meta: {"rdbms:type": "integer"}}
			}
			cache_read_tokens: {
				goType: "int"
				dal: {type: "Number", meta: {"rdbms:type": "integer"}}
			}
			cache_write_tokens: {
				goType: "int"
				dal: {type: "Number", meta: {"rdbms:type": "integer"}}
			}
			output_tokens: {
				goType: "int"
				dal: {type: "Number", meta: {"rdbms:type": "integer"}}
			}
			created_at: schema.SortableTimestampNowField
			// The person the agent was running for.
			created_by: schema.AttributeUserRef & {json: {field: "createdBy", string: true}}
		}

		indexes: {
			"primary": {attribute: "id"}
			"agent_time": {fields: [{attribute: "agent_id"}, {attribute: "created_at"}]}
			"provider_time": {fields: [{attribute: "llm_provider_id"}, {attribute: "created_at"}]}
		}
	}

	filter: {
		struct: {
			agent_id: {goType: "uint64", ident: "agentID", storeIdent: "rel_agent"}
			llm_provider_id: {goType: "uint64", ident: "llmProviderID", storeIdent: "rel_llm_provider"}
			conversation_id: {goType: "uint64", ident: "conversationID", storeIdent: "rel_conversation"}
		}
		byValue: ["agent_id", "llm_provider_id", "conversation_id"]
	}

	envoy: {omit: true}

	store: {
		api: {
			lookups: [
				{fields: ["id"], description: "searches for a model call by ID"},
			]

			functions: [
				{
					// token sums over a range, grouped by the columns the filter names
					expIdent: "SumLlmUsage"
					args: [ {ident: "f", goType: "types.LlmUsageSumFilter"}]
					return: [ "[]types.LlmUsageSum"]
				},
			]
		}
	}
}
