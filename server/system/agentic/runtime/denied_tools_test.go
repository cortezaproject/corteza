package runtime

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/system/types"
)

// strictMCP knows a fixed set of tools and, like the registry, refuses a
// list naming one it does not know.
type strictMCP struct {
	mockMCP
	known map[string]bool
}

func (m *strictMCP) GetTools(_ context.Context, names []string) ([]Tool, error) {
	out := make([]Tool, 0, len(names))
	for _, n := range names {
		if !m.known[n] {
			return nil, fmt.Errorf("tool not found: %s", n)
		}
		out = append(out, Tool{Name: n})
	}
	return out, nil
}

// A denied tool is not offered to the model, and one the registry does not
// know does not stop the run.
func TestGetAvailableTools_LeavesDeniedToolsOut(t *testing.T) {
	r := &runtime{mcp: &strictMCP{known: map[string]bool{"compose_record_lookup": true, "system_permission_grant": true}}}
	agent := &types.Agent{Access: types.AgentAccess{Tools: []types.AgentAccessTool{
		{Name: "compose_record_lookup", Permission: "always"},
		{Name: "system_permission_grant", Permission: "deny"},
		{Name: "a_tool_since_renamed", Permission: "deny"},
	}}}

	tools, err := r.getAvailableTools(context.Background(), agent)
	require.NoError(t, err)
	require.Len(t, tools, 1)
	require.Equal(t, "compose_record_lookup", tools[0].Name)
}
