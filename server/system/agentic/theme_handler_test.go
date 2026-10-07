package agentic

import (
	"context"
	"encoding/json"
	"testing"

	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/require"
)

// TL;DR: the theme lookup reads the palette every page is served, so it needs
// no settings permission.
// Example: a builder writing a custom app was refused system_theme_lookup ("not
// allowed to read this setting") and guessed the colours.
func TestThemeLookup_ReadsTheServedPalette(t *testing.T) {
	prev := sysService.CurrentSettings
	t.Cleanup(func() { sysService.CurrentSettings = prev })

	cs := &sysTypes.AppSettings{}
	cs.UI.Studio.Themes = []struct{ sysTypes.Theme }{
		{sysTypes.Theme{ID: "light", Values: `{"primary":"#0B344E"}`}},
		{sysTypes.Theme{ID: "dark", Values: `{"primary":"#FF9661"}`}},
	}
	sysService.CurrentSettings = cs

	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{"theme": "light"}
	res, err := (&themeHandler{}).lookup(context.Background(), req)
	require.NoError(t, err)

	var got []map[string]any
	require.NoError(t, json.Unmarshal([]byte(res.Content[0].(mcp.TextContent).Text), &got))
	require.Len(t, got, 1)
	require.Equal(t, "#0B344E", got[0]["colors"].(map[string]any)["primary"])
}
