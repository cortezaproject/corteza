package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/actionlog"
	pkgAuth "github.com/crusttech/human/server/pkg/auth"
	execTypes "github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/system/types"
)

func newTestChatbotSession(t *testing.T) (*chatbotSession, store.Storer, uint64) {
	t.Helper()
	req := require.New(t)
	ctx := context.Background()

	s, err := sqlite.ConnectInMemory(ctx)
	req.NoError(err)
	req.NoError(store.Upgrade(ctx, zap.NewNop(), s))

	sessionID := nextID()
	req.NoError(store.CreateChatbotSession(ctx, s, &types.ChatbotSession{
		ID:        sessionID,
		ChatbotID: nextID(),
		Status:    "active",
	}))

	svc := &chatbotSession{
		actionlog: actionlog.NewService(s, zap.NewNop(), zap.NewNop(), actionlog.MakeDisabledPolicy()),
		store:     s,
	}
	return svc, s, sessionID
}

func TestStartStep(t *testing.T) {
	ctx := context.Background()
	svc, s, sessionID := newTestChatbotSession(t)
	convID := nextID()

	t.Run("creates a step in active state", func(t *testing.T) {
		scenario := &types.ChatbotScenario{ID: "intro", Type: "form"}
		step, err := svc.StartStep(ctx, sessionID, scenario, convID, 0)
		assert.NoError(t, err)
		assert.NotNil(t, step)
		assert.Equal(t, "active", step.Status)
		assert.Equal(t, 0, step.ScenarioIndex)
		assert.Equal(t, convID, step.ConversationID)

		stored, err := store.LookupChatbotSessionStepByID(ctx, s, step.ID)
		assert.NoError(t, err)
		assert.Equal(t, "active", stored.Status)
	})

	t.Run("reuses an existing step row", func(t *testing.T) {
		scenario := &types.ChatbotScenario{ID: "intro2", Type: "form"}
		s1, err := svc.StartStep(ctx, sessionID, scenario, convID, 1)
		assert.NoError(t, err)
		s2, err := svc.StartStep(ctx, sessionID, scenario, convID, 1)
		assert.NoError(t, err)
		assert.Equal(t, s1.ID, s2.ID)
	})

	t.Run("before-automation failure marks step failed", func(t *testing.T) {
		scenario := &types.ChatbotScenario{
			ID:   "broken",
			Type: "conversation",
			Automation: types.ChatbotScenarioAutomation{
				Before: types.ChatbotAutomationHook{
					Automation: fmt.Sprintf("corteza::automation:ng-automation/%d", nextID()),
				},
			},
		}
		step, err := svc.StartStep(ctx, sessionID, scenario, convID, 2)
		assert.Error(t, err)
		assert.NotNil(t, step)
		assert.Equal(t, "failed", step.Status)
	})
}

func TestFinalizeStep(t *testing.T) {
	ctx := context.Background()
	svc, s, sessionID := newTestChatbotSession(t)
	convID := nextID()

	scenario := &types.ChatbotScenario{ID: "x", Type: "conversation"}
	step, err := svc.StartStep(ctx, sessionID, scenario, convID, 0)
	require.NoError(t, err)

	require.NoError(t, svc.FinalizeStep(ctx, step.ID, sessionID, scenario))

	stored, err := store.LookupChatbotSessionStepByID(ctx, s, step.ID)
	require.NoError(t, err)
	assert.Equal(t, "complete", stored.Status)
}

func TestHandoffLifecycle(t *testing.T) {
	ctx := context.Background()
	svc, s, sessionID := newTestChatbotSession(t)
	convID := nextID()

	scenario := &types.ChatbotScenario{ID: "conv", Type: "conversation"}
	step, err := svc.StartStep(ctx, sessionID, scenario, convID, 0)
	require.NoError(t, err)

	h, err := svc.RequestHandoff(ctx, sessionID, step.ID)
	require.NoError(t, err)
	assert.Equal(t, "requested", h.Status)

	sess, err := svc.FindByID(ctx, sessionID)
	require.NoError(t, err)
	assert.Equal(t, "handoff_requested", sess.Status)

	require.NoError(t, svc.ActivateHandoff(ctx, h.ID))
	sess, _ = svc.FindByID(ctx, sessionID)
	assert.Equal(t, "handoff_active", sess.Status)

	// Closing the handoff MUST resume the session at "active" (not "closed")
	// so the AI loop can pick up further user messages on the same step.
	require.NoError(t, svc.CloseHandoff(ctx, h.ID))
	sess, _ = svc.FindByID(ctx, sessionID)
	assert.Equal(t, "active", sess.Status)

	closed, err := store.LookupChatbotSessionHandoffByID(ctx, s, h.ID)
	require.NoError(t, err)
	assert.Equal(t, "closed", closed.Status)
	assert.NotNil(t, closed.ClosedAt)
}

