package system

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/id"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	jsonpath "github.com/steinfletcher/apitest-jsonpath"
	"github.com/stretchr/testify/require"
)

func (h helper) clearRoles() {
	h.noError(store.TruncateRoles(context.Background(), service.DefaultStore))
}

func (h helper) clearRoleMembers() {
	h.noError(store.TruncateRoleMembers(context.Background(), service.DefaultStore))
}

func (h helper) createRole(res *types.Role) *types.Role {
	if res.ID == 0 {
		res.ID = id.Next()
	}

	if res.CreatedAt.IsZero() {
		res.CreatedAt = time.Now()
	}

	h.a.NoError(service.DefaultStore.CreateRole(context.Background(), res))
	return res
}

func (h helper) repoMakeRole(ss ...string) *types.Role {
	var r = &types.Role{
		ID:        id.Next(),
		CreatedAt: time.Now(),
	}

	if len(ss) > 1 {
		r.Handle = ss[1]
	} else {
		r.Handle = "h_" + rs()

	}
	if len(ss) > 0 {
		r.Name = ss[0]
	} else {
		r.Name = "n_" + rs()
	}

	h.a.NoError(store.CreateRole(context.Background(), service.DefaultStore, r))

	return r
}

func (h helper) lookupRoleByID(ID uint64) *types.Role {
	res, err := store.LookupRoleByID(context.Background(), service.DefaultStore, ID)
	h.noError(err)
	return res
}

func (h helper) createRoleMember(userID, roleID uint64) *types.RoleMember {
	var r = &types.RoleMember{
		RoleID:   roleID,
		Resource: fmt.Sprintf("corteza::system:user/%d", userID),
	}

	h.a.NoError(store.CreateRoleMember(context.Background(), service.DefaultStore, r))

	return r
}

func TestRoleRead(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.RoleRbacResource(0), "read")

	u := h.repoMakeRole()

	h.apiInit().
		Get(fmt.Sprintf("/roles/%d", u.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal(`$.response.name`, u.Name)).
		Assert(jsonpath.Equal(`$.response.roleID`, fmt.Sprintf("%d", u.ID))).
		End()
}

func TestRoleList(t *testing.T) {
	h := newHelper(t)

	h.repoMakeRole(h.randEmail())
	h.repoMakeRole(h.randEmail())

	helpers.AllowMe(h, types.ComponentRbacResource(), "roles.search")

	h.apiInit().
		Get("/roles/").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()
}

