package service

import (
	"context"
	"strconv"
	"sync"
	"testing"
	"time"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

var (
	testBypassRoleOnce sync.Once
	testBypassRoleID   uint64
)

// withBypassRole registers one bypass role for the package's tests and
// returns its ID.
func withBypassRole(t *testing.T) uint64 {
	t.Helper()
	testBypassRoleOnce.Do(func() {
		testBypassRoleID = nextID()
		a.SetSystemRoles(types.RoleSet{{ID: testBypassRoleID, Handle: a.BypassRoleHandle}})
	})
	return testBypassRoleID
}

// adminCtx is an administrator: someone holding a bypass role
func adminCtx(t *testing.T) context.Context {
	return a.SetIdentityToContext(context.Background(), a.Authenticated(nextID(), withBypassRole(t)))
}

// seedRoleChain is a root project with one revision on top of it.
func seedRoleChain(t *testing.T, svc *project, s store.Storer, handle string) (root, rev *types.Project) {
	t.Helper()
	root = seedRevisionProject(t, s, handle)
	rev, err := svc.CreateRevision(context.Background(), root.ID)
	require.NoError(t, err)
	return root, rev
}

func roleByName(t *testing.T, set types.ProjectRoleSet, r types.ProjectMemberRole) *types.ProjectRole {
	t.Helper()
	for _, item := range set {
		if item.Role == r {
			return item
		}
	}
	t.Fatalf("role %q not listed", r)
	return nil
}

func TestProjectCreatorIsProjectOwner(t *testing.T) {
	svc, _ := newTestProjectRevisionService(t)
	creator := nextID()

	p, err := svc.Create(asUser(creator), &types.Project{
		Meta: types.ProjectMeta{Short: "Creator test"},
		Config: types.ProjectConfig{Roles: map[types.ProjectMemberRole]types.ProjectRoleMatrix{
			types.ProjectMemberRoleBuilder: {"comply": {types.ProjectCapabilityGrant}},
		}},
	})
	require.NoError(t, err)
	require.Nil(t, p.Config.Roles, "a client cannot seed role matrices through create")

	set, _, err := svc.SearchMembers(context.Background(), types.ProjectMemberFilter{ProjectID: p.ID})
	require.NoError(t, err)
	require.Len(t, set, 1)
	require.Equal(t, creator, set[0].UserID)
	require.Equal(t, types.ProjectMemberRoleProjectOwner, set[0].Role)
}

func TestProjectRolesServeDefaults(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	root, rev := seedRoleChain(t, svc, s, "project-roles-defaults")

	owner := nextID()
	seedProjectMember(t, s, root.ID, owner, types.ProjectMemberRoleProjectOwner)

	set, err := svc.ListRoles(context.Background(), rev.ID)
	require.NoError(t, err)

	got := make([]types.ProjectMemberRole, len(set))
	for i, r := range set {
		got[i] = r.Role
	}
	require.Equal(t, types.ProjectMemberRoles, got, "six roles in the fixed order")

	for _, r := range set {
		require.False(t, r.Customised, r.Role)
		require.Equal(t, r.Defaults, r.Capabilities, r.Role)
		require.Equal(t, r.Role == types.ProjectMemberRoleOrganisationOwner, r.Implicit, r.Role)
		require.NotNil(t, r.UserIDs, r.Role)
	}

	all := []types.ProjectCapability{types.ProjectCapabilityRead, types.ProjectCapabilityEdit, types.ProjectCapabilityRequest, types.ProjectCapabilityGrant}
	orgOwner := roleByName(t, set, types.ProjectMemberRoleOrganisationOwner)
	for _, stage := range types.ProjectStages {
		require.Equal(t, all, orgOwner.Capabilities[stage], stage)
	}

	po := roleByName(t, set, types.ProjectMemberRoleProjectOwner)
	require.Equal(t, []string{strconv.FormatUint(owner, 10)}, po.UserIDs, "members are read off the root through a revision")
	require.Equal(t, []types.ProjectCapability{types.ProjectCapabilityRead, types.ProjectCapabilityRequest}, po.Capabilities["govern"])

	dpo := roleByName(t, set, types.ProjectMemberRoleDataProtectionOfficer)
	require.Equal(t, []types.ProjectCapability{types.ProjectCapabilityRead, types.ProjectCapabilityRequest, types.ProjectCapabilityGrant}, dpo.Capabilities["govern"])
}

func TestProjectRoleOverrideAndReset(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := adminCtx(t)
	root, rev := seedRoleChain(t, svc, s, "project-roles-override")

	item, err := svc.UpdateRole(ctx, rev.ID, types.ProjectMemberRoleBuilder, types.ProjectRoleMatrix{
		"build":           {types.ProjectCapabilityGrant, types.ProjectCapabilityRead, types.ProjectCapabilityRead},
		"build.dataLayer": {},
		"context":         {types.ProjectCapabilityRequest, types.ProjectCapabilityEdit, types.ProjectCapabilityRead},
	}, nil)
	require.NoError(t, err)
	require.True(t, item.Customised)
	require.Equal(t, types.ProjectRoleMatrix{
		"build":           {types.ProjectCapabilityRead, types.ProjectCapabilityGrant},
		"build.dataLayer": {},
		"context":         {types.ProjectCapabilityRead, types.ProjectCapabilityEdit, types.ProjectCapabilityRequest},
	}, item.Capabilities, "deduplicated and in canonical order")
	require.Equal(t, types.ProjectMemberRoleBuilder.DefaultMatrix(), item.Defaults)

	stored, err := loadProject(ctx, s, rev.ID)
	require.NoError(t, err)
	require.Contains(t, stored.Config.Roles, types.ProjectMemberRoleBuilder, "the override lives on the draft")

	// The live version keeps its own until the draft is published.
	set, err := svc.ListRoles(ctx, root.ID)
	require.NoError(t, err)
	require.False(t, roleByName(t, set, types.ProjectMemberRoleBuilder).Customised)
	set, err = svc.ListRoles(ctx, rev.ID)
	require.NoError(t, err)
	require.True(t, roleByName(t, set, types.ProjectMemberRoleBuilder).Customised)
	require.False(t, roleByName(t, set, types.ProjectMemberRoleGovernanceOwner).Customised)

	_, err = svc.UpdateRole(ctx, root.ID, types.ProjectMemberRoleBuilder, types.ProjectRoleMatrix{}, nil)
	require.ErrorContains(t, err, "only draft projects can be modified", "a published version's roles are as published")

	item, err = svc.ResetRole(ctx, rev.ID, types.ProjectMemberRoleBuilder)
	require.NoError(t, err)
	require.False(t, item.Customised)
	require.Equal(t, item.Defaults, item.Capabilities)

	stored, err = loadProject(ctx, s, rev.ID)
	require.NoError(t, err)
	require.Nil(t, stored.Config.Roles)

	// Writing the default back is no customisation.
	item, err = svc.UpdateRole(ctx, rev.ID, types.ProjectMemberRoleBuilder, types.ProjectMemberRoleBuilder.DefaultMatrix(), nil)
	require.NoError(t, err)
	require.False(t, item.Customised)
}

// A matrix save carries the role's capabilitiesChangedAt as read: that stamp
// saves, an older one is refused as stale, and a holder given the role in
// between is no conflict, as it changes no matrix.
func TestProjectRoleMatrixStale(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := adminCtx(t)
	root, rev := seedRoleChain(t, svc, s, "project-roles-stale")
	builder := types.ProjectMemberRoleBuilder
	stamp := func() *time.Time {
		set, err := svc.ListRoles(ctx, rev.ID)
		require.NoError(t, err)
		return roleByName(t, set, builder).CapabilitiesChangedAt
	}

	opened := stamp()
	require.NotNil(t, opened, "an untouched role carries the version's creation")

	_, err := svc.AddMember(ctx, &types.ProjectMember{ProjectID: root.ID, UserID: nextID(), Role: builder})
	require.NoError(t, err)

	read := types.ProjectRoleMatrix{"build": {types.ProjectCapabilityRead}}
	_, err = svc.UpdateRole(ctx, rev.ID, builder, read, opened)
	require.NoError(t, err, "a holder added meanwhile is no conflict")

	before := opened.Add(-time.Minute)
	_, err = svc.UpdateRole(ctx, rev.ID, builder, types.ProjectRoleMatrix{}, &before)
	require.ErrorContains(t, err, "modified by someone else", "a stamp older than the matrix is stale")

	_, err = svc.UpdateRole(ctx, rev.ID, builder, read, stamp())
	require.NoError(t, err, "the stamp read now saves")
}

func TestProjectRoleRefusals(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	_, rev := seedRoleChain(t, svc, s, "project-roles-refusals")

	read := []types.ProjectCapability{types.ProjectCapabilityRead}

	_, err := svc.UpdateRole(ctx, rev.ID, types.ProjectMemberRoleOrganisationOwner, types.ProjectRoleMatrix{"setup": read}, nil)
	requireErrMessage(t, err, ProjectErrImplicitRole().Error())
	_, err = svc.ResetRole(ctx, rev.ID, types.ProjectMemberRoleOrganisationOwner)
	requireErrMessage(t, err, ProjectErrImplicitRole().Error())
	_, err = svc.AddMember(ctx, &types.ProjectMember{ProjectID: rev.ID, UserID: nextID(), Role: types.ProjectMemberRoleOrganisationOwner})
	requireErrMessage(t, err, ProjectErrImplicitRole().Error())

	_, err = svc.UpdateRole(ctx, rev.ID, "developer", types.ProjectRoleMatrix{"setup": read}, nil)
	requireErrMessage(t, err, ProjectErrInvalidRole().Error())
	_, err = svc.AddMember(ctx, &types.ProjectMember{ProjectID: rev.ID, UserID: nextID(), Role: "developer"})
	requireErrMessage(t, err, ProjectErrInvalidRole().Error())
	_, err = svc.AddMember(ctx, &types.ProjectMember{ProjectID: rev.ID, UserID: nextID()})
	requireErrMessage(t, err, ProjectErrInvalidRole().Error())

	for _, bad := range []types.ProjectRoleMatrix{
		{"deploy": read},
		{"build.": read},
		{"build.data-layer": read},
		{"build.dataLayer.fields": read},
		{"Build": read},
		{".dataLayer": read},
		{"build": {"write"}},
		{"build.dataLayer": {types.ProjectCapabilityRead, "approve"}},
	} {
		_, err = svc.UpdateRole(ctx, rev.ID, types.ProjectMemberRoleBuilder, bad, nil)
		requireErrMessage(t, err, ProjectErrInvalidRoleCapabilities().Error())
	}
}

func TestProjectMembersHoldSeveralRoles(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := adminCtx(t)
	root, rev := seedRoleChain(t, svc, s, "project-members-several")
	user := nextID()

	first, err := svc.AddMember(ctx, &types.ProjectMember{ProjectID: rev.ID, UserID: user, Role: types.ProjectMemberRoleBuilder})
	require.NoError(t, err)
	require.Equal(t, root.ID, first.ProjectID, "written against the chain root")

	again, err := svc.AddMember(ctx, &types.ProjectMember{ProjectID: root.ID, UserID: user, Role: types.ProjectMemberRoleBuilder})
	require.NoError(t, err)
	require.Equal(t, first.ID, again.ID, "adding a held role returns the existing row")

	_, err = svc.AddMember(ctx, &types.ProjectMember{ProjectID: rev.ID, UserID: user, Role: types.ProjectMemberRoleDataProtectionOfficer})
	require.NoError(t, err)

	rows, err := projectMemberRows(ctx, s, root.ID, user)
	require.NoError(t, err)
	require.Len(t, rows, 2)

	set, err := svc.ListRoles(ctx, rev.ID)
	require.NoError(t, err)
	uid := strconv.FormatUint(user, 10)
	require.Equal(t, []string{uid}, roleByName(t, set, types.ProjectMemberRoleBuilder).UserIDs)
	require.Equal(t, []string{uid}, roleByName(t, set, types.ProjectMemberRoleDataProtectionOfficer).UserIDs)

	require.NoError(t, svc.RemoveMember(ctx, rev.ID, user, types.ProjectMemberRoleBuilder))
	rows, err = projectMemberRows(ctx, s, root.ID, user)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, types.ProjectMemberRoleDataProtectionOfficer, rows[0].Role)

	requireErrMessage(t, svc.RemoveMember(ctx, rev.ID, user, types.ProjectMemberRoleBuilder), ProjectErrMemberNotFound().Error())

	// Re-adding a removed role is a fresh row, not a clash with the deleted one.
	_, err = svc.AddMember(ctx, &types.ProjectMember{ProjectID: rev.ID, UserID: user, Role: types.ProjectMemberRoleBuilder})
	require.NoError(t, err)

	require.NoError(t, svc.RemoveMember(ctx, rev.ID, user, ""), "no role removes every role")
	rows, err = projectMemberRows(ctx, s, root.ID, user)
	require.NoError(t, err)
	require.Empty(t, rows)

	requireErrMessage(t, svc.RemoveMember(ctx, rev.ID, user, ""), ProjectErrMemberNotFound().Error())
}

