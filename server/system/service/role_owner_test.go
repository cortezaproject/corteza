package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

func TestOwnerRoleExpr(t *testing.T) {
	req := require.New(t)

	r := &types.Role{Meta: &types.RoleMeta{Context: ownerRoleContext(42)}}
	base, ok := OwnerRoleBase(r)
	req.True(ok)
	req.Equal(uint64(42), base)

	for _, e := range []string{
		"true",
		`has(memberOf, "42") || resource.ownedBy == userID`,
		`has(memberOf, "42") && resource.ownedBy == userID || true`,
		`resource.ownedBy == userID`,
	} {
		_, ok := OwnerRoleBase(&types.Role{Meta: &types.RoleMeta{Context: &types.RoleContext{Expr: e}}})
		req.False(ok, e)
	}

	// The condition holds for the owner while they hold the base role, and
	// for nobody else.
	ev, err := expr.NewParser().Parse(OwnerRoleExpr(42))
	req.NoError(err)
	test := func(owner, user uint64, memberOf ...string) bool {
		vars, err := expr.NewVars(map[string]interface{}{
			"resource": map[string]interface{}{"ownedBy": owner},
			"userID":   user,
			"memberOf": memberOf,
		})
		req.NoError(err)
		ok, err := ev.Test(context.Background(), vars)
		req.NoError(err)
		return ok
	}
	req.True(test(7, 7, "3", "42"))
	req.False(test(7, 8, "42"), "another user's record")
	req.False(test(7, 7, "3"), "the owner without the base role")
	req.False(test(0, 0, "42"), "an unowned record")
}

func TestRole_ProjectRoleContext(t *testing.T) {
	ctx, s, svc := newProjectRoleTestService(t)

	draft := seedAgentProject(t, s, types.ProjectStatusDraft)
	other := seedAgentProject(t, s, types.ProjectStatusDraft)
	base := seedRoleIn(t, s, draft.ID)
	foreign := seedRoleIn(t, s, other.ID)

	create := func(projectID uint64, c *types.RoleContext) error {
		_, err := svc.Create(ctx, &types.Role{Name: "Ctx " + c.Expr, ProjectID: projectID, Meta: &types.RoleMeta{Context: c}})
		return err
	}

	t.Run("refused", func(t *testing.T) {
		for name, c := range map[string]*types.RoleContext{
			"everyone":             {Resource: []string{composeTypes.RecordResourceType}, Expr: "true"},
			"owner of any record":  {Resource: []string{composeTypes.RecordResourceType}, Expr: "resource.ownedBy == userID"},
			"another project role": ownerRoleContext(foreign.ID),
			"a missing role":       ownerRoleContext(nextID()),
			"other resource types": {Resource: []string{composeTypes.RecordResourceType, composeTypes.ModuleResourceType}, Expr: OwnerRoleExpr(base.ID)},
			"no resource types":    {Expr: OwnerRoleExpr(base.ID)},
		} {
			err := create(draft.ID, c)
			require.Error(t, err, name)
			require.Contains(t, err.Error(), "owner-role condition", name)
		}
	})

	t.Run("an owner role of an owner role is refused", func(t *testing.T) {
		own, err := svc.EnsureOwnerRole(ctx, base.ID)
		require.NoError(t, err)
		require.Error(t, create(draft.ID, ownerRoleContext(own.ID)))
		_, err = svc.EnsureOwnerRole(ctx, own.ID)
		require.Error(t, err)
	})

	t.Run("a global role keeps any condition", func(t *testing.T) {
		require.NoError(t, create(0, &types.RoleContext{Resource: []string{composeTypes.RecordResourceType}, Expr: "true"}))
	})

	t.Run("an update cannot widen an owner role", func(t *testing.T) {
		own, err := svc.EnsureOwnerRole(ctx, base.ID)
		require.NoError(t, err)
		_, err = svc.Update(ctx, &types.Role{ID: own.ID, Name: own.Name, Handle: own.Handle, Meta: &types.RoleMeta{
			Context: &types.RoleContext{Resource: []string{composeTypes.RecordResourceType}, Expr: "true"},
		}})
		require.Error(t, err)
	})
}

