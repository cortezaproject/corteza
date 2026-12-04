package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

_chat_messageDefs: {
	// Everything on a chat message that is not a filterable column.
	ChatMessageMeta: {name: "ChatMessageMeta", fields: [
		// The users already told they were mentioned, as decimal IDs.
		{name: "Mentioned", slice: true, type: "string", json: "mentioned,omitempty"},
		// The files sent with the message, in the order they were attached.
		{name: "Attachments", slice: true, type: _chat_messageDefs.ChatAttachment, json: "attachments,omitempty"},
		// Set on an assistant's answer, which no person wrote.
		{name: "Assistant", ptr: true, type: _chat_messageDefs.ChatAssistantReply, json: "assistant,omitempty"},
		// The message this one replies to, as a decimal ID.
		{name: "ReplyTo", type: "string", json: "replyTo,omitempty"},
	]}
	// An assistant's answer to a message that tagged @Human: who answers, who
	// asked, how far the run is and what it did on the way.
	ChatAssistantReply: {name: "ChatAssistantReply", fields: [
		{name: "AgentID", type: "string", json: "agentID"},
		{name: "Name", type: "string", json: "name"},
		// The agent's face as it is now, filled when the message is read: the
		// release's marker on a shipped agent, else its own icon and colour.
		{name: "System", type: "string", json: "system,omitempty"},
		{name: "Icon", type: "string", json: "icon,omitempty"},
		{name: "Color", type: "string", json: "color,omitempty"},
		{name: "AskedBy", type: "string", json: "askedBy"},
		// The message that tagged @Human.
		{name: "AskedIn", type: "string", json: "askedIn"},
		// working, done or failed
		{name: "Status", type: "string", json: "status"},
		// Why a failed run has no answer: failed, denied, unavailable, interrupted.
		{name: "Reason", type: "string", json: "reason,omitempty"},
		// The tools called, in order; none for an agent that hides its tool usage.
		{name: "Steps", slice: true, type: _chat_messageDefs.ChatAssistantStep, json: "steps,omitempty"},
		// The results drawn above the answer, in the order their calls ended.
		{name: "Views", slice: true, type: _chat_messageDefs.ChatAssistantView, json: "views,omitempty"},
		{name: "DurationMs", type: "int", json: "durationMs,omitempty"},
	]}
	// A tool result drawn in an answer: the UI resource it is drawn with,
	// what that page needs beside the result, and the result as the model
	// read it.
	ChatAssistantView: {name: "ChatAssistantView", fields: [
		{name: "Resource", type: "string", json: "resource"},
		{name: "Data", goType: "any", json: "data,omitempty"},
		{name: "Result", type: "string", json: "result"},
	]}
	// One tool call of an assistant's run: running, done or failed.
	ChatAssistantStep: {name: "ChatAssistantStep", fields: [
		{name: "Tool", type: "string", json: "tool"},
		{name: "Title", type: "string", json: "title,omitempty"},
		{name: "Status", type: "string", json: "status"},
	]}
	// A file sent with a message, as it was when sent; served only to the
	// room's people.
	ChatAttachment: {name: "ChatAttachment", fields: [
		{name: "AttachmentID", type: "string", json: "attachmentID"},
		{name: "Name", type: "string", json: "name"},
		{name: "Size", type: "int64", json: "size"},
		{name: "Mimetype", type: "string", json: "mimetype"},
		// A picture shown in the message: its size, and that it has a preview.
		{name: "Width", type: "int", json: "width,omitempty"},
		{name: "Height", type: "int", json: "height,omitempty"},
		{name: "Preview", type: "bool", json: "preview,omitempty"},
		// Deleted by an administrator: the message keeps the file's name, and
		// the file itself is served to nobody.
		{name: "Removed", type: "bool", json: "removed,omitempty"},
	]}
}

// A message in a chat room: rich text, read by the room's members only.
chat_message: {
	features: {
		labels:  false
		checkFn: false
	}

	types: {
		gen:  true
		defs: _chat_messageDefs
	}

	model: {
		ident: "chat_messages"
		attributes: {
			id:        schema.IdField & {json: "messageID,string"}
			tenant_id: schema.TenantRefField
			room_id: {
				ident:      "roomID"
				expIdent:   "RoomID"
				goType:     "uint64"
				storeIdent: "rel_room"
				dal: {type: "ID"}
				json: {field: "roomID", string: true}
			}
			// The message's place in its room, counted from 1.
			seq: {
				sortable: true
				goType:   "int"
				dal: {type: "Number", default: 0, meta: {"rdbms:type": "integer"}}
			}
			// Rich text (HTML) with mention spans.
			body: {
				goType: "string"
				dal: {type: "Text"}
			}
			meta: {
				type: _chat_messageDefs.ChatMessageMeta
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
			"room": {attributes: ["room_id", "seq"]}
		}
	}

	filter: {
		struct: {
			chat_message_id: {goType: "[]uint64", ident: "chatMessageID", storeIdent: "id"}
			room_id: {goType: "uint64", ident: "roomID", storeIdent: "rel_room"}
			deleted: {goType: "filter.State", storeIdent: "deleted_at"}
		}

		byValue: ["chat_message_id", "room_id"]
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
						searches for a chat message by ID
						"""
				},
			]
			functions: [
				{
					// How many messages were posted since a time, per day, room
					// and author; deleted ones count, what they said is not read.
					expIdent: "ChatActivity"
					args: [ {ident: "f", goType: "types.ChatActivityFilter"}]
					return: [ "[]types.ChatActivityRow"]
				},
			]
		}
	}
}
