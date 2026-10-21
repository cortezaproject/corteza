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
	ProjectRuntimeEnforcementAPI interface {
		List(context.Context, *request.ProjectRuntimeEnforcementList) (interface{}, error)
		Create(context.Context, *request.ProjectRuntimeEnforcementCreate) (interface{}, error)
		Read(context.Context, *request.ProjectRuntimeEnforcementRead) (interface{}, error)
		Update(context.Context, *request.ProjectRuntimeEnforcementUpdate) (interface{}, error)
		Delete(context.Context, *request.ProjectRuntimeEnforcementDelete) (interface{}, error)
	}

	// HTTP API interface
	ProjectRuntimeEnforcement struct {
		List   func(http.ResponseWriter, *http.Request)
		Create func(http.ResponseWriter, *http.Request)
		Read   func(http.ResponseWriter, *http.Request)
		Update func(http.ResponseWriter, *http.Request)
		Delete func(http.ResponseWriter, *http.Request)
	}
)

func NewProjectRuntimeEnforcement(h ProjectRuntimeEnforcementAPI) *ProjectRuntimeEnforcement {
	return &ProjectRuntimeEnforcement{
		List: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectRuntimeEnforcementList()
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
			params := request.NewProjectRuntimeEnforcementCreate()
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
			params := request.NewProjectRuntimeEnforcementRead()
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
		Update: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectRuntimeEnforcementUpdate()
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
			params := request.NewProjectRuntimeEnforcementDelete()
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
	}
}

func (h ProjectRuntimeEnforcement) MountRoutes(r chi.Router, middlewares ...func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(middlewares...)
		r.Get("/projects/{projectID}/runtime-enforcements/", h.List)
		r.Post("/projects/{projectID}/runtime-enforcements/", h.Create)
		r.Get("/projects/{projectID}/runtime-enforcements/{projectRuntimeEnforcementID}", h.Read)
		r.Put("/projects/{projectID}/runtime-enforcements/{projectRuntimeEnforcementID}", h.Update)
		r.Delete("/projects/{projectID}/runtime-enforcements/{projectRuntimeEnforcementID}", h.Delete)
	})
}
