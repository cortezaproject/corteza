package service

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gopkg.in/yaml.v3"
)

// Of the roles as provisioned, the project ones look only at a project's
// people; creator, owner and the like look at the item.
func TestSearchScope_ProvisionedRoleExpressions(t *testing.T) {
	raw, err := os.ReadFile("../../provision/000_base/roles.yaml")
	require.NoError(t, err)

	var doc struct {
		Roles map[string]struct {
			Meta struct {
				Context struct {
					Expr string `yaml:"expr"`
				} `yaml:"context"`
			} `yaml:"meta"`
		} `yaml:"roles"`
	}
	require.NoError(t, yaml.Unmarshal(raw, &doc))

	want := map[string]bool{
		"project-member":         true,
		"project-builder":        true,
		"project-context-editor": true,
		"project-setup-editor":   true,
		"owner":                  false,
		"creator":                false,
		"updater":                false,
		"deleter":                false,
		"agent-creator":          false,
	}
	seen := 0
	for handle, role := range doc.Roles {
		if role.Meta.Context.Expr == "" {
			continue
		}
		seen++
		scoped, known := want[handle]
		require.True(t, known, "contextual role %q is not classified here", handle)
		require.Equal(t, scoped, projectScopedRoleExpr(role.Meta.Context.Expr), handle)
	}
	require.Equal(t, len(want), seen)

	require.False(t, projectScopedRoleExpr("has(resource.projectMembers, userID) || resource.ownedBy == userID"))
	require.False(t, projectScopedRoleExpr("userID == 7"))
}

