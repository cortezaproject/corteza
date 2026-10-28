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
	NgAutomationAPI interface {
		List(context.Context, *request.NgAutomationList) (interface{}, error)
		Create(context.Context, *request.NgAutomationCreate) (interface{}, error)
		Update(context.Context, *request.NgAutomationUpdate) (interface{}, error)
		Read(context.Context, *request.NgAutomationRead) (interface{}, error)
		Delete(context.Context, *request.NgAutomationDelete) (interface{}, error)
		Undelete(context.Context, *request.NgAutomationUndelete) (interface{}, error)
		Test(context.Context, *request.NgAutomationTest) (interface{}, error)
		ScriptTest(context.Context, *request.NgAutomationScriptTest) (interface{}, error)
		Exec(context.Context, *request.NgAutomationExec) (interface{}, error)
		Executions(context.Context, *request.NgAutomationExecutions) (interface{}, error)
		ExecutionTrace(context.Context, *request.NgAutomationExecutionTrace) (interface{}, error)
		StopExecution(context.Context, *request.NgAutomationStopExecution) (interface{}, error)
		AllExecutions(context.Context, *request.NgAutomationAllExecutions) (interface{}, error)
	}

	// HTTP API interface
	NgAutomation struct {
		List           func(http.ResponseWriter, *http.Request)
		Create         func(http.ResponseWriter, *http.Request)
		Update         func(http.ResponseWriter, *http.Request)
		Read           func(http.ResponseWriter, *http.Request)
		Delete         func(http.ResponseWriter, *http.Request)
		Undelete       func(http.ResponseWriter, *http.Request)
		Test           func(http.ResponseWriter, *http.Request)
		ScriptTest     func(http.ResponseWriter, *http.Request)
		Exec           func(http.ResponseWriter, *http.Request)
		Executions     func(http.ResponseWriter, *http.Request)
		ExecutionTrace func(http.ResponseWriter, *http.Request)
		StopExecution  func(http.ResponseWriter, *http.Request)
		AllExecutions  func(http.ResponseWriter, *http.Request)
	}
)

func NewNgAutomation(h NgAutomationAPI) *NgAutomation {
	return &NgAutomation{
		List: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewNgAutomationList()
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
			params := request.NewNgAutomationCreate()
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
			params := request.NewNgAutomationUpdate()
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
			params := request.NewNgAutomationRead()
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
			params := request.NewNgAutomationDelete()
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
			params := request.NewNgAutomationUndelete()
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
			params := request.NewNgAutomationTest()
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
		ScriptTest: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewNgAutomationScriptTest()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.ScriptTest(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Exec: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewNgAutomationExec()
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
		Executions: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewNgAutomationExecutions()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Executions(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		ExecutionTrace: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewNgAutomationExecutionTrace()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.ExecutionTrace(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		StopExecution: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewNgAutomationStopExecution()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.StopExecution(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		AllExecutions: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewNgAutomationAllExecutions()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.AllExecutions(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
	}
}

func (h NgAutomation) MountRoutes(r chi.Router, middlewares ...func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(middlewares...)
		r.Get("/ng-automation/", h.List)
		r.Post("/ng-automation/", h.Create)
		r.Put("/ng-automation/{automationID}", h.Update)
		r.Get("/ng-automation/{automationID}", h.Read)
		r.Delete("/ng-automation/{automationID}", h.Delete)
		r.Post("/ng-automation/{automationID}/undelete", h.Undelete)
		r.Post("/ng-automation/{automationID}/test", h.Test)
		r.Post("/ng-automation/script/test", h.ScriptTest)
		r.Post("/ng-automation/{automationID}/exec", h.Exec)
		r.Get("/ng-automation/{automationID}/executions", h.Executions)
		r.Get("/ng-automation/{automationID}/execution/{executionID}/trace", h.ExecutionTrace)
		r.Post("/ng-automation/{automationID}/execution/{executionID}/stop", h.StopExecution)
		r.Get("/ng-automation/executions", h.AllExecutions)
	})
}
