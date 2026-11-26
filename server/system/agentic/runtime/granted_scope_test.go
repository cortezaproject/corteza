package runtime

import (
	"context"
	"fmt"
	"testing"

	herrors "github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// scopeResolver knows namespace 7 ("library"); 8 is deleted, 9 unreadable.
type scopeResolver struct{}

func (scopeResolver) Resolve(_ context.Context, ns, _ string) (uint64, uint64, error) {
	if ns == "library" {
		return 7, 0, nil
	}
	return 0, 0, toolkit.NotFoundf("namespace %q not found. These exist: library, payroll, secret_hr", ns)
}

func (scopeResolver) LookupNamespace(_ context.Context, id uint64) (NsHandle, error) {
	switch id {
	case 7:
		return NsHandle{ID: 7, Handle: "library"}, nil
	case 8:
		return NsHandle{}, herrors.NotFound("namespace does not exist")
	}
	return NsHandle{}, herrors.Unauthorized("not allowed to read this namespace")
}

func (scopeResolver) LookupModule(context.Context, uint64, uint64) (ModHandle, error) {
	return ModHandle{}, fmt.Errorf("no modules")
}

func grantedTo(nsIDs ...uint64) *types.Agent {
	a := activeAgent()
	var allow []types.AgentAccessAllow
	for _, id := range nsIDs {
		allow = append(allow, types.AgentAccessAllow{NamespaceID: id})
	}
	a.Access.Tools = []types.AgentAccessTool{{Name: "compose_module_lookup", Allow: allow}}
	return a
}

// A granted namespace that is gone or unreadable is named as such, never
// dropped from the list in silence.
func TestBuildComposeContext_NamesUnreachableNamespaces(t *testing.T) {
	got := buildComposeContext(testCtx(), grantedTo(7, 8), scopeResolver{})
	assert.Contains(t, got, `namespace handle="library" id="7"`)
	assert.Contains(t, got, `namespace id="8" no longer exists`)
	assert.NotContains(t, got, goneScopeNote, "one namespace is still reachable")

	got = buildComposeContext(testCtx(), grantedTo(9), scopeResolver{})
	assert.Contains(t, got, `namespace id="9" cannot be read by the person using this agent`)
}

// With nothing left to reach, the prompt says so once, and what to do.
func TestBuildComposeContext_SaysWhenNothingIsReachable(t *testing.T) {
	got := buildComposeContext(testCtx(), grantedTo(8), scopeResolver{})
	assert.Contains(t, got, goneScopeNote)
}

// A namespace the model guessed is answered with the namespaces the grant
// reaches, not with every one the person can read.
func TestRun_ScopedNotFoundNamesOnlyTheGrant(t *testing.T) {
	call := func(agent *types.Agent) string {
		llm := &mockLLM{responses: []LLMResponse{
			{ToolCalls: []ToolCall{{ID: "1", Name: "compose_module_lookup", Args: map[string]any{"namespace": "catalogue"}}}},
			{Text: "done"},
		}}
		mcp := &mockMCP{tools: []Tool{{Name: "compose_module_lookup"}}, result: "ok"}
		rt := newRuntime(&mockRegistry{agent: agent}, llm, mcp)
		rt.nsModResolver = scopeResolver{}
		resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "what is in the catalogue?"})
		require.NoError(t, err)
		require.NotEmpty(t, resp.ToolCalls)
		return resp.ToolCalls[0].Error
	}

	got := call(grantedTo(7, 8))
	assert.Equal(t, `namespace "catalogue" not found. This agent may use only: library (id 7)`, got)

	got = call(grantedTo(8))
	assert.Contains(t, got, "none of the namespaces this agent was granted exist")
	assert.NotContains(t, got, "payroll")

	unscoped := activeAgent()
	unscoped.Access.Tools = []types.AgentAccessTool{{Name: "compose_module_lookup"}}
	assert.Contains(t, call(unscoped), "These exist: library, payroll, secret_hr", "an unscoped agent may use any of them")
}

func TestGrantedNamespaces(t *testing.T) {
	a := grantedTo(7, 8)
	assert.Equal(t, []uint64{7, 8}, grantedNamespaces(a, "compose_module_lookup"))
	assert.Nil(t, grantedNamespaces(a, "compose_record_lookup"), "a tool the grant does not name is not narrowed by it")

	a.Access.Allow = []types.AgentAccessAllow{{NamespaceID: 8}, {NamespaceID: 9}}
	assert.Equal(t, []uint64{8}, grantedNamespaces(a, "compose_module_lookup"), "both narrowings apply")
	assert.Equal(t, []uint64{8, 9}, grantedNamespaces(a, "compose_record_lookup"), "the agent's scope alone")

	a.Access.Allow = []types.AgentAccessAllow{{NamespaceID: 9}}
	assert.Equal(t, []uint64{}, grantedNamespaces(a, "compose_module_lookup"), "no namespace in both")
}
