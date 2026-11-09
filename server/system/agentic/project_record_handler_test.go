package agentic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	draftProjectID  uint64 = 1
	activeProjectID uint64 = 2
	otherProjectID  uint64 = 3
)

// callRegistrar keeps each handler so a test can call a tool by name.
type callRegistrar struct {
	handlers map[string]server.ToolHandlerFunc
	tools    map[string]mcp.Tool
}

func (r *callRegistrar) RegisterTool(tool mcp.Tool, _ string, h server.ToolHandlerFunc, _ ...hmcp.RegisterOption) {
	r.handlers[tool.Name] = h
	r.tools[tool.Name] = tool
}

func projectTools(t *testing.T) *callRegistrar {
	t.Helper()
	reg := &callRegistrar{handlers: map[string]server.ToolHandlerFunc{}, tools: map[string]mcp.Tool{}}
	ProjectHandler(reg)
	return reg
}

func (r *callRegistrar) call(t *testing.T, name string, args map[string]any) (map[string]any, error) {
	t.Helper()
	return r.callIn(context.Background(), t, name, args)
}

// callIn calls a tool with ctx, for a caller of its own.
func (r *callRegistrar) callIn(ctx context.Context, t *testing.T, name string, args map[string]any) (map[string]any, error) {
	t.Helper()
	h, ok := r.handlers[name]
	require.True(t, ok, "no tool %q", name)

	req := mcp.CallToolRequest{}
	req.Params.Arguments = args
	res, err := h(ctx, req)
	if err != nil {
		return nil, err
	}

	text, ok := mcp.AsTextContent(res.Content[0])
	require.True(t, ok)

	out := map[string]any{}
	if json.Unmarshal([]byte(text.Text), &out) != nil {
		out["text"] = text.Text
	}
	return out, nil
}

// fakeRecords stands in for one project record service.
type fakeRecords[T any, S ~[]*T, F any] struct {
	rows    map[uint64]*T
	idOf    func(*T) uint64
	setID   func(*T, uint64)
	created []*T
	updated []*T
	deleted []uint64
	nextID  uint64
}

func newFake[T any, S ~[]*T, F any](idOf func(*T) uint64, setID func(*T, uint64), rows ...*T) *fakeRecords[T, S, F] {
	f := &fakeRecords[T, S, F]{rows: map[uint64]*T{}, idOf: idOf, setID: setID, nextID: 1000}
	for _, r := range rows {
		f.rows[idOf(r)] = r
	}
	return f
}

func (f *fakeRecords[T, S, F]) writes() int { return len(f.created) + len(f.updated) + len(f.deleted) }

func (f *fakeRecords[T, S, F]) FindByID(_ context.Context, id uint64) (*T, error) {
	if r, ok := f.rows[id]; ok {
		return r, nil
	}
	return nil, sysService.ProjectPolicyErrInvalidID().Wrap(sysService.ProjectPolicyErrNotFound())
}

func (f *fakeRecords[T, S, F]) Search(_ context.Context, flt F) (S, F, error) {
	var out S
	for _, r := range f.rows {
		out = append(out, r)
	}
	return out, flt, nil
}

func (f *fakeRecords[T, S, F]) Create(_ context.Context, r *T) (*T, error) {
	f.nextID++
	f.setID(r, f.nextID)
	f.rows[f.nextID] = r
	f.created = append(f.created, r)
	return r, nil
}

func (f *fakeRecords[T, S, F]) Update(_ context.Context, r *T) (*T, error) {
	f.rows[f.idOf(r)] = r
	f.updated = append(f.updated, r)
	return r, nil
}

func (f *fakeRecords[T, S, F]) DeleteByID(_ context.Context, id uint64) error {
	f.deleted = append(f.deleted, id)
	return nil
}

type recordFakes struct {
	policies   *fakeRecords[sysTypes.ProjectPolicy, sysTypes.ProjectPolicySet, sysTypes.ProjectPolicyFilter]
	data       *fakeRecords[sysTypes.ProjectSensitiveData, sysTypes.ProjectSensitiveDataSet, sysTypes.ProjectSensitiveDataFilter]
	scenarios  *fakeRecords[sysTypes.ProjectFriaScenario, sysTypes.ProjectFriaScenarioSet, sysTypes.ProjectFriaScenarioFilter]
	frameworks *fakeRecords[sysTypes.ProjectRiskFramework, sysTypes.ProjectRiskFrameworkSet, sysTypes.ProjectRiskFrameworkFilter]
	register   *fakeRecords[sysTypes.ProjectKnowledgeRegister, sysTypes.ProjectKnowledgeRegisterSet, sysTypes.ProjectKnowledgeRegisterFilter]
	dpias      *fakeRecords[sysTypes.ProjectDpia, sysTypes.ProjectDpiaSet, sysTypes.ProjectDpiaFilter]
	enforce    fakeEnforcementRecords
	monitor    fakeMonitoringRecords
	aiSystems  fakeAiSystemRecords
}

// fakeAiSystemRecords adds the entries the AI system service keeps per
// system, and refuses an entry of a kind it does not take.
type fakeAiSystemRecords struct {
	*fakeRecords[sysTypes.ProjectAiSystem, sysTypes.ProjectAiSystemSet, sysTypes.ProjectAiSystemFilter]
	entries map[uint64][]string
	changes *int
}

func (f fakeAiSystemRecords) MemberList(_ context.Context, id uint64) (out sysTypes.ProjectAiSystemEntrySet, _ error) {
	for _, ref := range f.entries[id] {
		out = append(out, &sysTypes.ProjectAiSystemEntry{ProjectAiSystemID: id, ResourceRef: ref})
	}
	return
}

func (f fakeAiSystemRecords) MemberAdd(_ context.Context, id uint64, ref string) error {
	if !strings.HasPrefix(ref, "corteza::") {
		return errors.New("invalid resource reference")
	}
	f.entries[id] = append(f.entries[id], ref)
	*f.changes++
	return nil
}

func (f fakeAiSystemRecords) MemberRemove(_ context.Context, id uint64, ref string) error {
	f.entries[id] = slices.DeleteFunc(f.entries[id], func(r string) bool { return r == ref })
	*f.changes++
	return nil
}

// fakeEnforcementRecords adds the hit counts the enforcement service reports.
type fakeEnforcementRecords struct {
	*fakeRecords[sysTypes.ProjectRuntimeEnforcement, sysTypes.ProjectRuntimeEnforcementSet, sysTypes.ProjectRuntimeEnforcementFilter]
	fires map[uint64]int
}

func (f fakeEnforcementRecords) Fires(context.Context, uint64) (map[uint64]int, error) {
	return f.fires, nil
}

// fakeMonitoringRecords adds the firing counts the monitoring rule service
// reports, and the step targets it finds missing: a runtime enforcement the
// fakes do not hold, or a ref in gone.
type fakeMonitoringRecords struct {
	*fakeRecords[sysTypes.ProjectMonitoringRule, sysTypes.ProjectMonitoringRuleSet, sysTypes.ProjectMonitoringRuleFilter]
	fires   map[uint64]int
	gone    map[string]bool
	enforce fakeEnforcementRecords
	firings map[uint64]sysTypes.ProjectMonitoringRuleFiringSet
}

func (f fakeMonitoringRecords) Fires(context.Context, uint64) (map[uint64]int, error) {
	return f.fires, nil
}

func (f fakeMonitoringRecords) Firings(_ context.Context, ruleID uint64, _ uint) (sysTypes.ProjectMonitoringRuleFiringSet, error) {
	return f.firings[ruleID], nil
}

func (f fakeMonitoringRecords) Evidence(_ context.Context, ruleID, firingID uint64, opt sysService.MonitoringEvidenceOptions) (*sysService.MonitoringEvidence, error) {
	for _, fr := range f.firings[ruleID] {
		if fr.ID == firingID {
			ev := &sysService.MonitoringEvidence{Firing: fr, Minutes: opt.Around, Actors: map[string]string{}}
			if opt.Related > 0 {
				ev.Related = &sysService.MonitoringRelated{Minutes: opt.Related, Scope: opt.Scope}
			}
			return ev, nil
		}
	}
	return nil, fmt.Errorf("monitoring rule firing not found")
}

func (f fakeMonitoringRecords) MissingTargets(_ context.Context, _ uint64, rules sysTypes.ProjectMonitoringRuleSet) (map[uint64][]int, error) {
	held := map[string]bool{}
	if f.enforce.fakeRecords != nil {
		for _, e := range f.enforce.rows {
			held[e.RbacResource()] = true
		}
	}
	out := map[uint64][]int{}
	for _, r := range rules {
		for i, st := range r.Meta.Steps {
			enforcement := strings.HasPrefix(st.Target, sysTypes.ProjectRuntimeEnforcementResourceType+"/")
			if f.gone[st.Target] || (enforcement && !held[st.Target]) {
				out[r.ID] = append(out[r.ID], i+1)
			}
		}
	}
	return out, nil
}

func (f recordFakes) writes() int {
	return f.policies.writes() + f.data.writes() + f.scenarios.writes() + f.frameworks.writes() + f.register.writes() + f.dpias.writes() + f.enforce.writes() + f.monitor.writes() + f.aiSystems.writes() + *f.aiSystems.changes
}

