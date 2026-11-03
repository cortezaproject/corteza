package automation

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/crusttech/human/server/automation/agentic"
	"github.com/crusttech/human/server/automation/types"
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/store"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/require"
)

type taqToolCapture map[string]server.ToolHandlerFunc

func (c taqToolCapture) RegisterTool(tool mcp.Tool, _ string, handler server.ToolHandlerFunc, _ ...hmcp.RegisterOption) {
	c[tool.Name] = handler
}

func (c taqToolCapture) RegisterUIResource(hmcp.UIResource) {}

// A TAQ takes catalogue labels through its create and update tools, keeps them
// through an update that names none, and a lookup narrows by them.
func TestTAQToolsSetKeepAndFilterLabels(t *testing.T) {
	h := newHelper(t)
	h.noError(store.TruncateLabelDefinitions(context.Background(), sysService.DefaultStore))
	helpers.AllowMe(h, sysTypes.ComponentRbacResource(), "label-definition.create", "label-definitions.search")
	helpers.AllowMe(h, sysTypes.LabelDefinitionRbacResource(0), "read")
	helpers.AllowMe(h, types.ComponentRbacResource(), "ng-automation.create", "ng-automations.search")
	helpers.AllowMe(h, types.NgAutomationRbacResource(0), "read", "update")
	ctx := h.secCtx()

	for _, n := range []string{"GDPR", "VIP"} {
		_, err := sysService.DefaultLabelDefinition.Create(ctx, &sysTypes.LabelDefinition{Name: n})
		h.noError(err)
	}

	tools := taqToolCapture{}
	agentic.TAQHandler(tools)
	call := func(name string, args map[string]any) string {
		req := mcp.CallToolRequest{}
		req.Params.Name = name
		req.Params.Arguments = args
		res, err := tools[name](ctx, req)
		require.NoError(t, err)
		return res.Content[0].(mcp.TextContent).Text
	}

	var taq struct {
		ID     string   `json:"automationID"`
		Labels []string `json:"labels"`
	}
	require.NoError(t, json.Unmarshal([]byte(call("automation_taq_create", map[string]any{
		"handle": "lbl_" + rs(), "name": "Labelled", "enabled": false, "labels": `["gdpr"]`,
	})), &taq))
	require.Equal(t, []string{"gdpr"}, taq.Labels)

	require.Contains(t, call("automation_taq_update", map[string]any{"taq": taq.ID, "labels": `["vip"]`}), `"labels":["vip"]`)
	require.Contains(t, call("automation_taq_update", map[string]any{"taq": taq.ID, "description": "kept"}), `"labels":["vip"]`,
		"an update naming no labels leaves them")

	require.Contains(t, call("automation_taq_lookup", map[string]any{"includeDisabled": true, "labels": `["vip"]`}), taq.ID)
	require.NotContains(t, call("automation_taq_lookup", map[string]any{"includeDisabled": true, "labels": `["gdpr"]`}), taq.ID)
}
