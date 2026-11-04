package rest

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/federation/rest/request"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/stretchr/testify/require"
)

func TestNodeMakeFilter_Deleted(t *testing.T) {
	for _, tc := range []struct {
		deleted uint
		want    filter.State
	}{
		{0, filter.StateExcluded},
		{1, filter.StateInclusive},
		{2, filter.StateExclusive},
	} {
		f, err := Node{}.makeFilter(context.Background(), &request.NodeSearch{Deleted: tc.deleted})
		require.NoError(t, err)
		require.Equal(t, tc.want, f.Deleted)
	}
}
