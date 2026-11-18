package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

_chat_roomDefs: {
	// Everything on a room that is not a filterable column.
	ChatRoomMeta: {name: "ChatRoomMeta", fields: [
		// What the room is for, shown under its name.
		{name: "Topic", type: "string", json: "topic,omitempty"},
		// The room's tile: one of the console's preset icons and palette hues,
		// both optional. A private conversation has none; it shows its people.
		{name: "Icon", type: "string", json: "icon,omitempty"},
		{name: "Color", type: "string", json: "color,omitempty"},
		// The room's own answer to @Human; unset, the instance's.
		{name: "Assistant", ptr: true, type: _chat_roomDefs.ChatRoomAssistant, json: "assistant,omitempty"},
	]}
	// What a room sets apart from the instance for @Human: the agent that
	// answers (empty for the instance's), and how many earlier messages it is
	// given when the room counts its own.
	ChatRoomAssistant: {name: "ChatRoomAssistant", fields: [
		{name: "AgentID", type: "string", json: "agentID,omitempty"},
		{name: "OwnContext", type: "bool", json: "ownContext,omitempty"},
		{name: "ContextMessages", type: "int", json: "contextMessages,omitempty"},
	]}
}

// A place people message each other: a named room, or a private conversation
// between a fixed set of people. Only its members read it.
chat_room: {
	features: {
		labels:  false
		checkFn: false
	}

	types: {
		gen:  true
		defs: _chat_roomDefs
	}

	model: {
		ident: "chat_rooms"
		attributes: {
			id:        schema.IdField & {json: "roomID,string"}
			tenant_id: schema.TenantRefField
			// room or direct
			kind: {
				goType: "string"
				dal: {type: "Text", length: 16}
			}
			// Empty on a private conversation, which is named after its people.
			name: {
				sortable: true
				goType:   "string"
				dal: {type: "Text", length: 200}
			}
			// A private conversation's member IDs, ascending, joined by ":".
			direct_key: {
				ident:      "directKey"
				expIdent:   "DirectKey"
				goType:     "string"
				storeIdent: "direct_key"
				dal: {type: "Text", length: 200}
				json: "directKey,omitempty"
			}
			// The seq of the room's newest message; a member's unread count is
			// this less the seq they last read.
			last_seq: {
				ident:      "lastSeq"
				expIdent:   "LastSeq"
				goType:     "int"
				storeIdent: "last_seq"
				dal: {type: "Number", default: 0, meta: {"rdbms:type": "integer"}}
				json: "lastSeq"
			}
			last_message_id: {
				ident:      "lastMessageID"
				expIdent:   "LastMessageID"
				goType:     "uint64"
				storeIdent: "rel_last_message"
				dal: {type: "ID", default: 0}
				json: {field: "lastMessageID", string: true}
			}
			last_message_at: schema.SortableTimestampNilField & {
				ident:      "lastMessageAt"
				expIdent:   "LastMessageAt"
				storeIdent: "last_message_at"
				json:       "lastMessageAt,omitempty"
			}
			meta: {
				type: _chat_roomDefs.ChatRoomMeta
				dal: {type: "JSON", defaultEmptyObject: true}
				omitSetter: true
				omitGetter: true
			}
			created_at: schema.SortableTimestampNowField
			updated_at: schema.SortableTimestampNilField
			deleted_at: schema.SortableTimestampNilField
			created_by: schema.AttributeUserRef & {json: "createdBy,string"}
		}

		indexes: {
			"primary": {attribute: "id"}
			"direct_key": {attribute: "direct_key"}
		}
	}

	filter: {
		struct: {
			chat_room_id: {goType: "[]uint64", ident: "chatRoomID", storeIdent: "id"}
			tenant_id: schema.TenantFilterField
			kind: {goType: "string"}
			direct_key: {goType: "string", ident: "directKey", storeIdent: "direct_key"}
			deleted: {goType: "filter.State", storeIdent: "deleted_at"}
		}

		byValue: ["chat_room_id", "tenant_id", "kind", "direct_key"]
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
					description: """
						searches for a chat room by ID
						"""
				},
			]
			functions: [
				{
					// Gives the room's next message seq and records that
					// message as the room's newest, in one statement.
					expIdent: "AdvanceChatRoom"
					args: [
						{ident: "roomID", goType: "uint64"},
						{ident: "messageID", goType: "uint64"},
					]
					return: ["int"]
				},
			]
		}
	}
}
