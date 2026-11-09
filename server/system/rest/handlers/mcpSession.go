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
	McpSessionAPI interface {
		List(context.Context, *request.McpSessionList) (interface{}, error)
		Facets(context.Context, *request.McpSessionFacets) (interface{}, error)
		Read(context.Context, *request.McpSessionRead) (interface{}, error)
	}

	// HTTP API interface
	McpSession struct {
		List   func(http.ResponseWriter, *http.Request)
		Facets func(http.ResponseWriter, *http.Request)
		Read   func(http.ResponseWriter, *http.Request)
	}
)

func NewMcpSession(h McpSessionAPI) *McpSession {
	return &McpSession{
		List: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewMcpSessionList()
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
		Facets: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewMcpSessionFacets()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Facets(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Read: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewMcpSessionRead()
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
	}
}

func (h McpSession) MountRoutes(r chi.Router, middlewares ...func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(middlewares...)
		r.Get("/mcp-sessions/", h.List)
		r.Get("/mcp-sessions/facets", h.Facets)
		r.Get("/mcp-sessions/{sessionID}", h.Read)
	})
}
