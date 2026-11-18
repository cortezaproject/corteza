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
	KnowledgeBaseAPI interface {
		List(context.Context, *request.KnowledgeBaseList) (interface{}, error)
		Create(context.Context, *request.KnowledgeBaseCreate) (interface{}, error)
		Read(context.Context, *request.KnowledgeBaseRead) (interface{}, error)
		Update(context.Context, *request.KnowledgeBaseUpdate) (interface{}, error)
		Delete(context.Context, *request.KnowledgeBaseDelete) (interface{}, error)
		Undelete(context.Context, *request.KnowledgeBaseUndelete) (interface{}, error)
		Sources(context.Context, *request.KnowledgeBaseSources) (interface{}, error)
		SourceUpload(context.Context, *request.KnowledgeBaseSourceUpload) (interface{}, error)
		SourceAddURL(context.Context, *request.KnowledgeBaseSourceAddURL) (interface{}, error)
		SourceRefresh(context.Context, *request.KnowledgeBaseSourceRefresh) (interface{}, error)
		SourceDelete(context.Context, *request.KnowledgeBaseSourceDelete) (interface{}, error)
		Search(context.Context, *request.KnowledgeBaseSearch) (interface{}, error)
	}

	// HTTP API interface
	KnowledgeBase struct {
		List          func(http.ResponseWriter, *http.Request)
		Create        func(http.ResponseWriter, *http.Request)
		Read          func(http.ResponseWriter, *http.Request)
		Update        func(http.ResponseWriter, *http.Request)
		Delete        func(http.ResponseWriter, *http.Request)
		Undelete      func(http.ResponseWriter, *http.Request)
		Sources       func(http.ResponseWriter, *http.Request)
		SourceUpload  func(http.ResponseWriter, *http.Request)
		SourceAddURL  func(http.ResponseWriter, *http.Request)
		SourceRefresh func(http.ResponseWriter, *http.Request)
		SourceDelete  func(http.ResponseWriter, *http.Request)
		Search        func(http.ResponseWriter, *http.Request)
	}
)

func NewKnowledgeBase(h KnowledgeBaseAPI) *KnowledgeBase {
	return &KnowledgeBase{
		List: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewKnowledgeBaseList()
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
			params := request.NewKnowledgeBaseCreate()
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
			params := request.NewKnowledgeBaseRead()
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
			params := request.NewKnowledgeBaseUpdate()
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
			params := request.NewKnowledgeBaseDelete()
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
			params := request.NewKnowledgeBaseUndelete()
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
		Sources: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewKnowledgeBaseSources()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Sources(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		SourceUpload: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewKnowledgeBaseSourceUpload()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.SourceUpload(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		SourceAddURL: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewKnowledgeBaseSourceAddURL()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.SourceAddURL(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		SourceRefresh: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewKnowledgeBaseSourceRefresh()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.SourceRefresh(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		SourceDelete: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewKnowledgeBaseSourceDelete()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.SourceDelete(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Search: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewKnowledgeBaseSearch()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Search(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
	}
}

func (h KnowledgeBase) MountRoutes(r chi.Router, middlewares ...func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(middlewares...)
		r.Get("/knowledge-bases/", h.List)
		r.Post("/knowledge-bases", h.Create)
		r.Get("/knowledge-bases/{knowledgeBaseID}", h.Read)
		r.Put("/knowledge-bases/{knowledgeBaseID}", h.Update)
		r.Delete("/knowledge-bases/{knowledgeBaseID}", h.Delete)
		r.Post("/knowledge-bases/{knowledgeBaseID}/undelete", h.Undelete)
		r.Get("/knowledge-bases/{knowledgeBaseID}/sources", h.Sources)
		r.Post("/knowledge-bases/{knowledgeBaseID}/sources/file", h.SourceUpload)
		r.Post("/knowledge-bases/{knowledgeBaseID}/sources/url", h.SourceAddURL)
		r.Post("/knowledge-bases/{knowledgeBaseID}/sources/{knowledgeSourceID}/refresh", h.SourceRefresh)
		r.Delete("/knowledge-bases/{knowledgeBaseID}/sources/{knowledgeSourceID}", h.SourceDelete)
		r.Get("/knowledge-bases/{knowledgeBaseID}/search", h.Search)
	})
}
