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
	AgentAPI interface {
		List(context.Context, *request.AgentList) (interface{}, error)
		Create(context.Context, *request.AgentCreate) (interface{}, error)
		Read(context.Context, *request.AgentRead) (interface{}, error)
		Usage(context.Context, *request.AgentUsage) (interface{}, error)
		TokenUsage(context.Context, *request.AgentTokenUsage) (interface{}, error)
		Safety(context.Context, *request.AgentSafety) (interface{}, error)
		Update(context.Context, *request.AgentUpdate) (interface{}, error)
		Delete(context.Context, *request.AgentDelete) (interface{}, error)
		Undelete(context.Context, *request.AgentUndelete) (interface{}, error)
		Exec(context.Context, *request.AgentExec) (interface{}, error)
		FileUpload(context.Context, *request.AgentFileUpload) (interface{}, error)
		FileDiscard(context.Context, *request.AgentFileDiscard) (interface{}, error)
		ExecStream(http.ResponseWriter, *http.Request)
	}

	// HTTP API interface
	Agent struct {
		List        func(http.ResponseWriter, *http.Request)
		Create      func(http.ResponseWriter, *http.Request)
		Read        func(http.ResponseWriter, *http.Request)
		Usage       func(http.ResponseWriter, *http.Request)
		TokenUsage  func(http.ResponseWriter, *http.Request)
		Safety      func(http.ResponseWriter, *http.Request)
		Update      func(http.ResponseWriter, *http.Request)
		Delete      func(http.ResponseWriter, *http.Request)
		Undelete    func(http.ResponseWriter, *http.Request)
		Exec        func(http.ResponseWriter, *http.Request)
		FileUpload  func(http.ResponseWriter, *http.Request)
		FileDiscard func(http.ResponseWriter, *http.Request)
		ExecStream  func(http.ResponseWriter, *http.Request)
	}
)

func NewAgent(h AgentAPI) *Agent {
	return &Agent{
		List: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewAgentList()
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
		Create: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewAgentCreate()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Create(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Read: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewAgentRead()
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
		Usage: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewAgentUsage()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Usage(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		TokenUsage: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewAgentTokenUsage()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.TokenUsage(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Safety: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewAgentSafety()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Safety(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Update: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewAgentUpdate()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Update(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Delete: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewAgentDelete()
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
		Undelete: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewAgentUndelete()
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
		Exec: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewAgentExec()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Exec(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		FileUpload: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewAgentFileUpload()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.FileUpload(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		FileDiscard: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewAgentFileDiscard()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.FileDiscard(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		ExecStream: h.ExecStream,
	}
}

func (h Agent) MountRoutes(r chi.Router, middlewares ...func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(middlewares...)
		r.Get("/agents/", h.List)
		r.Post("/agents", h.Create)
		r.Get("/agents/{agentID}", h.Read)
		r.Get("/agents/{agentID}/usage", h.Usage)
		r.Get("/agents/{agentID}/token-usage", h.TokenUsage)
		r.Get("/agents/{agentID}/safety", h.Safety)
		r.Put("/agents/{agentID}", h.Update)
		r.Delete("/agents/{agentID}", h.Delete)
		r.Post("/agents/{agentID}/undelete", h.Undelete)
		r.Post("/agents/{agentID}/exec", h.Exec)
		r.Post("/agents/{agentID}/files", h.FileUpload)
		r.Delete("/agents/{agentID}/files/{attachmentID}", h.FileDiscard)
		r.Post("/agents/{agentID}/exec-stream", h.ExecStream)
	})
}
