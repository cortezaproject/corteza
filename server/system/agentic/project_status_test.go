package agentic

import (
	"context"
	"errors"
	"testing"

	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// withStatusFakes gives the draft project namespace 77, two policies
// (use-conduct and oversight), one sensitive-data entry, one harm scenario and
// no custom framework; the build and manage counters answer from counts, and a
// counter missing from counts fails.
func withStatusFakes(t *testing.T, counts map[string]uint) {
	t.Helper()

	withProjects(t,
		&sysTypes.Project{ID: draftProjectID, Status: sysTypes.ProjectStatusDraft, Config: sysTypes.ProjectConfig{NamespaceID: 77}, Meta: sysTypes.ProjectMeta{Short: "Claims triage"}},
		&sysTypes.Project{ID: activeProjectID, Status: sysTypes.ProjectStatusActive, Config: sysTypes.ProjectConfig{NamespaceID: 78}, Meta: sysTypes.ProjectMeta{Short: "Claims triage"}},
	)

	policies := newFake[sysTypes.ProjectPolicy, sysTypes.ProjectPolicySet, sysTypes.ProjectPolicyFilter](
		func(r *sysTypes.ProjectPolicy) uint64 { return r.ID }, func(r *sysTypes.ProjectPolicy, id uint64) { r.ID = id },
		&sysTypes.ProjectPolicy{ID: 1, Category: "use-conduct"}, &sysTypes.ProjectPolicy{ID: 2, Category: "oversight"})
	data := newFake[sysTypes.ProjectSensitiveData, sysTypes.ProjectSensitiveDataSet, sysTypes.ProjectSensitiveDataFilter](
		func(r *sysTypes.ProjectSensitiveData) uint64 { return r.ID }, func(r *sysTypes.ProjectSensitiveData, id uint64) { r.ID = id },
		&sysTypes.ProjectSensitiveData{ID: 1})
	scenarios := newFake[sysTypes.ProjectFriaScenario, sysTypes.ProjectFriaScenarioSet, sysTypes.ProjectFriaScenarioFilter](
		func(r *sysTypes.ProjectFriaScenario) uint64 { return r.ID }, func(r *sysTypes.ProjectFriaScenario, id uint64) { r.ID = id },
		&sysTypes.ProjectFriaScenario{ID: 1, Meta: sysTypes.ProjectFriaScenarioMeta{Kind: "harm"}})
	frameworks := newFake[sysTypes.ProjectRiskFramework, sysTypes.ProjectRiskFrameworkSet, sysTypes.ProjectRiskFrameworkFilter](
		func(r *sysTypes.ProjectRiskFramework) uint64 { return r.ID }, func(r *sysTypes.ProjectRiskFramework, id uint64) { r.ID = id })
	register := newFake[sysTypes.ProjectKnowledgeRegister, sysTypes.ProjectKnowledgeRegisterSet, sysTypes.ProjectKnowledgeRegisterFilter](
		func(r *sysTypes.ProjectKnowledgeRegister) uint64 { return r.ID }, func(r *sysTypes.ProjectKnowledgeRegister, id uint64) { r.ID = id },
		&sysTypes.ProjectKnowledgeRegister{ID: 1})
	enforcements := fakeEnforcementRecords{fakeRecords: newFake[sysTypes.ProjectRuntimeEnforcement, sysTypes.ProjectRuntimeEnforcementSet, sysTypes.ProjectRuntimeEnforcementFilter](
		func(r *sysTypes.ProjectRuntimeEnforcement) uint64 { return r.ID }, func(r *sysTypes.ProjectRuntimeEnforcement, id uint64) { r.ID = id },
		&sysTypes.ProjectRuntimeEnforcement{ID: 1}, &sysTypes.ProjectRuntimeEnforcement{ID: 2})}

	rules := fakeMonitoringRecords{fakeRecords: newFake[sysTypes.ProjectMonitoringRule, sysTypes.ProjectMonitoringRuleSet, sysTypes.ProjectMonitoringRuleFilter](
		func(r *sysTypes.ProjectMonitoringRule) uint64 { return r.ID }, func(r *sysTypes.ProjectMonitoringRule, id uint64) { r.ID = id },
		&sysTypes.ProjectMonitoringRule{ID: 1}, &sysTypes.ProjectMonitoringRule{ID: 2}, &sysTypes.ProjectMonitoringRule{ID: 3})}
	origP, origD, origS, origF, origK, origE, origM, origC, origR, origG := policyService, sensitiveDataService, riskScenarioService, riskFrameworkService, knowledgeRegisterService, runtimeEnforcementService, monitoringRuleService, statusCounts, statusReads, projectGates
	t.Cleanup(func() {
		policyService, sensitiveDataService, riskScenarioService, riskFrameworkService, knowledgeRegisterService, runtimeEnforcementService, monitoringRuleService, statusCounts, statusReads, projectGates = origP, origD, origS, origF, origK, origE, origM, origC, origR, origG
	})
	projectGates = func(context.Context, uint64) (*sysTypes.ProjectGateView, error) {
		return nil, sysService.ProjectErrNotAllowedToRead()
	}
	reads := func(context.Context, uint64, ...string) bool { return true }
	statusReads.section, statusReads.chain = reads, reads
	policyService = func() sysService.ProjectPolicyService { return policies }
	sensitiveDataService = func() sysService.ProjectSensitiveDataService { return data }
	knowledgeRegisterService = func() sysService.ProjectKnowledgeRegisterService { return register }
	runtimeEnforcementService = func() sysService.ProjectRuntimeEnforcementService { return enforcements }
	monitoringRuleService = func() sysService.ProjectMonitoringRuleService { return rules }
	riskScenarioService = func() sysService.ProjectFriaScenarioService { return scenarios }
	riskFrameworkService = func() sysService.ProjectRiskFrameworkService { return frameworks }

	counter := func(key string) func(context.Context, uint64) (uint, error) {
		return func(context.Context, uint64) (uint, error) {
			if n, ok := counts[key]; ok {
				return n, nil
			}
			return 0, errors.New("not allowed to search " + key)
		}
	}
	statusCounts.members = counter("members")
	statusCounts.modules = counter("modules")
	statusCounts.pages = counter("pages")
	statusCounts.charts = counter("charts")
	statusCounts.automations = counter("automations")
	statusCounts.workflows = counter("workflows")
	statusCounts.agents = counter("agents")
	statusCounts.chatbots = counter("chatbots")
	statusCounts.customApps = counter("customApps")
	statusCounts.knowledgeBases = counter("knowledgeBases")
	statusCounts.endUserRoles = counter("endUserRoles")
	statusCounts.endUsers = counter("endUsers")
	statusCounts.aiSystems = counter("aiSystems")
	statusCounts.open = func(_ context.Context, _ uint64, category string) (uint, error) {
		return counts["open:"+category], nil
	}
}

func stageByKey(t *testing.T, out map[string]any, key string) map[string]any {
	t.Helper()
	for _, s := range out["stages"].([]any) {
		if st := s.(map[string]any); st["stage"] == key {
			return st
		}
	}
	t.Fatalf("no stage %q", key)
	return nil
}

func TestProjectStatus(t *testing.T) {
	withStatusFakes(t, map[string]uint{
		"members": 2, "modules": 0, "pages": 2, "charts": 1,
		"agents": 1, "chatbots": 0, "endUserRoles": 0, "aiSystems": 0, "workflows": 3,
		"customApps": 2, "knowledgeBases": 1, "endUsers": 0, "open:incident": 2, "open:task": 1,
	})
	reg := projectTools(t)

	out, err := reg.call(t, "system_project_status", map[string]any{"projectID": pid(draftProjectID)})
	require.NoError(t, err)

	var order []string
	for _, s := range out["stages"].([]any) {
		order = append(order, s.(map[string]any)["stage"].(string))
	}
	assert.Equal(t, []string{"setup", "context", "build", "govern", "manage", "comply"}, order)

	project := out["project"].(map[string]any)
	assert.Equal(t, true, project["draft"])
	assert.Equal(t, "77", project["namespaceID"])

	ctxStage := stageByKey(t, out, "context")
	assert.Equal(t, "Policies and Risk", ctxStage["label"])
	assert.Contains(t, ctxStage["url"], "/projects/1/context")
	assert.Equal(t, map[string]any{
		"policies": 2.0, "sensitiveData": 1.0, "customRiskFrameworks": 0.0,
		"riskScenarios": 1.0, "harmScenarios": 1.0, "benefitScenarios": 0.0,
	}, ctxStage["items"])
	assert.Equal(t, []any{"No benefit scenario yet"}, ctxStage["missing"],
		"a policy category with no policy is optional once one policy exists: categories that do not apply are dropped")
	require.Len(t, ctxStage["optional"], 4)
	assert.Contains(t, ctxStage["optional"].([]any)[0], `category "data", only if it applies`)

	build := stageByKey(t, out, "build")
	assert.Equal(t, []any{"No module built", "No end-user role"}, build["missing"], "pages exist, modules and end-user roles do not")
	assert.Contains(t, build["next"], "system_project_module_create")
	assert.Equal(t, 1.0, build["items"].(map[string]any)["knowledgeBases"])
	assert.Equal(t, 0.0, build["items"].(map[string]any)["endUsers"])
	assert.NotContains(t, build, "notLinked")
	assert.Equal(t, 3.0, build["items"].(map[string]any)["workflows"])
	assert.Equal(t, 2.0, build["items"].(map[string]any)["customApps"], "the version's custom apps are counted")
	assert.Contains(t, build["unreadable"], "automations", "a count that cannot be read is reported, not zeroed")
	assert.NotContains(t, build["items"], "automations")
	assert.Equal(t, 1.0, build["items"].(map[string]any)["agents"])

	assert.Equal(t, []any{
		"No AI system registered",
		"1 harm scenario has no active monitoring rule",
		"2 runtime enforcements have no active monitoring rule watching them",
	}, stageByKey(t, out, "govern")["missing"], "the fakes' rules have no scenario and no steps")
	assert.Equal(t, 1.0, stageByKey(t, out, "govern")["items"].(map[string]any)["knowledgeRegister"])
	assert.Equal(t, 2.0, stageByKey(t, out, "govern")["items"].(map[string]any)["runtimeEnforcements"])
	assert.Equal(t, 3.0, stageByKey(t, out, "govern")["items"].(map[string]any)["monitoringRules"])

	manage := stageByKey(t, out, "manage")
	assert.Equal(t, 2.0, manage["items"].(map[string]any)["incidents"])
	assert.Equal(t, 1.0, manage["items"].(map[string]any)["tasks"])
	assert.Contains(t, manage["next"], "3 open items")

	comply := stageByKey(t, out, "comply")
	assert.Equal(t, false, comply["available"])
	assert.NotContains(t, comply, "items", "nothing stored is not the same as zero")

	assert.Equal(t,
		`Policies and Risk: write a benefit scenario with system_project_risk_scenario_create, kind "benefit"`,
		out["next"])
}

func TestProjectStatusOfAPublishedRevision(t *testing.T) {
	withStatusFakes(t, map[string]uint{"members": 1, "modules": 3, "pages": 4, "charts": 0,
		"automations": 0, "agents": 0, "chatbots": 0, "endUserRoles": 1, "endUsers": 2, "knowledgeBases": 0, "aiSystems": 1})
	reg := projectTools(t)

	out, err := reg.call(t, "system_project_status", map[string]any{"projectID": pid(activeProjectID)})
	require.NoError(t, err)

	assert.Equal(t, false, out["project"].(map[string]any)["draft"])
	assert.Contains(t, out["next"], "is active and read-only")
	assert.Empty(t, stageByKey(t, out, "build")["missing"])
}

// A register the caller's project roles hide is reported restricted: it is
// neither counted nor a gap.
func TestProjectStatusOfHiddenSections(t *testing.T) {
	withStatusFakes(t, map[string]uint{"members": 1, "aiSystems": 0, "open:incident": 2, "open:task": 1, "knowledgeBases": 1})
	hidden := map[string]bool{
		"context.policies": true, "govern.aiSystems": true, "manage.incidents": true,
		"build.agents": true, "build.roles": true, "build.users": true, "build.permissions": true,
	}
	reads := func(areas ...string) bool {
		for _, a := range areas {
			if !hidden[a] {
				return true
			}
		}
		return false
	}
	statusReads.section = func(_ context.Context, _ uint64, areas ...string) bool { return reads(areas...) }
	statusReads.chain = statusReads.section
	reg := projectTools(t)

	out, err := reg.call(t, "system_project_status", map[string]any{"projectID": pid(draftProjectID)})
	require.NoError(t, err)

	ctxStage := stageByKey(t, out, "context")
	assert.Equal(t, "restricted for your project role", ctxStage["unreadable"].(map[string]any)["policies"])
	assert.NotContains(t, ctxStage["items"], "policies")
	assert.NotContains(t, ctxStage["missing"], "No policy yet")
	assert.Equal(t, 1.0, ctxStage["items"].(map[string]any)["sensitiveData"], "what the roles show is still counted")

	govern := stageByKey(t, out, "govern")
	assert.Contains(t, govern["unreadable"], "aiSystems")
	assert.NotContains(t, govern["missing"], "No AI system registered", "a hidden register is not an empty one")

	manage := stageByKey(t, out, "manage")
	assert.Contains(t, manage["unreadable"], "incidents")
	assert.Contains(t, manage["next"], "1 open items", "hidden work items are not counted")

	build := stageByKey(t, out, "build")
	assert.Contains(t, build["unreadable"], "agents")
	assert.Contains(t, build["unreadable"], "endUserRoles")
	assert.Contains(t, build["unreadable"], "endUsers")
	assert.NotContains(t, build["missing"], "No end-user role", "a hidden register is not an empty one")
	assert.Contains(t, build["items"], "knowledgeBases", "Govern's Knowledge Bases still shows them")
}

func TestProjectStatusNeedsAProject(t *testing.T) {
	withStatusFakes(t, nil)
	reg := projectTools(t)

	_, err := reg.call(t, "system_project_status", map[string]any{})
	require.Error(t, err)

	_, err = reg.call(t, "system_project_status", map[string]any{"projectID": "99"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "project lookup failed")
}

func TestProjectStatusGates(t *testing.T) {
	withStatusFakes(t, map[string]uint{"members": 2})
	projectGates = func(context.Context, uint64) (*sysTypes.ProjectGateView, error) {
		return &sysTypes.ProjectGateView{Gates: []*sysTypes.ProjectGate{
			{Key: "setup", Stage: "setup", State: sysTypes.GateStateSigned},
			{Key: "build", Stage: "build", State: sysTypes.GateStateLapsed},
			{Key: "build.dataLayer", Stage: "build", Section: "dataLayer", State: sysTypes.GateStateAwaiting},
			{Key: "comply", Stage: "comply", State: sysTypes.GateStateNotRequested},
		}}, nil
	}
	reg := projectTools(t)

	out, err := reg.call(t, "system_project_status", map[string]any{"projectID": pid(draftProjectID)})
	require.NoError(t, err)

	assert.Equal(t, map[string]any{"ready": false, "signed": 1.0, "total": 4.0}, out["gates"])
	assert.Equal(t, "signed", stageByKey(t, out, "setup")["gate"])
	assert.Equal(t, "lapsed", stageByKey(t, out, "build")["gate"])
	assert.Equal(t, []any{map[string]any{"section": "dataLayer", "state": "awaiting"}}, stageByKey(t, out, "build")["sectionGates"])
	assert.Equal(t, "not-requested", stageByKey(t, out, "comply")["gate"], "comply has a gate though nothing is counted for it")
	assert.NotContains(t, stageByKey(t, out, "context"), "gate", "a stage without a gate reports none")

	project := out["project"].(map[string]any)
	assert.Equal(t, 1.0, project["version"], "revision 0 is version 1, as the console numbers it")
}

func TestProjectStatusGatesUnreadable(t *testing.T) {
	withStatusFakes(t, map[string]uint{"members": 2})
	reg := projectTools(t)

	out, err := reg.call(t, "system_project_status", map[string]any{"projectID": pid(draftProjectID)})
	require.NoError(t, err, "gates the caller may not read leave the status intact")
	assert.NotContains(t, out, "gates")
	for _, s := range out["stages"].([]any) {
		assert.NotContains(t, s.(map[string]any), "gate")
	}
}

func TestProjectStatusView(t *testing.T) {
	withStatusFakes(t, map[string]uint{"members": 2})
	reg := projectTools(t)

	assert.Equal(t, uiProjectStatus, hmcp.UIOf(reg.tools["system_project_status"]))

	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{"projectID": pid(draftProjectID)}
	res, err := reg.handlers["system_project_status"](context.Background(), req)
	require.NoError(t, err)
	require.NotNil(t, res.Meta)
	assert.NotNil(t, res.Meta.AdditionalFields[hmcp.MetaViewData], "a status result carries view data, so the chat draws it")
}

// A model that sees only the lookup in full answers "what is the status of
// project X" from the lookup's revision 'status' unless the lookup sends it on.
func TestProjectLookupSendsAStatusQuestionToTheStatusTool(t *testing.T) {
	reg := &handlerRegistrar{}
	ProjectHandler(reg)

	lookup := reg.tools["system_project_lookup"].tool.Description
	assert.Contains(t, lookup, "then call system_project_status")
	assert.Contains(t, reg.tools["system_project_status"].tool.Description, "asks for the status or progress of a project")
}
