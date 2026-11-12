package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

type (
	permissiveRoleAccess struct{}

	// quietEvents answers every role event and dispatches nothing.
	quietEvents struct{}

	// noopRoleRules stands in for the RBAC rule service.
	noopRoleRules struct{}

	// storeUsers reads users straight from the store.
	storeUsers struct {
		UserService
		s store.Storer
	}
)

func (permissiveRoleAccess) CanGrant(context.Context) bool                            { return true }
func (permissiveRoleAccess) CanSearchRoles(context.Context) bool                      { return true }
func (permissiveRoleAccess) CanCreateRole(context.Context) bool                       { return true }
func (permissiveRoleAccess) CanReadRole(context.Context, *types.Role) bool            { return true }
func (permissiveRoleAccess) CanUpdateRole(context.Context, *types.Role) bool          { return true }
func (permissiveRoleAccess) CanDeleteRole(context.Context, *types.Role) bool          { return true }
func (permissiveRoleAccess) CanManageMembersOnRole(context.Context, *types.Role) bool { return true }
func (permissiveRoleAccess) CanReadUser(context.Context, *types.User) bool            { return true }
func (quietEvents) WaitFor(context.Context, eventbus.Event) error                     { return nil }
func (quietEvents) WaitForEach(context.Context, eventbus.Event) error                 { return nil }
func (quietEvents) Dispatch(context.Context, eventbus.Event)                          {}
func (noopRoleRules) CloneRulesByRoleID(context.Context, uint64, ...uint64) error     { return nil }
func (noopRoleRules) AddGroupRole(id.ID, ...id.ID) error                              { return nil }
func (noopRoleRules) RemoveGroupRole(id.ID, ...id.ID) error                           { return nil }
func (u storeUsers) FindByID(ctx context.Context, userID uint64) (*types.User, error) {
	return store.LookupUserByID(ctx, u.s, userID)
}

func newProjectRoleTestService(t *testing.T) (context.Context, store.Storer, *role) {
	t.Helper()

	ctx, s := newScenarioTestStore(t)
	svc := &role{
		store: s,
		ac:    permissiveRoleAccess{},
		services: &roleServices{
			eventbus: quietEvents{},
			rbac:     noopRoleRules{},
			user:     storeUsers{s: s},
			system:   map[string]bool{},
			closed:   map[string]bool{},
		},
	}
	return ctx, s, svc
}

func seedRoleIn(t *testing.T, s store.Storer, projectID uint64, mods ...func(*types.Role)) *types.Role {
	t.Helper()

	rid := nextID()
	r := &types.Role{
		ID:        rid,
		ProjectID: projectID,
		Name:      fmt.Sprintf("Role %d", rid),
		Handle:    fmt.Sprintf("proj_%d_r%d", projectID, rid),
		Meta:      &types.RoleMeta{},
		CreatedAt: *now(),
	}
	for _, m := range mods {
		m(r)
	}
	require.NoError(t, store.CreateRole(context.Background(), s, r))
	return r
}

func seedRoleUser(t *testing.T, s store.Storer) *types.User {
	t.Helper()

	uid := nextID()
	u := &types.User{ID: uid, Email: fmt.Sprintf("u%d@test.tld", uid), CreatedAt: *now()}
	require.NoError(t, store.CreateUser(context.Background(), s, u))
	return u
}

// seedRoleGroup seeds a user group, of the project chain whose root is given.
func seedRoleGroup(t *testing.T, s store.Storer, projectID ...uint64) *types.UserGroup {
	t.Helper()

	gid := nextID()
	g := &types.UserGroup{ID: gid, Handle: fmt.Sprintf("g%d", gid), Meta: &types.UserGroupMeta{}, Config: &types.UserGroupConfig{}, CreatedAt: *now()}
	if len(projectID) > 0 {
		g.ProjectID = projectID[0]
	}
	require.NoError(t, store.CreateUserGroup(context.Background(), s, g))
	return g
}

func roleMembers(t *testing.T, s store.Storer, roleID uint64) []string {
	t.Helper()

	mm, _, err := store.SearchRoleMembers(context.Background(), s, types.RoleMemberFilter{RoleID: roleID})
	require.NoError(t, err)
	out := make([]string, 0, len(mm))
	for _, m := range mm {
		out = append(out, m.Resource)
	}
	return out
}

const lockedMsg = "only draft projects can be modified"

