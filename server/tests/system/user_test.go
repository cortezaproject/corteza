package system

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/id"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/steinfletcher/apitest"
	jsonpath "github.com/steinfletcher/apitest-jsonpath"
	"github.com/stretchr/testify/require"
)

func (h helper) randEmail() string {
	return fmt.Sprintf("%s@test.tld", rs())
}

func (h helper) createUserWithEmail(email string) *types.User {
	return h.createUser(&types.User{Email: email})
}

func (h helper) createUser(user *types.User) *types.User {
	if user.ID == 0 {
		user.ID = id.Next()
	}

	if user.CreatedAt.IsZero() {
		user.CreatedAt = time.Now()
	}

	h.a.NoError(service.DefaultStore.CreateUser(context.Background(), user))
	return user
}

func (h helper) clearUsers() {
	h.noError(store.TruncateUsers(context.Background(), service.DefaultStore))
}

// defaultUserGroup makes sure the group new users are placed in exists and is
// in the live org tree.
func (h helper) defaultUserGroup() *types.UserGroup {
	ctx := context.Background()
	handle := testApp.Opt.Auth.DefaultUserGroup

	g, err := store.LookupUserGroupByHandle(ctx, service.DefaultStore, handle)
	if errors.IsNotFound(err) {
		g = &types.UserGroup{ID: id.Next(), Handle: handle, CreatedAt: time.Now(), Config: &types.UserGroupConfig{}}
		err = store.CreateUserGroup(ctx, service.DefaultStore, g)
	}
	h.noError(err)

	h.noError(rbac.Global().UpdateUserGroups(rbac.ConvUserGroup(id.MustNumID(g.ID), g.Handle, nil, nil, nil)))
	return g
}

func (h helper) lookupUserByEmail(email string) *types.User {
	res, err := store.LookupUserByEmail(context.Background(), service.DefaultStore, email)
	h.noError(err)
	return res
}

func TestUserRead(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()

	helpers.AllowMe(h, types.UserRbacResource(0), "read")

	service.CurrentSettings.Privacy.Mask.Email = true
	service.CurrentSettings.Privacy.Mask.Name = true
	defer func() {
		service.CurrentSettings.Privacy.Mask.Email = false
		service.CurrentSettings.Privacy.Mask.Name = false
	}()

	u := h.createUserWithEmail(h.randEmail())

	h.apiInit().
		Get(fmt.Sprintf("/users/%d", u.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Contains(`$.response.email`, "####")).
		Assert(jsonpath.Equal(`$.response.userID`, fmt.Sprintf("%d", u.ID))).
		End()

	u = h.createUserWithEmail(h.randEmail())
	helpers.AllowMe(h, types.UserRbacResource(0), "email.unmask")

	h.apiInit().
		Get(fmt.Sprintf("/users/%d", u.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal(`$.response.email`, u.Email)).
		End()
}

func TestUserRead_forbidden(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()

	service.CurrentSettings.Privacy.Mask.Email = true
	service.CurrentSettings.Privacy.Mask.Name = true
	defer func() {
		service.CurrentSettings.Privacy.Mask.Email = false
		service.CurrentSettings.Privacy.Mask.Name = false
	}()

	u := h.createUser(&types.User{
		Username:       "test",
		Email:          "test@domain.tld",
		Name:           "Name Here",
		Handle:         "test_handle",
		EmailConfirmed: true,
	})

	h.apiInit().
		Get(fmt.Sprintf("/users/%d", u.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("user.errors.notAllowedToRead")).
		End()
}

func TestUserListAll(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()

	h.secCtx()

	seedCount := 5
	for i := 0; i < seedCount; i++ {
		h.createUserWithEmail(h.randEmail())
	}

	helpers.AllowMe(h, types.ComponentRbacResource(), "users.search")
	helpers.AllowMe(h, types.UserRbacResource(0), "read")

	h.apiInit().
		Get("/users/").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Present(`$.response.filter`)).
		Assert(jsonpath.Present(`$.response.set`)).
		End()
}

func TestUserListWithPaging(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()

	h.secCtx()

	seedCount := 40
	for i := 0; i < seedCount; i++ {
		h.createUserWithEmail(h.randEmail())
	}

	helpers.AllowMe(h, types.ComponentRbacResource(), "users.search")
	helpers.AllowMe(h, types.UserRbacResource(0), "read")

	var aux = struct {
		Response struct {
			Filter struct {
				NextPage *string
				PrevPage *string
			}
		}
	}{}

	h.apiInit().
		Get("/users/").
		Query("limit", "13").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Present(`$.response.filter`)).
		Assert(jsonpath.Present(`$.response.set`)).
		Assert(jsonpath.Len(`$.response.set`, 13)).
		Assert(jsonpath.Present(`$.response.filter.nextPage`)).
		End().
		JSON(&aux)

	h.a.NotNil(aux.Response.Filter.NextPage)

	h.apiInit().
		Get("/users/").
		Header("Accept", "application/json").
		Query("limit", "13").
		Query("pageCursor", *aux.Response.Filter.NextPage).
		Expect(t).
		Status(http.StatusOK).
		Assert(jsonpath.Len(`$.response.set`, 13)).
		Assert(jsonpath.Present(`$.response.filter.prevPage`)).
		Assert(jsonpath.Present(`$.response.filter.nextPage`)).
		End().
		JSON(&aux)

	h.a.NotNil(aux.Response.Filter.PrevPage)
	h.a.NotNil(aux.Response.Filter.NextPage)

}

func TestUserList_filterForbidden(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()

	helpers.AllowMe(h, types.ComponentRbacResource(), "users.search")
	helpers.AllowMe(h, types.UserRbacResource(0), "read")

	h.createUserWithEmail("usr")
	f := h.createUserWithEmail(h.randEmail())

	helpers.DenyMe(h, f.RbacResource(), "read")

	h.apiInit().
		Get("/users/").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.NotPresent(fmt.Sprintf(`$.response.set[? @.email=="%s"]`, f.Email))).
		End()
}

