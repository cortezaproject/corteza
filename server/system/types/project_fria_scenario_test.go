package types

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProjectFriaScenario_AiSystemLinks(t *testing.T) {
	none := &ProjectFriaScenario{ID: 1}
	one := &ProjectFriaScenario{ID: 2, Meta: ProjectFriaScenarioMeta{AiSystemIDs: []uint64{10}}}
	two := &ProjectFriaScenario{ID: 3, Meta: ProjectFriaScenarioMeta{AiSystemIDs: []uint64{10, 20}}}

	require.True(t, none.LinksAiSystem(30), "linked to none is considered against every system")
	require.True(t, two.LinksAiSystem(20))
	require.False(t, one.LinksAiSystem(20))

	require.Equal(t, []uint64{0, 10, 0}, []uint64{none.SoleAiSystemID(), one.SoleAiSystemID(), two.SoleAiSystemID()})

	set := ProjectFriaScenarioSet{none, one, two}
	ids := func(ss ProjectFriaScenarioSet) (out []uint64) {
		for _, s := range ss {
			out = append(out, s.ID)
		}
		return
	}
	require.Equal(t, []uint64{2, 3}, ids(set.LinkedTo(10)), "only the scenarios linked to it by name")
	require.Equal(t, []uint64{3}, ids(set.LinkedTo(20)))
	require.Equal(t, []uint64{1, 2, 3}, ids(set.LinkedTo(0)), "no filter keeps the set")
}
