package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/cli"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/system/agentic/skills"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	id.Init(cli.Context())
}

// mocks

type mockRegistry struct {
	agent *types.Agent
	err   error
}

func (m *mockRegistry) Get(_ context.Context, _ uint64) (*types.Agent, error) {
	return m.agent, m.err
}

type mockLLM struct {
	responses       []LLMResponse
	callErrors      []error
	callIdx         int
	captured        [][]types.AiConversationMessage
	capturedPrompts []string
	capturedTails   []string
	capturedTools   [][]Tool
	caps            Capabilities
}

func (m *mockLLM) Chat(_ context.Context, req ChatRequest) (*LLMResponse, error) {
	// A copy: the runtime keeps appending to the history it passed in.
	m.captured = append(m.captured, append([]types.AiConversationMessage(nil), req.History...))
	m.capturedPrompts = append(m.capturedPrompts, req.System)
	m.capturedTails = append(m.capturedTails, req.SystemTail)
	m.capturedTools = append(m.capturedTools, req.Tools)
	i := m.callIdx
	m.callIdx++
	if i < len(m.callErrors) && m.callErrors[i] != nil {
		return nil, m.callErrors[i]
	}
	if i < len(m.responses) {
		r := m.responses[i]
		return &r, nil
	}
	return &LLMResponse{Text: "done"}, nil
}

func (m *mockLLM) Capabilities(_ context.Context, _ LLMConfig) (Capabilities, error) {
	return m.caps, nil
}

type mockSkillRegistry struct {
	skills map[string][]*skills.Skill
}

func (m *mockSkillRegistry) ForTool(name string) []*skills.Skill { return m.skills[name] }
func (m *mockSkillRegistry) All() []*skills.Skill {
	var out []*skills.Skill
	for _, ss := range m.skills {
		out = append(out, ss...)
	}
	return out
}

type mockMCP struct {
	tools    []Tool
	toolsErr error
	result   any
	execErr  error
	// inGroup answers ToolNamesIn, keyed "group/maxRisk"; calls records what
	// was asked, so a test can assert the risk ceiling was passed on.
	inGroup map[string][]string
	calls   []string
	// executed records each tool call that reached the registry, ctxs the
	// context each ran in.
	executed []ToolCall
	ctxs     []context.Context
}

func (m *mockMCP) GetTools(_ context.Context, _ []string) ([]Tool, error) {
	return m.tools, m.toolsErr
}

func (m *mockMCP) ExecuteTool(ctx context.Context, name string, args map[string]any) (any, error) {
	m.executed = append(m.executed, ToolCall{Name: name, Args: args})
	m.ctxs = append(m.ctxs, ctx)
	return m.result, m.execErr
}

func (m *mockMCP) ToolNamesIn(group, maxRisk string) []string {
	key := group + "/" + maxRisk
	m.calls = append(m.calls, key)
	return m.inGroup[key]
}

type mockStore struct{}

func (m *mockStore) FindByID(_ context.Context, _ uint64) (*types.AiConversation, error) {
	return nil, errors.New("not found")
}

func (m *mockStore) Create(_ context.Context, c *types.AiConversation) (*types.AiConversation, error) {
	c.ID = 1
	return c, nil
}

func (m *mockStore) Update(_ context.Context, c *types.AiConversation) (*types.AiConversation, error) {
	return c, nil
}

func (m *mockStore) DeleteByID(_ context.Context, _ uint64) error {
	return nil
}

// helpers

func testCtx() context.Context {
	return auth.SetIdentityToContext(context.Background(), auth.Authenticated(1))
}

// activeAgent runs its tool without asking. Most of these tests are about what
// happens once a tool has run; an unstated mode resolves to "ask" for anything
// the registry does not classify as read-only, and the mock classifies nothing.
func activeAgent() *types.Agent {
	return &types.Agent{
		ID:     42,
		Status: "active",
		Access: types.AgentAccess{
			Tools: []types.AgentAccessTool{{Name: "test_tool", Permission: "always"}},
		},
	}
}