func TestProjectOrganisationOwnersAreBypassMembers(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	bypassRoleID := withBypassRole(t)
	_, rev := seedRoleChain(t, svc, s, "project-roles-org-owner")

	admin, gone := nextID(), nextID()
	require.NoError(t, store.CreateUser(ctx, s, &types.User{ID: admin, Email: "admin@example.com", CreatedAt: *now()}))
	require.NoError(t, store.CreateUser(ctx, s, &types.User{ID: gone, Email: "gone@example.com", CreatedAt: *now(), DeletedAt: now()}))
	for _, u := range []uint64{admin, gone} {
		require.NoError(t, store.CreateRoleMember(ctx, s, &types.RoleMember{
			RoleID:   bypassRoleID,
			Resource: types.UserRbacResource(u),
		}))
	}

	set, err := svc.ListRoles(ctx, rev.ID)
	require.NoError(t, err)

	org := roleByName(t, set, types.ProjectMemberRoleOrganisationOwner)
	require.True(t, org.Implicit)
	require.Contains(t, org.UserIDs, strconv.FormatUint(admin, 10))
	require.NotContains(t, org.UserIDs, strconv.FormatUint(gone, 10), "a deleted user owns nothing")

	acc, err := svc.callerAccess(a.SetIdentityToContext(ctx, a.Authenticated(admin, bypassRoleID)), rev)
	require.NoError(t, err)
	require.True(t, acc.Full)
	require.True(t, acc.Can("comply.euAiAct", types.ProjectCapabilityGrant))
}

