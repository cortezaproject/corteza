package mcpkit

import (
	"context"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A tool is loaded by names, or by name as an agent reading "a named tool"
// sends it.
func TestToolLoadTakesNameForNames(t *testing.T) {
	m := uiTestServer(t)

	for _, args := range []map[string]any{
		{"names": []any{"plain_tool"}},
		{"names": "plain_tool"},
		{"name": "plain_tool"},
	} {
		req := mcp.CallToolRequest{}
		req.Params.Arguments = args
		res, err := m.handleToolLoad(context.Background(), req)
		require.NoError(t, err, "%v", args)
		text, ok := res.Content[0].(mcp.TextContent)
		require.True(t, ok)
		assert.Contains(t, text.Text, `"plain_tool"`, "%v", args)
	}

	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{}
	_, err := m.handleToolLoad(context.Background(), req)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "names is required")
}
