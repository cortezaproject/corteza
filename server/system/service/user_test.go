package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type (
	u struct {
		store.Users
		L func(ctx context.Context, handle string) (*types.User, error)
	}
)

func TestUser_ProtectedSearch(t *testing.T) {
	const testRoleID = 123

	var (
		req = require.New(t)
		ctx = context.Background()

		masked   = &types.User{Email: "email.masked@us.er", Name: "Name MSKD", Handle: "quietone", ID: nextID(), CreatedAt: *now()}
		unmasked = &types.User{Email: "email.unmasked@us.er", Name: "Name UNMSKD", ID: nextID(), CreatedAt: *now()}

		set types.UserSet
		err error

		testUser = &types.User{ID: 42}

		acRBAC = rbac.NewService(zap.NewNop(), nil)

		s store.Storer
	)

	if s, err = sqlite.ConnectInMemory(ctx); err != nil {
		req.NoError(err)
	} else if err = store.Upgrade(ctx, zap.NewNop(), s); err != nil {
		req.NoError(err)
	}

	acRBAC.UpdateRoles(rbac.CommonRole.Make(testRoleID, "test-role"))
	req.NoError(acRBAC.Grant(ctx,
		rbac.AllowRule(testRoleID, types.ComponentRbacResource(), "users.search"),
		rbac.AllowRule(testRoleID, types.UserRbacResource(0), "read"),
		rbac.DenyRule(testRoleID, masked.RbacResource(), "email.unmask"),
		rbac.AllowRule(testRoleID, unmasked.RbacResource(), "email.unmask"),
		rbac.DenyRule(testRoleID, masked.RbacResource(), "name.unmask"),
		rbac.AllowRule(testRoleID, unmasked.RbacResource(), "name.unmask"),
	))

	testUser.SetRoles(testRoleID)
	ctx = a.SetIdentityToContext(ctx, testUser)

	svc := &user{
		ac:    &accessControl{rbac: acRBAC},
		store: s,
		services: &userServices{
			settings: &types.AppSettings{},
			eventbus: eventbus.New(),
		},
	}

	req.NoError(store.CreateUser(ctx, svc.store, masked, unmasked))

	t.Run("with disabled masking", func(t *testing.T) {
		// Masking disabled, expecting to fetch both users
		svc.services.settings.Privacy.Mask.Email = false
		svc.services.settings.Privacy.Mask.Name = false
		set, _, err = svc.Find(ctx, types.UserFilter{Query: "email"})
		req.NoError(err)
		req.Len(set, 2)
		req.NotEqual(set[0].Email, MaskedEmail)
		req.NotEqual(set[1].Email, MaskedEmail)
	})

	t.Run("with enabled privacy", func(t *testing.T) {
		// Masking enabled, expecting to fetch only unmasked
		svc.services.settings.Privacy.Mask.Email = true
		svc.services.settings.Privacy.Mask.Name = true

		set, _, err = svc.Find(ctx, types.UserFilter{Query: "email"})
		req.NoError(err)
		req.Len(set, 1)
	})

	t.Run("email search with enabled privacy", func(t *testing.T) {
		// Masking enabled, expecting to fetch only unmasked
		svc.services.settings.Privacy.Mask.Email = true
		svc.services.settings.Privacy.Mask.Name = true

		set, _, err = svc.Find(ctx, types.UserFilter{Email: "email.masked@us.er"})
		req.NoError(err)
		req.Len(set, 0)
	})

	t.Run("a masked name or email is not found by any spelling of it", func(t *testing.T) {
		svc.services.settings.Privacy.Mask.Email = true
		svc.services.settings.Privacy.Mask.Name = true

		for _, q := range []string{
			"email.masked", "EMAIL.MASKED", ".masked@us", "ail.masked@us.er", "%email.masked@us.er", "e_ail.masked",
			"Name MSKD", "name mskd", "e MSKD", "ame MSK", "%e MSKD", "N_me MSKD",
		} {
			set, _, err = svc.Find(ctx, types.UserFilter{Query: q})
			req.NoError(err)
			req.Len(set, 0, "query %q", q)
		}

		set, _, err = svc.Find(ctx, types.UserFilter{Email: "EMAIL.MASKED@us.er"})
		req.NoError(err)
		req.Len(set, 0)
	})

	t.Run("a masked user is still found by their handle, masked", func(t *testing.T) {
		svc.services.settings.Privacy.Mask.Email = true
		svc.services.settings.Privacy.Mask.Name = true

		set, _, err = svc.Find(ctx, types.UserFilter{Query: "QUIETone"})
		req.NoError(err)
		req.Len(set, 1)
		req.Equal(MaskedName, set[0].Name)
		req.Equal(MaskedEmail, set[0].Email)
	})

	t.Run("an unmasked user is found by name and email as before", func(t *testing.T) {
		svc.services.settings.Privacy.Mask.Email = true
		svc.services.settings.Privacy.Mask.Name = true

		for _, q := range []string{"unmasked@us", "UNMSKD", "name unm"} {
			set, _, err = svc.Find(ctx, types.UserFilter{Query: q})
			req.NoError(err)
			req.Len(set, 1, "query %q", q)
			req.Equal(unmasked.ID, set[0].ID)
		}
	})
}

