package service

import (
	"context"
	"testing"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// The group a new user is placed in is marked as the default, read one at a
// time or in a list; the root above it is not.
func TestUserGroup_MarksTheGroupNewUsersArePlacedIn(t *testing.T) {
	svc, _, s, ctx := newUserGroupTestService(t)
	root := seedUserGroupRow(t, s, false)
	sub := seedUserGroupRow(t, s, false, root.ID)
	svc.services.defaultGroup = defaultGroupStub(sub.ID)

	grants := svc.ac.(*accessControl).rbac.(interface {
		Grant(ctx context.Context, rr ...*rbac.Rule) error
	})
	for _, r := range a.GetIdentityFromContext(ctx).Roles() {
		require.NoError(t, grants.Grant(ctx, rbac.AllowRule(r, types.ComponentRbacResource(), "user-groups.search")))
	}

	gg, _, err := svc.Search(ctx, types.UserGroupFilter{})
	require.NoError(t, err)

	marked := map[uint64]bool{}
	for _, g := range gg {
		marked[g.ID] = g.IsDefault
	}
	require.True(t, marked[sub.ID])
	require.False(t, marked[root.ID])

	g, err := svc.FindByID(ctx, sub.ID)
	require.NoError(t, err)
	require.True(t, g.IsDefault)

	g, err = svc.FindByID(ctx, root.ID)
	require.NoError(t, err)
	require.False(t, g.IsDefault)
}
