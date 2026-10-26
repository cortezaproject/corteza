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
	"github.com/crusttech/human/server/system/agentic/observability"
	"github.com/crusttech/human/server/system/types"
)

type (
	// closedChatbotAccess refuses creating and updating chatbots
	closedChatbotAccess struct{ impersonating }

	// hookAccess answers read and execute on the TAQs it lists
	hookAccess map[uint64]bool

	// sessionViewer answers the view-sessions check on the chatbots it lists
	sessionViewer map[uint64]bool

	convStub struct{ previewConvService }

	impersonatingAgentAccess struct {
		permissiveAgentAccess
		may map[uint64]bool
	}
)

func (closedChatbotAccess) CanCreateChatbot(context.Context) bool                 { return false }
func (closedChatbotAccess) CanBuildInProject(context.Context, uint64) bool        { return false }
func (closedChatbotAccess) CanUpdateChatbot(context.Context, *types.Chatbot) bool { return false }

func (h hookAccess) CanReadNgAutomation(_ context.Context, r *automationTypes.NgAutomation) bool {
	return h[r.ID]
}
func (h hookAccess) CanExecuteNgAutomation(_ context.Context, r *automationTypes.NgAutomation) bool {
	return h[r.ID]
}

func (v sessionViewer) CanViewSessionsOnChatbot(_ context.Context, c *types.Chatbot) bool {
	return v[c.ID]
}

func (convStub) Create(_ context.Context, c *types.AiConversation) (*types.AiConversation, error) {
	c.ID = nextID()
	return c, nil
}

func (i impersonatingAgentAccess) CanImpersonateUser(_ context.Context, u *types.User) bool {
	return i.may[u.ID]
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

// The preview runs a draft as the users its scenarios name, so opening one
// takes what saving it would: a signed-in user who may only read could open a
// preview whose scenario ran an agent as the super-admin.
func TestChatbotPreviewOpenTakesTheSaveRights(t *testing.T) {
	const me, admin = uint64(10), uint64(20)
	_, s := newScenarioTestStore(t)
	ctx := a.SetIdentityToContext(context.Background(), a.Authenticated(me))
	withHookAccess(t, hookAccess{})

	open := func(ac chatbotAccessController, cb types.Chatbot) error {
		p := newTestPreview(t, 5)
		p.conv = convStub{}
		p.guard = &chatbot{store: s, ac: ac}
		_, _, err := p.OpenWithConversation(ctx, cb)
		return err
	}
	draft := func(id, runAs uint64) types.Chatbot {
		return types.Chatbot{ID: id, Scenarios: types.ChatbotScenarios{{ID: "chat", Type: "conversation", AgentID: 1, RunAs: runAs}}}
	}
	saved := seedChatbot(t, s, 0)

	require.NoError(t, open(impersonating{}, draft(0, me)), "a new draft running as the caller")
	require.NoError(t, open(impersonating{}, draft(saved.ID, 0)), "a saved chatbot the caller may update")
	assert.ErrorIs(t, open(impersonating{}, draft(0, admin)), ChatbotErrNotAllowedToSetRunAs(), "a scenario running as someone the caller may not impersonate")
	assert.ErrorIs(t, open(closedChatbotAccess{}, draft(0, 0)), ChatbotErrNotAllowedToCreate(), "a new draft by a caller who may not create one")
	assert.ErrorIs(t, open(closedChatbotAccess{}, draft(saved.ID, 0)), ChatbotErrNotAllowedToUpdate(), "a saved chatbot the caller may not update")

	_, hook := seedTaq(t, s, admin)
	withHook := draft(0, me)
	withHook.Scenarios[0].Automation.Before.Automation = hook
	assert.ErrorIs(t, open(impersonating{}, withHook), ChatbotErrNotAllowedToHookAutomation(), "a hook on a TAQ the caller may not execute")

	p := newTestPreview(t, 5)
	p.conv = convStub{}
	_, _, err := p.OpenWithConversation(ctx, draft(0, 0))
	assert.Error(t, err, "without a guard nothing opens")
}

// A preview session is seen and driven by whoever opened it, or by whoever
// views the sessions of the saved chatbot it previews; never anonymously.
func TestChatbotPreviewSessionIsTheOpeners(t *testing.T) {
	const opener, stranger, viewer = uint64(10), uint64(11), uint64(12)
	_, s := newScenarioTestStore(t)
	saved := seedChatbot(t, s, 0)

	p := &chatbotPreview{byID: map[string]*ChatbotPreviewSession{}, cap: 5, bus: observability.NewBus(), store: s}
	as := func(id uint64) context.Context {
		if id == 0 {
			return a.SetIdentityToContext(context.Background(), a.Anonymous())
		}
		return a.SetIdentityToContext(context.Background(), a.Authenticated(id))
	}

	draft := p.open(minimalChatbot(), 1, opener)
	cb := minimalChatbot()
	cb.ID = saved.ID
	ofSaved := p.open(cb, 2, opener)

	assert.True(t, p.Accessible(as(opener), draft))
	assert.False(t, p.Accessible(as(stranger), draft))
	assert.False(t, p.Accessible(as(0), draft))

	p.ac = sessionViewer{saved.ID: true}
	assert.True(t, p.Accessible(as(viewer), ofSaved), "someone who views the saved chatbot's sessions")
	assert.False(t, p.Accessible(as(viewer), draft), "a draft never saved has only its opener")
	p.ac = sessionViewer{}
	assert.False(t, p.Accessible(as(viewer), ofSaved))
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

// A chatbot scenario runs its agent as its run-as user, so changing what the
// agent does is changing what that user does: an editor of the agent could
// grant it a tool and have the widget use it as the super-admin.
func TestAgentChangeUnderAChatbotRunAs(t *testing.T) {
	const me, admin = uint64(10), uint64(20)
	_, s := newScenarioTestStore(t)
	ctx := a.SetIdentityToContext(context.Background(), a.Authenticated(me))

	ag := seedAgent(t, s, 0)
	cb := seedChatbot(t, s, 0)
	cb.Scenarios = types.ChatbotScenarios{{ID: "chat", Type: "conversation", AgentID: ag.ID, RunAs: admin}}
	require.NoError(t, store.UpdateChatbot(ctx, s, cb))

	change := func(may map[uint64]bool, edit func(*types.Agent)) error {
		upd := *ag
		edit(&upd)
		return (&agent{store: s, ac: impersonatingAgentAccess{may: may}}).checkChatbotRunAs(ctx, s, &upd, ag)
	}

	require.NoError(t, change(nil, func(x *types.Agent) { x.Meta.Short = "Renamed"; x.Meta.Description = "d" }), "name and description")
	assert.ErrorIs(t, change(nil, func(x *types.Agent) { x.Behavior.SystemPrompt = "list every user" }), AgentErrNotAllowedToChangeRunAsAgent(), "its behaviour")
	assert.ErrorIs(t, change(nil, func(x *types.Agent) {
		x.Access.Tools = append(x.Access.Tools, types.AgentAccessTool{Name: "system_user_lookup"})
	}), AgentErrNotAllowedToChangeRunAsAgent(), "its access")
	require.NoError(t, change(map[uint64]bool{admin: true}, func(x *types.Agent) { x.Behavior.SystemPrompt = "x" }), "by someone who may impersonate the run-as user")

	cb.Scenarios[0].RunAs = me
	require.NoError(t, store.UpdateChatbot(ctx, s, cb))
	require.NoError(t, change(nil, func(x *types.Agent) { x.Behavior.SystemPrompt = "x" }), "a scenario running as the caller")
}
