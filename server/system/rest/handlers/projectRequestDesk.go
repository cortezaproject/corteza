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
	ProjectRequestDeskAPI interface {
		List(context.Context, *request.ProjectRequestDeskList) (interface{}, error)
		Approvals(context.Context, *request.ProjectRequestDeskApprovals) (interface{}, error)
		Overview(context.Context, *request.ProjectRequestDeskOverview) (interface{}, error)
		Settings(context.Context, *request.ProjectRequestDeskSettings) (interface{}, error)
	}

	// HTTP API interface
	ProjectRequestDesk struct {
		List      func(http.ResponseWriter, *http.Request)
		Approvals func(http.ResponseWriter, *http.Request)
		Overview  func(http.ResponseWriter, *http.Request)
		Settings  func(http.ResponseWriter, *http.Request)
	}
)

func NewProjectRequestDesk(h ProjectRequestDeskAPI) *ProjectRequestDesk {
	return &ProjectRequestDesk{
		List: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectRequestDeskList()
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
		Approvals: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectRequestDeskApprovals()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Approvals(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Overview: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectRequestDeskOverview()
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
		Settings: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectRequestDeskSettings()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Settings(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
	}
}

func (h ProjectRequestDesk) MountRoutes(r chi.Router, middlewares ...func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(middlewares...)
		r.Get("/project-requests/", h.List)
		r.Get("/project-requests/approvals", h.Approvals)
		r.Get("/project-requests/overview", h.Overview)
		r.Put("/project-requests/settings", h.Settings)
	})
}
