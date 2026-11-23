package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// Top bar tools: what the bar across the top of the webapp shows. Backed by
// one settings value, ui.topbar, so the segment is named for what the caller
// changes (mcp/RESOURCES.md).
//
// This file holds declarations only. Implementations are in topbar_handler.go,
// in the same order.

func (h *topbarHandler) register() {
	flag := func(name, says string) mcp.ToolOption {
		return mcp.WithBoolean(name, mcp.Description(says))
	}

	h.reg.RegisterTool(
		mcp.NewTool("system_topbar_lookup",
			mcp.WithDescription(
				"Read what the bar across the top of the webapp shows, for everyone on this instance: which of its "+
					"controls are hidden (the application selector, the profile menu and its links, the theme "+
					"selector, notifications), whether drafts and search are shown, the extra links in the profile "+
					"menu ('profileLinks') and the buttons shown on matching pages ('pageButtons'). 'url' is "+
					"Administration › Appearance, where it is changed by hand. Needs settings read.",
			),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Read top bar settings",
		h.lookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_topbar_update",
			mcp.WithDescription(
				"Change what the bar across the top of the webapp shows. Instance-wide: it changes the bar for every "+
					"person on their next page load, so confirm with the person first. Fields not sent keep their "+
					"value; 'profileLinks' and 'pageButtons' each replace the whole list when sent, so read them with "+
					"system_topbar_lookup first and send back the full list. Needs settings manage.",
			),
			flag("hideAppSelector", "true hides the application selector."),
			flag("hideProfile", "true hides the profile menu."),
			flag("hideChangePasswordLink", "true hides Change password in the profile menu."),
			flag("hideProfileLink", "true hides the link to the person's profile in the profile menu."),
			flag("hideThemeSelector", "true hides the light and dark theme selector."),
			flag("hideNotifications", "true hides the notifications bell."),
			flag("hideMessagingSidebar", "true hides the Messaging button and its drawer; the Messaging page still opens from the app menu."),
			flag("showDrafts", "true shows the drafts control."),
			flag("showSearch", "true shows the search control."),
			mcp.WithString("profileLinks", mcp.Description(
				`JSON array of extra links in the profile menu, replacing the list: [{"handle":"Help","url":"https://…","newTab":true}]. `+
					`'handle' is the text shown. 'url' starts with https://, http:// or / (a path in the webapp).`)),
			mcp.WithString("pageButtons", mcp.Description(
				`JSON array of buttons shown in the bar, replacing the list: [{"label":"Docs","url":"https://…","urlMatch":"/compose","newTab":true,"description":"…"}]. `+
					`'urlMatch' limits a button to pages whose address contains it; empty shows it everywhere. `+
					`'url' starts with https://, http:// or /.`)),
			hmcp.InGroup(hmcp.GroupConfiguring),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Change top bar settings",
		h.update,
	)
}
