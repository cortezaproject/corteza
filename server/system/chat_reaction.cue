package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

// One person's emoji on a chat message. A person puts each emoji on a
// message once.
chat_reaction: {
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
		ident: "chat_reactions"
		attributes: {
			message_id: {
				ident:      "messageID"
				expIdent:   "MessageID"
				goType:     "uint64"
				storeIdent: "rel_message"
				dal: {type: "ID"}
				json: {field: "messageID", string: true}
			}
			room_id: {
				ident:      "roomID"
				expIdent:   "RoomID"
				goType:     "uint64"
				storeIdent: "rel_room"
				dal: {type: "ID"}
				json: {field: "roomID", string: true}
			}
			user_id: {
				ident:      "userID"
				expIdent:   "UserID"
				goType:     "uint64"
				storeIdent: "rel_user"
				dal: {type: "ID"}
				json: {field: "userID", string: true}
			}
			emoji: {
				goType: "string"
				dal: {type: "Text", length: 32}
			}
			created_at: schema.SortableTimestampNowField
		}

		indexes: {
			"primary": {attributes: ["message_id", "user_id", "emoji"]}
			"message": {attribute: "message_id"}
		}
	}

	filter: {
		struct: {
			message_id: {goType: "[]uint64", ident: "messageID", storeIdent: "rel_message"}
		}

		byValue: ["message_id"]
	}

	envoy: {
		omit: true
	}

	store: {
		api: {
			lookups: []
			functions: [
				{
					// Takes every reaction off a message.
					expIdent: "DeleteChatReactionsByMessageID"
					args: [
						{ident: "messageID", goType: "uint64"},
					]
				},
			]
		}
	}
}
