package service

import (
	"context"
	"testing"

	intAuth "github.com/crusttech/human/server/pkg/auth"
	systemTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// noImpersonationAccess may do everything with a TAQ except make it run as
// somebody else or hand it to another owner.
type noImpersonationAccess struct{ permissiveNgAutomationAccess }

func (noImpersonationAccess) CanImpersonateUser(context.Context, *systemTypes.User) bool {
	return false
}
func (noImpersonationAccess) CanGrant(context.Context) bool { return false }

// anyUser finds every run-as user the TAQ names.
type anyUser struct{}

func (anyUser) FindByAny(_ context.Context, id interface{}) (*systemTypes.User, error) {
	n, _ := id.(uint64)
	return &systemTypes.User{ID: n}, nil
}

// A TAQ runs as its invoker, as whoever saves it, or as somebody else only for
// a caller allowed to impersonate them — the rule workflows keep. The same goes
// for changing the steps of a TAQ that already runs as somebody else, and an
// owner change takes grant.
func TestNgAutomationRunAsNeedsImpersonation(t *testing.T) {
	const me, admin = 7001, 7002

	h := newTAQProjectHarness(t)
	h.svc.ac = noImpersonationAccess{}
	prevUsers := DefaultUser
	DefaultUser = anyUser{}
	t.Cleanup(func() { DefaultUser = prevUsers })
	ctx := intAuth.SetIdentityToContext(h.ctx, intAuth.Authenticated(me))

	asAdmin := validTAQ(0, "as_admin", false)
	asAdmin.RunAs = admin
	_, err := h.svc.Create(ctx, asAdmin)
	require.ErrorContains(t, err, "not allowed to run this TAQ as the selected user")

	asMe := validTAQ(0, "as_me", false)
	asMe.RunAs = me
	res, err := h.svc.Create(ctx, asMe)
	require.NoError(t, err)

	upd := *res
	upd.RunAs = admin
	_, err = h.svc.Update(ctx, &upd)
	require.ErrorContains(t, err, "not allowed to run this TAQ as the selected user")

	upd = *res
	upd.OwnedBy = admin
	_, err = h.svc.Update(ctx, &upd)
	require.ErrorContains(t, err, "not allowed to change owner of this TAQ")

	// An admin's TAQ running as the admin: someone without impersonation may
	// not change what it does.
	h.svc.ac = permissiveNgAutomationAccess{}
	adminsTAQ := validTAQ(0, "admins", false)
	adminsTAQ.RunAs = admin
	adminsRes, err := h.svc.Create(ctx, adminsTAQ)
	require.NoError(t, err)

	h.svc.ac = noImpersonationAccess{}
	upd = *adminsRes
	upd.Enabled = !upd.Enabled
	_, err = h.svc.Update(ctx, &upd)
	require.ErrorContains(t, err, "not allowed to run this TAQ as the selected user")
}
