package publicapp

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/id"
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

// A public link runs as its run-as user only while that user can sign in: a
// visitor of one whose user is suspended, deleted or gone finds the app
// unavailable.
func TestResolveRefusesAnInvalidRunAs(t *testing.T) {
	ctx := context.Background()
	id.Init(ctx)
	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))
	auth.SetSystemUsers(types.UserSet{{ID: id.Next(), Handle: auth.ServiceUserHandle}}, types.RoleSet{{ID: id.Next(), Handle: auth.BypassRoleHandle}})

	at := time.Now()
	user := func(change func(*types.User)) uint64 {
		u := &types.User{ID: id.Next(), CreatedAt: at}
		u.Handle, u.Email = fmt.Sprintf("u%d", u.ID), fmt.Sprintf("%d@test.local", u.ID)
		change(u)
		require.NoError(t, store.CreateUser(ctx, s, u))
		return u.ID
	}
	app := func(runAs uint64) string {
		a := &types.Application{
			ID:        id.Next(),
			Name:      "public",
			Enabled:   true,
			Unify:     &types.ApplicationUnify{Kind: "custom"},
			Public:    &types.ApplicationPublic{Enabled: true, RunAs: runAs},
			PublicKey: fmt.Sprintf("key%d", runAs),
			CreatedAt: at,
		}
		require.NoError(t, store.CreateApplication(ctx, s, a))
		return a.PublicKey
	}
	resolve := func(key string) (context.Context, error) {
		rc := chi.NewRouteContext()
		rc.URLParams.Add("key", key)
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r = r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rc))
		_, asRunAs, err := New(s).resolve(r)
		return asRunAs, err
	}

	valid := user(func(*types.User) {})
	asRunAs, err := resolve(app(valid))
	require.NoError(t, err)
	require.Equal(t, valid, auth.GetIdentityFromContext(asRunAs).Identity())

	for name, runAs := range map[string]uint64{
		"suspended":     user(func(u *types.User) { u.SuspendedAt = &at }),
		"deleted":       user(func(u *types.User) { u.DeletedAt = &at }),
		"never existed": id.Next(),
	} {
		_, err := resolve(app(runAs))
		require.ErrorIs(t, err, errUnavailable, name)
	}
}
