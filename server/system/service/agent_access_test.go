package service

import (
	"context"
	"testing"

	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/require"
)

// fakeRegistry stands in for the MCP registry with a fixed set of tool names.
type fakeRegistry struct{ names []string }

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

func agentWithTools(names ...string) *sysTypes.Agent {
	tools := make([]sysTypes.AgentAccessTool, 0, len(names))
	for _, n := range names {
		tools = append(tools, sysTypes.AgentAccessTool{Name: n})
	}
	return &sysTypes.Agent{Access: sysTypes.AgentAccess{Tools: tools}}
}

var registered = []string{
	"compose_record_lookup", "compose_record_create", "compose_record_update",
	"compose_module_lookup", "compose_namespace_lookup", "compose_chart_lookup",
	"system_user_lookup",
}

// TL;DR: a tool name the registry does not know is refused where it is written.
// Example: an agent granted "compose_record_lookkup" stored happily and then
// failed to run at all — the runtime resolves the whole allow-list at once, so
// one typo costs every tool, and the typo's description still told the model
// the capability was there.
func TestValidateAgentTools_UnknownName(t *testing.T) {
	reg := fakeRegistry{names: registered}

	t.Run("accepts registered names", func(t *testing.T) {
		require.NoError(t, ValidateAgentTools(reg, agentWithTools("compose_record_lookup", "system_user_lookup")))
	})

	t.Run("refuses a typo and suggests the real name", func(t *testing.T) {
		err := ValidateAgentTools(reg, agentWithTools("compose_record_lookkup"))
		require.Error(t, err)
		require.Contains(t, err.Error(), "compose_record_lookkup")
		require.Contains(t, err.Error(), `"compose_record_lookup"`)
	})

	t.Run("refuses a name with no near match", func(t *testing.T) {
		err := ValidateAgentTools(reg, agentWithTools("utterly_made_up_tool"))
		require.Error(t, err)
		require.Contains(t, err.Error(), "utterly_made_up_tool")
		require.NotContains(t, err.Error(), "Did you mean")
	})

	t.Run("names the offending entry", func(t *testing.T) {
		err := ValidateAgentTools(reg, agentWithTools("compose_record_lookup", "nope_not_here"))
		require.Error(t, err)
		require.Contains(t, err.Error(), "access.tools[1]")
	})

	t.Run("refuses an empty name", func(t *testing.T) {
		err := ValidateAgentTools(reg, agentWithTools(""))
		require.Error(t, err)
		require.Contains(t, err.Error(), "name")
	})

	t.Run("an agent granting nothing is not an error", func(t *testing.T) {
		require.NoError(t, ValidateAgentTools(reg, &sysTypes.Agent{}))
	})

	// The registrar every other agentic handler is built with only registers.
	// Validation has to stand down rather than refuse everything.
	t.Run("a registrar that cannot be asked skips the check", func(t *testing.T) {
		require.NoError(t, ValidateAgentTools(registrarOnly{}, agentWithTools("anything_at_all")))
	})
}

type registrarOnly struct{}

// TL;DR: the suggestion is the name the author was reaching for.
func TestNearestToolNames(t *testing.T) {
	tools := make([]mcp.Tool, 0, len(registered))
	for _, n := range registered {
		tools = append(tools, mcp.Tool{Name: n})
	}

	cases := map[string]string{
		"compose_record_lookkup": "compose_record_lookup",
		"compose_record_lookup ": "compose_record_lookup",
		"COMPOSE_RECORD_LOOKUP":  "compose_record_lookup",
		"compose_module_lookups": "compose_module_lookup",
		"system_user_lookop":     "system_user_lookup",
	}
	for in, want := range cases {
		t.Run(in, func(t *testing.T) {
			got := NearestToolNames(in, tools)
			require.NotEmpty(t, got)
			require.Equal(t, want, got[0])
		})
	}

	t.Run("nothing close returns nothing", func(t *testing.T) {
		require.Empty(t, NearestToolNames("zzzzzzzzzzzzzzzz", tools))
	})

	t.Run("at most three", func(t *testing.T) {
		require.LessOrEqual(t, len(NearestToolNames("compose_record_looku", tools)), 3)
	})
}

