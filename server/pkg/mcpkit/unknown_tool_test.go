package mcpkit

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func unknownToolServer(t *testing.T) *MCPServer {
	t.Helper()
	reg := NewRegistry()
	reg.RegisterTool(mcp.NewTool("compose_record_lookup", InGroup(GroupUsage), WithRisk(RiskRead)), "Lookup",
		func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return mcp.NewToolResultText(`{"ran":"compose_record_lookup"}`), nil
		})
	reg.RegisterTool(mcp.NewTool("compose_namespace_lookup", InGroup(GroupUsage), WithRisk(RiskRead)), "Lookup",
		func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return mcp.NewToolResultText(`{"ran":"compose_namespace_lookup"}`), nil
		})
	return NewMCPServer(reg, "test", "0")
}

// call sends one tools/call through mcp-go's own dispatch and returns the
// result's text, failing on a JSON-RPC error.
func call(t *testing.T, m *MCPServer, name string) (string, bool) {
	t.Helper()
	req := fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":%q,"arguments":{}}}`, name)
	out, err := json.Marshal(m.server.HandleMessage(context.Background(), json.RawMessage(req)))
	require.NoError(t, err)

	var resp struct {
		Result *struct {
			IsError bool `json:"isError"`
			Content []struct{ Text string }
		}
		Error any
	}
	require.NoError(t, json.Unmarshal(out, &resp))
	require.Nil(t, resp.Error, "a protocol error: %s", out)
	require.NotNil(t, resp.Result, string(out))
	return resp.Result.Content[0].Text, resp.Result.IsError
}

// A misspelled name gets a failed call naming the tool it meant, not a
// protocol error the model cannot read.
func TestUnknownToolNamesTheOneMeant(t *testing.T) {
	text, isErr := call(t, unknownToolServer(t), "compose_records_lookup")
	assert.True(t, isErr)
	assert.JSONEq(t, `{"error":{"code":"unknown_tool","message":"no tool is named \"compose_records_lookup\"; did you mean \"compose_record_lookup\"? Call it by its exact name"}}`, text)
}

func TestUnknownToolWithNothingClosePointsAtSearch(t *testing.T) {
	text, isErr := call(t, unknownToolServer(t), "zzzzzzzz")
	assert.True(t, isErr)
	assert.Contains(t, text, `"next":"find the tool you need with `+toolSearchName)
}

// An old name runs as the tool it now names.
func TestOldToolNameRuns(t *testing.T) {
	text, isErr := call(t, unknownToolServer(t), "compose_namespace_list")
	assert.False(t, isErr)
	assert.Equal(t, `{"ran":"compose_namespace_lookup"}`, text)
}

// The fallback is never listed.
func TestUnknownToolIsNotListed(t *testing.T) {
	m := unknownToolServer(t)
	out, err := json.Marshal(m.server.HandleMessage(context.Background(), json.RawMessage(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)))
	require.NoError(t, err)
	assert.NotContains(t, string(out), unknownToolName)
	assert.Contains(t, string(out), "compose_record_lookup")
}
