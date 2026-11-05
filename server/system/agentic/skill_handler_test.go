package agentic

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/system/agentic/skills"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/require"
)

func callSkillLookup(t *testing.T, args map[string]any) map[string]any {
	t.Helper()
	return callSkillLookupIn(t, context.Background(), args)
}

func callSkillLookupIn(t *testing.T, ctx context.Context, args map[string]any) map[string]any {
	t.Helper()

	lib, err := skills.LoadLibrary()
	require.NoError(t, err)

	h := &skillHandler{reg: &stubRegistrar{}, lib: lib}

	req := mcp.CallToolRequest{}
	req.Params.Arguments = args

	res, err := h.lookup(ctx, req)
	require.NoError(t, err)

	text, ok := mcp.AsTextContent(res.Content[0])
	require.True(t, ok)

	var out map[string]any
	require.NoError(t, json.Unmarshal([]byte(text.Text), &out))
	return out
}

func TestSkillLookupListsTheLibrary(t *testing.T) {
	out := callSkillLookup(t, map[string]any{})

	list, ok := out["skills"].([]any)
	require.True(t, ok)
	require.NotEmpty(t, list)

	// A listing is name and description only — the bodies are what makes the
	// library expensive, and a caller listing has not chosen one yet.
	first := list[0].(map[string]any)
	require.NotEmpty(t, first["name"])
	require.NotContains(t, first, "body")
}

func TestSkillLookupForAToolReturnsWholeSkills(t *testing.T) {
	out := callSkillLookup(t, map[string]any{"tool": "compose_page_update"})

	list, ok := out["skills"].([]any)
	require.True(t, ok)
	require.NotEmpty(t, list, "compose_page_update has skills; none came back")

	var names []string
	for _, raw := range list {
		s := raw.(map[string]any)
		names = append(names, s["name"].(string))
		require.NotEmpty(t, s["body"], "a skill fetched for a tool must carry its text")
	}
	require.Contains(t, names, "page_layout")
}

func TestSkillLookupReadsOneWhole(t *testing.T) {
	out := callSkillLookup(t, map[string]any{"skill": "page_layout"})

	require.Equal(t, "page_layout", out["name"])
	// Matched against the body with its line breaks collapsed: these are
	// sentences, and where they happen to wrap is not part of the claim.
	body := strings.Join(strings.Fields(out["body"].(string)), " ")

	// The two facts an agent gets wrong without this file: which object places
	// a block, and that an xywh it sends is honoured rather than ignored.
	require.Contains(t, body, "A block the layout does not name is never rendered")
	require.Contains(t, body, "`xywh` is honoured")
	require.Contains(t, body, "48 columns")
}

func TestSkillLookupRejectsAnUnknownSkill(t *testing.T) {
	lib, err := skills.LoadLibrary()
	require.NoError(t, err)

	h := &skillHandler{reg: &stubRegistrar{}, lib: lib}
	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{"skill": "nope"}

	_, err = h.lookup(context.Background(), req)
	require.Error(t, err)
	require.Contains(t, err.Error(), "no such skill")
}

type announcingRegistrar struct {
	stubRegistrar
	said []string
}

func (a *announcingRegistrar) AddInstructions(text string) { a.said = append(a.said, text) }

// Every announced skill reaches the initialize text by name, and nothing else
// does; a registrar with no instructions to carry is left alone.
func TestSkillHandlerAnnouncesSkills(t *testing.T) {
	lib, err := skills.LoadLibrary()
	require.NoError(t, err)

	reg := &announcingRegistrar{}
	SkillHandler(reg, lib)

	announced := 0
	for _, s := range lib.All() {
		if s.Announce != "" {
			announced++
		}
	}
	require.Len(t, reg.said, announced)
	require.Contains(t, strings.Join(reg.said, "\n"), `system_skill_lookup {"skill": "custom_app"}`)

	require.NotPanics(t, func() { SkillHandler(&stubRegistrar{}, lib) })
}

// A tool name sent as 'skill' answers as 'tool' would.
func TestSkillLookupTakesAToolNameAsSkill(t *testing.T) {
	out := callSkillLookup(t, map[string]any{"skill": "compose_chart_create"})

	require.Equal(t, "compose_chart_create", out["tool"])
	list, ok := out["skills"].([]any)
	require.True(t, ok)
	require.NotEmpty(t, list)
	require.Equal(t, "chart_building", list[0].(map[string]any)["name"])
}

