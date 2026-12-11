package publicapp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/system/types"
)

// A public link of an archived project version answers like an unknown key.
func TestPublicLinkClosesWithItsArchivedProject(t *testing.T) {
	ctx := context.Background()
	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	runAs := &types.User{ID: 91001, Email: "run-as@example.test", Handle: "run_as_91001", CreatedAt: time.Now()}
	require.NoError(t, store.CreateUser(ctx, s, runAs))

	project := &types.Project{ID: 91002, Handle: "public_link_archive", Status: types.ProjectStatusActive}
	require.NoError(t, store.CreateProject(ctx, s, project))

	require.NoError(t, store.CreateApplication(ctx, s, &types.Application{
		ID:        91003,
		ProjectID: project.ID,
		Name:      "Board",
		Enabled:   true,
		CreatedAt: time.Now(),
		Unify:     &types.ApplicationUnify{Kind: "custom"},
		Source:    "<p>app</p>",
		Public:    &types.ApplicationPublic{Enabled: true, RunAs: runAs.ID},
		PublicKey: "archive-test-link",
	}))

	r := chi.NewRouter()
	New(s).MountRoutes(r)
	get := func() int {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/public/v1/apps/archive-test-link/source", nil))
		return rec.Code
	}

	require.Equal(t, http.StatusOK, get(), "the link is open while the project is")

	at := time.Now()
	project.ArchivedAt = &at
	require.NoError(t, store.UpdateProject(ctx, s, project))
	require.Equal(t, http.StatusNotFound, get(), "an archived project's link is closed")

	project.ArchivedAt, project.DeletedAt = nil, &at
	require.NoError(t, store.UpdateProject(ctx, s, project))
	require.Equal(t, http.StatusNotFound, get(), "a deleted project's link is closed")
}
