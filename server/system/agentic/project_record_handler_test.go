package agentic

import (
	"context"
	"encoding/json"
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
	h, ok := r.handlers[name]
	require.True(t, ok, "no tool %q", name)

	req := mcp.CallToolRequest{}
	req.Params.Arguments = args
	res, err := h(context.Background(), req)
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
	groups     *fakeRecords[sysTypes.ProjectPersonalDataGroup, sysTypes.ProjectPersonalDataGroupSet, sysTypes.ProjectPersonalDataGroupFilter]
	levels     *fakeRecords[sysTypes.ProjectFieldClassification, sysTypes.ProjectFieldClassificationSet, sysTypes.ProjectFieldClassificationFilter]
}

func (f recordFakes) writes() int {
	return f.policies.writes() + f.data.writes() + f.scenarios.writes() + f.frameworks.writes() + f.register.writes() + f.groups.writes() + f.levels.writes()
}

// withRecordFakes swaps every record service for an in-memory fake holding one
// fully filled record of each kind per project, with IDs 10+projectID (policy),
// 20+ (sensitive data), 30+ (scenario), 40+ (framework), 50+ (knowledge
// register), 60+ (personal data field group) and 70+ (field classification,
// of field "email" of module 7).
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
		gg []*sysTypes.ProjectPersonalDataGroup
		ll []*sysTypes.ProjectFieldClassification
	)
	for _, pid := range []uint64{draftProjectID, activeProjectID, otherProjectID} {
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
		gg = append(gg, &sysTypes.ProjectPersonalDataGroup{
			ID: 60 + pid, ProjectID: pid, Name: "Customer contact",
			Meta: sysTypes.ProjectPersonalDataGroupMeta{
				Picks:    []sysTypes.ProjectPersonalDataGroupPick{{ModuleID: "7", Fields: []string{"email", "phone"}}},
				Purposes: []sysTypes.ProjectPersonalDataGroupPurpose{{ID: "p1", Purpose: "Order updates", Basis: "contract", Retention: "2 years"}},
			},
		})
		ll = append(ll, &sysTypes.ProjectFieldClassification{
			ID: 70 + pid, ProjectID: pid, ModuleID: 7, FieldName: "email", Level: "confidential",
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
		groups: newFake[sysTypes.ProjectPersonalDataGroup, sysTypes.ProjectPersonalDataGroupSet, sysTypes.ProjectPersonalDataGroupFilter](
			func(r *sysTypes.ProjectPersonalDataGroup) uint64 { return r.ID }, func(r *sysTypes.ProjectPersonalDataGroup, id uint64) { r.ID = id }, gg...),
		levels: newFake[sysTypes.ProjectFieldClassification, sysTypes.ProjectFieldClassificationSet, sysTypes.ProjectFieldClassificationFilter](
			func(r *sysTypes.ProjectFieldClassification) uint64 { return r.ID }, func(r *sysTypes.ProjectFieldClassification, id uint64) { r.ID = id }, ll...),
	}

	origP, origD, origS, origF, origK, origG, origL := policyService, sensitiveDataService, riskScenarioService, riskFrameworkService, knowledgeRegisterService, personalDataGroupService, fieldClassificationService
	t.Cleanup(func() {
		policyService, sensitiveDataService, riskScenarioService, riskFrameworkService, knowledgeRegisterService, personalDataGroupService, fieldClassificationService = origP, origD, origS, origF, origK, origG, origL
	})
	policyService = func() sysService.ProjectPolicyService { return f.policies }
	sensitiveDataService = func() sysService.ProjectSensitiveDataService { return f.data }
	knowledgeRegisterService = func() sysService.ProjectKnowledgeRegisterService { return f.register }
	personalDataGroupService = func() sysService.ProjectPersonalDataGroupService { return f.groups }
	fieldClassificationService = func() sysService.ProjectFieldClassificationService { return f.levels }
	riskScenarioService = func() sysService.ProjectFriaScenarioService { return f.scenarios }
	riskFrameworkService = func() sysService.ProjectRiskFrameworkService { return f.frameworks }

	return f
}

func pid(id uint64) string { return idStr(id) }

func TestProjectRecordToolContracts(t *testing.T) {
	reg := projectTools(t)

	required := map[string][]string{
		"system_project_policy_lookup":               {"projectID"},
		"system_project_policy_create":               {"projectID", "title"},
		"system_project_policy_update":               {"projectID", "policyID"},
		"system_project_policy_delete":               {"projectID", "policyID"},
		"system_project_sensitive_data_lookup":       {"projectID"},
		"system_project_sensitive_data_create":       {"projectID", "name"},
		"system_project_sensitive_data_update":       {"projectID", "sensitiveDataID"},
		"system_project_sensitive_data_delete":       {"projectID", "sensitiveDataID"},
		"system_project_knowledge_register_lookup":   {"projectID"},
		"system_project_knowledge_register_create":   {"projectID", "name"},
		"system_project_knowledge_register_update":   {"projectID", "knowledgeRegisterID"},
		"system_project_knowledge_register_delete":   {"projectID", "knowledgeRegisterID"},
		"system_project_personal_data_lookup":        {"projectID"},
		"system_project_personal_data_create":        {"projectID", "name"},
		"system_project_personal_data_update":        {"projectID", "personalDataGroupID"},
		"system_project_personal_data_delete":        {"projectID", "personalDataGroupID"},
		"system_project_field_classification_lookup": {"projectID"},
		"system_project_field_classification_set":    {"projectID", "moduleID", "fieldName"},
		"system_project_risk_scenario_lookup":        {"projectID"},
		"system_project_risk_scenario_create":        {"projectID", "title"},
		"system_project_risk_scenario_update":        {"projectID", "riskScenarioID"},
		"system_project_risk_scenario_delete":        {"projectID", "riskScenarioID"},
		"system_project_risk_framework_lookup":       {"projectID"},
		"system_project_risk_framework_create":       {"projectID", "handle", "name"},
		"system_project_risk_framework_update":       {"projectID", "riskFrameworkID"},
		"system_project_risk_framework_delete":       {"projectID", "riskFrameworkID"},
		"system_project_member_lookup":               {"projectID"},
		"system_project_member_role_lookup":          {"projectID"},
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
		"system_project_policy_create":             {"projectID": p, "title": "X"},
		"system_project_policy_update":             {"projectID": p, "policyID": pid(10 + activeProjectID), "status": "active"},
		"system_project_policy_delete":             {"projectID": p, "policyID": pid(10 + activeProjectID)},
		"system_project_sensitive_data_create":     {"projectID": p, "name": "X"},
		"system_project_sensitive_data_update":     {"projectID": p, "sensitiveDataID": pid(20 + activeProjectID), "status": "active"},
		"system_project_sensitive_data_delete":     {"projectID": p, "sensitiveDataID": pid(20 + activeProjectID)},
		"system_project_knowledge_register_create": {"projectID": p, "name": "X"},
		"system_project_knowledge_register_update": {"projectID": p, "knowledgeRegisterID": pid(50 + activeProjectID), "status": "approved"},
		"system_project_knowledge_register_delete": {"projectID": p, "knowledgeRegisterID": pid(50 + activeProjectID)},
		"system_project_personal_data_create":      {"projectID": p, "name": "X"},
		"system_project_personal_data_update":      {"projectID": p, "personalDataGroupID": pid(60 + activeProjectID), "name": "Y"},
		"system_project_personal_data_delete":      {"projectID": p, "personalDataGroupID": pid(60 + activeProjectID)},
		"system_project_field_classification_set":  {"projectID": p, "moduleID": "7", "fieldName": "email", "level": "public"},
		"system_project_risk_scenario_create":      {"projectID": p, "title": "X"},
		"system_project_risk_scenario_update":      {"projectID": p, "riskScenarioID": pid(30 + activeProjectID), "severity": "low"},
		"system_project_risk_scenario_delete":      {"projectID": p, "riskScenarioID": pid(30 + activeProjectID)},
		"system_project_risk_framework_create":     {"projectID": p, "handle": "x", "name": "X"},
		"system_project_risk_framework_update":     {"projectID": p, "riskFrameworkID": pid(40 + activeProjectID), "name": "Y"},
		"system_project_risk_framework_delete":     {"projectID": p, "riskFrameworkID": pid(40 + activeProjectID)},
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

	t.Run("personal data: changing only the name keeps picks and purposes", func(t *testing.T) {
		fakes := withRecordFakes(t)
		out, err := projectTools(t).call(t, "system_project_personal_data_update", map[string]any{
			"projectID": pid(draftProjectID), "personalDataGroupID": pid(61), "name": "Claimant contact",
		})
		require.NoError(t, err)

		got := fakes.groups.updated[0]
		assert.Equal(t, "Claimant contact", got.Name)
		require.Len(t, got.Meta.Picks, 1)
		assert.Equal(t, "7", got.Meta.Picks[0].ModuleID)
		assert.Equal(t, []string{"email", "phone"}, got.Meta.Picks[0].Fields)
		require.Len(t, got.Meta.Purposes, 1)
		assert.Equal(t, "contract", got.Meta.Purposes[0].Basis)
		assert.Contains(t, out["url"], "/projects/1/context/sensitiveData")
	})

	t.Run("personal data: a basis is read by label and refused outside the vocabulary", func(t *testing.T) {
		fakes := withRecordFakes(t)
		reg := projectTools(t)
		_, err := reg.call(t, "system_project_personal_data_update", map[string]any{
			"projectID": pid(draftProjectID), "personalDataGroupID": pid(61),
			"picks":    `[{"moduleID":"8","fields":[" email ","","phone"]}]`,
			"purposes": `[{"id":"p2","purpose":"Fraud checks","basis":"Legitimate interests — Art. 6(1)(f)"},{"id":"p3","purpose":"Tax","basis":"Legal obligation"}]`,
		})
		require.NoError(t, err)
		got := fakes.groups.updated[0].Meta
		require.Len(t, got.Picks, 1)
		assert.Equal(t, "8", got.Picks[0].ModuleID)
		assert.Equal(t, []string{"email", "phone"}, got.Picks[0].Fields, "field names are trimmed and blanks dropped")
		require.Len(t, got.Purposes, 2)
		assert.Equal(t, "legitimate-interests", got.Purposes[0].Basis)
		assert.Equal(t, "legal-obligation", got.Purposes[1].Basis)

		_, err = reg.call(t, "system_project_personal_data_update", map[string]any{
			"projectID": pid(draftProjectID), "personalDataGroupID": pid(61), "purposes": `[{"purpose":"x","basis":"vibes"}]`,
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "legitimate-interests")

		_, err = reg.call(t, "system_project_personal_data_update", map[string]any{
			"projectID": pid(draftProjectID), "personalDataGroupID": pid(61), "picks": `[{"moduleID":"orders","fields":["email"]}]`,
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "picks[0].moduleID")
	})

	t.Run("field classification: set creates, changes and clears the field's one classification", func(t *testing.T) {
		fakes := withRecordFakes(t)
		reg := projectTools(t)

		out, err := reg.call(t, "system_project_field_classification_set", map[string]any{
			"projectID": pid(draftProjectID), "moduleID": "7", "fieldName": "phone", "level": "internal",
		})
		require.NoError(t, err)
		require.Len(t, fakes.levels.created, 1, "an unclassified field gets a new row")
		got := fakes.levels.created[0]
		assert.Equal(t, draftProjectID, got.ProjectID)
		assert.Equal(t, uint64(7), got.ModuleID)
		assert.Equal(t, "phone", got.FieldName)
		assert.Equal(t, "internal", got.Level)
		assert.Equal(t, "phone", out["fieldName"])
		assert.Contains(t, out["url"], "/projects/1/context/sensitiveData")

		out, err = reg.call(t, "system_project_field_classification_set", map[string]any{
			"projectID": pid(draftProjectID), "moduleID": "7", "fieldName": "email", "level": "Confidential",
		})
		require.NoError(t, err)
		require.Len(t, fakes.levels.updated, 1, "a classified field's row is changed, not duplicated")
		assert.Equal(t, uint64(71), fakes.levels.updated[0].ID)
		assert.Equal(t, "confidential", fakes.levels.updated[0].Level, "the level is read by label")
		assert.Equal(t, "71", out["fieldClassificationID"])

		_, err = reg.call(t, "system_project_field_classification_set", map[string]any{
			"projectID": pid(draftProjectID), "moduleID": "7", "fieldName": "email", "level": "restricted",
		})
		require.NoError(t, err)
		require.Len(t, fakes.levels.updated, 2)
		assert.Equal(t, "restricted", fakes.levels.updated[1].Level)
		assert.Equal(t, "confidential", fakes.levels.updated[0].Level, "the stored row is not changed in place")

		out, err = reg.call(t, "system_project_field_classification_set", map[string]any{
			"projectID": pid(draftProjectID), "moduleID": "7", "fieldName": "email", "level": "",
		})
		require.NoError(t, err)
		assert.Equal(t, []uint64{71}, fakes.levels.deleted, "an empty level removes the classification")
		assert.Contains(t, out["text"], "now unclassified")

		writes := fakes.writes()
		out, err = reg.call(t, "system_project_field_classification_set", map[string]any{
			"projectID": pid(draftProjectID), "moduleID": "8", "fieldName": "email",
		})
		require.NoError(t, err)
		assert.Equal(t, writes, fakes.writes(), "unclassifying an unclassified field writes nothing")
		assert.Contains(t, out["text"], "is unclassified")
	})

	t.Run("field classification: a level outside the vocabulary is refused", func(t *testing.T) {
		fakes := withRecordFakes(t)
		_, err := projectTools(t).call(t, "system_project_field_classification_set", map[string]any{
			"projectID": pid(draftProjectID), "moduleID": "7", "fieldName": "email", "level": "secret",
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "public, internal, confidential, restricted")
		assert.Zero(t, fakes.writes())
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

	t.Run("a list that is not JSON is refused", func(t *testing.T) {
		withRecordFakes(t)
		_, err := projectTools(t).call(t, "system_project_policy_create", map[string]any{
			"projectID": pid(draftProjectID), "title": "X", "clauses": "Purpose, Scope",
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "clauses must be a JSON array")
	})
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
		"personal data update":      {"system_project_personal_data_update", "personalDataGroupID", 61, func(f recordFakes) { f.groups.rows[61].DeletedAt = &now }, "personal data field group 61 was deleted"},
		"risk framework update":     {"system_project_risk_framework_update", "riskFrameworkID", 41, func(f recordFakes) { f.frameworks.rows[41].DeletedAt = &now }, "risk framework 41 was deleted"},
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
