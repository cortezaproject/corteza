package auth

import (
	"testing"

	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

func TestWithAuthenticatedRoles(t *testing.T) {
	t.Cleanup(func() { SetSystemRoles(nil) })

	SetSystemRoles(types.RoleSet{
		{ID: 7, Handle: AuthenticatedRoleHandle},
		{ID: 8, Handle: AnonymousRoleHandle},
	})

	t.Run("adds the authenticated roles to the user's own", func(t *testing.T) {
		require.Equal(t, []uint64{2, 3, 7}, WithAuthenticatedRoles(2, 3))
	})

	t.Run("names each role once", func(t *testing.T) {
		require.Equal(t, []uint64{7, 2}, WithAuthenticatedRoles(7, 2, 2))
	})

	t.Run("a user with no roles of their own holds the authenticated ones", func(t *testing.T) {
		require.Equal(t, []uint64{7}, WithAuthenticatedRoles())
	})
}

func TestSetSystemRolesReplaces(t *testing.T) {
	t.Cleanup(func() { SetSystemRoles(nil) })

	SetSystemRoles(types.RoleSet{{ID: 7, Handle: AuthenticatedRoleHandle}})
	SetSystemRoles(types.RoleSet{{ID: 9, Handle: AuthenticatedRoleHandle}})

	require.Equal(t, []uint64{9}, AuthenticatedRoles().IDs())
}
