package agentic

import (
	"encoding/json"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

// impactReviewNote is what a project write that may change what the project's
// Policies and Risk must cover adds to its result, under impactReview.
const impactReviewNote = "This changes what the project's Policies and Risk may need to cover. Before you tell the " +
	"person it is done, review its impact — the project_setup skill, Changing a project: re-read the policies, the " +
	"sensitive data register, the risk scenarios and frameworks, roles and permissions and the privacy notice, ask " +
	"whether a custom framework now fits, and propose the changes for their approval before writing any."

// impactKinds are the build resources a change to which can call for new or
// changed policies, register entries, scenarios, permissions or notice text.
// Pages, layouts, charts and records only present what these hold.
var impactKinds = []string{
	"_module_", "_knowledge_base_", "_agent_", "_chatbot_", "_taq_", "_workflow_", "_trigger_",
	"_application_", "_role_", "_permission_",
}

// reviewsImpact reports whether a write through source may change what a
// project's Policies and Risk must cover. Who holds a role is people, not
// build, and is left out.
func reviewsImpact(source string) bool {
	if strings.Contains(source, "_member_") {
		return false
	}
	for _, k := range impactKinds {
		if strings.Contains(source, k) {
			return true
		}
	}
	return false
}

// withImpactReview adds impactReviewNote to a JSON object result.
func withImpactReview(res *mcp.CallToolResult) *mcp.CallToolResult {
	if res == nil || res.IsError {
		return res
	}
	for i, c := range res.Content {
		tc, ok := c.(mcp.TextContent)
		if !ok {
			continue
		}
		var obj map[string]json.RawMessage
		if json.Unmarshal([]byte(tc.Text), &obj) != nil {
			continue
		}
		obj["impactReview"], _ = json.Marshal(impactReviewNote)
		if out, err := json.Marshal(obj); err == nil {
			tc.Text = string(out)
			res.Content[i] = tc
		}
		return res
	}
	return res
}