type knownToolRegistrar struct {
	stubRegistrar
	known string
}

func (k *knownToolRegistrar) HasTool(name string) bool { return name == k.known }

// A registered tool no skill names answers with an empty list, not an error.
func TestSkillLookupTakesAToolWithoutSkills(t *testing.T) {
	lib, err := skills.LoadLibrary()
	require.NoError(t, err)

	h := &skillHandler{reg: &knownToolRegistrar{known: "demo_tool_lookup"}, lib: lib}
	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{"skill": "demo_tool_lookup"}

	res, err := h.lookup(context.Background(), req)
	require.NoError(t, err)
	text, ok := mcp.AsTextContent(res.Content[0])
	require.True(t, ok)
	require.JSONEq(t, `{"tool":"demo_tool_lookup","skills":[]}`, text.Text)
}

// A skill read in a project session names the project tools that session can
// call, not the generic ones it cannot.
func TestSkillLookupInAProjectSessionNamesTheProjectTools(t *testing.T) {
	// Registering the variants is what gives each its source's skills.
	ProjectBuildHandler(&handlerRegistrar{}, nil)

	out := callSkillLookup(t, map[string]any{"skill": "module_building"})
	require.Contains(t, out["body"], "compose_module_create")

	out = callSkillLookup(t, map[string]any{"tool": "system_project_module_create"})
	list := out["skills"].([]any)
	require.NotEmpty(t, list)
	var names []any
	for _, raw := range list {
		s := raw.(map[string]any)
		names = append(names, s["name"])
		body := s["body"].(string)
		require.NotContains(t, body, "compose_module_create", s["name"])
		if s["name"] == "module_building" {
			require.True(t, strings.HasPrefix(body, projectSkillNote), "a rewritten skill says why its names differ")
			require.Contains(t, body, "system_project_module_create")
		}
		for _, tool := range s["tools"].([]any) {
			require.NotEqual(t, "compose_module_create", tool, s["name"])
		}
	}
	require.Contains(t, names, "module_building")
}

// A long skill reads as its own text and the references it names; each
// reference is read on its own with 'file', in a project session with its
// tools named as the project's.
func TestSkillLookupReadsAReference(t *testing.T) {
	out := callSkillLookup(t, map[string]any{"skill": "custom_app"})
	require.NotContains(t, out["body"], "human.records.list", "the bridge is a reference, not the skill's own text")
	require.Contains(t, out["body"], `"file": "<name>"`)
	var files []any
	for _, raw := range out["references"].([]any) {
		files = append(files, raw.(map[string]any)["file"])
	}
	require.Equal(t, []any{"bridge", "compose_page", "deploying"}, files)

	ref := callSkillLookup(t, map[string]any{"skill": "custom_app", "file": "bridge"})
	require.Equal(t, "bridge", ref["file"])
	require.Contains(t, ref["body"], "human.records.list")
	require.Equal(t, ref, callSkillLookup(t, map[string]any{"skill": "custom_app", "file": "bridge.md"}), "a file name with its extension reads the same")

	project := hmcp.WithScope(context.Background(), hmcp.Scope{Group: hmcp.GroupProject})
	ProjectBuildHandler(&handlerRegistrar{}, nil)
	page := callSkillLookupIn(t, project, map[string]any{"skill": "custom_app", "file": "compose_page"})
	require.NotContains(t, page["body"], "compose_page_create")
	require.Contains(t, page["body"], "system_project_page_create")
}

// A reference that does not exist names the ones that do.
func TestSkillLookupRejectsAnUnknownReference(t *testing.T) {
	lib, err := skills.LoadLibrary()
	require.NoError(t, err)

	h := &skillHandler{reg: &stubRegistrar{}, lib: lib}
	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{"skill": "custom_app", "file": "nope"}
	_, err = h.lookup(context.Background(), req)
	require.ErrorContains(t, err, "bridge, compose_page, deploying")

	req.Params.Arguments = map[string]any{"skill": "page_layout", "file": "nope"}
	_, err = h.lookup(context.Background(), req)
	require.ErrorContains(t, err, "has no references")
}