// withRecordFakes swaps every record service for an in-memory fake holding one
// fully filled record of each kind per project, with IDs 10+projectID (policy),
// 20+ (sensitive data), 30+ (scenario), 40+ (framework), 50+ (knowledge
// register), 60+ (DPIA process), 70+ (runtime enforcement), 80+
// (monitoring rule) and 90+ (AI system, with agent 8 among its entries).
func withRecordFakes(t *testing.T) recordFakes {
	t.Helper()

	withProjects(t,
		&sysTypes.Project{ID: draftProjectID, Status: sysTypes.ProjectStatusDraft, Meta: sysTypes.ProjectMeta{Short: "Claims triage"}},
		&sysTypes.Project{ID: activeProjectID, Status: sysTypes.ProjectStatusActive, Meta: sysTypes.ProjectMeta{Short: "Claims triage"}},
		&sysTypes.Project{ID: otherProjectID, Status: sysTypes.ProjectStatusDraft, Meta: sysTypes.ProjectMeta{Short: "Other"}},
	)

	var (
		pp []*sysTypes.ProjectPolicy
		dd []*sysTypes.ProjectSensitiveData
		ss []*sysTypes.ProjectFriaScenario
		ff []*sysTypes.ProjectRiskFramework
		kk []*sysTypes.ProjectKnowledgeRegister
		da []*sysTypes.ProjectDpia
		re []*sysTypes.ProjectRuntimeEnforcement
		mr []*sysTypes.ProjectMonitoringRule
		as []*sysTypes.ProjectAiSystem
	)
	entries := map[uint64][]string{}
	for _, pid := range []uint64{draftProjectID, activeProjectID, otherProjectID} {
		as = append(as, &sysTypes.ProjectAiSystem{
			ID: 90 + pid, ProjectID: pid, Handle: "triage", RiskClass: sysTypes.AiSystemHigh,
			Meta: sysTypes.ProjectAiSystemMeta{
				Short: "Triage assistant", IntendedPurpose: "Route claims",
				Classification: &sysTypes.ProjectAiSystemClassification{AI: "yes", Excl: "no", Prohib: []string{"none"}, Annex1: "no", Annex3: "5", Profiling: "yes"},
				Oversight:      &sysTypes.ProjectAiSystemOversight{Who: "Claims lead"},
			},
		})
		entries[90+pid] = []string{"corteza::system:agent/8"}
		pp = append(pp, &sysTypes.ProjectPolicy{
			ID: 10 + pid, ProjectID: pid, Title: "AI Acceptable Use", Category: "use-conduct",
			Status: "draft", Kind: "text", Version: "0.1", Body: "1. Purpose", OwnerID: 7,
			Meta: sysTypes.ProjectPolicyMeta{
				Clauses: []string{"Purpose and scope", "Permitted uses"},
				History: []sysTypes.ProjectPolicyHistoryEntry{{Version: "0.1", Note: "First draft"}},
			},
		})
		dd = append(dd, &sysTypes.ProjectSensitiveData{
			ID: 20 + pid, ProjectID: pid, Name: "Claimant contact details", Category: "personal",
			Level: "confidential", Status: "draft",
			Meta: sysTypes.ProjectSensitiveDataMeta{
				Purpose:   "Contacting claimants",
				Locations: []sysTypes.ProjectSensitiveDataLocation{{ID: "a", Kind: "database field"}, {ID: "b", Kind: "prompt"}},
				Controls:  []string{"Encrypted at rest"},
			},
		})
		ss = append(ss, &sysTypes.ProjectFriaScenario{
			ID: 30 + pid, ProjectID: pid, Title: "Wrongful denial", Severity: "high",
			Meta: sysTypes.ProjectFriaScenarioMeta{
				Framework: "rights", Kind: "harm",
				Rights:           []string{"humanDignity"},
				VulnerableGroups: []string{"elderly"},
				HarmVectors:      []string{"automated decision"},
			},
		})
		ff = append(ff, &sysTypes.ProjectRiskFramework{
			ID: 40 + pid, ProjectID: pid, Handle: "cbd", Name: "Convention on Biological Diversity",
			Meta: sysTypes.ProjectRiskFrameworkMeta{
				Chapters: []string{"Conservation"},
				Values:   []sysTypes.ProjectRiskFrameworkValue{{Chapter: "Conservation", Label: "Habitat", Ref: "Art. 8"}},
				Labels:   map[string]string{"valuesTitle": "Protected values"},
			},
		})
		kk = append(kk, &sysTypes.ProjectKnowledgeRegister{
			ID: 50 + pid, ProjectID: pid, Name: "Claims handbook", Status: "approved", IntendedUse: "decision-support",
			Meta: sysTypes.ProjectKnowledgeRegisterMeta{
				ModuleIDs: []string{"7"},
				Languages: []string{"English"},
				Reviews:   []sysTypes.ProjectKnowledgeRegisterReview{{ID: "r1", Title: "Accuracy", Type: "content-accuracy", Status: "open"}},
			},
		})
		re = append(re, &sysTypes.ProjectRuntimeEnforcement{
			ID: 70 + pid, ProjectID: pid, Title: "Personal data in replies", Status: "active", Action: "block", Matching: "stem",
			AiSystemID: 5, ResourceRef: "corteza::system:agent/8",
			Meta: sysTypes.ProjectRuntimeEnforcementMeta{Terms: []string{"date of birth"}},
		})
		mr = append(mr, &sysTypes.ProjectMonitoringRule{
			ID: 80 + pid, ProjectID: pid, Name: "Repeated blocked replies", Status: "active", Pattern: "count", RiskScenarioID: 30 + pid,
			Meta: sysTypes.ProjectMonitoringRuleMeta{WindowN: 10, WindowUnit: "minutes", Count: 3, Steps: []sysTypes.ProjectMonitoringRuleStep{
				{Event: "system:project-runtime-enforcement.trigger", Target: "corteza::system:project-runtime-enforcement/" + idStr(70+pid)},
			}, Actions: []sysTypes.ProjectMonitoringRuleAction{
				{ID: "a1", Type: "incident", Title: "Blocked replies", Priority: "high"},
			}},
		})
		da = append(da, &sysTypes.ProjectDpia{
			ID: 60 + pid, ProjectID: pid, Name: "Claims triage", Basis: "b", Result: sysTypes.DpiaRecommended,
			Meta: sysTypes.ProjectDpiaMeta{
				Purpose:   "Route claims to a handler",
				Subjects:  "Claimants",
				Resources: []string{"corteza::compose:module/7"},
				Classification: &sysTypes.ProjectDpiaClassification{
					PdCats: []string{"identity"}, Mand: []string{"none"}, List: "no", Crit: []string{"5"},
				},
			},
		})
	}

	f := recordFakes{
		policies: newFake[sysTypes.ProjectPolicy, sysTypes.ProjectPolicySet, sysTypes.ProjectPolicyFilter](
			func(r *sysTypes.ProjectPolicy) uint64 { return r.ID }, func(r *sysTypes.ProjectPolicy, id uint64) { r.ID = id }, pp...),
		data: newFake[sysTypes.ProjectSensitiveData, sysTypes.ProjectSensitiveDataSet, sysTypes.ProjectSensitiveDataFilter](
			func(r *sysTypes.ProjectSensitiveData) uint64 { return r.ID }, func(r *sysTypes.ProjectSensitiveData, id uint64) { r.ID = id }, dd...),
		scenarios: newFake[sysTypes.ProjectFriaScenario, sysTypes.ProjectFriaScenarioSet, sysTypes.ProjectFriaScenarioFilter](
			func(r *sysTypes.ProjectFriaScenario) uint64 { return r.ID }, func(r *sysTypes.ProjectFriaScenario, id uint64) { r.ID = id }, ss...),
		frameworks: newFake[sysTypes.ProjectRiskFramework, sysTypes.ProjectRiskFrameworkSet, sysTypes.ProjectRiskFrameworkFilter](
			func(r *sysTypes.ProjectRiskFramework) uint64 { return r.ID }, func(r *sysTypes.ProjectRiskFramework, id uint64) { r.ID = id }, ff...),
		register: newFake[sysTypes.ProjectKnowledgeRegister, sysTypes.ProjectKnowledgeRegisterSet, sysTypes.ProjectKnowledgeRegisterFilter](
			func(r *sysTypes.ProjectKnowledgeRegister) uint64 { return r.ID }, func(r *sysTypes.ProjectKnowledgeRegister, id uint64) { r.ID = id }, kk...),
		dpias: newFake[sysTypes.ProjectDpia, sysTypes.ProjectDpiaSet, sysTypes.ProjectDpiaFilter](
			func(r *sysTypes.ProjectDpia) uint64 { return r.ID }, func(r *sysTypes.ProjectDpia, id uint64) { r.ID = id }, da...),
		enforce: fakeEnforcementRecords{
			fakeRecords: newFake[sysTypes.ProjectRuntimeEnforcement, sysTypes.ProjectRuntimeEnforcementSet, sysTypes.ProjectRuntimeEnforcementFilter](
				func(r *sysTypes.ProjectRuntimeEnforcement) uint64 { return r.ID }, func(r *sysTypes.ProjectRuntimeEnforcement, id uint64) { r.ID = id }, re...),
			fires: map[uint64]int{70 + draftProjectID: 3},
		},
		monitor: fakeMonitoringRecords{
			fakeRecords: newFake[sysTypes.ProjectMonitoringRule, sysTypes.ProjectMonitoringRuleSet, sysTypes.ProjectMonitoringRuleFilter](
				func(r *sysTypes.ProjectMonitoringRule) uint64 { return r.ID }, func(r *sysTypes.ProjectMonitoringRule, id uint64) { r.ID = id }, mr...),
			fires: map[uint64]int{80 + draftProjectID: 2},
			gone:  map[string]bool{},
			firings: map[uint64]sysTypes.ProjectMonitoringRuleFiringSet{80 + draftProjectID: {{
				ID: 85, RuleID: 80 + draftProjectID, FiredAt: time.Date(2026, 10, 22, 9, 0, 0, 0, time.UTC), Events: 3,
				Meta: sysTypes.ProjectMonitoringRuleFiringMeta{Matches: []sysTypes.ProjectMonitoringRuleFiringMatch{{Step: 0, ActionID: 851, Event: "compose:record.delete"}}},
			}}},
		},
		aiSystems: fakeAiSystemRecords{
			fakeRecords: newFake[sysTypes.ProjectAiSystem, sysTypes.ProjectAiSystemSet, sysTypes.ProjectAiSystemFilter](
				func(r *sysTypes.ProjectAiSystem) uint64 { return r.ID }, func(r *sysTypes.ProjectAiSystem, id uint64) { r.ID = id }, as...),
			entries: entries,
			changes: new(int),
		},
	}

	origP, origD, origS, origF, origK, origA, origE, origM, origAI := policyService, sensitiveDataService, riskScenarioService, riskFrameworkService, knowledgeRegisterService, dpiaService, runtimeEnforcementService, monitoringRuleService, aiSystemService
	t.Cleanup(func() {
		policyService, sensitiveDataService, riskScenarioService, riskFrameworkService, knowledgeRegisterService, dpiaService, runtimeEnforcementService, monitoringRuleService, aiSystemService = origP, origD, origS, origF, origK, origA, origE, origM, origAI
	})
	aiSystemService = func() sysService.ProjectAiSystemService { return f.aiSystems }
	f.monitor.enforce = f.enforce
	monitoringRuleService = func() sysService.ProjectMonitoringRuleService { return f.monitor }
	runtimeEnforcementService = func() sysService.ProjectRuntimeEnforcementService { return f.enforce }
	dpiaService = func() sysService.ProjectDpiaService { return f.dpias }
	policyService = func() sysService.ProjectPolicyService { return f.policies }
	sensitiveDataService = func() sysService.ProjectSensitiveDataService { return f.data }
	knowledgeRegisterService = func() sysService.ProjectKnowledgeRegisterService { return f.register }
	riskScenarioService = func() sysService.ProjectFriaScenarioService { return f.scenarios }
	riskFrameworkService = func() sysService.ProjectRiskFrameworkService { return f.frameworks }

	return f
}

