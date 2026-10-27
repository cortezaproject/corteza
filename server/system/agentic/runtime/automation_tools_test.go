package runtime

import (
	"context"
	"errors"
	"testing"

	autoTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockTAQs map[uint64]*autoTypes.NgAutomation

func (m mockTAQs) FindByID(_ context.Context, id uint64) (*autoTypes.NgAutomation, error) {
	if t, ok := m[id]; ok {
		return t, nil
	}
	return nil, errors.New("not found")
}

func (m mockTAQs) LookupByHandle(_ context.Context, _ uint64, _ string) (*autoTypes.NgAutomation, error) {
	return nil, errors.New("not found")
}

type mockWorkflows map[uint64]*autoTypes.Workflow

func (m mockWorkflows) FindByID(_ context.Context, id uint64) (*autoTypes.Workflow, error) {
	if w, ok := m[id]; ok {
		return w, nil
	}
	return nil, errors.New("not found")
}

func (m mockWorkflows) LookupByHandle(_ context.Context, _ uint64, _ string) (*autoTypes.Workflow, error) {
	return nil, errors.New("not found")
}

func mustVars(t *testing.T, in map[string]any) *expr.Vars {
	t.Helper()
	v, err := expr.NewVars(in)
	require.NoError(t, err)
	return v
}

// automationRuntime runs an agent granted TAQ 501 (no agentic trigger; an
// Integer and a String in its scope, "queue" pinned) and workflow 601.
func automationRuntime(t *testing.T, permission string, llm *mockLLM) (*runtime, *mockMCP) {
	t.Helper()
	agent := &types.Agent{ID: 42, Status: "active", Access: types.AgentAccess{Tools: []types.AgentAccessTool{
		{
			Name:       "taq_501",
			Permission: permission,
			Context:    types.AgentAccessToolContext{Overrides: map[string]any{"queue": "urgent"}},
		},
		{Name: "workflow_601", Permission: permission, Description: "Use it to close a deal."},
	}}}

	mcp := &mockMCP{result: "ok"}
	rt := newRuntime(&mockRegistry{agent: agent}, llm, mcp)
	rt.SetTAQService(mockTAQs{501: {
		ID:     501,
		Handle: "refresh_totals",
		Meta:   &autoTypes.NgAutomationMeta{Short: "Refresh totals", Description: "Recomputes every total."},
		Scope: mustVars(t, map[string]any{
			"limit": expr.Must(expr.NewInteger(10)),
			"note":  expr.Must(expr.NewString("x")),
			"queue": expr.Must(expr.NewString("bulk")),
		}),
	}})
	rt.SetWorkflowService(mockWorkflows{601: {
		ID:     601,
		Handle: "close_deal",
		Meta:   &autoTypes.WorkflowMeta{Name: "Close deal"},
		Scope:  mustVars(t, map[string]any{"dealID": "1", "won": true}),
	}})
	return rt, mcp
}

func findTool(tools []Tool, name string) *Tool {
	for i := range tools {
		if tools[i].Name == name {
			return &tools[i]
		}
	}
	return nil
}

// A TAQ or workflow granted in access.tools is a typed tool of its own, and the
// prompt carries no automation list for the model to look up and execute.
func TestRun_GrantedAutomationsAreTypedTools(t *testing.T) {
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{
			{ID: "1", Name: "taq_501", Args: map[string]any{"limit": 3, "queue": "bulk"}},
			{ID: "2", Name: "workflow_601", Args: map[string]any{"dealID": "9"}},
		}},
		{Text: "done"},
	}}
	rt, mcp := automationRuntime(t, "always", llm)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "refresh"})
	require.NoError(t, err)
	require.Equal(t, StatusComplete, resp.Status)

	prompt := llm.capturedPrompts[0]
	assert.NotContains(t, prompt, "AVAILABLE TAQs")
	assert.NotContains(t, prompt, "automation_taq_lookup")
	assert.Contains(t, prompt, "- Close deal: Use it to close a deal.", "a minted tool is listed by its title")

	tools := llm.capturedTools[0]
	taq := findTool(tools, "taq_501")
	require.NotNil(t, taq)
	assert.Equal(t, "Refresh totals", taq.Title)
	assert.Contains(t, taq.Description, "Recomputes every total.")
	assert.Contains(t, taq.Description, "Pinned: queue")
	assert.Equal(t, map[string]any{
		"type": "object",
		"properties": map[string]any{
			"limit": map[string]any{"type": "integer"},
			"note":  map[string]any{"type": "string"},
		},
	}, taq.InputSchema, "the overridden input is not offered")

	wf := findTool(tools, "workflow_601")
	require.NotNil(t, wf)
	assert.Equal(t, "Close deal", wf.Title)
	assert.Contains(t, wf.Description, "Use it to close a deal.")
	assert.Equal(t, map[string]any{
		"type": "object",
		"properties": map[string]any{
			"dealID": map[string]any{"type": "string"},
			"won":    map[string]any{"type": "boolean"},
		},
		"additionalProperties": true,
	}, wf.InputSchema)

	require.Len(t, mcp.executed, 2)
	assert.Equal(t, "automation_taq_exec", mcp.executed[0].Name)
	assert.Equal(t, map[string]any{
		"taq":   "501",
		"input": map[string]any{"limit": 3, "queue": "urgent"},
	}, mcp.executed[0].Args, "the override replaces what the model sent")
	assert.Equal(t, "automation_workflow_exec", mcp.executed[1].Name)
	assert.Equal(t, map[string]any{
		"workflow": "601",
		"input":    map[string]any{"dealID": "9"},
	}, mcp.executed[1].Args)

	require.Len(t, resp.ToolCalls, 2)
	assert.Equal(t, "taq_501", resp.ToolCalls[0].Tool)
	assert.Empty(t, resp.ToolCalls[0].Error)
}

