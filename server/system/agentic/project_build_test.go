package agentic

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/pkg/weburl"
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
			assert.Equal(t, projectToolNames().Replace(s2.tool.Description[:summaryEnd(s2.tool.Description)]),
				v.tool.Description[:summaryEnd(v.tool.Description)], name)
			for p := range s2.tool.InputSchema.Properties {
				if p != "namespace" && !slices.Contains(s.without, p) {
					assert.Contains(t, v.tool.InputSchema.Properties, p, name)
				}
			}
			for _, p := range s.without {
				assert.NotContains(t, v.tool.InputSchema.Properties, p, "%s leaves out %q", name, p)
				assert.NotContains(t, v.tool.InputSchema.Required, p, name)
			}
			// A reference the variant checks for the project's ownership is
			// one the tool takes; an undeclared one would never be sent, and
			// its check would never run.
			for _, ref := range s.refs {
				assert.Contains(t, s2.tool.InputSchema.Properties, ref, "%s checks %q, which %s does not take", name, ref, s.name)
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

func TestProjectBuildWritesRecordsOnTheLiveVersion(t *testing.T) {
	archived := &sysTypes.Project{ID: 13, Status: sysTypes.ProjectStatusDeprecated, Config: sysTypes.ProjectConfig{NamespaceID: 44}}
	withProjects(t, activeProject, archived)

	for _, name := range []string{"compose_record_create", "compose_record_update", "compose_record_delete", "compose_record_undelete"} {
		h, got := stubVariant(t, hmcp.RiskWrite, nsProps(), []string{"namespace"}, dataSrc(name), nil)
		_, err := callVariant(h, map[string]any{"projectID": "12"})
		require.NoError(t, err, name)
		assert.True(t, got.called, name)
		assert.Equal(t, "43", got.args["namespace"], name)

		_, err = callVariant(h, map[string]any{"projectID": "13"})
		require.ErrorContains(t, err, "retired version", name)
	}

	reg := &handlerRegistrar{}
	ProjectBuildHandler(reg, nil)
	assert.Contains(t, reg.tools["system_project_record_create"].tool.Description, dataNote)
	assert.NotContains(t, reg.tools["system_project_module_create"].tool.Description, dataNote)
}

func TestProjectBuildRefusesADeletedProject(t *testing.T) {
	gone := time.Now()
	deleted := &sysTypes.Project{ID: 14, Status: sysTypes.ProjectStatusDraft, DeletedAt: &gone, Meta: sysTypes.ProjectMeta{Short: "Gone"}}
	withProjects(t, deleted)

	for _, risk := range []hmcp.Risk{hmcp.RiskRead, hmcp.RiskWrite} {
		h, got := stubVariant(t, risk, nsProps(), []string{"namespace"}, src("compose_module_create"), nil)
		_, err := callVariant(h, map[string]any{"projectID": "14"})
		require.ErrorContains(t, err, "was deleted on", string(risk))
		assert.False(t, got.called)
	}
}

func TestProjectBuildNamesTheProjectTools(t *testing.T) {
	reg := &handlerRegistrar{}
	ProjectBuildHandler(reg, nil)

	sources := map[string]bool{"compose_namespace_lookup": true, "system_user_lookup": true}
	for _, k := range projectBuildKinds {
		for _, s := range k.sources {
			sources[s.name] = true
		}
	}
	for name, v := range reg.tools {
		if !strings.HasPrefix(name, "system_project_") {
			continue
		}
		for src := range sources {
			assert.NotRegexp(t, `\b`+src+`\b`, v.tool.Description, "%s names %s", name, src)
		}
	}

	r := projectToolNames()
	assert.Equal(t, "system_project_taq_executions, then system_project_taq_exec",
		r.Replace("automation_taq_executions, then automation_taq_exec"), "the longer name wins")

	err := toolkit.WithCode(errors.New("restore it with system_agent_undelete"), toolkit.CodeNotFound, "see compose_module_lookup")
	res, got := projectNamedResult(nil, err)
	assert.Nil(t, res)
	assert.EqualError(t, got, "restore it with system_project_agent_undelete")
	var coded toolkit.Coded
	require.ErrorAs(t, got, &coded)
	assert.Equal(t, toolkit.CodeNotFound, coded.ToolErrorCode())
	assert.Equal(t, "see system_project_module_lookup", coded.ToolErrorNext())

	res, _ = projectNamedResult(mcp.NewToolResultText(`{"note":"run automation_taq_exec","access":{"tools":[{"name":"compose_record_lookup"}]}}`), nil)
	text := res.Content[0].(mcp.TextContent).Text
	assert.Contains(t, text, "run system_project_taq_exec")
	assert.Contains(t, text, `"name":"compose_record_lookup"`, "data is left alone")

	res, _ = projectNamedResult(mcp.NewToolResultText("agent 5 deleted; system_agent_undelete restores it"), nil)
	assert.Equal(t, "agent 5 deleted; system_project_agent_undelete restores it", res.Content[0].(mcp.TextContent).Text)
}

// TL;DR: a record tool finds its project without the permission to read the
// project; every other project tool needs it.
// Example: an applicant asked the grants help agent when the round closes;
// the agent's record lookup ran as the applicant, who may read funding rounds
// but not the project, and every call failed with "no project".
func TestProjectBuildRecordToolsNeedNoProjectRead(t *testing.T) {
	orig, origRecords := fetchProject, fetchRecordsProject
	t.Cleanup(func() { fetchProject, fetchRecordsProject = orig, origRecords })
	fetchProject = func(context.Context, uint64) (*sysTypes.Project, error) {
		return nil, errors.New("not allowed to read this project")
	}
	fetchRecordsProject = func(_ context.Context, id uint64) (*sysTypes.Project, error) {
		return activeProject, nil
	}

	h, got := stubVariant(t, hmcp.RiskRead, nsProps(), []string{"namespace"}, recordSrc("compose_record_lookup"), nil)
	_, err := callVariant(h, map[string]any{"projectID": "12"})
	require.NoError(t, err)
	assert.Equal(t, "43", got.args["namespace"])

	h, got = stubVariant(t, hmcp.RiskRead, nsProps(), []string{"namespace"}, src("compose_module_lookup"), nil)
	_, err = callVariant(h, map[string]any{"projectID": "12"})
	require.ErrorContains(t, err, "not allowed to read this project")
	assert.False(t, got.called)
}

// Example: a support agent with the right to run the triage agent and the
// classify TAQ, but not to read the project, runs both on the live version.
func TestProjectBuildRunsOnTheLiveVersionWithoutProjectRead(t *testing.T) {
	retired := &sysTypes.Project{ID: 13, Status: sysTypes.ProjectStatusDeprecated, Config: sysTypes.ProjectConfig{NamespaceID: 44}}
	orig, origRecords := fetchProject, fetchRecordsProject
	t.Cleanup(func() { fetchProject, fetchRecordsProject = orig, origRecords })
	fetchProject = func(context.Context, uint64) (*sysTypes.Project, error) {
		return nil, errors.New("not allowed to read this project")
	}
	fetchRecordsProject = func(_ context.Context, id uint64) (*sysTypes.Project, error) {
		for _, p := range []*sysTypes.Project{draftProject, activeProject, retired} {
			if p.ID == id {
				return p, nil
			}
		}
		return nil, errors.New("project not found")
	}
	refs := ownedRefs(nil, map[uint64]owned{5: {5, 11}, 6: {6, 12}, 7: {7, 13}})

	for _, name := range []string{"system_agent_exec", "automation_taq_exec", "automation_workflow_exec"} {
		h, got := stubVariant(t, hmcp.RiskWrite, agentProps(), []string{"agent"}, runSrc(name, "agent"), refs)
		for _, c := range []struct{ project, agent string }{{"11", "5"}, {"12", "6"}} {
			got.called = false
			_, err := callVariant(h, map[string]any{"projectID": c.project, "agent": c.agent})
			require.NoError(t, err, "%s on project %s", name, c.project)
			assert.True(t, got.called, name)
		}

		got.called = false
		_, err := callVariant(h, map[string]any{"projectID": "13", "agent": "7"})
		require.ErrorContains(t, err, "retired version", name)
		assert.False(t, got.called, name)
	}

	reg := &handlerRegistrar{}
	ProjectBuildHandler(reg, nil)
	for _, name := range []string{"system_project_agent_exec", "system_project_taq_exec", "system_project_workflow_exec"} {
		assert.Equal(t, runProjectID, reg.tools[name].tool.InputSchema.Properties["projectID"].(map[string]any)["description"], name)
	}
}

func TestProjectBuildGivesProjectRolesToGroupsOnly(t *testing.T) {
	withProjects(t, activeProject)
	reg := &handlerRegistrar{}
	ProjectBuildHandler(reg, nil)

	add := reg.tools["system_project_role_member_add"]
	assert.NotContains(t, add.tool.InputSchema.Properties, "user", "a person is never given a project role directly")
	assert.Contains(t, add.tool.InputSchema.Properties, "userGroup")
	assert.Contains(t, add.tool.Description, roleMemberAddNote)

	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{"projectID": "12", "role": "end_user", "user": "7"}
	_, err := add.handler(context.Background(), req)
	require.ErrorContains(t, err, `"user"`)

	// Taking a role from a person still works, so a grant given before can be cleared.
	assert.Contains(t, reg.tools["system_project_role_member_remove"].tool.InputSchema.Properties, "user")

	for _, k := range projectBuildKinds {
		for _, s := range k.sources {
			if slices.Contains(s.refs, "userGroup") && s.refs[0] != "userGroup" {
				assert.NotNil(t, k.byRef["userGroup"], "%s checks the group is the project's", s.name)
			}
		}
	}
}

func TestProjectBuildChecksAGroupGivenARoleIsTheProjects(t *testing.T) {
	withProjects(t, activeProject)
	roles := ownedRefs(map[string]owned{"end_user": {id: 5, projectID: 12}}, nil)
	groups := ownedRefs(map[string]owned{"crew": {id: 8, projectID: 12}}, map[uint64]owned{8: {8, 12}, 9: {9, 99}})
	props := map[string]any{"role": map[string]any{"type": "string"}, "userGroup": map[string]any{"type": "string"}}

	source := mcp.NewTool("system_role_member_add", mcp.WithDescription("Stub a thing for the test. More."), hmcp.WithRisk(hmcp.RiskWrite))
	source.InputSchema.Properties = props
	got := &seen{}
	c := capturedTool{tool: source, handler: func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		got.called = true
		got.args = req.Params.Arguments.(map[string]any)
		return mcp.NewToolResultText("ok"), nil
	}}
	k := buildKind{resolve: roles, byRef: map[string]buildRef{"userGroup": groups}}
	h := projectBuildHandler(projectBuildTool(source, true), c, chainSrc("system_role_member_add", "role", "userGroup"), k)

	_, err := callVariant(h, map[string]any{"projectID": "12", "role": "end_user", "userGroup": "9"})
	require.ErrorContains(t, err, "does not belong to project 12")
	assert.False(t, got.called, "another project's group is refused")

	_, err = callVariant(h, map[string]any{"projectID": "12", "role": "end_user", "userGroup": "crew"})
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"role": "5", "userGroup": "8"}, got.args)
}

