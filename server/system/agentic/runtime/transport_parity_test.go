package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// checkingMCP is a registry that checks arguments and names error codes the
// way @Human's own does, and knows no tool outside its list.
type checkingMCP struct {
	mockMCP
}

func (m *checkingMCP) GetTools(_ context.Context, names []string) ([]Tool, error) {
	for _, n := range names {
		found := false
		for _, t := range m.tools {
			found = found || t.Name == n
		}
		if !found {
			return nil, fmt.Errorf("tool not found: %s", n)
		}
	}
	return m.tools, nil
}

func (m *checkingMCP) CheckArguments(tool string, args map[string]any) error {
	for _, t := range m.tools {
		if t.Name != tool {
			continue
		}
		props, _ := t.InputSchema["properties"].(map[string]any)
		for k := range args {
			if _, ok := props[k]; !ok {
				return fmt.Errorf("%s does not take a parameter named %q", tool, k)
			}
		}
	}
	return nil
}

func (m *checkingMCP) DescribeError(err error, tool string) (string, string) {
	return "not_found", "resolve " + tool + "'s resource with its lookup first"
}

func lookupTool() Tool {
	return Tool{Name: "compose_record_lookup", InputSchema: map[string]any{
		"type": "object",
		"properties": map[string]any{
			"namespace": map[string]any{"type": "string"},
			"module":    map[string]any{"type": "string"},
			"sort":      map[string]any{"type": "string"},
		},
	}}
}

func lookupAgent() *types.Agent {
	agent := activeAgent()
	agent.Access.Tools = []types.AgentAccessTool{{Name: "compose_record_lookup", Permission: "always"}}
	return agent
}

// An argument the tool does not take is refused, not dropped: dropped, the
// call answers another question and reports success. The IDs the policy
// check adds to a compose call are not the model's and pass.
func TestRun_UnknownArgumentIsRefused(t *testing.T) {
	mcp := &checkingMCP{mockMCP{tools: []Tool{lookupTool()}, result: "ok"}}
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: "compose_record_lookup", Args: map[string]any{"namespace": "crm", "module": "lead", "orderBy": "createdAt DESC"}}}},
		{ToolCalls: []ToolCall{{ID: "2", Name: "compose_record_lookup", Args: map[string]any{"namespace": "crm", "module": "lead", "sort": "createdAt DESC"}}}},
		{Text: "done"},
	}}
	rt := newRuntime(&mockRegistry{agent: lookupAgent()}, llm, mcp)
	rt.nsModResolver = fixedResolver{}

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "newest leads"})
	require.NoError(t, err)
	require.Len(t, resp.ToolCalls, 2)
	assert.Contains(t, resp.ToolCalls[0].Error, `"orderBy"`)
	assert.Empty(t, resp.ToolCalls[1].Error, "namespaceID and moduleID the policy added are not the model's")
	require.Len(t, mcp.executed, 1)
	assert.Equal(t, "createdAt DESC", mcp.executed[0].Args["sort"])
}

// A failed call reads to the model as it reads to an MCP client: its code and
// the move that follows, not a bare message.
func TestRun_ToolErrorCarriesCodeAndNext(t *testing.T) {
	mcp := &checkingMCP{mockMCP{tools: []Tool{lookupTool()}, execErr: errors.New(`module "leads" not found`)}}
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: "compose_record_lookup", Args: map[string]any{"namespace": "crm", "module": "leads"}}}},
		{Text: "done"},
	}}
	rt := newRuntime(&mockRegistry{agent: lookupAgent()}, llm, mcp)
	rt.nsModResolver = fixedResolver{}

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "leads"})
	require.NoError(t, err)
	assert.Equal(t, `module "leads" not found`, resp.ToolCalls[0].Error, "people see the message")

	data := lastToolResult(t, llm.captured[1])
	var got struct{ Error map[string]string }
	require.NoError(t, json.Unmarshal([]byte(data), &got), data)
	assert.Equal(t, map[string]string{
		"code":    "not_found",
		"message": `module "leads" not found`,
		"next":    "resolve compose_record_lookup's resource with its lookup first",
	}, got.Error)
}

// argumentMCP describes every failure as a wrong argument, with the move an
// MCP client is given.
type argumentMCP struct{ checkingMCP }

func (m *argumentMCP) DescribeError(err error, tool string) (string, string) {
	return "invalid_argument", "call human_tool_load with " + tool + " for the parameter documentation, then retry"
}

// A wrong argument sends the agent to the tool's own documentation, which it
// already holds, not to human_tool_load, which it does not have.
func TestRun_ArgumentErrorPointsAtTheToolsOwnDocs(t *testing.T) {
	mcp := &argumentMCP{checkingMCP{mockMCP{tools: []Tool{lookupTool()}, execErr: errors.New("sort must be a field name")}}}
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: "compose_record_lookup", Args: map[string]any{"namespace": "crm", "module": "leads", "sort": "?"}}}},
		{Text: "done"},
	}}
	rt := newRuntime(&mockRegistry{agent: lookupAgent()}, llm, mcp)
	rt.nsModResolver = fixedResolver{}

	_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "leads"})
	require.NoError(t, err)

	data := lastToolResult(t, llm.captured[1])
	var got struct{ Error map[string]string }
	require.NoError(t, json.Unmarshal([]byte(data), &got), data)
	assert.Equal(t, "invalid_argument", got.Error["code"])
	assert.NotContains(t, got.Error["next"], "human_tool_load")
	assert.Contains(t, got.Error["next"], "compose_record_lookup's parameters in its description")
}

