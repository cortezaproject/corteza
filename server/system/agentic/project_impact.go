package agentic

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
)

// impactReviewNote is what a project write that may change what the project's
// Policies and Risk must cover adds to its result, under impactReview.
const impactReviewNote = "This changes what the project's Policies and Risk may need to cover. Before you tell the " +
	"person it is done, review its impact — the project_setup skill, Changing a project: re-read the policies, the " +
	"sensitive data register, the risk scenarios and frameworks, roles and permissions and the privacy notice, ask " +
	"whether a custom framework now fits, and propose the changes for their approval before writing any."

// impactKinds are the build resources a change to which can call for new or
// changed policies, register entries, scenarios, permissions or notice text.
// A connection sends data to a third party. Pages, layouts, charts and records
// only present what these hold.
var impactKinds = []string{
	"_module_", "_knowledge_base_", "_agent_", "_chatbot_", "_taq_", "_workflow_", "_trigger_",
	"_application_", "_role_", "_permission_", "_configured_connection_",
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

// policiesAndRiskWritten reports whether the project has a policy, a sensitive
// data entry or a risk scenario: something a change could put out of date. A
// variable so the note can be tested without a store.
var policiesAndRiskWritten = func(ctx context.Context, projectID uint64) bool {
	s := sysService.DefaultStore
	if s == nil {
		return true
	}
	one, _ := filter.NewPaging(1, "")

	if set, _, err := store.SearchProjectPolicys(ctx, s, sysTypes.ProjectPolicyFilter{ProjectID: projectID, Paging: one}); err != nil || len(set) > 0 {
		return true
	}
	if set, _, err := store.SearchProjectSensitiveDatas(ctx, s, sysTypes.ProjectSensitiveDataFilter{ProjectID: projectID, Paging: one}); err != nil || len(set) > 0 {
		return true
	}
	set, _, err := store.SearchProjectFriaScenarios(ctx, s, sysTypes.ProjectFriaScenarioFilter{ProjectID: projectID, Paging: one})
	return err != nil || len(set) > 0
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
