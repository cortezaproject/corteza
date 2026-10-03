package agentic

import (
	"context"
	"errors"
	"strings"
	"testing"

	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/system/agentic/projectlink"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// handlerRegistrar keeps what is registered, handlers included.
type handlerRegistrar struct {
	tools map[string]capturedTool
}

func (r *handlerRegistrar) RegisterTool(tool mcp.Tool, title string, h server.ToolHandlerFunc, opts ...hmcp.RegisterOption) {
	if r.tools == nil {
		r.tools = map[string]capturedTool{}
	}
	r.tools[tool.Name] = capturedTool{tool: tool, title: title, handler: h, opts: opts}
}

func TestProjectBuildRegistersAVariantPerSource(t *testing.T) {
	reg := &handlerRegistrar{}
	ProjectBuildHandler(reg, nil)

	want := 0
	for _, k := range projectBuildKinds {
		want += len(k.sources)
	}
	require.Len(t, reg.tools, want)

	// The source declarations, as the variants were built from them.
	src := buildSources(reg, nil)

	for _, k := range projectBuildKinds {
		for _, s := range k.sources {
			name := projectBuildName(s.name)
			v, ok := reg.tools[name]
			require.True(t, ok, "no variant for %s", s.name)

			assert.Equal(t, []hmcp.Group{hmcp.GroupProject}, hmcp.GroupsOf(v.tool), name)
			assert.NotEmpty(t, hmcp.RiskOf(v.tool), name)
			assert.Contains(t, v.tool.InputSchema.Required, "projectID", name)
			assert.NotContains(t, v.tool.InputSchema.Properties, "namespace", name)
			assert.NotContains(t, v.tool.InputSchema.Required, "namespace", name)
			assert.True(t,
				strings.Contains(v.tool.Description, scopedByNamespace) || strings.Contains(v.tool.Description, scopedByColumn),
				"%s does not say it is scoped", name)
			assert.False(t,
				strings.HasPrefix(v.tool.Description, scopedByNamespace) || strings.HasPrefix(v.tool.Description, scopedByColumn),
				"%s leads with the scoping sentence, which would become its listing summary", name)

			s2, ok := src.tools[s.name]
			require.True(t, ok, s.name)
			assert.Equal(t, hmcp.RiskOf(s2.tool), hmcp.RiskOf(v.tool), name)
			assert.Equal(t, s2.title, v.title, name)
			assert.Equal(t, s2.tool.Description[:summaryEnd(s2.tool.Description)],
				v.tool.Description[:summaryEnd(v.tool.Description)], name)
			for p := range s2.tool.InputSchema.Properties {
				if p != "namespace" {
					assert.Contains(t, v.tool.InputSchema.Properties, p, name)
				}
			}
			assert.NotContains(t, s2.tool.InputSchema.Properties, "projectID", "%s: the source was mutated", s.name)
			assert.NotEqual(t, []hmcp.Group{hmcp.GroupProject}, hmcp.GroupsOf(s2.tool), "%s: the source was mutated", s.name)
		}
	}

	// Compose variants keep what the source is about; the namespace is theirs.
	mod := reg.tools["system_project_module_create"].tool
	assert.Contains(t, mod.Description, scopedByNamespace)
	assert.Contains(t, mod.InputSchema.Properties, "fields")
	assert.Contains(t, reg.tools["system_project_taq_create"].tool.Description, scopedByColumn)
	assert.Contains(t, reg.tools["system_project_agent_create"].tool.Description, scopedByNamespace,
		"agent create takes a namespace, which the project supplies")
}

// seen is what a stub source handler was called with.
type seen struct {
	called  bool
	args    map[string]any
	project uint64
}

func stubVariant(t *testing.T, risk hmcp.Risk, props map[string]any, required []string, s buildSource, resolve buildRef) (server.ToolHandlerFunc, *seen) {
	t.Helper()

	opts := []mcp.ToolOption{mcp.WithDescription("Stub a thing for the test. More words follow here."), hmcp.WithRisk(risk)}
	source := mcp.NewTool(s.name, opts...)
	source.InputSchema.Properties = props
	source.InputSchema.Required = required

	got := &seen{}
	c := capturedTool{tool: source, handler: func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		got.called = true
		got.args = req.Params.Arguments.(map[string]any)
		got.project = projectlink.From(ctx)
		return mcp.NewToolResultText("ok"), nil
	}}

	tool := projectBuildTool(source, resolve != nil)
	return projectBuildHandler(tool, c, s, buildKind{resolve: resolve}), got
}

