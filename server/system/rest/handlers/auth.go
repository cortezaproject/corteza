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
	AuthAPI interface {
		Impersonate(context.Context, *request.AuthImpersonate) (interface{}, error)
		ImpersonateEnd(context.Context, *request.AuthImpersonateEnd) (interface{}, error)
	}

	// HTTP API interface
	Auth struct {
		Impersonate    func(http.ResponseWriter, *http.Request)
		ImpersonateEnd func(http.ResponseWriter, *http.Request)
	}
)

func NewAuth(h AuthAPI) *Auth {
	return &Auth{
		Impersonate: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewAuthImpersonate()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Impersonate(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		ImpersonateEnd: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewAuthImpersonateEnd()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.ImpersonateEnd(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
	}
}

func (h Auth) MountRoutes(r chi.Router, middlewares ...func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(middlewares...)
		r.Post("/auth/impersonate", h.Impersonate)
		r.Post("/auth/impersonate/end", h.ImpersonateEnd)
	})
}
