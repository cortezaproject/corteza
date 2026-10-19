package rest

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
)

func TestAttributeToProject(t *testing.T) {
	var got uint64
	r := chi.NewRouter()
	r.Group(func(r chi.Router) {
		r.Use(attributeToProject)
		r.Get("/projects/{projectID}/tasks", func(_ http.ResponseWriter, r *http.Request) {
			got = actionlog.ProjectFromContext(r.Context())
		})
		r.Get("/tasks", func(_ http.ResponseWriter, r *http.Request) {
			got = actionlog.ProjectFromContext(r.Context())
		})
	})

	for path, want := range map[string]uint64{
		"/projects/42/tasks":   42,
		"/tasks?projectID=7":   7,
		"/tasks":               0,
		"/projects/nope/tasks": 0,
	} {
		got = 99
		r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))
		require.Equal(t, want, got, path)
	}
}