func callVariant(h server.ToolHandlerFunc, args map[string]any) (*mcp.CallToolResult, error) {
	req := mcp.CallToolRequest{}
	req.Params.Arguments = args
	return h(context.Background(), req)
}

var (
	draftProject  = &sysTypes.Project{ID: 11, Status: sysTypes.ProjectStatusDraft, Config: sysTypes.ProjectConfig{NamespaceID: 42}}
	activeProject = &sysTypes.Project{ID: 12, Status: sysTypes.ProjectStatusActive, Config: sysTypes.ProjectConfig{NamespaceID: 43}}
)

func nsProps() map[string]any {
	return map[string]any{
		"namespace": map[string]any{"type": "string"},
		"name":      map[string]any{"type": "string"},
	}
}

func TestProjectBuildInjectsTheProjectsNamespace(t *testing.T) {
	withProjects(t, draftProject)
	h, got := stubVariant(t, hmcp.RiskWrite, nsProps(), []string{"namespace", "name"}, src("compose_module_create"), nil)

	_, err := callVariant(h, map[string]any{"projectID": "11", "name": "Leads"})
	require.NoError(t, err)
	require.True(t, got.called)
	assert.Equal(t, map[string]any{"namespace": "42", "name": "Leads"}, got.args)
	assert.Zero(t, got.project, "a compose kind is confined by its namespace, not the context")
}

