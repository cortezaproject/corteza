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
	"github.com/crusttech/human/server/automation/rest/request"
	"github.com/crusttech/human/server/pkg/api"
	"github.com/go-chi/chi/v5"
	"net/http"
)

type (
	// Internal API interface
	WorkflowAPI interface {
		List(context.Context, *request.WorkflowList) (interface{}, error)
		Create(context.Context, *request.WorkflowCreate) (interface{}, error)
		Update(context.Context, *request.WorkflowUpdate) (interface{}, error)
		Read(context.Context, *request.WorkflowRead) (interface{}, error)
		Delete(context.Context, *request.WorkflowDelete) (interface{}, error)
		Undelete(context.Context, *request.WorkflowUndelete) (interface{}, error)
		Test(context.Context, *request.WorkflowTest) (interface{}, error)
		Exec(context.Context, *request.WorkflowExec) (interface{}, error)
		Export(context.Context, *request.WorkflowExport) (interface{}, error)
		ImportCheck(context.Context, *request.WorkflowImportCheck) (interface{}, error)
		ImportRun(context.Context, *request.WorkflowImportRun) (interface{}, error)
	}

	// HTTP API interface
	Workflow struct {
		List        func(http.ResponseWriter, *http.Request)
		Create      func(http.ResponseWriter, *http.Request)
		Update      func(http.ResponseWriter, *http.Request)
		Read        func(http.ResponseWriter, *http.Request)
		Delete      func(http.ResponseWriter, *http.Request)
		Undelete    func(http.ResponseWriter, *http.Request)
		Test        func(http.ResponseWriter, *http.Request)
		Exec        func(http.ResponseWriter, *http.Request)
		Export      func(http.ResponseWriter, *http.Request)
		ImportCheck func(http.ResponseWriter, *http.Request)
		ImportRun   func(http.ResponseWriter, *http.Request)
	}
)

func NewWorkflow(h WorkflowAPI) *Workflow {
	return &Workflow{
		List: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewWorkflowList()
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
			params := request.NewWorkflowCreate()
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
		Update: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewWorkflowUpdate()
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
		Read: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewWorkflowRead()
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
			params := request.NewWorkflowDelete()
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
			params := request.NewWorkflowUndelete()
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
		Test: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewWorkflowTest()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Test(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Exec: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewWorkflowExec()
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
		Export: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewWorkflowExport()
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
		ImportCheck: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewWorkflowImportCheck()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.ImportCheck(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		ImportRun: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewWorkflowImportRun()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.ImportRun(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
	}
}

func (h Workflow) MountRoutes(r chi.Router, middlewares ...func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(middlewares...)
		r.Get("/workflows/", h.List)
		r.Post("/workflows/", h.Create)
		r.Put("/workflows/{workflowID}", h.Update)
		r.Get("/workflows/{workflowID}", h.Read)
		r.Delete("/workflows/{workflowID}", h.Delete)
		r.Post("/workflows/{workflowID}/undelete", h.Undelete)
		r.Post("/workflows/{workflowID}/test", h.Test)
		r.Post("/workflows/{workflowID}/exec", h.Exec)
		r.Get("/workflows/export/{filename}.yaml", h.Export)
		r.Post("/workflows/import/check", h.ImportCheck)
		r.Post("/workflows/import/run", h.ImportRun)
	})
}