func TestUserListQuery(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()

	h.secCtx()

	helpers.AllowMe(h, types.ComponentRbacResource(), "users.search")
	helpers.AllowMe(h, types.UserRbacResource(0), "read")

	h.apiInit().
		Get("/users/").
		Header("Accept", "application/json").
		Query("query", h.randEmail()).
		Query("email", h.randEmail()).
		Query("name", "John Doe").
		Query("handle", "jdoe").
		Query("username", "jdoe").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Present(`$.response.filter`)).
		End()
}

func TestUserListQueryEmail(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()

	h.secCtx()
	helpers.AllowMe(h, types.ComponentRbacResource(), "users.search")
	helpers.AllowMe(h, types.UserRbacResource(0), "read")
	helpers.AllowMe(h, types.UserRbacResource(0), "email.unmask")

	ee := h.randEmail()
	h.createUserWithEmail(ee)

	h.apiInit().
		Get("/users/").
		Header("Accept", "application/json").
		Query("email", ee).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Present(`$.response.set != null`)).
		End()
}

func TestUserListQueryUsername(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()

	h.secCtx()
	helpers.AllowMe(h, types.ComponentRbacResource(), "users.search")
	helpers.AllowMe(h, types.UserRbacResource(0), "read")

	ee := h.randEmail()
	h.createUser(&types.User{
		Email:    "test@test.tld",
		Username: ee,
	})

	h.apiInit().
		Get("/users/").
		Header("Accept", "application/json").
		Query("username", ee).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Present(`$.response.set != null`)).
		End()
}

func TestUserListQueryHandle(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()

	h.secCtx()
	helpers.AllowMe(h, types.UserRbacResource(0), "read")
	helpers.AllowMe(h, types.ComponentRbacResource(), "users.search")

	h.createUser(&types.User{
		Email:  "test@test.tld",
		Handle: "johnDoe",
	})

	h.apiInit().
		Get("/users/").
		Query("handle", "johnDoe").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Present(`$.response.set != null`)).
		End()
}

func TestUserListWithOneAllowed(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()

	h.secCtx()

	newUserWeCanAccess := h.createUserWithEmail(h.randEmail())
	helpers.AllowMe(h, types.ComponentRbacResource(), "users.search")
	helpers.AllowMe(h, newUserWeCanAccess.RbacResource(), "read")

	// And one we cannot access
	h.createUserWithEmail(h.randEmail())

	aux := struct {
		Response *struct {
			Filter *types.UserFilter
		}
	}{}

	h.apiInit().
		Get("/users/").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Present(`$.response.filter`)).
		Assert(jsonpath.Present(`$.response.set`)).
		Assert(jsonpath.Len(`$.response.set`, 1)).
		End().
		JSON(&aux)
}

func TestUserCreateForbidden(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()

	h.apiInit().
		Post("/users/").
		Header("Accept", "application/json").
		FormData("email", h.randEmail()).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("user.errors.notAllowedToCreate")).
		End()
}