// TL;DR: every write to a project role — the role itself, its archive state
// and the rules cloned onto it — is refused once its project is not a draft;
// a draft's roles and global roles stay writable. Its members change on any
// version.
func TestRole_ProjectDraftLock(t *testing.T) {
	ctx, s, svc := newProjectRoleTestService(t)

	draft := seedAgentProject(t, s, types.ProjectStatusDraft)
	live := seedAgentProject(t, s, types.ProjectStatusActive)
	old := seedAgentProject(t, s, types.ProjectStatusDeprecated)

	user := seedRoleUser(t, s)
	group := seedRoleGroup(t, s)
	userRes := fmt.Sprintf("corteza::system:user/%d", user.ID)
	groupRes := fmt.Sprintf("corteza::system:user-group/%d", group.ID)

	type write struct {
		name string
		// a membership change, open on every version
		members bool
		// prepares the role the write is made on
		seed func(r *types.Role)
		run  func(r *types.Role) error
		// what the store shows when the write landed
		landed func(t *testing.T, r *types.Role) bool
	}

	reload := func(t *testing.T, r *types.Role) *types.Role {
		got, err := store.LookupRoleByID(context.Background(), s, r.ID)
		require.NoError(t, err)
		return got
	}

	writes := []write{
		{
			name: "update",
			run: func(r *types.Role) error {
				_, err := svc.Update(ctx, &types.Role{ID: r.ID, Name: "Renamed", Handle: r.Handle, Meta: &types.RoleMeta{}})
				return err
			},
			landed: func(t *testing.T, r *types.Role) bool { return reload(t, r).Name == "Renamed" },
		},
		{
			name:   "delete",
			run:    func(r *types.Role) error { return svc.DeleteByID(ctx, r.ID) },
			landed: func(t *testing.T, r *types.Role) bool { return reload(t, r).DeletedAt != nil },
		},
		{
			name:   "undelete",
			seed:   func(r *types.Role) { r.DeletedAt = now() },
			run:    func(r *types.Role) error { return svc.UndeleteByID(ctx, r.ID) },
			landed: func(t *testing.T, r *types.Role) bool { return reload(t, r).DeletedAt == nil },
		},
		{
			name:   "archive",
			run:    func(r *types.Role) error { return svc.Archive(ctx, r.ID) },
			landed: func(t *testing.T, r *types.Role) bool { return reload(t, r).ArchivedAt != nil },
		},
		{
			name:   "unarchive",
			seed:   func(r *types.Role) { r.ArchivedAt = now() },
			run:    func(r *types.Role) error { return svc.Unarchive(ctx, r.ID) },
			landed: func(t *testing.T, r *types.Role) bool { return reload(t, r).ArchivedAt == nil },
		},
		{
			name:    "member add",
			members: true,
			run:     func(r *types.Role) error { return svc.MemberAdd(ctx, r.ID, user.ID) },
			landed: func(t *testing.T, r *types.Role) bool {
				return len(roleMembers(t, s, r.ID)) == 1
			},
		},
		{
			name:    "member remove",
			members: true,
			seed:    func(r *types.Role) {},
			run: func(r *types.Role) error {
				require.NoError(t, store.CreateRoleMember(context.Background(), s, &types.RoleMember{RoleID: r.ID, Resource: userRes}))
				return svc.MemberRemove(ctx, r.ID, user.ID)
			},
			landed: func(t *testing.T, r *types.Role) bool { return len(roleMembers(t, s, r.ID)) == 0 },
		},
		{
			name:    "group add",
			members: true,
			run: func(r *types.Role) error {
				return svc.MemberAddGroup(ctx, r.ID, seedRoleGroup(t, s, r.ProjectID).ID)
			},
			landed: func(t *testing.T, r *types.Role) bool {
				return len(roleMembers(t, s, r.ID)) == 1
			},
		},
		{
			name:    "group remove",
			members: true,
			run: func(r *types.Role) error {
				require.NoError(t, store.CreateRoleMember(context.Background(), s, &types.RoleMember{RoleID: r.ID, Resource: groupRes}))
				return svc.MemberRemoveGroup(ctx, r.ID, group.ID)
			},
			landed: func(t *testing.T, r *types.Role) bool { return len(roleMembers(t, s, r.ID)) == 0 },
		},
		{
			name: "clone rules onto it",
			run: func(r *types.Role) error {
				src := seedRoleIn(t, s, 0, func(x *types.Role) { x.Handle = fmt.Sprintf("src_%d", x.ID) })
				return svc.CloneRules(ctx, src.ID, r.ID)
			},
			// the rule service is a stub; a write that is not refused landed
			landed: func(*testing.T, *types.Role) bool { return true },
		},
	}

	for _, w := range writes {
		for _, p := range []*types.Project{live, old} {
			if w.members {
				t.Run(fmt.Sprintf("%s on a %s project's role lands", w.name, p.Status), func(t *testing.T) {
					r := seedRoleIn(t, s, p.ID)
					require.NoError(t, w.run(r))
					require.True(t, w.landed(t, r))
				})
				continue
			}

			t.Run(fmt.Sprintf("%s on a %s project's role is refused", w.name, p.Status), func(t *testing.T) {
				r := seedRoleIn(t, s, p.ID, func(r *types.Role) {
					if w.seed != nil {
						w.seed(r)
					}
				})
				require.ErrorContains(t, w.run(r), lockedMsg)
				if w.name != "clone rules onto it" {
					require.False(t, w.landed(t, r), "the write reached the store")
				}
			})
		}

		t.Run(w.name+" on a draft project's role lands", func(t *testing.T) {
			r := seedRoleIn(t, s, draft.ID, func(r *types.Role) {
				if w.seed != nil {
					w.seed(r)
				}
			})
			require.NoError(t, w.run(r))
			require.True(t, w.landed(t, r))
		})

		t.Run(w.name+" on a global role lands", func(t *testing.T) {
			r := seedRoleIn(t, s, 0, func(r *types.Role) {
				r.Handle = fmt.Sprintf("global_%d", r.ID)
				if w.seed != nil {
					w.seed(r)
				}
			})
			require.NoError(t, w.run(r))
			require.True(t, w.landed(t, r))
		})
	}

	for _, p := range []*types.Project{live, old} {
		t.Run(fmt.Sprintf("create in a %s project is refused", p.Status), func(t *testing.T) {
			_, err := svc.Create(ctx, &types.Role{ProjectID: p.ID, Name: "Locked", Meta: &types.RoleMeta{}})
			require.ErrorContains(t, err, lockedMsg)

			set, _, err := store.SearchRoles(ctx, s, types.RoleFilter{ProjectID: p.ID, Name: "Locked"})
			require.NoError(t, err)
			require.Empty(t, set)
		})
	}

	t.Run("create in a draft project lands", func(t *testing.T) {
		r, err := svc.Create(ctx, &types.Role{ProjectID: draft.ID, Name: "Open", Meta: &types.RoleMeta{}})
		require.NoError(t, err)
		require.NotZero(t, r.ID)
	})

	t.Run("a global role is created as given", func(t *testing.T) {
		r, err := svc.Create(ctx, &types.Role{Name: "Global one", Handle: "global_one", Meta: &types.RoleMeta{}})
		require.NoError(t, err)
		require.Equal(t, "global_one", r.Handle)
	})
}

