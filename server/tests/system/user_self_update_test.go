package system

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/id"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
)

// stores the user that is making the requests
func (h helper) storeCurrentUser() {
	h.cUser.Email = h.randEmail()
	h.cUser.Handle = "self_" + rs()
	h.cUser.Name = "Self"
	h.cUser.CreatedAt = time.Now()

	h.noError(store.CreateUser(context.Background(), service.DefaultStore, h.cUser))
}

// Users without permissions to update users must not be able
// to move themselves into another user group and inherit its roles
func TestUserSelfUpdateUserGroup(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()
	h.storeCurrentUser()

	var (
		ctx = context.Background()

		groupID  = id.Next()
		roleID   = id.Next()
		secret   = types.UserRbacResource(id.Next())
		asMyself = rbac.ParamsToSession(ctx, h.cUser.ID, h.roleID)
	)

	// privileged user group; its role is allowed to delete some user
	h.noError(store.TruncateUserGroups(ctx, service.DefaultStore))
	h.noError(store.CreateUserGroup(ctx, service.DefaultStore, &types.UserGroup{
		ID:        groupID,
		Handle:    "privileged",
		CreatedAt: time.Now(),
	}))

	helpers.UpdateRBAC(h.roleID, roleID)
	h.noError(rbac.Global().UpdateUserGroups(
		rbac.ConvUserGroup(id.MustNumID(groupID), "privileged", nil, []id.ID{id.MustNumID(roleID)}, nil),
	))
	h.noError(rbac.Global().Grant(ctx, rbac.AllowRule(roleID, secret, "delete")))

	defer func() {
		_ = rbac.Global().UpdateUserGroups()
	}()

	h.a.NotEqual(rbac.Allow, rbac.Global().Check(asMyself, "delete", rbac.NewResource(secret)), "precondition: no access before the update")

	h.apiInit().
		Put(fmt.Sprintf("/users/%d", h.cUser.ID)).
		Header("Accept", "application/json").
		FormData("email", h.cUser.Email).
		FormData("handle", h.cUser.Handle).
		FormData("name", "Renamed").
		FormData("userGroupID", fmt.Sprintf("%d", groupID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	u, err := store.LookupUserByID(ctx, service.DefaultStore, h.cUser.ID)
	h.noError(err)

	h.a.Equal("Renamed", u.Name, "profile fields can still be updated")
	h.a.NotEqual(rbac.Allow, rbac.Global().Check(asMyself, "delete", rbac.NewResource(secret)), "must not inherit roles of the user group")
	h.a.Zero(u.UserGroupID, "user group must not change")
}

// Users without permissions to update users can only change their profile
func TestUserSelfUpdateRestrictedFields(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()
	h.storeCurrentUser()

	var (
		ctx   = context.Background()
		email = h.cUser.Email
	)

	h.apiInit().
		Put(fmt.Sprintf("/users/%d", h.cUser.ID)).
		Header("Accept", "application/json").
		JSON(helpers.JSON(&types.User{
			Email:    "vip@corp.example",
			Username: "vip",
			Handle:   "renamed_handle",
			Name:     "Renamed",
			Kind:     types.UserKind("bot"),
			Labels:   map[string]labelTypes.LabelValue{"team": {Val: "finance"}},
		})).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	u, err := store.LookupUserByID(ctx, service.DefaultStore, h.cUser.ID)
	h.noError(err)

	h.a.Equal("Renamed", u.Name)
	h.a.Equal("renamed_handle", u.Handle)

	h.a.Equal(email, u.Email, "email must not change")
	h.a.Empty(u.Username, "username must not change")
	h.a.Equal(types.NormalUser, u.Kind, "kind must not change")
	h.a.Empty(helpers.LoadLabelsFromStore(t, service.DefaultStore, u.LabelResourceKind(), u.ID), "labels must not change")
}

// Users with permissions to update can change everything on themselves
func TestUserSelfUpdateWithPermissions(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()
	h.storeCurrentUser()
	helpers.AllowMe(h, types.UserRbacResource(0), "update")

	newEmail := h.randEmail()

	h.apiInit().
		Put(fmt.Sprintf("/users/%d", h.cUser.ID)).
		Header("Accept", "application/json").
		JSON(helpers.JSON(&types.User{
			Email:  newEmail,
			Handle: h.cUser.Handle,
			Name:   "Renamed",
			Labels: map[string]labelTypes.LabelValue{"team": {Val: "finance"}},
		})).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	u, err := store.LookupUserByID(context.Background(), service.DefaultStore, h.cUser.ID)
	h.noError(err)

	h.a.Equal(newEmail, u.Email)
	h.a.Equal("finance", helpers.LoadLabelsFromStore(t, service.DefaultStore, u.LabelResourceKind(), u.ID)["team"].Val)
}

// Users without permissions to update users keep the multi-factor settings an
// admin gave them, whichever way they save their profile
func TestUserSelfUpdateKeepsSecurityPolicy(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()
	h.cUser.Meta = &types.UserMeta{}
	h.cUser.Meta.SecurityPolicy.MFA.EnforcedTOTP = true
	h.cUser.Meta.SecurityPolicy.MFA.EnforcedEmailOTP = true
	h.storeCurrentUser()

	stored := func() *types.User {
		u, err := store.LookupUserByID(context.Background(), service.DefaultStore, h.cUser.ID)
		h.noError(err)
		return u
	}

	meta := &types.UserMeta{PreferredLanguage: "de"}
	h.apiInit().
		Put(fmt.Sprintf("/users/%d", h.cUser.ID)).
		Header("Accept", "application/json").
		JSON(helpers.JSON(&types.User{Email: h.cUser.Email, Handle: h.cUser.Handle, Name: "Self", Meta: meta})).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	u := stored()
	h.a.Equal("de", u.Meta.PreferredLanguage)
	h.a.True(u.Meta.SecurityPolicy.MFA.EnforcedTOTP)
	h.a.True(u.Meta.SecurityPolicy.MFA.EnforcedEmailOTP)

	for _, path := range []string{"/meta/securityPolicy/mfa/enforcedTOTP", "/meta/securityPolicy/mfa/enforcedEmailOTP"} {
		h.apiInit().
			Patch(fmt.Sprintf("/users/%d", h.cUser.ID)).
			Header("Accept", "application/json").
			JSON(fmt.Sprintf(`[{"op":"replace","path":%q,"value":false}]`, path)).
			Expect(t).
			Status(http.StatusOK).
			End()
	}

	u = stored()
	h.a.True(u.Meta.SecurityPolicy.MFA.EnforcedTOTP)
	h.a.True(u.Meta.SecurityPolicy.MFA.EnforcedEmailOTP)

	helpers.AllowMe(h, types.UserRbacResource(0), "update")
	h.apiInit().
		Patch(fmt.Sprintf("/users/%d", h.cUser.ID)).
		Header("Accept", "application/json").
		JSON(`[{"op":"replace","path":"/meta/securityPolicy/mfa/enforcedEmailOTP","value":false}]`).
		Expect(t).
		Status(http.StatusOK).
		End()

	h.a.False(stored().Meta.SecurityPolicy.MFA.EnforcedEmailOTP)
}

// A whole-user save that carries part of the meta changes what it carries and
// keeps the meta it leaves out, for an admin as for anyone
func TestUserSelfUpdateFromSessionKeepsMeta(t *testing.T) {
	for name, admin := range map[string]bool{"self": false, "admin": true} {
		t.Run(name, func(t *testing.T) {
			h := newHelper(t)
			h.clearUsers()
			h.cUser.Meta = &types.UserMeta{AvatarColor: "#123456", AvatarBgColor: "#abcdef", MentionEmailsOff: true, Theme: "light"}
			h.cUser.Meta.SecurityPolicy.MFA.EnforcedTOTP = true
			h.cUser.Meta.SecurityPolicy.MFA.EnforcedEmailOTP = true
			h.storeCurrentUser()
			if admin {
				helpers.AllowMe(h, types.UserRbacResource(0), "update")
			}

			h.apiInit().
				Put(fmt.Sprintf("/users/%d", h.cUser.ID)).
				Header("Accept", "application/json").
				JSON(fmt.Sprintf(`{"userID":"%d","email":%q,"handle":%q,"name":"Self","meta":{"preferredLanguage":"en","avatarID":"0","theme":"dark"}}`, h.cUser.ID, h.cUser.Email, h.cUser.Handle)).
				Expect(t).
				Status(http.StatusOK).
				Assert(helpers.AssertNoErrors).
				End()

			u, err := store.LookupUserByID(context.Background(), service.DefaultStore, h.cUser.ID)
			h.noError(err)
			h.a.Equal("dark", u.Meta.Theme, "the theme is saved")
			h.a.True(u.Meta.SecurityPolicy.MFA.EnforcedTOTP, "TOTP stays enforced")
			h.a.True(u.Meta.SecurityPolicy.MFA.EnforcedEmailOTP, "email OTP stays enforced")
			h.a.True(u.Meta.MentionEmailsOff, "mention emails stay off")
			h.a.Equal("#123456", u.Meta.AvatarColor, "the avatar colour stays")
			h.a.Equal("#abcdef", u.Meta.AvatarBgColor, "the avatar background stays")
		})
	}
}

// What a save does send still applies, false included: an admin turns
// multi-factor enforcement off, a user turns mention emails back on
func TestUserUpdateAppliesSentMeta(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()
	h.cUser.Meta = &types.UserMeta{MentionEmailsOff: true, Theme: "light"}
	h.cUser.Meta.SecurityPolicy.MFA.EnforcedTOTP = true
	h.storeCurrentUser()
	helpers.AllowMe(h, types.UserRbacResource(0), "update")

	h.apiInit().
		Put(fmt.Sprintf("/users/%d", h.cUser.ID)).
		Header("Accept", "application/json").
		JSON(fmt.Sprintf(`{"email":%q,"handle":%q,"name":"Self","meta":{"mentionEmailsOff":false,"securityPolicy":{"mfa":{"enforcedTOTP":false,"enforcedEmailOTP":false}}}}`, h.cUser.Email, h.cUser.Handle)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	u, err := store.LookupUserByID(context.Background(), service.DefaultStore, h.cUser.ID)
	h.noError(err)
	h.a.False(u.Meta.SecurityPolicy.MFA.EnforcedTOTP, "the admin turned TOTP off")
	h.a.False(u.Meta.MentionEmailsOff, "mention emails are back on")
	h.a.Equal("light", u.Meta.Theme, "and the theme, not sent, stays")
}

// storeAdminInGroup stores the requesting user as an administrator in a user
// group, with a label, and returns the group
func (h helper) storeAdminInGroup() uint64 {
	ctx := context.Background()
	groupID := id.Next()

	h.noError(store.TruncateUserGroups(ctx, service.DefaultStore))
	h.noError(store.CreateUserGroup(ctx, service.DefaultStore, &types.UserGroup{
		ID:        groupID,
		Handle:    "admins_" + rs(),
		CreatedAt: time.Now(),
	}))

	h.cUser.UserGroupID = groupID
	h.storeCurrentUser()
	h.setLabel(h.cUser, "team", "finance")

	helpers.AllowMe(h, types.UserRbacResource(0), "update")
	helpers.AllowMe(h, types.UserGroupRbacResource(0), "members.manage")
	return groupID
}

// A whole-user update applies every field it sends, an administrator's own
// included: a user group of 0 is no group and empty labels are none
func TestUserUpdateIsWholeUser(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()
	h.storeAdminInGroup()

	h.apiInit().
		Put(fmt.Sprintf("/users/%d", h.cUser.ID)).
		Header("Accept", "application/json").
		JSON(fmt.Sprintf(`{"userID":"%d","userGroupID":"0","kind":"","labels":{},"email":%q,"handle":%q,"name":"Old name","meta":{"theme":"dark"}}`, h.cUser.ID, h.cUser.Email, h.cUser.Handle)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	u, err := store.LookupUserByID(context.Background(), service.DefaultStore, h.cUser.ID)
	h.noError(err)
	h.a.Zero(u.UserGroupID, "no group")
	h.a.Empty(helpers.LoadLabelsFromStore(t, service.DefaultStore, u.LabelResourceKind(), u.ID), "no labels")
	h.a.Equal("Old name", u.Name)
	h.a.Equal("dark", u.Meta.Theme)
}

// selfSettingsPatch is what the webapp's shell sends when a person changes
// their own settings: the theme, direction and language from the top bar, the
// home page's closes and Set as home
const selfSettingsPatch = `[
	{"op":"replace","path":"/meta/theme","value":"dark"},
	{"op":"replace","path":"/meta/textDirection","value":"rtl"},
	{"op":"replace","path":"/meta/preferredLanguage","value":"de"},
	{"op":"replace","path":"/meta/onboarding/welcomeDismissedAt","value":"2026-12-11T10:00:00.000Z"},
	{"op":"replace","path":"/meta/onboarding/wizardClosedAt","value":"2026-12-11T10:00:00.000Z"},
	{"op":"replace","path":"/meta/homeApplicationID","value":"%d"}
]`

// A person's own settings save changes those settings and nothing else: an
// administrator in a user group stays in it, keeps their labels and name, and
// the meta it leaves out stays as stored
func TestUserSelfSettingsSave(t *testing.T) {
	for name, admin := range map[string]bool{"self": false, "admin": true} {
		t.Run(name, func(t *testing.T) {
			h := newHelper(t)
			h.clearUsers()
			h.cUser.Meta = &types.UserMeta{AvatarColor: "#123456", MentionEmailsOff: true, Theme: "light"}
			h.cUser.Meta.SecurityPolicy.MFA.EnforcedTOTP = true
			h.cUser.Kind = types.NormalUser

			var groupID uint64
			if admin {
				groupID = h.storeAdminInGroup()
			} else {
				h.storeCurrentUser()
				h.setLabel(h.cUser, "team", "finance")
			}
			helpers.AllowMe(h, types.ComponentRbacResource(), "application.flag.self")

			homeID := id.Next()
			h.apiInit().
				Patch(fmt.Sprintf("/users/%d", h.cUser.ID)).
				Header("Accept", "application/json").
				JSON(fmt.Sprintf(selfSettingsPatch, homeID)).
				Expect(t).
				Status(http.StatusOK).
				Assert(helpers.AssertNoErrors).
				End()

			u, err := store.LookupUserByID(context.Background(), service.DefaultStore, h.cUser.ID)
			h.noError(err)

			h.a.Equal("dark", u.Meta.Theme)
			h.a.Equal("rtl", u.Meta.TextDirection)
			h.a.Equal("de", u.Meta.PreferredLanguage)
			h.a.Equal(homeID, u.Meta.HomeApplicationID)
			h.a.NotNil(u.Meta.Onboarding.WelcomeDismissedAt)
			h.a.NotNil(u.Meta.Onboarding.WizardClosedAt)

			h.a.Equal(groupID, u.UserGroupID, "the user group stays")
			h.a.Equal("finance", helpers.LoadLabelsFromStore(t, service.DefaultStore, u.LabelResourceKind(), u.ID)["team"].Val, "the labels stay")
			h.a.Equal("Self", u.Name, "the name stays")
			h.a.Equal(h.cUser.Handle, u.Handle, "the handle stays")
			h.a.Equal(h.cUser.Email, u.Email, "the email stays")
			h.a.Equal(types.NormalUser, u.Kind, "the kind stays")
			h.a.True(u.Meta.SecurityPolicy.MFA.EnforcedTOTP, "TOTP stays enforced")
			h.a.True(u.Meta.MentionEmailsOff, "mention emails stay off")
			h.a.Equal("#123456", u.Meta.AvatarColor, "the avatar colour stays")
		})
	}
}

// A settings patch keeps the self-update rules: no home pick without the
// permission to pick one, and no confirming one's own email
func TestUserSelfSettingsSaveRules(t *testing.T) {
	h := newHelper(t)
	h.clearUsers()
	h.storeCurrentUser()

	h.apiInit().
		Patch(fmt.Sprintf("/users/%d", h.cUser.ID)).
		Header("Accept", "application/json").
		JSON(fmt.Sprintf(`[{"op":"replace","path":"/meta/homeApplicationID","value":"%d"}]`, id.Next())).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	h.apiInit().
		Patch(fmt.Sprintf("/users/%d", h.cUser.ID)).
		Header("Accept", "application/json").
		JSON(`[{"op":"replace","path":"/emailConfirmed","value":true}]`).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("user.errors.notAllowedToUpdate")).
		End()

	u, err := store.LookupUserByID(context.Background(), service.DefaultStore, h.cUser.ID)
	h.noError(err)
	h.a.Zero(u.Meta.HomeApplicationID, "no home without the permission to pick one")
	h.a.False(u.EmailConfirmed, "the email stays unconfirmed")
}
