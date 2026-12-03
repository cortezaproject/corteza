package mcpkit

import (
	"context"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Only a tool registered WithPreview is called for a preview, and it knows it
// is one; any other tool is never called early, since it would make the write.
func TestPreviewCallsOnlyAToolThatOffersOne(t *testing.T) {
	var calls []string
	handler := func(name string) func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			calls = append(calls, name)
			if !IsPreview(ctx) {
				return mcp.NewToolResultText("written"), nil
			}
			return WithViewData(mcp.NewToolResultText("preview"), map[string]any{"would": req.GetArguments()["v"]}), nil
		}
	}

	r := NewRegistry()
	r.RegisterTool(mcp.NewTool("thing_update"), "Update thing", handler("thing_update"), WithPreview())
	r.RegisterTool(mcp.NewTool("thing_delete"), "Delete thing", handler("thing_delete"))

	got, err := r.Preview(context.Background(), "thing_update", map[string]any{"v": "new"})
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"would": "new"}, got)

	got, err = r.Preview(context.Background(), "thing_delete", map[string]any{})
	require.NoError(t, err)
	assert.Nil(t, got)

	got, err = r.Preview(context.Background(), "thing_missing", nil)
	require.NoError(t, err)
	assert.Nil(t, got)

	assert.Equal(t, []string{"thing_update"}, calls, "a tool without a preview is never called for one")
	assert.False(t, IsPreview(context.Background()))
}
