package mcpkit

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func uiTestServer(t *testing.T) *MCPServer {
	t.Helper()

	reg := NewRegistry()
	result := func(text string) func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return mcp.NewToolResultText(text), nil
		}
	}

	reg.RegisterTool(mcp.NewTool("ui_tool", InGroup(GroupUsage), WithRisk(RiskRead), WithUI("ui://test/view")),
		"UI tool", result(`{"records":[1,2]}`))
	reg.RegisterTool(mcp.NewTool("ui_array", InGroup(GroupUsage), WithRisk(RiskRead), WithUI("ui://test/view")),
		"UI array", result(`[1,2]`))
	reg.RegisterTool(mcp.NewTool("plain_tool", InGroup(GroupUsage), WithRisk(RiskRead)),
		"Plain tool", result(`{"records":[1,2]}`))
	reg.RegisterTool(mcp.NewTool("ui_view", InGroup(GroupUsage), WithRisk(RiskRead), WithUI("ui://test/view")),
		"UI view data", func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return WithViewShown(WithViewData(mcp.NewToolResultText(`{"records":[]}`), map[string]any{"fields": []string{"title"}}), "a table"), nil
		})

	reg.RegisterTool(mcp.NewTool("private_view", InGroup(GroupUsage), WithRisk(RiskRead), WithUI("ui://test/private")),
		"Private view", func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return WithViewOnly(WithViewShown(WithViewData(mcp.NewToolResultText(`{"rows":[],"links":{"1":"https://x.tld/1"}}`), map[string]any{"title": "T"}), "a card"), "links"), nil
		})

	reg.RegisterUIResource(UIResource{
		URI:    "ui://test/view",
		Name:   "View",
		HTML:   []byte("<p>hi</p>"),
		CSP:    UICSP{ConnectDomains: []string{"https://api.example.tld"}},
		Public: true,
	})
	reg.RegisterTool(mcp.NewTool("private_bare", InGroup(GroupUsage), WithRisk(RiskRead), WithUI("ui://test/private")),
		"Private bare", func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return mcp.NewToolResultText(`{"rows":[]}`), nil
		})
	reg.RegisterUIResource(UIResource{
		URI:  "ui://test/private",
		Name: "Private view",
		HTML: []byte("<p>not yet</p>"),
		Chat: true,
	})

	return NewMCPServer(reg, "test", "0")
}

// rpc sends one JSON-RPC request through the server and returns its result
// decoded as generic JSON, the way a host reads it.
func rpc(t *testing.T, m *MCPServer, method string, params any) map[string]any {
	t.Helper()

	req, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	require.NoError(t, err)

	out, err := json.Marshal(m.server.HandleMessage(context.Background(), req))
	require.NoError(t, err)

	var resp struct {
		Result map[string]any `json:"result"`
		Error  any            `json:"error"`
	}
	require.NoError(t, json.Unmarshal(out, &resp))
	require.Nilf(t, resp.Error, "%s failed: %s", method, out)
	return resp.Result
}

func TestUIToolListingCarriesResourceURI(t *testing.T) {
	m := uiTestServer(t)

	meta := map[string]any{}
	for _, raw := range rpc(t, m, "tools/list", map[string]any{})["tools"].([]any) {
		tool := raw.(map[string]any)
		tm, _ := tool["_meta"].(map[string]any)
		meta[tool["name"].(string)] = tm["ui"]
	}

	assert.Equal(t, map[string]any{"resourceUri": "ui://test/view"}, meta["ui_tool"])
	assert.Nil(t, meta["plain_tool"])
}

func TestUIResourceReadCarriesMimeAndCSP(t *testing.T) {
	m := uiTestServer(t)

	contents := rpc(t, m, "resources/read", map[string]any{"uri": "ui://test/view"})["contents"].([]any)
	require.Len(t, contents, 1)

	c := contents[0].(map[string]any)
	assert.Equal(t, UIMimeType, c["mimeType"])
	assert.Equal(t, "<p>hi</p>", c["text"])
	assert.Equal(t,
		map[string]any{"csp": map[string]any{"connectDomains": []any{"https://api.example.tld"}}},
		c["_meta"].(map[string]any)["ui"])
}

