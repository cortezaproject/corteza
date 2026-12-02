package rest

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// grantAccess answers every check with yes, and grant with grants.
type grantAccess struct{ grants bool }

func (grantAccess) CanCreateConfiguredConnection(context.Context) bool { return true }
func (grantAccess) CanUpdateConfiguredConnection(context.Context, *types.ConfiguredConnection) bool {
	return true
}
func (grantAccess) CanDeleteConfiguredConnection(context.Context, *types.ConfiguredConnection) bool {
	return true
}
func (grantAccess) CanUpdateLabelDefinition(context.Context, *types.LabelDefinition) bool {
	return true
}
func (grantAccess) CanDeleteLabelDefinition(context.Context, *types.LabelDefinition) bool {
	return true
}
func (a grantAccess) CanGrant(context.Context) bool { return a.grants }

// A label and a configured connection say whether the person may set their
// own permissions.
func TestPayloadsCarryCanGrant(t *testing.T) {
	ctx := context.Background()
	for _, grants := range []bool{true, false} {
		label, err := (&LabelDefinition{ac: grantAccess{grants}}).makePayload(ctx, &types.LabelDefinition{ID: 1}, nil)
		require.NoError(t, err)
		require.Equal(t, grants, label.CanGrant)

		cc, err := ConfiguredConnection{ac: grantAccess{grants}}.makePayload(ctx, &types.ConfiguredConnection{ID: 1}, nil)
		require.NoError(t, err)
		require.Equal(t, grants, cc.CanGrant)
	}
}
