package service

import (
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/automation/types"
	intAuth "github.com/crusttech/human/server/pkg/auth"
	execTypes "github.com/crusttech/human/server/pkg/automation_exec/types"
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

// suspendedUsers finds every user, the ones named suspended
type suspendedUsers map[uint64]bool

func (s suspendedUsers) FindByAny(_ context.Context, id interface{}) (*systemTypes.User, error) {
	n, _ := id.(uint64)
	u := &systemTypes.User{ID: n}
	if s[n] {
		at := time.Now()
		u.SuspendedAt = &at
	}
	return u, nil
}

// TL;DR: A TAQ runs as its run-as user as that user is when the run starts.
// Example: the user a TAQ runs as is suspended after it was saved; its next
// run is refused instead of running with their old access.
func TestNgAutomationRunAs_ResolvedPerRun(t *testing.T) {
	const runAs = 7101

	h := newTAQProjectHarness(t)
	users := suspendedUsers{}
	prevUsers := DefaultUser
	DefaultUser = users
	t.Cleanup(func() { DefaultUser = prevUsers })

	a := validTAQ(h.project(t, systemTypes.ProjectStatusDraft).ID, "as_someone", true)
	a.RunAs = runAs
	h.seedTAQ(t, a)
	h.eng.waitResult = &execTypes.ExecutionResult{Status: execTypes.StatusCompleted}

	_, err := h.svc.ExecTriggered(h.ctx, a.ID, types.NgAutomationExecParams{EntryPoint: "trigger_11"})
	require.NoError(t, err)
	require.NotNil(t, h.eng.lastParams.Runner)
	require.EqualValues(t, runAs, h.eng.lastParams.Runner.Identity())

	users[runAs] = true
	_, err = h.svc.ExecTriggered(h.ctx, a.ID, types.NgAutomationExecParams{EntryPoint: "trigger_11"})
	require.Equal(t, "runAsInvalid", execRefusal(err))
}
