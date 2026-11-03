package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/crusttech/human/server/pkg/label"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// Contextual role expressions written in Corteza read the user's properties
// and labels as `user`, the way Corteza 2026.9 provides them.
func TestContextRoleUserProperties(t *testing.T) {
	ctx := context.Background()
	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	prevStore := DefaultStore
	DefaultStore = s
	t.Cleanup(func() { DefaultStore = prevStore })

	bob := &types.User{
		ID:        nextID(),
		Email:     "bob@parity.test",
		Handle:    "bob",
		Name:      "Bob",
		CreatedAt: *now(),
		Labels: map[string]labelTypes.LabelValue{
			"team": {Val: "ops"},
			"tags": {Values: []string{"vip", "eu"}},
		},
	}
	require.NoError(t, store.CreateUser(ctx, s, bob))
	require.NoError(t, label.Create(ctx, s, bob))

	cases := []struct {
		expr  string
		allow bool
	}{
		{`user.email == "bob@parity.test"`, true},
		{`user.email == "nobody@parity.test"`, false},
		{`user.handle == "bob" && user.name == "Bob"`, true},
		{`user.labels.team == "ops"`, true},
		{`has(user.labels.tags, "vip")`, true},
		{`has(user.labels.tags, "us")`, false},
		{`!user.suspended`, true},
		{`user.emailConfirmed`, false},
	}

	rb := rbac.NewService(zap.NewNop(), s)
	rb.SetUserResolver(rbacUserResolver(ctx, zap.NewNop(), s))

	for i, c := range cases {
		role := &types.Role{
			ID:        nextID(),
			Name:      fmt.Sprintf("ctx %d", i),
			Handle:    fmt.Sprintf("ctx_user_%d", i),
			CreatedAt: *now(),
			Meta: &types.RoleMeta{Context: &types.RoleContext{
				Resource: []string{"corteza::compose:namespace"},
				Expr:     c.expr,
			}},
		}
		require.NoError(t, store.CreateRole(ctx, s, role))
		require.NoError(t, store.CreateRbacRule(ctx, s, allow(role.ID, fmt.Sprintf("corteza::compose:namespace/%d", i+1), "read")))
	}

	none := map[string]bool{}
	require.NoError(t, UpdateRbacRoles(ctx, zap.NewNop(), rb, none, none, none))
	rb.Reload(ctx)

	for i, c := range cases {
		t.Run(c.expr, func(t *testing.T) {
			res := rbac.NewResource(fmt.Sprintf("corteza::compose:namespace/%d", i+1))
			got := rb.Check(rbac.ParamsToSession(ctx, bob.ID), "read", res) == rbac.Allow
			require.Equal(t, c.allow, got)
		})
	}
}
