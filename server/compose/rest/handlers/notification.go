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
	"github.com/crusttech/human/server/compose/rest/request"
	"github.com/crusttech/human/server/pkg/api"
	"github.com/go-chi/chi/v5"
	"net/http"
)

type (
	// Internal API interface
	NotificationAPI interface {
		EmailSend(context.Context, *request.NotificationEmailSend) (interface{}, error)
		MentionNotify(context.Context, *request.NotificationMentionNotify) (interface{}, error)
		MentionUsers(context.Context, *request.NotificationMentionUsers) (interface{}, error)
	}

	// HTTP API interface
	Notification struct {
		EmailSend     func(http.ResponseWriter, *http.Request)
		MentionNotify func(http.ResponseWriter, *http.Request)
		MentionUsers  func(http.ResponseWriter, *http.Request)
	}
)

func NewNotification(h NotificationAPI) *Notification {
	return &Notification{
		EmailSend: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewNotificationEmailSend()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.EmailSend(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		MentionNotify: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewNotificationMentionNotify()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.MentionNotify(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		MentionUsers: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewNotificationMentionUsers()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.MentionUsers(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
	}
}

func (h Notification) MountRoutes(r chi.Router, middlewares ...func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(middlewares...)
		r.Post("/notification/email", h.EmailSend)
		r.Post("/notification/mention", h.MentionNotify)
		r.Get("/notification/mention/users", h.MentionUsers)
	})
}
