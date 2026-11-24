package mcp_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
)

// projectGroupExtras are the tools outside the system_project_ family that a
// project session lists: the transport's two meta-tools, the skill library, and
// the read-only catalogues a builder picks from while working in a project.
// See CONVENTIONS.md §3.
var projectGroupExtras = []string{
	"human_tool_load",
	"human_tool_search",
	"system_skill_lookup",
	"system_llm_provider_lookup",
	"automation_event_type_lookup",
	"automation_taq_construct_lookup",
	"automation_workflow_function_lookup",
	"compose_page_block_schema",
	"system_theme_lookup",
}

func TestProjectGroupListing(t *testing.T) {
	reg := buildRegistry(t)
	listed := listToolsAt(t, reg, "/api/mcp/project")

	for _, name := range listed {
		assert.Truef(t, strings.HasPrefix(name, "system_project_") || slices.Contains(projectGroupExtras, name),
			"the project group lists %q, which is neither a project tool nor a named extra", name)
	}
	for _, name := range projectGroupExtras {
		assert.Contains(t, listed, name)
	}
	for _, tool := range reg.Tools() {
		if strings.HasPrefix(tool.Name, "system_project_") {
			assert.Contains(t, listed, tool.Name)
		}
	}

	assert.NotContains(t, listed, "compose_module_create")
	assert.NotContains(t, listed, "compose_record_create")
	assert.NotContains(t, listed, "system_role_create")
}

// sitePromotionListing is exactly what a site-promotion session lists: the
// steps of a promotion, the meta-tools and skills, and the lookups the steps
// pick from. See CONVENTIONS.md §3.
var sitePromotionListing = []string{
	"human_tool_load",
	"human_tool_search",
	"system_export_link",
	"system_import_apply",
	"system_import_discard",
	"system_import_fetch",
	"system_import_plan",
	"system_import_prune",
	"system_llm_provider_lookup",
	"system_project_gate_lookup",
	"system_project_lookup",
	"system_project_publish",
	"system_skill_lookup",
}

func TestSitePromotionGroupListing(t *testing.T) {
	listed := listToolsAt(t, buildRegistry(t), "/api/mcp/site-promotion")
	slices.Sort(listed)
	assert.Equal(t, sitePromotionListing, listed)

	// a session capped below destructive lists everything but pruning
	capped := listToolsAt(t, buildRegistry(t), "/api/mcp/site-promotion?maxRisk=write")
	assert.NotContains(t, capped, "system_import_prune")
	assert.Contains(t, capped, "system_import_apply")
}

func TestConfiguringGroupListingIsUnchangedByProject(t *testing.T) {
	reg := buildRegistry(t)
	listed := listToolsAt(t, reg, "/api/mcp/configuring")

	// Select lists the tools a session can see: neither hidden nor unavailable.
	defs, err := reg.Select(nil)
	require.NoError(t, err)
	visible := map[string]bool{}
	for _, d := range defs {
		visible[d.Name] = true
	}

	want := []string{"human_tool_load", "human_tool_search"}
	for _, tool := range reg.Tools() {
		if slices.Contains(hmcp.GroupsOf(tool), hmcp.GroupConfiguring) && visible[tool.Name] {
			want = append(want, tool.Name)
		}
	}
	assert.ElementsMatch(t, want, listed)
	assert.Contains(t, listed, "compose_module_create")
	for _, name := range listed {
		assert.False(t, strings.HasPrefix(name, "system_project_"), "%s is listed outside the project group", name)
	}
}

// listToolsAt returns the tool names an MCP session at path is shown.
func listToolsAt(t *testing.T, reg *hmcp.Registry, path string) []string {
	t.Helper()

	tools := listToolDefsAt(t, reg, path)
	out := make([]string, 0, len(tools))
	for _, tool := range tools {
		out = append(out, tool.Name)
	}
	return out
}

func listToolDefsAt(t *testing.T, reg *hmcp.Registry, path string) []mcp.Tool {
	t.Helper()

	r := chi.NewRouter()
	r.Route("/api/mcp", hmcp.NewMCPServer(reg, "human", "test").MountRoutes)
	srv := httptest.NewServer(r)
	defer srv.Close()

	session := ""
	call := func(method string, params any, id int) json.RawMessage {
		msg := map[string]any{"jsonrpc": "2.0", "method": method}
		if params != nil {
			msg["params"] = params
		}
		if id > 0 {
			msg["id"] = id
		}
		body, err := json.Marshal(msg)
		require.NoError(t, err)

		req, err := http.NewRequest(http.MethodPost, srv.URL+path, bytes.NewReader(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		if session != "" {
			req.Header.Set("Mcp-Session-Id", session)
		}

		res, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer res.Body.Close()
		if s := res.Header.Get("Mcp-Session-Id"); s != "" {
			session = s
		}

		raw, err := io.ReadAll(res.Body)
		require.NoError(t, err)
		require.Lessf(t, res.StatusCode, 300, "%s: %s", method, raw)
		if id == 0 {
			return nil
		}
		return rpcResult(t, res.Header.Get("Content-Type"), raw)
	}

	call("initialize", map[string]any{
		"protocolVersion": mcp.LATEST_PROTOCOL_VERSION,
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "scope", "version": "0"},
	}, 1)
	call("notifications/initialized", nil, 0)

	var listed struct {
		Tools []mcp.Tool `json:"tools"`
	}
	require.NoError(t, json.Unmarshal(call("tools/list", map[string]any{}, 2), &listed))
	return listed.Tools
}

// A project session is told the project tools, in every description it reads:
// a generic tool a project variant stands in for is never named to it.
func TestProjectGroupDocumentationNamesTheProjectTools(t *testing.T) {
	reg := buildRegistry(t)
	tools := listToolDefsAt(t, reg, "/api/mcp/project?docs=full")

	listed := map[string]bool{}
	for _, tool := range tools {
		listed[tool.Name] = true
	}

	var replaced []string
	for name := range listed {
		rest, ok := strings.CutPrefix(name, "system_project_")
		if !ok {
			continue
		}
		for _, app := range []string{"compose_", "automation_", "system_"} {
			if src := app + rest; reg.HasTool(src) && !listed[src] {
				replaced = append(replaced, src)
			}
		}
	}
	require.Contains(t, replaced, "compose_module_create")
	require.Contains(t, replaced, "automation_trigger_create")

	for _, tool := range tools {
		raw, err := json.Marshal(tool)
		require.NoError(t, err)
		for _, src := range replaced {
			assert.NotRegexpf(t, `\b`+src+`\b`, string(raw), "%s names %s to a project session", tool.Name, src)
		}
	}

	conf := listToolDefsAt(t, reg, "/api/mcp/configuring?docs=full")
	for _, tool := range conf {
		if tool.Name == "automation_event_type_lookup" {
			assert.Contains(t, tool.Description, "automation_trigger_create", "other sessions read the generic names")
		}
	}
}
