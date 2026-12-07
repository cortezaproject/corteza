package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

_ai_conversationDefs: {
	AiConversationMessages: { name: "AiConversationMessages", elem: _ai_conversationDefs.AiConversationMessage }
	AiConversationMessage: { name: "AiConversationMessage", fields: [
		{ name: "Role", type: "string", json: "role" },
		{ name: "Content", type: "string", json: "content" },
		{ name: "Operator", type: "string", json: "operator,omitempty" },
		{ name: "ToolCalls", slice: true, type: _ai_conversationDefs.AiConversationToolCall, json: "toolCalls,omitempty" },
		{ name: "ToolResults", slice: true, type: _ai_conversationDefs.AiConversationToolResult, json: "toolResults,omitempty" },
		{ name: "Native", type: _ai_conversationDefs.AiConversationNative, ptr: true, json: "native,omitempty" },
		{ name: "Thinking", type: "string", json: "thinking,omitempty" },
		// When the message was written; messages saved before it existed have none.
		{ name: "CreatedAt", type: "time.Time", ptr: true, json: "createdAt,omitempty" },
		// A notice's kind ("timeout", "stopped", ...) and what its wording needs.
		{ name: "Code", type: "string", json: "code,omitempty" },
		{ name: "Detail", goType: "map[string]string", json: "detail,omitempty" },
		// The knowledge an assistant reply drew on, numbered as its [n] markers.
		{ name: "Sources", slice: true, type: _ai_conversationDefs.AiConversationSource, json: "sources,omitempty" },
		// The files a person sent with the message, with the text the model reads of each.
		{ name: "Files", slice: true, type: _ai_conversationDefs.AiConversationFile, json: "files,omitempty" },
	]}
	// A file sent with a message: the attachment it is kept as and its text,
	// extracted once when it was sent so every later turn replays it unchanged.
	AiConversationFile: { name: "AiConversationFile", fields: [
		{ name: "AttachmentID", type: "uint64", json: "attachmentID,string" },
		{ name: "Name", type: "string", json: "name" },
		{ name: "Mimetype", type: "string", json: "mimetype,omitempty" },
		{ name: "Size", type: "int64", json: "size,omitempty" },
		// The text, sections headed by where they sit ("p. 3"); cut where it
		// was longer than the model may read of one file.
		{ name: "Text", type: "string", json: "text" },
		{ name: "Cut", type: "bool", json: "cut,omitempty" },
	]}
	// A file passage, web page passage or record given to the model. Cited:
	// the reply marks it; a reply that cites nothing lists what was searched.
	AiConversationSource: { name: "AiConversationSource", fields: [
		{ name: "N", type: "int", json: "n" },
		{ name: "Kind", type: "string", json: "kind" },
		{ name: "Title", type: "string", json: "title" },
		{ name: "Ref", type: "string", json: "ref,omitempty" },
		{ name: "Heading", type: "string", json: "heading,omitempty" },
		{ name: "Text", type: "string", json: "text" },
		{ name: "URL", type: "string", json: "url,omitempty" },
		{ name: "KnowledgeBaseID", type: "uint64", json: "knowledgeBaseID,string" },
		{ name: "SourceID", type: "uint64", json: "sourceID,string,omitempty" },
		{ name: "AttachmentID", type: "uint64", json: "attachmentID,string,omitempty" },
		{ name: "NamespaceID", type: "uint64", json: "namespaceID,string,omitempty" },
		{ name: "ModuleID", type: "uint64", json: "moduleID,string,omitempty" },
		{ name: "RecordID", type: "uint64", json: "recordID,string,omitempty" },
		{ name: "Cited", type: "bool", json: "cited,omitempty" },
	]}
	AiConversationNative: { name: "AiConversationNative", fields: [
		{ name: "API", type: "string", json: "api" },
		{ name: "Model", type: "string", json: "model" },
		{ name: "Data", type: "string", json: "data" },
	]}
	AiConversationToolCall: { name: "AiConversationToolCall", fields: [
		{ name: "CallID", type: "string", json: "callID" },
		{ name: "Name", type: "string", json: "name" },
		{ name: "Data", type: "string", json: "data" },
	]}
	AiConversationToolResult: { name: "AiConversationToolResult", fields: [
		{ name: "CallID", type: "string", json: "callID" },
		{ name: "Data", type: "string", json: "data" },
		{ name: "Error", type: "string", json: "error,omitempty" },
		// The page the chat draws the result with, when the tool has one.
		{ name: "View", type: _ai_conversationDefs.AiConversationToolView, ptr: true, json: "view,omitempty" },
	]}
	// A tool result's page: the UI resource it is drawn with and what that
	// page needs beside the result.
	AiConversationToolView: { name: "AiConversationToolView", fields: [
		{ name: "Resource", type: "string", json: "resource" },
		{ name: "Data", goType: "any", json: "data,omitempty" },
		// What the result is drawn as, in words for the model; never stored.
		{ name: "Shown", type: "string", json: "-" },
	]}
}