func TestHandoffBelongsToSession(t *testing.T) {
	ctx := context.Background()
	svc, s, ownerSessionID := newTestChatbotSession(t)

	otherSessionID := nextID()
	require.NoError(t, store.CreateChatbotSession(ctx, s, &types.ChatbotSession{
		ID:        otherSessionID,
		ChatbotID: nextID(),
		Status:    "active",
	}))

	step, err := svc.StartStep(ctx, ownerSessionID, &types.ChatbotScenario{ID: "conv", Type: "conversation"}, nextID(), 0)
	require.NoError(t, err)
	h, err := svc.RequestHandoff(ctx, ownerSessionID, step.ID)
	require.NoError(t, err)

	otherConvID := nextID()

	t.Run("another session cannot accept it", func(t *testing.T) {
		assert.Error(t, svc.AcceptHandoffByID(ctx, nil, otherSessionID, otherConvID, h.ID, 0, "x"))
		stored, _ := store.LookupChatbotSessionHandoffByID(ctx, s, h.ID)
		assert.Equal(t, "requested", stored.Status)
	})

	require.NoError(t, svc.AcceptHandoffByID(ctx, nil, ownerSessionID, nextID(), h.ID, 0, "op"))

	t.Run("another session cannot post operator messages on it", func(t *testing.T) {
		assert.Error(t, svc.SendOperatorMessage(ctx, nil, otherSessionID, otherConvID, h.ID, "hi", "x"))
	})

	t.Run("another session cannot close it", func(t *testing.T) {
		assert.Error(t, svc.CloseHandoffPublic(ctx, otherSessionID, otherConvID, h.ID))
		stored, _ := store.LookupChatbotSessionHandoffByID(ctx, s, h.ID)
		assert.Equal(t, "active", stored.Status)
	})

	t.Run("the owning session can close it", func(t *testing.T) {
		require.NoError(t, svc.CloseHandoffPublic(ctx, ownerSessionID, nextID(), h.ID))
		stored, _ := store.LookupChatbotSessionHandoffByID(ctx, s, h.ID)
		assert.Equal(t, "closed", stored.Status)
	})
}

type hookRunnerStub struct {
	calls  []string
	result *execTypes.ExecutionResult
}

func (h *hookRunnerStub) ExecAndWait(ctx context.Context, id uint64, _ automationTypes.NgAutomationExecParams) (*execTypes.ExecutionResult, error) {
	h.calls = append(h.calls, fmt.Sprintf("checked as %d", pkgAuth.GetIdentityFromContext(ctx).Identity()))
	return h.result, nil
}

func storeHookTaq(t *testing.T, s store.Storer, runAs uint64) types.ChatbotAutomationHook {
	t.Helper()
	id := nextID()
	require.NoError(t, store.CreateAutomationNgAutomation(context.Background(), s, &automationTypes.NgAutomation{ID: id, Handle: fmt.Sprintf("hook_%d", id), RunAs: runAs}))
	return types.ChatbotAutomationHook{Automation: fmt.Sprintf("%s/%d", automationTypes.NgAutomationResourceType, id)}
}

// A hook TAQ that fails is recorded, and the chat step it belongs to goes on.
func TestStepHookFailedRunIsRecorded(t *testing.T) {
	ctx := context.Background()
	svc, s, sessionID := newTestChatbotSession(t)
	pkgAuth.SetSystemUsers(types.UserSet{{ID: nextID(), Handle: pkgAuth.ServiceUserHandle}}, types.RoleSet{{ID: nextID(), Handle: pkgAuth.BypassRoleHandle}})
	log := &recordingActionlog{}
	svc.actionlog = log
	svc.hooks = &hookRunnerStub{result: &execTypes.ExecutionResult{Status: execTypes.StatusFailed, Error: "crm is down"}}

	runAs, _, _ := runAsPeople(t, s)

	hook := storeHookTaq(t, s, 0)
	require.NoError(t, svc.runStepHook(ctx, hook, &types.ChatbotScenario{ID: "s", RunAs: runAs}, sessionID, nextID(), "before"))

	require.Len(t, log.recorded, 1)
	assert.Equal(t, "automation-error", log.recorded[0].Action)
	assert.Contains(t, log.recorded[0].Error, "crm is down")
}