// errorCode extracts meta.code from a pkg/errors Error.
func errorCode(err error) string {
	type jsonMarshaler interface {
		MarshalJSON() ([]byte, error)
	}
	jm, ok := err.(jsonMarshaler)
	if !ok {
		return ""
	}
	data, _ := jm.MarshalJSON()
	var v struct {
		Meta struct {
			Code string `json:"code"`
		} `json:"meta"`
	}
	json.Unmarshal(data, &v)
	return v.Meta.Code
}

func newRuntime(reg Registry, llm LLMClient, mcp MCPClient) *runtime {
	return Runtime(reg, llm, mcp, &mockStore{}, nil, nil)
}

//  tests

func TestRun_AgentNotFound(t *testing.T) {
	rt := newRuntime(&mockRegistry{err: errors.New("not found")}, nil, nil)
	_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 99, Input: "hi"})
	require.Error(t, err)
	assert.Equal(t, "agent_not_found", errorCode(err))
}

func TestRun_AgentDisabled(t *testing.T) {
	agent := activeAgent()
	agent.Status = "disabled"
	rt := newRuntime(&mockRegistry{agent: agent}, nil, nil)
	_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi"})
	require.Error(t, err)
	assert.Equal(t, "agent_disabled", errorCode(err))
}

// A run that asks nothing and approves nothing is refused: the context it
// carries would be dropped and the agent would answer to no question.
func TestRun_WithoutInputIsRefused(t *testing.T) {
	rt := newRuntime(&mockRegistry{agent: activeAgent()}, nil, nil)
	_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, ExecContext: map[string]any{"page": "home"}})
	require.Error(t, err)
	assert.Equal(t, "no_input", errorCode(err))
}

type runAccessFunc func(*types.Agent) bool

func (f runAccessFunc) CanRunAgent(_ context.Context, a *types.Agent) bool { return f(a) }

// TL;DR: a run starts only for a caller who may run the agent, whoever starts
// it: the webapp, a chatbot or an automation all come through Run
func TestRun_NeedsRunPermission(t *testing.T) {
	llm := &mockLLM{responses: []LLMResponse{{Text: "Hello"}}}
	rt := newRuntime(&mockRegistry{agent: activeAgent()}, llm, &mockMCP{})

	rt.SetRunAccess(runAccessFunc(func(*types.Agent) bool { return false }))
	_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi"})
	require.Error(t, err)
	assert.Equal(t, "run_denied", errorCode(err))
	assert.Zero(t, llm.callIdx, "the model is never asked")

	rt.SetRunAccess(runAccessFunc(func(a *types.Agent) bool { return a.ID == 42 }))
	_, err = rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi"})
	require.NoError(t, err)
}

func TestRun_MCPError(t *testing.T) {
	rt := newRuntime(
		&mockRegistry{agent: activeAgent()},
		nil,
		&mockMCP{toolsErr: errors.New("mcp failure")},
	)
	_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi"})
	require.Error(t, err)
	assert.Equal(t, "mcp_error", errorCode(err))
}

func TestRun_LLMError(t *testing.T) {
	rt := newRuntime(
		&mockRegistry{agent: activeAgent()},
		&mockLLM{callErrors: []error{errors.New("provider unavailable")}},
		&mockMCP{},
	)
	_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi"})
	require.Error(t, err)
	assert.Equal(t, "llm_error", errorCode(err))
}

func TestRun_TokenLimitExceeded(t *testing.T) {
	agent := activeAgent()
	agent.Execution.Limits.Budget = 10

	rt := newRuntime(
		&mockRegistry{agent: agent},
		&mockLLM{responses: []LLMResponse{
			{
				Text:      "thinking",
				ToolCalls: []ToolCall{{ID: "1", Name: "test_tool", Args: map[string]any{}}},
				Usage:     Usage{InputTokens: 6, OutputTokens: 6, ContextWindow: 12},
			},
		}},
		&mockMCP{result: "ok"},
	)
	_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi"})
	require.Error(t, err)
	assert.Equal(t, "limit_exceeded", errorCode(err))
}

func TestRun_Timeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(testCtx(), time.Nanosecond)
	defer cancel()
	<-ctx.Done() // its time already ran out

	rt := newRuntime(
		&mockRegistry{agent: activeAgent()},
		&mockLLM{},
		&mockMCP{},
	)
	_, err := rt.Run(ctx, &AgentRequest{AgentID: 42, Input: "hi"})
	require.Error(t, err)
	assert.Equal(t, "timeout", errorCode(err))
}

