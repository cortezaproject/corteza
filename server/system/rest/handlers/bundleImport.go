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
	BundleImportAPI interface {
		Upload(context.Context, *request.BundleImportUpload) (interface{}, error)
		Plan(context.Context, *request.BundleImportPlan) (interface{}, error)
		Apply(context.Context, *request.BundleImportApply) (interface{}, error)
		Fetch(context.Context, *request.BundleImportFetch) (interface{}, error)
		Discard(context.Context, *request.BundleImportDiscard) (interface{}, error)
	}

	// HTTP API interface
	BundleImport struct {
		Upload  func(http.ResponseWriter, *http.Request)
		Plan    func(http.ResponseWriter, *http.Request)
		Apply   func(http.ResponseWriter, *http.Request)
		Fetch   func(http.ResponseWriter, *http.Request)
		Discard func(http.ResponseWriter, *http.Request)
	}
)

func NewBundleImport(h BundleImportAPI) *BundleImport {
	return &BundleImport{
		Upload: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewBundleImportUpload()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Upload(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Plan: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewBundleImportPlan()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Plan(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Apply: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewBundleImportApply()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Apply(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Fetch: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewBundleImportFetch()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Fetch(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Discard: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewBundleImportDiscard()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Discard(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
	}
}

func (h BundleImport) MountRoutes(r chi.Router, middlewares ...func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(middlewares...)
		r.Post("/import/", h.Upload)
		r.Post("/import/{sessionID}/plan", h.Plan)
		r.Post("/import/{sessionID}/apply", h.Apply)
		r.Post("/import/fetch", h.Fetch)
		r.Delete("/import/{sessionID}", h.Discard)
	})
}