func TestStepHooksRunAs(t *testing.T) {
	ctx := context.Background()
	svc, s, sessionID := newTestChatbotSession(t)
	pkgAuth.SetSystemUsers(types.UserSet{{ID: nextID(), Handle: pkgAuth.ServiceUserHandle}}, types.RoleSet{{ID: nextID(), Handle: pkgAuth.BypassRoleHandle}})
	scenarioRunAs, suspended, _ := runAsPeople(t, s)
	taqRunAs, _, _ := runAsPeople(t, s)

	t.Run("a scenario with a run-as user invokes the hook as that user", func(t *testing.T) {
		runner := &hookRunnerStub{}
		svc.hooks = runner
		require.NoError(t, svc.runStepHook(ctx, storeHookTaq(t, s, taqRunAs), &types.ChatbotScenario{ID: "s", RunAs: scenarioRunAs}, sessionID, nextID(), "before"))
		assert.Equal(t, []string{fmt.Sprintf("checked as %d", scenarioRunAs)}, runner.calls)
	})

	t.Run("a scenario without one invokes it as the TAQ's run-as user", func(t *testing.T) {
		runner := &hookRunnerStub{}
		svc.hooks = runner
		require.NoError(t, svc.runStepHook(ctx, storeHookTaq(t, s, taqRunAs), &types.ChatbotScenario{ID: "s"}, sessionID, nextID(), "before"))
		assert.Equal(t, []string{fmt.Sprintf("checked as %d", taqRunAs)}, runner.calls)
	})

	t.Run("a scenario whose run-as user is suspended does not invoke it", func(t *testing.T) {
		runner := &hookRunnerStub{}
		svc.hooks = runner
		err := svc.runStepHook(ctx, storeHookTaq(t, s, taqRunAs), &types.ChatbotScenario{ID: "s", RunAs: suspended}, sessionID, nextID(), "before")
		assert.Error(t, err)
		assert.Empty(t, runner.calls)
	})

	t.Run("a hook with neither does not run", func(t *testing.T) {
		runner := &hookRunnerStub{}
		svc.hooks = runner
		err := svc.runStepHook(ctx, storeHookTaq(t, s, 0), &types.ChatbotScenario{ID: "s"}, sessionID, nextID(), "before")
		assert.ErrorIs(t, err, ChatbotSessionErrHookWithoutRunAs())
		assert.Empty(t, runner.calls, "a hook without a run-as user is never invoked as the service user")
	})
}

func TestHandoffRunAsIsTheHandoffScenarios(t *testing.T) {
	ctx := context.Background()
	svc, _, sessionID := newTestChatbotSession(t)
	cb := &types.Chatbot{Scenarios: []types.ChatbotScenario{{ID: "intro", RunAs: 11}, {ID: "conv", Type: "conversation", RunAs: 22}}}

	step, err := svc.StartStep(ctx, sessionID, &cb.Scenarios[1], nextID(), 1)
	require.NoError(t, err)
	h, err := svc.RequestHandoff(ctx, sessionID, step.ID)
	require.NoError(t, err)

	assert.Equal(t, uint64(22), svc.handoffRunAs(ctx, cb, sessionID, h))
	assert.Equal(t, uint64(22), svc.handoffRunAs(ctx, cb, sessionID, nil), "without the handoff, the session's current step decides")
}

