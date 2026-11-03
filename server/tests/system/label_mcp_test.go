package system

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/agentic"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/require"
)

// callTool runs one captured tool and returns its text, or the error.
func callTool(ctx context.Context, h server.ToolHandlerFunc, name string, args map[string]any) (string, error) {
	req := mcp.CallToolRequest{}
	req.Params.Name = name
	req.Params.Arguments = args
	res, err := h(ctx, req)
	if err != nil {
		return "", err
	}
	return res.Content[0].(mcp.TextContent).Text, nil
}

func (h helper) labelTools() toolCapture {
	h.noError(store.TruncateLabelDefinitions(context.Background(), service.DefaultStore))
	helpers.AllowMe(h, types.ComponentRbacResource(), "label-definition.create", "label-definitions.search", "labels.search")
	helpers.AllowMe(h, types.LabelDefinitionRbacResource(0), "read", "update", "delete")

	tools := toolCapture{}
	agentic.LabelHandler(tools)
	return tools
}

func TestLabelToolsManageTheCatalogue(t *testing.T) {
	h := newHelper(t)
	tools := h.labelTools()
	ctx := h.secCtx()

	out, err := callTool(ctx, tools["system_label_create"], "system_label_create", map[string]any{
		"name": "High priority", "color": "red", "icon": "pi pi-flag", "description": "Answer first",
	})
	require.NoError(t, err)
	var created struct {
		ID    string `json:"labelDefinitionID"`
		Key   string `json:"key"`
		Scope string `json:"scope"`
	}
	require.NoError(t, json.Unmarshal([]byte(out), &created))
	require.Equal(t, "high-priority", created.Key, "the key is derived from the name")
	require.Equal(t, "global", created.Scope)

	_, err = callTool(ctx, tools["system_label_create"], "system_label_create", map[string]any{"name": "GDPR"})
	require.NoError(t, err)

	out, err = callTool(ctx, tools["system_label_lookup"], "system_label_lookup", map[string]any{"query": "prio"})
	require.NoError(t, err)
	var listed struct {
		Labels []struct {
			Key   string `json:"key"`
			Color string `json:"color"`
		} `json:"labels"`
	}
	require.NoError(t, json.Unmarshal([]byte(out), &listed))
	require.Len(t, listed.Labels, 1, "query narrows by key or name")
	require.Equal(t, "red", listed.Labels[0].Color)

	out, err = callTool(ctx, tools["system_label_update"], "system_label_update", map[string]any{
		"label": "high-priority", "name": "Urgent", "color": "orange",
	})
	require.NoError(t, err)
	require.Contains(t, out, `"name":"Urgent"`)

	out, err = callTool(ctx, tools["system_label_lookup"], "system_label_lookup", map[string]any{"label": created.ID})
	require.NoError(t, err)
	require.Contains(t, out, `"key":"high-priority"`, "the key survives a rename")
	require.Contains(t, out, `"color":"orange"`)
	require.Contains(t, out, `"description":"Answer first"`, "an omitted description is left as it is")
	require.Contains(t, out, `"usage":{}`)

	out, err = callTool(ctx, tools["system_label_delete"], "system_label_delete", map[string]any{"label": "high-priority"})
	require.NoError(t, err)
	require.Contains(t, out, "deleted")

	_, err = callTool(ctx, tools["system_label_lookup"], "system_label_lookup", map[string]any{"label": "high-priority"})
	require.ErrorContains(t, err, "no label with key")
}

// A project's own labels are reached through the project variants, which
// refuse a global label: it is not the project's to change.
func TestProjectLabelToolsStayInsideTheProject(t *testing.T) {
	h := newHelper(t)
	h.labelTools()
	ctx := h.secCtx()

	global, err := service.DefaultLabelDefinition.Create(ctx, &types.LabelDefinition{Name: "GDPR"})
	h.noError(err)

	_, draft := h.repoMakeProjectChain()
	helpers.AllowMe(h, types.ProjectRbacResource(0), "read", "update")

	tools := toolCapture{}
	agentic.ProjectBuildHandler(tools, nil)
	pid := strconv.FormatUint(draft.ID, 10)

	out, err := callTool(ctx, tools["system_project_label_create"], "system_project_label_create", map[string]any{
		"projectID": pid, "name": "Onboarding",
	})
	require.NoError(t, err)
	require.Contains(t, out, `"scope":"project"`)

	out, err = callTool(ctx, tools["system_project_label_lookup"], "system_project_label_lookup", map[string]any{"projectID": pid})
	require.NoError(t, err)
	require.Contains(t, out, `"key":"onboarding"`)
	require.Contains(t, out, `"key":"gdpr"`, "a project sees the global labels too")

	_, err = callTool(ctx, tools["system_project_label_update"], "system_project_label_update", map[string]any{
		"projectID": pid, "label": global.Key, "name": "Renamed",
	})
	require.Error(t, err, "a global label is not the project's")

	_, err = callTool(ctx, tools["system_project_label_update"], "system_project_label_update", map[string]any{
		"projectID": pid, "label": "onboarding", "color": "teal",
	})
	require.NoError(t, err)
}