func TestSearchScope_NarrowsOnlyWhenNothingIsLost(t *testing.T) {
	const (
		ownRoleID     = 201
		memberRoleID  = 202
		creatorRoleID = 203
		userID        = 7
	)

	contextRole := func(id uint64, handle, expr string) *types.Role {
		return &types.Role{ID: id, Handle: handle, Meta: &types.RoleMeta{Context: &types.RoleContext{Expr: expr}}}
	}
	allRoles := types.RoleSet{
		{ID: ownRoleID, Handle: "own"},
		contextRole(memberRoleID, "project-member", "has(resource.projectMembers, userID)"),
		contextRole(creatorRoleID, "creator", "resource.createdBy == userID"),
	}

	setup := func(t *testing.T, rules ...*rbac.Rule) (*searchScoper, context.Context) {
		svc := rbac.NewService(zap.NewNop(), nil)
		svc.UpdateRoles(
			rbac.CommonRole.Make(ownRoleID, "own"),
			rbac.MakeContextRole(memberRoleID, "project-member", func(map[string]interface{}) bool { return false }),
			rbac.MakeContextRole(creatorRoleID, "creator", func(map[string]interface{}) bool { return false }),
		)
		require.NoError(t, svc.Grant(context.Background(), rules...))

		u := &types.User{ID: userID}
		u.SetRoles(ownRoleID)

		return &searchScoper{
			rbac:    svc,
			roles:   func(context.Context) (types.RoleSet, error) { return allRoles, nil },
			worksOn: func(id uint64) ([]uint64, bool) { return []uint64{id * 10, id*10 + 1}, true },
		}, a.SetIdentityToContext(context.Background(), u)
	}

	probe := &types.ProjectPolicy{ID: searchProbeID}
	memberReads := rbac.AllowRule(memberRoleID, types.ProjectPolicyRbacResource(0), "read")

	t.Run("read only through project roles narrows to the caller's projects", func(t *testing.T) {
		sc, ctx := setup(t, memberReads)
		ids, narrowed := sc.scope(ctx, probe)
		require.True(t, narrowed)
		require.Equal(t, []uint64{70, 71}, ids)
	})

	t.Run("the caller's own role reading the kind leaves the search whole", func(t *testing.T) {
		sc, ctx := setup(t, memberReads, rbac.AllowRule(ownRoleID, types.ProjectPolicyRbacResource(0), "read"))
		_, narrowed := sc.scope(ctx, probe)
		require.False(t, narrowed)
	})

	t.Run("a role that looks at the item leaves the search whole", func(t *testing.T) {
		sc, ctx := setup(t, memberReads, rbac.AllowRule(creatorRoleID, types.ProjectPolicyRbacResource(0), "read"))
		_, narrowed := sc.scope(ctx, probe)
		require.False(t, narrowed)
	})

	t.Run("an allow on one item leaves the search whole", func(t *testing.T) {
		sc, ctx := setup(t, memberReads, rbac.AllowRule(ownRoleID, types.ProjectPolicyRbacResource(4242), "read"))
		_, narrowed := sc.scope(ctx, probe)
		require.False(t, narrowed)
	})

	t.Run("another kind's rules do not widen this one", func(t *testing.T) {
		sc, ctx := setup(t, memberReads,
			rbac.AllowRule(creatorRoleID, types.ProjectRequestRbacResource(0), "read"),
			rbac.AllowRule(ownRoleID, types.ProjectAiSystemRbacResource(0), "read"),
			rbac.AllowRule(creatorRoleID, types.ProjectPolicyRbacResource(0), "update"),
		)
		_, narrowed := sc.scope(ctx, probe)
		require.True(t, narrowed)
		_, narrowed = sc.scope(ctx, &types.ProjectRequest{ID: searchProbeID})
		require.False(t, narrowed)
		_, narrowed = sc.scope(ctx, &types.ProjectAiSystem{ID: searchProbeID})
		require.False(t, narrowed)
	})

	t.Run("a rule added later is seen", func(t *testing.T) {
		sc, ctx := setup(t, memberReads)
		_, narrowed := sc.scope(ctx, probe)
		require.True(t, narrowed)

		require.NoError(t, sc.rbac.(interface {
			Grant(context.Context, ...*rbac.Rule) error
		}).Grant(context.Background(), rbac.AllowRule(creatorRoleID, types.ProjectPolicyRbacResource(0), "read")))
		_, narrowed = sc.scope(ctx, probe)
		require.False(t, narrowed)
	})

	t.Run("roles or memberships that cannot be read leave the search whole", func(t *testing.T) {
		sc, ctx := setup(t, memberReads)
		sc.roles = func(context.Context) (types.RoleSet, error) { return nil, fmt.Errorf("down") }
		_, narrowed := sc.scope(ctx, probe)
		require.False(t, narrowed)

		sc, ctx = setup(t, memberReads)
		sc.worksOn = func(uint64) ([]uint64, bool) { return nil, false }
		_, narrowed = sc.scope(ctx, probe)
		require.False(t, narrowed)
	})

	t.Run("nobody signed in is not narrowed", func(t *testing.T) {
		sc, _ := setup(t, memberReads)
		_, narrowed := sc.scope(context.Background(), probe)
		require.False(t, narrowed)
		_, narrowed = (*searchScoper)(nil).scope(context.Background(), probe)
		require.False(t, narrowed)
	})
}

func TestProjectAccessIndex_VersionsWorkedOn(t *testing.T) {
	root := &types.Project{ID: 500}
	draft := &types.Project{ID: 501, ProjectID: 500}
	other := &types.Project{ID: 600}

	x := &projectAccessIndex{ttl: time.Minute, snap: &projectAccessSnapshot{
		at:       time.Now(),
		versions: map[uint64]*types.Project{500: root, 501: draft, 600: other},
		workOn:   map[uint64]map[uint64]bool{7: {500: true}},
	}}

	ids, ok := x.versionsWorkedOn(7)
	require.True(t, ok)
	require.ElementsMatch(t, []uint64{500, 501}, ids)

	ids, ok = x.versionsWorkedOn(8)
	require.True(t, ok)
	require.Empty(t, ids)

	_, ok = (*projectAccessIndex)(nil).versionsWorkedOn(7)
	require.False(t, ok)
}