func Test_createUserHandle(t *testing.T) {
	ctx := context.Background()

	// Define test cases
	tests := []struct {
		name     string
		user     *types.User
		expected string
		s        u
	}{
		{
			name: "Test with valid name",
			user: &types.User{
				Name: "John Doe",
			},
			expected: "JohnDoe_1",
			s: u{
				L: func(ctx context.Context, handle string) (*types.User, error) {
					return nil, store.ErrNotFound
				},
			},
		},
		{
			name: "Test with valid name and username",
			user: &types.User{
				Name:     "John",
				Username: "username_provided_here123",
			},
			expected: "John_username_provided_here123",
			s: u{
				L: func(ctx context.Context, handle string) (*types.User, error) {
					if handle == "John1" {
						return nil, store.ErrNotUnique
					}
					return nil, store.ErrNotFound
				},
			},
		},
		{
			name: "Test with valid name and email",
			user: &types.User{
				Name:  "John John",
				Email: "jj+test@example.ltd",
			},
			expected: "jjTest",
			s: u{
				L: func(ctx context.Context, handle string) (*types.User, error) {
					return nil, store.ErrNotFound
				},
			},
		},
		{
			name: "Test with valid name, not unique handle",
			user: &types.User{
				Name:  "John Gardener",
				Email: "johng@example.ltd",
			},
			expected: "JohnGardener_1",
			s: u{
				L: func(ctx context.Context, handle string) (*types.User, error) {
					if handle == "johng" {
						return nil, store.ErrNotUnique
					}
					return nil, store.ErrNotFound
				},
			},
		},
	}

	// Run test cases
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			createUserHandle(ctx, tc.s, tc.user)
			assert.Equal(t, tc.expected, tc.user.Handle)
		})
	}
}

func TestUserInitials(t *testing.T) {
	// Define test cases
	tests := []struct {
		name            string
		user            *types.User
		expectedInitial string
	}{
		{
			name: "Test with valid name",
			user: &types.User{
				Name: "John Doe",
			},
			expectedInitial: "JD",
		},
		{
			name: "Test with valid handle",
			user: &types.User{
				Handle: "johndoe",
			},
			expectedInitial: "J",
		},
		{
			name: "Test handle with a delimiter",
			user: &types.User{
				Handle: "john_doe",
			},
			expectedInitial: "JD",
		},
		{
			name: "Test with valid handle",
			user: &types.User{
				Email: "johndoe@example.com",
			},
			expectedInitial: "J",
		},
		{
			name: "Test email with a delimiter",
			user: &types.User{
				Email: "john-doe@example.com",
			},
			expectedInitial: "JD",
		},
		{
			name: "Test with one letter name",
			user: &types.User{
				Name: "K",
			},
			expectedInitial: "K",
		},
		{
			name: "Test with one name",
			user: &types.User{
				Name: "Doe",
			},
			expectedInitial: "DO",
		},
		{
			name: "Test with three names",
			user: &types.User{
				Name: "John David Doe",
			},
			expectedInitial: "JDD",
		},
		{
			name: "Test with a name that has a valid and invalid letter",
			user: &types.User{
				Name: "k-",
			},
			expectedInitial: "K",
		},
	}

	// Run test cases
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			initial := UserInitials(tc.user)
			assert.Equal(t, tc.expectedInitial, initial)
		})
	}
}

