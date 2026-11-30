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
	ChatAdminAPI interface {
		Overview(context.Context, *request.ChatAdminOverview) (interface{}, error)
		RoomList(context.Context, *request.ChatAdminRoomList) (interface{}, error)
		RoomRead(context.Context, *request.ChatAdminRoomRead) (interface{}, error)
		RoomHistory(context.Context, *request.ChatAdminRoomHistory) (interface{}, error)
		RoomUpdate(context.Context, *request.ChatAdminRoomUpdate) (interface{}, error)
		RoomAssistant(context.Context, *request.ChatAdminRoomAssistant) (interface{}, error)
		MemberAdd(context.Context, *request.ChatAdminMemberAdd) (interface{}, error)
		MemberRemove(context.Context, *request.ChatAdminMemberRemove) (interface{}, error)
		MemberRole(context.Context, *request.ChatAdminMemberRole) (interface{}, error)
		RoomDelete(context.Context, *request.ChatAdminRoomDelete) (interface{}, error)
		RoomUndelete(context.Context, *request.ChatAdminRoomUndelete) (interface{}, error)
		RoomPurge(context.Context, *request.ChatAdminRoomPurge) (interface{}, error)
		FileList(context.Context, *request.ChatAdminFileList) (interface{}, error)
		FileDelete(context.Context, *request.ChatAdminFileDelete) (interface{}, error)
	}

	// HTTP API interface
	ChatAdmin struct {
		Overview      func(http.ResponseWriter, *http.Request)
		RoomList      func(http.ResponseWriter, *http.Request)
		RoomRead      func(http.ResponseWriter, *http.Request)
		RoomHistory   func(http.ResponseWriter, *http.Request)
		RoomUpdate    func(http.ResponseWriter, *http.Request)
		RoomAssistant func(http.ResponseWriter, *http.Request)
		MemberAdd     func(http.ResponseWriter, *http.Request)
		MemberRemove  func(http.ResponseWriter, *http.Request)
		MemberRole    func(http.ResponseWriter, *http.Request)
		RoomDelete    func(http.ResponseWriter, *http.Request)
		RoomUndelete  func(http.ResponseWriter, *http.Request)
		RoomPurge     func(http.ResponseWriter, *http.Request)
		FileList      func(http.ResponseWriter, *http.Request)
		FileDelete    func(http.ResponseWriter, *http.Request)
	}
)

func NewChatAdmin(h ChatAdminAPI) *ChatAdmin {
	return &ChatAdmin{
		Overview: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatAdminOverview()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Overview(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		RoomList: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatAdminRoomList()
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
		RoomRead: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatAdminRoomRead()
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
		RoomHistory: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatAdminRoomHistory()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.RoomHistory(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		RoomUpdate: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatAdminRoomUpdate()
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
			params := request.NewChatAdminRoomAssistant()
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
			params := request.NewChatAdminMemberAdd()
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
			params := request.NewChatAdminMemberRemove()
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
			params := request.NewChatAdminMemberRole()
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
		RoomDelete: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatAdminRoomDelete()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.RoomDelete(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		RoomUndelete: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatAdminRoomUndelete()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.RoomUndelete(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		RoomPurge: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatAdminRoomPurge()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.RoomPurge(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		FileList: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatAdminFileList()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.FileList(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		FileDelete: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewChatAdminFileDelete()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.FileDelete(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
	}
}

func (h ChatAdmin) MountRoutes(r chi.Router, middlewares ...func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(middlewares...)
		r.Get("/chat-admin/overview", h.Overview)
		r.Get("/chat-admin/rooms", h.RoomList)
		r.Get("/chat-admin/rooms/{roomID}", h.RoomRead)
		r.Get("/chat-admin/rooms/{roomID}/history", h.RoomHistory)
		r.Put("/chat-admin/rooms/{roomID}", h.RoomUpdate)
		r.Put("/chat-admin/rooms/{roomID}/assistant", h.RoomAssistant)
		r.Post("/chat-admin/rooms/{roomID}/members", h.MemberAdd)
		r.Delete("/chat-admin/rooms/{roomID}/members/{userID}", h.MemberRemove)
		r.Patch("/chat-admin/rooms/{roomID}/members/{userID}", h.MemberRole)
		r.Delete("/chat-admin/rooms/{roomID}", h.RoomDelete)
		r.Post("/chat-admin/rooms/{roomID}/undelete", h.RoomUndelete)
		r.Post("/chat-admin/rooms/{roomID}/purge", h.RoomPurge)
		r.Get("/chat-admin/files", h.FileList)
		r.Delete("/chat-admin/files/{attachmentID}", h.FileDelete)
	})
}