func TestRun_ToolSoftError(t *testing.T) {
	llm := &mockLLM{responses: []LLMResponse{
		{Text: "using tool", ToolCalls: []ToolCall{{ID: "1", Name: "test_tool", Args: map[string]any{}}}},
		{Text: "final answer"},
	}}
	rt := newRuntime(
		&mockRegistry{agent: activeAgent()},
		llm,
		&mockMCP{execErr: errors.New("tool broke")},
	)
	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi"})
	require.NoError(t, err)
	assert.Equal(t, "final answer", resp.Output)
	require.Len(t, resp.ToolCalls, 1)
	assert.Equal(t, "tool broke", resp.ToolCalls[0].Error)
}

func TestRun_WindDownInjected(t *testing.T) {
	agent := activeAgent()
	agent.Execution.Limits.Budget = 100
	agent.Execution.Limits.SoftLimitRatio = 0.5

	llm := &mockLLM{responses: []LLMResponse{
		{
			Text:      "using tool",
			ToolCalls: []ToolCall{{ID: "1", Name: "test_tool", Args: map[string]any{}}},
			Usage:     Usage{InputTokens: 30, OutputTokens: 30, ContextWindow: 60},
		},
		{Text: "final answer"},
	}}
	rt := newRuntime(
		&mockRegistry{agent: agent},
		llm,
		&mockMCP{result: "ok"},
	)
	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi"})
	require.NoError(t, err)
	assert.Equal(t, "final answer", resp.Output)

	// second LLM call should have the wind-down message in its history
	require.Len(t, llm.captured, 2)
	var found bool
	for _, m := range llm.captured[1] {
		if m.Content == "You are reaching the maximum token limit. Please finish up and give your final answer." {
			found = true
		}
	}
	assert.True(t, found, "expected wind-down message in conversation history before second LLM call")
}

func TestRun_SkillActivatedAfterToolCall(t *testing.T) {
	llm := &mockLLM{responses: []LLMResponse{
		{Text: "using tool", ToolCalls: []ToolCall{{ID: "1", Name: "test_tool", Args: map[string]any{}}}},
		{Text: "final answer"},
	}}
	rt := newRuntime(
		&mockRegistry{agent: activeAgent()},
		llm,
		&mockMCP{result: "ok"},
	)
	rt.SetSkillRegistry(&mockSkillRegistry{skills: map[string][]*skills.Skill{
		"test_tool": {{
			Name:     "demo_skill",
			Triggers: []string{"test_tool"},
			Body:     "DEMO_SKILL_BODY_MARKER",
		}},
	}})

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi"})
	require.NoError(t, err)
	assert.Equal(t, "final answer", resp.Output)

	require.Len(t, llm.captured, 2)
	assert.NotContains(t, historyText(llm.captured[0]), "DEMO_SKILL_BODY_MARKER", "no tool called yet, so no skill")

	// The skill arrives with the result of the call that needed it; the system
	// prompt stays as it was, so the provider's cached prefix still matches.
	last := llm.captured[1][len(llm.captured[1])-1]
	require.Len(t, last.ToolResults, 1)
	assert.Contains(t, last.ToolResults[0].Data, "## SKILL: demo_skill\n\nDEMO_SKILL_BODY_MARKER")
	assert.Equal(t, llm.capturedPrompts[0], llm.capturedPrompts[1], "the system prompt never changes within a run")
}

// historyText is everything a conversation says, for asserting on.
func historyText(msgs []types.AiConversationMessage) string {
	var b strings.Builder
	for _, m := range msgs {
		b.WriteString(m.Content)
		for _, r := range m.ToolResults {
			b.WriteString(r.Data)
		}
	}
	return b.String()
}

