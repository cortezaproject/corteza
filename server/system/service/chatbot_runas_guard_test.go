package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	automationTypes "github.com/crusttech/human/server/automation/types"
	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

type (
	// hookAccess answers read and execute on the TAQs it lists
	hookAccess map[uint64]bool
)

func (h hookAccess) CanReadNgAutomation(_ context.Context, r *automationTypes.NgAutomation) bool {
	return h[r.ID]
}
func (h hookAccess) CanExecuteNgAutomation(_ context.Context, r *automationTypes.NgAutomation) bool {
	return h[r.ID]
}

func withHookAccess(t *testing.T, h hookAccess) {
	t.Helper()
	prev := chatbotHookAccess
	chatbotHookAccess = h
	t.Cleanup(func() { chatbotHookAccess = prev })
}

func seedTaq(t *testing.T, s store.Storer, runAs uint64) (uint64, string) {
	t.Helper()
	id := nextID()
	require.NoError(t, store.CreateAutomationNgAutomation(context.Background(), s, &automationTypes.NgAutomation{ID: id, Handle: fmt.Sprintf("taq_%d", id), RunAs: runAs}))
	return id, fmt.Sprintf("%s/%d", automationTypes.NgAutomationResourceType, id)
}

// A hook runs its TAQ as the TAQ's run-as user, or as its scenario's, so
// pointing one at a TAQ takes read and execute on it; and a hook with neither
// user would have nobody to run as, so it is refused.
func TestChatbotHooksOnSave(t *testing.T) {
	const me, other = uint64(10), uint64(20)
	_, s := newScenarioTestStore(t)
	ctx := a.SetIdentityToContext(context.Background(), a.Authenticated(me))
	svc := &chatbot{store: s, ac: impersonating{}}

	mineID, mine := seedTaq(t, s, other)
	_, theirs := seedTaq(t, s, other)
	nobodyID, nobody := seedTaq(t, s, 0)
	withHookAccess(t, hookAccess{mineID: true, nobodyID: true})

	bot := func(hook string, runAs ...uint64) *types.Chatbot {
		c := &types.Chatbot{}
		for i, r := range runAs {
			c.Scenarios = append(c.Scenarios, types.ChatbotScenario{ID: fmt.Sprintf("s%d", i), RunAs: r})
		}
		c.Scenarios[0].Automation.Before.Automation = hook
		return c
	}

	require.NoError(t, svc.checkHooks(ctx, bot(mine, 0), nil), "a TAQ the caller may execute, with its own run-as user")
	assert.ErrorIs(t, svc.checkHooks(ctx, bot(theirs, 0), nil), ChatbotErrNotAllowedToHookAutomation(), "a TAQ the caller may not execute")
	require.NoError(t, svc.checkHooks(ctx, bot(theirs, 0), bot(theirs, 0)), "an unchanged hook keeps working for an editor")

	require.NoError(t, svc.checkHooks(ctx, bot(nobody, me), nil), "a TAQ without a run-as user, in a scenario with one")
	assert.ErrorIs(t, svc.checkHooks(ctx, bot(nobody, 0), nil), ChatbotErrHookWithoutRunAs(), "neither has a run-as user")

	handoff := func(runAs ...uint64) *types.Chatbot {
		c := bot("", runAs...)
		c.Handoff.Automation.OnRequested.Automation = nobody
		return c
	}
	require.NoError(t, svc.checkHooks(ctx, handoff(me, me), nil), "a handoff hook where every scenario has a run-as user")
	assert.ErrorIs(t, svc.checkHooks(ctx, handoff(me, 0), nil), ChatbotErrHookWithoutRunAs(), "a handoff hook may run in a scenario without one")
}