// A visitor's advance-step moves past a static or conversation step only: a
// consent step waits for its decision, a form step for its required fields,
// and a closed session refuses it without running any step hook again.
func TestAdvanceStepPassesNoConsentOrFormAndRefusesClosedSession(t *testing.T) {
	ctx := context.Background()
	svc, s, sessionID := newTestChatbotSession(t)
	pkgAuth.SetSystemUsers(types.UserSet{{ID: nextID(), Handle: pkgAuth.ServiceUserHandle}}, types.RoleSet{{ID: nextID(), Handle: pkgAuth.BypassRoleHandle}})
	runner := &hookRunnerStub{}
	svc.hooks = runner
	convID := nextID()
	runAs, _, _ := runAsPeople(t, s)

	cb := &types.Chatbot{Scenarios: []types.ChatbotScenario{
		{ID: "consent", Type: "consent", RunAs: runAs, Automation: types.ChatbotScenarioAutomation{After: storeHookTaq(t, s, 0)}},
		{ID: "form", Type: "form", Config: []byte(`{"fields":[{"name":"email","required":true}]}`)},
		{ID: "bye", Type: "static_message", RunAs: runAs, Automation: types.ChatbotScenarioAutomation{After: storeHookTaq(t, s, 0)}},
	}}

	current := func() *types.ChatbotSessionStep {
		step, err := svc.FindStepBySession(ctx, sessionID)
		require.NoError(t, err)
		return step
	}
	status := func() string {
		session, err := svc.FindByID(ctx, sessionID)
		require.NoError(t, err)
		return session.Status
	}

	svc.Start(ctx, cb, sessionID, convID, 0)

	t.Run("a consent step is not passed without a decision", func(t *testing.T) {
		assert.ErrorIs(t, svc.AdvanceStep(ctx, cb, sessionID, convID), ChatbotSessionErrScenarioNeedsSubmit())
		assert.Equal(t, 0, current().ScenarioIndex)
		assert.Equal(t, "active", current().Status)
	})

	require.NoError(t, svc.SubmitConsent(ctx, cb, sessionID, convID, true))

	t.Run("a form step is not passed without its required fields", func(t *testing.T) {
		assert.ErrorIs(t, svc.AdvanceStep(ctx, cb, sessionID, convID), ChatbotSessionErrScenarioNeedsSubmit())
		assert.Equal(t, 1, current().ScenarioIndex)
		assert.Equal(t, "active", current().Status)
		assert.Equal(t, "active", status())
	})

	errs, err := svc.SubmitForm(ctx, cb, sessionID, convID, map[string]string{"email": "a@b.c"})
	require.NoError(t, err)
	require.Empty(t, errs)
	require.Equal(t, 2, current().ScenarioIndex)

	t.Run("a static step is passed and runs its after hook once", func(t *testing.T) {
		require.Len(t, runner.calls, 1, "the consent step's after hook ran on its decision")
		require.NoError(t, svc.AdvanceStep(ctx, cb, sessionID, convID))
		assert.Equal(t, "closed", status())
		assert.Len(t, runner.calls, 2)
	})

	t.Run("a closed session refuses it and runs no hook again", func(t *testing.T) {
		for i := 0; i < 3; i++ {
			assert.ErrorIs(t, svc.AdvanceStep(ctx, cb, sessionID, convID), ChatbotSessionErrSessionNotActive())
		}
		assert.Len(t, runner.calls, 2)
		assert.Equal(t, "closed", status())
	})

	t.Run("closing a closed session again runs no hook again", func(t *testing.T) {
		for i := 0; i < 3; i++ {
			assert.NoError(t, svc.CloseSession(ctx, cb, sessionID, convID))
		}
		assert.Len(t, runner.calls, 2)
		assert.Equal(t, "closed", status())
	})
}

// An operator's force-advance passes any step of a session that is not
// closed.
func TestForceAdvanceStepPassesAnyStepOfAnOpenSession(t *testing.T) {
	ctx := context.Background()
	svc, _, sessionID := newTestChatbotSession(t)
	convID := nextID()
	cb := &types.Chatbot{Scenarios: []types.ChatbotScenario{{ID: "consent", Type: "consent"}}}

	svc.Start(ctx, cb, sessionID, convID, 0)
	require.NoError(t, svc.ForceAdvanceStep(ctx, cb, sessionID, convID))

	session, err := svc.FindByID(ctx, sessionID)
	require.NoError(t, err)
	assert.Equal(t, "closed", session.Status)
	assert.ErrorIs(t, svc.ForceAdvanceStep(ctx, cb, sessionID, convID), ChatbotSessionErrSessionNotActive())
}