// TL;DR: a project role's handle is minted by the server as
// proj_<projectID>_<suffix> — from the given handle, or from the name when
// none is given — and stays that shape on update.
func TestRole_ProjectHandleMinting(t *testing.T) {
	ctx, s, svc := newProjectRoleTestService(t)
	p := seedAgentProject(t, s, types.ProjectStatusDraft)
	prefix := fmt.Sprintf("proj_%d_", p.ID)

	create := func(name, handle string) (*types.Role, error) {
		return svc.Create(ctx, &types.Role{ProjectID: p.ID, Name: name, Handle: handle, Meta: &types.RoleMeta{}})
	}

	cases := []struct{ name, handle, want string }{
		{"Customer support", "", prefix + "customer_support"},
		{"  Ops / On-call (EU) ", "", prefix + "ops_on_call_eu"},
		{"Пользователь", "", prefix + "role"},
		{"Auditors", "audit", prefix + "audit"},
		{"Reviewers", "proj_999_reviewers", prefix + "reviewers"},
		{"Approvers", prefix + "approvers", prefix + "approvers"},
	}
	for _, c := range cases {
		t.Run(fmt.Sprintf("%q with handle %q", c.name, c.handle), func(t *testing.T) {
			r, err := create(c.name, c.handle)
			require.NoError(t, err)
			require.Equal(t, c.want, r.Handle)

			got, err := store.LookupRoleByID(ctx, s, r.ID)
			require.NoError(t, err)
			require.Equal(t, c.want, got.Handle)
		})
	}

	t.Run("a slug another role holds is numbered", func(t *testing.T) {
		a, err := create("Field agent", "")
		require.NoError(t, err)
		b, err := create("Field-agent", "")
		require.NoError(t, err)
		c, err := create("field agent!", "")
		require.NoError(t, err)

		require.Equal(t, prefix+"field_agent", a.Handle)
		require.Equal(t, prefix+"field_agent_2", b.Handle)
		require.Equal(t, prefix+"field_agent_3", c.Handle)
	})

	t.Run("a given handle another role holds is refused", func(t *testing.T) {
		_, err := create("Someone else", "audit")
		require.ErrorContains(t, err, "handle not unique")
	})

	t.Run("an update with no handle keeps the minted one", func(t *testing.T) {
		r, err := create("Keeper", "")
		require.NoError(t, err)

		upd, err := svc.Update(ctx, &types.Role{ID: r.ID, Name: "Keeper renamed", Meta: &types.RoleMeta{Description: "d"}})
		require.NoError(t, err)
		require.Equal(t, prefix+"keeper", upd.Handle)
		require.Equal(t, "Keeper renamed", upd.Name)
	})

	t.Run("an update with a bare handle is minted", func(t *testing.T) {
		r, err := create("Shifter", "")
		require.NoError(t, err)

		upd, err := svc.Update(ctx, &types.Role{ID: r.ID, Name: "Shifter", Handle: "moved", Meta: &types.RoleMeta{}})
		require.NoError(t, err)
		require.Equal(t, prefix+"moved", upd.Handle)
	})

	t.Run("a rename is checked against the project's roles, not the global ones", func(t *testing.T) {
		seedRoleIn(t, s, 0, func(r *types.Role) { r.Name = "Shared name"; r.Handle = "shared_name" })
		r, err := create("Unique here", "")
		require.NoError(t, err)

		_, err = svc.Update(ctx, &types.Role{ID: r.ID, Name: "Shared name", Meta: &types.RoleMeta{}})
		require.NoError(t, err)

		_, err = svc.Update(ctx, &types.Role{ID: r.ID, Name: "Customer support", Meta: &types.RoleMeta{}})
		require.ErrorContains(t, err, "name not unique")
	})
}