func TestProjectBuildRegistersTheProjectsUserGroupTools(t *testing.T) {
	reg := &handlerRegistrar{}
	ProjectBuildHandler(reg, nil)

	for _, name := range []string{
		"system_project_user_group_create", "system_project_user_group_update",
		"system_project_user_group_delete", "system_project_user_group_undelete",
		"system_project_user_group_member_add",
	} {
		v, ok := reg.tools[name]
		require.True(t, ok, name)
		assert.Contains(t, v.tool.Description, userGroupChainNote, name)
		assert.NotContains(t, v.tool.Description, chainWideNote, "%s speaks of groups, not role holders", name)
	}
	for _, name := range []string{"system_project_user_group_lookup", "system_project_user_group_member_list"} {
		assert.Contains(t, reg.tools, name)
	}
	assert.Contains(t, reg.tools["system_project_user_group_create"].tool.Description, userGroupCreateNote)
}

func TestProjectBuildMakesAUserGroupOnAnyVersion(t *testing.T) {
	withProjects(t, activeProject)
	h, got := stubVariant(t, hmcp.RiskWrite, map[string]any{"handle": map[string]any{"type": "string"}}, []string{"handle"},
		chainSrc("system_user_group_create"), ownedRefs(nil, nil))

	_, err := callVariant(h, map[string]any{"projectID": "12", "handle": "crew"})
	require.NoError(t, err, "a project's groups are shared by every version")
	assert.Equal(t, uint64(12), got.project, "the group handler stamps the project it finds on the context")
}

