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
	ProjectSubmissionAPI interface {
		List(context.Context, *request.ProjectSubmissionList) (interface{}, error)
		Catalogue(context.Context, *request.ProjectSubmissionCatalogue) (interface{}, error)
		Create(context.Context, *request.ProjectSubmissionCreate) (interface{}, error)
		Read(context.Context, *request.ProjectSubmissionRead) (interface{}, error)
		Update(context.Context, *request.ProjectSubmissionUpdate) (interface{}, error)
		Regenerate(context.Context, *request.ProjectSubmissionRegenerate) (interface{}, error)
		Answer(context.Context, *request.ProjectSubmissionAnswer) (interface{}, error)
		Advance(context.Context, *request.ProjectSubmissionAdvance) (interface{}, error)
		Export(context.Context, *request.ProjectSubmissionExport) (interface{}, error)
		Delete(context.Context, *request.ProjectSubmissionDelete) (interface{}, error)
	}

	// HTTP API interface
	ProjectSubmission struct {
		List       func(http.ResponseWriter, *http.Request)
		Catalogue  func(http.ResponseWriter, *http.Request)
		Create     func(http.ResponseWriter, *http.Request)
		Read       func(http.ResponseWriter, *http.Request)
		Update     func(http.ResponseWriter, *http.Request)
		Regenerate func(http.ResponseWriter, *http.Request)
		Answer     func(http.ResponseWriter, *http.Request)
		Advance    func(http.ResponseWriter, *http.Request)
		Export     func(http.ResponseWriter, *http.Request)
		Delete     func(http.ResponseWriter, *http.Request)
	}
)

func NewProjectSubmission(h ProjectSubmissionAPI) *ProjectSubmission {
	return &ProjectSubmission{
		List: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectSubmissionList()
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
		Catalogue: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectSubmissionCatalogue()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Catalogue(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Create: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectSubmissionCreate()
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
			params := request.NewProjectSubmissionRead()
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
			params := request.NewProjectSubmissionUpdate()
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
		Regenerate: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectSubmissionRegenerate()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Regenerate(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Answer: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectSubmissionAnswer()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Answer(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Advance: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectSubmissionAdvance()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Advance(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Export: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectSubmissionExport()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Export(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Delete: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectSubmissionDelete()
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

func (h ProjectSubmission) MountRoutes(r chi.Router, middlewares ...func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(middlewares...)
		r.Get("/projects/{projectID}/submissions/", h.List)
		r.Get("/projects/{projectID}/submissions/catalogue", h.Catalogue)
		r.Post("/projects/{projectID}/submissions/", h.Create)
		r.Get("/projects/{projectID}/submissions/{submissionID}", h.Read)
		r.Put("/projects/{projectID}/submissions/{submissionID}", h.Update)
		r.Post("/projects/{projectID}/submissions/{submissionID}/regenerate", h.Regenerate)
		r.Post("/projects/{projectID}/submissions/{submissionID}/answer", h.Answer)
		r.Post("/projects/{projectID}/submissions/{submissionID}/advance", h.Advance)
		r.Get("/projects/{projectID}/submissions/{submissionID}/export", h.Export)
		r.Delete("/projects/{projectID}/submissions/{submissionID}", h.Delete)
	})
}
