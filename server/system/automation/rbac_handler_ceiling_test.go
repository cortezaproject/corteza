package automation

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/rbac"
)

// A workflow writes rules as its runner, so it passes on only what the runner
// holds: one holding just grant on a component could hand any role anything.
func TestRbacHandlerGrantKeepsTheCeiling(t *testing.T) {
	const granter, other = 1, 2

	var (
		svc = rbac.NewService(zap.NewNop(), nil)
		h   = rbacHandler{rbac: svc}
		ctx = auth.SetIdentityToContext(context.Background(), auth.Authenticated(5, granter))
		res = "corteza::compose:record/1/2/3"
	)

	prev := rbac.Global()
	rbac.SetGlobal(svc)
	t.Cleanup(func() { rbac.SetGlobal(prev) })

	svc.UpdateRoles(rbac.CommonRole.Make(granter, "granter"), rbac.CommonRole.Make(other, "other"))
	require.NoError(t, svc.Grant(context.Background(),
		rbac.AllowRule(granter, "corteza::compose/", "grant"),
		rbac.AllowRule(granter, res, "read"),
	))

	require.NoError(t, h.grant(ctx, rbac.AllowRule(other, res, "read")), "an operation the runner holds")
	require.Error(t, h.grant(ctx, rbac.AllowRule(other, res, "delete")), "one it does not")
	require.Equal(t, rbac.Inherit, svc.Check(rbac.ParamsToSession(context.Background(), 6, other), "delete", rbac.NewResource(res)))
}