func TestProjectBuildRefusesAWriteToANonDraftProject(t *testing.T) {
	withProjects(t, activeProject)

	h, got := stubVariant(t, hmcp.RiskWrite, nsProps(), []string{"namespace", "name"}, src("compose_module_create"), nil)
	_, err := callVariant(h, map[string]any{"projectID": "12", "name": "Leads"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not a draft")
	assert.False(t, got.called)

	h, got = stubVariant(t, hmcp.RiskDestructive, nsProps(), []string{"namespace"}, src("compose_module_delete"), nil)
	_, err = callVariant(h, map[string]any{"projectID": "12"})
	require.Error(t, err)
	assert.False(t, got.called)

	// A read works on any revision.
	h, got = stubVariant(t, hmcp.RiskRead, nsProps(), []string{"namespace"}, src("compose_module_lookup"), nil)
	_, err = callVariant(h, map[string]any{"projectID": "12"})
	require.NoError(t, err)
	assert.Equal(t, "43", got.args["namespace"])
}

func TestProjectBuildLetsRoleMembershipChangeOnAnyVersion(t *testing.T) {
	withProjects(t, activeProject)

	roles := ownedRefs(map[string]owned{"end_user": {id: 5, projectID: 12}}, nil)
	props := map[string]any{"role": map[string]any{"type": "string"}, "user": map[string]any{"type": "string"}}

	h, got := stubVariant(t, hmcp.RiskWrite, props, []string{"role"}, chainSrc("system_role_member_add", "role"), roles)
	_, err := callVariant(h, map[string]any{"projectID": "12", "role": "end_user", "user": "7"})
	require.NoError(t, err)
	require.True(t, got.called)
	assert.Equal(t, "5", got.args["role"])

	// The role itself stays draft-only.
	h, got = stubVariant(t, hmcp.RiskWrite, props, []string{"role"}, src("system_role_update", "role"), roles)
	_, err = callVariant(h, map[string]any{"projectID": "12", "role": "end_user"})
	require.ErrorContains(t, err, "not a draft")
	assert.False(t, got.called)

	reg := &handlerRegistrar{}
	ProjectBuildHandler(reg, nil)
	for _, name := range []string{"system_project_role_member_add", "system_project_role_member_remove"} {
		assert.Contains(t, reg.tools[name].tool.Description, chainWideNote, name)
	}
	assert.NotContains(t, reg.tools["system_project_role_update"].tool.Description, chainWideNote)
}

func TestProjectBuildRefusesArgumentsItDoesNotDeclare(t *testing.T) {
	withProjects(t, draftProject)
	h, got := stubVariant(t, hmcp.RiskWrite, nsProps(), []string{"namespace", "name"}, src("compose_module_create"), nil)

	_, err := callVariant(h, map[string]any{"projectID": "11", "name": "Leads", "namespace": "99"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), `"namespace"`)
	assert.False(t, got.called)
}

// ownedRefs is a resolver over a fixed set of resources, keyed by ID and handle.
func ownedRefs(byHandle map[string]owned, byID map[uint64]owned) buildRef {
	return func(_ context.Context, projectID uint64, ref string) (uint64, error) {
		return inProject("agent", projectID, ref,
			func(id uint64) (owned, error) {
				if o, ok := byID[id]; ok {
					return o, nil
				}
				return owned{}, errors.New("not found")
			},
			func(h string) ([]owned, error) {
				if o, ok := byHandle[h]; ok && o.projectID == projectID {
					return []owned{o}, nil
				}
				return nil, nil
			},
		)
	}
}

func agentProps() map[string]any {
	return map[string]any{"agent": map[string]any{"type": "string"}, "meta": map[string]any{"type": "string"}}
}

func TestProjectBuildLinksWhatItCreates(t *testing.T) {
	withProjects(t, draftProject)
	h, got := stubVariant(t, hmcp.RiskWrite, map[string]any{"meta": map[string]any{"type": "string"}}, nil,
		src("system_agent_create"), ownedRefs(nil, nil))

	_, err := callVariant(h, map[string]any{"projectID": "11", "meta": "{}"})
	require.NoError(t, err)
	assert.Equal(t, uint64(11), got.project, "the source handler stamps the project it finds on the context")
}

func TestProjectBuildRunsWithoutTheProjectOnTheContext(t *testing.T) {
	withProjects(t, draftProject)
	refs := ownedRefs(nil, map[uint64]owned{5: {5, 11}})
	h, got := stubVariant(t, hmcp.RiskWrite, agentProps(), []string{"agent"}, runSrc("system_agent_exec", "agent"), refs)

	_, err := callVariant(h, map[string]any{"projectID": "11", "agent": "5"})
	require.NoError(t, err)
	assert.Zero(t, got.project, "what an agent does while running is not building the project")
}

func TestProjectBuildRefusesAReferenceOutsideTheProject(t *testing.T) {
	withProjects(t, draftProject)
	refs := ownedRefs(
		map[string]owned{"mine": {5, 11}, "theirs": {6, 99}},
		map[uint64]owned{5: {5, 11}, 6: {6, 99}, 7: {7, 0}},
	)
	h, got := stubVariant(t, hmcp.RiskWrite, agentProps(), []string{"agent"}, src("system_agent_update", "agent"), refs)

	for _, ref := range []string{"6", "7"} {
		_, err := callVariant(h, map[string]any{"projectID": "11", "agent": ref})
		require.Error(t, err, ref)
		assert.Contains(t, err.Error(), "does not belong to project 11", ref)
		assert.False(t, got.called, ref)
	}

	// A handle is looked up inside the project only.
	_, err := callVariant(h, map[string]any{"projectID": "11", "agent": "theirs"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), `no agent "theirs" in project 11`)
	assert.False(t, got.called)

	// What the project owns goes through, as an ID.
	_, err = callVariant(h, map[string]any{"projectID": "11", "agent": "mine"})
	require.NoError(t, err)
	assert.Equal(t, "5", got.args["agent"])
	assert.Equal(t, uint64(11), got.project)
}

func TestInProjectRefusesAnAmbiguousName(t *testing.T) {
	_, err := inProject("role", 11, "ops",
		func(uint64) (owned, error) { return owned{}, errors.New("unused") },
		func(string) ([]owned, error) { return []owned{{1, 11}, {2, 11}}, nil },
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "more than one role")

	id, err := inProject("role", 11, "Operators",
		func(uint64) (owned, error) { return owned{}, errors.New("unused") },
		func(string) ([]owned, error) { return nil, nil },
		func(string) ([]owned, error) { return []owned{{3, 11}}, nil },
	)
	require.NoError(t, err)
	assert.Equal(t, uint64(3), id, "a role falls back from handle to name, as FindByAny does")
}

func TestInsertAfterSummaryKeepsTheSourceSummary(t *testing.T) {
	for _, desc := range []string{
		"Create a module, e.g. a table. It holds records.",
		"Create a module\nwith a paragraph of rules.",
		"Create a module.",
	} {
		out := insertAfterSummary(desc, scopedByNamespace)
		assert.Equal(t, desc[:summaryEnd(desc)], out[:summaryEnd(out)], desc)
		assert.Contains(t, out, scopedByNamespace)
	}
}
