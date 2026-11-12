package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// projectGroupFixture is a project chain (root and draft), the default group,
// an organisation group, and a user group of the chain.
type projectGroupFixture struct {
	root, draft             *types.Project
	def, org, group, sister *types.UserGroup
}

func seedProjectGroupFixture(t *testing.T, s store.Storer) projectGroupFixture {
	t.Helper()
	ctx := context.Background()

	f := projectGroupFixture{}
	f.root = &types.Project{ID: nextID(), Handle: fmt.Sprintf("pg-%d", nextID()), Status: types.ProjectStatusActive, CreatedAt: *now()}
	f.draft = &types.Project{ID: nextID(), ProjectID: f.root.ID, Revision: 1, Handle: f.root.Handle + "-rev1", Status: types.ProjectStatusDraft, CreatedAt: *now()}
	require.NoError(t, store.CreateProject(ctx, s, f.root, f.draft))

	f.def = seedUserGroupRow(t, s, false)
	f.org = seedUserGroupRow(t, s, false, f.def.ID)
	f.group = seedUserGroupRow(t, s, false, f.def.ID)
	f.sister = seedUserGroupRow(t, s, false, f.def.ID)
	for _, g := range []*types.UserGroup{f.group, f.sister} {
		g.ProjectID = f.root.ID
		require.NoError(t, store.UpdateUserGroup(ctx, s, g))
	}

	return f
}

func groupOf(t *testing.T, s store.Storer, userID uint64) uint64 {
	t.Helper()
	u, err := store.LookupUserByID(context.Background(), s, userID)
	require.NoError(t, err)
	return u.UserGroupID
}

// A person is in one group at a time, so a project's group takes only those
// who lose nothing by moving: people in the default group or in another of the
// project's groups. Anyone in an organisation group is refused.
func TestUserGroup_ProjectGroupTakesOnlyItsEndUsers(t *testing.T) {
	svc, spy, s, ctx := newUserGroupTestService(t)
	f := seedProjectGroupFixture(t, s)
	svc.services.defaultGroup = defaultGroupStub(f.def.ID)

	t.Run("from the default group", func(t *testing.T) {
		u := seedGroupMember(t, s, f.def.ID, false)
		require.NoError(t, svc.MemberAdd(ctx, f.group.ID, u.ID))
		require.Equal(t, f.group.ID, groupOf(t, s, u.ID))
	})

	t.Run("from another group of the project", func(t *testing.T) {
		u := seedGroupMember(t, s, f.sister.ID, false)
		require.NoError(t, svc.MemberAdd(ctx, f.group.ID, u.ID))
		require.Equal(t, f.group.ID, groupOf(t, s, u.ID))
	})

	t.Run("from an organisation group", func(t *testing.T) {
		u := seedGroupMember(t, s, f.org.ID, false)
		spy.calls = nil
		sameError(t, UserGroupErrMemberNotInProject(), svc.MemberAdd(ctx, f.group.ID, u.ID))
		require.Equal(t, f.org.ID, groupOf(t, s, u.ID), "they stay in their organisation group")
		require.Empty(t, spy.calls, "the org tree is left alone")
	})

	t.Run("from another project's group", func(t *testing.T) {
		other := seedUserGroupRow(t, s, false, f.def.ID)
		other.ProjectID = nextID()
		require.NoError(t, store.UpdateUserGroup(ctx, s, other))
		u := seedGroupMember(t, s, other.ID, false)
		sameError(t, UserGroupErrMemberNotInProject(), svc.MemberAdd(ctx, f.group.ID, u.ID))
	})

	t.Run("an organisation group takes anyone", func(t *testing.T) {
		u := seedGroupMember(t, s, f.group.ID, false)
		require.NoError(t, svc.MemberAdd(ctx, f.org.ID, u.ID))
		require.Equal(t, f.org.ID, groupOf(t, s, u.ID))
	})
}