ai_conversation: {
	features: {
		labels: false
	}

	types: {
		gen: true
		defs: _ai_conversationDefs
	}

	model: {
		ident: "ai_conversations"
		attributes: {
			id: schema.IdField
			tenant_id:  schema.TenantRefField
			project_id: schema.ProjectRefField
			agentID: {
				sortable: true,
				goType: "uint64"
				storeIdent: "rel_agent"
				dal: { type: "Ref", refModelResType: "corteza::system:agent" }
				json: {field: "agentID", string: true}
			}
			messages: {
				type: _ai_conversationDefs.AiConversationMessages
				dal: { type: "JSON", defaultEmptyObject: true }
				omitSetter: true
				omitGetter: true
			}
			systemPrompt: {
				goType: "string"
				storeIdent: "system_prompt"
				dal: { type: "Text" }
				json: "systemPrompt,omitempty"
			}
			// A few words naming the conversation, written after its first turn.
			title: {
				goType: "string"
				dal: { type: "Text", length: 200 }
				json: "title,omitempty"
			}
			tokenCount: {
				goType: "int"
				storeIdent: "token_count"
				dal: { type: "Number", meta: { "rdbms:type": "integer" } }
			}

			created_at: schema.SortableTimestampNowField
			updated_at: schema.SortableTimestampNilField
			deleted_at: schema.SortableTimestampNilField
			created_by: schema.AttributeUserRef & { json: {field: "createdBy", string: true} }
			updated_by: schema.AttributeUserRef
			deleted_by: schema.AttributeUserRef
		}

		indexes: {
			"primary": { attribute: "id" }
			"idx_agent": {
				attribute: "agentID"
			}

		}
	}

	filter: {
		struct: {
			ai_conversation_id: {goType: "[]uint64", ident: "aiConversationID", storeIdent: "id"}
			tenant_id: schema.TenantFilterField
			project_id: schema.ProjectFilterField
			agent_id: {goType: "uint64", ident: "agentID", storeIdent: "rel_agent"}
			created_by: {goType: "uint64", ident: "createdBy", storeIdent: "created_by"}
			query: {goType: "string"}
			deleted: {goType: "filter.State", storeIdent: "deleted_at"}
		}

		byValue: ["ai_conversation_id", "agent_id", "created_by"]
		byNilState: ["deleted"]
		query: ["title"]
	}

	service: {
		extraServices:       false
		genAccessController: true

		// Members of a project run its agents (build or read on the project).
		projectBuild:  true
		projectMember: true

		undelete: true

		customBodyOps: ["lookup", "search", "create", "update", "delete", "undelete"]

		customAccessOps: ["search"]
	}

	rbac: {
		operations: {
			read: description:   "Read AI conversation"
			update: description: "Update AI conversation"
			delete: description: "Delete AI conversation"
		}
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
						searches for AI conversation by ID

						It also returns deleted conversations.
						"""
				},
			]

			functions: [
				{
					// the people who started an agent's conversations
					expIdent: "AiConversationStarters"
					args: [ {ident: "agentID", goType: "uint64"}]
					return: [ "[]uint64"]
				},
				{
					// names a conversation that has no title, leaving the rest of it
					expIdent: "SetAiConversationTitle"
					args: [
						{ident: "id", goType: "uint64"},
						{ident: "title", goType: "string"},
					]
					return: []
				},
			]
		}
	}
}
