package service

import (
	"testing"

	"github.com/crusttech/human/server/automation/types"
	intAuth "github.com/crusttech/human/server/pkg/auth"
	execTypes "github.com/crusttech/human/server/pkg/automation_exec/types"
	systemTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// connectorTAQ is a TAQ started by a connector's event, the trigger the poll
// loop and the API gateway's webhook filter fire as the service user
func connectorTAQ(projectID uint64, handle string, runAs uint64) *types.NgAutomation {
	a := validTAQ(projectID, handle, true)
	a.RunAs = runAs
	a.Triggers[0].ResourceType = "corteza::system:connection-webhook/4242"
	a.Triggers[0].EventType = "emailReceived"
	a.Triggers[0].Constraints = nil
	return a
}

func runAsIssues(ii types.NgAutomationIssueSet) (out []*types.NgAutomationIssue) {
	for _, i := range ii {
		if i.Code == types.IssueCodeTriggerRunAsRequired {
			out = append(out, i)
		}
	}
	return out
}

// TL;DR: a TAQ on a trigger nobody signed in fires — a schedule, a connector
// or a webhook — cannot be saved without a run-as user.
// Example: a builder saves a TAQ on a connector's "Email received" with no
// run-as; it carries the run-as issue and is never registered.
func TestNgAutomation_SystemFiredTriggerNeedsRunAs(t *testing.T) {
	h := newTAQProjectHarness(t)

	_, ii := ConvertNgAutomation(h.ctx, h.svc, connectorTAQ(0, "mail_in", 0))
	got := runAsIssues(ii)
	require.Len(t, got, 1, "issues: %v", ii)
	require.Contains(t, got[0].Message, "run-as")

	_, ii = ConvertNgAutomation(h.ctx, h.svc, connectorTAQ(0, "mail_in", 7001))
	require.Empty(t, runAsIssues(ii))

	off := connectorTAQ(0, "mail_in", 0)
	off.Triggers[0].Enabled = false
	_, ii = ConvertNgAutomation(h.ctx, h.svc, off)
	require.Empty(t, runAsIssues(ii), "a disabled trigger fires nothing")

	_, ii = ConvertNgAutomation(h.ctx, h.svc, validTAQ(0, "on_record", true))
	require.Empty(t, runAsIssues(ii), "a record trigger runs as whoever changed the record")

	t.Run("a builder who cannot impersonate saves it with the issue, unregistered", func(t *testing.T) {
		h.svc.ac = noImpersonationAccess{}
		t.Cleanup(func() { h.svc.ac = permissiveNgAutomationAccess{} })
		p := h.project(t, systemTypes.ProjectStatusDraft)
		builder := intAuth.SetIdentityToContext(h.ctx, intAuth.Authenticated(7301))

		res, err := h.svc.Create(builder, connectorTAQ(p.ID, "mail_in_saved", 0))
		require.NoError(t, err)
		require.Len(t, runAsIssues(res.Issues), 1)
		require.False(t, h.registered(res), "a TAQ with the issue is not on the eventbus")
	})
}

// TL;DR: a TAQ without a run-as user that the system itself starts is refused
// before it runs, instead of running with the service user's full rights; one
// a signed-in person starts still runs as them.
// Example: a connector TAQ saved before the run-as rule, with no run-as, is
// fired by the poll loop as the service user; the run is refused and says a
// run-as user must be set.
func TestNgAutomation_ServiceIdentityRunNeedsRunAs(t *testing.T) {
	const person, runAs = 7201, 7202

	h := newTAQProjectHarness(t)
	prevUsers := DefaultUser
	DefaultUser = anyUser{}
	t.Cleanup(func() { DefaultUser = prevUsers })

	intAuth.SetSystemUsers(
		systemTypes.UserSet{{ID: nextID(), Handle: intAuth.ServiceUserHandle}},
		systemTypes.RoleSet{{ID: nextID(), Handle: intAuth.BypassRoleHandle}},
	)
	asService := intAuth.SetIdentityToContext(h.ctx, intAuth.ServiceUser())
	p := h.project(t, systemTypes.ProjectStatusDraft)
	h.eng.waitResult = &execTypes.ExecutionResult{Status: execTypes.StatusCompleted}

	// stored as it was saved before the rule: no issues, no run-as
	stored := h.seedTAQ(t, connectorTAQ(p.ID, "mail_in", 0))

	h.eng.lastParams = execTypes.ExecutionParams{}
	_, err := h.svc.ExecTriggered(asService, stored.ID, types.NgAutomationExecParams{EntryPoint: "trigger_11"})
	require.Equal(t, "runAsRequired", execRefusal(err), "err: %v", err)
	require.Nil(t, h.eng.lastParams.Runner, "the engine was never asked to run it")
	require.ErrorContains(t, err, "run-as")

	t.Run("a record event a person raised runs as that person", func(t *testing.T) {
		a := h.seedTAQ(t, validTAQ(p.ID, "on_record", true))
		asPerson := intAuth.SetIdentityToContext(h.ctx, intAuth.Authenticated(person))
		_, err := h.svc.ExecTriggered(asPerson, a.ID, types.NgAutomationExecParams{EntryPoint: "trigger_11"})
		require.NoError(t, err)
	})

	t.Run("the service user's run of a TAQ with a run-as runs as that user", func(t *testing.T) {
		a := h.seedTAQ(t, connectorTAQ(p.ID, "mail_in_as", runAs))
		_, err := h.svc.ExecTriggered(asService, a.ID, types.NgAutomationExecParams{EntryPoint: "trigger_11"})
		require.NoError(t, err)
		require.NotNil(t, h.eng.lastParams.Runner)
		require.EqualValues(t, runAs, h.eng.lastParams.Runner.Identity())
	})

	t.Run("a call started as the service user is refused too", func(t *testing.T) {
		_, err := h.svc.Exec(asService, stored.ID, types.NgAutomationExecParams{})
		require.Equal(t, "runAsRequired", execRefusal(err), "err: %v", err)
	})
}