// Leaving a project's group puts the person back in the default group; an
// organisation group's members are moved by adding them elsewhere instead.
func TestUserGroup_ProjectGroupMemberRemoveReturnsToDefault(t *testing.T) {
	svc, spy, s, ctx := newUserGroupTestService(t)
	f := seedProjectGroupFixture(t, s)
	svc.services.defaultGroup = defaultGroupStub(f.def.ID)

	u := seedGroupMember(t, s, f.group.ID, false)
	require.NoError(t, svc.MemberRemove(ctx, f.group.ID, u.ID))
	require.Equal(t, f.def.ID, groupOf(t, s, u.ID))
	require.Equal(t, []string{fmt.Sprintf("assign %d", f.def.ID)}, spy.calls)

	t.Run("someone not in the group is left where they are", func(t *testing.T) {
		v := seedGroupMember(t, s, f.sister.ID, false)
		require.NoError(t, svc.MemberRemove(ctx, f.group.ID, v.ID))
		require.Equal(t, f.sister.ID, groupOf(t, s, v.ID))
	})

	t.Run("not from an organisation group", func(t *testing.T) {
		v := seedGroupMember(t, s, f.org.ID, false)
		sameError(t, UserGroupErrNotProjectGroup(), svc.MemberRemove(ctx, f.org.ID, v.ID))
		require.Equal(t, f.org.ID, groupOf(t, s, v.ID))
	})

	t.Run("not without a default group", func(t *testing.T) {
		v := seedGroupMember(t, s, f.group.ID, false)
		svc.services.defaultGroup = defaultGroupStub(0)
		sameError(t, ProjectErrNoDefaultUserGroup(), svc.MemberRemove(ctx, f.group.ID, v.ID))
		require.Equal(t, f.group.ID, groupOf(t, s, v.ID))
	})
}

// A project's group lives on its chain's root and under the root user group:
// a group without a parent is taken for the root of the org tree.
func TestUserGroup_ProjectGroupIsPlacedOnTheChainRoot(t *testing.T) {
	svc, _, s, ctx := newUserGroupTestService(t)
	f := seedProjectGroupFixture(t, s)
	svc.services.rootUserGroup = id.MustNumID(f.def.ID)

	g := &types.UserGroup{ProjectID: f.draft.ID, Meta: &types.UserGroupMeta{Short: "Hiring team"}}
	svc.placeProjectGroup(ctx, g)
	require.Equal(t, f.root.ID, g.ProjectID)
	require.Equal(t, []types.UserGroupPath{{SelfID: f.def.ID}}, g.Config.Paths)

	t.Run("an organisation group is left as given", func(t *testing.T) {
		g := &types.UserGroup{}
		svc.placeProjectGroup(ctx, g)
		require.Zero(t, g.ProjectID)
		require.Nil(t, g.Config)
	})
}

// A project's group with members is not deleted; it is emptied first.
func TestUserGroup_ProjectGroupWithMembersIsNotDeleted(t *testing.T) {
	svc, _, s, ctx := newUserGroupTestService(t)
	f := seedProjectGroupFixture(t, s)
	svc.services.rootUserGroup = id.MustNumID(f.def.ID)

	seedGroupMember(t, s, f.group.ID, false)
	sameError(t, UserGroupErrHasMembers(), svc.DeleteByID(ctx, f.group.ID))

	g, err := store.LookupUserGroupByID(ctx, s, f.group.ID)
	require.NoError(t, err)
	require.Nil(t, g.DeletedAt)
}

// A project's role goes only to the project's own groups, and its members are
// listed with the users and the groups apart.
func TestRole_ProjectRoleTakesOnlyItsProjectsGroups(t *testing.T) {
	svc, _, s, ctx := newRoleTestService(t)
	svc.services.rbac = &orgTreeSpy{store: s}

	root := seedAgentProject(t, s, types.ProjectStatusDraft)
	r := seedRoleIn(t, s, root.ID)
	own := seedRoleGroup(t, s, root.ID)
	org := seedRoleGroup(t, s)
	user := seedRoleUser(t, s)

	require.NoError(t, svc.MemberAddGroup(ctx, r.ID, own.ID))
	sameError(t, RoleErrGroupNotInProject(), svc.MemberAddGroup(ctx, r.ID, org.ID))
	require.NoError(t, store.CreateRoleMember(ctx, s, &types.RoleMember{RoleID: r.ID, Resource: userResource(user.ID)}))

	users, groups, err := svc.MembersOf(ctx, types.RoleSet{r})
	require.NoError(t, err)
	require.Equal(t, []uint64{user.ID}, users[r.ID], "a group is not a user")
	require.Equal(t, []uint64{own.ID}, groups[r.ID])

	t.Run("an organisation role takes any group", func(t *testing.T) {
		plain := seedTestRole(t, s, &types.Role{Handle: fmt.Sprintf("plain%d", nextID()), Name: "Plain"})
		require.NoError(t, svc.MemberAddGroup(ctx, plain.ID, org.ID))
	})
}
