package rest

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/compose/types"
	"github.com/stretchr/testify/require"
)

type layoutGrantAccess struct{ grants bool }

func (layoutGrantAccess) CanUpdatePageLayout(context.Context, *types.PageLayout) bool { return true }
func (layoutGrantAccess) CanManageResourceTranslations(context.Context) bool          { return true }
func (a layoutGrantAccess) CanGrant(context.Context) bool                             { return a.grants }

// A page layout says whether the person may set its own permissions.
func TestPageLayoutPayloadCarriesCanGrant(t *testing.T) {
	for _, grants := range []bool{true, false} {
		p, err := (&PageLayout{ac: layoutGrantAccess{grants}}).makePayload(context.Background(), &types.PageLayout{ID: 1}, nil)
		require.NoError(t, err)
		require.Equal(t, grants, p.CanGrant)
	}
}
