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
	ProjectMonitoringRuleAPI interface {
		List(context.Context, *request.ProjectMonitoringRuleList) (interface{}, error)
		Events(context.Context, *request.ProjectMonitoringRuleEvents) (interface{}, error)
		Create(context.Context, *request.ProjectMonitoringRuleCreate) (interface{}, error)
		Read(context.Context, *request.ProjectMonitoringRuleRead) (interface{}, error)
		Update(context.Context, *request.ProjectMonitoringRuleUpdate) (interface{}, error)
		Delete(context.Context, *request.ProjectMonitoringRuleDelete) (interface{}, error)
		Firings(context.Context, *request.ProjectMonitoringRuleFirings) (interface{}, error)
		Evidence(context.Context, *request.ProjectMonitoringRuleEvidence) (interface{}, error)
		FileAction(context.Context, *request.ProjectMonitoringRuleFileAction) (interface{}, error)
	}

	// HTTP API interface
	ProjectMonitoringRule struct {
		List       func(http.ResponseWriter, *http.Request)
		Events     func(http.ResponseWriter, *http.Request)
		Create     func(http.ResponseWriter, *http.Request)
		Read       func(http.ResponseWriter, *http.Request)
		Update     func(http.ResponseWriter, *http.Request)
		Delete     func(http.ResponseWriter, *http.Request)
		Firings    func(http.ResponseWriter, *http.Request)
		Evidence   func(http.ResponseWriter, *http.Request)
		FileAction func(http.ResponseWriter, *http.Request)
	}
)

func NewProjectMonitoringRule(h ProjectMonitoringRuleAPI) *ProjectMonitoringRule {
	return &ProjectMonitoringRule{
		List: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectMonitoringRuleList()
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
		Events: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectMonitoringRuleEvents()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Events(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Create: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectMonitoringRuleCreate()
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
			params := request.NewProjectMonitoringRuleRead()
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
			params := request.NewProjectMonitoringRuleUpdate()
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
			params := request.NewProjectMonitoringRuleDelete()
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
		Firings: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectMonitoringRuleFirings()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Firings(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Evidence: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectMonitoringRuleEvidence()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Evidence(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		FileAction: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectMonitoringRuleFileAction()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.FileAction(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
	}
}

func (h ProjectMonitoringRule) MountRoutes(r chi.Router, middlewares ...func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(middlewares...)
		r.Get("/projects/{projectID}/monitoring-rules/", h.List)
		r.Get("/projects/{projectID}/monitoring-rules/events", h.Events)
		r.Post("/projects/{projectID}/monitoring-rules/", h.Create)
		r.Get("/projects/{projectID}/monitoring-rules/{projectMonitoringRuleID}", h.Read)
		r.Put("/projects/{projectID}/monitoring-rules/{projectMonitoringRuleID}", h.Update)
		r.Delete("/projects/{projectID}/monitoring-rules/{projectMonitoringRuleID}", h.Delete)
		r.Get("/projects/{projectID}/monitoring-rules/{projectMonitoringRuleID}/firings", h.Firings)
		r.Get("/projects/{projectID}/monitoring-rules/{projectMonitoringRuleID}/firings/{firingID}", h.Evidence)
		r.Post("/projects/{projectID}/monitoring-rules/{projectMonitoringRuleID}/actions/{actionID}/file", h.FileAction)
	})
}
