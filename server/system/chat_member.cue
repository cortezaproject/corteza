package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

// A person in a chat room. The row is what lets them read and post there, and
// holds how far they have read.
chat_member: {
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
		ident: "chat_members"
		attributes: {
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
			// owner or member
			role: {
				goType: "string"
				dal: {type: "Text", length: 16}
			}
			// The seq of the newest message this person has read.
			last_read_seq: {
				ident:      "lastReadSeq"
				expIdent:   "LastReadSeq"
				goType:     "int"
				storeIdent: "last_read_seq"
				dal: {type: "Number", default: 0, meta: {"rdbms:type": "integer"}}
				json: "lastReadSeq"
			}
			// When that place last moved; none for one who has read nothing since joining.
			last_read_at: schema.SortableTimestampNilField & {
				ident:      "lastReadAt"
				expIdent:   "LastReadAt"
				storeIdent: "last_read_at"
				json: {field: "lastReadAt", omitEmpty: true}
			}
			// How loudly the room reaches this person: all, muted, or empty for
			// mentions and replies only.
			notify: {
				goType: "string"
				dal: {type: "Text", length: 16}
				json: {field: "notify", omitEmpty: true}
			}
			// Keeps this room's bells out of the person's email.
			email_off: {
				ident:      "emailOff"
				expIdent:   "EmailOff"
				goType:     "bool"
				storeIdent: "email_off"
				dal: {type: "Boolean", default: false}
				json: {field: "emailOff", omitEmpty: true}
			}
			// The person asked to see the room as unread until they open it again.
			marked_unread: {
				ident:      "markedUnread"
				expIdent:   "MarkedUnread"
				goType:     "bool"
				storeIdent: "marked_unread"
				dal: {type: "Boolean", default: false}
				json: {field: "markedUnread", omitEmpty: true}
			}
			// The person closed this private conversation: it is out of their
			// list until a message arrives or they start it again.
			closed: {
				goType: "bool"
				dal: {type: "Boolean", default: false}
				json: {field: "closed", omitEmpty: true}
			}
			// Assistant answers that landed on a message the person had
			// already read past, unread until they next read the room.
			answers_unread: {
				ident:      "answersUnread"
				expIdent:   "AnswersUnread"
				goType:     "int"
				storeIdent: "answers_unread"
				dal: {type: "Number", default: 0, meta: {"rdbms:type": "integer"}}
				json: {field: "answersUnread", omitEmpty: true}
			}
			created_at: schema.SortableTimestampNowField
		}

		indexes: {
			"primary": {attributes: ["room_id", "user_id"]}
			"user": {attribute: "user_id"}
		}
	}

	filter: {
		struct: {
			room_id: {goType: "[]uint64", ident: "roomID", storeIdent: "rel_room"}
			user_id: {goType: "uint64", ident: "userID", storeIdent: "rel_user"}
		}

		byValue: ["room_id", "user_id"]
	}

	envoy: {
		omit: true
	}

	store: {
		api: {
			lookups: []
			functions: [
				{
					// Counts an answer that landed at seq as unread for every
					// member of the room who had read up to it, in one
					// statement, and gives back who they are.
					expIdent: "LandChatAnswer"
					args: [
						{ident: "roomID", goType: "uint64"},
						{ident: "seq", goType: "int"},
					]
					return: ["[]uint64"]
				},
			]
		}
	}
}
