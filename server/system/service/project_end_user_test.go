package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

type (
	// storeUserCreator writes the user straight to the store, as a caller
	// holding user.create would.
	storeUserCreator struct {
		s       store.Storer
		created []*types.User
		deny    bool
	}

	// recordingMemberAdder records the end-user roles a user is given.
	recordingMemberAdder struct {
		added map[uint64][]uint64
	}

	fixedUserGroup uint64

	// noRoleMembersAccess may read projects but manage no role's members.
	noRoleMembersAccess struct{ permissiveProjectAccess }
)

func (c *storeUserCreator) Create(ctx context.Context, u *types.User) (*types.User, error) {
	if c.deny {
		return nil, UserErrNotAllowedToCreate()
	}
	u.ID = nextID()
	u.CreatedAt = *now()
	if err := store.CreateUser(ctx, c.s, u); err != nil {
		return nil, err
	}
	c.created = append(c.created, u)
	return u, nil
}

func (m *recordingMemberAdder) MemberAdd(_ context.Context, roleID, userID uint64) error {
	m.added[userID] = append(m.added[userID], roleID)
	return nil
}

func (g fixedUserGroup) DefaultUserGroupID(context.Context) (uint64, error) { return uint64(g), nil }

func (noRoleMembersAccess) CanManageMembersOnRole(context.Context, *types.Role) bool    { return false }
func (noRoleMembersAccess) CanEditChainSection(context.Context, uint64, ...string) bool { return false }

// TL;DR: an admin records on an end-user's behalf that they accepted the
// current privacy notice version, with a note, on the chain root from any
// version; recording again keeps the first record, unsetting withdraws it,
// nothing can be recorded while no version is published, and only someone who
// may manage the version's end-user role members records at all.
func TestProject_PrivacyNotices(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := asUser(4242)

	root := seedAgentProject(t, s, types.ProjectStatusDeprecated)
	live := seedAgentProject(t, s, types.ProjectStatusActive)
	live.ProjectID = root.ID
	require.NoError(t, store.UpdateProject(ctx, s, live))
	seedRoleIn(t, s, live.ID)

	u := seedRoleUser(t, s)

	t.Run("nothing to record while no version is published", func(t *testing.T) {
		_, err := svc.SetPrivacyNotice(ctx, live.ID, u.ID, true, "")
		require.ErrorContains(t, err, "no published privacy notice")
	})

	v1 := publishNotice(t, svc, ctx, live.ID, "v1 text")

	t.Run("recording on a version lands on the chain root, against the current version", func(t *testing.T) {
		n, err := svc.SetPrivacyNotice(ctx, live.ID, u.ID, true, "  signed paper copy ")
		require.NoError(t, err)
		require.Equal(t, root.ID, n.ProjectID)
		require.Equal(t, v1.ID, n.VersionID)
		require.NotNil(t, n.AcceptedAt)
		require.Equal(t, uint64(4242), n.RecordedBy)
		require.Equal(t, types.PrivacyNoticeMethodRecorded, n.Method)
		require.Equal(t, "signed paper copy", n.Note)

		for _, p := range []*types.Project{root, live} {
			set, err := svc.ListPrivacyNotices(ctx, p.ID)
			require.NoError(t, err)
			require.Len(t, set, 1)
			require.Equal(t, u.ID, set[0].UserID)
		}
	})

	t.Run("recording again keeps the first record", func(t *testing.T) {
		before, err := store.LookupProjectPrivacyNoticeByProjectIDUserIDVersionID(ctx, s, root.ID, u.ID, v1.ID)
		require.NoError(t, err)

		_, err = svc.SetPrivacyNotice(asUser(7), live.ID, u.ID, true, "other")
		require.NoError(t, err)

		after, err := store.LookupProjectPrivacyNoticeByProjectIDUserIDVersionID(ctx, s, root.ID, u.ID, v1.ID)
		require.NoError(t, err)
		require.True(t, before.AcceptedAt.Equal(*after.AcceptedAt))
		require.Equal(t, uint64(4242), after.RecordedBy)
		require.Equal(t, "signed paper copy", after.Note)
	})

	t.Run("unsetting withdraws the acceptance of the current version", func(t *testing.T) {
		n, err := svc.SetPrivacyNotice(ctx, live.ID, u.ID, false, "")
		require.NoError(t, err)
		require.Nil(t, n)

		set, err := svc.ListPrivacyNotices(ctx, live.ID)
		require.NoError(t, err)
		require.Empty(t, set)
	})

	t.Run("an unknown user is refused", func(t *testing.T) {
		_, err := svc.SetPrivacyNotice(ctx, live.ID, nextID(), true, "")
		require.Error(t, err)
	})

	t.Run("someone who may manage no end-user role's members is refused", func(t *testing.T) {
		denied := &project{store: s, ac: noRoleMembersAccess{}, services: svc.services}
		_, err := denied.SetPrivacyNotice(ctx, live.ID, u.ID, true, "")
		require.ErrorContains(t, err, "not allowed to manage")

		_, err = store.LookupProjectPrivacyNoticeByProjectIDUserIDVersionID(ctx, s, root.ID, u.ID, v1.ID)
		require.EqualError(t, err, store.ErrNotFound.Error(), "the refused write did not land")
	})

	t.Run("someone who may not read the project is refused", func(t *testing.T) {
		denied := &project{store: s, ac: denyingProjectAccess{}, services: svc.services}
		_, err := denied.ListPrivacyNotices(ctx, live.ID)
		require.Error(t, err)
		_, err = denied.SetPrivacyNotice(ctx, live.ID, u.ID, true, "")
		require.Error(t, err)
	})
}

