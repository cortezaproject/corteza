package handlers

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
//

import (
	"context"
	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/go-chi/chi/v5"
	"net/http"
)

type (
	// Internal API interface
	ChatAPI interface {
		RoomList(context.Context, *request.ChatRoomList) (interface{}, error)
		RoomCreate(context.Context, *request.ChatRoomCreate) (interface{}, error)
		RoomRead(context.Context, *request.ChatRoomRead) (interface{}, error)
		RoomUpdate(context.Context, *request.ChatRoomUpdate) (interface{}, error)
		RoomAssistant(context.Context, *request.ChatRoomAssistant) (interface{}, error)
		MemberAdd(context.Context, *request.ChatMemberAdd) (interface{}, error)
		MemberRemove(context.Context, *request.ChatMemberRemove) (interface{}, error)
		MemberRole(context.Context, *request.ChatMemberRole) (interface{}, error)
		Notifications(context.Context, *request.ChatNotifications) (interface{}, error)
		MarkUnread(context.Context, *request.ChatMarkUnread) (interface{}, error)
		Close(context.Context, *request.ChatClose) (interface{}, error)
		MessageList(context.Context, *request.ChatMessageList) (interface{}, error)
		MessageCreate(context.Context, *request.ChatMessageCreate) (interface{}, error)
		MessageUpdate(context.Context, *request.ChatMessageUpdate) (interface{}, error)
		MessageDelete(context.Context, *request.ChatMessageDelete) (interface{}, error)
		AttachmentUpload(context.Context, *request.ChatAttachmentUpload) (interface{}, error)
		AttachmentDiscard(context.Context, *request.ChatAttachmentDiscard) (interface{}, error)
		AttachmentOriginal(context.Context, *request.ChatAttachmentOriginal) (interface{}, error)
		AttachmentPreview(context.Context, *request.ChatAttachmentPreview) (interface{}, error)
		ReactionAdd(context.Context, *request.ChatReactionAdd) (interface{}, error)
		ReactionRemove(context.Context, *request.ChatReactionRemove) (interface{}, error)
		Read(context.Context, *request.ChatRead) (interface{}, error)
		Unread(context.Context, *request.ChatUnread) (interface{}, error)
		Links(context.Context, *request.ChatLinks) (interface{}, error)
	}

	// HTTP API interface
	Chat struct {
		RoomList           func(http.ResponseWriter, *http.Request)
		RoomCreate         func(http.ResponseWriter, *http.Request)
		RoomRead           func(http.ResponseWriter, *http.Request)
		RoomUpdate         func(http.ResponseWriter, *http.Request)
		RoomAssistant      func(http.ResponseWriter, *http.Request)
		MemberAdd          func(http.ResponseWriter, *http.Request)
		MemberRemove       func(http.ResponseWriter, *http.Request)
		MemberRole         func(http.ResponseWriter, *http.Request)
		Notifications      func(http.ResponseWriter, *http.Request)
		MarkUnread         func(http.ResponseWriter, *http.Request)
		Close              func(http.ResponseWriter, *http.Request)
		MessageList        func(http.ResponseWriter, *http.Request)
		MessageCreate      func(http.ResponseWriter, *http.Request)
		MessageUpdate      func(http.ResponseWriter, *http.Request)
		MessageDelete      func(http.ResponseWriter, *http.Request)
		AttachmentUpload   func(http.ResponseWriter, *http.Request)
		AttachmentDiscard  func(http.ResponseWriter, *http.Request)
		AttachmentOriginal func(http.ResponseWriter, *http.Request)
		AttachmentPreview  func(http.ResponseWriter, *http.Request)
		ReactionAdd        func(http.ResponseWriter, *http.Request)
		ReactionRemove     func(http.ResponseWriter, *http.Request)
		Read               func(http.ResponseWriter, *http.Request)
		Unread             func(http.ResponseWriter, *http.Request)
		Links              func(http.ResponseWriter, *http.Request)
	}
)

func NewChat(h ChatAPI) *Chat {
	return &Chat{
		RoomList: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatRoomList()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.RoomList(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		RoomCreate: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatRoomCreate()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.RoomCreate(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		RoomRead: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatRoomRead()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.RoomRead(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		RoomUpdate: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatRoomUpdate()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.RoomUpdate(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		RoomAssistant: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatRoomAssistant()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.RoomAssistant(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		MemberAdd: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatMemberAdd()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.MemberAdd(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		MemberRemove: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatMemberRemove()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.MemberRemove(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		MemberRole: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatMemberRole()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.MemberRole(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Notifications: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatNotifications()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Notifications(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		MarkUnread: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatMarkUnread()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.MarkUnread(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Close: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatClose()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Close(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		MessageList: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatMessageList()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.MessageList(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		MessageCreate: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatMessageCreate()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.MessageCreate(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		MessageUpdate: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatMessageUpdate()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.MessageUpdate(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		MessageDelete: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatMessageDelete()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.MessageDelete(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		AttachmentUpload: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatAttachmentUpload()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.AttachmentUpload(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		AttachmentDiscard: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatAttachmentDiscard()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.AttachmentDiscard(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		AttachmentOriginal: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatAttachmentOriginal()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.AttachmentOriginal(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		AttachmentPreview: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatAttachmentPreview()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.AttachmentPreview(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		ReactionAdd: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatReactionAdd()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.ReactionAdd(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		ReactionRemove: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatReactionRemove()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.ReactionRemove(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Read: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatRead()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Read(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Unread: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatUnread()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Unread(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Links: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatLinks()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Links(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
	}
}

func (h Chat) MountRoutes(r chi.Router, middlewares ...func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(middlewares...)
		r.Get("/chat/rooms", h.RoomList)
		r.Post("/chat/rooms", h.RoomCreate)
		r.Get("/chat/rooms/{roomID}", h.RoomRead)
		r.Put("/chat/rooms/{roomID}", h.RoomUpdate)
		r.Put("/chat/rooms/{roomID}/assistant", h.RoomAssistant)
		r.Post("/chat/rooms/{roomID}/members", h.MemberAdd)
		r.Delete("/chat/rooms/{roomID}/members/{userID}", h.MemberRemove)
		r.Patch("/chat/rooms/{roomID}/members/{userID}", h.MemberRole)
		r.Put("/chat/rooms/{roomID}/notifications", h.Notifications)
		r.Post("/chat/rooms/{roomID}/unread", h.MarkUnread)
		r.Post("/chat/rooms/{roomID}/close", h.Close)
		r.Get("/chat/rooms/{roomID}/messages", h.MessageList)
		r.Post("/chat/rooms/{roomID}/messages", h.MessageCreate)
		r.Put("/chat/rooms/{roomID}/messages/{messageID}", h.MessageUpdate)
		r.Delete("/chat/rooms/{roomID}/messages/{messageID}", h.MessageDelete)
		r.Post("/chat/rooms/{roomID}/attachments", h.AttachmentUpload)
		r.Delete("/chat/rooms/{roomID}/attachments/{attachmentID}", h.AttachmentDiscard)
		r.Get("/chat/rooms/{roomID}/attachments/{attachmentID}/original", h.AttachmentOriginal)
		r.Get("/chat/rooms/{roomID}/attachments/{attachmentID}/preview", h.AttachmentPreview)
		r.Post("/chat/rooms/{roomID}/messages/{messageID}/reactions", h.ReactionAdd)
		r.Delete("/chat/rooms/{roomID}/messages/{messageID}/reactions", h.ReactionRemove)
		r.Post("/chat/rooms/{roomID}/read", h.Read)
		r.Get("/chat/unread", h.Unread)
		r.Post("/chat/links", h.Links)
	})
}
