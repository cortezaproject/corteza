package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

_notificationDefs: {
			NotificationConfig: { name: "NotificationConfig", fields: [
				{ name: "Simple", type: _notificationDefs.SimpleNotificationConfig, json: "simple" },
				{ name: "Record", type: _notificationDefs.RecordNotificationConfig, json: "record" },
				// The chat message a mention notification is about, or zero.
				{ name: "Chat", type: _notificationDefs.ChatNotificationConfig, json: "chat" },
			]}
			ChatNotificationConfig: { name: "ChatNotificationConfig", fields: [
				{ name: "RoomID", type: "uint64", json: "roomID,string,omitempty" },
				{ name: "MessageID", type: "uint64", json: "messageID,string,omitempty" },
				// The message's place in its room; reading up to it clears the bell.
				{ name: "Seq", type: "int", json: "seq,omitempty" },
				// Rung for an ordinary message, for someone who asked for all of a room's.
				{ name: "Message", type: "bool", json: "message,omitempty" },
			]}
			SimpleNotificationConfig: { name: "SimpleNotificationConfig", fields: [
				{ name: "Title", type: "string", json: "title" },
				{ name: "Description", type: "string", json: "description" },
				// A webapp URL the notification opens; empty opens nothing.
				{ name: "Link", type: "string", json: "link,omitempty" },
			]}
			RecordNotificationConfig: { name: "RecordNotificationConfig", fields: [
				{ name: "Title", type: "string", json: "title" },
				{ name: "Description", type: "string", json: "description" },
				{ name: "ModuleID", type: "uint64", json: "moduleID,string" },
				{ name: "NamespaceID", type: "uint64", json: "namespaceID,string" },
				{ name: "RecordID", type: "uint64", json: "recordID,string" },
				{ name: "OpenMode", type: _notificationDefs.OpenModeType, json: "openMode,omitempty" },
				{ name: "Edit", type: "bool", json: "edit,omitempty" },
				{ name: "PageID", type: "uint64", json: "pageID,string,omitempty" },
				{ name: "CommentID", type: "uint64", json: "commentID,string,omitempty" },
			]}
			OpenModeType: { name: "OpenModeType", values: [
				{ ident: "OpenModeModal", value: "modal" },
				{ ident: "OpenModeNewTab", value: "newTab" },
				{ ident: "OpenModeSameTab", value: "sameTab" },
			]}
			// Where a notification came from; empty for one created through the API without one.
			NotificationSource: { name: "NotificationSource", values: [
				{ ident: "NotificationSourceMention", value: "mention" },
				{ ident: "NotificationSourceChat", value: "chat" },
				{ ident: "NotificationSourceRequest", value: "request" },
				{ ident: "NotificationSourceAutomation", value: "automation" },
			]}
			NotificationKind: { name: "NotificationKind", values: [
				{ ident: "NotificationKindSimple", value: "simple" },
				{ ident: "NotificationKindRecord", value: "record" },
			]}
		}

notification: {
	features: {
		labels: false
	}

	types: {
		gen: true
		// NotificationConfig has a custom Scan/Value (kept hand-written)
		jsonTypesSkip: ["NotificationConfig"]

		defs: _notificationDefs
	}

	model: {
		omitGetterSetter: true

		attributes: {
			id:     schema.IdField
			tenant_id:  schema.TenantRefField
			project_id: schema.ProjectRefField
			kind: {
				sortable: true
				type: _notificationDefs.NotificationKind
				dal: { type: "Text", length: 32 }
			}
			source: {
				type: _notificationDefs.NotificationSource
				dal: { type: "Text", length: 32 }
				json: {field: "source", omitEmpty: true}
			}
			config: {
				type: _notificationDefs.NotificationConfig
				dal: { type: "JSON", defaultEmptyObject: true }
			}
			recipient: schema.AttributeUserRef & {
				// hand-written tag is `recipient,string` (no omitempty);
				// the Ref convention would add omitempty.
				json: {field: "recipient", string: true}
			}
			created_by: schema.AttributeUserRef & {
				// hand-written tag is `createdBy,string` (no omitempty);
				// the Ref convention would add omitempty.
				json: {field: "createdBy", string: true}
			}
			read_at: schema.SortableTimestampNilField & {
				// hand-written tag is `readAt` (no omitempty);
				// the time convention would add omitempty.
				json: {field: "readAt"}
			}
			// When an unread notification is emailed; nil when no email is pending
			email_due_at: schema.SortableTimestampNilField & {
				json: {field: "emailDueAt"}
			}
			created_at: schema.SortableTimestampNowField
			updated_at: schema.SortableTimestampNilField
			deleted_at: schema.SortableTimestampNilField
		}

		indexes: {
			"primary": { attribute: "id" }
			"recipient": { attribute: "recipient" }
			"kind": { attribute: "kind" }
		}
	}

	envoy: {
		omit: true
	}

	filter: {
		struct: {
			notification_id: {goType: "[]uint64", ident: "notificationID", storeIdent: "id"}
			tenant_id: schema.TenantFilterField
			project_id: schema.ProjectFilterField
			kind: {goType: "[]types.NotificationKind"}
			source: {goType: "[]types.NotificationSource"}
			recipient: {goType: "uint64"}
			read: {goType: "filter.State", storeIdent: "read_at"}
			deleted: {goType: "filter.State", storeIdent: "deleted_at"}
		}

		byValue: ["notification_id", "recipient"]
		byNilState: ["read", "deleted"]
	}

	service: {
		customBodyOps:   ["lookup", "search", "create", "update", "delete"]

		// onUpdate changes the recipient and source only when the request names one
		omitUpdateFields: ["recipient", "source"]
		customFunctions: [
			{
				name:    "MarkAsRead"
				cap:     "write"
				action:  "MarkAsRead"
				args:    [{name: "ID", goType: "uint64"}]
				results: [{name: "err", goType: "error"}]
			},
			{
				name:    "MarkAsUnread"
				cap:     "write"
				action:  "MarkAsUnread"
				args:    [{name: "ID", goType: "uint64"}]
				results: [{name: "err", goType: "error"}]
			},
			{
				name:    "MarkAllAsRead"
				cap:     "write"
				action:  "MarkAllAsRead"
				results: [{name: "err", goType: "error"}]
			},
			{
				name:    "MarkAllAsUnread"
				cap:     "write"
				action:  "MarkAllAsUnread"
				results: [{name: "err", goType: "error"}]
			},
		]
		customAccessOps: ["search", "create"]

		updateProp: "updated"
	}

	store: {
		api: {
			lookups: [
				{ fields: ["id"] }
			]
		}
	}
}
