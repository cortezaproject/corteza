package service

import (
	"context"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/system/types"
)

// Adding a member to a project's end-user role is logged against the project,
// naming the member and the role.
func TestRole_MemberAddIsLoggedOnItsProject(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	log := &recordingActionlog{}
	rsvc := &role{
		store:     s,
		ac:        permissiveRoleAccess{},
		actionlog: log,
		services: &roleServices{
			eventbus: quietEvents{},
			rbac:     &groupRoleRecorder{},
			user:     storeUsers{s: s},
			system:   map[string]bool{},
			closed:   map[string]bool{},
		},
	}

	p := seedRevisionProject(t, s, "role-member-log")
	r := seedRoleIn(t, s, p.ID, func(r *types.Role) { r.Name = "Readers" })
	u := seedRoleUser(t, s)

	require.NoError(t, rsvc.MemberAdd(context.Background(), r.ID, u.ID))
	require.NoError(t, rsvc.MemberRemove(context.Background(), r.ID, u.ID))

	require.Equal(t, []string{"memberAdd", "memberRemove"}, log.names())
	for _, a := range log.recorded {
		require.Equal(t, p.ID, a.ResourceRevisionID, a.Action)
		require.Contains(t, a.Description, u.Email)
		require.Equal(t, []any{strconv.FormatUint(u.ID, 10)}, a.Delta[0].New)
		require.Equal(t, []any{"Readers"}, a.Delta[1].New, "the role by its name")
	}
}

// Archiving a role, listing its members and adding or removing a user group
// are logged naming the role (and the group), with no placeholder left over.
func TestRole_ActionsAreLoggedByName(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	log := &recordingActionlog{}
	rsvc := &role{
		store:     s,
		ac:        permissiveRoleAccess{},
		actionlog: log,
		services: &roleServices{
			eventbus: quietEvents{},
			rbac:     &groupRoleRecorder{},
			user:     storeUsers{s: s},
			system:   map[string]bool{},
			closed:   map[string]bool{},
		},
	}

	r := seedRoleIn(t, s, 0, func(r *types.Role) { r.Handle = "readers" })
	g := seedRoleGroup(t, s)

	ctx := context.Background()
	_, err := rsvc.MemberList(ctx, r.ID)
	require.NoError(t, err)
	require.NoError(t, rsvc.MemberAddGroup(ctx, r.ID, g.ID))
	require.NoError(t, rsvc.MemberRemoveGroup(ctx, r.ID, g.ID))
	require.NoError(t, rsvc.Archive(ctx, r.ID))
	require.NoError(t, rsvc.Unarchive(ctx, r.ID))

	require.Equal(t, []string{"members", "memberAddGroup", "memberRemoveGroup", "archive", "unarchive"}, log.names())
	for _, a := range log.recorded {
		require.Contains(t, a.Description, "readers", a.Action)
		require.NotContains(t, a.Description, "{{", a.Action)
	}
	require.Contains(t, log.recorded[1].Description, strconv.FormatUint(g.ID, 10))
}