func TestRole_EnsureOwnerRole(t *testing.T) {
	ctx, s, svc := newProjectRoleTestService(t)
	req := require.New(t)

	draft := seedAgentProject(t, s, types.ProjectStatusDraft)
	base := seedRoleIn(t, s, draft.ID)

	own, err := svc.EnsureOwnerRole(ctx, base.ID)
	req.NoError(err)
	req.Equal(draft.ID, own.ProjectID)
	req.Equal(base.Handle+OwnerRoleSuffix, own.Handle)
	got, ok := OwnerRoleBase(own)
	req.True(ok)
	req.Equal(base.ID, got)

	again, err := svc.EnsureOwnerRole(ctx, base.ID)
	req.NoError(err)
	req.Equal(own.ID, again.ID, "one owner role per role")

	req.Error(svc.MemberAdd(ctx, own.ID, seedRoleUser(t, s).ID), "an owner role has no members")

	rr, _, err := store.SearchRoles(ctx, s, types.RoleFilter{ProjectID: draft.ID})
	req.NoError(err)
	req.Len(WithoutOwnerRoles(rr), 1)

	_, err = svc.EnsureOwnerRole(ctx, seedRoleIn(t, s, 0).ID)
	req.Error(err, "a global role has no owner role")
}

func TestRole_OwnerRoleFollowsItsBase(t *testing.T) {
	ctx, s, svc := newProjectRoleTestService(t)
	req := require.New(t)

	draft := seedAgentProject(t, s, types.ProjectStatusDraft)
	base := seedRoleIn(t, s, draft.ID)
	own, err := svc.EnsureOwnerRole(ctx, base.ID)
	req.NoError(err)

	deleted := func(id uint64) bool {
		r, err := store.LookupRoleByID(context.Background(), s, id)
		req.NoError(err)
		return r.DeletedAt != nil
	}

	req.NoError(svc.DeleteByID(ctx, base.ID))
	req.True(deleted(base.ID))
	req.True(deleted(own.ID), "deleted with its base role")

	req.NoError(svc.UndeleteByID(ctx, base.ID))
	req.False(deleted(base.ID))
	req.False(deleted(own.ID), "restored with its base role")
}

// A draft's copy of an owner role names the draft's copy of its base role; one
// whose base role was not copied is left deleted.
func TestCreateRevision_OwnerRolesFollowTheDraft(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	req := require.New(t)

	parent := seedRevisionProject(t, s, "project-revision-owner-roles")
	base := seedRoleIn(t, s, parent.ID)
	seedRoleIn(t, s, parent.ID, func(r *types.Role) {
		r.Handle = base.Handle + OwnerRoleSuffix
		r.Meta = &types.RoleMeta{Context: ownerRoleContext(base.ID)}
	})
	gone := seedRoleIn(t, s, parent.ID, func(r *types.Role) { r.DeletedAt = now() })
	seedRoleIn(t, s, parent.ID, func(r *types.Role) {
		r.Handle = gone.Handle + OwnerRoleSuffix
		r.Meta = &types.RoleMeta{Context: ownerRoleContext(gone.ID)}
	})

	rev, err := svc.CreateRevision(ctx, parent.ID)
	req.NoError(err)

	rr, _, err := store.SearchRoles(ctx, s, types.RoleFilter{ProjectID: rev.ID})
	req.NoError(err)

	var copiedBase, copiedOwner *types.Role
	for _, r := range rr {
		if IsOwnerRole(r) {
			req.Nil(copiedOwner, "only the owner role with a copied base role stays")
			copiedOwner = r
		} else {
			copiedBase = r
		}
	}
	req.NotNil(copiedBase)
	req.NotNil(copiedOwner)

	got, _ := OwnerRoleBase(copiedOwner)
	req.Equal(copiedBase.ID, got)
	req.NoError(guardProjectRoleContext(ctx, s, copiedOwner))
}
