package system

import (
	"context"
	"encoding/json"
	"sort"
	"strconv"
	"testing"

	labelTypes "github.com/crusttech/human/server/pkg/label/types"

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

// An agent takes labels on create, has them replaced on update, keeps them
// when an update names none and has them cleared by []; the bookkeeping key
// the platform keeps on it survives every one of those.
func TestAgentToolsSetLabelsAndKeepBookkeeping(t *testing.T) {
	h := newHelper(t)
	h.labelTools()
	helpers.AllowMe(h, types.ComponentRbacResource(), "agent.create", "agents.search")
	helpers.AllowMe(h, types.AgentRbacResource(0), "read", "update", "delete")
	ctx := h.secCtx()

	for _, n := range []string{"GDPR", "VIP"} {
		_, err := service.DefaultLabelDefinition.Create(ctx, &types.LabelDefinition{Name: n})
		h.noError(err)
	}

	tools := toolCapture{}
	agentic.AgentHandler(tools)
	call := func(name string, args map[string]any) string {
		out, err := callTool(ctx, tools[name], name, args)
		require.NoError(t, err)
		return out
	}

	var created struct {
		ID string `json:"agentID"`
	}
	require.NoError(t, json.Unmarshal([]byte(call("system_agent_create", map[string]any{
		"handle": "lbl_" + rs(), "meta": `{"short":"Labelled"}`, "labels": `["gdpr"]`,
	})), &created))
	agentID, err := strconv.ParseUint(created.ID, 10, 64)
	h.noError(err)

	agent := &types.Agent{ID: agentID}
	h.noError(store.UpsertLabel(context.Background(), service.DefaultStore, &labelTypes.Label{
		Kind: agent.LabelResourceKind(), ResourceID: agentID, Name: "human/connection-id", Value: labelTypes.LabelValue{Val: "42"},
	}))
	keys := func() []string {
		var out []string
		for k := range storedLabels(t, agent) {
			out = append(out, k)
		}
		sort.Strings(out)
		return out
	}
	require.Equal(t, []string{"gdpr", "human/connection-id"}, keys())

	call("system_agent_update", map[string]any{"agent": created.ID, "labels": `["vip"]`})
	require.Equal(t, []string{"human/connection-id", "vip"}, keys(), "replaced, bookkeeping kept")

	call("system_agent_update", map[string]any{"agent": created.ID, "status": "active"})
	require.Equal(t, []string{"human/connection-id", "vip"}, keys(), "an update naming no labels leaves them")

	listed := call("system_agent_lookup", map[string]any{"labels": `["vip"]`})
	require.Contains(t, listed, created.ID)
	require.Contains(t, listed, `"labels":["vip"]`, "a row shows catalogue keys only")
	require.NotContains(t, call("system_agent_lookup", map[string]any{"labels": `["gdpr"]`}), created.ID)

	call("system_agent_update", map[string]any{"agent": created.ID, "labels": `[]`})
	require.Equal(t, []string{"human/connection-id"}, keys(), "[] clears the catalogue keys only")

	_, err = callTool(ctx, tools["system_agent_update"], "system_agent_update", map[string]any{"agent": created.ID, "labels": `["nope"]`})
	require.ErrorContains(t, err, "not in the label catalogue")
}

// A project's auth client takes the labels of the version named and the
// global ones, refuses another project's, and has them replaced, kept and
// cleared like any other labelled kind.
func TestProjectAuthClientToolsSetLabels(t *testing.T) {
	h := newHelper(t)
	h.labelTools()
	h.clearAuthClients()
	helpers.AllowMe(h, types.ComponentRbacResource(), "auth-client.create", "auth-clients.search")
	helpers.AllowMe(h, types.AuthClientRbacResource(0), "read", "update")
	helpers.AllowMe(h, types.ProjectRbacResource(0), "read", "update")
	ctx := h.secCtx()

	_, draft := h.repoMakeProjectChain()
	_, other := h.repoMakeProjectChain()
	for _, d := range []*types.LabelDefinition{
		{Name: "GDPR"},
		{Name: "Onboarding", ProjectID: draft.ID},
		{Name: "Elsewhere", ProjectID: other.ID},
	} {
		_, err := service.DefaultLabelDefinition.Create(ctx, d)
		h.noError(err)
	}

	tools := toolCapture{}
	agentic.ProjectHandler(tools)
	pid := strconv.FormatUint(draft.ID, 10)
	call := func(name string, args map[string]any) string {
		out, err := callTool(ctx, tools[name], name, args)
		require.NoError(t, err)
		return out
	}

	var created struct {
		ID string `json:"authClientID"`
	}
	require.NoError(t, json.Unmarshal([]byte(call("system_project_auth_client_create", map[string]any{
		"projectID": pid, "name": "Portal", "labels": `["onboarding","gdpr"]`,
	})), &created))
	clientID, err := strconv.ParseUint(created.ID, 10, 64)
	h.noError(err)

	client := &types.AuthClient{ID: clientID}
	keys := func() []string {
		var out []string
		for k := range storedLabels(t, client) {
			out = append(out, k)
		}
		sort.Strings(out)
		return out
	}
	require.Equal(t, []string{"gdpr", "onboarding"}, keys())

	listed := call("system_project_auth_client_lookup", map[string]any{"projectID": pid, "labels": `["onboarding"]`})
	require.Contains(t, listed, created.ID)
	require.Contains(t, listed, `"labels":["gdpr","onboarding"]`)
	require.NotContains(t, call("system_project_auth_client_lookup", map[string]any{"projectID": pid, "labels": `["elsewhere"]`}), created.ID)

	_, err = callTool(ctx, tools["system_project_auth_client_update"], "system_project_auth_client_update", map[string]any{
		"projectID": pid, "authClient": created.ID, "labels": `["elsewhere"]`,
	})
	require.ErrorContains(t, err, "not in the label catalogue", "another project's label is refused")

	call("system_project_auth_client_update", map[string]any{"projectID": pid, "authClient": created.ID, "labels": `["gdpr"]`})
	require.Equal(t, []string{"gdpr"}, keys(), "replaced")

	call("system_project_auth_client_update", map[string]any{"projectID": pid, "authClient": created.ID, "description": "kept"})
	require.Equal(t, []string{"gdpr"}, keys(), "an update naming no labels leaves them")

	call("system_project_auth_client_update", map[string]any{"projectID": pid, "authClient": created.ID, "labels": `[]`})
	require.Empty(t, keys(), "[] clears them")
}
