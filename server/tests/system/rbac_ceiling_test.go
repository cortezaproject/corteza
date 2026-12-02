package system

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/lestrrat-go/jwx/jwt"
	"github.com/steinfletcher/apitest"
	jsonpath "github.com/steinfletcher/apitest-jsonpath"
)

// richRole is a role, known to RBAC, granting settings.manage on the system
// component: something the caller in these tests is never given
func (h helper) richRole() *types.Role {
	r := h.repoMakeRole(h.randEmail())
	helpers.UpdateRBAC(h.roleID, r.ID)
	helpers.Allow(r, types.ComponentRbacResource(), "settings.manage")
	return r
}

// A role-member manager adding someone, themselves included, to a role that
// grants more than they hold is refused
func TestRoleCeiling_memberAddBeyondCaller(t *testing.T) {
	h := newHelper(t)
	r := h.richRole()
	helpers.AllowMe(h, types.UserRbacResource(0), "read")
	helpers.AllowMe(h, types.RoleRbacResource(0), "read", "members.manage")
	u := h.createUserWithEmail(h.randEmail())

	h.apiInit().
		Post(fmt.Sprintf("/roles/%d/member/%d", r.ID, u.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(jsonpath.Contains(`$.error.message`, "refused:")).
		End()

	// holding what the role grants, the same call goes through
	helpers.AllowMe(h, types.ComponentRbacResource(), "settings.manage")
	h.apiInit().
		Post(fmt.Sprintf("/roles/%d/member/%d", r.ID, u.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()
}

// Only someone holding a bypass role changes who holds one
func TestRoleCeiling_bypassRole(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.UserRbacResource(0), "read")
	helpers.AllowMe(h, types.RoleRbacResource(0), "read", "members.manage")

	bypassID := auth.BypassRoles()[0].ID
	if _, err := store.LookupRoleByID(context.Background(), service.DefaultStore, bypassID); err != nil {
		h.createRole(&types.Role{ID: bypassID, Handle: "bypass_" + rs(), Name: "Bypass"})
	}

	u := h.createUserWithEmail(h.randEmail())

	h.apiInit().
		Post(fmt.Sprintf("/roles/%d/member/%d", bypassID, u.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(jsonpath.Contains(`$.error.message`, "bypasses permission checks")).
		End()
}

// Editing a person whose roles give more than the caller holds is refused,
// so their email cannot be changed to take the account over
func TestUserCeiling_updateRicherUser(t *testing.T) {
	h := newHelper(t)
	r := h.richRole()
	helpers.AllowMe(h, types.UserRbacResource(0), "read", "update")

	target := h.createUserWithEmail(h.randEmail())
	h.createRoleMember(target.ID, r.ID)
	plain := h.createUserWithEmail(h.randEmail())

	update := func(u *types.User) *apitest.Response {
		return h.apiInit().
			Put(fmt.Sprintf("/users/%d", u.ID)).
			Header("Accept", "application/json").
			JSON(fmt.Sprintf(`{"email":"%s","name":"Renamed"}`, h.randEmail())).
			Expect(t).
			Status(http.StatusOK)
	}

	update(target).Assert(helpers.AssertError("user.errors.notAllowedToUpdate")).End()
	update(plain).Assert(helpers.AssertNoErrors).End()
}

// Impersonating a person whose roles give more than the caller holds is
// refused, and so is every run-as that rests on it
func TestUserCeiling_impersonateRicherUser(t *testing.T) {
	h := newHelper(t)
	r := h.richRole()
	helpers.AllowMe(h, types.UserRbacResource(0), "read", "impersonate")

	target := h.createUserWithEmail(h.randEmail())
	h.createRoleMember(target.ID, r.ID)

	h.a.False(service.DefaultAccessControl.CanImpersonateUser(h.secCtx(), target))

	plain := h.createUserWithEmail(h.randEmail())
	h.a.True(service.DefaultAccessControl.CanImpersonateUser(h.secCtx(), plain))
}

// The user editor's group field moves a person only by the rules adding them
// to that group takes: members.manage on it
func TestGroupMove_userUpdateNeedsGroupMembersManage(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.UserRbacResource(0), "read", "update")

	_, child, _ := h.userGroupTree()
	u := h.createUserWithEmail(h.randEmail())

	move := func() *apitest.Response {
		return h.apiInit().
			Put(fmt.Sprintf("/users/%d", u.ID)).
			Header("Accept", "application/json").
			JSON(fmt.Sprintf(`{"email":"%s","name":"Moved","userGroupID":"%d"}`, u.Email, child.ID)).
			Expect(t).
			Status(http.StatusOK)
	}

	move().Assert(helpers.AssertError("user-group.errors.notAllowedToManageMembers")).End()

	helpers.AllowMe(h, types.UserGroupRbacResource(0), "members.manage")
	move().Assert(helpers.AssertNoErrors).End()
}

// Adding a person to a group takes them out of the one they are in, so it
// needs members.manage on that group too
func TestGroupMove_memberAddNeedsTheGroupLeft(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.UserRbacResource(0), "read")

	_, from, to := h.userGroupTree()
	u := h.createUser(&types.User{Email: h.randEmail(), UserGroupID: from.ID})
	h.noError(rbac.Global().AssignGroupMembers(id.MustNumID(from.ID), id.MustNumID(u.ID)))

	helpers.AllowMe(h, to.RbacResource(), "read", "members.manage")

	add := func() *apitest.Response {
		return h.apiInit().
			Post(fmt.Sprintf("/user-groups/%d/member/%d", to.ID, u.ID)).
			Header("Accept", "application/json").
			Expect(t).
			Status(http.StatusOK)
	}

	add().Assert(helpers.AssertError("user-group.errors.notAllowedToManageMembers")).End()

	helpers.AllowMe(h, from.RbacResource(), "members.manage")
	add().Assert(helpers.AssertNoErrors).End()
}

// A group whose roles, or those of a group below it, give more than the
// caller holds takes nobody from them
func TestGroupMove_groupRolesBeyondCaller(t *testing.T) {
	h := newHelper(t)
	r := h.richRole()
	helpers.AllowMe(h, types.UserRbacResource(0), "read")
	helpers.AllowMe(h, types.UserGroupRbacResource(0), "read", "members.manage")

	_, child, grandchild := h.userGroupTree()
	h.noError(rbac.Global().AddGroupRole(id.MustNumID(grandchild.ID), id.MustNumID(r.ID)))
	u := h.createUserWithEmail(h.randEmail())

	h.apiInit().
		Post(fmt.Sprintf("/user-groups/%d/member/%d", child.ID, u.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(jsonpath.Contains(`$.error.message`, "refused:")).
		End()
}

// Taking someone out of a role stops the role on the tokens they already
// hold, from the next request on
func TestRoleMemberRemove_revokesTheRoleOnIssuedTokens(t *testing.T) {
	h := newHelper(t)
	r := h.repoMakeRole(h.randEmail())
	helpers.UpdateRBAC(h.roleID, r.ID)
	helpers.AllowMe(h, types.UserRbacResource(0), "read")
	helpers.AllowMe(h, types.RoleRbacResource(0), "read", "members.manage")

	u := h.createUserWithEmail(h.randEmail())
	h.createRoleMember(u.ID, r.ID)

	u.SetRoles(r.ID)
	signed, err := auth.TokenIssuer.Issue(context.Background(), auth.WithIdentity(u))
	h.noError(err)

	// what each request does with the token it is sent
	roles := func() []uint64 {
		tkn, err := jwt.Parse(signed)
		h.noError(err)
		h.noError(auth.TokenIssuer.Validate(context.Background(), tkn))
		return auth.IdentityFromToken(tkn).Roles()
	}
	h.a.Contains(roles(), r.ID)

	member := func(method string) {
		h.apiInit().
			Method(method).
			URL(fmt.Sprintf("/roles/%d/member/%d", r.ID, u.ID)).
			Header("Accept", "application/json").
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			End()
	}

	member(http.MethodDelete)
	h.a.NotContains(roles(), r.ID)

	member(http.MethodPost)
	h.a.Contains(roles(), r.ID, "holding it again restores it")
}
