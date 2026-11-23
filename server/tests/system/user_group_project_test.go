package system

import (
	"context"
	"fmt"
	"net/http"
	"strings"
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

// projectGroup stores a user group of the chain whose root is given, under the
// default group, and registers it with the org tree.
func (h helper) projectGroup(rootID uint64, parent *types.UserGroup) *types.UserGroup {
	g := &types.UserGroup{
		ID: id.Next(), Handle: "pg_" + rs(), ProjectID: rootID, CreatedAt: time.Now(),
		Meta:   &types.UserGroupMeta{Short: "Hiring team"},
		Config: &types.UserGroupConfig{Paths: []types.UserGroupPath{{SelfID: parent.ID}}},
	}
	h.noError(store.CreateUserGroup(context.Background(), service.DefaultStore, g))
	_ = rbac.Global().AddNode(id.MustNumID(g.ID), g.Handle, rbac.GroupNodePath{SelfID: id.MustNumID(parent.ID)})
	return g
}

func (h helper) userGroupOf(userID uint64) uint64 {
	u, err := store.LookupUserByID(context.Background(), service.DefaultStore, userID)
	h.noError(err)
	return u.UserGroupID
}

func TestUserGroupProjectCreateIsOnTheRoot(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.ComponentRbacResource(), "user-group.create", "user-groups.search")
	helpers.AllowMe(h, types.UserGroupRbacResource(0), "read")

	root, draft := h.repoMakeProjectChain()

	h.apiInit().
		Post("/user-groups/").
		Header("Accept", "application/json").
		JSON(helpers.JSON(map[string]interface{}{
			"projectID": fmt.Sprint(draft.ID),
			"meta":      map[string]interface{}{"short": "Hiring team"},
		})).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal(`$.response.projectID`, fmt.Sprint(root.ID))).
		End()

	h.apiInit().
		Get("/user-groups/").
		Query("projectID", fmt.Sprint(draft.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(jsonpath.Len(`$.response.set`, 1)).
		End()
}

// defaultGroup is the group the service puts new users in.
func (h helper) defaultGroup() *types.UserGroup {
	h.defaultUserGroup()
	gid, err := service.DefaultAuthClient.DefaultUserGroupID(context.Background())
	h.noError(err)
	g, err := store.LookupUserGroupByID(context.Background(), service.DefaultStore, gid)
	h.noError(err)
	_ = rbac.Global().AddNode(id.MustNumID(g.ID), g.Handle)
	return g
}

func TestUserGroupProjectMemberAddRefusesAnOrganisationGroupsMember(t *testing.T) {
	h := newHelper(t)
	def := h.defaultGroup()
	helpers.AllowMe(h, types.UserGroupRbacResource(0), "read", "members.manage")
	helpers.AllowMe(h, types.UserRbacResource(0), "read")

	root, _ := h.repoMakeProjectChain()
	group := h.projectGroup(root.ID, def)
	org := h.projectGroup(0, def)

	under := []rbac.GroupNodePath{{SelfID: id.MustNumID(def.ID)}}
	h.noError(rbac.Global().UpdateUserGroups(
		rbac.ConvUserGroup(id.MustNumID(def.ID), def.Handle, nil, nil, nil),
		rbac.ConvUserGroup(id.MustNumID(group.ID), group.Handle, nil, nil, under),
		rbac.ConvUserGroup(id.MustNumID(org.ID), org.Handle, nil, nil, under),
	))
	defer func() { _ = rbac.Global().UpdateUserGroups() }()

	staff := h.createUser(&types.User{Email: "staff_" + rs() + "@us.er", UserGroupID: org.ID})
	endUser := h.createUser(&types.User{Email: "end_" + rs() + "@us.er", UserGroupID: def.ID})

	h.apiInit().
		Post(fmt.Sprintf("/user-groups/%d/member/%d", group.ID, staff.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("user-group.errors.memberNotInProject")).
		End()
	h.a.Equal(org.ID, h.userGroupOf(staff.ID), "staff stay in their organisation group")

	h.apiInit().
		Post(fmt.Sprintf("/user-groups/%d/member/%d", group.ID, endUser.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()
	h.a.Equal(group.ID, h.userGroupOf(endUser.ID))

	h.apiInit().
		Delete(fmt.Sprintf("/user-groups/%d/member/%d", group.ID, endUser.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()
	h.a.Equal(def.ID, h.userGroupOf(endUser.ID), "leaving puts them back in the default group")
}

func TestUserGroupProjectRoleListsGroupsApart(t *testing.T) {
	h := newHelper(t)
	def := h.defaultUserGroup()
	helpers.AllowMe(h, types.ComponentRbacResource(), "roles.search")
	helpers.AllowMe(h, types.RoleRbacResource(0), "read")

	root, _ := h.repoMakeProjectChain()
	group := h.projectGroup(root.ID, def)
	user := h.createUserWithEmail("holder_" + rs() + "@us.er")

	r := h.repoMakeRole()
	r.ProjectID = root.ID
	h.noError(store.UpdateRole(context.Background(), service.DefaultStore, r))
	h.noError(store.CreateRoleMember(context.Background(), service.DefaultStore,
		&types.RoleMember{RoleID: r.ID, Resource: fmt.Sprintf("corteza::system:user-group/%d", group.ID)},
		&types.RoleMember{RoleID: r.ID, Resource: fmt.Sprintf("corteza::system:user/%d", user.ID)},
	))

	h.apiInit().
		Get("/roles/").
		Query("projectID", fmt.Sprint(root.ID)).
		Query("incMembers", "true").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal(`$.response.set[0].memberIDs`, []interface{}{fmt.Sprint(user.ID)})).
		Assert(jsonpath.Equal(`$.response.set[0].memberGroupIDs`, []interface{}{fmt.Sprint(group.ID)})).
		End()
}

// inTree tells whether the org tree holds the group, leaving it out if it did.
func inTree(g *types.UserGroup) bool {
	err := rbac.Global().RemoveNode(id.MustNumID(g.ID))
	return err == nil || !strings.Contains(err.Error(), "not indexed")
}

func TestUserGroupProjectDeleteTakesGroupsOutOfTheTree(t *testing.T) {
	h := newHelper(t)
	def := h.defaultGroup()
	defer func() { _ = rbac.Global().UpdateUserGroups() }()
	helpers.AllowMe(h, types.ProjectRbacResource(0), "read", "delete")

	root, _ := h.repoMakeProjectChain()
	// The nested group is the older one, so the store lists it first.
	sub := h.projectGroup(root.ID, def)
	team := h.projectGroup(root.ID, def)
	sub.Config.Paths = []types.UserGroupPath{{SelfID: team.ID}}
	h.noError(store.UpdateUserGroup(context.Background(), service.DefaultStore, sub))
	m := h.createUser(&types.User{Email: "pg_" + rs() + "@us.er", UserGroupID: sub.ID})
	h.noError(rbac.Global().UpdateUserGroups(
		rbac.ConvUserGroup(id.MustNumID(def.ID), def.Handle, nil, nil, nil),
		rbac.ConvUserGroup(id.MustNumID(team.ID), team.Handle, nil, nil, []rbac.GroupNodePath{{SelfID: id.MustNumID(def.ID)}}),
		rbac.ConvUserGroup(id.MustNumID(sub.ID), sub.Handle, []id.ID{id.MustNumID(m.ID)}, nil, []rbac.GroupNodePath{{SelfID: id.MustNumID(team.ID)}}),
	))

	h.apiInit().
		Delete(fmt.Sprintf("/projects/%d", root.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	h.a.Equal(def.ID, h.userGroupOf(m.ID))
	h.a.False(inTree(sub), "the nested group is out of the tree")
	h.a.False(inTree(team), "the group above it is out of the tree")

	h.apiInit().
		Post(fmt.Sprintf("/projects/%d/undelete", root.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	h.a.True(inTree(sub), "a restore puts the nested group back")
	h.a.True(inTree(team), "a restore puts the group above it back")
}