func TestProjectUpdateKeepsRoleMatrices(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	_, rev := seedRoleChain(t, svc, s, "project-roles-update")

	custom := types.ProjectRoleMatrix{"build": {types.ProjectCapabilityRead}}
	_, err := svc.UpdateRole(ctx, rev.ID, types.ProjectMemberRoleBuilder, custom, nil)
	require.NoError(t, err)

	current, err := loadProject(ctx, s, rev.ID)
	require.NoError(t, err)

	upd := current.Clone()
	upd.Meta.Short = "renamed"
	upd.Config.Roles = map[types.ProjectMemberRole]types.ProjectRoleMatrix{
		types.ProjectMemberRoleBuilder: {"comply": {types.ProjectCapabilityGrant}},
	}
	upd.Config.RolesChangedAt = map[types.ProjectMemberRole]time.Time{types.ProjectMemberRoleBuilder: {}}
	_, err = svc.Update(ctx, upd)
	require.NoError(t, err)

	stored, err := loadProject(ctx, s, rev.ID)
	require.NoError(t, err)
	require.Equal(t, "renamed", stored.Meta.Short)
	require.Equal(t, map[types.ProjectMemberRole]types.ProjectRoleMatrix{types.ProjectMemberRoleBuilder: custom}, stored.Config.Roles)
	require.Equal(t, current.Config.RolesChangedAt, stored.Config.RolesChangedAt, "when a matrix changed is the server's to write")
}