func (uu u) LookupUserByHandle(ctx context.Context, handle string) (*types.User, error) {
	return uu.L(ctx, handle)
}

// Whoever is signed in reads themselves, unmasked, without any permission on
// users; everybody else stays as private as the rules keep them.
func TestUser_ReadSelf(t *testing.T) {
	var (
		req = require.New(t)
		ctx = context.Background()

		me    = &types.User{ID: nextID(), Email: "me@us.er", Name: "Me", Handle: "me", CreatedAt: *now()}
		other = &types.User{ID: nextID(), Email: "other@us.er", Name: "Other", Handle: "other", CreatedAt: *now()}
	)

	s, err := sqlite.ConnectInMemory(ctx)
	req.NoError(err)
	req.NoError(store.Upgrade(ctx, zap.NewNop(), s))
	req.NoError(store.CreateUser(ctx, s, me, other))

	svc := &user{
		ac:    &accessControl{rbac: rbac.NewService(zap.NewNop(), nil)},
		store: s,
		services: &userServices{
			settings: &types.AppSettings{},
			eventbus: eventbus.New(),
		},
	}
	svc.services.settings.Privacy.Mask.Email = true
	svc.services.settings.Privacy.Mask.Name = true
	ctx = a.SetIdentityToContext(ctx, a.Authenticated(me.ID))

	for name, find := range map[string]func(*types.User) (*types.User, error){
		"by ID":     func(u *types.User) (*types.User, error) { return svc.FindByID(ctx, u.ID) },
		"by email":  func(u *types.User) (*types.User, error) { return svc.FindByEmail(ctx, u.Email) },
		"by handle": func(u *types.User) (*types.User, error) { return svc.FindByHandle(ctx, u.Handle) },
	} {
		got, err := find(me)
		req.NoError(err, name)
		req.Equal("me@us.er", got.Email, name)
		req.Equal("Me", got.Name, name)

		_, err = find(other)
		req.Error(err, name)
	}
}

