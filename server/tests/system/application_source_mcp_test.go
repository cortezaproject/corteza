package system

import (
	"encoding/json"
	"fmt"
	"net/http"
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

// The page's full-screen setting is stored when the editor sends it, kept by
// an MCP patch that says nothing about it, and changed by one that does.
func TestApplicationSourceFullscreenIsStoredAndKeptByAPatch(t *testing.T) {
	h := newHelper(t)
	app := h.repoMakeCustomApplication()
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read", "source.manage")

	stored := func() bool {
		got, err := store.LookupApplicationByID(h.secCtx(), service.DefaultStore, app.ID)
		require.NoError(t, err)
		require.NotNil(t, got.SourceMeta)
		return got.SourceMeta.Fullscreen
	}

	h.apiInit().
		Put(fmt.Sprintf("/application/%d/source", app.ID)).
		Header("Accept", "application/json").
		FormData("source", "<b>hi</b>").
		FormData("fullscreen", "true").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()
	require.True(t, stored())

	tools := toolCapture{}
	agentic.ApplicationHandler(tools)
	set := tools["system_application_source_set"]
	require.NotNil(t, set)

	call := func(args map[string]any) {
		req := mcp.CallToolRequest{}
		req.Params.Name = "system_application_source_set"
		args["application"] = strconv.FormatUint(app.ID, 10)
		req.Params.Arguments = args
		res, err := set(h.secCtx(), req)
		require.NoError(t, err)
		require.False(t, res.IsError, res.Content)
	}

	call(map[string]any{"old_string": "hi", "new_string": "hello"})
	require.True(t, stored())

	call(map[string]any{"old_string": "hello", "new_string": "hey", "fullscreen": false})
	require.False(t, stored())
}

func TestApplicationSourceGetToolRefusesADisabledAppToAViewer(t *testing.T) {
	h := newHelper(t)
	app := h.repoMakeCustomApplication()
	app.Enabled = false
	app.Source = "<p>secret page</p>"
	h.a.NoError(store.UpdateApplication(h.secCtx(), service.DefaultStore, app))
	helpers.AllowMe(h, types.ApplicationRbacResource(0), "read", "access")

	tools := toolCapture{}
	agentic.ApplicationHandler(tools)

	req := mcp.CallToolRequest{}
	req.Params.Name = "system_application_source_get"
	req.Params.Arguments = map[string]any{"application": strconv.FormatUint(app.ID, 10)}

	res, err := tools["system_application_source_get"](h.secCtx(), req)
	if err == nil {
		require.True(t, res.IsError, "a disabled app's page is not handed to a viewer")
		require.NotContains(t, fmt.Sprint(res.Content), "secret page")
	}
}