// missingResolver finds no namespace or module.
type missingResolver struct{ fixedResolver }

func (missingResolver) Resolve(context.Context, string, string) (uint64, uint64, error) {
	return 0, 0, errors.New(`module "leads" not found in crm`)
}

// A module the runtime cannot resolve before the call reads the same way as
// one the tool cannot find.
func TestRun_UnresolvedModuleCarriesCodeAndNext(t *testing.T) {
	mcp := &checkingMCP{mockMCP{tools: []Tool{lookupTool()}, result: "ok"}}
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: "compose_record_lookup", Args: map[string]any{"namespace": "crm", "module": "leads"}}}},
		{Text: "done"},
	}}
	rt := newRuntime(&mockRegistry{agent: lookupAgent()}, llm, mcp)
	rt.nsModResolver = missingResolver{}

	_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "leads"})
	require.NoError(t, err)
	assert.JSONEq(t,
		`{"error":{"code":"not_found","message":"module \"leads\" not found in crm","next":"resolve compose_record_lookup's resource with its lookup first"}}`,
		lastToolResult(t, llm.captured[1]))
	assert.Empty(t, mcp.executed)
}

// A name the agent holds no tool by is a slip: the model is pointed at the
// tool it meant, not told to give up on alternatives.
func TestRun_MisspelledToolIsPointedAtTheRightOne(t *testing.T) {
	mcp := &checkingMCP{mockMCP{tools: []Tool{lookupTool()}, result: "ok"}}
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: "compose_records_lookup", Args: map[string]any{"namespace": "crm"}}}},
		{Text: "done"},
	}}
	rt := newRuntime(&mockRegistry{agent: lookupAgent()}, llm, mcp)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "leads"})
	require.NoError(t, err)
	assert.Equal(t, `Not run: no tool is named "compose_records_lookup". Did you mean "compose_record_lookup"? Call it by its exact name.`, resp.ToolCalls[0].Error)
	assert.NotContains(t, lastToolResult(t, llm.captured[1]), "Do not retry")
}

// A tool that exists but is not granted is still an access denial, which
// the model reads in the console's words.
func TestRun_UngrantedToolIsStillDenied(t *testing.T) {
	mcp := &checkingMCP{mockMCP{tools: []Tool{lookupTool(), {Name: "compose_record_delete"}}, result: "ok"}}
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: "compose_record_delete", Args: map[string]any{}}}},
		{Text: "done"},
	}}
	rt := newRuntime(&mockRegistry{agent: lookupAgent()}, llm, mcp)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "delete"})
	require.NoError(t, err)
	seen := lastToolResult(t, llm.captured[1])
	assert.Contains(t, seen, "Access denied: this assistant has not been given this; an admin can grant it under this assistant's Tools & access.")
	assert.NotContains(t, seen, "compose_record_delete", "the model reads the denial in the console's words")
	assert.Contains(t, resp.ToolCalls[0].Error, `"compose_record_delete"`, "the run's log keeps the reason")
}

// With an allow list, a compose call that names no namespace is a missing
// argument to send again, not a refusal of access.
func TestRun_MissingNamespaceUnderAnAllowListIsAMissingArgument(t *testing.T) {
	agent := lookupAgent()
	agent.Access.Allow = []types.AgentAccessAllow{{NamespaceID: 7}}
	mcp := &checkingMCP{mockMCP{tools: []Tool{lookupTool()}, result: "ok"}}
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: "compose_record_lookup", Args: map[string]any{"module": "lead"}}}},
		{Text: "done"},
	}}
	rt := newRuntime(&mockRegistry{agent: agent}, llm, mcp)
	rt.nsModResolver = fixedResolver{}

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "leads"})
	require.NoError(t, err)
	assert.Equal(t, "Not run: namespace is required but was not specified. Call it again with it.", resp.ToolCalls[0].Error)
	assert.Empty(t, mcp.executed)
}

// An agent with no step limit of its own stops after 50 model steps.
func TestRun_DefaultStepLimit(t *testing.T) {
	mcp := &mockMCP{tools: []Tool{{Name: "test_tool"}}, result: "ok"}
	loop := make([]LLMResponse, 200)
	for i := range loop {
		loop[i] = LLMResponse{ToolCalls: []ToolCall{{ID: fmt.Sprint(i), Name: "test_tool", Args: map[string]any{}}}}
	}
	llm := &mockLLM{responses: loop}
	rt := newRuntime(&mockRegistry{agent: activeAgent()}, llm, mcp)

	_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "go"})
	require.NoError(t, err)
	assert.Len(t, mcp.executed, 50)
}

func lastToolResult(t *testing.T, history []types.AiConversationMessage) string {
	t.Helper()
	for i := len(history) - 1; i >= 0; i-- {
		if history[i].Role == "tool" && len(history[i].ToolResults) > 0 {
			return history[i].ToolResults[0].Data
		}
	}
	t.Fatal("no tool result in the history")
	return ""
}