// A TAQ with an onAgentic trigger takes that trigger's typed input and runs
// from it.
func TestTaqTool_AgenticTrigger(t *testing.T) {
	tool := taqTool(types.AgentAccessTool{
		Name:    "taq_7",
		Context: types.AgentAccessToolContext{Defaults: map[string]any{"count": 1}},
	}, &autoTypes.NgAutomation{
		ID:     7,
		Handle: "notify",
		Triggers: autoTypes.NgAutomationTriggerSet{
			{Handle: "onManual", ResourceType: "automation:trigger:manual"},
			{Handle: "onAgent", ResourceType: agenticTriggerType, InputSchema: autoTypes.NgAutomationTriggerSchema{
				{Name: "subject", Type: "String", Required: true, Description: "What it is about"},
				{Name: "count", Type: "Number", Required: true},
				{Name: "tags", Type: "String[]"},
			}},
		},
	})

	assert.Equal(t, "notify", tool.Title)
	assert.Equal(t, map[string]any{
		"type": "object",
		"properties": map[string]any{
			"subject": map[string]any{"type": "string", "description": "What it is about"},
			"count":   map[string]any{"type": "number"},
			"tags":    map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
		},
		"required": []string{"subject"},
	}, tool.InputSchema, "an input with a default is not required")

	name, args, ok := mintedDispatch(tool, "taq_7", map[string]any{"subject": "hi"})
	require.True(t, ok)
	assert.Equal(t, "automation_taq_exec", name)
	assert.Equal(t, "onAgent", args["entryPoint"])
}

// "ask" on a TAQ or workflow tool suspends the run like any other tool; with
// nobody to ask, it is refused.
func TestRun_AskOnAnAutomationTool(t *testing.T) {
	calling := func() *mockLLM {
		return &mockLLM{responses: []LLMResponse{
			{ToolCalls: []ToolCall{{ID: "1", Name: "taq_501", Args: map[string]any{"limit": 3}}}},
			{Text: "done"},
		}}
	}

	t.Run("suspends", func(t *testing.T) {
		rt, mcp := automationRuntime(t, "", calling())
		resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "refresh"})
		require.NoError(t, err)
		require.Equal(t, StatusAwaitingApproval, resp.Status)
		require.NotNil(t, resp.PendingApproval)
		assert.Equal(t, "taq_501", resp.PendingApproval.Tool)
		assert.Equal(t, "Refresh totals", resp.PendingApproval.Title)
		assert.Equal(t, "write", resp.PendingApproval.Risk)
		assert.Empty(t, mcp.executed)
	})

	t.Run("unattended is refused", func(t *testing.T) {
		rt, mcp := automationRuntime(t, "ask", calling())
		resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "refresh", Unattended: true})
		require.NoError(t, err)
		assert.Equal(t, StatusComplete, resp.Status)
		require.Len(t, resp.ToolCalls, 1)
		assert.Contains(t, resp.ToolCalls[0].Error, "nobody to ask")
		assert.Empty(t, mcp.executed)
	})
}

func TestAutomationJSONType(t *testing.T) {
	for in, want := range map[string]map[string]any{
		"String":          {"type": "string"},
		"ID":              {"type": "string"},
		"Handle":          {"type": "string"},
		"Integer":         {"type": "integer"},
		"UnsignedInteger": {"type": "integer"},
		"Float":           {"type": "number"},
		"Number":          {"type": "number"},
		"Boolean":         {"type": "boolean"},
		"Vars":            {"type": "object"},
		"KV":              {"type": "object"},
		"Any":             {"type": "object"},
		"Array":           {"type": "array"},
		"ID[]":            {"type": "array", "items": map[string]any{"type": "string"}},
		"ComposeRecord":   {"description": "A ComposeRecord value."},
	} {
		assert.Equal(t, want, automationJSONType(in), in)
	}
}