// TL;DR: listing roles by member returns every role the member holds.
// Example: on SQLite the subquery came out as IN ((SELECT …)), which SQLite
// reads as one value, so a member of two roles was listed in one; a login
// builds its session's roles from the same query.
func TestRoleListByMember(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.ComponentRbacResource(), "roles.search")
	helpers.AllowMe(h, types.RoleRbacResource(0), "read")
	helpers.AllowMe(h, types.UserRbacResource(0), "read")

	u := h.createUserWithEmail(h.randEmail())
	r1 := h.repoMakeRole(h.randEmail())
	r2 := h.repoMakeRole(h.randEmail())
	h.createRoleMember(u.ID, r1.ID)
	h.createRoleMember(u.ID, r2.ID)

	h.apiInit().
		Get("/roles/").
		Query("memberID", fmt.Sprintf("%d", u.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response.set`, 2)).
		End()
}

// TL;DR: a role list row carries how many live users and groups hold the
// role directly.
// Example: a role held by two users, one of them deleted, and one group lists
// as 1 user and 1 group.
func TestRoleList_memberCount(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.ComponentRbacResource(), "roles.search")
	helpers.AllowMe(h, types.RoleRbacResource(0), "read")

	r := h.repoMakeRole(h.randEmail())
	empty := h.repoMakeRole(h.randEmail())

	live := h.createUserWithEmail(h.randEmail())
	gone := h.createUser(&types.User{Email: h.randEmail(), DeletedAt: &[]time.Time{time.Now()}[0]})
	h.createRoleMember(live.ID, r.ID)
	h.createRoleMember(gone.ID, r.ID)

	g := &types.UserGroup{ID: id.Next(), Handle: "g_" + rs(), CreatedAt: time.Now(), Config: &types.UserGroupConfig{}}
	h.noError(store.CreateUserGroup(context.Background(), service.DefaultStore, g))
	h.noError(store.CreateRoleMember(context.Background(), service.DefaultStore, &types.RoleMember{
		RoleID:   r.ID,
		Resource: fmt.Sprintf("corteza::system:user-group/%d", g.ID),
	}))

	row := func(roleID uint64) string {
		return fmt.Sprintf(`$.response.set[?(@.roleID=="%d")].memberCount`, roleID)
	}

	h.apiInit().
		Get("/roles/").
		Query("limit", "1000").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Contains(row(r.ID), map[string]interface{}{"users": float64(1), "groups": float64(1)})).
		Assert(jsonpath.Contains(row(empty.ID), map[string]interface{}{"users": float64(0), "groups": float64(0)})).
		End()
}

// TL;DR: a role list filtered by kind keeps only the roles of those kinds.
// Example: kind=contextual lists a role with a context expression and leaves
// out a plain one; kind=plain does the reverse; an unknown kind is refused.
func TestRoleList_byKind(t *testing.T) {
	h := newHelper(t)
	h.clearRoles()
	helpers.AllowMe(h, types.ComponentRbacResource(), "roles.search")
	helpers.AllowMe(h, types.RoleRbacResource(0), "read")

	plain := h.repoMakeRole("plain")
	ctxRole := h.createRole(&types.Role{
		Name:   "contextual",
		Handle: "ctx_" + rs(),
		Meta:   &types.RoleMeta{Context: &types.RoleContext{Expr: "resource.ownedBy == userID"}},
	})

	list := func(kind string, want *types.Role) {
		h.apiInit().
			Get("/roles/").
			Query("kind", kind).
			Header("Accept", "application/json").
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			Assert(jsonpath.Len(`$.response.set`, 1)).
			Assert(jsonpath.Equal(`$.response.set[0].roleID`, fmt.Sprintf("%d", want.ID))).
			End()
	}

	list("contextual", ctxRole)
	list("plain", plain)

	h.apiInit().
		Get("/roles/").
		Query("kind", "nonsense").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("invalid role kind \"nonsense\"")).
		End()
}

// TL;DR: a role list sorts by member count and pages on through it, the
// roles that cannot hold members below the ones with none.
// Example: roles held by 3, 2, 1 and 0 live users plus a closed and a
// contextual role, sorted by memberCount descending two at a time, come back
// as 3, 2, then 1, 0, then the closed and contextual ones — a deleted member
// not counted.
func TestRoleList_sortByMemberCount(t *testing.T) {
	h := newHelper(t)
	h.clearRoles()
	h.clearRoleMembers()
	helpers.AllowMe(h, types.ComponentRbacResource(), "roles.search")
	helpers.AllowMe(h, types.RoleRbacResource(0), "read")

	rr := make([]*types.Role, 4)
	for i := range rr {
		rr[i] = h.repoMakeRole(fmt.Sprintf("held by %d", i))
		for m := 0; m < i; m++ {
			h.createRoleMember(h.createUserWithEmail(h.randEmail()).ID, rr[i].ID)
		}
	}

	// counted, they would lift "held by 0" above "held by 1"
	for range 2 {
		gone := h.createUser(&types.User{Email: h.randEmail(), DeletedAt: &[]time.Time{time.Now()}[0]})
		h.createRoleMember(gone.ID, rr[0].ID)
	}

	// roles that cannot hold members rank below the ones with none
	h.repoMakeRole("closed", "authenticated")
	h.createRole(&types.Role{
		Name:   "contextual",
		Handle: "ctx_" + rs(),
		Meta:   &types.RoleMeta{Context: &types.RoleContext{Expr: "resource.ownedBy == userID"}},
	})

	var aux struct {
		Response struct {
			Filter struct{ NextPage *string }
			Set    []struct{ Name string }
		}
	}

	names := func() (out []string) {
		for _, r := range aux.Response.Set {
			out = append(out, r.Name)
		}
		return
	}

	h.apiInit().
		Get("/roles/").
		Query("sort", "memberCount DESC").
		Query("limit", "2").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End().
		JSON(&aux)

	h.a.Equal([]string{"held by 3", "held by 2"}, names())
	h.a.NotNil(aux.Response.Filter.NextPage)

	h.apiInit().
		Get("/roles/").
		Query("limit", "2").
		Query("pageCursor", *aux.Response.Filter.NextPage).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End().
		JSON(&aux)

	h.a.Equal([]string{"held by 1", "held by 0"}, names())

	h.apiInit().
		Get("/roles/").
		Query("limit", "2").
		Query("pageCursor", *aux.Response.Filter.NextPage).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End().
		JSON(&aux)

	h.a.ElementsMatch([]string{"closed", "contextual"}, names())
}

func TestRoleList_filterForbidden(t *testing.T) {
	h := newHelper(t)

	// @todo this can be a problematic test because it leaves
	//       behind roles that are not denied this context
	//       db purge might be needed

	h.repoMakeRole("role")
	f := h.repoMakeRole()

	helpers.AllowMe(h, types.ComponentRbacResource(), "roles.search")
	helpers.DenyMe(h, f.RbacResource(), "read")

	h.apiInit().
		Get("/roles/").
		Query("handle", f.Handle).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.NotPresent(fmt.Sprintf(`$.response.set[? @.handle=="%s"]`, f.Handle))).
		End()
}

func TestRoleCreateForbidden(t *testing.T) {
	h := newHelper(t)

	h.apiInit().
		Post("/roles/").
		Header("Accept", "application/json").
		FormData("name", rs()).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("role.errors.notAllowedToCreate")).
		End()
}

func TestRoleCreateNotUnique(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.ComponentRbacResource(), "role.create")

	role := h.repoMakeRole()
	h.apiInit().
		Post("/roles/").
		Header("Accept", "application/json").
		FormData("name", rs()).
		FormData("handle", role.Handle).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("role.errors.handleNotUnique")).
		End()

	h.apiInit().
		Post("/roles/").
		Header("Accept", "application/json").
		FormData("name", role.Name).
		FormData("handle", "handle_"+rs()).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("role.errors.nameNotUnique")).
		End()

}

func TestRoleCreate(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.ComponentRbacResource(), "role.create")

	h.apiInit().
		Post("/roles/").
		FormData("name", rs()).
		FormData("handle", "handle_"+rs()).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()
}

func TestRoleNeedsAName(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.ComponentRbacResource(), "role.create")
	helpers.AllowMe(h, types.RoleRbacResource(0), "update")

	for _, name := range []string{"", "   "} {
		h.apiInit().
			Post("/roles/").
			Header("Accept", "application/json").
			FormData("name", name).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertError("role.errors.invalidName")).
			End()
	}

	res := h.repoMakeRole()
	h.apiInit().
		Put(fmt.Sprintf("/roles/%d", res.ID)).
		Header("Accept", "application/json").
		FormData("name", "").
		FormData("handle", res.Handle).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("role.errors.invalidName")).
		End()
	h.a.Equal(res.Name, h.lookupRoleByID(res.ID).Name)
}

func TestRoleCreateWithJSON(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.ComponentRbacResource(), "role.create")

	h.clearRoles()

	h.apiInit().
		Post("/roles/").
		Header("Accept", "application/json").
		JSON(fmt.Sprintf(`{ 
			"name": "fake role",
			"handle": "fakeRoleFromJSON",
			"meta": {
				"description": "this is my description",
				"context": {
					"resourceTypes": ["corteza::compose:record"],
					"expr": "userID == resource.ownedBy"	
				}
			}
		 }`)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	r, err := store.LookupRoleByHandle(context.Background(), service.DefaultStore, "fakeRoleFromJSON")
	h.a.NoError(err)
	h.a.NotNil(r.Meta)
	h.a.NotNil(r.Meta.Context)
	h.a.NotEmpty(r.Meta.Context.Resource)
	h.a.Equal("corteza::compose:record", r.Meta.Context.Resource[0])
	h.a.Equal("userID == resource.ownedBy", r.Meta.Context.Expr)
}

func TestRoleUpdateWithJSON(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.ComponentRbacResource(), "role.create")

	h.clearRoles()

	h.noError(store.CreateRole(context.Background(), service.DefaultStore, &types.Role{
		ID:     42,
		Name:   "fix",
		Handle: "fix",
		Meta: &types.RoleMeta{
			Description: "fix",
			Context: &types.RoleContext{
				Resource: []string{"corteza::compose:module"},
				Expr:     "1!=2",
			},
		},
	}))

	h.apiInit().
		Post("/roles/").
		Header("Accept", "application/json").
		JSON(fmt.Sprintf(`{ 
			"name": "fake role",
			"handle": "fakeRoleFromJSON",
			"meta": {
				"description": "this is my description",
				"context": {
					"resourceTypes": ["corteza::compose:record"],
					"expr": "userID == resource.ownedBy"	
				}
			}
		 }`)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	r, err := store.LookupRoleByHandle(context.Background(), service.DefaultStore, "fakeRoleFromJSON")
	h.a.NoError(err)
	h.a.NotNil(r.Meta)
	h.a.NotNil(r.Meta.Context)
	h.a.NotEmpty(r.Meta.Context.Resource)
	h.a.Equal("corteza::compose:record", r.Meta.Context.Resource[0])
	h.a.Equal("userID == resource.ownedBy", r.Meta.Context.Expr)
}

func TestRoleUpdateForbidden(t *testing.T) {
	h := newHelper(t)
	u := h.repoMakeRole()

	h.apiInit().
		Put(fmt.Sprintf("/roles/%d", u.ID)).
		Header("Accept", "application/json").
		FormData("email", h.randEmail()).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("role.errors.notAllowedToUpdate")).
		End()
}

func TestRoleUpdate(t *testing.T) {
	h := newHelper(t)
	res := h.repoMakeRole()
	helpers.AllowMe(h, types.RoleRbacResource(0), "update")

	newName := "updated-" + rs()
	newHandle := "updated-" + rs()

	h.apiInit().
		Put(fmt.Sprintf("/roles/%d", res.ID)).
		FormData("name", newName).
		FormData("handle", newHandle).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	res = h.lookupRoleByID(res.ID)
	h.a.NotNil(res)
	h.a.Equal(newName, res.Name)
	h.a.Equal(newHandle, res.Handle)
}

func TestRoleDeleteForbidden(t *testing.T) {
	h := newHelper(t)
	u := h.repoMakeRole()

	h.apiInit().
		Delete(fmt.Sprintf("/roles/%d", u.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("role.errors.notAllowedToDelete")).
		End()
}

func TestRoleDelete(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.RoleRbacResource(0), "delete")

	res := h.repoMakeRole()

	h.apiInit().
		Delete(fmt.Sprintf("/roles/%d", res.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	res = h.lookupRoleByID(res.ID)
	h.a.NotNil(res)
	h.a.NotNil(res.DeletedAt)
}

func TestRoleUndelete(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.RoleRbacResource(0), "delete")

	res := h.repoMakeRole()

	h.apiInit().
		Post(fmt.Sprintf("/roles/%d/undelete", res.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	res = h.lookupRoleByID(res.ID)
	h.a.NotNil(res)
	h.a.Nil(res.DeletedAt)
}

func TestRoleArchive(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.RoleRbacResource(0), "update")

	res := h.repoMakeRole()

	h.apiInit().
		Post(fmt.Sprintf("/roles/%d/archive", res.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	res = h.lookupRoleByID(res.ID)
	h.a.NotNil(res)
	h.a.NotNil(res.ArchivedAt)
}

func TestRoleUnarchive(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.RoleRbacResource(0), "delete")

	n := time.Now()
	res := h.createRole(&types.Role{
		Name:       "test_role",
		Handle:     "test_role",
		ArchivedAt: &n,
	})

	h.apiInit().
		Post(fmt.Sprintf("/roles/%d/unarchive", res.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	res = h.lookupRoleByID(res.ID)
	h.a.NotNil(res)
	h.a.Nil(res.ArchivedAt)
}

func TestRoleLabels(t *testing.T) {
	h := newHelper(t)
	h.clearRoles()

	helpers.AllowMe(h, types.ComponentRbacResource(), "roles.search")
	helpers.AllowMe(h, types.ComponentRbacResource(), "role.create")
	helpers.AllowMe(h, types.RoleRbacResource(0), "read", "update", "delete")

	var (
		ID uint64
	)

	t.Run("create", func(t *testing.T) {
		var (
			req     = require.New(t)
			payload = &types.Role{}
		)

		helpers.SetLabelsViaAPI(h.apiInit(), t,
			"/roles/",
			types.Role{Name: "Labelled", Labels: map[string]labelTypes.LabelValue{"foo": {Val: "bar"}, "bar": {Val: "42"}}},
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
			payload = &types.Role{}
		)

		helpers.SetLabelsViaAPI(h.apiInit(), t,
			fmt.Sprintf("PUT /roles/%d", ID),
			&types.Role{Name: "Labelled", Labels: map[string]labelTypes.LabelValue{"foo": {Val: "baz"}, "baz": {Val: "123"}}},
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
			set = types.RoleSet{}
		)

		helpers.SearchWithLabelsViaAPI(h.apiInit(), t, "/roles/", &set, url.Values{"labels": []string{"baz=123"}})
		req.NotEmpty(set)
		req.NotNil(set.FindByID(ID))
		req.NotNil(set.FindByID(ID).Labels)
	})
}

func TestMemberList(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.RoleRbacResource(0), "read")

	r := h.repoMakeRole(h.randEmail())
	h.createRoleMember(id.Next(), r.ID)
	h.createRoleMember(id.Next(), r.ID)

	h.apiInit().
		Get(fmt.Sprintf("/roles/%d/members", r.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response`, 2)).
		End()
}