func TestRun_SkillInjectedOnlyOnce(t *testing.T) {
	llm := &mockLLM{responses: []LLMResponse{
		{Text: "tool 1", ToolCalls: []ToolCall{{ID: "1", Name: "test_tool", Args: map[string]any{}}}},
		{Text: "tool 2", ToolCalls: []ToolCall{{ID: "2", Name: "test_tool", Args: map[string]any{}}}},
		{Text: "final answer"},
	}}
	rt := newRuntime(
		&mockRegistry{agent: activeAgent()},
		llm,
		&mockMCP{result: "ok"},
	)
	rt.SetSkillRegistry(&mockSkillRegistry{skills: map[string][]*skills.Skill{
		"test_tool": {{
			Name:     "demo_skill",
			Triggers: []string{"test_tool"},
			Body:     "DEMO_SKILL_BODY_MARKER",
		}},
	}})

	_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi"})
	require.NoError(t, err)

	require.Len(t, llm.captured, 3)
	count := strings.Count(historyText(llm.captured[2]), "DEMO_SKILL_BODY_MARKER")
	assert.Equal(t, 1, count, "skill body should appear exactly once even after multiple matching tool calls")
}

// A later turn reads the skills the conversation already carries and does not
// attach them again.
func TestRun_SkillNotRepeatedOnALaterTurn(t *testing.T) {
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "2", Name: "test_tool", Args: map[string]any{}}}},
		{Text: "final answer"},
	}}
	store := &historyStore{conv: &types.AiConversation{ID: 9, Messages: types.AiConversationMessages{
		{Role: "user", Content: "earlier"},
		{Role: "assistant", ToolCalls: []types.AiConversationToolCall{{CallID: "1", Name: "test_tool"}}},
		{Role: "tool", ToolResults: []types.AiConversationToolResult{{CallID: "1", Data: "ok\n\n## SKILL: demo_skill\n\nDEMO_SKILL_BODY_MARKER"}}},
		{Role: "assistant", Content: "done"},
	}}}
	rt := newRuntimeWithStore(&mockRegistry{agent: activeAgent()}, llm, &mockMCP{result: "ok"}, store)
	rt.SetSkillRegistry(&mockSkillRegistry{skills: map[string][]*skills.Skill{
		"test_tool": {{Name: "demo_skill", Triggers: []string{"test_tool"}, Body: "DEMO_SKILL_BODY_MARKER"}},
	}})

	_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, ConversationID: 9, Input: "again"})
	require.NoError(t, err)
	assert.Equal(t, 1, strings.Count(historyText(llm.captured[1]), "DEMO_SKILL_BODY_MARKER"))
}

// A skill the model already read with system_skill_lookup is not attached
// again to the first call that needs it, in the same turn or a later one.
func TestRun_SkillLookedUpIsNotAttachedAgain(t *testing.T) {
	agent := activeAgent()
	agent.Access.Tools = append(agent.Access.Tools, types.AgentAccessTool{Name: skillLookupName, Permission: "always"})
	registry := &mockSkillRegistry{skills: map[string][]*skills.Skill{
		"test_tool": {{Name: "demo_skill", Triggers: []string{"test_tool"}, Body: "DEMO_SKILL_BODY_MARKER"}},
	}}
	looked := map[string]any{"name": "demo_skill", "body": "DEMO_SKILL_BODY_MARKER"}

	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: skillLookupName, Args: map[string]any{"skill": "demo_skill"}}}},
		{ToolCalls: []ToolCall{{ID: "2", Name: "test_tool", Args: map[string]any{}}}},
		{Text: "final answer"},
	}}
	rt := newRuntime(&mockRegistry{agent: agent}, llm, &mockMCP{result: looked})
	rt.SetSkillRegistry(registry)

	_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi"})
	require.NoError(t, err)
	require.Len(t, llm.captured, 3)
	assert.NotContains(t, historyText(llm.captured[2]), skillHeader+"demo_skill", "same turn")

	llm = &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "2", Name: "test_tool", Args: map[string]any{}}}},
		{Text: "final answer"},
	}}
	store := &historyStore{conv: &types.AiConversation{ID: 9, Messages: types.AiConversationMessages{
		{Role: "user", Content: "earlier"},
		{Role: "assistant", ToolCalls: []types.AiConversationToolCall{{CallID: "1", Name: skillLookupName}}},
		{Role: "tool", ToolResults: []types.AiConversationToolResult{{CallID: "1", Data: `{"name":"demo_skill","body":"DEMO_SKILL_BODY_MARKER"}`}}},
		{Role: "assistant", Content: "done"},
	}}}
	rt = newRuntimeWithStore(&mockRegistry{agent: agent}, llm, &mockMCP{result: "ok"}, store)
	rt.SetSkillRegistry(registry)

	_, err = rt.Run(testCtx(), &AgentRequest{AgentID: 42, ConversationID: 9, Input: "again"})
	require.NoError(t, err)
	assert.NotContains(t, historyText(llm.captured[1]), skillHeader+"demo_skill", "later turn")
}

