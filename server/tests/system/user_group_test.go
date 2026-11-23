package system

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	jsonpath "github.com/steinfletcher/apitest-jsonpath"
)

// userGroupTree stores a root group with a child and a grandchild and registers
// them with the org tree the way the service does on startup
func (h helper) userGroupTree() (root, child, grandchild *types.UserGroup) {
	ctx := context.Background()
	h.noError(store.TruncateUserGroups(ctx, service.DefaultStore))

	mk := func(handle string, parent *types.UserGroup) *types.UserGroup {
		g := &types.UserGroup{ID: id.Next(), Handle: handle, CreatedAt: time.Now(), Config: &types.UserGroupConfig{}}
		if parent != nil {
			g.Config.Paths = []types.UserGroupPath{{SelfID: parent.ID, Name: "reports to"}}
		}
		h.noError(store.CreateUserGroup(ctx, service.DefaultStore, g))
		return g
	}

	root = mk("ug_root", nil)
	child = mk("ug_child", root)
	grandchild = mk("ug_grandchild", child)

	paths := func(g *types.UserGroup) (pp []rbac.GroupNodePath) {
		for _, p := range g.Config.Paths {
			pp = append(pp, rbac.GroupNodePath{SelfID: id.MustNumID(p.SelfID), Name: p.Name})
		}
		return
	}

	h.noError(rbac.Global().UpdateUserGroups(
		rbac.ConvUserGroup(id.MustNumID(root.ID), root.Handle, nil, nil, nil),
		rbac.ConvUserGroup(id.MustNumID(child.ID), child.Handle, nil, nil, paths(child)),
		rbac.ConvUserGroup(id.MustNumID(grandchild.ID), grandchild.Handle, nil, nil, paths(grandchild)),
	))

	return
}

func (h helper) userGroupUpdatePayload(g *types.UserGroup, parent *types.UserGroup) string {
	return helpers.JSON(map[string]interface{}{
		"handle": g.Handle,
		"config": map[string]interface{}{
			"path": []map[string]interface{}{
				{"selfID": fmt.Sprintf("%d", parent.ID), "name": "reports to"},
			},
		},
	})
}

