package system

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	jsonpath "github.com/steinfletcher/apitest-jsonpath"
)

// TL;DR: a project list asked for incMembers carries each chain's members on
// every row, a revision the members of its root.
// Example: a member of the root is listed on the root and on its revision; a
// project with none carries an empty list; without the flag there is none.
func TestProjectList_incMembers(t *testing.T) {
	h := newHelper(t)
	ctx := context.Background()
	helpers.AllowMe(h, types.ComponentRbacResource(), "projects.search")
	helpers.AllowMe(h, types.ProjectRbacResource(0), "read")

	root := &types.Project{ID: id.Next(), Handle: "root_" + rs(), Status: types.ProjectStatusDraft, CreatedAt: time.Now()}
	rev := &types.Project{ID: id.Next(), ProjectID: root.ID, Handle: "rev_" + rs(), Status: types.ProjectStatusDraft, CreatedAt: time.Now()}
	lone := &types.Project{ID: id.Next(), Handle: "lone_" + rs(), Status: types.ProjectStatusDraft, CreatedAt: time.Now()}
	h.noError(store.CreateProject(ctx, service.DefaultStore, root, rev, lone))

	u := h.createUserWithEmail(h.randEmail())
	h.noError(store.CreateProjectMember(ctx, service.DefaultStore, &types.ProjectMember{
		ID: id.Next(), ProjectID: root.ID, UserID: u.ID, Role: "builder", CreatedAt: time.Now(),
	}))

	members := func(p *types.Project) string {
		return fmt.Sprintf(`$.response.set[?(@.projectID=="%d")].members`, p.ID)
	}
	member := fmt.Sprintf("%d", u.ID)

	h.apiInit().
		Get("/projects/").
		Query("incMembers", "true").
		Query("limit", "1000").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Contains(members(root)+"[*].userID", member)).
		Assert(jsonpath.Contains(members(rev)+"[*].userID", member)).
		Assert(jsonpath.Len(members(lone)+"[*]", 0)).
		End()

	h.apiInit().
		Get("/projects/").
		Query("limit", "1000").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.NotPresent(members(root) + "[0]")).
		End()
}

// TL;DR: a project list asked for incLastAction carries when an action was
// last logged on each chain, to a caller who may read the action log.
// Example: of two actions on a chain the newer one is its time; a project with
// none has no time; without action-log read access no row has one.
func TestProjectList_incLastAction(t *testing.T) {
	h := newHelper(t)
	ctx := context.Background()
	helpers.AllowMe(h, types.ComponentRbacResource(), "projects.search")
	helpers.AllowMe(h, types.ProjectRbacResource(0), "read")

	busy := &types.Project{ID: id.Next(), Handle: "busy_" + rs(), Status: types.ProjectStatusDraft, CreatedAt: time.Now()}
	quiet := &types.Project{ID: id.Next(), Handle: "quiet_" + rs(), Status: types.ProjectStatusDraft, CreatedAt: time.Now()}
	h.noError(store.CreateProject(ctx, service.DefaultStore, busy, quiet))

	older := time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)
	newer := time.Date(2026, 3, 2, 11, 30, 0, 0, time.UTC)
	for _, at := range []time.Time{newer, older} {
		h.noError(store.CreateActionlog(ctx, service.DefaultStore, &actionlog.Action{
			ID: id.Next(), Timestamp: at, Resource: "corteza::system:project/" + fmt.Sprint(busy.ID),
			Action: "update", ResourceProjectID: busy.ID,
		}))
	}

	last := func(p *types.Project) string {
		return fmt.Sprintf(`$.response.set[?(@.projectID=="%d")].lastActionAt`, p.ID)
	}

	h.apiInit().
		Get("/projects/").
		Query("incLastAction", "true").
		Query("limit", "1000").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.NotPresent(last(busy))).
		Assert(jsonpath.NotPresent(last(quiet))).
		End()

	helpers.AllowMe(h, types.ComponentRbacResource(), "action-log.read")

	h.apiInit().
		Get("/projects/").
		Query("incLastAction", "true").
		Query("limit", "1000").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Contains(last(busy), newer.Format(time.RFC3339))).
		Assert(jsonpath.NotPresent(last(quiet))).
		End()
}

// TL;DR: a role list asked for incMembers carries each role's direct members,
// users and groups alike, as MemberList answers them.
// Example: a role held by a user and a group lists the user in memberIDs and
// the group in memberGroupIDs; a role held by no one lists none; without the
// flag there is no list.
func TestRoleList_incMembers(t *testing.T) {
	h := newHelper(t)
	ctx := context.Background()
	helpers.AllowMe(h, types.ComponentRbacResource(), "roles.search")
	helpers.AllowMe(h, types.RoleRbacResource(0), "read")

	r := h.repoMakeRole(h.randEmail())
	empty := h.repoMakeRole(h.randEmail())

	u := h.createUserWithEmail(h.randEmail())
	h.createRoleMember(u.ID, r.ID)

	g := &types.UserGroup{ID: id.Next(), Handle: "g_" + rs(), CreatedAt: time.Now(), Config: &types.UserGroupConfig{}}
	h.noError(store.CreateUserGroup(ctx, service.DefaultStore, g))
	h.noError(store.CreateRoleMember(ctx, service.DefaultStore, &types.RoleMember{
		RoleID:   r.ID,
		Resource: fmt.Sprintf("corteza::system:user-group/%d", g.ID),
	}))

	ids := func(roleID uint64) string {
		return fmt.Sprintf(`$.response.set[?(@.roleID=="%d")].memberIDs`, roleID)
	}
	groupIDs := func(roleID uint64) string {
		return fmt.Sprintf(`$.response.set[?(@.roleID=="%d")].memberGroupIDs`, roleID)
	}

	h.apiInit().
		Get("/roles/").
		Query("incMembers", "true").
		Query("limit", "1000").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Contains(ids(r.ID)+"[*]", fmt.Sprintf("%d", u.ID))).
		Assert(jsonpath.Len(ids(r.ID)+"[*]", 1)).
		Assert(jsonpath.Contains(groupIDs(r.ID)+"[*]", fmt.Sprintf("%d", g.ID))).
		Assert(jsonpath.NotPresent(ids(empty.ID) + "[0]")).
		End()

	h.apiInit().
		Get("/roles/").
		Query("limit", "1000").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.NotPresent(ids(r.ID) + "[0]")).
		End()
}
