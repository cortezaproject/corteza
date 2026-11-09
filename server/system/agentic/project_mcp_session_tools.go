package agentic

import (
	"context"
	"strconv"

	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/pkg/weburl"
	"github.com/mark3labs/mcp-go/mcp"
)

func (h *projectHandler) registerMcpSessions() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_mcp_session_lookup",
			mcp.WithDescription(
				"List the MCP sessions that called tools in a project, newest first: the console's Setup › MCP History. "+
					"Each session says who authorised it ('userID', 'roles'), the MCP client, the tools it called, how many "+
					"calls and writes it made and how many changes it recorded, the sections it touched and its 'status' "+
					"(applied, readOnly, denied, failed). Calls into other projects are only counted ('otherCallCount'). "+
					"Pass 'sessionID' to read one session: every tool call with its time, outcome (read, write, denied, "+
					"failed), stored arguments and result, the changes it recorded, and the action-log trace ('traceID') "+
					"every one of its actions carries. The server records tool calls, not the conversation around them; "+
					"secret-looking arguments are stored masked.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description("Project ID as a string: any version of the project.")),
			mcp.WithString("sessionID", mcp.Description("Session ID as a string, to read one session. Omit to list.")),
			mcp.WithString("pageCursor", mcp.Description("When listing: the nextPageCursor of the previous page, to read the next one.")),
			mcp.WithNumber("limit", mcp.Description("When listing: how many sessions to return (at most 100).")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup project MCP sessions",
		h.mcpSessionLookup,
	)
}

func (h *projectHandler) mcpSessionLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	link := map[string]string{"url": weburl.ProjectMcpHistory(projectID)}

	sessionID, err := toolkit.ID(args, "sessionID")
	if err != nil {
		return nil, err
	}
	if sessionID > 0 {
		one, err := mcpSession(ctx, projectID, sessionID)
		if err != nil {
			return nil, toolkit.Errf("MCP session lookup", err)
		}
		return toolkit.JSONResultWith(one, link)
	}

	page := toolkit.Page(args)
	page.Limit = min(page.Limit, 100)
	before, _ := strconv.ParseUint(page.Cursor, 10, 64)
	set, err := mcpSessions(ctx, projectID, before, page.Limit)
	if err != nil {
		return nil, toolkit.Errf("MCP session lookup", err)
	}
	next := ""
	if uint(len(set)) == page.Limit {
		next = strconv.FormatUint(set[len(set)-1].SessionID, 10)
	}
	return toolkit.JSONResultWithAny(map[string]any{"sessions": set}, map[string]any{"url": link["url"], "nextPageCursor": next})
}
