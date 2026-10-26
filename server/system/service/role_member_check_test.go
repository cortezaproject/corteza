package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/system/types"
)

// CheckMemberAdd answers as adding a member by hand would.
func TestRole_CheckMemberAdd(t *testing.T) {
	svc, _, s, ctx := newRoleTestService(t)

	open := seedTestRole(t, s, &types.Role{Handle: "open", Name: "Open"})
	closed := seedTestRole(t, s, &types.Role{Handle: "closed", Name: "Closed"})
	svc.services.closed[closed.Handle] = true

	require.NoError(t, svc.CheckMemberAdd(ctx, open.ID))
	require.ErrorIs(t, svc.CheckMemberAdd(ctx, closed.ID), RoleErrNotAllowedToManageMembers(), "a closed role")

	locked := seedTestRole(t, s, &types.Role{Handle: "locked", Name: "Locked"})
	for _, roleID := range a.GetIdentityFromContext(ctx).Roles() {
		require.NoError(t, svc.ac.(*accessControl).rbac.Grant(context.Background(), rbac.DenyRule(roleID, locked.RbacResource(), "members.manage")))
	}
	require.ErrorIs(t, svc.CheckMemberAdd(ctx, locked.ID), RoleErrNotAllowedToManageMembers(), "a role whose members the caller may not manage")
}