func TestMemberAdd(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.UserRbacResource(0), "read")
	helpers.AllowMe(h, types.RoleRbacResource(0), "members.manage")

	r := h.repoMakeRole(h.randEmail())
	u := h.createUserWithEmail(h.randEmail())

	h.apiInit().
		Post(fmt.Sprintf("/roles/%d/member/%d", r.ID, u.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()
}

func TestMemberAdd_denied(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.UserRbacResource(0), "read")

	r := h.repoMakeRole(h.randEmail())
	u := h.createUserWithEmail(h.randEmail())

	h.apiInit().
		Post(fmt.Sprintf("/roles/%d/member/%d", r.ID, u.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("role.errors.notAllowedToManageMembers")).
		End()
}

func TestMemberRemove(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.UserRbacResource(0), "read")
	helpers.AllowMe(h, types.RoleRbacResource(0), "members.manage")

	r := h.repoMakeRole(h.randEmail())
	u := h.createUserWithEmail(h.randEmail())

	h.apiInit().
		Post(fmt.Sprintf("/roles/%d/member/%d", r.ID, u.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()
}

func TestMemberRemove_denied(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.UserRbacResource(0), "read")

	r := h.repoMakeRole(h.randEmail())
	u := h.createUserWithEmail(h.randEmail())

	h.apiInit().
		Post(fmt.Sprintf("/roles/%d/member/%d", r.ID, u.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("role.errors.notAllowedToManageMembers")).
		End()
}

// Listing the roles of another user tells as much as reading the user, so
// it takes the permission to read them
func TestRoleList_byForeignMemberForbidden(t *testing.T) {
	h := newHelper(t)
	u := h.createUserWithEmail("member-" + rs() + "@example.tld")

	helpers.AllowMe(h, types.ComponentRbacResource(), "roles.search")
	helpers.DenyMe(h, types.UserRbacResource(0), "read")

	h.apiInit().
		Get("/roles/").
		Query("memberID", fmt.Sprintf("%d", u.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("role.errors.notAllowedToRead")).
		End()
}

func TestRoleList_byOwnMember(t *testing.T) {
	h := newHelper(t)

	helpers.AllowMe(h, types.ComponentRbacResource(), "roles.search")
	helpers.DenyMe(h, types.UserRbacResource(0), "read")

	h.apiInit().
		Get("/roles/").
		Query("memberID", fmt.Sprintf("%d", h.cUser.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()
}
