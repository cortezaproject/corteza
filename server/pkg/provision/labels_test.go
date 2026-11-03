package provision

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/system/types"
)

func TestLabelCatalogue(t *testing.T) {
	ctx := context.Background()
	id.Init(ctx)
	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	for _, k := range []string{"foo", "foo", "tier", "human/connection-id", "installedByProject", "gone"} {
		require.NoError(t, store.CreateLabel(ctx, s, &labelTypes.Label{Kind: "agent", ResourceID: id.Next(), Name: k}))
	}

	// An entry deleted by an admin is not brought back.
	require.NoError(t, store.CreateLabelDefinition(ctx, s, &types.LabelDefinition{
		ID: id.Next(), Key: "gone", Name: "Gone", DeletedAt: now(),
	}))

	run := func() map[string]*types.LabelDefinition {
		require.NoError(t, labelCatalogue(ctx, zap.NewNop(), s))
		dd, _, err := store.SearchLabelDefinitions(ctx, s, types.LabelDefinitionFilter{Deleted: filter.StateInclusive})
		require.NoError(t, err)
		out := make(map[string]*types.LabelDefinition)
		for _, d := range dd {
			out[d.Key] = d
		}
		return out
	}

	got := run()
	require.Len(t, got, 3)
	require.Equal(t, "gray", got["foo"].Color)
	require.Equal(t, "pi pi-tag", got["tier"].Icon)
	require.NotNil(t, got["gone"].DeletedAt)

	require.Len(t, run(), 3, "a second run adds nothing")
}
