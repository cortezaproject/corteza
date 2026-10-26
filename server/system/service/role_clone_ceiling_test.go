package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// Cloning rules writes them, so it passes on only what the caller holds, and
// removing the target's own rules counts too: a user holding nothing but the
// system grant cloned an administrator's rules onto their own role.
func TestRole_CloneRulesKeepsTheCeiling(t *testing.T) {
	var (
		ctx    = context.Background()
		s      = newGuardStore(t)
		rb     = rbac.NewService(zap.NewNop(), nil)
		svc    = &role{store: s}
		caller = nextID()
		admin  = nextID()
		reader = nextID()
		target = nextID()
		denied = nextID()
		roles  = types.RoleRbacResource(0)
		me     = a.SetIdentityToContext(ctx, a.Authenticated(nextID(), caller))
	)

	prev := rbac.Global()
	rbac.SetGlobal(rb)
	t.Cleanup(func() { rbac.SetGlobal(prev) })

	rb.UpdateRoles(rbac.CommonRole.Make(caller, "caller"))
	require.NoError(t, rb.Grant(ctx, rbac.AllowRule(caller, roles, "read")))

	require.NoError(t, store.CreateRbacRule(ctx, s,
		allow(admin, roles, "delete"),
		allow(reader, roles, "read"),
		&rbac.Rule{RoleID: denied, Resource: roles, Operation: "delete", Access: rbac.Deny},
	))

	require.Error(t, svc.guardClonedRules(me, admin, target), "a rule the caller does not hold")
	require.NoError(t, svc.guardClonedRules(me, reader, target), "rules the caller holds")
	require.Error(t, svc.guardClonedRules(me, reader, denied), "removing a deny the caller could not have written")
}
