package runtime

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// previewingMCP says what a call would change, or fails to.
type previewingMCP struct {
	mockMCP
	preview any
	err     error
	asked   []string
}

func (m *previewingMCP) Preview(_ context.Context, name string, _ map[string]any) (any, error) {
	m.asked = append(m.asked, name)
	return m.preview, m.err
}

// A run that stops to ask carries what the call would change, so the person
// asked sees it before saying yes; the call itself still has not run.
func TestRun_ApprovalCarriesThePreview(t *testing.T) {
	mcp := &previewingMCP{preview: map[string]any{"title": "Brightline — POS refresh"}}
	rt := newRuntime(&mockRegistry{agent: askingAgent()}, toolCallingLLM(), mcp)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "do it"})
	require.NoError(t, err)
	require.NotNil(t, resp.PendingApproval)
	assert.Equal(t, map[string]any{"title": "Brightline — POS refresh"}, resp.PendingApproval.Preview)
	assert.Equal(t, []string{"test_tool"}, mcp.asked)
	assert.Empty(t, mcp.executed, "previewing a call does not run it")
}

// A preview that fails leaves the approval as it is without one.
func TestRun_ApprovalWithoutAPreviewWhenItFails(t *testing.T) {
	mcp := &previewingMCP{err: errors.New("record not found")}
	rt := newRuntime(&mockRegistry{agent: askingAgent()}, toolCallingLLM(), mcp)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "do it"})
	require.NoError(t, err)
	require.NotNil(t, resp.PendingApproval)
	assert.Nil(t, resp.PendingApproval.Preview)
	assert.Equal(t, StatusAwaitingApproval, resp.Status)
}
