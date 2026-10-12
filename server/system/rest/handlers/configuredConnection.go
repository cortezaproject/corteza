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
	ConfiguredConnectionAPI interface {
		List(context.Context, *request.ConfiguredConnectionList) (interface{}, error)
		Read(context.Context, *request.ConfiguredConnectionRead) (interface{}, error)
		Delete(context.Context, *request.ConfiguredConnectionDelete) (interface{}, error)
		Enable(context.Context, *request.ConfiguredConnectionEnable) (interface{}, error)
		Check(context.Context, *request.ConfiguredConnectionCheck) (interface{}, error)
		RefreshDiscovery(context.Context, *request.ConfiguredConnectionRefreshDiscovery) (interface{}, error)
		SheetColumns(context.Context, *request.ConfiguredConnectionSheetColumns) (interface{}, error)
		SheetTabs(context.Context, *request.ConfiguredConnectionSheetTabs) (interface{}, error)
		CalendarEvents(context.Context, *request.ConfiguredConnectionCalendarEvents) (interface{}, error)
	}

	// HTTP API interface
	ConfiguredConnection struct {
		List             func(http.ResponseWriter, *http.Request)
		Read             func(http.ResponseWriter, *http.Request)
		Delete           func(http.ResponseWriter, *http.Request)
		Enable           func(http.ResponseWriter, *http.Request)
		Check            func(http.ResponseWriter, *http.Request)
		RefreshDiscovery func(http.ResponseWriter, *http.Request)
		SheetColumns     func(http.ResponseWriter, *http.Request)
		SheetTabs        func(http.ResponseWriter, *http.Request)
		CalendarEvents   func(http.ResponseWriter, *http.Request)
	}
)

func NewConfiguredConnection(h ConfiguredConnectionAPI) *ConfiguredConnection {
	return &ConfiguredConnection{
		List: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewConfiguredConnectionList()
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
		Read: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewConfiguredConnectionRead()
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
			params := request.NewConfiguredConnectionDelete()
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
		Enable: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewConfiguredConnectionEnable()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Enable(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Check: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewConfiguredConnectionCheck()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Check(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		RefreshDiscovery: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewConfiguredConnectionRefreshDiscovery()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.RefreshDiscovery(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		SheetColumns: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewConfiguredConnectionSheetColumns()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.SheetColumns(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		SheetTabs: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewConfiguredConnectionSheetTabs()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.SheetTabs(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		CalendarEvents: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewConfiguredConnectionCalendarEvents()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.CalendarEvents(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
	}
}

func (h ConfiguredConnection) MountRoutes(r chi.Router, middlewares ...func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(middlewares...)
		r.Get("/configured-connections/", h.List)
		r.Get("/configured-connections/{connectionID}", h.Read)
		r.Delete("/configured-connections/{connectionID}", h.Delete)
		r.Post("/configured-connections/{connectionID}/enable", h.Enable)
		r.Post("/configured-connections/{connectionID}/check", h.Check)
		r.Post("/configured-connections/{connectionID}/refresh-discovery", h.RefreshDiscovery)
		r.Get("/configured-connections/{connectionID}/sheet-columns", h.SheetColumns)
		r.Get("/configured-connections/{connectionID}/sheet-tabs", h.SheetTabs)
		r.Get("/configured-connections/{connectionID}/calendar-events", h.CalendarEvents)
	})
}
