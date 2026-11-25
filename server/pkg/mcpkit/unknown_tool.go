package mcpkit

import (
	"context"
	"fmt"
	"sort"

	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// unknownToolName is the unlisted tool a call to a name the server does not
// have is sent to, so the caller reads why it failed and which tool it meant.
//
// mcp-go refuses an unknown name with a JSON-RPC error before any middleware
// runs; a client shows that as a transport failure and the model retries
// blind. Answering it as a failed call, as errorsAsResults does every other
// failure, departs from the protocol's "unknown tool is a protocol error" on
// purpose.
const unknownToolName = "_unknown_tool"

// redirectUnknownTools is the before-call hook: an old name runs as the tool
// it now names, and any other name the server does not have goes to
// unknownToolName.
func (m *MCPServer) redirectUnknownTools() *server.Hooks {
	hooks := &server.Hooks{}
	hooks.AddBeforeCallTool(func(_ context.Context, _ any, req *mcp.CallToolRequest) {
		name := req.Params.Name
		if name == unknownToolName || m.server.GetTool(name) != nil {
			return
		}
		if current := ResolveToolAlias(name); current != name && m.server.GetTool(current) != nil {
			req.Params.Name = current
			return
		}
		req.Params.Name = unknownToolName
		req.Params.Arguments = map[string]any{"name": name}
	})
	return hooks
}

func (m *MCPServer) registerUnknownTool() {
	m.server.AddTool(
		mcp.NewTool(unknownToolName,
			mcp.WithDescription("Answers a call to a tool this server does not have."),
			mcp.WithString("name", mcp.Description("The name that was called.")),
		),
		m.handleUnknownTool,
	)
}

func (m *MCPServer) handleUnknownTool(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, _ := req.Params.Arguments.(map[string]any)
	name, _ := args["name"].(string)

	msg := fmt.Sprintf("no tool is named %q", name)
	if near := NearestName(name, m.callableNames(ctx)); near != "" {
		msg += fmt.Sprintf("; did you mean %q? Call it by its exact name", near)
		return nil, toolkit.WithCode(fmt.Errorf("%s", msg), toolkit.CodeUnknownTool, "")
	}
	return nil, toolkit.WithCode(fmt.Errorf("%s", msg), toolkit.CodeUnknownTool,
		"find the tool you need with "+toolSearchName+" and call it by its exact name")
}

// callableNames are the tools this session lists.
func (m *MCPServer) callableNames(ctx context.Context) []string {
	scope := ScopeFromContext(ctx)
	names := []string{toolSearchName, toolLoadName}
	for name, t := range m.reg.tools {
		if t.Hidden || t.Available != nil && !t.Available() || !scope.Permits(GroupsOf(t.Tool), RiskOf(t.Tool)) {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
