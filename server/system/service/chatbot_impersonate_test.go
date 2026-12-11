package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	pkgAuth "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/agentic/runtime"
	"github.com/crusttech/human/server/system/types"
)

// identityRunner records whose identity each agent run carried.
type identityRunner struct{ ran chan uint64 }

func (r *identityRunner) Run(ctx context.Context, _ *runtime.AgentRequest) (*runtime.AgentResponse, error) {
	r.ran <- pkgAuth.GetIdentityFromContext(ctx).Identity()
	return &runtime.AgentResponse{}, nil
}

// runAsPeople stores a person who can sign in, one suspended and one deleted.
func runAsPeople(t *testing.T, s store.Storer) (valid, suspended, deleted uint64) {
	t.Helper()
	ctx := context.Background()
	at := time.Now()
	valid, suspended, deleted = nextID(), nextID(), nextID()
	for _, u := range []*types.User{
		{ID: valid, CreatedAt: at},
		{ID: suspended, CreatedAt: at, SuspendedAt: &at},
		{ID: deleted, CreatedAt: at, DeletedAt: &at},
	} {
		u.Handle, u.Email = fmt.Sprintf("u%d", u.ID), fmt.Sprintf("%d@test.local", u.ID)
		require.NoError(t, store.CreateUser(ctx, s, u))
	}
	return
}

// A chatbot's agent answers a visitor as the scenario's run-as person only
// while that person can sign in, as a workflow or TAQ does. Example: an
// account suspended for leaving the company kept answering an anonymous
// visitor with its roles until someone edited the chatbot.
func TestChatbotAgentRefusesAnInvalidRunAs(t *testing.T) {
	ctx := context.Background()
	svc, s, sessionID := newTestChatbotSession(t)
	pkgAuth.SetSystemUsers(types.UserSet{{ID: nextID(), Handle: pkgAuth.ServiceUserHandle}}, types.RoleSet{{ID: nextID(), Handle: pkgAuth.BypassRoleHandle}})
	valid, suspended, deleted := runAsPeople(t, s)

	agent := &types.Agent{ID: nextID(), Handle: "answers", CreatedAt: *now()}
	require.NoError(t, store.CreateAgent(ctx, s, agent))

	runner := &identityRunner{ran: make(chan uint64, 1)}
	svc.runtime = runner
	chatbot := func(runAs uint64) *types.Chatbot {
		return &types.Chatbot{ID: nextID(), Scenarios: types.ChatbotScenarios{{ID: "chat", Type: "conversation", AgentID: agent.ID, RunAs: runAs}}}
	}
	_, err := svc.StartStep(ctx, sessionID, nil, nextID(), 0)
	require.NoError(t, err)

	for name, runAs := range map[string]uint64{"suspended": suspended, "deleted": deleted, "never existed": nextID()} {
		t.Run("a "+name+" person is refused", func(t *testing.T) {
			err := svc.SubmitMessage(ctx, chatbot(runAs), sessionID, nextID(), "hello")
			assert.ErrorIs(t, err, ChatbotSessionErrAgentUnavailable())
			select {
			case id := <-runner.ran:
				t.Fatalf("the agent ran as %d", id)
			case <-time.After(100 * time.Millisecond):
			}
		})
	}

	t.Run("a person who can sign in is who the agent runs as", func(t *testing.T) {
		require.NoError(t, svc.SubmitMessage(ctx, chatbot(valid), sessionID, nextID(), "hello"))
		select {
		case id := <-runner.ran:
			assert.Equal(t, valid, id)
		case <-time.After(5 * time.Second):
			t.Fatal("the agent never ran")
		}
	})
}

// The chatbot preview runs its agent the same way and refuses the same people.
func TestChatbotPreviewAgentRefusesAnInvalidRunAs(t *testing.T) {
	ctx := context.Background()
	_, s, _ := newTestChatbotSession(t)
	pkgAuth.SetSystemUsers(types.UserSet{{ID: nextID(), Handle: pkgAuth.ServiceUserHandle}}, types.RoleSet{{ID: nextID(), Handle: pkgAuth.BypassRoleHandle}})
	valid, suspended, deleted := runAsPeople(t, s)

	agent := &types.Agent{ID: nextID(), Handle: "answers_preview", Status: "active", CreatedAt: *now()}
	require.NoError(t, store.CreateAgent(ctx, s, agent))

	runner := &identityRunner{ran: make(chan uint64, 1)}
	pv := newTestPreview(t, 8)
	pv.store = s
	pv.runtime = runner
	pv.agent = previewAgents{agent}
	pv.conv = noConversation{}
	open := func(runAs uint64) *ChatbotPreviewSession {
		ps := pv.Open(types.Chatbot{Scenarios: types.ChatbotScenarios{{ID: "chat", Type: "conversation", AgentID: agent.ID, RunAs: runAs}}}, 1)
		pv.StartStep(ps, 0)
		return ps
	}

	for name, runAs := range map[string]uint64{"suspended": suspended, "deleted": deleted, "never existed": nextID()} {
		t.Run("a "+name+" person is refused", func(t *testing.T) {
			assert.ErrorIs(t, pv.SubmitMessage(ctx, open(runAs), "hello"), ChatbotSessionErrAgentUnavailable())
			select {
			case id := <-runner.ran:
				t.Fatalf("the agent ran as %d", id)
			case <-time.After(100 * time.Millisecond):
			}
		})
	}

	t.Run("a person who can sign in is who the agent runs as", func(t *testing.T) {
		require.NoError(t, pv.SubmitMessage(ctx, open(valid), "hello"))
		select {
		case id := <-runner.ran:
			assert.Equal(t, valid, id)
		case <-time.After(5 * time.Second):
			t.Fatal("the agent never ran")
		}
	})
}

// previewAgents finds the agents it holds.
type previewAgents []*types.Agent

func (aa previewAgents) FindByID(_ context.Context, id uint64) (*types.Agent, error) {
	for _, a := range aa {
		if a.ID == id {
			return a, nil
		}
	}
	return nil, store.ErrNotFound
}

// noConversation holds no conversation.
type noConversation struct{ previewConvService }

func (noConversation) FindByID(context.Context, uint64) (*types.AiConversation, error) {
	return nil, store.ErrNotFound
}
