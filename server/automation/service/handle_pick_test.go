package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPickByHandle(t *testing.T) {
	type res struct{ id, project uint64 }
	projectOf := func(r res) uint64 { return r.project }

	for _, tc := range []struct {
		name       string
		set        []res
		project    uint64
		want       uint64
		candidates int
	}{
		{"own project first", []res{{1, 0}, {2, 7}, {3, 8}}, 8, 3, 1},
		{"then outside any project", []res{{1, 0}, {2, 7}}, 8, 1, 1},
		{"outside a project, only outside ones", []res{{1, 0}, {2, 7}}, 0, 1, 1},
		{"another project's needs its ID", []res{{2, 7}}, 0, 0, 0},
		{"another project's needs its ID from a project", []res{{2, 7}}, 8, 0, 0},
		{"ambiguous in the project", []res{{2, 8}, {3, 8}}, 8, 3, 2},
		{"none", nil, 8, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, n := PickByHandle(tc.set, projectOf, tc.project)
			require.Equal(t, tc.candidates, n)
			if n == 1 {
				require.Equal(t, tc.want, got.id)
			}
		})
	}
}
