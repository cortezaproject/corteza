package policy

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/crusttech/human/server/system/types"
)

func federationAgent(agentAllow, toolAllow []types.AgentAccessAllow) *types.Agent {
	var tools []types.AgentAccessTool
	for _, name := range []string{
		"system_federation_exposed_module_create",
		"system_federation_module_mapping_create",
		"system_federation_node_create",
		"system_federation_exposed_module_lookup",
	} {
		tools = append(tools, types.AgentAccessTool{Name: name, Allow: toolAllow})
	}
	return &types.Agent{Access: types.AgentAccess{Allow: agentAllow, Tools: tools}}
}

// The federation tools that name a local module are narrowed by it; the rest
// reach nodes a namespace scope cannot describe and are refused to a scoped
// agent, whether the scope is the agent's or the grant's.
func TestFederationToolsUnderNamespaceScope(t *testing.T) {
	ctx := context.Background()
	scope := []types.AgentAccessAllow{{NamespaceID: 100}}
	in := MapValues{"namespaceID": "100", "moduleID": "7", "nodeID": "1"}
	out := MapValues{"namespaceID": "200", "moduleID": "99", "nodeID": "1"}

	for name, agent := range map[string]*types.Agent{
		"agent scope": federationAgent(scope, nil),
		"grant scope": federationAgent(nil, scope),
	} {
		for _, tool := range []string{"system_federation_exposed_module_create", "system_federation_module_mapping_create"} {
			assert.True(t, Evaluate(ctx, agent, tool, in, nil).Allowed, "%s: %s inside the scope", name, tool)
			assert.False(t, Evaluate(ctx, agent, tool, out, nil).Allowed, "%s: %s outside the scope", name, tool)
		}
		for _, tool := range []string{"system_federation_node_create", "system_federation_exposed_module_lookup"} {
			assert.False(t, Evaluate(ctx, agent, tool, in, nil).Allowed, "%s: %s", name, tool)
		}
	}

	unscoped := federationAgent(nil, nil)
	for _, tool := range []string{"system_federation_exposed_module_create", "system_federation_node_create", "system_federation_exposed_module_lookup"} {
		assert.True(t, Evaluate(ctx, unscoped, tool, out, nil).Allowed, "an unscoped agent keeps %s", tool)
	}

	assert.True(t, IsClassified("system_federation_node_pair"))
	assert.False(t, IsScopeExempt("system_federation_node_pair"))
}