// A lookup that returns a skill the conversation already holds carries a
// stub in its place; a skill new to the conversation keeps its text.
func TestRun_SkillLookupStubsAHeldSkill(t *testing.T) {
	agent := activeAgent()
	agent.Access.Tools = append(agent.Access.Tools, types.AgentAccessTool{Name: skillLookupName, Permission: "always"})
	both := map[string]any{"tool": "page_create", "skills": []any{
		map[string]any{"name": "app_setup", "body": "APP_SETUP_BODY"},
		map[string]any{"name": "page_building", "body": "PAGE_BUILDING_BODY"},
	}}
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "2", Name: skillLookupName, Args: map[string]any{"tool": "page_create"}}}},
		{Text: "final answer"},
	}}
	store := &historyStore{conv: &types.AiConversation{ID: 9, Messages: types.AiConversationMessages{
		{Role: "user", Content: "earlier"},
		{Role: "assistant", ToolCalls: []types.AiConversationToolCall{{CallID: "1", Name: skillLookupName}}},
		{Role: "tool", ToolResults: []types.AiConversationToolResult{{CallID: "1", Data: `{"tool":"namespace_create","skills":[{"name":"app_setup","body":"APP_SETUP_BODY"}]}`}}},
		{Role: "assistant", Content: "done"},
	}}}
	rt := newRuntimeWithStore(&mockRegistry{agent: agent}, llm, &mockMCP{result: both}, store)
	rt.SetSkillRegistry(&mockSkillRegistry{})

	_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, ConversationID: 9, Input: "pages now"})
	require.NoError(t, err)
	seen := historyText(llm.captured[1])
	assert.Equal(t, 1, strings.Count(seen, "APP_SETUP_BODY"), "held skill not repeated")
	assert.Contains(t, seen, heldSkillNote)
	assert.Contains(t, seen, "PAGE_BUILDING_BODY", "a new skill keeps its text")
}

// After a summary the earlier text is gone, and the next lookup carries it.
func TestRun_SkillLookupAfterASummaryIsWhole(t *testing.T) {
	agent := activeAgent()
	agent.Access.Tools = append(agent.Access.Tools, types.AgentAccessTool{Name: skillLookupName, Permission: "always"})
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "2", Name: skillLookupName, Args: map[string]any{"skill": "app_setup"}}}},
		{Text: "final answer"},
	}}
	store := &historyStore{conv: &types.AiConversation{ID: 9, Messages: types.AiConversationMessages{
		{Role: "user", Content: "earlier"},
		{Role: "assistant", ToolCalls: []types.AiConversationToolCall{{CallID: "1", Name: skillLookupName}}},
		{Role: "tool", ToolResults: []types.AiConversationToolResult{{CallID: "1", Data: `{"name":"app_setup","body":"APP_SETUP_BODY"}`}}},
		{Role: "assistant", Content: "done"},
	}}}
	store.conv.Messages = append(store.conv.Messages, types.AiConversationMessage{Role: roleSummary, Content: "Built the app."})
	rt := newRuntimeWithStore(&mockRegistry{agent: agent}, llm,
		&mockMCP{result: map[string]any{"name": "app_setup", "body": "APP_SETUP_BODY"}}, store)
	rt.SetSkillRegistry(&mockSkillRegistry{})

	_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, ConversationID: 9, Input: "again"})
	require.NoError(t, err)
	assert.NotContains(t, historyText(llm.captured[1]), heldSkillNote)
	assert.Contains(t, historyText(llm.captured[1]), "APP_SETUP_BODY")
}

