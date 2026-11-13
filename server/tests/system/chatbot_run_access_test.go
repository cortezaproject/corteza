package system

import (
	"context"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/agentic/observability"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
)

// convEvents collects the agent_error and done events of one conversation.
type convEvents struct {
	convID string
	ch     chan observability.AgentEvent
}

func (c *convEvents) ID() string                           { return "chatbot-run-access-" + c.convID }
func (c *convEvents) OnSpan(observability.AgentSpan) error { return nil }
func (c *convEvents) Flush() error                         { return nil }
func (c *convEvents) Shutdown() error                      { return nil }
func (c *convEvents) OnEvent(e observability.AgentEvent) error {
	if e.ConversationID == c.convID && (e.Event == "agent_error" || e.Event == "done") {
		c.ch <- e
	}
	return nil
}

// TL;DR: a chatbot's conversation scenario runs its agent as the scenario's
// run-as account, and that account needs the Run permission on the agent, not
// only Read.
func TestChatbotSessionNeedsRun(t *testing.T) {
	h := newHelper(t)
	ctx := context.Background()

	runner := &types.User{ID: id.Next(), Email: fmt.Sprintf("bot-runner-%d@example.test", id.Next()), Handle: fmt.Sprintf("bot_runner_%d", id.Next()), CreatedAt: time.Now()}
	h.noError(store.CreateUser(ctx, service.DefaultStore, runner))

	role := &types.Role{ID: id.Next(), Name: "Chatbot runners", Handle: fmt.Sprintf("chatbot_runners_%d", id.Next()), CreatedAt: time.Now()}
	h.noError(store.CreateRole(ctx, service.DefaultStore, role))
	h.noError(store.CreateRoleMember(ctx, service.DefaultStore, &types.RoleMember{
		RoleID:   role.ID,
		Resource: fmt.Sprintf("corteza::system:user/%d", runner.ID),
	}))
	helpers.UpdateRBAC(h.roleID, role.ID)

	ag := &types.Agent{
		ID:        id.Next(),
		Handle:    fmt.Sprintf("bot_run_access_%d", id.Next()),
		Status:    "active",
		CreatedAt: time.Now(),
		Meta:      types.AgentMeta{Short: "Chatbot run access"},
	}
	h.noError(store.CreateAgent(ctx, service.DefaultStore, ag))
	helpers.Allow(role, ag.RbacResource(), "read")

	cb := &types.Chatbot{
		ID:        id.Next(),
		Name:      "Run access bot",
		Handle:    fmt.Sprintf("run_access_bot_%d", id.Next()),
		CreatedAt: time.Now(),
		Scenarios: types.ChatbotScenarios{{ID: "s1", Name: "Ask", Type: "conversation", AgentID: ag.ID, RunAs: runner.ID}},
	}
	h.noError(store.CreateChatbot(ctx, service.DefaultStore, cb))

	sess, conv, err := service.DefaultChatbotSession.Open(ctx, cb)
	h.noError(err)
	events := &convEvents{convID: strconv.FormatUint(conv.ID, 10), ch: make(chan observability.AgentEvent, 8)}
	service.DefaultObsBus.Register(events)
	defer service.DefaultObsBus.Unregister(events)
	service.DefaultChatbotSession.Start(ctx, cb, sess.ID, conv.ID, 0)

	// say sends one visitor message and returns the agent's error, if any.
	say := func() string {
		h.noError(service.DefaultChatbotSession.SubmitMessage(ctx, cb, sess.ID, conv.ID, "hi"))
		var agentErr string
		for {
			select {
			case e := <-events.ch:
				if e.Event == "agent_error" {
					agentErr, _ = e.Details["error"].(string)
					continue
				}
				return agentErr
			case <-time.After(10 * time.Second):
				t.Fatal("the chatbot session sent no done event")
				return ""
			}
		}
	}

	h.a.Contains(say(), "You're not allowed to run this agent")

	helpers.Allow(role, ag.RbacResource(), "run")
	h.a.NotContains(say(), "Run permission", "with Run the scenario gets past the check")
}