func pid(id uint64) string { return idStr(id) }

func TestProjectRecordToolContracts(t *testing.T) {
	reg := projectTools(t)

	required := map[string][]string{
		"system_project_policy_lookup":                {"projectID"},
		"system_project_policy_create":                {"projectID", "title"},
		"system_project_policy_update":                {"projectID", "policyID"},
		"system_project_policy_delete":                {"projectID", "policyID"},
		"system_project_sensitive_data_lookup":        {"projectID"},
		"system_project_sensitive_data_create":        {"projectID", "name"},
		"system_project_sensitive_data_update":        {"projectID", "sensitiveDataID"},
		"system_project_sensitive_data_delete":        {"projectID", "sensitiveDataID"},
		"system_project_knowledge_register_lookup":    {"projectID"},
		"system_project_knowledge_register_create":    {"projectID", "name"},
		"system_project_knowledge_register_update":    {"projectID", "knowledgeRegisterID"},
		"system_project_knowledge_register_delete":    {"projectID", "knowledgeRegisterID"},
		"system_project_risk_scenario_lookup":         {"projectID"},
		"system_project_risk_scenario_create":         {"projectID", "title"},
		"system_project_risk_scenario_update":         {"projectID", "riskScenarioID"},
		"system_project_risk_scenario_delete":         {"projectID", "riskScenarioID"},
		"system_project_risk_framework_lookup":        nil,
		"system_project_ai_system_lookup":             {"projectID"},
		"system_project_ai_system_create":             {"projectID", "name"},
		"system_project_ai_system_update":             {"projectID", "aiSystemID"},
		"system_project_ai_system_delete":             {"projectID", "aiSystemID"},
		"system_project_risk_framework_create":        {"projectID", "handle", "name"},
		"system_project_risk_framework_update":        {"projectID", "riskFrameworkID"},
		"system_project_risk_framework_delete":        {"projectID", "riskFrameworkID"},
		"system_project_dpia_lookup":                  {"projectID"},
		"system_project_dpia_create":                  {"projectID", "name"},
		"system_project_dpia_update":                  {"projectID", "dpiaID"},
		"system_project_dpia_delete":                  {"projectID", "dpiaID"},
		"system_project_runtime_enforcement_lookup":   {"projectID"},
		"system_project_runtime_enforcement_create":   {"projectID", "title"},
		"system_project_runtime_enforcement_update":   {"projectID", "runtimeEnforcementID"},
		"system_project_runtime_enforcement_delete":   {"projectID", "runtimeEnforcementID"},
		"system_project_monitoring_rule_lookup":       {"projectID"},
		"system_project_monitoring_rule_event_lookup": {"projectID"},
		"system_project_monitoring_rule_create":       {"projectID", "name"},
		"system_project_monitoring_rule_update":       {"projectID", "monitoringRuleID"},
		"system_project_monitoring_rule_delete":       {"projectID", "monitoringRuleID"},
		"system_project_member_lookup":                {"projectID"},
		"system_project_member_role_lookup":           {"projectID"},
	}
	for name, want := range required {
		tool, ok := reg.tools[name]
		require.True(t, ok, name)
		assert.ElementsMatch(t, want, tool.InputSchema.Required, name)
	}

	// The skill triggers on these names; a rename would silently detach it.
	for _, name := range []string{"system_project_policy_update", "system_project_risk_framework_create", "system_project_member_lookup"} {
		assert.Contains(t, reg.tools, name)
	}
}

func TestProjectRecordWritesRefuseNonDrafts(t *testing.T) {
	fakes := withRecordFakes(t)
	reg := projectTools(t)

	p := pid(activeProjectID)
	calls := map[string]map[string]any{
		"system_project_policy_create":              {"projectID": p, "title": "X"},
		"system_project_policy_update":              {"projectID": p, "policyID": pid(10 + activeProjectID), "status": "active"},
		"system_project_policy_delete":              {"projectID": p, "policyID": pid(10 + activeProjectID)},
		"system_project_sensitive_data_create":      {"projectID": p, "name": "X"},
		"system_project_sensitive_data_update":      {"projectID": p, "sensitiveDataID": pid(20 + activeProjectID), "status": "active"},
		"system_project_sensitive_data_delete":      {"projectID": p, "sensitiveDataID": pid(20 + activeProjectID)},
		"system_project_knowledge_register_create":  {"projectID": p, "name": "X"},
		"system_project_knowledge_register_update":  {"projectID": p, "knowledgeRegisterID": pid(50 + activeProjectID), "status": "approved"},
		"system_project_knowledge_register_delete":  {"projectID": p, "knowledgeRegisterID": pid(50 + activeProjectID)},
		"system_project_risk_scenario_create":       {"projectID": p, "title": "X"},
		"system_project_risk_scenario_update":       {"projectID": p, "riskScenarioID": pid(30 + activeProjectID), "severity": "low"},
		"system_project_risk_scenario_delete":       {"projectID": p, "riskScenarioID": pid(30 + activeProjectID)},
		"system_project_risk_framework_create":      {"projectID": p, "handle": "x", "name": "X"},
		"system_project_risk_framework_update":      {"projectID": p, "riskFrameworkID": pid(40 + activeProjectID), "name": "Y"},
		"system_project_risk_framework_delete":      {"projectID": p, "riskFrameworkID": pid(40 + activeProjectID)},
		"system_project_dpia_create":                {"projectID": p, "name": "X"},
		"system_project_dpia_update":                {"projectID": p, "dpiaID": pid(60 + activeProjectID), "basis": "a"},
		"system_project_dpia_delete":                {"projectID": p, "dpiaID": pid(60 + activeProjectID)},
		"system_project_runtime_enforcement_create": {"projectID": p, "title": "X"},
		"system_project_runtime_enforcement_update": {"projectID": p, "runtimeEnforcementID": pid(70 + activeProjectID), "status": "paused"},
		"system_project_runtime_enforcement_delete": {"projectID": p, "runtimeEnforcementID": pid(70 + activeProjectID)},
		"system_project_monitoring_rule_create":     {"projectID": p, "name": "X"},
		"system_project_monitoring_rule_update":     {"projectID": p, "monitoringRuleID": pid(80 + activeProjectID), "status": "paused"},
		"system_project_monitoring_rule_delete":     {"projectID": p, "monitoringRuleID": pid(80 + activeProjectID)},
		"system_project_ai_system_create":           {"projectID": p, "name": "X"},
		"system_project_ai_system_update":           {"projectID": p, "aiSystemID": pid(90 + activeProjectID), "role": "deployer"},
		"system_project_ai_system_delete":           {"projectID": p, "aiSystemID": pid(90 + activeProjectID)},
	}

	for name, args := range calls {
		t.Run(name, func(t *testing.T) {
			_, err := reg.call(t, name, args)
			require.Error(t, err)
			assert.Contains(t, err.Error(), `project "Claims triage" (active) is not a draft`)
		})
	}

	assert.Zero(t, fakes.writes(), "a refused write reached a service")
}

