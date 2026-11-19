package service

import (
	"context"
	"fmt"
	"strconv"
	"testing"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// authClientChain is a published project with a draft on top: each version
// has an end-user role of the same handle.
type authClientChain struct {
	root, draft         *types.Project
	liveRole, draftRole *types.Role
	endUser, member     uint64
	group, otherGroup   uint64
}

func seedAuthClientChain(t *testing.T, s store.Storer) authClientChain {
	t.Helper()
	ctx := context.Background()
	c := authClientChain{endUser: nextID(), member: nextID()}

	c.root = &types.Project{ID: nextID(), Handle: fmt.Sprintf("acl-%d", nextID()), Status: types.ProjectStatusActive, CreatedAt: *now()}
	c.draft = &types.Project{ID: nextID(), ProjectID: c.root.ID, Revision: 1, Handle: c.root.Handle + "-rev1", Status: types.ProjectStatusDraft, CreatedAt: *now()}
	require.NoError(t, store.CreateProject(ctx, s, c.root, c.draft))

	c.liveRole = &types.Role{ID: nextID(), ProjectID: c.root.ID, Handle: projectRoleHandle(c.root.ID, "customer"), Name: "Customer"}
	c.draftRole = &types.Role{ID: nextID(), ProjectID: c.draft.ID, Handle: projectRoleHandle(c.draft.ID, "customer"), Name: "Customer"}
	require.NoError(t, store.CreateRole(ctx, s, c.liveRole, c.draftRole))
	require.NoError(t, store.CreateRoleMember(ctx, s, &types.RoleMember{RoleID: c.liveRole.ID, Resource: types.UserResourceType + "/" + strconv.FormatUint(c.endUser, 10)}))
	require.NoError(t, store.CreateProjectMember(ctx, s, &types.ProjectMember{ID: nextID(), ProjectID: c.root.ID, UserID: c.member, Role: "owner", CreatedAt: *now()}))

	mk := func(projectID uint64) uint64 {
		g := &types.UserGroup{ID: nextID(), Handle: fmt.Sprintf("g-%d", nextID()), ProjectID: projectID, Meta: &types.UserGroupMeta{}, Config: &types.UserGroupConfig{}, CreatedAt: *now()}
		require.NoError(t, store.CreateUserGroup(ctx, s, g))
		return g.ID
	}
	c.group, c.otherGroup = mk(c.root.ID), mk(nextID())
	return c
}

func TestAuthClient_ProjectClientNamesOnlyTheProjects(t *testing.T) {
	var (
		ctx = context.Background()
		s   = newGuardStore(t)
		c   = seedAuthClientChain(t, s)
		svc = &authClient{store: s, services: &authClientServices{}}
		id  = func(v uint64) string { return strconv.FormatUint(v, 10) }
	)

	check := func(sec types.AuthClientSecurity) error {
		return svc.checkProject(ctx, &types.AuthClient{ProjectID: c.root.ID, Security: &sec})
	}

	require.NoError(t, check(types.AuthClientSecurity{
		PermittedRoles:  []string{id(c.liveRole.ID)},
		ForcedRoles:     []string{id(c.liveRole.ID)},
		UserGroup:       c.group,
		ImpersonateUser: c.endUser,
	}))
	require.NoError(t, check(types.AuthClientSecurity{ImpersonateUser: c.member}), "a project member")

	t.Run("an end-user holding the role through their group", func(t *testing.T) {
		u := &types.User{ID: nextID(), Email: fmt.Sprintf("g-%d@test.invalid", nextID()), UserGroupID: c.group, CreatedAt: *now()}
		require.NoError(t, store.CreateUser(ctx, s, u))
		require.NoError(t, store.CreateRoleMember(ctx, s, &types.RoleMember{RoleID: c.liveRole.ID, Resource: types.UserGroupResourceType + "/" + id(c.group)}))
		require.NoError(t, check(types.AuthClientSecurity{ImpersonateUser: u.ID}))
	})

	t.Run("an added end-user without a role", func(t *testing.T) {
		u := nextID()
		require.NoError(t, store.CreateProjectEndUser(ctx, s, &types.ProjectEndUser{ID: nextID(), ProjectID: c.root.ID, UserID: u, CreatedAt: *now()}))
		require.NoError(t, check(types.AuthClientSecurity{ImpersonateUser: u}))
	})

	require.ErrorIs(t, check(types.AuthClientSecurity{PermittedRoles: []string{id(c.draftRole.ID)}}), AuthClientErrRoleNotInProject(),
		"the draft's role while a live version exists")
	require.ErrorIs(t, check(types.AuthClientSecurity{ProhibitedRoles: []string{id(nextID())}}), AuthClientErrRoleNotInProject())
	require.ErrorIs(t, check(types.AuthClientSecurity{UserGroup: c.otherGroup}), AuthClientErrUserGroupNotInProject())
	require.ErrorIs(t, check(types.AuthClientSecurity{ImpersonateUser: nextID()}), AuthClientErrImpersonateUserNotInProject())

	t.Run("a client outside a project is not scoped", func(t *testing.T) {
		require.NoError(t, svc.checkProject(ctx, &types.AuthClient{Security: &types.AuthClientSecurity{UserGroup: c.otherGroup}}))
	})
}

func TestAuthClient_PublishRepointsProjectClientRoles(t *testing.T) {
	var (
		ctx  = context.Background()
		s    = newGuardStore(t)
		c    = seedAuthClientChain(t, s)
		gone = &types.Role{ID: nextID(), ProjectID: c.root.ID, Handle: projectRoleHandle(c.root.ID, "retired"), Name: "Retired"}
		id   = func(v uint64) string { return strconv.FormatUint(v, 10) }
	)
	require.NoError(t, store.CreateRole(ctx, s, gone))

	project := &types.AuthClient{ID: nextID(), ProjectID: c.root.ID, Meta: &types.AuthClientMeta{Name: "form"}, CreatedAt: *now(), Security: &types.AuthClientSecurity{
		PermittedRoles: []string{id(c.liveRole.ID), id(gone.ID)},
		ForcedRoles:    []string{id(c.liveRole.ID)},
	}}
	other := &types.AuthClient{ID: nextID(), Meta: &types.AuthClientMeta{Name: "platform"}, CreatedAt: *now(), Security: &types.AuthClientSecurity{
		PermittedRoles: []string{id(c.liveRole.ID)},
	}}
	require.NoError(t, store.CreateAuthClient(ctx, s, project, other))

	require.NoError(t, repointAuthClientRoles(ctx, s, c.root.ID, c.root.ID, c.draft.ID))

	got, err := store.LookupAuthClientByID(ctx, s, project.ID)
	require.NoError(t, err)
	require.Equal(t, []string{id(c.draftRole.ID), id(gone.ID)}, got.Security.PermittedRoles,
		"the role with a counterpart moves; the one without stays and admits nobody")
	require.Equal(t, []string{id(c.draftRole.ID)}, got.Security.ForcedRoles)

	got, err = store.LookupAuthClientByID(ctx, s, other.ID)
	require.NoError(t, err)
	require.Equal(t, []string{id(c.liveRole.ID)}, got.Security.PermittedRoles, "a client outside the chain")
}

// projectReader may not search clients platform-wide, and reads one project.
type projectReader struct {
	clientEditor
	reads uint64
}

func (projectReader) CanSearchAuthClients(context.Context) bool { return false }
func (r projectReader) CanReadInProject(_ context.Context, id uint64) bool {
	return id == r.reads
}

func TestAuthClient_ProjectReadersListItsClients(t *testing.T) {
	var (
		ctx = context.Background()
		s   = newGuardStore(t)
		c   = seedAuthClientChain(t, s)
		svc = &authClient{store: s, ac: projectReader{reads: c.root.ID}, actionlog: actionlog.NewService(s, zap.NewNop(), zap.NewNop(), actionlog.MakeDisabledPolicy()), services: &authClientServices{}}
	)
	require.NoError(t, store.CreateAuthClient(ctx, s,
		&types.AuthClient{ID: nextID(), ProjectID: c.root.ID, Meta: &types.AuthClientMeta{Name: "form"}, Secret: "s", CreatedAt: *now()},
		&types.AuthClient{ID: nextID(), Meta: &types.AuthClientMeta{Name: "platform"}, CreatedAt: *now()},
	))

	set, _, err := svc.Search(ctx, types.AuthClientFilter{ProjectID: c.draft.ID})
	require.NoError(t, err, "a version of the project they read")
	require.Len(t, set, 1)
	require.Empty(t, set[0].Secret)

	_, _, err = svc.Search(ctx, types.AuthClientFilter{})
	require.ErrorIs(t, err, AuthClientErrNotAllowedToSearch(), "every client")
	_, _, err = svc.Search(ctx, types.AuthClientFilter{ProjectID: nextID()})
	require.ErrorIs(t, err, AuthClientErrNotAllowedToSearch(), "a project they do not read")
}