// TL;DR: a role's updatedAt is when someone was last given or taken it, or
// its matrix last changed; an untouched role and the implicit one have none.
func TestProjectRoleUpdatedAt(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := adminCtx(t)
	_, rev := seedRoleChain(t, svc, s, "project-roles-updated")

	updatedAt := func(r types.ProjectMemberRole) *time.Time {
		set, err := svc.ListRoles(ctx, rev.ID)
		require.NoError(t, err)
		return roleByName(t, set, r).UpdatedAt
	}

	require.Nil(t, updatedAt(types.ProjectMemberRoleGovernanceOwner), "an untouched role")

	user := nextID()
	m, err := svc.AddMember(ctx, &types.ProjectMember{ProjectID: rev.ID, UserID: user, Role: types.ProjectMemberRoleGovernanceOwner})
	require.NoError(t, err)
	added := updatedAt(types.ProjectMemberRoleGovernanceOwner)
	require.NotNil(t, added, "giving the role")
	require.WithinDuration(t, m.CreatedAt, *added, time.Second)

	require.NoError(t, svc.RemoveMember(ctx, rev.ID, user, types.ProjectMemberRoleGovernanceOwner))
	removed := updatedAt(types.ProjectMemberRoleGovernanceOwner)
	require.NotNil(t, removed, "taking the role keeps a time")
	require.False(t, removed.Before(*added))

	require.Nil(t, updatedAt(types.ProjectMemberRoleExecutiveAuthority))
	_, err = svc.UpdateRole(ctx, rev.ID, types.ProjectMemberRoleExecutiveAuthority, types.ProjectRoleMatrix{"build": {types.ProjectCapabilityRead}}, nil)
	require.NoError(t, err)
	changed := updatedAt(types.ProjectMemberRoleExecutiveAuthority)
	require.NotNil(t, changed, "changing the matrix")

	_, err = svc.ResetRole(ctx, rev.ID, types.ProjectMemberRoleExecutiveAuthority)
	require.NoError(t, err)
	require.False(t, updatedAt(types.ProjectMemberRoleExecutiveAuthority).Before(*changed), "resetting it")

	require.Nil(t, updatedAt(types.ProjectMemberRoleOrganisationOwner), "the implicit role")
}