func TestStubHeldSkills(t *testing.T) {
	held := map[string]bool{"a": true}
	assert.JSONEq(t, `{"name":"a","note":"`+heldSkillNote+`"}`, stubHeldSkills(`{"name":"a","body":"rules"}`, held), "asked for by name")
	assert.Equal(t, `{"name":"b","body":"x"}`, stubHeldSkills(`{"name":"b","body":"x"}`, held), "untouched when nothing is held")
	assert.Equal(t, `{"skill":"a","file":"refs","body":"ref"}`, stubHeldSkills(`{"skill":"a","file":"refs","body":"ref"}`, held), "a reference file is not the skill")
	got := stubHeldSkills(`{"skills":[{"name":"a","body":"x"}]}`+"\n\ntrailer", held)
	assert.True(t, strings.HasSuffix(got, "\n\ntrailer"), got)
	assert.Empty(t, lookedUpSkills(got), "a stub does not count as read")
	assert.Equal(t, "not json", stubHeldSkills("not json", held))
}

func TestLookedUpSkills(t *testing.T) {
	assert.Equal(t, []string{"a"}, lookedUpSkills(`{"name":"a","description":"d","body":"rules"}`))
	assert.Equal(t, []string{"a", "b"}, lookedUpSkills(`{"skills":[{"name":"a","body":"x"},{"name":"b","body":"y"}]}`+"\n\n## SKILL: c\n\nbody"))
	assert.Empty(t, lookedUpSkills(`{"skill":"a","file":"refs","body":"reference text"}`), "a reference file is not the skill")
	assert.Empty(t, lookedUpSkills(`{"skills":[{"name":"a","description":"catalogue only"}]}`), "no body, not read")
	assert.Empty(t, lookedUpSkills(`not json`))
}

func TestRun_HappyPath(t *testing.T) {
	rt := newRuntime(
		&mockRegistry{agent: activeAgent()},
		&mockLLM{responses: []LLMResponse{{Text: "Hello, how can I help?"}}},
		&mockMCP{},
	)
	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi"})
	require.NoError(t, err)
	assert.Equal(t, "Hello, how can I help?", resp.Output)
	assert.NotZero(t, resp.ConversationID)
}

// askingAgent grants one tool the operator wants to be asked about.
func askingAgent() *types.Agent {
	a := activeAgent()
	a.Access.Tools = []types.AgentAccessTool{{Name: "test_tool", Permission: "ask"}}
	return a
}

func toolCallingLLM() *mockLLM {
	return &mockLLM{responses: []LLMResponse{
		{Text: "using tool", ToolCalls: []ToolCall{{ID: "1", Name: "test_tool", Args: map[string]any{}}}},
		{Text: "final answer"},
	}}
}

// A tool set to "ask" stops the run rather than refusing it: the conversation
// is saved as it stands and resumes once the caller comes back with it
// approved.
func TestRun_StopsForApproval(t *testing.T) {
	rt := newRuntime(&mockRegistry{agent: askingAgent()}, toolCallingLLM(), &mockMCP{})

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "do it"})
	require.NoError(t, err)
	require.Equal(t, StatusAwaitingApproval, resp.Status)
	require.NotNil(t, resp.PendingApproval)
	assert.Equal(t, "test_tool", resp.PendingApproval.Tool)

	// The tool must not have run.
	require.Len(t, resp.ToolCalls, 1)
	assert.Contains(t, resp.ToolCalls[0].Error, "waiting for the user to approve")
}

// The same run with the tool approved goes through and never asks.
func TestRun_ApprovedToolRuns(t *testing.T) {
	rt := newRuntime(&mockRegistry{agent: askingAgent()}, toolCallingLLM(), &mockMCP{})

	resp, err := rt.Run(testCtx(), &AgentRequest{
		AgentID:       42,
		Input:         "do it",
		ApprovedTools: []string{"test_tool"},
	})
	require.NoError(t, err)
	assert.Equal(t, StatusComplete, resp.Status)
	assert.Nil(t, resp.PendingApproval)
	assert.Equal(t, "final answer", resp.Output)
}

// A resume carries the approval and nothing to say. The turn still needs a user
// message: the history it resumes ends in tool results saying the work was not
// done, and something has to tell the agent it may now do it.
func TestRun_ResumeWithoutInput(t *testing.T) {
	rt := newRuntime(&mockRegistry{agent: askingAgent()}, toolCallingLLM(), &mockMCP{})

	resp, err := rt.Run(testCtx(), &AgentRequest{
		AgentID:       42,
		ApprovedTools: []string{"test_tool"},
	})
	require.NoError(t, err)
	assert.Equal(t, StatusComplete, resp.Status)
}

