package agentic

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/pkg/weburl"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

const topbarSetting = "ui.topbar"

// Declarations for these handlers are in topbar_tools.go, in the same order.
type topbarHandler struct {
	reg toolRegistrar
}

func TopbarHandler(reg toolRegistrar) *topbarHandler {
	h := &topbarHandler{reg: reg}
	h.register()
	return h
}

// topbarFlags are the switches of ui.topbar, by their stored name.
var topbarFlags = []string{
	"hideAppSelector", "hideProfile", "hideChangePasswordLink", "hideProfileLink",
	"hideThemeSelector", "hideNotifications", "hideMessagingSidebar", "showDrafts", "showSearch",
}

// topbarValue is ui.topbar as it is in effect, as the object it is stored as.
func topbarValue(s *sysTypes.AppSettings) (map[string]any, error) {
	out := map[string]any{}
	if s == nil {
		return out, nil
	}
	raw, err := json.Marshal(s.UI.Topbar)
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	for _, list := range []string{"profileLinks", "pageButtons"} {
		if out[list] == nil {
			out[list] = []any{}
		}
	}
	return out, nil
}

func topbarView(s *sysTypes.AppSettings) (*mcp.CallToolResult, error) {
	v, err := topbarValue(s)
	if err != nil {
		return nil, toolkit.Errf("top bar settings", err)
	}
	return toolkit.JSONResultWith(v, map[string]string{"url": weburl.AdminAppearance()})
}

func (h *topbarHandler) lookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if _, err := readSettings(ctx, topbarSetting); err != nil {
		return nil, toolkit.Errf("top bar settings", err)
	}
	return topbarView(currentSettings())
}

// topbarLinks reads a list argument and holds each entry to a link the bar
// can safely open.
func topbarLinks(args map[string]any, key, title string) (list []map[string]any, present bool, err error) {
	if present, err = toolkit.JSONArg(args, key, key, &list); err != nil || !present {
		return nil, present, err
	}
	if list == nil {
		list = []map[string]any{}
	}
	for i, item := range list {
		if text, _ := item[title].(string); strings.TrimSpace(text) == "" {
			return nil, true, fmt.Errorf("%s[%d] has no %s: it is the text shown", key, i, title)
		}
		link, _ := item["url"].(string)
		if !strings.HasPrefix(link, "https://") && !strings.HasPrefix(link, "http://") && !(strings.HasPrefix(link, "/") && !strings.HasPrefix(link, "//")) {
			return nil, true, fmt.Errorf("%s[%d] url is %q: it starts with https://, http:// or / (a path in the webapp)", key, i, link)
		}
	}
	return list, true, nil
}

func (h *topbarHandler) update(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	// The read is the service's check that the caller may see the settings
	// this merges into.
	if _, err = readSettings(ctx, topbarSetting); err != nil {
		return nil, toolkit.Errf("top bar settings", err)
	}
	value, err := topbarValue(currentSettings())
	if err != nil {
		return nil, toolkit.Errf("top bar settings", err)
	}

	changed := false
	for _, name := range topbarFlags {
		if v, ok := toolkit.OptBool(args, name); ok {
			value[name], changed = v, true
		}
	}
	for key, title := range map[string]string{"profileLinks": "handle", "pageButtons": "label"} {
		list, present, err := topbarLinks(args, key, title)
		if err != nil {
			return nil, err
		}
		if present {
			value[key], changed = list, true
		}
	}
	if !changed {
		return nil, toolkit.Requiredf("send at least one of %s, profileLinks or pageButtons", strings.Join(topbarFlags, ", "))
	}

	v := &sysTypes.SettingValue{Name: topbarSetting, UpdatedAt: time.Now()}
	if err = v.SetSetting(value); err != nil {
		return nil, toolkit.Errf("top bar settings", err)
	}
	if err = writeSettings(ctx, sysTypes.SettingValueSet{v}); err != nil {
		return nil, toolkit.Errf("top bar settings", err)
	}
	return topbarView(currentSettings())
}
