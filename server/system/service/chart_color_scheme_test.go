package service

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type schemeAccess struct {
	settings bool
	build    map[uint64]bool
}

func (a schemeAccess) CanManageSettings(context.Context) bool { return a.settings }
func (a schemeAccess) CanUpdateProject(context.Context, *types.Project) bool {
	return false
}
func (a schemeAccess) CanBuildInProject(_ context.Context, id uint64) bool { return a.build[id] }

type schemeSettings struct{ v *types.SettingValue }

func (s *schemeSettings) Get(context.Context, string, uint64) (*types.SettingValue, error) {
	return s.v, nil
}

func (s *schemeSettings) Set(_ context.Context, v *types.SettingValue) error {
	s.v = v
	return nil
}

// Projects 10 (a root) and 11 (its draft revision), and 20, another root.
func newTestChartColorScheme(t *testing.T, ac schemeAccess) *chartColorScheme {
	ctx := context.Background()
	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	for _, p := range []*types.Project{
		{ID: 10, Handle: "alpha"},
		{ID: 11, Handle: "alpha_v2", ProjectID: 10, Revision: 1},
		{ID: 20, Handle: "beta"},
	} {
		// The in-memory store outlives one test; the projects are the same in each.
		if _, err := store.LookupProjectByID(ctx, s, p.ID); err == nil {
			continue
		}
		require.NoError(t, store.CreateProject(ctx, s, p))
	}

	n := uint64(100)
	svc := ChartColorScheme(ac, s, &schemeSettings{})
	svc.nextID = func() uint64 { n++; return n }
	return svc
}

func ids(ss []types.ChartColorScheme) []string {
	out := []string{}
	for _, s := range ss {
		out = append(out, s.ID)
	}
	return out
}

func TestChartColorSchemeIsTiedToTheProjectRoot(t *testing.T) {
	ctx := context.Background()
	svc := newTestChartColorScheme(t, schemeAccess{settings: true, build: map[uint64]bool{10: true, 11: true}})

	shared, err := svc.Create(ctx, types.ChartColorScheme{Name: "Brand", Colors: []string{"#09344E", "#F28E2B"}})
	require.NoError(t, err)
	require.Equal(t, "custom-101", shared.ID)
	require.Zero(t, shared.ProjectID)

	// Made in the draft revision, it belongs to the root, so every revision sees it.
	own, err := svc.Create(ctx, types.ChartColorScheme{Name: " Alpha ", Colors: []string{"#abc"}, ProjectID: 11})
	require.NoError(t, err)
	require.Equal(t, uint64(10), own.ProjectID)
	require.Equal(t, "Alpha", own.Name)

	for _, pid := range []uint64{10, 11} {
		list, err := svc.List(ctx, ChartColorSchemeFilter{ProjectID: pid})
		require.NoError(t, err)
		require.Equal(t, []string{"custom-101", "custom-102"}, ids(list), "project %d", pid)
	}

	others, err := svc.List(ctx, ChartColorSchemeFilter{ProjectID: 20})
	require.NoError(t, err)
	require.Equal(t, []string{"custom-101"}, ids(others), "another project sees only the shared scheme")

	outside, err := svc.List(ctx, ChartColorSchemeFilter{})
	require.NoError(t, err)
	require.Equal(t, []string{"custom-101"}, ids(outside))
}

func TestChartColorSchemeWritesNeedTheRightPermission(t *testing.T) {
	ctx := context.Background()
	admin := newTestChartColorScheme(t, schemeAccess{settings: true, build: map[uint64]bool{10: true}})

	shared, err := admin.Create(ctx, types.ChartColorScheme{Name: "Brand", Colors: []string{"#09344E"}})
	require.NoError(t, err)
	own, err := admin.Create(ctx, types.ChartColorScheme{Name: "Alpha", Colors: []string{"#09344E"}, ProjectID: 10})
	require.NoError(t, err)

	// A builder of project 10 who does not manage settings.
	builder := &chartColorScheme{ac: schemeAccess{build: map[uint64]bool{10: true}}, store: admin.store, settings: admin.settings, nextID: admin.nextID}

	_, err = builder.Create(ctx, types.ChartColorScheme{Name: "Mine", Colors: []string{"#000"}})
	require.True(t, errors.IsUnauthorized(err), "a shared scheme needs settings management: %v", err)

	_, err = builder.Create(ctx, types.ChartColorScheme{Name: "Beta", Colors: []string{"#000"}, ProjectID: 20})
	require.True(t, errors.IsUnauthorized(err), "another project's scheme is refused: %v", err)

	_, err = builder.Update(ctx, types.ChartColorScheme{ID: shared.ID, Name: "Changed", Colors: []string{"#000"}})
	require.True(t, errors.IsUnauthorized(err), "a shared scheme cannot be changed by a builder: %v", err)

	updated, err := builder.Update(ctx, types.ChartColorScheme{ID: own.ID, Name: "Alpha 2", Colors: []string{"#111111"}, ProjectID: 20})
	require.NoError(t, err)
	require.Equal(t, uint64(10), updated.ProjectID, "an update keeps the project tie")

	require.NoError(t, builder.Delete(ctx, own.ID))
	_, err = builder.Find(ctx, own.ID)
	require.True(t, errors.IsNotFound(err))

	require.True(t, errors.IsUnauthorized(builder.Delete(ctx, shared.ID)))
}

func TestChartColorSchemeRefusesWhatCannotDraw(t *testing.T) {
	ctx := context.Background()
	svc := newTestChartColorScheme(t, schemeAccess{settings: true})

	for _, s := range []types.ChartColorScheme{
		{Name: "", Colors: []string{"#000"}},
		{Name: "No colours"},
		{Name: "Not hex", Colors: []string{"#000", "red"}},
	} {
		_, err := svc.Create(ctx, s)
		require.True(t, errors.IsInvalidData(err), "%+v: %v", s, err)
	}

	_, err := svc.Update(ctx, types.ChartColorScheme{ID: "custom-nope", Name: "x", Colors: []string{"#000"}})
	require.True(t, errors.IsNotFound(err))
}