// TL;DR: a new project starts with one end-user role, "End user"; a draft
// branched from it gets that role by copy, once.
func TestProjectCreate_SeedsTheEndUserRole(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	svc.services.nsSvc = fakeProjectNamespaceCloner{s: s}
	ctx := context.Background()

	p, err := svc.Create(ctx, &types.Project{Meta: types.ProjectMeta{Short: "Seeded"}})
	require.NoError(t, err)

	roles := func(projectID uint64) types.RoleSet {
		set, _, err := store.SearchRoles(ctx, s, types.RoleFilter{ProjectID: projectID})
		require.NoError(t, err)
		return set
	}

	got := roles(p.ID)
	require.Len(t, got, 1)
	require.Equal(t, "End user", got[0].Name)
	require.Equal(t, fmt.Sprintf("proj_%d_end_user", p.ID), got[0].Handle)
	require.NotEmpty(t, got[0].Meta.Description)

	rules, _, err := store.SearchRbacRules(ctx, s, rbac.RuleFilter{})
	require.NoError(t, err)
	for _, r := range rules {
		require.NotEqual(t, got[0].ID, r.RoleID, "the default role carries no rules")
	}

	// a branch needs a live parent
	p.Status = types.ProjectStatusActive
	require.NoError(t, store.UpdateProject(ctx, s, p))

	rev, err := svc.CreateRevision(ctx, p.ID)
	require.NoError(t, err)

	copied := roles(rev.ID)
	require.Len(t, copied, 1, "the draft has the role once")
	require.Equal(t, "End user", copied[0].Name)
	require.Equal(t, fmt.Sprintf("proj_%d_end_user", rev.ID), copied[0].Handle)
	require.Len(t, roles(p.ID), 1, "the parent keeps its one role")
}

func (permissiveRoleAccess) CanBuildInProject(context.Context, uint64) bool { return true }
func (permissiveRoleAccess) CanReadInProject(context.Context, uint64) bool  { return true }

// memberRoleAccess is a project member without the component-wide role search:
// they read project 1's roles and nothing else.
type memberRoleAccess struct{ permissiveRoleAccess }

func (memberRoleAccess) CanSearchRoles(context.Context) bool { return false }
func (memberRoleAccess) CanReadInProject(_ context.Context, projectID uint64) bool {
	return projectID == 1
}
func (memberRoleAccess) CanReadRole(_ context.Context, r *types.Role) bool { return r.ProjectID == 1 }

// TL;DR: a project's members list its end-user roles without role search.
// Example: a builder's project status read "endUserRoles: not allowed to search
// or list roles", so the builder said end-user roles needed an administrator.
func TestRole_ProjectMembersListTheirRoles(t *testing.T) {
	ctx, s, svc := newProjectRoleTestService(t)
	svc.ac = memberRoleAccess{}

	mine := seedRoleIn(t, s, 1)
	seedRoleIn(t, s, 2)

	got, _, err := svc.Find(ctx, types.RoleFilter{ProjectID: 1})
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, mine.ID, got[0].ID)

	_, _, err = svc.Find(ctx, types.RoleFilter{ProjectID: 2})
	require.Error(t, err, "another project's roles stay closed")

	_, _, err = svc.Find(ctx, types.RoleFilter{})
	require.Error(t, err, "a search naming no project still needs role search")
}
