package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// Link tools: what a pasted link into the webapp points at. There is no REST
// resource behind them; the segment is named for what the caller hands over
// (mcp/RESOURCES.md).
//
// This file holds declarations only. Implementations are in link_handler.go.

func (h *linkHandler) register() {
	h.reg.RegisterTool(
		mcp.NewTool("system_link_resolve",
			mcp.WithDescription(
				"Turn a link into an @Human screen into what it points at, when someone pastes one. Returns 'kind' "+
					"(compose:record, compose:page, compose:module, compose:chart, compose:namespace, system:project, "+
					"system:project-request, system:user, system:role, system:user-group, system:application, "+
					"system:agent, system:chatbot, system:chat-room, system:auth-client, automation:workflow, "+
					"automation:ng-automation), the IDs the link carries ('id', and for Compose 'namespace' as a slug, "+
					"'pageID', 'moduleID'), 'name' and 'context' (where it lives), and 'lookup': the tool that reads the "+
					"thing itself. 'readable' false means the caller may not read it or it does not exist; then only "+
					"'kind' and the IDs are given. A link that is not to an @Human screen has no 'kind'. Only the path is "+
					"read: which instance the link names is not checked.",
			),
			mcp.WithString("url", mcp.Required(), mcp.Description("The link as pasted, with or without the host.")),
			hmcp.InGroup(hmcp.GroupUsage),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Resolve a link",
		h.resolve,
	)
}