// A run that never stops still says so, so a caller can branch on one field.
func TestRun_ReportsComplete(t *testing.T) {
	rt := newRuntime(&mockRegistry{agent: activeAgent()}, toolCallingLLM(), &mockMCP{})

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi"})
	require.NoError(t, err)
	assert.Equal(t, StatusComplete, resp.Status)
}

// A chatbot widget or an automation-triggered run has nobody to put an approval
// to. Stalling there produces no output and no error, so "ask" is a refusal
// that says which setting would let it run.
func TestRun_UnattendedRefusesInsteadOfAsking(t *testing.T) {
	rt := newRuntime(&mockRegistry{agent: askingAgent()}, toolCallingLLM(), &mockMCP{})

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "do it", Unattended: true})
	require.NoError(t, err)
	assert.Equal(t, StatusComplete, resp.Status, "an unattended run never pauses")
	assert.Nil(t, resp.PendingApproval)

	require.Len(t, resp.ToolCalls, 1)
	assert.Contains(t, resp.ToolCalls[0].Error, "nobody to ask")
	assert.Contains(t, resp.ToolCalls[0].Error, "always")
	assert.Contains(t, resp.ToolCalls[0].Error, "only the agent's administrator", "a widget visitor cannot grant it")
}

// An unattended run with the tool approved up front still goes through, so an
// automation can carry an approval its operator set.
func TestRun_UnattendedRunsAnApprovedTool(t *testing.T) {
	rt := newRuntime(&mockRegistry{agent: askingAgent()}, toolCallingLLM(), &mockMCP{})

	resp, err := rt.Run(testCtx(), &AgentRequest{
		AgentID:       42,
		Input:         "do it",
		Unattended:    true,
		ApprovedTools: []string{"test_tool"},
	})
	require.NoError(t, err)
	assert.Equal(t, StatusComplete, resp.Status)
	assert.Empty(t, resp.ToolCalls[0].Error)
}

// A TAQ or workflow tool is named "taq_<id>" / "workflow_<id>", which names
// nothing anyone recognises and is in no group. Both had to be answered for
// separately, or the prompt reads "may I use taq_510775573053898753 (deletes)".
func TestPendingApprovalDescribesAMintedAutomation(t *testing.T) {
	rt := newRuntime(&mockRegistry{agent: activeAgent()}, nil, &mockMCP{})

	assert.Equal(t, "write", rt.toolRisk("taq_510775573053898753"),
		"running an automation writes; it is not a deletion")
	assert.Equal(t, "write", rt.toolRisk("workflow_510775573053898753"))
	assert.Equal(t, "destructive", rt.toolRisk("compose_record_delete"),
		"a name the write ceiling does not cover deletes")

	// A project tool's risk is read from the project group.
	rt = newRuntime(&mockRegistry{agent: activeAgent()}, nil, &mockMCP{inGroup: map[string][]string{
		"project/write": {"system_project_record_update"},
	}})
	assert.Equal(t, "write", rt.toolRisk("system_project_record_update"))

	// A read tool the operator put behind a prompt reads; it is not a deletion.
	rt = newRuntime(&mockRegistry{agent: activeAgent()}, nil, &mockMCP{inGroup: map[string][]string{
		"project/read":  {"system_project_record_lookup"},
		"project/write": {"system_project_record_lookup"},
	}})
	assert.Equal(t, "read", rt.toolRisk("system_project_record_lookup"))

	ts := planTools([]Tool{
		{Name: "taq_510775573053898753", Title: "Refresh every holding's totals"},
		{Name: "compose_record_create"},
	}, Capabilities{}, nil, false)
	assert.Equal(t, "Refresh every holding's totals", ts.title("taq_510775573053898753"))
	assert.Empty(t, ts.title("compose_record_create"), "no title is better than an invented one")
}