func TestProjectBuildLinksToTheProjectsScreen(t *testing.T) {
	withProjects(t, draftProject)
	source := mcp.NewTool("system_role_create", mcp.WithDescription("Stub a thing for the test. More."), hmcp.WithRisk(hmcp.RiskWrite))
	source.InputSchema.Properties = map[string]any{"handle": map[string]any{"type": "string"}}
	c := capturedTool{tool: source, handler: func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return toolkit.JSONResultWith(map[string]string{"roleID": "5"}, map[string]string{"url": "http://x/admin/system/roles/5"})
	}}
	call := func(link *consoleLink) map[string]any {
		k := buildKind{resolve: ownedRefs(nil, nil), link: link}
		res, err := callVariant(projectBuildHandler(projectBuildTool(source, true), c, src("system_role_create"), k), map[string]any{"projectID": "11", "handle": "x"})
		require.NoError(t, err)
		var out map[string]any
		require.NoError(t, json.Unmarshal([]byte(res.Content[0].(mcp.TextContent).Text), &out))
		return out
	}

	assert.Equal(t, weburl.ProjectStage(11, "build")+"/roles?panel=5", call(panelLink("build/roles", "roleID"))["url"], "opens the item in the project")
	assert.Equal(t, weburl.ProjectStage(11, "build")+"/agents", call(sectionLink("build/agents"))["url"], "a screen that opens no item by link")
	assert.Equal(t, "http://x/admin/system/roles/5", call(nil)["url"], "a kind with no project screen keeps the source's link")
}

