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
		ac:        DefaultAccessControl,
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

func (h *hookRunnerStub) ExecTriggered(ctx context.Context, id uint64, _ automationTypes.NgAutomationExecParams) (*execTypes.ExecutionResult, error) {
	h.calls = append(h.calls, fmt.Sprintf("triggered as %d", pkgAuth.GetIdentityFromContext(ctx).Identity()))
	return h.result, nil
}

func (h *hookRunnerStub) ExecAndWait(ctx context.Context, id uint64, _ automationTypes.NgAutomationExecParams) (*execTypes.ExecutionResult, error) {
	h.calls = append(h.calls, fmt.Sprintf("checked as %d", pkgAuth.GetIdentityFromContext(ctx).Identity()))
	return h.result, nil
}

// A hook TAQ that fails is recorded, and the chat step it belongs to goes on.
func TestStepHookFailedRunIsRecorded(t *testing.T) {
	ctx := context.Background()
	svc, _, sessionID := newTestChatbotSession(t)
	pkgAuth.SetSystemUsers(types.UserSet{{ID: nextID(), Handle: pkgAuth.ServiceUserHandle}}, types.RoleSet{{ID: nextID(), Handle: pkgAuth.BypassRoleHandle}})
	log := &recordingActionlog{}
	svc.actionlog = log
	svc.hooks = &hookRunnerStub{result: &execTypes.ExecutionResult{Status: execTypes.StatusFailed, Error: "crm is down"}}

	hook := types.ChatbotAutomationHook{Automation: fmt.Sprintf("%s/%d", automationTypes.NgAutomationResourceType, nextID())}
	require.NoError(t, svc.runStepHook(ctx, hook, &types.ChatbotScenario{ID: "s"}, sessionID, nextID(), "before"))

	require.Len(t, log.recorded, 1)
	assert.Equal(t, "automation-error", log.recorded[0].Action)
	assert.Contains(t, log.recorded[0].Error, "crm is down")
}

func TestStepHooksRunAsTheScenarioRunAs(t *testing.T) {
	ctx := context.Background()
	svc, _, sessionID := newTestChatbotSession(t)
	pkgAuth.SetSystemUsers(types.UserSet{{ID: nextID(), Handle: pkgAuth.ServiceUserHandle}}, types.RoleSet{{ID: nextID(), Handle: pkgAuth.BypassRoleHandle}})
	runner := &hookRunnerStub{}
	svc.hooks = runner

	hook := types.ChatbotAutomationHook{Automation: fmt.Sprintf("%s/%d", automationTypes.NgAutomationResourceType, nextID())}
	const runAs = 4242

	require.NoError(t, svc.runStepHook(ctx, hook, &types.ChatbotScenario{ID: "s", RunAs: runAs}, sessionID, nextID(), "before"))
	require.NoError(t, svc.runStepHook(ctx, hook, &types.ChatbotScenario{ID: "s"}, sessionID, nextID(), "before"))

	assert.Equal(t, []string{
		fmt.Sprintf("checked as %d", runAs),
		fmt.Sprintf("triggered as %d", pkgAuth.ServiceUser().Identity()),
	}, runner.calls, "a scenario with RunAs runs its hook as that user with the execute check; one without keeps the service user")
}