func TestUserCreate(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()
	h.defaultUserGroup()

	helpers.AllowMe(h, types.ComponentRbacResource(), "user.create")

	email := h.randEmail()

	h.apiInit().
		Post("/users/").
		Header("Accept", "application/json").
		FormData("email", email).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	u := h.lookupUserByEmail(email)
	h.a.Empty(u.Meta.Theme, "a new user follows the system's colour scheme")
	h.a.Empty(u.Meta.PreferredLanguage, "and the browser's language")
	h.a.Empty(u.Meta.TextDirection, "and the system locale's direction")
}

// With the setting on, a user created over the API is invited: the invite
// token is issued and the answer says what became of the email. This
// environment provisions no invite template, so the email fails, and the
// account stays as created.
func TestUserCreateInvites(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()
	h.defaultUserGroup()

	helpers.AllowMe(h, types.ComponentRbacResource(), "user.create")

	setting := &service.CurrentSettings.Auth.Internal.SendUserInviteEmail
	was := setting.Enabled
	t.Cleanup(func() { setting.Enabled = was })

	internal := &service.CurrentSettings.Auth.Internal.Enabled
	wasInternal := *internal
	t.Cleanup(func() { *internal = wasInternal })
	*internal = true

	create := func(email string) *apitest.Response {
		return h.apiInit().
			Post("/users/").
			Header("Accept", "application/json").
			FormData("email", email).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors)
	}

	inviteTokens := func(email string) int {
		cc, _, err := store.SearchCredentials(context.Background(), service.DefaultStore, types.CredentialFilter{
			OwnerID: h.lookupUserByEmail(email).ID,
			Kind:    "invite-email-token",
		})
		h.noError(err)
		return len(cc)
	}

	setting.Enabled = false
	quiet := h.randEmail()
	create(quiet).Assert(jsonpath.NotPresent(`$.response.invite`)).End()
	h.a.Zero(inviteTokens(quiet), "no invitation while the setting is off")

	setting.Enabled = true
	invited := h.randEmail()
	create(invited).Assert(jsonpath.Equal(`$.response.invite`, "failed")).End()
	h.a.Equal(1, inviteTokens(invited), "the new account got its invite token")

	*internal = false
	noPassword := h.randEmail()
	create(noPassword).Assert(jsonpath.NotPresent(`$.response.invite`)).End()
	h.a.Zero(inviteTokens(noPassword), "no invitation while password sign-in is off")
}

func TestUserUpdateForbidden(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()

	u := h.createUserWithEmail(h.randEmail())

	h.apiInit().
		Put(fmt.Sprintf("/users/%d", u.ID)).
		Header("Accept", "application/json").
		FormData("email", h.randEmail()).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("user.errors.notAllowedToUpdate")).
		End()
}

func TestUserUpdate(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()

	u := h.createUserWithEmail(h.randEmail())
	helpers.AllowMe(h, types.UserRbacResource(0), "update")

	newEmail := h.randEmail()

	h.apiInit().
		Put(fmt.Sprintf("/users/%d", u.ID)).
		Header("Accept", "application/json").
		FormData("email", newEmail).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()
}

func TestUserSetPassword(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()

	u := h.createUserWithEmail(h.randEmail())
	helpers.AllowMe(h, types.UserRbacResource(0), "update")

	h.apiInit().
		Post(fmt.Sprintf("/users/%d/password", u.ID)).
		FormData("password", "newPassword").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()
}

// signIn gives the user an auth server session
func (h helper) signIn(u *types.User) {
	h.noError(store.CreateAuthSession(context.Background(), service.DefaultStore, &types.AuthSession{
		ID:        fmt.Sprintf("session-%d", id.Next()),
		Data:      []byte{},
		UserID:    u.ID,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(time.Hour),
	}))
}

func (h helper) authSessionsOf(u *types.User) types.AuthSessionSet {
	set, _, err := store.SearchAuthSessions(context.Background(), service.DefaultStore, types.AuthSessionFilter{UserID: u.ID})
	h.noError(err)
	return set
}