func TestProjectRecordUpdateMergesOntoTheStoredRecord(t *testing.T) {
	t.Run("policy: changing only the status keeps clauses, history and body", func(t *testing.T) {
		fakes := withRecordFakes(t)
		out, err := projectTools(t).call(t, "system_project_policy_update", map[string]any{
			"projectID": pid(draftProjectID), "policyID": pid(11), "status": "active",
		})
		require.NoError(t, err)

		require.Len(t, fakes.policies.updated, 1)
		got := fakes.policies.updated[0]
		assert.Equal(t, "active", got.Status)
		assert.Equal(t, []string{"Purpose and scope", "Permitted uses"}, got.Meta.Clauses)
		assert.Len(t, got.Meta.History, 2, "the stored entry is kept under the new one")
		assert.Equal(t, "1. Purpose", got.Body)
		assert.Equal(t, uint64(7), got.OwnerID)
		assert.Equal(t, "use-conduct", got.Category)

		assert.Equal(t, []any{"Purpose and scope", "Permitted uses"}, out["clauses"])
		assert.Contains(t, out["url"], "/projects/1/context/policies")
	})

	t.Run("sensitive data: changing only the level keeps locations and controls", func(t *testing.T) {
		fakes := withRecordFakes(t)
		_, err := projectTools(t).call(t, "system_project_sensitive_data_update", map[string]any{
			"projectID": pid(draftProjectID), "sensitiveDataID": pid(21), "level": "restricted",
		})
		require.NoError(t, err)

		got := fakes.data.updated[0]
		assert.Equal(t, "restricted", got.Level)
		assert.Len(t, got.Meta.Locations, 2)
		assert.Equal(t, []string{"Encrypted at rest"}, got.Meta.Controls)
		assert.Equal(t, "Contacting claimants", got.Meta.Purpose)
	})

	t.Run("knowledge register: changing only the status keeps modules, languages and reviews", func(t *testing.T) {
		fakes := withRecordFakes(t)
		out, err := projectTools(t).call(t, "system_project_knowledge_register_update", map[string]any{
			"projectID": pid(draftProjectID), "knowledgeRegisterID": pid(51), "status": "Deprecated",
		})
		require.NoError(t, err)

		got := fakes.register.updated[0]
		assert.Equal(t, "deprecated", got.Status)
		assert.Equal(t, []string{"7"}, got.Meta.ModuleIDs)
		assert.Equal(t, []string{"English"}, got.Meta.Languages)
		require.Len(t, got.Meta.Reviews, 1)
		assert.Equal(t, "Accuracy", got.Meta.Reviews[0].Title)
		assert.Equal(t, "decision-support", got.IntendedUse)
		assert.Contains(t, out["url"], "/projects/1/govern/knowledgeBases")
	})

	t.Run("knowledge register: reviews are read by label and refused outside the vocabulary", func(t *testing.T) {
		fakes := withRecordFakes(t)
		reg := projectTools(t)
		_, err := reg.call(t, "system_project_knowledge_register_update", map[string]any{
			"projectID": pid(draftProjectID), "knowledgeRegisterID": pid(51),
			"reviews": `[{"id":"r2","title":"Bias check","type":"Bias and fairness","frequency":"Every 6 months","status":"In progress"}]`,
		})
		require.NoError(t, err)
		got := fakes.register.updated[0].Meta.Reviews
		require.Len(t, got, 1)
		assert.Equal(t, "bias-fairness", got[0].Type)
		assert.Equal(t, "six-monthly", got[0].Frequency)
		assert.Equal(t, "in-progress", got[0].Status)

		_, err = reg.call(t, "system_project_knowledge_register_update", map[string]any{
			"projectID": pid(draftProjectID), "knowledgeRegisterID": pid(51), "reviews": `[{"title":"x","type":"vibes"}]`,
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "content-accuracy")
	})

	t.Run("risk scenario: changing only the severity keeps rights, groups and framework", func(t *testing.T) {
		fakes := withRecordFakes(t)
		_, err := projectTools(t).call(t, "system_project_risk_scenario_update", map[string]any{
			"projectID": pid(draftProjectID), "riskScenarioID": pid(31), "severity": "critical",
		})
		require.NoError(t, err)

		got := fakes.scenarios.updated[0]
		assert.Equal(t, "critical", got.Severity)
		assert.Equal(t, []string{"humanDignity"}, got.Meta.Rights)
		assert.Equal(t, []string{"elderly"}, got.Meta.VulnerableGroups)
		assert.Equal(t, "rights", got.Meta.Framework)
		assert.Equal(t, "harm", got.Meta.Kind)
	})

	t.Run("risk framework: changing only the name keeps values and labels", func(t *testing.T) {
		fakes := withRecordFakes(t)
		_, err := projectTools(t).call(t, "system_project_risk_framework_update", map[string]any{
			"projectID": pid(draftProjectID), "riskFrameworkID": pid(41), "name": "CBD",
		})
		require.NoError(t, err)

		got := fakes.frameworks.updated[0]
		assert.Equal(t, "CBD", got.Name)
		assert.Equal(t, "cbd", got.Handle)
		assert.Len(t, got.Meta.Values, 1)
		assert.Equal(t, "Protected values", got.Meta.Labels["valuesTitle"])
	})

	t.Run("DPIA process: changing only one answer keeps the others, resources and purpose", func(t *testing.T) {
		fakes := withRecordFakes(t)
		out, err := projectTools(t).call(t, "system_project_dpia_update", map[string]any{
			"projectID": pid(draftProjectID), "dpiaID": pid(61), "crit": []any{"5", "7"},
		})
		require.NoError(t, err)

		got := fakes.dpias.updated[0]
		assert.Equal(t, []string{"5", "7"}, got.Meta.Classification.Crit)
		assert.Equal(t, []string{"identity"}, got.Meta.Classification.PdCats)
		assert.Equal(t, []string{"none"}, got.Meta.Classification.Mand)
		assert.Equal(t, "no", got.Meta.Classification.List)
		assert.Equal(t, []string{"corteza::compose:module/7"}, got.Meta.Resources)
		assert.Equal(t, "Route claims to a handler", got.Meta.Purpose)
		assert.Equal(t, "Claimants", got.Meta.Subjects)
		assert.Equal(t, "b", got.Basis)
		assert.Contains(t, out["url"], "/projects/1/govern/dpia")
	})

	t.Run("a list sent replaces, an empty one clears", func(t *testing.T) {
		fakes := withRecordFakes(t)
		reg := projectTools(t)

		_, err := reg.call(t, "system_project_policy_update", map[string]any{
			"projectID": pid(draftProjectID), "policyID": pid(11), "clauses": `["Scope"]`,
		})
		require.NoError(t, err)
		assert.Equal(t, []string{"Scope"}, fakes.policies.updated[0].Meta.Clauses)

		_, err = reg.call(t, "system_project_policy_update", map[string]any{
			"projectID": pid(draftProjectID), "policyID": pid(11), "clauses": []any{},
		})
		require.NoError(t, err)
		assert.Empty(t, fakes.policies.updated[1].Meta.Clauses)
		h := fakes.policies.updated[1].Meta.History
		require.NotEmpty(t, h)
		assert.Equal(t, "First draft", h[len(h)-1].Note, "clearing one list touched another")
	})
}

func TestProjectRecordCreate(t *testing.T) {
	t.Run("lists arrive as arrays or as JSON text, defaults fill the rest", func(t *testing.T) {
		fakes := withRecordFakes(t)
		reg := projectTools(t)

		_, err := reg.call(t, "system_project_sensitive_data_create", map[string]any{
			"projectID": pid(draftProjectID), "name": "Claim photos",
			"locations": []any{
				map[string]any{"kind": "uploaded file", "place": "Claims module"},
				map[string]any{"kind": "prompt", "place": "Triage agent"},
			},
			"controls": `["Access logged"]`,
		})
		require.NoError(t, err)
		got := fakes.data.created[0]
		assert.Equal(t, draftProjectID, got.ProjectID)
		assert.Equal(t, "draft", got.Status)
		assert.Len(t, got.Meta.Locations, 2)
		assert.Equal(t, []string{"Access logged"}, got.Meta.Controls)

		_, err = reg.call(t, "system_project_risk_scenario_create", map[string]any{
			"projectID": pid(draftProjectID), "title": "Faster payouts",
		})
		require.NoError(t, err)
		assert.Equal(t, "rights", fakes.scenarios.created[0].Meta.Framework)
		assert.Equal(t, "harm", fakes.scenarios.created[0].Meta.Kind)

		_, err = reg.call(t, "system_project_policy_create", map[string]any{
			"projectID": pid(draftProjectID), "title": "Human Oversight", "ownerID": "7",
		})
		require.NoError(t, err)
		assert.Equal(t, "draft", fakes.policies.created[0].Status)
		assert.Equal(t, "text", fakes.policies.created[0].Kind)
		assert.Equal(t, uint64(7), fakes.policies.created[0].OwnerID)
	})

	t.Run("a value outside a vocabulary is refused with the vocabulary", func(t *testing.T) {
		fakes := withRecordFakes(t)
		_, err := projectTools(t).call(t, "system_project_policy_create", map[string]any{
			"projectID": pid(draftProjectID), "title": "X", "category": "privacy",
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "category must be one of use-conduct, data, oversight, assessments, security, procurement")
		assert.Zero(t, fakes.writes())
	})

	t.Run("a DPIA process takes its answers and refuses one outside a step's options", func(t *testing.T) {
		fakes := withRecordFakes(t)
		reg := projectTools(t)

		_, err := reg.call(t, "system_project_dpia_create", map[string]any{
			"projectID": pid(draftProjectID), "name": "Fraud scoring", "basis": "F",
			"resources": `["corteza::system:agent/9"]`,
			"pdCats":    []any{"financial", "behaviour"}, "mand": `["a"]`, "list": "No", "crit": []any{"1", "2"}, "exempt": "none",
		})
		require.NoError(t, err)
		got := fakes.dpias.created[0]
		assert.Equal(t, draftProjectID, got.ProjectID)
		assert.Equal(t, "f", got.Basis)
		assert.Equal(t, []string{"corteza::system:agent/9"}, got.Meta.Resources)
		assert.Equal(t, &sysTypes.ProjectDpiaClassification{
			PdCats: []string{"financial", "behaviour"}, Mand: []string{"a"}, List: "no", Crit: []string{"1", "2"}, Exempt: "none",
		}, got.Meta.Classification)

		for arg, v := range map[string]any{
			"basis": "g", "pdCats": []any{"health"}, "mand": `["d"]`, "list": "maybe", "crit": []any{"10"}, "exempt": "consent",
		} {
			_, err = reg.call(t, "system_project_dpia_create", map[string]any{"projectID": pid(draftProjectID), "name": "X", arg: v})
			require.Error(t, err, arg)
			assert.Contains(t, err.Error(), arg+" must ", arg)
		}
		assert.Len(t, fakes.dpias.created, 1, "a refused answer reached the service")
	})

	t.Run("a list that is not JSON is refused", func(t *testing.T) {
		withRecordFakes(t)
		_, err := projectTools(t).call(t, "system_project_policy_create", map[string]any{
			"projectID": pid(draftProjectID), "title": "X", "clauses": "Purpose, Scope",
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "clauses must be a JSON array")
	})
}

func TestProjectRuntimeEnforcementTools(t *testing.T) {
	fakes := withRecordFakes(t)
	reg := projectTools(t)
	p := pid(draftProjectID)

	// The checked agent or chatbot is sent by ID and stored as its ref.
	out, err := reg.call(t, "system_project_runtime_enforcement_create", map[string]any{
		"projectID": p, "title": "Restricted advice", "action": "rephrase", "matching": "exact",
		"aiSystemID": "5", "chatbotID": "9", "terms": []any{"legal advice", "you should sue"}, "revealTerm": true,
	})
	require.NoError(t, err)
	require.Len(t, fakes.enforce.created, 1)
	got := fakes.enforce.created[0]
	assert.Equal(t, "corteza::system:chatbot/9", got.ResourceRef)
	assert.Equal(t, "draft", got.Status)
	assert.Equal(t, "rephrase", got.Action)
	assert.Equal(t, []string{"legal advice", "you should sue"}, got.Meta.Terms)
	assert.True(t, got.Meta.RevealTerm)
	assert.Equal(t, "9", out["chatbotID"])
	assert.Equal(t, []any{"It is draft: it checks replies only once it is active."}, out["attention"])

	out, err = reg.call(t, "system_project_runtime_enforcement_create", map[string]any{
		"projectID": p, "title": "Nothing checked", "status": "active",
	})
	require.NoError(t, err)
	require.Len(t, out["attention"], 2, "an active enforcement with no agent and no terms checks nothing")
	assert.Contains(t, out["attention"].([]any)[0], "names no agent or chatbot")
	assert.Contains(t, out["attention"].([]any)[1], "terms are empty")

	// Changing only the state keeps the terms and the checked agent; the
	// detail carries the hit count.
	out, err = reg.call(t, "system_project_runtime_enforcement_update", map[string]any{
		"projectID": p, "runtimeEnforcementID": pid(70 + draftProjectID), "status": "paused",
	})
	require.NoError(t, err)
	assert.Equal(t, "paused", out["status"])
	assert.Equal(t, "8", out["agentID"])
	assert.Equal(t, []any{"date of birth"}, out["terms"])
	assert.Equal(t, 3.0, out["fires"])

	out, err = reg.call(t, "system_project_runtime_enforcement_update", map[string]any{
		"projectID": p, "runtimeEnforcementID": pid(70 + draftProjectID), "status": "active",
	})
	require.NoError(t, err)
	assert.Nil(t, out["attention"], "an active enforcement with an agent and terms needs nothing")

	// Clearing the AI system clears the agent it scoped.
	out, err = reg.call(t, "system_project_runtime_enforcement_update", map[string]any{
		"projectID": p, "runtimeEnforcementID": pid(70 + draftProjectID), "aiSystemID": "",
	})
	require.NoError(t, err)
	assert.Empty(t, fakes.enforce.updated[len(fakes.enforce.updated)-1].ResourceRef)
	assert.Contains(t, out["attention"].([]any)[0], "names no agent or chatbot")

	_, err = reg.call(t, "system_project_runtime_enforcement_create", map[string]any{
		"projectID": p, "title": "X", "action": "redact",
	})
	require.Error(t, err)
}

func TestProjectMonitoringRuleTools(t *testing.T) {
	fakes := withRecordFakes(t)
	reg := projectTools(t)
	p := pid(draftProjectID)

	// Steps arrive as a JSON array; numbers as numbers or their text.
	out, err := reg.call(t, "system_project_monitoring_rule_create", map[string]any{
		"projectID": p, "name": "Edits after a block", "pattern": "strict-seq", "windowN": 2, "windowUnit": "hours",
		"riskScenarioID": pid(30 + draftProjectID),
		"steps":          `[{"event":"system:project-runtime-enforcement.trigger"},{"event":"compose:record.update","target":"corteza::compose:module/7","scope":"claims edited"}]`,
	})
	require.NoError(t, err)
	require.Len(t, fakes.monitor.created, 1)
	got := fakes.monitor.created[0]
	assert.Equal(t, "draft", got.Status)
	assert.Equal(t, "strict-seq", got.Pattern)
	assert.Equal(t, 2, got.Meta.WindowN)
	assert.Equal(t, []sysTypes.ProjectMonitoringRuleStep{
		{Event: "system:project-runtime-enforcement.trigger"},
		{Event: "compose:record.update", Target: "corteza::compose:module/7", Scope: "claims edited"},
	}, got.Meta.Steps)
	assert.Equal(t, "Edits after a block", out["name"])

	// Changing only the state keeps the steps; the detail carries the firings.
	out, err = reg.call(t, "system_project_monitoring_rule_update", map[string]any{
		"projectID": p, "monitoringRuleID": pid(80 + draftProjectID), "status": "paused", "count": "4",
	})
	require.NoError(t, err)
	assert.Equal(t, "paused", out["status"])
	assert.Equal(t, 4.0, out["count"])
	assert.Len(t, out["steps"], 1)
	assert.Equal(t, 2.0, out["fires"])
	require.Len(t, out["actions"], 1, "a change that names no actions keeps them")
	assert.Equal(t, "Blocked replies", out["actions"].([]any)[0].(map[string]any)["title"])

	// Actions arrive as a JSON array and replace the rule's.
	out, err = reg.call(t, "system_project_monitoring_rule_update", map[string]any{
		"projectID": p, "monitoringRuleID": pid(80 + draftProjectID),
		"actions": `[{"id":"a1","type":"incident","title":"Renamed","fields":{"impact":"widespread"},"notifyRoles":["builder"],"message":"Look"},{"type":"task","title":"Review the block list"}]`,
	})
	require.NoError(t, err)
	acts := fakes.monitor.updated[len(fakes.monitor.updated)-1].Meta.Actions
	require.Len(t, acts, 2)
	assert.Equal(t, sysTypes.ProjectMonitoringRuleAction{
		ID: "a1", Type: "incident", Title: "Renamed", Fields: map[string]string{"impact": "widespread"},
		NotifyRoles: []string{"builder"}, Message: "Look",
	}, acts[0])
	assert.Equal(t, "task", acts[1].Type)
	assert.Len(t, out["actions"], 2)

	_, err = reg.call(t, "system_project_monitoring_rule_update", map[string]any{
		"projectID": p, "monitoringRuleID": pid(80 + draftProjectID), "actions": `{"type":"incident"}`,
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "actions must be a JSON array")

	for name, args := range map[string]map[string]any{
		"an unknown pattern":   {"pattern": "burst"},
		"a step with no event": {"steps": `[{"target":"corteza::compose:module/7"}]`},
		"a fractional period":  {"windowN": 1.5},
		"a negative count":     {"count": -2},
	} {
		args["projectID"], args["name"] = p, "X"
		_, err = reg.call(t, "system_project_monitoring_rule_create", args)
		require.Error(t, err, name)
	}
	assert.Len(t, fakes.monitor.created, 1, "a refused call reached the service")

	// The events are searched by every word, across name and log line.
	out, err = reg.call(t, "system_project_monitoring_rule_event_lookup", map[string]any{"projectID": p, "query": "enforcement trigger"})
	require.NoError(t, err)
	events := out["events"].([]any)
	require.Len(t, events, 1)
	assert.Equal(t, "system:project-runtime-enforcement.trigger", events[0].(map[string]any)["event"])

	out, err = reg.call(t, "system_project_monitoring_rule_event_lookup", map[string]any{"projectID": p, "query": "monitoring-rule"})
	require.NoError(t, err)
	assert.Empty(t, out["events"], "a rule's own events are offered")

	first, err := reg.call(t, "system_project_monitoring_rule_event_lookup", map[string]any{"projectID": p, "query": "record", "limit": "2"})
	require.NoError(t, err)
	require.Len(t, first["events"], 2)
	require.Equal(t, "2", first["nextPageCursor"])
	second, err := reg.call(t, "system_project_monitoring_rule_event_lookup", map[string]any{"projectID": p, "query": "record", "limit": "2", "pageCursor": "2"})
	require.NoError(t, err)
	require.Len(t, second["events"], 2)
	assert.NotEqual(t, first["events"].([]any)[1], second["events"].([]any)[0], "the next page repeats the last event")
}

// The list names the harm scenarios no rule is attached to and the
// enforcements no rule watches; an active rule says what keeps it from firing.
func TestProjectMonitoringRuleCoverage(t *testing.T) {
	fakes := withRecordFakes(t)
	reg := projectTools(t)
	p := pid(draftProjectID)

	out, err := reg.call(t, "system_project_monitoring_rule_lookup", map[string]any{"projectID": p})
	require.NoError(t, err)
	assert.Empty(t, out["uncoveredScenarios"])
	assert.Empty(t, out["unwatchedEnforcements"])

	fakes.scenarios.rows[900] = &sysTypes.ProjectFriaScenario{ID: 900, ProjectID: draftProjectID, Title: "Data exported", Meta: sysTypes.ProjectFriaScenarioMeta{Kind: "harm"}}
	fakes.scenarios.rows[901] = &sysTypes.ProjectFriaScenario{ID: 901, ProjectID: draftProjectID, Title: "Faster answers", Meta: sysTypes.ProjectFriaScenarioMeta{Kind: "benefit"}}
	fakes.enforce.rows[902] = &sysTypes.ProjectRuntimeEnforcement{ID: 902, ProjectID: draftProjectID, Title: "Medical advice", Status: "draft"}

	out, err = reg.call(t, "system_project_monitoring_rule_lookup", map[string]any{"projectID": p})
	require.NoError(t, err)
	assert.Equal(t, []any{map[string]any{"riskScenarioID": "900", "title": "Data exported"}}, out["uncoveredScenarios"])
	assert.Equal(t, []any{map[string]any{"runtimeEnforcementID": "902", "title": "Medical advice"}}, out["unwatchedEnforcements"])

	out, err = reg.call(t, "system_project_monitoring_rule_create", map[string]any{
		"projectID": p, "name": "Advice blocked", "status": "active", "riskScenarioID": "900",
		"steps": `[{"event":"system:project-runtime-enforcement.trigger","target":"corteza::system:project-runtime-enforcement/902"},` +
			`{"event":"system:project-runtime-enforcement.trigger","target":"corteza::system:project-runtime-enforcement/903"},` +
			`{"event":"system:project-runtime-enforcement.trigger"}]`,
		"pattern": "count", "windowN": 1, "windowUnit": "hours", "count": 2,
	})
	require.NoError(t, err)
	assert.Equal(t, []any{
		"Step 2 names a runtime enforcement this project no longer has: it matches nothing until it names another.",
		`Step 1 watches the runtime enforcement "Medical advice", which is draft: it trips only once it is active.`,
	}, out["attention"], "a step on every enforcement is live while one is active")
	rule := out["monitoringRuleID"].(string)

	// A rule with a step naming what the project no longer has covers nothing.
	fakes.enforce.rows[904] = &sysTypes.ProjectRuntimeEnforcement{ID: 904, ProjectID: draftProjectID, Title: "Card numbers", Status: "draft"}
	out, err = reg.call(t, "system_project_monitoring_rule_lookup", map[string]any{"projectID": p})
	require.NoError(t, err)
	assert.Len(t, out["uncoveredScenarios"], 1)
	assert.Len(t, out["unwatchedEnforcements"], 2)

	_, err = reg.call(t, "system_project_monitoring_rule_update", map[string]any{
		"projectID": p, "monitoringRuleID": rule,
		"steps": `[{"event":"system:project-runtime-enforcement.trigger","target":"corteza::system:project-runtime-enforcement/902"},` +
			`{"event":"system:project-runtime-enforcement.trigger"}]`,
	})
	require.NoError(t, err)
	out, err = reg.call(t, "system_project_monitoring_rule_lookup", map[string]any{"projectID": p})
	require.NoError(t, err)
	assert.Empty(t, out["uncoveredScenarios"])
	assert.Empty(t, out["unwatchedEnforcements"], "a step on every enforcement watches each")

	out, err = reg.call(t, "system_project_monitoring_rule_create", map[string]any{
		"projectID": p, "name": "Draft rule", "riskScenarioID": "900",
		"steps": `[{"event":"system:project-runtime-enforcement.trigger","target":"corteza::system:project-runtime-enforcement/902"}]`,
	})
	require.NoError(t, err)
	assert.NotContains(t, out, "attention", "a draft rule is not expected to fire")

	// Only an active rule covers: with every rule paused or draft, the
	// scenario and the enforcements are uncovered again.
	for _, r := range fakes.monitor.rows {
		if r.Status == sysTypes.MonitoringRuleActive {
			r.Status = "paused"
		}
	}
	out, err = reg.call(t, "system_project_monitoring_rule_lookup", map[string]any{"projectID": p})
	require.NoError(t, err)
	assert.Contains(t, out["uncoveredScenarios"], map[string]any{"riskScenarioID": "900", "title": "Data exported"})
	assert.Contains(t, out["unwatchedEnforcements"], map[string]any{"runtimeEnforcementID": "902", "title": "Medical advice"})
	assert.Contains(t, out["unwatchedEnforcements"], map[string]any{"runtimeEnforcementID": "904", "title": "Card numbers"})
}

// A step naming a module the project no longer has is flagged whatever the
// rule's state, and the rule covers nothing until it names another.
func TestProjectMonitoringRuleDeletedTarget(t *testing.T) {
	fakes := withRecordFakes(t)
	reg := projectTools(t)
	p := pid(draftProjectID)
	const module = "corteza::compose:module/7"
	fakes.scenarios.rows[900] = &sysTypes.ProjectFriaScenario{ID: 900, ProjectID: draftProjectID, Title: "Claims tampered", Meta: sysTypes.ProjectFriaScenarioMeta{Kind: "harm"}}

	out, err := reg.call(t, "system_project_monitoring_rule_create", map[string]any{
		"projectID": p, "name": "Claim edits", "status": "active", "riskScenarioID": "900",
		"steps": `[{"event":"compose:record.update","target":"` + module + `"}]`,
	})
	require.NoError(t, err)
	assert.NotContains(t, out, "attention")
	rule := out["monitoringRuleID"].(string)

	fakes.monitor.gone[module] = true
	for _, status := range []string{"active", "draft"} {
		out, err = reg.call(t, "system_project_monitoring_rule_update", map[string]any{"projectID": p, "monitoringRuleID": rule, "status": status})
		require.NoError(t, err)
		assert.Equal(t, []any{"Step 1 names a module this project no longer has: it matches nothing until it names another."}, out["attention"], status)
	}

	_, err = reg.call(t, "system_project_monitoring_rule_update", map[string]any{"projectID": p, "monitoringRuleID": rule, "status": "active"})
	require.NoError(t, err)
	out, err = reg.call(t, "system_project_monitoring_rule_lookup", map[string]any{"projectID": p})
	require.NoError(t, err)
	assert.Contains(t, out["uncoveredScenarios"], map[string]any{"riskScenarioID": "900", "title": "Claims tampered"})

	delete(fakes.monitor.gone, module)
	out, err = reg.call(t, "system_project_monitoring_rule_lookup", map[string]any{"projectID": p})
	require.NoError(t, err)
	assert.NotContains(t, out["uncoveredScenarios"], map[string]any{"riskScenarioID": "900", "title": "Claims tampered"}, "a restored module covers again")
}

// A rule's lookup lists its latest firings, and a firing ID reads that
// firing's evidence through its rule.
func TestMonitoringRuleLookupFirings(t *testing.T) {
	withRecordFakes(t)
	reg := projectTools(t)
	p, rule := pid(draftProjectID), pid(80+draftProjectID)

	out, err := reg.call(t, "system_project_monitoring_rule_lookup", map[string]any{"projectID": p, "monitoringRuleID": rule})
	require.NoError(t, err)
	require.Len(t, out["firings"], 1)
	assert.Equal(t, "85", out["firings"].([]any)[0].(map[string]any)["firingID"])
	assert.EqualValues(t, 3, out["firings"].([]any)[0].(map[string]any)["events"])

	out, err = reg.call(t, "system_project_monitoring_rule_lookup", map[string]any{"projectID": p, "monitoringRuleID": rule, "firingID": "85", "around": "5"})
	require.NoError(t, err)
	assert.Equal(t, "85", out["firing"].(map[string]any)["firingID"])
	assert.EqualValues(t, 5, out["minutes"])
	matches := out["firing"].(map[string]any)["meta"].(map[string]any)["matches"].([]any)
	assert.Equal(t, "compose:record.delete", matches[0].(map[string]any)["event"])

	_, err = reg.call(t, "system_project_monitoring_rule_lookup", map[string]any{"projectID": p, "monitoringRuleID": rule, "firingID": "85", "around": "45"})
	require.ErrorContains(t, err, "around must be a number of minutes from 0 to 30")

	out, err = reg.call(t, "system_project_monitoring_rule_lookup", map[string]any{"projectID": p, "monitoringRuleID": rule, "firingID": "85", "related": "10", "scope": "automation"})
	require.NoError(t, err)
	assert.EqualValues(t, 10, out["related"].(map[string]any)["minutes"])
	assert.Equal(t, "automation", out["related"].(map[string]any)["scope"])

	_, err = reg.call(t, "system_project_monitoring_rule_lookup", map[string]any{"projectID": p, "monitoringRuleID": rule, "firingID": "85", "related": "31"})
	require.ErrorContains(t, err, "related must be a number of minutes from 0 to 30")

	_, err = reg.call(t, "system_project_monitoring_rule_lookup", map[string]any{"projectID": p, "monitoringRuleID": rule, "firingID": "85", "related": "5", "scope": "nearby"})
	require.ErrorContains(t, err, "scope must be both, system or automation")

	_, err = reg.call(t, "system_project_monitoring_rule_lookup", map[string]any{"projectID": p, "firingID": "85"})
	require.ErrorContains(t, err, "firingID needs the monitoringRuleID")

	_, err = reg.call(t, "system_project_monitoring_rule_lookup", map[string]any{"projectID": p, "monitoringRuleID": rule, "firingID": "86"})
	require.ErrorContains(t, err, "firing not found")
}

func TestProjectRecordFromAnotherProjectIsRefused(t *testing.T) {
	fakes := withRecordFakes(t)

	// Scenario 33 belongs to otherProjectID, a draft, so only the ownership
	// check stands between this call and a write.
	_, err := projectTools(t).call(t, "system_project_risk_scenario_update", map[string]any{
		"projectID": pid(draftProjectID), "riskScenarioID": pid(33), "severity": "low",
	})
	require.Error(t, err)
	assert.Equal(t, "risk scenario 33 belongs to project 3, not project 1", err.Error())
	assert.Zero(t, fakes.writes())
}

func TestProjectMemberLookup(t *testing.T) {
	origSearch, origUsers := searchProjectMembers, findUsers
	t.Cleanup(func() { searchProjectMembers, findUsers = origSearch, origUsers })

	var gotFilter sysTypes.ProjectMemberFilter
	searchProjectMembers = func(_ context.Context, f sysTypes.ProjectMemberFilter) (sysTypes.ProjectMemberSet, sysTypes.ProjectMemberFilter, error) {
		gotFilter = f
		return sysTypes.ProjectMemberSet{
			{ProjectID: 1, UserID: 7, Role: sysTypes.ProjectMemberRoleGovernanceOwner},
			{ProjectID: 1, UserID: 8, Role: sysTypes.ProjectMemberRoleBuilder},
			{ProjectID: 1, UserID: 7, Role: sysTypes.ProjectMemberRoleProjectOwner},
		}, f, nil
	}
	findUsers = func(_ context.Context, ids []string) (sysTypes.UserSet, error) {
		assert.Equal(t, []string{"7", "8"}, ids)
		return sysTypes.UserSet{{ID: 7, Name: "Ana Novak", Email: "ana@example.com", Handle: "ana"}}, nil
	}

	out, err := projectTools(t).call(t, "system_project_member_lookup", map[string]any{"projectID": "5"})
	require.NoError(t, err)

	assert.Equal(t, uint64(5), gotFilter.ProjectID)
	assert.Equal(t, "5", out["projectID"])
	assert.Equal(t, []any{
		map[string]any{"userID": "7", "name": "Ana Novak", "handle": "ana", "email": "ana@example.com", "roles": []any{"project-owner", "governance-owner"}},
		map[string]any{"userID": "8", "roles": []any{"builder"}},
	}, out["members"], "one item per person, roles in role order")

	_, err = projectTools(t).call(t, "system_project_member_lookup", map[string]any{"projectID": "5", "role": "builder"})
	require.NoError(t, err)
	assert.Equal(t, sysTypes.ProjectMemberRoleBuilder, gotFilter.Role)

	_, err = projectTools(t).call(t, "system_project_member_lookup", map[string]any{"projectID": "5", "role": "boss"})
	require.Error(t, err)
	_, err = projectTools(t).call(t, "system_project_member_lookup", map[string]any{"projectID": "5", "role": "organisation-owner"})
	require.Error(t, err, "organisation-owner is never a membership row")
}

func TestProjectMemberRoleLookup(t *testing.T) {
	origList, origUsers := listProjectRoles, findUsers
	t.Cleanup(func() { listProjectRoles, findUsers = origList, origUsers })

	var gotProject uint64
	listProjectRoles = func(_ context.Context, projectID uint64) (sysTypes.ProjectRoleSet, error) {
		gotProject = projectID
		return sysTypes.ProjectRoleSet{
			{Role: sysTypes.ProjectMemberRoleOrganisationOwner, Implicit: true, UserIDs: []string{"1"}},
			{Role: sysTypes.ProjectMemberRoleBuilder, Customised: true, UserIDs: []string{"1", "9"},
				Capabilities: sysTypes.ProjectRoleMatrix{"build": {sysTypes.ProjectCapabilityRead}}},
		}, nil
	}
	findUsers = func(_ context.Context, ids []string) (sysTypes.UserSet, error) {
		assert.Equal(t, []string{"1", "9"}, ids, "each holder looked up once")
		return sysTypes.UserSet{{ID: 1, Name: "Admin"}}, nil
	}

	out, err := projectTools(t).call(t, "system_project_member_role_lookup", map[string]any{"projectID": "5"})
	require.NoError(t, err)
	assert.Equal(t, uint64(5), gotProject)

	roles := out["roles"].([]any)
	require.Len(t, roles, 2)

	owner := roles[0].(map[string]any)
	assert.Equal(t, "organisation-owner", owner["role"])
	assert.Equal(t, true, owner["implicit"])
	assert.Equal(t, []any{map[string]any{"userID": "1", "name": "Admin"}}, owner["holders"])

	builder := roles[1].(map[string]any)
	assert.Equal(t, true, builder["customised"])
	assert.Equal(t, map[string]any{"build": []any{"read"}}, builder["capabilities"])
	assert.Equal(t, []any{
		map[string]any{"userID": "1", "name": "Admin"},
		map[string]any{"userID": "9"},
	}, builder["holders"])
}

func TestProjectPolicyRecordsItsVersionHistory(t *testing.T) {
	t.Run("create records a first entry at 0.1", func(t *testing.T) {
		fakes := withRecordFakes(t)
		_, err := projectTools(t).call(t, "system_project_policy_create", map[string]any{
			"projectID": pid(draftProjectID), "title": "Human Oversight", "note": "Drafted with the user",
		})
		require.NoError(t, err)
		got := fakes.policies.created[0]
		assert.Equal(t, "0.1", got.Version)
		require.Len(t, got.Meta.History, 1)
		assert.Equal(t, "0.1", got.Meta.History[0].Version)
		assert.Equal(t, "Drafted with the user", got.Meta.History[0].Note)
		assert.NotNil(t, got.Meta.History[0].At)
	})

	t.Run("a content change bumps the version and records it first", func(t *testing.T) {
		fakes := withRecordFakes(t)
		_, err := projectTools(t).call(t, "system_project_policy_update", map[string]any{
			"projectID": pid(draftProjectID), "policyID": pid(11), "body": "1. Purpose\n2. Scope",
		})
		require.NoError(t, err)
		got := fakes.policies.updated[0]
		require.Len(t, got.Meta.History, 2)
		assert.Equal(t, got.Version, got.Meta.History[0].Version, "newest entry first")
		assert.Equal(t, "Updated", got.Meta.History[0].Note)
	})

	t.Run("an update that changes nothing records nothing", func(t *testing.T) {
		fakes := withRecordFakes(t)
		_, err := projectTools(t).call(t, "system_project_policy_update", map[string]any{
			"projectID": pid(draftProjectID), "policyID": pid(11), "body": "1. Purpose",
		})
		require.NoError(t, err)
		assert.Len(t, fakes.policies.updated[0].Meta.History, 1)
	})

	t.Run("an explicit history is kept as sent", func(t *testing.T) {
		fakes := withRecordFakes(t)
		_, err := projectTools(t).call(t, "system_project_policy_update", map[string]any{
			"projectID": pid(draftProjectID), "policyID": pid(11), "body": "changed", "history": "[]",
		})
		require.NoError(t, err)
		assert.Empty(t, fakes.policies.updated[0].Meta.History)
	})
}

func TestProjectRecordsStoreTheConsolesKeys(t *testing.T) {
	t.Run("a register entry's labels are stored as keys", func(t *testing.T) {
		fakes := withRecordFakes(t)
		_, err := projectTools(t).call(t, "system_project_sensitive_data_create", map[string]any{
			"projectID": pid(draftProjectID), "name": "Contact details", "deletion": "Scheduled hard delete",
			"locations": `[{"id":"a","kind":"Database field","persistence":"Persistent"},{"id":"b","kind":"agent_memory","persistence":"until closed"}]`,
		})
		require.NoError(t, err)
		got := fakes.data.created[0].Meta
		assert.Equal(t, "scheduled-hard-delete", got.Deletion)
		assert.Equal(t, "database-field", got.Locations[0].Kind)
		assert.Equal(t, "persistent", got.Locations[0].Persistence)
		assert.Equal(t, "agent-memory", got.Locations[1].Kind)
		assert.Equal(t, "until closed", got.Locations[1].Persistence, "free text outside the vocabulary is kept")
	})

	t.Run("an unknown location kind is refused with the kinds", func(t *testing.T) {
		withRecordFakes(t)
		_, err := projectTools(t).call(t, "system_project_sensitive_data_create", map[string]any{
			"projectID": pid(draftProjectID), "name": "x", "locations": `[{"kind":"spreadsheet"}]`,
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "database-field")
	})

	t.Run("a new policy applies to the draft's version unless told otherwise", func(t *testing.T) {
		fakes := withRecordFakes(t)
		_, err := projectTools(t).call(t, "system_project_policy_create", map[string]any{
			"projectID": pid(draftProjectID), "title": "Oversight",
		})
		require.NoError(t, err)
		assert.Regexp(t, `^v\d+$`, fakes.policies.created[0].Meta.AppVersion)
	})
}

func TestFrameworkOptionIconsSurviveAnMCPListUpdate(t *testing.T) {
	list := []sysTypes.ProjectRiskFrameworkOption{{Label: "Land clearing", Icon: "pi pi-leaf"}, {Label: "Runoff", Icon: "pi pi-cloud"}}
	err := setOptions(map[string]any{"triggersHarm": `[{"label":"Land clearing","blurb":"New"},{"label":"Poaching"}]`}, "triggersHarm", &list)
	require.NoError(t, err)
	require.Len(t, list, 2)
	assert.Equal(t, "pi pi-leaf", list[0].Icon, "an option still there keeps its console icon")
	assert.Equal(t, "New", list[0].Blurb)
	assert.Empty(t, list[1].Icon)
}

func TestProjectRecordsReadLabelsAndCase(t *testing.T) {
	t.Run("vocabulary values by label or in another case", func(t *testing.T) {
		fakes := withRecordFakes(t)
		reg := projectTools(t)
		_, err := reg.call(t, "system_project_policy_create", map[string]any{
			"projectID": pid(draftProjectID), "title": "AI use", "category": "Use & conduct", "status": "Draft",
		})
		require.NoError(t, err)
		assert.Equal(t, "use-conduct", fakes.policies.created[0].Category)
		assert.Equal(t, "draft", fakes.policies.created[0].Status)

		_, err = reg.call(t, "system_project_sensitive_data_create", map[string]any{
			"projectID": pid(draftProjectID), "name": "Symptoms", "category": "Special category data", "level": "Confidential",
		})
		require.NoError(t, err)
		assert.Equal(t, "special-category", fakes.data.created[0].Category)
		assert.Equal(t, "confidential", fakes.data.created[0].Level)
	})

	t.Run("a value no label names is still refused", func(t *testing.T) {
		withRecordFakes(t)
		_, err := projectTools(t).call(t, "system_project_sensitive_data_create", map[string]any{
			"projectID": pid(draftProjectID), "name": "x", "category": "health",
		})
		require.Error(t, err)
	})

	t.Run("scenario options by label are stored as keys", func(t *testing.T) {
		fakes := withRecordFakes(t)
		_, err := projectTools(t).call(t, "system_project_risk_scenario_create", map[string]any{
			"projectID": pid(draftProjectID), "title": "Urgent case missed", "severity": "High", "kind": "Harm",
			"rights": []any{"Right to Life", "humanDignity"}, "vulnerableGroups": []any{"Children & Minors"},
		})
		require.NoError(t, err)
		got := fakes.scenarios.created[0]
		assert.Equal(t, "high", got.Severity)
		assert.Equal(t, []string{"rightToLife", "humanDignity"}, got.Meta.Rights)
		assert.Equal(t, []string{"childrenMinors"}, got.Meta.VulnerableGroups)
	})
}

// A delete is soft and the store still finds the row by ID, so every tool that
// reads, changes or deletes one entry must treat a deleted entry as gone.
func TestProjectRecordDeletedIsGone(t *testing.T) {
	now := time.Now()
	for name, c := range map[string]struct {
		tool, idArg string
		id          uint64
		mark        func(recordFakes)
		want        string
	}{
		"policy lookup":             {"system_project_policy_lookup", "policyID", 11, func(f recordFakes) { f.policies.rows[11].DeletedAt = &now }, "policy 11 was deleted"},
		"policy update":             {"system_project_policy_update", "policyID", 11, func(f recordFakes) { f.policies.rows[11].DeletedAt = &now }, "policy 11 was deleted"},
		"policy delete":             {"system_project_policy_delete", "policyID", 11, func(f recordFakes) { f.policies.rows[11].DeletedAt = &now }, "policy 11 was deleted"},
		"sensitive data update":     {"system_project_sensitive_data_update", "sensitiveDataID", 21, func(f recordFakes) { f.data.rows[21].DeletedAt = &now }, "sensitive data entry 21 was deleted"},
		"knowledge register update": {"system_project_knowledge_register_update", "knowledgeRegisterID", 51, func(f recordFakes) { f.register.rows[51].DeletedAt = &now }, "knowledge register entry 51 was deleted"},
		"risk framework update":     {"system_project_risk_framework_update", "riskFrameworkID", 41, func(f recordFakes) { f.frameworks.rows[41].DeletedAt = &now }, "risk framework 41 was deleted"},
		"DPIA process update":       {"system_project_dpia_update", "dpiaID", 61, func(f recordFakes) { f.dpias.rows[61].DeletedAt = &now }, "DPIA process 61 was deleted"},
	} {
		t.Run(name, func(t *testing.T) {
			fakes := withRecordFakes(t)
			c.mark(fakes)
			_, err := projectTools(t).call(t, c.tool, map[string]any{
				"projectID": pid(draftProjectID), c.idArg: pid(c.id), "title": "zombie", "name": "zombie",
			})
			require.Error(t, err)
			assert.Equal(t, c.want, err.Error())
			assert.Zero(t, fakes.writes())
		})
	}
}

// A framework update may not take away an option a scenario still holds: the
// scenario would keep a value nothing can label.
func TestFrameworkUpdateKeepsOptionsScenariosHold(t *testing.T) {
	setup := func(t *testing.T) recordFakes {
		fakes := withRecordFakes(t)
		fw := fakes.frameworks.rows[41]
		fw.Meta.Parties = []string{"Field technicians"}
		key := func() string { d := newRiskFrameworkDetail(fw); return d.Parties[0].Key }()
		sc := fakes.scenarios.rows[31]
		sc.Meta.Framework, sc.Meta.ImpactedParties = "cbd", []string{key}
		return fakes
	}

	t.Run("renaming the option a scenario holds is refused, naming it", func(t *testing.T) {
		fakes := setup(t)
		_, err := projectTools(t).call(t, "system_project_risk_framework_update", map[string]any{
			"projectID": pid(draftProjectID), "riskFrameworkID": pid(41), "parties": `["Technicians"]`,
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), `"Wrongful denial" (31) impactedParties`)
		assert.Zero(t, fakes.writes())
	})

	t.Run("an update keeping it goes through", func(t *testing.T) {
		fakes := setup(t)
		_, err := projectTools(t).call(t, "system_project_risk_framework_update", map[string]any{
			"projectID": pid(draftProjectID), "riskFrameworkID": pid(41), "parties": `["Field technicians","Site occupants"]`,
		})
		require.NoError(t, err)
		assert.Len(t, fakes.frameworks.updated, 1)
	})
}

// Option and group lists take a plain string as a label, as party lists do.
func TestFrameworkLabelListsTakeStrings(t *testing.T) {
	var opts []sysTypes.ProjectRiskFrameworkOption
	require.NoError(t, setOptions(map[string]any{"triggersHarm": `["Land clearing",{"label":"Runoff","blurb":"b"}]`}, "triggersHarm", &opts))
	assert.Equal(t, []sysTypes.ProjectRiskFrameworkOption{{Label: "Land clearing"}, {Label: "Runoff", Blurb: "b"}}, opts)

	var groups []sysTypes.ProjectRiskFrameworkGroup
	require.NoError(t, setLabelList(map[string]any{"groups": `["Contractors"]`}, "groups", &groups))
	assert.Equal(t, []sysTypes.ProjectRiskFrameworkGroup{{Label: "Contractors"}}, groups)

	require.ErrorContains(t, setLabelList(map[string]any{"groups": `[3]`}, "groups", &groups), `groups[0] must be a label`)
}

// An entry that is not there is reported as not existing, not as a malformed ID.
func TestProjectRecordMissingIsNotFound(t *testing.T) {
	withRecordFakes(t)
	_, err := projectTools(t).call(t, "system_project_policy_delete", map[string]any{
		"projectID": pid(draftProjectID), "policyID": pid(123),
	})
	require.Error(t, err)
	assert.Equal(t, "policy 123 does not exist", err.Error())
}

func TestProjectAiSystemTools(t *testing.T) {
	fakes := withRecordFakes(t)
	reg := projectTools(t)
	p := pid(draftProjectID)

	out, err := reg.call(t, "system_project_ai_system_create", map[string]any{
		"projectID": p, "name": "Clinic assistant", "intendedPurpose": "Answer patient questions",
		"entries": `["corteza::system:agent/9","corteza::compose:module/7"]`,
		"ai":      "yes", "excl": "no", "prohib": `["none"]`, "annex1": "no", "annex3": "5", "profiling": "yes",
		"transp": []any{"1"}, "role": "deployer",
		"oversight": `{"who":"Clinic lead"}`,
	})
	require.NoError(t, err)
	require.Len(t, fakes.aiSystems.created, 1)
	got := fakes.aiSystems.created[0]
	assert.Equal(t, "Clinic assistant", got.Meta.Short)
	assert.Equal(t, "Answer patient questions", got.Meta.IntendedPurpose)
	assert.Equal(t, &sysTypes.ProjectAiSystemClassification{
		AI: "yes", Excl: "no", Prohib: []string{"none"}, Annex1: "no", Annex3: "5", Profiling: "yes", Transp: []string{"1"}, Role: "deployer",
	}, got.Meta.Classification)
	assert.Equal(t, &sysTypes.ProjectAiSystemOversight{Who: "Clinic lead"}, got.Meta.Oversight)
	assert.Nil(t, got.Meta.Transparency)
	assert.Equal(t, []any{"corteza::system:agent/9", "corteza::compose:module/7"}, out["entries"])
	assert.Equal(t, "Clinic assistant", out["name"])
	assert.Equal(t, []any{}, out["unanswered"], "every question that applies is answered")

	_, err = reg.call(t, "system_project_ai_system_create", map[string]any{"projectID": p, "name": "Bare"})
	require.NoError(t, err)
	assert.Nil(t, fakes.aiSystems.created[1].Meta.Classification, "a system sent no answers holds no classification")

	_, err = reg.call(t, "system_project_ai_system_create", map[string]any{
		"projectID": p, "name": "Image studio", "ai": "yes", "excl": "no", "prohib": `["bb"]`,
	})
	require.NoError(t, err)
	gen := fakes.aiSystems.created[len(fakes.aiSystems.created)-1].Meta.Classification
	assert.Equal(t, []string{"bb"}, gen.Prohib, "a two-letter Art. 5(1) point is accepted")
	assert.Equal(t, sysTypes.AiSystemProhibited, gen.RiskClass())

	// Update overlays: an entry list replaces the set, a text key sent replaces
	// or clears its text, and an answer not sent keeps its value.
	sys := pid(90 + draftProjectID)
	out, err = reg.call(t, "system_project_ai_system_update", map[string]any{
		"projectID": p, "aiSystemID": sys,
		"entries":   `["corteza::compose:module/7"]`,
		"oversight": `{"stop":"Kill switch","who":""}`,
		"profiling": "",
	})
	require.NoError(t, err)
	upd := fakes.aiSystems.updated[len(fakes.aiSystems.updated)-1]
	assert.Equal(t, &sysTypes.ProjectAiSystemOversight{Stop: "Kill switch"}, upd.Meta.Oversight)
	assert.Equal(t, "5", upd.Meta.Classification.Annex3)
	assert.Empty(t, upd.Meta.Classification.Profiling)
	assert.Equal(t, "Triage assistant", upd.Meta.Short)
	assert.Equal(t, []any{"corteza::compose:module/7"}, out["entries"])
	assert.Equal(t, []any{"profiling", "derog", "transp", "role"}, out["unanswered"], "clearing profiling asks it and the derogation again")

	_, err = reg.call(t, "system_project_ai_system_update", map[string]any{
		"projectID": p, "aiSystemID": sys, "entries": `["corteza::system:agent/9","module/3"]`,
	})
	require.Error(t, err)
	assert.Equal(t, []string{"corteza::compose:module/7"}, fakes.aiSystems.entries[90+draftProjectID], "a refused entry list changed the entries")

	_, err = reg.call(t, "system_project_ai_system_update", map[string]any{"projectID": p, "aiSystemID": sys, "role": "user"})
	require.Error(t, err)
	assert.Equal(t, []string{"corteza::compose:module/7"}, fakes.aiSystems.entries[90+draftProjectID], "an update without entries kept them")

	for name, args := range map[string]map[string]any{
		"an unknown oversight key":   {"oversight": `{"owner":"x"}`},
		"a practice not in the list": {"prohib": `["z"]`},
		"an unknown role":            {"role": "user"},
	} {
		args["projectID"], args["name"] = p, "X"
		_, err = reg.call(t, "system_project_ai_system_create", args)
		require.Error(t, err, name)
	}

	_, err = reg.call(t, "system_project_ai_system_create", map[string]any{"projectID": p, "name": "X", "entries": `["module/7"]`})
	require.Error(t, err)
	assert.Contains(t, err.Error(), `entry "module/7" was refused`)
	assert.Contains(t, err.Error(), "was recorded", "the caller learns the system exists")

	_, err = reg.call(t, "system_project_ai_system_lookup", map[string]any{"projectID": p, "aiSystemID": pid(90 + otherProjectID)})
	require.Error(t, err, "another project's AI system was read")

	out, err = reg.call(t, "system_project_ai_system_lookup", map[string]any{"projectID": p, "aiSystemID": sys})
	require.NoError(t, err)
	assert.Equal(t, "high", out["riskClass"])
}

func TestProjectRiskFrameworkLookupOfTheBuiltInNeedsNoProject(t *testing.T) {
	withRecordFakes(t)
	reg := projectTools(t)

	out, err := reg.call(t, "system_project_risk_framework_lookup", map[string]any{"handle": "rights"})
	require.NoError(t, err)
	assert.Equal(t, true, out["builtIn"])

	_, err = reg.call(t, "system_project_risk_framework_lookup", map[string]any{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "projectID")
}
