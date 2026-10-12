package system

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/agentic"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/require"
)

type toolCapture map[string]server.ToolHandlerFunc

func (c toolCapture) RegisterTool(tool mcp.Tool, _ string, handler server.ToolHandlerFunc, _ ...hmcp.RegisterOption) {
	c[tool.Name] = handler
}

func (c toolCapture) RegisterUIResource(hmcp.UIResource) {}

// A page larger than one tool result is read back over MCP part by part and
// joins into exactly what is stored.
func TestApplicationSourceGetToolReadsALargePageInParts(t *testing.T) {
	h := newHelper(t)
	app := h.repoMakeCustomApplication()
	app.Source = "<html><body>" + strings.Repeat("<p class=\"row\">a & b</p>\n", 40*1024) + "</body></html>"
	app.SourceMeta = &types.ApplicationSourceMeta{Size: len(app.Source)}
	h.a.NoError(store.UpdateApplication(h.secCtx(), service.DefaultStore, app))
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read", "access")

	tools := toolCapture{}
	agentic.ApplicationHandler(tools)
	get := tools["system_application_source_get"]
	require.NotNil(t, get)

	var (
		joined strings.Builder
		offset any
		calls  int
	)
	for {
		req := mcp.CallToolRequest{}
		req.Params.Name = "system_application_source_get"
		req.Params.Arguments = map[string]any{"application": strconv.FormatUint(app.ID, 10)}
		if offset != nil {
			req.Params.Arguments.(map[string]any)["offset"] = offset
		}

		res, err := get(h.secCtx(), req)
		require.NoError(t, err)
		text := res.Content[0].(mcp.TextContent).Text
		require.LessOrEqual(t, len(text), toolkit.MaxResultBytes)

		var out struct {
			Source     string   `json:"source"`
			Offset     int      `json:"offset"`
			NextOffset *float64 `json:"nextOffset"`
		}
		require.NoError(t, json.Unmarshal([]byte(text), &out))
		require.Equal(t, joined.Len(), out.Offset)
		joined.WriteString(out.Source)
		calls++

		if out.NextOffset == nil {
			break
		}
		offset = *out.NextOffset
	}

	require.Greater(t, calls, 1)
	require.Equal(t, app.Source, joined.String())
}