// TL;DR: a new end-user is a platform user in the default user group for new
// users, given the version's end-user roles and, when accepted, a privacy
// notice record; nothing is created when a role is not the version's own,
// none is given, or no default group exists.
func TestProject_CreateEndUser(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := asUser(4242)

	p := seedAgentProject(t, s, types.ProjectStatusActive)
	r1, r2 := seedRoleIn(t, s, p.ID), seedRoleIn(t, s, p.ID)
	other := seedAgentProject(t, s, types.ProjectStatusDraft)
	foreign := seedRoleIn(t, s, other.ID)

	group := seedRoleGroup(t, s)

	setup := func(groupID uint64) (*storeUserCreator, *recordingMemberAdder) {
		users := &storeUserCreator{s: s}
		roles := &recordingMemberAdder{added: map[uint64][]uint64{}}
		svc.services.users, svc.services.roles, svc.services.userGroups = users, roles, fixedUserGroup(groupID)
		return users, roles
	}

	t.Run("with no notice published, acceptance records nothing", func(t *testing.T) {
		setup(group.ID)
		u, err := svc.CreateEndUser(ctx, p.ID, "Cy", "cy@example.com", []uint64{r1.ID}, true)
		require.NoError(t, err)
		set, _, err := store.SearchProjectPrivacyNotices(ctx, s, types.ProjectPrivacyNoticeFilter{ProjectID: p.ID, UserID: u.ID})
		require.NoError(t, err)
		require.Empty(t, set)
	})

	v1 := publishNotice(t, svc, ctx, p.ID, "v1 text")

	t.Run("lands in the default group, holding the roles, with the current notice recorded", func(t *testing.T) {
		users, roles := setup(group.ID)
		u, err := svc.CreateEndUser(ctx, p.ID, "Ada Lovelace", "ada@example.com", []uint64{r1.ID, r2.ID}, true)
		require.NoError(t, err)
		require.Len(t, users.created, 1)
		require.Equal(t, group.ID, u.UserGroupID)
		require.Equal(t, "Ada Lovelace", u.Name)
		require.Equal(t, []uint64{r1.ID, r2.ID}, roles.added[u.ID])

		n, err := store.LookupProjectPrivacyNoticeByProjectIDUserIDVersionID(ctx, s, p.ID, u.ID, v1.ID)
		require.NoError(t, err)
		require.NotNil(t, n.AcceptedAt)
		require.Equal(t, types.PrivacyNoticeMethodRecorded, n.Method)
	})

	t.Run("without acceptance no notice is recorded", func(t *testing.T) {
		setup(group.ID)
		u, err := svc.CreateEndUser(ctx, p.ID, "Bob", "bob@example.com", []uint64{r1.ID}, false)
		require.NoError(t, err)
		_, err = store.LookupProjectPrivacyNoticeByProjectIDUserIDVersionID(ctx, s, p.ID, u.ID, v1.ID)
		require.EqualError(t, err, store.ErrNotFound.Error())
	})

	refusals := []struct {
		name    string
		groupID uint64
		roles   []uint64
		want    string
	}{
		{"no roles", group.ID, nil, "at least one end-user role"},
		{"another project's role", group.ID, []uint64{r1.ID, foreign.ID}, "not a role of this project version"},
		{"an unknown role", group.ID, []uint64{nextID()}, "not a role of this project version"},
		{"no default user group", 0, []uint64{r1.ID}, "no default user group"},
	}
	for _, c := range refusals {
		t.Run(c.name+" creates nobody", func(t *testing.T) {
			users, roles := setup(c.groupID)
			_, err := svc.CreateEndUser(ctx, p.ID, "Nobody", "nobody@example.com", c.roles, true)
			require.ErrorContains(t, err, c.want)
			require.Empty(t, users.created)
			require.Empty(t, roles.added)
		})
	}

	t.Run("without user.create the user service refuses", func(t *testing.T) {
		users, roles := setup(group.ID)
		users.deny = true
		_, err := svc.CreateEndUser(ctx, p.ID, "Eve", "eve@example.com", []uint64{r1.ID}, false)
		require.ErrorContains(t, err, "not allowed to create users")
		require.Empty(t, roles.added)
	})

	t.Run("without managing the roles' members nobody is created", func(t *testing.T) {
		users, _ := setup(group.ID)
		denied := &project{store: s, ac: noRoleMembersAccess{}, services: svc.services}
		_, err := denied.CreateEndUser(ctx, p.ID, "Mallory", "mallory@example.com", []uint64{r1.ID}, false)
		require.ErrorContains(t, err, "not allowed to manage")
		require.Empty(t, users.created)
	})
}