func TestUIToolResultCarriesStructuredContent(t *testing.T) {
	m := uiTestServer(t)
	call := func(name string) map[string]any {
		return rpc(t, m, "tools/call", map[string]any{"name": name, "arguments": map[string]any{}})
	}

	res := call("ui_tool")
	assert.Equal(t, map[string]any{"records": []any{1.0, 2.0}}, res["structuredContent"])
	assert.Equal(t, `{"records":[1,2]}`, res["content"].([]any)[0].(map[string]any)["text"],
		"the text the model reads is left as the handler wrote it")

	assert.NotContains(t, call("plain_tool"), "structuredContent", "a tool without a UI gets text only")
	assert.NotContains(t, call("ui_array"), "structuredContent", "structuredContent must be an object")
}

func TestViewDataTravelsInResultMeta(t *testing.T) {
	m := uiTestServer(t)

	res := rpc(t, m, "tools/call", map[string]any{"name": "ui_view", "arguments": map[string]any{}})

	assert.Equal(t,
		map[string]any{MetaViewData: map[string]any{"fields": []any{"title"}}},
		res["_meta"], "what the chat draws the result as stays in @Human")
	assert.Equal(t, `{"records":[]}`, res["content"].([]any)[0].(map[string]any)["text"],
		"view data never reaches the text the model reads")
}

func TestPrivateUIHiddenFromMCPClients(t *testing.T) {
	m := uiTestServer(t)

	for _, raw := range rpc(t, m, "tools/list", map[string]any{})["tools"].([]any) {
		tool := raw.(map[string]any)
		if tool["name"] != "private_view" {
			continue
		}
		tm, _ := tool["_meta"].(map[string]any)
		assert.Nil(t, tm["ui"], "a tool linked to a private page is listed without the link")
	}

	uris := []string{}
	for _, raw := range rpc(t, m, "resources/list", map[string]any{})["resources"].([]any) {
		uris = append(uris, raw.(map[string]any)["uri"].(string))
	}
	assert.Contains(t, uris, "ui://test/view")
	assert.NotContains(t, uris, "ui://test/private")

	res := rpc(t, m, "tools/call", map[string]any{"name": "private_view", "arguments": map[string]any{}})
	assert.NotContains(t, res, "structuredContent", "a private page gets no structured copy")
	assert.Equal(t, `{"rows":[],"links":{"1":"https://x.tld/1"}}`, res["content"].([]any)[0].(map[string]any)["text"],
		"an MCP client gets the whole result")
	assert.Equal(t, map[string]any{MetaViewData: map[string]any{"title": "T"}}, res["_meta"],
		"and neither what the chat draws it as nor what only the view needs")

	assert.Equal(t, "ui://test/private", UIOf(m.reg.tools["private_view"].Tool),
		"the registry's own tool keeps its link")
}

func TestExecuteToolWithView(t *testing.T) {
	m := uiTestServer(t)
	ctx := context.Background()

	res, view, err := m.reg.ExecuteToolWithView(ctx, "private_view", nil)
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"rows": []any{}}, res, "a drawn result reaches the model without what only its view needs")
	assert.Equal(t, &ToolView{Resource: "ui://test/private", Data: map[string]any{"title": "T"}, Shown: "a card", viewOnly: []string{"links"}}, view)

	res, err = m.reg.ExecuteTool(ctx, "private_view", nil)
	require.NoError(t, err)
	assert.Contains(t, res, "links", "a result that is not drawn keeps it")

	_, view, err = m.reg.ExecuteToolWithView(ctx, "private_bare", nil)
	require.NoError(t, err)
	assert.Nil(t, view, "no view data, nothing to draw")

	_, view, err = m.reg.ExecuteToolWithView(ctx, "ui_view", nil)
	require.NoError(t, err)
	assert.Nil(t, view, "a page the chat does not draw")

	_, view, err = m.reg.ExecuteToolWithView(ctx, "plain_tool", nil)
	require.NoError(t, err)
	assert.Nil(t, view)
}