// TL;DR: a "taq_<id>" / "workflow_<id>" entry without a valid ID, or with a
// group, is refused, and the existence check stands down when the automation
// services are not wired up.
// Example: unit tests and any embedding that boots without the automation
// package must not have every agent refused out from under them; the live
// existence check is covered against a running server.
func TestValidateAgentAutomations(t *testing.T) {
	ctx := context.Background()
	with := func(tools ...sysTypes.AgentAccessTool) *sysTypes.Agent {
		return &sysTypes.Agent{Access: sysTypes.AgentAccess{Tools: tools}}
	}

	t.Run("a TAQ name needs a numeric id", func(t *testing.T) {
		err := ValidateAgentAutomations(ctx, with(sysTypes.AgentAccessTool{Name: "compose_record_lookup"}, sysTypes.AgentAccessTool{Name: "taq_abc"}))
		require.ErrorIs(t, err, ErrAgentAccessMintedName)
		require.ErrorContains(t, err, "access.tools[1]")
		require.ErrorContains(t, err, `"taq_abc" names no TAQ ID`)
	})

	t.Run("a workflow name needs an id", func(t *testing.T) {
		err := ValidateAgentAutomations(ctx, with(sysTypes.AgentAccessTool{Name: "workflow_"}))
		require.ErrorIs(t, err, ErrAgentAccessMintedName)
		require.ErrorContains(t, err, "access.tools[0]")
		require.ErrorContains(t, err, "names no workflow ID")
	})

	t.Run("a TAQ name takes no group", func(t *testing.T) {
		err := ValidateAgentAutomations(ctx, with(sysTypes.AgentAccessTool{Name: "taq_1", Group: "usage"}))
		require.ErrorIs(t, err, ErrAgentAccessMintedName)
		require.ErrorContains(t, err, `takes no "group" or "maxRisk"`)

		err = ValidateAgentAutomations(ctx, with(sysTypes.AgentAccessTool{Name: "workflow_1", MaxRisk: "write"}))
		require.ErrorIs(t, err, ErrAgentAccessMintedName)
	})

	t.Run("granting no automations is not an error", func(t *testing.T) {
		require.NoError(t, ValidateAgentAutomations(ctx, &sysTypes.Agent{}))
	})

	// DefaultNgAutomation / DefaultWorkflow are nil here; a populated entry has
	// to pass rather than panic.
	t.Run("unwired services skip the existence check", func(t *testing.T) {
		require.NoError(t, ValidateAgentAutomations(ctx, with(
			sysTypes.AgentAccessTool{Name: "taq_123"},
			sysTypes.AgentAccessTool{Name: "workflow_456"},
		)))
	})
}

// A TAQ or workflow name is not the registry's, so the tool check passes it
// on to ValidateAgentAutomations; an unknown non-minted name is still refused.
func TestValidateAgentTools_MintedNames(t *testing.T) {
	reg := fakeRegistry{names: []string{"compose_record_lookup"}}
	a := &sysTypes.Agent{Access: sysTypes.AgentAccess{Tools: []sysTypes.AgentAccessTool{
		{Name: "taq_123"}, {Name: "workflow_456"}, {Name: "compose_record_lookup"},
	}}}
	require.NoError(t, ValidateAgentTools(reg, a))

	a.Access.Tools = append(a.Access.Tools, sysTypes.AgentAccessTool{Name: "taq_abc"})
	require.ErrorContains(t, ValidateAgentAccess(context.Background(), reg, a), `"taq_abc" names no TAQ ID`)

	a.Access.Tools = []sysTypes.AgentAccessTool{{Name: "made_up_tool"}}
	require.ErrorContains(t, ValidateAgentTools(reg, a), `no tool named "made_up_tool"`)
}

// groupRegistry is fakeRegistry that can also expand groups.
type groupRegistry struct {
	fakeRegistry
	sets map[string][]string
}

func (g groupRegistry) ToolNamesIn(group, maxRisk string) []string {
	return g.sets[group+"/"+maxRisk]
}

// TL;DR: a grant may name a group instead of a tool, and a group that stands
// for nothing is refused.
// Example: granting read access meant naming five tools and repeating the scope
// on each. A group grant says it once — but one that expands to nothing reads
// as a grant and behaves as none, which is the hardest kind to spot.
func TestValidateAgentTools_GroupGrants(t *testing.T) {
	reg := groupRegistry{
		fakeRegistry: fakeRegistry{names: registered},
		sets: map[string][]string{
			"usage/read":  {"compose_record_lookup"},
			"usage/write": {"compose_record_lookup", "compose_record_create"},
		},
	}

	grant := func(g, risk, name string) *sysTypes.Agent {
		return &sysTypes.Agent{Access: sysTypes.AgentAccess{
			Tools: []sysTypes.AgentAccessTool{{Group: g, MaxRisk: risk, Name: name}},
		}}
	}

	t.Run("a real group is accepted", func(t *testing.T) {
		require.NoError(t, ValidateAgentTools(reg, grant("usage", "read", "")))
		require.NoError(t, ValidateAgentTools(reg, grant("usage", "write", "")))
	})

	t.Run("an unstated risk is allowed and means read", func(t *testing.T) {
		require.NoError(t, ValidateAgentTools(reg, grant("usage", "", "")))
	})

	t.Run("an unknown group is refused", func(t *testing.T) {
		err := ValidateAgentTools(reg, grant("everything", "read", ""))
		require.ErrorContains(t, err, "everything")
		require.ErrorContains(t, err, "configuring")
	})

	t.Run("an unknown risk is refused", func(t *testing.T) {
		require.ErrorContains(t, ValidateAgentTools(reg, grant("usage", "total", "")), "maxRisk")
	})

	t.Run("a group covering nothing is refused", func(t *testing.T) {
		err := ValidateAgentTools(reg, grant("configuring", "read", ""))
		require.ErrorContains(t, err, "grants nothing")
	})

	t.Run("naming both a tool and a group is refused", func(t *testing.T) {
		err := ValidateAgentTools(reg, grant("usage", "read", "compose_record_lookup"))
		require.ErrorContains(t, err, "not both")
	})

	// The development group is the developer MCP's surface, not something to
	// hand an agent.
	t.Run("the development group is not grantable", func(t *testing.T) {
		require.ErrorContains(t, ValidateAgentTools(reg, grant("development", "read", "")), "development")
	})
}
