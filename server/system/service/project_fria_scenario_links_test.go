package service

import (
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// A scenario links to any of its version's own AI systems, each once, and
// to none; another project's system is refused.
func TestProjectFriaScenario_CheckAiSystems(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	_, rev := seedRevisionChain(t, s)
	_, other := seedRevisionChain(t, s)

	sysA := &types.ProjectAiSystem{ID: nextID(), ProjectID: rev.ID, CreatedAt: time.Now()}
	sysB := &types.ProjectAiSystem{ID: nextID(), ProjectID: rev.ID, CreatedAt: time.Now()}
	foreign := &types.ProjectAiSystem{ID: nextID(), ProjectID: other.ID, CreatedAt: time.Now()}
	for _, sys := range []*types.ProjectAiSystem{sysA, sysB, foreign} {
		require.NoError(t, store.CreateProjectAiSystem(ctx, s, sys))
	}

	svc := &projectFriaScenario{store: s}

	got, err := svc.checkAiSystems(ctx, rev.ID, id.Uint64s{sysA.ID, sysB.ID, sysA.ID})
	require.NoError(t, err)
	require.Equal(t, id.Uint64s{sysA.ID, sysB.ID}, got, "both, the repeat dropped")

	got, err = svc.checkAiSystems(ctx, rev.ID, id.Uint64s{})
	require.NoError(t, err)
	require.Nil(t, got, "none links it to every system")

	_, err = svc.checkAiSystems(ctx, rev.ID, id.Uint64s{sysA.ID, foreign.ID})
	require.Error(t, err, "another project's system")
	_, err = svc.checkAiSystems(ctx, rev.ID, id.Uint64s{nextID()})
	require.Error(t, err, "a system that does not exist")
}

// A deleted AI system leaves the scenarios it was linked to; one linked to
// it alone is then linked to none.
func TestProjectFriaScenario_UnlinkAiSystem(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	_, rev := seedRevisionChain(t, s)

	a, b := nextID(), nextID()
	both := &types.ProjectFriaScenario{ID: nextID(), ProjectID: rev.ID, Meta: types.ProjectFriaScenarioMeta{AiSystemIDs: []uint64{a, b}}, CreatedAt: time.Now()}
	alone := &types.ProjectFriaScenario{ID: nextID(), ProjectID: rev.ID, Meta: types.ProjectFriaScenarioMeta{AiSystemIDs: []uint64{a}}, CreatedAt: time.Now()}
	for _, scn := range []*types.ProjectFriaScenario{both, alone} {
		require.NoError(t, store.CreateProjectFriaScenario(ctx, s, scn))
	}

	require.NoError(t, unlinkAiSystem(ctx, s, rev.ID, a))

	got, err := store.LookupProjectFriaScenarioByID(ctx, s, both.ID)
	require.NoError(t, err)
	require.Equal(t, []uint64{b}, []uint64(got.Meta.AiSystemIDs))
	got, err = store.LookupProjectFriaScenarioByID(ctx, s, alone.ID)
	require.NoError(t, err)
	require.Empty(t, got.Meta.AiSystemIDs)
}

// A rule-filed request takes its scenario's system only when the scenario is
// linked to exactly one.
func TestProjectRequest_RuleScenarioSystem(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	_, rev := seedRevisionChain(t, s)

	sysA := &types.ProjectAiSystem{ID: nextID(), ProjectID: rev.ID, CreatedAt: time.Now()}
	sysB := &types.ProjectAiSystem{ID: nextID(), ProjectID: rev.ID, CreatedAt: time.Now()}
	require.NoError(t, store.CreateProjectAiSystem(ctx, s, sysA))
	require.NoError(t, store.CreateProjectAiSystem(ctx, s, sysB))

	scenario := func(ids ...uint64) uint64 {
		scn := &types.ProjectFriaScenario{ID: nextID(), ProjectID: rev.ID, Meta: types.ProjectFriaScenarioMeta{AiSystemIDs: ids}, CreatedAt: time.Now()}
		require.NoError(t, store.CreateProjectFriaScenario(ctx, s, scn))
		return scn.ID
	}

	svc := &projectRequest{store: s}
	for _, c := range []struct {
		name string
		ids  []uint64
		want uint64
	}{
		{"one system", []uint64{sysA.ID}, sysA.ID},
		{"two systems", []uint64{sysA.ID, sysB.ID}, 0},
		{"none", nil, 0},
	} {
		scnID := scenario(c.ids...)
		gotScn, gotSys, err := svc.ruleScenario(ctx, rev, scnID)
		require.NoError(t, err, c.name)
		require.Equal(t, []uint64{scnID, c.want}, []uint64{gotScn, gotSys}, c.name)
	}
}
