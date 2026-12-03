package service

import (
	"context"
	"testing"
	"time"

	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/projectaccess"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// Who works on a project is read off the chain root's member rows, for any
// version of it: every member, and as builders those whose role's matrix
// allows edit on the build stage. A removed member drops out once the cache
// is forgotten.
func TestProjectAccessIndex(t *testing.T) {
	ctx, s := newScenarioTestStore(t)

	root := &types.Project{ID: nextID(), Handle: "acc_root", Status: types.ProjectStatusActive, CreatedAt: *now()}
	rev := &types.Project{ID: nextID(), ProjectID: root.ID, Handle: "acc_root-rev1", Status: types.ProjectStatusDraft, CreatedAt: *now()}
	require.NoError(t, store.CreateProject(ctx, s, root, rev))

	const builder, approver, gone, owner = 11, 12, 13, 14
	for _, m := range []*types.ProjectMember{
		{ID: nextID(), ProjectID: root.ID, UserID: builder, Role: types.ProjectMemberRoleBuilder, CreatedAt: *now()},
		{ID: nextID(), ProjectID: root.ID, UserID: owner, Role: types.ProjectMemberRoleProjectOwner, CreatedAt: *now()},
		{ID: nextID(), ProjectID: root.ID, UserID: approver, Role: types.ProjectMemberRoleExecutiveAuthority, CreatedAt: *now()},
		{ID: nextID(), ProjectID: root.ID, UserID: gone, Role: types.ProjectMemberRoleBuilder, CreatedAt: *now(), DeletedAt: now()},
	} {
		require.NoError(t, store.CreateProjectMember(ctx, s, m))
	}

	x := newProjectAccessIndex(s)
	for _, id := range []uint64{root.ID, rev.ID} {
		a := x.lookup(id)
		require.ElementsMatch(t, []uint64{builder, approver, owner}, a.Members, "every live member, on every version")
		require.ElementsMatch(t, []uint64{builder, owner}, a.Builders, "executive-authority reads and grants; it does not build")
		require.ElementsMatch(t, []uint64{builder, owner}, a.SectionEditors["context.policies"], "a section's editors follow the matrix too")
		require.Equal(t, []uint64{owner}, a.SetupEditors, "and so does who manages the members")
	}

	require.Empty(t, x.lookup(nextID()).Members, "a project that does not exist has nobody")

	require.True(t, x.lookup(rev.ID).Draft, "the draft version is a draft")
	require.False(t, x.lookup(root.ID).Draft, "the live one is not")
	rev2 := &types.Project{ID: nextID(), ProjectID: root.ID, Handle: "acc_root-rev2", Status: types.ProjectStatusDraft, CreatedAt: *now()}
	require.NoError(t, store.CreateProject(ctx, s, rev2))
	require.True(t, x.lookup(rev2.ID).Draft, "a version newer than the snapshot is read")

	m, err := store.LookupProjectMemberByProjectIDUserIDRole(ctx, s, root.ID, approver, types.ProjectMemberRoleExecutiveAuthority)
	require.NoError(t, err)
	m.DeletedAt = now()
	require.NoError(t, store.UpdateProjectMember(ctx, s, m))

	require.Contains(t, x.lookup(rev.ID).Members, uint64(approver), "cached until forgotten")
	x.forget()
	require.NotContains(t, x.lookup(rev.ID).Members, uint64(approver))

	x.ttl = time.Nanosecond
	require.NoError(t, store.CreateProjectMember(ctx, s, &types.ProjectMember{ID: nextID(), ProjectID: root.ID, UserID: approver, Role: types.ProjectMemberRoleBuilder, CreatedAt: *now()}))
	require.Contains(t, x.lookup(root.ID).Builders, uint64(approver), "an expired entry is read again")

	// An end-user of the project works with its members, and they with them.
	const endUser = 21
	role := &types.Role{ID: nextID(), ProjectID: rev.ID, Handle: "proj_acc_end_user", Name: "End user", CreatedAt: *now()}
	require.NoError(t, store.CreateRole(ctx, s, role))
	require.NoError(t, store.CreateRoleMember(ctx, s, &types.RoleMember{RoleID: role.ID, Resource: "corteza::system:user/21"}))
	x.forget()

	require.ElementsMatch(t, []uint64{builder, approver, owner}, x.coWorkers(endUser), "an end-user's co-workers are the project's members")
	require.Contains(t, x.coWorkers(builder), uint64(builder), "a member works with the members")
	require.Empty(t, x.coWorkers(999), "somebody in no project works with nobody")

	// Someone added to End users with no role works with the members too.
	const added = 22
	require.NoError(t, store.CreateProjectEndUser(ctx, s, &types.ProjectEndUser{ID: nextID(), ProjectID: root.ID, UserID: added, CreatedAt: *now()}))
	x.forget()
	require.ElementsMatch(t, []uint64{builder, approver, owner}, x.coWorkers(added), "an End users record makes an end-user")
	require.NotContains(t, x.coWorkers(builder), uint64(added), "and opens no member to them")

	// So does a member of one of the project's user groups.
	grp := &types.UserGroup{ID: nextID(), ProjectID: root.ID, Handle: "acc_crew", CreatedAt: *now()}
	require.NoError(t, store.CreateUserGroup(ctx, s, grp))
	inGroup := &types.User{ID: nextID(), Email: "acc-crew@test.local", Handle: "acc_crew_member", UserGroupID: grp.ID, CreatedAt: *now()}
	require.NoError(t, store.CreateUser(ctx, s, inGroup))
	x.forget()
	require.ElementsMatch(t, []uint64{builder, approver, owner}, x.coWorkers(inGroup.ID), "a user group's member is an end-user")
	require.NotContains(t, x.coWorkers(builder), inGroup.ID, "and opens no member to them")

	require.Subset(t, x.anyMembers(), []uint64{builder, approver}, "members of some project")
	require.NotContains(t, x.anyMembers(), uint64(endUser), "end-users not among them")

	require.True(t, x.buildsAnywhere(builder), "a builder builds somewhere")
	require.False(t, x.buildsAnywhere(endUser), "an end-user builds nowhere")
	require.False(t, x.buildsAnywhere(gone), "a removed builder builds nowhere")
}

// A namespace's project is read once; a standalone namespace is read again
// only after the TTL, not on every permission check that asks about it.
func TestProjectAccessIndexNamespaces(t *testing.T) {
	ctx, s := newScenarioTestStore(t)

	p := &types.Project{ID: nextID(), Handle: "acc_ns", Status: types.ProjectStatusActive, CreatedAt: *now()}
	require.NoError(t, store.CreateProject(ctx, s, p))

	inProject := &composeTypes.Namespace{ID: nextID(), ProjectID: p.ID, Slug: "acc_ns_project", Name: "in project", CreatedAt: *now()}
	alone := &composeTypes.Namespace{ID: nextID(), Slug: "acc_ns_alone", Name: "alone", CreatedAt: *now()}
	require.NoError(t, store.CreateComposeNamespace(ctx, s, inProject, alone))

	x := newProjectAccessIndex(s)
	require.Equal(t, p.ID, x.namespaceProject(inProject.ID))
	require.Zero(t, x.namespaceProject(alone.ID), "a standalone namespace belongs to no project")

	alone.ProjectID = p.ID
	require.NoError(t, store.UpdateComposeNamespace(ctx, s, alone))
	require.Zero(t, x.namespaceProject(alone.ID), "a standalone namespace is not read on every check")

	x.ttl = time.Nanosecond
	require.Equal(t, p.ID, x.namespaceProject(alone.ID), "it is read again once the TTL passes")
}

// What a member reads follows their roles' matrices: a version's sections by
// that version's, what belongs to the whole chain by the live version's.
// Edit includes read.
func TestProjectAccessIndexReaders(t *testing.T) {
	ctx, s := newScenarioTestStore(t)

	const builder, dpo = 21, 22
	root := &types.Project{ID: nextID(), Handle: "readers_root", Status: types.ProjectStatusActive, CreatedAt: *now()}
	root.Config.Roles = map[types.ProjectMemberRole]types.ProjectRoleMatrix{
		types.ProjectMemberRoleBuilder: {"manage": {}},
	}
	rev := &types.Project{ID: nextID(), ProjectID: root.ID, Handle: "readers_root-rev1", Status: types.ProjectStatusDraft, CreatedAt: *now()}
	rev.Config.Roles = map[types.ProjectMemberRole]types.ProjectRoleMatrix{
		types.ProjectMemberRoleBuilder: {
			"context":          {},
			"context.policies": {types.ProjectCapabilityEdit},
			"manage":           {types.ProjectCapabilityRead},
		},
	}
	require.NoError(t, store.CreateProject(ctx, s, root, rev))
	for _, m := range []*types.ProjectMember{
		{ID: nextID(), ProjectID: root.ID, UserID: builder, Role: types.ProjectMemberRoleBuilder, CreatedAt: *now()},
		{ID: nextID(), ProjectID: root.ID, UserID: dpo, Role: types.ProjectMemberRoleDataProtectionOfficer, CreatedAt: *now()},
	} {
		require.NoError(t, store.CreateProjectMember(ctx, s, m))
	}

	x := newProjectAccessIndex(s)
	draft := x.lookup(rev.ID)
	require.ElementsMatch(t, []uint64{builder, dpo}, draft.SectionReaders["context.policies"], "editing Policies reads them")
	require.Equal(t, []uint64{dpo}, draft.SectionReaders["context.sensitiveData"], "a stage with nothing hides its sections")
	require.ElementsMatch(t, []uint64{builder, dpo}, draft.SectionReaders["manage.incidents"], "by the draft's own matrix")
	require.Equal(t, []uint64{dpo}, draft.ChainReaders["manage.incidents"], "but the chain reads by the live version's")
	require.Equal(t, draft.ChainReaders, x.lookup(root.ID).ChainReaders, "the same from every version")
	require.Equal(t, []uint64{dpo}, x.lookup(root.ID).SectionReaders["context.policies"], "the live version's own sections follow its own matrix")
}

// A Manage section's editors are those of the live version's matrix, on every
// version of the chain, published or draft.
func TestProjectAccessIndexChainEditors(t *testing.T) {
	ctx, s := newScenarioTestStore(t)

	const builder = 21
	root := &types.Project{ID: nextID(), Handle: "editors_root", Status: types.ProjectStatusActive, CreatedAt: *now()}
	root.Config.Roles = map[types.ProjectMemberRole]types.ProjectRoleMatrix{
		types.ProjectMemberRoleBuilder: {"manage.incidents": {types.ProjectCapabilityEdit}},
	}
	rev := &types.Project{ID: nextID(), ProjectID: root.ID, Handle: "editors_root-rev1", Status: types.ProjectStatusDraft, CreatedAt: *now()}
	rev.Config.Roles = map[types.ProjectMemberRole]types.ProjectRoleMatrix{
		types.ProjectMemberRoleBuilder: {"manage": {types.ProjectCapabilityRead}},
	}
	require.NoError(t, store.CreateProject(ctx, s, root, rev))
	require.NoError(t, store.CreateProjectMember(ctx, s,
		&types.ProjectMember{ID: nextID(), ProjectID: root.ID, UserID: builder, Role: types.ProjectMemberRoleBuilder, CreatedAt: *now()}))

	x := newProjectAccessIndex(s)
	live := x.lookup(root.ID)
	require.Equal(t, []uint64{builder}, live.ChainEditors["manage.incidents"], "an editor by the live matrix")
	require.False(t, live.Draft, "on a published version")
	require.Equal(t, live.ChainEditors, x.lookup(rev.ID).ChainEditors, "and the same from the draft, whose own matrix only reads")
	require.Empty(t, live.ChainEditors["manage.tasks"], "only the sections the matrix allows")
}

// Build › End-users is edited on every version by the live version's matrix,
// by its own row: edit on the section, not on the Build stage.
func TestProjectAccessIndexEndUserEditors(t *testing.T) {
	ctx, s := newScenarioTestStore(t)

	const builder, governor = 21, 22
	root := &types.Project{ID: nextID(), Handle: "end_users_root", Status: types.ProjectStatusActive, CreatedAt: *now()}
	root.Config.Roles = map[types.ProjectMemberRole]types.ProjectRoleMatrix{
		types.ProjectMemberRoleBuilder: {
			"build":       {types.ProjectCapabilityRead, types.ProjectCapabilityEdit},
			"build.users": {types.ProjectCapabilityRead},
		},
		types.ProjectMemberRoleGovernanceOwner: {
			"build":       {types.ProjectCapabilityRead},
			"build.users": {types.ProjectCapabilityEdit},
		},
	}
	rev := &types.Project{ID: nextID(), ProjectID: root.ID, Handle: "end_users_root-rev1", Status: types.ProjectStatusDraft, CreatedAt: *now()}
	require.NoError(t, store.CreateProject(ctx, s, root, rev))
	for _, m := range []*types.ProjectMember{
		{ID: nextID(), ProjectID: root.ID, UserID: builder, Role: types.ProjectMemberRoleBuilder, CreatedAt: *now()},
		{ID: nextID(), ProjectID: root.ID, UserID: governor, Role: types.ProjectMemberRoleGovernanceOwner, CreatedAt: *now()},
	} {
		require.NoError(t, store.CreateProjectMember(ctx, s, m))
	}

	x := newProjectAccessIndex(s)
	for _, area := range types.EndUserEditSections {
		require.Equal(t, []uint64{governor}, x.lookup(root.ID).ChainEditors[area], "the section's editor, not the Build stage's")
		require.Equal(t, []uint64{governor}, x.lookup(rev.ID).ChainEditors[area], "the same from the draft")
	}
}

// useProjectAccess answers the pkg/projectaccess lookups from an index over
// s for the rest of the test.
func useProjectAccess(t *testing.T, s store.Storer) *projectAccessIndex {
	t.Helper()
	x := newProjectAccessIndex(s)
	projectaccess.SetLookup(x.lookup)
	t.Cleanup(func() { projectaccess.SetLookup(nil) })
	return x
}

// A membership written while a snapshot is being read is not in what was
// read. The write forgets the snapshot, so the one read around it must not
// be kept as the current one.
func TestProjectAccessIndexDoesNotKeepASnapshotReadAcrossAWrite(t *testing.T) {
	ctx, s := newScenarioTestStore(t)

	root := &types.Project{ID: nextID(), Handle: "acc_race", Status: types.ProjectStatusDraft, CreatedAt: *now()}
	require.NoError(t, store.CreateProject(ctx, s, root))

	const first, late = 31, 32
	require.NoError(t, store.CreateProjectMember(ctx, s, &types.ProjectMember{ID: nextID(), ProjectID: root.ID, UserID: first, Role: types.ProjectMemberRoleBuilder, CreatedAt: *now()}))

	x := newProjectAccessIndex(s)
	written := false
	x.read = func(ctx context.Context) (*projectAccessSnapshot, error) {
		snap, err := x.load(ctx)
		if !written {
			// another request adds a member once this one has read the rows
			written = true
			require.NoError(t, store.CreateProjectMember(ctx, s, &types.ProjectMember{ID: nextID(), ProjectID: root.ID, UserID: late, Role: types.ProjectMemberRoleBuilder, CreatedAt: *now()}))
			x.forget()
		}
		return snap, err
	}

	_ = x.lookup(root.ID)
	require.ElementsMatch(t, []uint64{first, late}, x.lookup(root.ID).Members, "the member added mid-read is there on the next check")
}