func TestUser_MaskedOrder(t *testing.T) {
	const roleID = 7

	var (
		zed   = &types.User{ID: nextID(), Handle: "a-zed", Email: "zed@us.er", Name: "Zed", CreatedAt: *now()}
		agent = &types.User{ID: nextID(), Handle: "b-agent", Email: "agent@us.er", Name: "Agent", CreatedAt: *now()}
		mid   = &types.User{ID: nextID(), Handle: "c-mid", Email: "mid@us.er", Name: "Mid", CreatedAt: *now()}

		byHandle = []string{"a-zed", "b-agent", "c-mid"}
		byEmail  = []string{"b-agent", "c-mid", "a-zed"}
	)

	s, err := sqlite.ConnectInMemory(context.Background())
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(context.Background(), zap.NewNop(), s))
	require.NoError(t, store.TruncateUsers(context.Background(), s))
	require.NoError(t, store.CreateUser(context.Background(), s, zed, agent, mid))

	setup := func(t *testing.T, mask bool, rules ...*rbac.Rule) (context.Context, *user) {
		req := require.New(t)
		ctx := context.Background()

		ac := rbac.NewService(zap.NewNop(), nil)
		ac.UpdateRoles(rbac.CommonRole.Make(roleID, "viewer"))
		req.NoError(ac.Grant(ctx, append([]*rbac.Rule{
			rbac.AllowRule(roleID, types.ComponentRbacResource(), "users.search"),
			rbac.AllowRule(roleID, types.UserRbacResource(0), "read"),
		}, rules...)...))

		caller := &types.User{ID: 42}
		caller.SetRoles(roleID)

		svc := &user{
			ac:       &accessControl{rbac: rbac.WithUserCeiling(ac)},
			store:    s,
			services: &userServices{settings: &types.AppSettings{}, eventbus: eventbus.New()},
		}
		svc.services.settings.Privacy.Mask.Email = mask
		svc.services.settings.Privacy.Mask.Name = mask

		return a.SetIdentityToContext(ctx, caller), svc
	}

	sorted := func(t *testing.T, ctx context.Context, svc *user, sort string) []string {
		f := types.UserFilter{}
		require.NoError(t, f.Sort.Set(sort))
		set, _, err := svc.Find(ctx, f)
		require.NoError(t, err, sort)

		var hh []string
		for _, u := range set {
			hh = append(hh, u.Handle)
		}
		return hh
	}

	paged := func(ctx context.Context, svc *user, set func(*filter.PagingCursor)) error {
		f := types.UserFilter{}
		f.PageCursor = &filter.PagingCursor{}
		set(f.PageCursor)
		_, _, err := svc.Find(ctx, f)
		return err
	}

	emailCursors := map[string]func(*filter.PagingCursor){
		"email key":     func(c *filter.PagingCursor) { c.Set("email", "agent@us.er", false) },
		"name key":      func(c *filter.PagingCursor) { c.Set("Name", "Agent", false) },
		"coalesce":      func(c *filter.PagingCursor) { c.SetModifier("handle", "b", false, filter.COALESCE, "email", "handle") },
		"isnull column": func(c *filter.PagingCursor) { c.SetModifier("handle", 1, false, filter.ISNULL, "EMAIL") },
	}

	masked := func(t *testing.T, ctx context.Context, svc *user) {
		req := require.New(t)
		req.Equal(byHandle, sorted(t, ctx, svc, "email"))
		req.Equal(byHandle, sorted(t, ctx, svc, "name ASC, email ASC"))
		req.Equal([]string{"c-mid", "b-agent", "a-zed"}, sorted(t, ctx, svc, "EMAIL DESC"))
		req.Equal(byHandle, sorted(t, ctx, svc, "coalesce(email, handle)"))

		for name, set := range emailCursors {
			req.ErrorContains(paged(ctx, svc, set), "not allowed to page users by e-mail or name", name)
		}
		req.NoError(paged(ctx, svc, func(c *filter.PagingCursor) { c.Set("handle", "a", false) }))
	}

	t.Run("no unmask", func(t *testing.T) {
		ctx, svc := setup(t, true)
		masked(t, ctx, svc)
	})

	t.Run("unmask everyone but one user", func(t *testing.T) {
		ctx, svc := setup(t, true,
			rbac.AllowRule(roleID, types.UserRbacResource(0), "email.unmask"),
			rbac.AllowRule(roleID, types.UserRbacResource(0), "name.unmask"),
			rbac.DenyRule(roleID, agent.RbacResource(), "email.unmask"),
			rbac.DenyRule(roleID, agent.RbacResource(), "name.unmask"),
		)
		masked(t, ctx, svc)
	})

	t.Run("unmask everyone", func(t *testing.T) {
		ctx, svc := setup(t, true,
			rbac.AllowRule(roleID, types.UserRbacResource(0), "email.unmask"),
			rbac.AllowRule(roleID, types.UserRbacResource(0), "name.unmask"),
		)
		require.Equal(t, byEmail, sorted(t, ctx, svc, "email"))
		for name, set := range emailCursors {
			require.NoError(t, paged(ctx, svc, set), name)
		}
	})

	t.Run("masking off", func(t *testing.T) {
		ctx, svc := setup(t, false)
		require.Equal(t, byEmail, sorted(t, ctx, svc, "email"))
		require.NoError(t, paged(ctx, svc, emailCursors["email key"]))
	})
}
