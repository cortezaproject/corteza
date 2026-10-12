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
	ApplicationAPI interface {
		List(context.Context, *request.ApplicationList) (interface{}, error)
		Create(context.Context, *request.ApplicationCreate) (interface{}, error)
		Update(context.Context, *request.ApplicationUpdate) (interface{}, error)
		SourceRead(context.Context, *request.ApplicationSourceRead) (interface{}, error)
		SourceSet(context.Context, *request.ApplicationSourceSet) (interface{}, error)
		Bridge(context.Context, *request.ApplicationBridge) (interface{}, error)
		PublicRead(context.Context, *request.ApplicationPublicRead) (interface{}, error)
		PublicCheck(context.Context, *request.ApplicationPublicCheck) (interface{}, error)
		PublicSet(context.Context, *request.ApplicationPublicSet) (interface{}, error)
		Link(context.Context, *request.ApplicationLink) (interface{}, error)
		Unlink(context.Context, *request.ApplicationUnlink) (interface{}, error)
		Upload(context.Context, *request.ApplicationUpload) (interface{}, error)
		FlagCreate(context.Context, *request.ApplicationFlagCreate) (interface{}, error)
		FlagDelete(context.Context, *request.ApplicationFlagDelete) (interface{}, error)
		Read(context.Context, *request.ApplicationRead) (interface{}, error)
		Delete(context.Context, *request.ApplicationDelete) (interface{}, error)
		Undelete(context.Context, *request.ApplicationUndelete) (interface{}, error)
		TriggerScript(context.Context, *request.ApplicationTriggerScript) (interface{}, error)
		Reorder(context.Context, *request.ApplicationReorder) (interface{}, error)
	}

	// HTTP API interface
	Application struct {
		List          func(http.ResponseWriter, *http.Request)
		Create        func(http.ResponseWriter, *http.Request)
		Update        func(http.ResponseWriter, *http.Request)
		SourceRead    func(http.ResponseWriter, *http.Request)
		SourceSet     func(http.ResponseWriter, *http.Request)
		Bridge        func(http.ResponseWriter, *http.Request)
		PublicRead    func(http.ResponseWriter, *http.Request)
		PublicCheck   func(http.ResponseWriter, *http.Request)
		PublicSet     func(http.ResponseWriter, *http.Request)
		Link          func(http.ResponseWriter, *http.Request)
		Unlink        func(http.ResponseWriter, *http.Request)
		Upload        func(http.ResponseWriter, *http.Request)
		FlagCreate    func(http.ResponseWriter, *http.Request)
		FlagDelete    func(http.ResponseWriter, *http.Request)
		Read          func(http.ResponseWriter, *http.Request)
		Delete        func(http.ResponseWriter, *http.Request)
		Undelete      func(http.ResponseWriter, *http.Request)
		TriggerScript func(http.ResponseWriter, *http.Request)
		Reorder       func(http.ResponseWriter, *http.Request)
	}
)

func NewApplication(h ApplicationAPI) *Application {
	return &Application{
		List: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewApplicationList()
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
			params := request.NewApplicationCreate()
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
			params := request.NewApplicationUpdate()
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
		SourceRead: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewApplicationSourceRead()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.SourceRead(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		SourceSet: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewApplicationSourceSet()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.SourceSet(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Bridge: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewApplicationBridge()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Bridge(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		PublicRead: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewApplicationPublicRead()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.PublicRead(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		PublicCheck: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewApplicationPublicCheck()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.PublicCheck(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		PublicSet: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewApplicationPublicSet()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.PublicSet(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Link: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewApplicationLink()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Link(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Unlink: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewApplicationUnlink()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Unlink(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Upload: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewApplicationUpload()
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
		FlagCreate: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewApplicationFlagCreate()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.FlagCreate(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		FlagDelete: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewApplicationFlagDelete()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.FlagDelete(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Read: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewApplicationRead()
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
			params := request.NewApplicationDelete()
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
			params := request.NewApplicationUndelete()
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
		TriggerScript: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewApplicationTriggerScript()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.TriggerScript(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Reorder: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewApplicationReorder()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Reorder(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
	}
}

func (h Application) MountRoutes(r chi.Router, middlewares ...func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(middlewares...)
		r.Get("/application/", h.List)
		r.Post("/application/", h.Create)
		r.Put("/application/{applicationID}", h.Update)
		r.Get("/application/{applicationID}/source", h.SourceRead)
		r.Put("/application/{applicationID}/source", h.SourceSet)
		r.Post("/application/bridge", h.Bridge)
		r.Get("/application/{applicationID}/public", h.PublicRead)
		r.Get("/application/{applicationID}/public/check", h.PublicCheck)
		r.Put("/application/{applicationID}/public", h.PublicSet)
		r.Post("/application/{applicationID}/project", h.Link)
		r.Delete("/application/{applicationID}/project", h.Unlink)
		r.Post("/application/upload", h.Upload)
		r.Post("/application/{applicationID}/flag/{ownedBy}/{flag}", h.FlagCreate)
		r.Delete("/application/{applicationID}/flag/{ownedBy}/{flag}", h.FlagDelete)
		r.Get("/application/{applicationID}", h.Read)
		r.Delete("/application/{applicationID}", h.Delete)
		r.Post("/application/{applicationID}/undelete", h.Undelete)
		r.Post("/application/{applicationID}/trigger", h.TriggerScript)
		r.Post("/application/reorder", h.Reorder)
	})
}