// AllChanges approves every call that deletes nothing, and nothing else: a
// delete, and a TAQ or workflow tool whose effect is its own, still wait.
func TestRun_AllChangesApprovesWhatDeletesNothing(t *testing.T) {
	ask := func(names ...string) *types.Agent {
		a := activeAgent()
		a.Access.Tools = nil
		for _, n := range names {
			a.Access.Tools = append(a.Access.Tools, types.AgentAccessTool{Name: n, Permission: "ask"})
		}
		return a
	}
	groups := map[string][]string{
		"configuring/read":  {"compose_module_lookup"},
		"configuring/write": {"compose_module_lookup", "compose_module_create"},
	}
	calling := func(name string) *mockLLM {
		return &mockLLM{responses: []LLMResponse{
			{ToolCalls: []ToolCall{{ID: "1", Name: name, Args: map[string]any{}}}},
			{Text: "done"},
		}}
	}

	for _, tc := range []struct {
		tool string
		runs bool
	}{
		{"compose_module_create", true},
		{"compose_module_lookup", true},
		{"compose_module_delete", false},
		{"taq_510775573053898753", false},
		{"workflow_510775573053898753", false},
	} {
		t.Run(tc.tool, func(t *testing.T) {
			mcp := &mockMCP{inGroup: groups, result: "ok"}
			rt := newRuntime(&mockRegistry{agent: ask(tc.tool)}, calling(tc.tool), mcp)

			// Asked without it, the prompt says whether it would cover the call.
			first, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "go"})
			require.NoError(t, err)
			require.NotNil(t, first.PendingApproval)
			assert.Equal(t, tc.runs, first.PendingApproval.AllChanges)

			rt = newRuntime(&mockRegistry{agent: ask(tc.tool)}, calling(tc.tool), mcp)
			resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "go", ApprovedTools: []string{AllChanges}})
			require.NoError(t, err)
			if tc.runs {
				assert.Equal(t, StatusComplete, resp.Status)
				assert.Len(t, mcp.executed, 1)
			} else {
				assert.Equal(t, StatusAwaitingApproval, resp.Status)
				assert.Empty(t, mcp.executed)
			}
		})
	}
}

// An unattended run carrying AllChanges still refuses a delete.
func TestRun_UnattendedAllChangesRefusesADelete(t *testing.T) {
	a := activeAgent()
	a.Access.Tools = []types.AgentAccessTool{{Name: "compose_module_delete", Permission: "ask"}}
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: "compose_module_delete", Args: map[string]any{}}}},
		{Text: "done"},
	}}
	mcp := &mockMCP{}
	rt := newRuntime(&mockRegistry{agent: a}, llm, mcp)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "go", Unattended: true, ApprovedTools: []string{AllChanges}})
	require.NoError(t, err)
	assert.Empty(t, mcp.executed)
	assert.Contains(t, resp.ToolCalls[0].Error, "nobody to ask")
}

// A resume with nothing waiting tells the agent what was approved in words,
// never the reserved name.
func TestApprovalNames(t *testing.T) {
	assert.Equal(t, []string{"test_tool", "all changes that delete nothing"},
		approvalNames([]string{"test_tool", AllChanges}))
}

// TL;DR: a run answering in a Messaging conversation cannot post, edit or
// delete messages; its answer is the message the run fills.
// Example: an agent holding the four Messaging message tools is sent only
// react when it answers in room 77, and all four anywhere else.
func TestRun_ChatAnswerHasNoMessageTools(t *testing.T) {
	names := []string{"system_chat_message_create", "system_chat_message_update", "system_chat_message_delete", "system_chat_message_react"}
	held := make([]Tool, len(names))
	for i, n := range names {
		held[i] = Tool{Name: n}
	}
	sent := func(roomID uint64) []string {
		llm := &mockLLM{responses: []LLMResponse{{Text: "done"}}}
		rt := newRuntime(&mockRegistry{agent: activeAgent()}, llm, &mockMCP{tools: held, result: "ok"})
		_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi", ChatRoomID: roomID, Unattended: true})
		require.NoError(t, err)
		require.NotEmpty(t, llm.capturedTools)
		var out []string
		for _, tool := range llm.capturedTools[0] {
			if strings.HasPrefix(tool.Name, "system_chat_") {
				out = append(out, tool.Name)
			}
		}
		return out
	}

	assert.Equal(t, []string{"system_chat_message_react"}, sent(77))
	assert.ElementsMatch(t, names, sent(0))
}
