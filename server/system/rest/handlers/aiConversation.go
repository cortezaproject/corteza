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
	AiConversationAPI interface {
		List(context.Context, *request.AiConversationList) (interface{}, error)
		Starters(context.Context, *request.AiConversationStarters) (interface{}, error)
		Links(context.Context, *request.AiConversationLinks) (interface{}, error)
		Read(context.Context, *request.AiConversationRead) (interface{}, error)
		Delete(context.Context, *request.AiConversationDelete) (interface{}, error)
		FileOriginal(context.Context, *request.AiConversationFileOriginal) (interface{}, error)
		Undelete(context.Context, *request.AiConversationUndelete) (interface{}, error)
		Continue(context.Context, *request.AiConversationContinue) (interface{}, error)
		Running(context.Context, *request.AiConversationRunning) (interface{}, error)
		Stream(http.ResponseWriter, *http.Request)
		Stop(context.Context, *request.AiConversationStop) (interface{}, error)
	}

	// HTTP API interface
	AiConversation struct {
		List         func(http.ResponseWriter, *http.Request)
		Starters     func(http.ResponseWriter, *http.Request)
		Links        func(http.ResponseWriter, *http.Request)
		Read         func(http.ResponseWriter, *http.Request)
		Delete       func(http.ResponseWriter, *http.Request)
		FileOriginal func(http.ResponseWriter, *http.Request)
		Undelete     func(http.ResponseWriter, *http.Request)
		Continue     func(http.ResponseWriter, *http.Request)
		Running      func(http.ResponseWriter, *http.Request)
		Stream       func(http.ResponseWriter, *http.Request)
		Stop         func(http.ResponseWriter, *http.Request)
	}
)

func NewAiConversation(h AiConversationAPI) *AiConversation {
	return &AiConversation{
		List: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewAiConversationList()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.List(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Starters: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewAiConversationStarters()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Starters(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Links: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewAiConversationLinks()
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
		Read: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewAiConversationRead()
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
		Delete: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewAiConversationDelete()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Delete(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		FileOriginal: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewAiConversationFileOriginal()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.FileOriginal(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Undelete: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewAiConversationUndelete()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Undelete(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Continue: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewAiConversationContinue()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Continue(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Running: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewAiConversationRunning()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Running(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Stream: h.Stream,
		Stop: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewAiConversationStop()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Stop(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
	}
}

func (h AiConversation) MountRoutes(r chi.Router, middlewares ...func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(middlewares...)
		r.Get("/ai-conversations/", h.List)
		r.Get("/ai-conversations/starters", h.Starters)
		r.Post("/ai-conversations/links", h.Links)
		r.Get("/ai-conversations/{aiConversationID}", h.Read)
		r.Delete("/ai-conversations/{aiConversationID}", h.Delete)
		r.Get("/ai-conversations/{aiConversationID}/files/{attachmentID}", h.FileOriginal)
		r.Post("/ai-conversations/{aiConversationID}/undelete", h.Undelete)
		r.Post("/ai-conversations/{aiConversationID}/continue", h.Continue)
		r.Get("/ai-conversations/running", h.Running)
		r.Get("/ai-conversations/{aiConversationID}/stream", h.Stream)
		r.Post("/ai-conversations/{aiConversationID}/stop", h.Stop)
	})
}
