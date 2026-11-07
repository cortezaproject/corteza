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
	ProjectRequestAPI interface {
		List(context.Context, *request.ProjectRequestList) (interface{}, error)
		Create(context.Context, *request.ProjectRequestCreate) (interface{}, error)
		Read(context.Context, *request.ProjectRequestRead) (interface{}, error)
		Update(context.Context, *request.ProjectRequestUpdate) (interface{}, error)
		Delete(context.Context, *request.ProjectRequestDelete) (interface{}, error)
		Assign(context.Context, *request.ProjectRequestAssign) (interface{}, error)
		Triage(context.Context, *request.ProjectRequestTriage) (interface{}, error)
		Advise(context.Context, *request.ProjectRequestAdvise) (interface{}, error)
		Timeline(context.Context, *request.ProjectRequestTimeline) (interface{}, error)
		People(context.Context, *request.ProjectRequestPeople) (interface{}, error)
		AddPerson(context.Context, *request.ProjectRequestAddPerson) (interface{}, error)
		RemovePerson(context.Context, *request.ProjectRequestRemovePerson) (interface{}, error)
		Messages(context.Context, *request.ProjectRequestMessages) (interface{}, error)
		PostMessage(context.Context, *request.ProjectRequestPostMessage) (interface{}, error)
		EditMessage(context.Context, *request.ProjectRequestEditMessage) (interface{}, error)
	}

	// HTTP API interface
	ProjectRequest struct {
		List         func(http.ResponseWriter, *http.Request)
		Create       func(http.ResponseWriter, *http.Request)
		Read         func(http.ResponseWriter, *http.Request)
		Update       func(http.ResponseWriter, *http.Request)
		Delete       func(http.ResponseWriter, *http.Request)
		Assign       func(http.ResponseWriter, *http.Request)
		Triage       func(http.ResponseWriter, *http.Request)
		Advise       func(http.ResponseWriter, *http.Request)
		Timeline     func(http.ResponseWriter, *http.Request)
		People       func(http.ResponseWriter, *http.Request)
		AddPerson    func(http.ResponseWriter, *http.Request)
		RemovePerson func(http.ResponseWriter, *http.Request)
		Messages     func(http.ResponseWriter, *http.Request)
		PostMessage  func(http.ResponseWriter, *http.Request)
		EditMessage  func(http.ResponseWriter, *http.Request)
	}
)

func NewProjectRequest(h ProjectRequestAPI) *ProjectRequest {
	return &ProjectRequest{
		List: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectRequestList()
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
			params := request.NewProjectRequestCreate()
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
			params := request.NewProjectRequestRead()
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
			params := request.NewProjectRequestUpdate()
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
			params := request.NewProjectRequestDelete()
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
		Assign: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectRequestAssign()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Assign(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Triage: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectRequestTriage()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Triage(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Advise: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectRequestAdvise()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Advise(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Timeline: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectRequestTimeline()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Timeline(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		People: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectRequestPeople()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.People(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		AddPerson: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectRequestAddPerson()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.AddPerson(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		RemovePerson: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectRequestRemovePerson()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.RemovePerson(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Messages: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectRequestMessages()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Messages(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		PostMessage: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectRequestPostMessage()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.PostMessage(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		EditMessage: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectRequestEditMessage()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.EditMessage(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
	}
}

func (h ProjectRequest) MountRoutes(r chi.Router, middlewares ...func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(middlewares...)
		r.Get("/projects/{projectID}/requests/", h.List)
		r.Post("/projects/{projectID}/requests/", h.Create)
		r.Get("/projects/{projectID}/requests/{requestID}", h.Read)
		r.Put("/projects/{projectID}/requests/{requestID}", h.Update)
		r.Delete("/projects/{projectID}/requests/{requestID}", h.Delete)
		r.Post("/projects/{projectID}/requests/assign", h.Assign)
		r.Post("/projects/{projectID}/requests/triage", h.Triage)
		r.Post("/projects/{projectID}/requests/{requestID}/advise", h.Advise)
		r.Get("/projects/{projectID}/requests/{requestID}/timeline", h.Timeline)
		r.Get("/projects/{projectID}/requests/{requestID}/people", h.People)
		r.Post("/projects/{projectID}/requests/{requestID}/people", h.AddPerson)
		r.Delete("/projects/{projectID}/requests/{requestID}/people/{userID}", h.RemovePerson)
		r.Get("/projects/{projectID}/requests/{requestID}/messages", h.Messages)
		r.Post("/projects/{projectID}/requests/{requestID}/messages", h.PostMessage)
		r.Put("/projects/{projectID}/requests/{requestID}/messages/{messageID}", h.EditMessage)
	})
}
