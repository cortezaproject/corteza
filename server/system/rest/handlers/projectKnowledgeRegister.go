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
	ProjectKnowledgeRegisterAPI interface {
		List(context.Context, *request.ProjectKnowledgeRegisterList) (interface{}, error)
		Create(context.Context, *request.ProjectKnowledgeRegisterCreate) (interface{}, error)
		Read(context.Context, *request.ProjectKnowledgeRegisterRead) (interface{}, error)
		Update(context.Context, *request.ProjectKnowledgeRegisterUpdate) (interface{}, error)
		Delete(context.Context, *request.ProjectKnowledgeRegisterDelete) (interface{}, error)
	}

	// HTTP API interface
	ProjectKnowledgeRegister struct {
		List   func(http.ResponseWriter, *http.Request)
		Create func(http.ResponseWriter, *http.Request)
		Read   func(http.ResponseWriter, *http.Request)
		Update func(http.ResponseWriter, *http.Request)
		Delete func(http.ResponseWriter, *http.Request)
	}
)

func NewProjectKnowledgeRegister(h ProjectKnowledgeRegisterAPI) *ProjectKnowledgeRegister {
	return &ProjectKnowledgeRegister{
		List: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectKnowledgeRegisterList()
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
			params := request.NewProjectKnowledgeRegisterCreate()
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
			params := request.NewProjectKnowledgeRegisterRead()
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
			params := request.NewProjectKnowledgeRegisterUpdate()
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
			params := request.NewProjectKnowledgeRegisterDelete()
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

func (h ProjectKnowledgeRegister) MountRoutes(r chi.Router, middlewares ...func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(middlewares...)
		r.Get("/projects/{projectID}/knowledge-register/", h.List)
		r.Post("/projects/{projectID}/knowledge-register/", h.Create)
		r.Get("/projects/{projectID}/knowledge-register/{projectKnowledgeRegisterID}", h.Read)
		r.Put("/projects/{projectID}/knowledge-register/{projectKnowledgeRegisterID}", h.Update)
		r.Delete("/projects/{projectID}/knowledge-register/{projectKnowledgeRegisterID}", h.Delete)
	})
}
