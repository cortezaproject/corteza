package agentic

import (
	"context"
	"testing"

	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/require"
)

// fakeRegistry stands in for the MCP registry with a fixed set of tool names.
type fakeRegistry struct{ names []string }

func (f fakeRegistry) RegisterTool(mcp.Tool, string, server.ToolHandlerFunc, ...hmcp.RegisterOption) {
}

func (f fakeRegistry) HasTool(name string) bool {
	for _, n := range f.names {
		if n == name {
			return true
		}
	}
	return false
}

func (f fakeRegistry) Tools() []mcp.Tool {
	out := make([]mcp.Tool, 0, len(f.names))
	for _, n := range f.names {
		out = append(out, mcp.Tool{Name: n})
	}
	return out
}

type registrarOnly struct{}

func (registrarOnly) RegisterTool(mcp.Tool, string, server.ToolHandlerFunc, ...hmcp.RegisterOption) {
}

func agentWithTools(names ...string) *sysTypes.Agent {
	tools := make([]sysTypes.AgentAccessTool, 0, len(names))
	for _, n := range names {
		tools = append(tools, sysTypes.AgentAccessTool{Name: n})
	}
	return &sysTypes.Agent{Access: sysTypes.AgentAccess{Tools: tools}}
}

// TL;DR: the MCP handler checks an agent's access against its own registrar;
// the rules themselves are tested in system/service (agent_access_test.go).
func TestAgentHandler_ValidateAgentAccess(t *testing.T) {
	ctx := context.Background()

	t.Run("refuses a typo and suggests the real name", func(t *testing.T) {
		h := &agentHandler{reg: fakeRegistry{names: []string{"compose_record_lookup"}}}
		err := h.validateAgentAccess(ctx, agentWithTools("compose_record_lookkup"))
		require.ErrorContains(t, err, "access.tools[0]")
		require.ErrorContains(t, err, `"compose_record_lookup"`)
	})

	t.Run("a registrar that cannot be asked skips the tool check", func(t *testing.T) {
		h := &agentHandler{reg: registrarOnly{}}
		require.NoError(t, h.validateAgentAccess(ctx, agentWithTools("anything_at_all")))
	})

	t.Run("a TAQ entry needs an id", func(t *testing.T) {
		h := &agentHandler{reg: registrarOnly{}}
		err := h.validateAgentAccess(ctx, agentWithTools("taq_abc"))
		require.ErrorContains(t, err, "access.tools[0]")
		require.ErrorIs(t, err, sysService.ErrAgentAccessMintedName)
	})
}