// TL;DR: the default group for new users is the one the default auth client
// signs people up into, else the configured sub-group, else the configured
// root group; a deleted group is skipped and none yields 0.
func TestAuthClient_DefaultUserGroupID(t *testing.T) {
	ctx, s := newScenarioTestStore(t)

	mkGroup := func(handle string) *types.UserGroup {
		g := &types.UserGroup{ID: nextID(), Handle: handle, Meta: &types.UserGroupMeta{}, Config: &types.UserGroupConfig{}, CreatedAt: *now()}
		require.NoError(t, store.CreateUserGroup(ctx, s, g))
		return g
	}

	run := func(opt options.AuthOpt) uint64 {
		svc := &authClient{store: s, services: &authClientServices{opt: opt}}
		got, err := svc.DefaultUserGroupID(ctx)
		require.NoError(t, err)
		return got
	}

	n := nextID()
	sub, root, signup := mkGroup(fmt.Sprintf("sub-%d", n)), mkGroup(fmt.Sprintf("root-%d", n)), mkGroup(fmt.Sprintf("signup-%d", n))
	opt := options.AuthOpt{DefaultClient: fmt.Sprintf("client-%d", n), DefaultSubUserGroup: sub.Handle, DefaultUserGroup: root.Handle}

	t.Run("no default client: the sub-group", func(t *testing.T) {
		require.Equal(t, sub.ID, run(opt))
	})

	client := &types.AuthClient{
		ID:        nextID(),
		Handle:    opt.DefaultClient,
		Meta:      &types.AuthClientMeta{Name: "web"},
		Security:  &types.AuthClientSecurity{UserGroup: signup.ID},
		CreatedAt: *now(),
	}
	require.NoError(t, store.CreateAuthClient(ctx, s, client))

	t.Run("the default client's sign-up group", func(t *testing.T) {
		require.Equal(t, signup.ID, run(opt))
	})

	t.Run("a deleted sign-up group falls back to the sub-group", func(t *testing.T) {
		signup.DeletedAt = now()
		require.NoError(t, store.UpdateUserGroup(ctx, s, signup))
		require.Equal(t, sub.ID, run(opt))
	})

	t.Run("no sub-group: the root group", func(t *testing.T) {
		require.Equal(t, root.ID, run(options.AuthOpt{DefaultClient: opt.DefaultClient, DefaultSubUserGroup: "missing", DefaultUserGroup: root.Handle}))
	})

	t.Run("none configured: 0", func(t *testing.T) {
		require.Zero(t, run(options.AuthOpt{DefaultClient: opt.DefaultClient, DefaultSubUserGroup: "missing", DefaultUserGroup: "absent"}))
	})
}