func TestUserSuspend(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()

	u := h.createUserWithEmail(h.randEmail())
	helpers.AllowMe(h, types.UserRbacResource(0), "suspend")
	h.signIn(u)

	h.apiInit().
		Post(fmt.Sprintf("/users/%d/suspend", u.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	u = h.lookupUserByEmail(u.Email)
	h.a.NotNil(u)
	h.a.NotNil(u.SuspendedAt)
	h.a.Empty(h.authSessionsOf(u), "a suspended user is signed out")
}

func TestUserUnsuspend(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()

	u := h.createUserWithEmail(h.randEmail())
	helpers.AllowMe(h, types.UserRbacResource(0), "unsuspend")

	h.apiInit().
		Post(fmt.Sprintf("/users/%d/unsuspend", u.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	u = h.lookupUserByEmail(u.Email)
	h.a.NotNil(u)
	h.a.Nil(u.SuspendedAt)
}

func TestUserDeleteForbidden(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()

	u := h.createUserWithEmail(h.randEmail())

	h.apiInit().
		Delete(fmt.Sprintf("/users/%d", u.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("user.errors.notAllowedToDelete")).
		End()
}

func TestUserDelete(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()

	helpers.AllowMe(h, types.UserRbacResource(0), "delete")

	u := h.createUserWithEmail(h.randEmail())
	h.signIn(u)

	h.apiInit().
		Delete(fmt.Sprintf("/users/%d", u.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	h.a.Empty(h.authSessionsOf(u), "a deleted user is signed out")
}

func TestUserUndelete(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()

	helpers.AllowMe(h, types.UserRbacResource(0), "delete")

	u := h.createUserWithEmail(h.randEmail())

	h.apiInit().
		Post(fmt.Sprintf("/users/%d/undelete", u.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	u = h.lookupUserByEmail(u.Email)
	h.a.NotNil(u)
	h.a.Nil(u.DeletedAt)
}

func TestUserLabels(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()
	h.defaultUserGroup()

	helpers.AllowMe(h, types.ComponentRbacResource(), "user.create")
	helpers.AllowMe(h, types.ComponentRbacResource(), "users.search")
	helpers.AllowMe(h, types.UserRbacResource(0), "read")
	helpers.AllowMe(h, types.UserRbacResource(0), "update")
	helpers.AllowMe(h, types.UserRbacResource(0), "delete")

	var (
		ID uint64
	)

	t.Run("create", func(t *testing.T) {
		var (
			req     = require.New(t)
			payload = &types.User{}
		)

		helpers.SetLabelsViaAPI(h.apiInit(), t,
			"/users/",
			types.User{Email: h.randEmail(), Labels: map[string]labelTypes.LabelValue{"foo": {Val: "bar"}, "bar": {Val: "42"}}},
			payload,
		)
		req.NotZero(payload.ID)

		h.a.Equal(payload.Labels["foo"].Val, "bar",
			"labels must contain foo with value bar")
		h.a.Equal(payload.Labels["bar"].Val, "42",
			"labels must contain bar with value 42")
		req.Equal(helpers.LabelsToStrings(payload.Labels), helpers.LabelsToStrings(helpers.LoadLabelsFromStore(t, service.DefaultStore, payload.LabelResourceKind(), payload.ID)),
			"response must match stored labels")

		ID = payload.ID
	})

	t.Run("update", func(t *testing.T) {
		if ID == 0 {
			t.Skip("label/create test not ran")
		}

		var (
			req     = require.New(t)
			payload = &types.User{}
		)

		helpers.SetLabelsViaAPI(h.apiInit(), t,
			fmt.Sprintf("PUT /users/%d", ID),
			&types.User{ID: ID, Email: h.randEmail(), Labels: map[string]labelTypes.LabelValue{"foo": {Val: "baz"}, "baz": {Val: "123"}}},
			payload,
		)
		req.NotZero(payload.ID)
		//req.Nil(payload.UpdatedAt, "updatedAt must not change after changing labels")

		req.Equal(payload.Labels["foo"].Val, "baz",
			"labels must contain foo with value baz")
		req.NotContains(payload.Labels, "bar",
			"labels must not contain bar")
		req.Equal(payload.Labels["baz"].Val, "123",
			"labels must contain baz with value 123")
		req.Equal(helpers.LabelsToStrings(payload.Labels), helpers.LabelsToStrings(helpers.LoadLabelsFromStore(t, service.DefaultStore, payload.LabelResourceKind(), payload.ID)),
			"response must match stored labels")
	})

	t.Run("search", func(t *testing.T) {
		if ID == 0 {
			t.Skip("label/create test not ran")
		}

		var (
			req = require.New(t)
			set = types.UserSet{}
		)

		helpers.SearchWithLabelsViaAPI(h.apiInit(), t, "/users/", &set, url.Values{"labels": []string{"baz=123"}})
		req.NotEmpty(set)
		req.NotNil(set.FindByID(ID))
		req.NotNil(set.FindByID(ID).Labels)
	})
}

func TestUserMemberList(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()
	helpers.AllowMe(h, types.UserRbacResource(0), "read")
	helpers.AllowMe(h, types.RoleRbacResource(0), "read")

	u := h.createUserWithEmail(h.randEmail())

	r1 := h.repoMakeRole(h.randEmail())
	r2 := h.repoMakeRole(h.randEmail())
	h.createRoleMember(u.ID, r1.ID)
	h.createRoleMember(u.ID, r2.ID)

	h.apiInit().
		Get(fmt.Sprintf("/users/%d/membership", u.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response`, 2)).
		End()
}

// TL;DR: listing users by role returns every member of it.
// Example: on SQLite the subquery came out as IN ((SELECT …)), which SQLite
// reads as one value, so only the role's first member was listed.
func TestUserListByRole(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()
	helpers.AllowMe(h, types.ComponentRbacResource(), "users.search")
	helpers.AllowMe(h, types.UserRbacResource(0), "read")

	r := h.repoMakeRole(h.randEmail())
	a := h.createUserWithEmail(h.randEmail())
	b := h.createUserWithEmail(h.randEmail())
	h.createUserWithEmail(h.randEmail())
	h.createRoleMember(a.ID, r.ID)
	h.createRoleMember(b.ID, r.ID)

	h.apiInit().
		Get("/users/").
		Query("roleID", fmt.Sprintf("%d", r.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response.set`, 2)).
		End()
}

func TestUserMemberAdd(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()
	helpers.AllowMe(h, types.UserRbacResource(0), "read")
	helpers.AllowMe(h, types.RoleRbacResource(0), "members.manage")

	u := h.createUserWithEmail(h.randEmail())

	r := h.repoMakeRole(h.randEmail())

	h.apiInit().
		Post(fmt.Sprintf("/users/%d/membership/%d", u.ID, r.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()
}

func TestUserMemberRemove(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()
	helpers.AllowMe(h, types.UserRbacResource(0), "read")
	helpers.AllowMe(h, types.RoleRbacResource(0), "members.manage")

	u := h.createUserWithEmail(h.randEmail())

	r := h.repoMakeRole(h.randEmail())

	h.apiInit().
		Delete(fmt.Sprintf("/users/%d/membership/%d", u.ID, r.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()
}

// TL;DR: setting a username keeps usernames unique and needs update access.
// Example: SCIM changes a user's username through this; a generic update
// leaves it as stored.
func TestUserSetUsername(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()

	taken := h.createUser(&types.User{Email: h.randEmail(), Username: "taken"})
	u := h.createUser(&types.User{Email: h.randEmail(), Username: "before"})

	h.a.Error(service.DefaultUser.SetUsername(h.secCtx(), u.ID, "after"), "needs update access")

	helpers.AllowMe(h, types.UserRbacResource(0), "update")
	h.a.NoError(service.DefaultUser.SetUsername(h.secCtx(), u.ID, "after"))
	stored, err := service.DefaultStore.LookupUserByID(context.Background(), u.ID)
	h.a.NoError(err)
	h.a.Equal("after", stored.Username)

	err = service.DefaultUser.SetUsername(h.secCtx(), u.ID, taken.Username)
	h.a.EqualError(err, service.UserErrUsernameNotUnique().Error())
}

func TestUserSendInvite(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()

	internal := &service.CurrentSettings.Auth.Internal.Enabled
	wasInternal := *internal
	t.Cleanup(func() { *internal = wasInternal })
	*internal = true

	u := h.createUserWithEmail(h.randEmail())
	helpers.AllowMe(h, types.UserRbacResource(0), "read")
	invite := func() *apitest.Response {
		return h.apiInit().
			Post(fmt.Sprintf("/users/%d/invite", u.ID)).
			Header("Accept", "application/json").
			Expect(t).
			Status(http.StatusOK)
	}

	// Inviting takes the permission to update that user.
	invite().Assert(helpers.AssertError("user.errors.notAllowedToUpdate")).End()

	helpers.AllowMe(h, types.UserRbacResource(0), "update")

	// Past the permission it issues the token and renders the invite email,
	// whose template this environment does not provision.
	invite().Assert(helpers.AssertErrorP("auth_email_user_invite")).End()

	// While password sign-in is off no invitation goes out: its link sets a
	// password.
	*internal = false
	invite().Assert(helpers.AssertError("auth.errors.inviteWithoutPasswordSignIn")).End()
	*internal = true

	// A suspended user is not invited at all.
	now := time.Now()
	u.SuspendedAt = &now
	h.noError(store.UpdateUser(context.Background(), service.DefaultStore, u))
	invite().Assert(helpers.AssertError("a system, deleted or suspended user cannot be invited")).End()
}