func TestUserGroupDelete_withChildGroups(t *testing.T) {
	h := newHelper(t)
	_, child, _ := h.userGroupTree()
	defer func() { _ = rbac.Global().UpdateUserGroups() }()

	helpers.AllowMe(h, types.UserGroupRbacResource(0), "read", "delete")

	h.apiInit().
		Delete(fmt.Sprintf("/user-groups/%d", child.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("user-group.errors.hasChildGroups")).
		End()

	// the refused delete must not leave the group soft-deleted
	g, err := store.LookupUserGroupByID(context.Background(), service.DefaultStore, child.ID)
	h.noError(err)
	h.a.Nil(g.DeletedAt)
}

func TestUserGroupDelete_withMembers(t *testing.T) {
	h := newHelper(t)
	_, _, grandchild := h.userGroupTree()
	defer func() { _ = rbac.Global().UpdateUserGroups() }()

	h.clearUsers()
	h.createUser(&types.User{Email: "member@example.tld", Handle: "member", UserGroupID: grandchild.ID})

	helpers.AllowMe(h, types.UserGroupRbacResource(0), "read", "delete")

	h.apiInit().
		Delete(fmt.Sprintf("/user-groups/%d", grandchild.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("user-group.errors.hasMembers")).
		End()

	g, err := store.LookupUserGroupByID(context.Background(), service.DefaultStore, grandchild.ID)
	h.noError(err)
	h.a.Nil(g.DeletedAt)
}

func TestUserGroupDelete_leaf(t *testing.T) {
	h := newHelper(t)
	_, _, grandchild := h.userGroupTree()
	defer func() { _ = rbac.Global().UpdateUserGroups() }()

	helpers.AllowMe(h, types.UserGroupRbacResource(0), "read", "delete")

	h.apiInit().
		Delete(fmt.Sprintf("/user-groups/%d", grandchild.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	g, err := store.LookupUserGroupByID(context.Background(), service.DefaultStore, grandchild.ID)
	h.noError(err)
	h.a.NotNil(g.DeletedAt)
}

func TestUserGroupUpdate_cyclicParent(t *testing.T) {
	h := newHelper(t)
	_, child, grandchild := h.userGroupTree()
	defer func() { _ = rbac.Global().UpdateUserGroups() }()

	helpers.AllowMe(h, types.UserGroupRbacResource(0), "read", "update")

	// child would report to its own grandchild
	h.apiInit().
		Put(fmt.Sprintf("/user-groups/%d", child.ID)).
		Header("Accept", "application/json").
		Header("Content-Type", "application/json").
		Body(h.userGroupUpdatePayload(child, grandchild)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("user-group.errors.cyclicPath")).
		End()

	// a group can not report to itself either
	h.apiInit().
		Put(fmt.Sprintf("/user-groups/%d", child.ID)).
		Header("Accept", "application/json").
		Header("Content-Type", "application/json").
		Body(h.userGroupUpdatePayload(child, child)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("user-group.errors.cyclicPath")).
		End()
}

func TestUserGroupUpdate_reparent(t *testing.T) {
	h := newHelper(t)
	root, _, grandchild := h.userGroupTree()
	defer func() { _ = rbac.Global().UpdateUserGroups() }()

	helpers.AllowMe(h, types.UserGroupRbacResource(0), "read", "update")

	// moving the grandchild directly under the root is a valid change
	h.apiInit().
		Put(fmt.Sprintf("/user-groups/%d", grandchild.ID)).
		Header("Accept", "application/json").
		Header("Content-Type", "application/json").
		Body(h.userGroupUpdatePayload(grandchild, root)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	g, err := store.LookupUserGroupByID(context.Background(), service.DefaultStore, grandchild.ID)
	h.noError(err)
	h.a.Equal(root.ID, g.Config.Paths[0].SelfID)
}

// TL;DR: listing user groups by ID returns those groups.
// Example: the IDs reached the query JSON-quoted ("\"123\""), which matched
// nothing on SQLite and failed the whole query on PostgreSQL.
func TestUserGroupList_byID(t *testing.T) {
	h := newHelper(t)
	_, child, grandchild := h.userGroupTree()
	defer func() { _ = rbac.Global().UpdateUserGroups() }()

	helpers.AllowMe(h, types.ComponentRbacResource(), "user-groups.search")
	helpers.AllowMe(h, types.UserGroupRbacResource(0), "read")

	h.apiInit().
		Get("/user-groups/").
		Query("userGroupID", fmt.Sprintf("%d", child.ID)).
		Query("userGroupID", fmt.Sprintf("%d", grandchild.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response.set`, 2)).
		End()
}

// TL;DR: a user group list carries each group's live users and sorts by them.
// Example: groups of 2, 1 and 0 live users, one more user deleted in the
// smallest, sort by memberCount descending as 2, 1, 0 across two pages.
func TestUserGroupList_memberCount(t *testing.T) {
	h := newHelper(t)
	root, child, grandchild := h.userGroupTree()
	defer func() { _ = rbac.Global().UpdateUserGroups() }()

	h.clearUsers()
	helpers.AllowMe(h, types.ComponentRbacResource(), "user-groups.search")
	helpers.AllowMe(h, types.UserGroupRbacResource(0), "read")

	for range 2 {
		h.createUser(&types.User{Email: h.randEmail(), UserGroupID: child.ID})
	}
	h.createUser(&types.User{Email: h.randEmail(), UserGroupID: root.ID})
	h.createUser(&types.User{Email: h.randEmail(), UserGroupID: grandchild.ID, DeletedAt: &[]time.Time{time.Now()}[0]})

	var aux struct {
		Response struct {
			Filter struct{ NextPage *string }
			Set    []struct {
				UserGroupID string
				MemberCount int
			}
		}
	}

	ids := func() (out []string) {
		for _, g := range aux.Response.Set {
			out = append(out, fmt.Sprintf("%s:%d", g.UserGroupID, g.MemberCount))
		}
		return
	}

	h.apiInit().
		Get("/user-groups/").
		Query("sort", "memberCount DESC").
		Query("limit", "2").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End().
		JSON(&aux)

	h.a.Equal([]string{fmt.Sprintf("%d:2", child.ID), fmt.Sprintf("%d:1", root.ID)}, ids())
	h.a.NotNil(aux.Response.Filter.NextPage)

	h.apiInit().
		Get("/user-groups/").
		Query("limit", "2").
		Query("pageCursor", *aux.Response.Filter.NextPage).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End().
		JSON(&aux)

	h.a.Equal([]string{fmt.Sprintf("%d:0", grandchild.ID)}, ids())
}

func TestUserGroupDelete_afterMemberDeleted(t *testing.T) {
	h := newHelper(t)
	_, _, grandchild := h.userGroupTree()
	defer func() { _ = rbac.Global().UpdateUserGroups() }()

	h.clearUsers()
	u := h.createUser(&types.User{Email: "member@example.tld", Handle: "member", UserGroupID: grandchild.ID})
	h.noError(rbac.Global().AssignGroupMembers(id.MustNumID(grandchild.ID), id.MustNumID(u.ID)))

	helpers.AllowMe(h, types.UserGroupRbacResource(0), "read", "delete")
	helpers.AllowMe(h, types.UserRbacResource(0), "read", "delete")

	h.apiInit().
		Delete(fmt.Sprintf("/users/%d", u.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	h.apiInit().
		Delete(fmt.Sprintf("/user-groups/%d", grandchild.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	g, err := store.LookupUserGroupByID(context.Background(), service.DefaultStore, grandchild.ID)
	h.noError(err)
	h.a.NotNil(g.DeletedAt)
}

func TestUserGroupDelete_refusedByTreeWritesNothing(t *testing.T) {
	h := newHelper(t)
	_, _, grandchild := h.userGroupTree()
	defer func() { _ = rbac.Global().UpdateUserGroups() }()

	h.clearUsers()
	h.noError(rbac.Global().AssignGroupMembers(id.MustNumID(grandchild.ID), id.MustNumID(id.Next())))

	helpers.AllowMe(h, types.UserGroupRbacResource(0), "read", "delete")

	h.apiInit().
		Delete(fmt.Sprintf("/user-groups/%d", grandchild.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(jsonpath.Present("$.error")).
		End()

	g, err := store.LookupUserGroupByID(context.Background(), service.DefaultStore, grandchild.ID)
	h.noError(err)
	h.a.Nil(g.DeletedAt)
}

func TestUserUndelete_returnsToGroup(t *testing.T) {
	h := newHelper(t)
	_, _, grandchild := h.userGroupTree()
	defer func() { _ = rbac.Global().UpdateUserGroups() }()

	h.clearUsers()
	u := h.createUser(&types.User{Email: "member@example.tld", Handle: "member", UserGroupID: grandchild.ID})
	h.noError(rbac.Global().AssignGroupMembers(id.MustNumID(grandchild.ID), id.MustNumID(u.ID)))

	helpers.AllowMe(h, types.UserRbacResource(0), "read", "delete")

	h.apiInit().Delete(fmt.Sprintf("/users/%d", u.ID)).Expect(t).Status(http.StatusOK).Assert(helpers.AssertNoErrors).End()
	h.a.Error(rbac.Global().RemoveGroupMembers(id.MustNumID(grandchild.ID), id.MustNumID(u.ID)), "a deleted user is in no group")

	h.apiInit().Post(fmt.Sprintf("/users/%d/undelete", u.ID)).Expect(t).Status(http.StatusOK).Assert(helpers.AssertNoErrors).End()
	h.a.NoError(rbac.Global().RemoveGroupMembers(id.MustNumID(grandchild.ID), id.MustNumID(u.ID)), "an undeleted user is back in their group")
}
