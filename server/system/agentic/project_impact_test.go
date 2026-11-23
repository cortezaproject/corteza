package agentic

import (
	"context"
	"encoding/json"
	"testing"

	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TL;DR: a project write that can change what Policies and Risk must cover
// tells the caller to review the impact; one that cannot, does not.
// Example: asked to add to a project, Claude added scenarios under the
// fundamental-rights framework and stopped — nothing it was told after the
// write asked it to look at the register, the policies or whether another
// framework now applied.
func TestProjectWriteAsksForAnImpactReview(t *testing.T) {
	withProjects(t, draftProject)
	orig := policiesAndRiskWritten
	t.Cleanup(func() { policiesAndRiskWritten = orig })
	policiesAndRiskWritten = func(context.Context, uint64) bool { return true }

	result := func(source string, risk hmcp.Risk) map[string]any {
		tool := mcp.NewTool(source, mcp.WithDescription("Stub a thing for the test. More words follow here."), hmcp.WithRisk(risk))
		tool.InputSchema.Properties = nsProps()
		c := capturedTool{tool: tool, handler: func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return mcp.NewToolResultText(`{"id":"1"}`), nil
		}}
		h := projectBuildHandler(projectBuildTool(tool, false), c, src(source), buildKind{})
		res, err := callVariant(h, map[string]any{"projectID": "11"})
		require.NoError(t, err)
		var out map[string]any
		require.NoError(t, json.Unmarshal([]byte(res.Content[0].(mcp.TextContent).Text), &out))
		return out
	}

	for _, source := range []string{"compose_module_create", "compose_module_update", "system_agent_update", "system_chatbot_create", "automation_taq_create", "system_permission_grant"} {
		assert.Equal(t, impactReviewNote, result(source, hmcp.RiskWrite)["impactReview"], source)
	}
	policiesAndRiskWritten = func(context.Context, uint64) bool { return false }
	assert.NotContains(t, result("compose_module_create", hmcp.RiskWrite), "impactReview", "nothing is written yet to review")
	policiesAndRiskWritten = func(context.Context, uint64) bool { return true }

	for _, source := range []string{"compose_page_create", "compose_chart_update", "system_role_member_add"} {
		assert.NotContains(t, result(source, hmcp.RiskWrite), "impactReview", source)
	}
	assert.NotContains(t, result("compose_module_lookup", hmcp.RiskRead), "impactReview", "a read changes nothing")
}
