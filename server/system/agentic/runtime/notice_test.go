package runtime

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type statusErr struct {
	status int
	msg    string
}

func (e statusErr) Error() string   { return e.msg }
func (e statusErr) HTTPStatus() int { return e.status }

type codedErr string

func (e codedErr) Error() string      { return string(e) }
func (e codedErr) NoticeCode() string { return string(e) }

// Each way a run can fail has its own code, with what its wording needs.
func TestNotice_Sorts(t *testing.T) {
	for _, tc := range []struct {
		name   string
		err    error
		code   string
		detail map[string]string
	}{
		{"time limit", errTimeout("90s"), NoticeTimeout, map[string]string{"limit": "1m30s"}},
		{"stopped", errStopped(), NoticeStopped, map[string]string{}},
		{"budget", errBudgetExceeded(2000), NoticeBudget, map[string]string{"budget": "2000"}},
		{"key", errLLM(statusErr{401, "Unauthorized (HTTP 401)"}, "m"), NoticeProviderKey, map[string]string{}},
		{"busy", errLLM(statusErr{429, "slow down (HTTP 429)"}, "m"), NoticeProviderBusy, map[string]string{}},
		{"overloaded", errLLM(statusErr{529, "Overloaded (HTTP 529)"}, "m"), NoticeProviderBusy, map[string]string{}},
		{"model", errLLM(statusErr{400, "Invalid model: nope (HTTP 400)"}, "nope"), NoticeModelUnavailable, map[string]string{"model": "nope"}},
		{"too long", errLLM(statusErr{400, "prompt is too long: 300000 tokens (HTTP 400)"}, "m"), NoticeTooLong, map[string]string{}},
		{"provider down", errLLM(statusErr{500, "HTTP 500: oops"}, "m"), NoticeProviderFailed, map[string]string{}},
		{"unreachable", errLLM(fmt.Errorf("dial tcp: connection refused"), "m"), NoticeProviderFailed, map[string]string{}},
		{"no provider", errLLM(fmt.Errorf("wrapped: %w", codedErr("no_provider")), ""), "no_provider", map[string]string{}},
		{"tools", errMCP(fmt.Errorf("no route")), NoticeToolsFailed, map[string]string{}},
		{"guard", errGuardBlocked("asks for a password"), NoticeGuardBlocked, map[string]string{"reason": "asks for a password"}},
		{"canary", errCanaryTriggered(), NoticeWithheld, map[string]string{}},
		{"anything else", errors.New("boom"), NoticeFailed, map[string]string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, detail := Notice(tc.err)
			assert.Equal(t, tc.code, code)
			assert.Equal(t, tc.detail, detail)
		})
	}
}

// A run's context ends either because the person stopped it or because its
// time ran out; the two are told apart.
func TestCtxErr_StopIsNotATimeout(t *testing.T) {
	stopped, stop := context.WithCancel(context.Background())
	stop()
	code, _ := Notice(ctxErr(stopped, "5m"))
	assert.Equal(t, NoticeStopped, code)

	late, cancel := context.WithTimeout(context.Background(), time.Nanosecond)
	defer cancel()
	<-late.Done()
	code, detail := Notice(ctxErr(late, "5m"))
	assert.Equal(t, NoticeTimeout, code)
	assert.Equal(t, "5m0s", detail["limit"])
}

// A webapp run that fails ends its conversation with a notice saying why;
// one that succeeds, or that nobody in the webapp started, stores none.
func TestRun_StoresANoticeWhenItFails(t *testing.T) {
	run := func(webapp bool, llm *mockLLM) []string {
		agent, tools := manyTools(1)
		store := &historyStore{}
		rt := newRuntimeWithStore(&mockRegistry{agent: agent}, llm, &mockMCP{tools: tools, result: "ok"}, store)
		_, _ = rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "a question", Webapp: webapp})
		roles := []string{}
		for _, m := range store.conv.Messages {
			roles = append(roles, m.Role)
		}
		return roles
	}
	busy := func() *mockLLM {
		return &mockLLM{callErrors: []error{statusErr{429, "slow down (HTTP 429)"}}}
	}

	assert.Equal(t, []string{"context", "user", roleNotice}, run(true, busy()))
	assert.Equal(t, []string{"context", "user"}, run(false, busy()))
	assert.NotContains(t, run(true, &mockLLM{responses: []LLMResponse{{Text: "fine"}}}), roleNotice)

	agent, tools := manyTools(1)
	store := &historyStore{}
	rt := newRuntimeWithStore(&mockRegistry{agent: agent}, busy(), &mockMCP{tools: tools, result: "ok"}, store)
	_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "a question", Webapp: true})
	require.Error(t, err)
	last := store.conv.Messages[len(store.conv.Messages)-1]
	assert.Equal(t, NoticeProviderBusy, last.Code)
	assert.Contains(t, last.Content, "slow down")
	require.NotNil(t, last.CreatedAt)
}

// A run whose time limit runs out says so, with the limit.
func TestRun_StoresItsTimeout(t *testing.T) {
	agent, tools := manyTools(1)
	agent.Execution.Limits.Timeout = "1ns"
	store := &historyStore{}
	rt := newRuntimeWithStore(&mockRegistry{agent: agent}, &mockLLM{}, &mockMCP{tools: tools, result: "ok"}, store)

	_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "a question", Webapp: true})
	require.Error(t, err)
	last := store.conv.Messages[len(store.conv.Messages)-1]
	assert.Equal(t, roleNotice, last.Role)
	assert.Equal(t, NoticeTimeout, last.Code)
	assert.Equal(t, "1ns", last.Detail["limit"])
}
