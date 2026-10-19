package rest

import (
	"net/http"
	"strconv"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/go-chi/chi/v5"
)

// attributeToProject attributes what a request records in the action log to
// the project its route or query names.
func attributeToProject(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := chi.URLParam(r, "projectID")
		if raw == "" {
			raw = r.URL.Query().Get("projectID")
		}

		if projectID, _ := strconv.ParseUint(raw, 10, 64); projectID != 0 {
			r = r.WithContext(actionlog.WithProject(r.Context(), projectID))
		}

		next.ServeHTTP(w, r)
	})
}