// A draft's role matrices go live when it is published, and the next draft
// starts from them.
func TestProjectRoleMatricesTravelWithTheVersion(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	svc.services.dalSvc = fakeProjectPublishDeps{}
	svc.services.dalConns = fakeProjectPublishDeps{}
	svc.services.recordSvc = &countingRecordSvc{}
	ctx := adminCtx(t)
	root, rev := seedRoleChain(t, svc, s, "project-roles-travel")

	// The builder may also grant approval on Build; everything else as default.
	more := types.ProjectMemberRoleBuilder.DefaultMatrix().Clone()
	more["build"] = append(more["build"], types.ProjectCapabilityGrant)
	_, err := svc.UpdateRole(ctx, rev.ID, types.ProjectMemberRoleBuilder, more, nil)
	require.NoError(t, err)
	customised := func(id uint64) bool {
		set, err := svc.ListRoles(ctx, id)
		require.NoError(t, err)
		return roleByName(t, set, types.ProjectMemberRoleBuilder).Customised
	}
	require.False(t, customised(root.ID), "the live version is unchanged while the draft is")

	approveDraft(t, svc, s, rev)
	_, err = svc.Publish(ctx, rev.ID, types.PublishRequest{Confirm: true, DiscardRecords: true})
	require.NoError(t, err)
	require.True(t, customised(rev.ID), "published, the draft's matrices are live")

	next, err := svc.CreateRevision(ctx, rev.ID)
	require.NoError(t, err)
	require.True(t, customised(next.ID), "and the next draft starts from them")
}