func TestProjectBuildKindsWithAProjectScreenLinkThere(t *testing.T) {
	want := map[string]string{
		"system_role_create": "build/roles", "system_user_group_create": "build/userGroups",
		"system_application_create": "build/customApp", "compose_module_create": "build/dataLayer",
		"compose_page_create": "build/pages", "system_agent_create": "build/agents",
		"system_chatbot_create": "build/chatbots", "automation_workflow_create": "build/automations",
	}
	for _, k := range projectBuildKinds {
		for _, s := range k.sources {
			if section, ok := want[s.name]; ok {
				require.NotNil(t, k.link, s.name)
				assert.Equal(t, section, k.link.section, s.name)
				delete(want, s.name)
			}
		}
	}
	assert.Empty(t, want)
}

// A project's record update previews as the source does, through the same
// project checks; its record delete, which has no preview, is never called for
// one.
func TestProjectBuildRecordUpdatePreviewsLikeItsSource(t *testing.T) {
	withProjects(t)
	reg := hmcp.NewRegistry()
	ProjectBuildHandler(reg, nil)

	args := map[string]any{"projectID": "99", "module": "1", "recordID": "2", "values": `{"stage":"won"}`}

	got, err := reg.Preview(context.Background(), "system_project_record_update", args)
	assert.Nil(t, got)
	require.ErrorContains(t, err, "project not found", "the variant ran for the preview, project checks first")

	got, err = reg.Preview(context.Background(), "system_project_record_delete", map[string]any{"projectID": "99", "module": "1", "recordID": "2"})
	require.NoError(t, err)
	assert.Nil(t, got)
}
