package service

import (
	"context"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	automationTypes "github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/label"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// seedCloneModule adds a module to a project's namespace. Store-level on
// purpose: the compose service would drag in guards and DAL wiring the copy has
// no opinion about, and the copy only ever sees what is in the store.
//
// ProjectID is set the way compose sets it (from the namespace's project), so
// the clone has something to carry across wrongly if the repoint regresses.
func seedCloneModule(t *testing.T, s store.Storer, projectID, nsID uint64, handle, name string) *composeTypes.Module {
	t.Helper()

	m := &composeTypes.Module{
		ID:          nextID(),
		ProjectID:   projectID,
		NamespaceID: nsID,
		Handle:      handle,
		Name:        name,
		CreatedAt:   time.Now(),
	}
	require.NoError(t, store.CreateComposeModule(context.Background(), s, m))
	return m
}

// seedCloneTAQ adds an ng-automation. projectID 0 stands for one that lives
// outside any project — shared infrastructure the draft must keep using.
func seedCloneTAQ(t *testing.T, s store.Storer, projectID uint64, handle string) *automationTypes.NgAutomation {
	t.Helper()

	au := &automationTypes.NgAutomation{
		ID:        nextID(),
		ProjectID: projectID,
		Handle:    handle,
		Meta:      &automationTypes.NgAutomationMeta{Short: handle},
		CreatedAt: time.Now(),
	}
	require.NoError(t, store.CreateAutomationNgAutomation(context.Background(), s, au))
	return au
}

func seedCloneWorkflow(t *testing.T, s store.Storer, projectID uint64, handle string) *automationTypes.Workflow {
	t.Helper()

	wf := &automationTypes.Workflow{
		ID:        nextID(),
		ProjectID: projectID,
		Handle:    handle,
		Meta:      &automationTypes.WorkflowMeta{Name: handle},
		CreatedAt: time.Now(),
	}
	require.NoError(t, store.CreateAutomationWorkflow(context.Background(), s, wf))
	return wf
}

// loadCopiedAgent returns the single agent copied into a revision.
func loadCopiedAgent(t *testing.T, s store.Storer, projectID uint64) *types.Agent {
	t.Helper()

	aa, _, err := store.SearchAgents(context.Background(), s, types.AgentFilter{ProjectID: projectID})
	require.NoError(t, err)
	require.Len(t, aa, 1, "the revision must hold exactly one copied agent")
	return aa[0]
}

// TestCreateRevision_AgentReferencesFollowTheDraft is the bug this file exists
// for: agents were copied into the draft with every reference left pointing at
// the parent revision, so a draft agent read and wrote the LIVE namespace and
// modules — worse than not copying it at all.
//
// It pins all three outcomes a reference can have (see project_revision_clone.go):
// copied-with-the-revision refs are remapped, shared refs are left alone, and
// refs into the parent revision that nothing copies yet are dropped.
func TestCreateRevision_AgentReferencesFollowTheDraft(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()

	parent := seedRevisionProject(t, s, "project-revision-clone-refs")
	parentNs, err := store.LookupComposeNamespaceByID(ctx, s, parent.Config.NamespaceID)
	require.NoError(t, err)

	customers := seedCloneModule(t, s, parent.ID, parentNs.ID, "customers", "Customers")
	invoices := seedCloneModule(t, s, parent.ID, parentNs.ID, "invoices", "Invoices")

	ownedTAQ := seedCloneTAQ(t, s, parent.ID, "clone-refs-owned-taq")
	ownedTAQ.Labels = map[string]labelTypes.LabelValue{"tier": {Val: "silver"}}
	require.NoError(t, label.Create(ctx, s, ownedTAQ))
	sharedTAQ := seedCloneTAQ(t, s, 0, "clone-refs-shared-taq")
	ownedWf := seedCloneWorkflow(t, s, parent.ID, "clone-refs-owned-wf")
	sharedWf := seedCloneWorkflow(t, s, 0, "clone-refs-shared-wf")

	// An LLM provider is shared across projects, so its ID must survive the
	// copy untouched — the counter-example to everything else asserted here.
	const sharedProviderID = uint64(918273645)

	src := &types.Agent{
		ID:        nextID(),
		ProjectID: parent.ID,
		Handle:    "clone-refs-agent",
		Status:    "active",
		// A source that has been edited a few times; the copy is a new agent
		// and must not inherit the counter.
		Revision:  7,
		Meta:      types.AgentMeta{Short: "Reference carrier"},
		Execution: types.AgentExecution{Model: types.AgentExecutionModel{LLMProviderID: sharedProviderID}},
		Access: types.AgentAccess{
			Tools: []types.AgentAccessTool{
				{
					Name:  "compose_record_search",
					Allow: []types.AgentAccessAllow{{NamespaceID: parentNs.ID, ModuleIDs: types.AgentAccessIDList{customers.ID, invoices.ID}}},
				},
				{
					// No module ids: covers the whole namespace.
					Name:  "compose_module_lookup",
					Allow: []types.AgentAccessAllow{{NamespaceID: parentNs.ID}},
				},
				{Name: types.AgentMintedToolName(false, ownedTAQ.ID), Permission: "always", Description: "owned"},
				{Name: types.AgentMintedToolName(false, sharedTAQ.ID)},
				{Name: types.AgentMintedToolName(true, ownedWf.ID), Context: types.AgentAccessToolContext{Overrides: map[string]any{"queue": "urgent"}}},
				{Name: types.AgentMintedToolName(true, sharedWf.ID)},
			},
		},
		Labels:    map[string]labelTypes.LabelValue{"tier": {Val: "gold"}},
		CreatedAt: time.Now(),
	}
	require.NoError(t, store.CreateAgent(ctx, s, src))
	require.NoError(t, label.Create(ctx, s, src))

	rev, err := svc.CreateRevision(ctx, parent.ID)
	require.NoError(t, err)

	draftNs, err := store.LookupComposeNamespaceByID(ctx, s, rev.Config.NamespaceID)
	require.NoError(t, err)

	draftMods, _, err := store.SearchComposeModules(ctx, s, composeTypes.ModuleFilter{NamespaceID: draftNs.ID})
	require.NoError(t, err)
	draftModByHandle := make(map[string]uint64, len(draftMods))
	for _, m := range draftMods {
		draftModByHandle[m.Handle] = m.ID
	}
	require.Len(t, draftModByHandle, 2)

	cp := loadCopiedAgent(t, s, rev.ID)

	require.Equal(t, rev.ID, cp.ProjectID)
	require.NotEqual(t, src.ID, cp.ID)
	require.Equal(t, src.Handle, cp.Handle, "the publish diff matches across revisions on kind + handle")
	require.Equal(t, 1, cp.Revision, "a copy is a new agent on its first version")

	// Compose refs: remapped onto the clone.
	require.Equal(t, draftNs.ID, cp.Access.Tools[0].Allow[0].NamespaceID)
	require.Equal(t,
		types.AgentAccessIDList{draftModByHandle["customers"], draftModByHandle["invoices"]},
		cp.Access.Tools[0].Allow[0].ModuleIDs,
	)

	// A namespace-wide entry stays namespace-wide, on the draft's namespace.
	require.Equal(t, draftNs.ID, cp.Access.Tools[1].Allow[0].NamespaceID)
	require.Empty(t, cp.Access.Tools[1].Allow[0].ModuleIDs)

	// Shared refs: untouched.
	require.Equal(t, sharedProviderID, cp.Execution.Model.LLMProviderID)

	// The parent's own TAQ is copied by the branch now, so the agent's binding
	// follows the copy rather than being dropped — the shared one still points
	// at the same row it always did.
	draftTAQs, _, err := store.SearchAutomationNgAutomations(ctx, s, automationTypes.NgAutomationFilter{
		ProjectID: rev.ID,
		Disabled:  filter.StateInclusive,
	})
	require.NoError(t, err)
	require.Len(t, draftTAQs, 1)
	require.NotEqual(t, ownedTAQ.ID, draftTAQs[0].ID)
	require.Equal(t, ownedTAQ.Handle, draftTAQs[0].Handle, "the publish diff matches on kind + handle")
	require.NoError(t, label.Load(ctx, s, draftTAQs[0]))
	require.Equal(t, map[string]labelTypes.LabelValue{"tier": {Val: "silver"}}, draftTAQs[0].Labels)

	// The parent's own workflow is copied too; the binding follows the copy.
	draftWf, err := store.LookupAutomationWorkflowByProjectIDHandle(ctx, s, rev.ID, ownedWf.Handle)
	require.NoError(t, err)
	require.NotEqual(t, ownedWf.ID, draftWf.ID)

	// TAQ and workflow grants are renamed onto the copies, keeping the rest of
	// the entry; the shared ones keep their names.
	require.Len(t, cp.Access.Tools, 6)
	require.Equal(t, types.AgentAccessTool{
		Name: types.AgentMintedToolName(false, draftTAQs[0].ID), Permission: "always", Description: "owned",
	}, cp.Access.Tools[2])
	require.Equal(t, types.AgentMintedToolName(false, sharedTAQ.ID), cp.Access.Tools[3].Name)
	require.Equal(t, types.AgentMintedToolName(true, draftWf.ID), cp.Access.Tools[4].Name)
	require.Equal(t, map[string]any{"queue": "urgent"}, cp.Access.Tools[4].Context.Overrides)
	require.Equal(t, types.AgentMintedToolName(true, sharedWf.ID), cp.Access.Tools[5].Name)

	require.NoError(t, label.Load(ctx, s, cp))
	require.Equal(t, map[string]labelTypes.LabelValue{"tier": {Val: "gold"}}, cp.Labels)
}

// TestCreateRevision_ClonedResourcesBelongToTheDraft covers the other half of
// what a branch has to repoint. The envoy clone re-points every child at the
// new namespace but copies ProjectID across verbatim, so the draft's modules
// still claimed to belong to the parent — which made the draft look empty to
// everything that enumerates a project by ProjectID (the resource graph, and
// the deployment plan built on it) and made the parent look like it held every
// resource twice.
func TestCreateRevision_ClonedResourcesBelongToTheDraft(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()

	parent := seedRevisionProject(t, s, "project-revision-clone-scope")
	parentNs, err := store.LookupComposeNamespaceByID(ctx, s, parent.Config.NamespaceID)
	require.NoError(t, err)

	seedCloneModule(t, s, parent.ID, parentNs.ID, "scope-customers", "Customers")

	rev, err := svc.CreateRevision(ctx, parent.ID)
	require.NoError(t, err)

	draftMods, _, err := store.SearchComposeModules(ctx, s, composeTypes.ModuleFilter{ProjectID: rev.ID})
	require.NoError(t, err)
	require.Len(t, draftMods, 1, "the draft's own modules must be findable by its project id")
	require.Equal(t, rev.Config.NamespaceID, draftMods[0].NamespaceID)

	parentMods, _, err := store.SearchComposeModules(ctx, s, composeTypes.ModuleFilter{ProjectID: parent.ID})
	require.NoError(t, err)
	require.Len(t, parentMods, 1, "the parent must not gain a second copy of its own module")
	require.Equal(t, parentNs.ID, parentMods[0].NamespaceID)
}

// TestCreateRevision_AgentCopyLeavesTheSourceAlone guards the deep copy. The
// remap writes into Access.Tools[].Allow and the tool names, which a
// plain struct copy still shares with the source — so remapping the copy would
// silently repoint the PARENT revision's agent at the draft, i.e. break the
// live project as a side effect of branching it.
func TestCreateRevision_AgentCopyLeavesTheSourceAlone(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()

	parent := seedRevisionProject(t, s, "project-revision-clone-source")
	parentNs, err := store.LookupComposeNamespaceByID(ctx, s, parent.Config.NamespaceID)
	require.NoError(t, err)

	customers := seedCloneModule(t, s, parent.ID, parentNs.ID, "source-customers", "Customers")
	ownedTAQ := seedCloneTAQ(t, s, parent.ID, "clone-source-owned-taq")

	src := &types.Agent{
		ID:        nextID(),
		ProjectID: parent.ID,
		Handle:    "clone-source-agent",
		Status:    "active",
		Access: types.AgentAccess{
			Tools: []types.AgentAccessTool{{
				Name:  "compose_record_search",
				Allow: []types.AgentAccessAllow{{NamespaceID: parentNs.ID, ModuleIDs: types.AgentAccessIDList{customers.ID}}},
			}, {Name: types.AgentMintedToolName(false, ownedTAQ.ID)}},
		},
		CreatedAt: time.Now(),
	}
	require.NoError(t, store.CreateAgent(ctx, s, src))

	_, err = svc.CreateRevision(ctx, parent.ID)
	require.NoError(t, err)

	reloaded, err := store.LookupAgentByID(ctx, s, src.ID)
	require.NoError(t, err)

	require.Equal(t, parentNs.ID, reloaded.Access.Tools[0].Allow[0].NamespaceID)
	require.Equal(t, types.AgentAccessIDList{customers.ID}, reloaded.Access.Tools[0].Allow[0].ModuleIDs)
	require.Equal(t, types.AgentMintedToolName(false, ownedTAQ.ID), reloaded.Access.Tools[1].Name)
}

// TestCreateRevision_AgentAllowNarrowsRatherThanWidens covers the one case
// where dropping a module id is not enough: an allow entry with an EMPTY
// module list covers every module in its namespace (checkAllow, in
// system/agentic/policy), so emptying a scoped entry would hand the copy
// BROADER access than the source had. The entry has to go instead.
//
// The unmappable module here has no handle, which is the only thing the two
// namespaces are matched on — so it is provably part of the parent revision
// and provably has no counterpart in the draft.
func TestCreateRevision_AgentAllowNarrowsRatherThanWidens(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()

	parent := seedRevisionProject(t, s, "project-revision-clone-narrow")
	parentNs, err := store.LookupComposeNamespaceByID(ctx, s, parent.Config.NamespaceID)
	require.NoError(t, err)

	unmappable := seedCloneModule(t, s, parent.ID, parentNs.ID, "", "No handle")

	src := &types.Agent{
		ID:        nextID(),
		ProjectID: parent.ID,
		Handle:    "clone-narrow-agent",
		Status:    "active",
		Access: types.AgentAccess{
			Tools: []types.AgentAccessTool{{
				Name:  "compose_record_search",
				Allow: []types.AgentAccessAllow{{NamespaceID: parentNs.ID, ModuleIDs: types.AgentAccessIDList{unmappable.ID}}},
			}},
		},
		CreatedAt: time.Now(),
	}
	require.NoError(t, store.CreateAgent(ctx, s, src))

	rev, err := svc.CreateRevision(ctx, parent.ID)
	require.NoError(t, err)

	cp := loadCopiedAgent(t, s, rev.ID)
	require.Empty(t, cp.Access.Tools[0].Allow,
		"an allow entry left with no modules must be dropped, not kept as a namespace-wide grant")
}

// TestCreateRevision_CopiesEveryProjectScopedKind walks a branch end to end
// across every kind the copy carries, and checks the one thing that matters for
// each of them: that its references name the DRAFT's resources.
//
// The failure this guards against is not "the draft is missing something" — it
// is worse than that. A draft holding a copy that still names the parent's
// connection, module or agent looks complete in the editor and drives the LIVE
// revision the moment it runs.
// everyKindFixture is a project holding one of every kind a version carries,
// with the references between them.
type everyKindFixture struct {
	parent     *types.Project
	orders     *composeTypes.Module
	conn       *types.ConfiguredConnection
	agent      *types.Agent
	taq        *automationTypes.NgAutomation
	chatbot    *types.Chatbot
	aiSystem   *types.ProjectAiSystem
	formClient uint64
}

const connectorID = 42

func seedEveryProjectKind(t *testing.T, s store.Storer, handle string) everyKindFixture {
	t.Helper()
	ctx := context.Background()

	parent := seedRevisionProject(t, s, handle)
	parentNs, err := store.LookupComposeNamespaceByID(ctx, s, parent.Config.NamespaceID)
	require.NoError(t, err)

	orders := seedCloneModule(t, s, parent.ID, parentNs.ID, "orders", "Orders")

	// A configured connection, with the labels beforeCreate stamps on it.
	conn := &types.ConfiguredConnection{
		ID:           nextID(),
		ProjectID:    parent.ID,
		ConnectionID: connectorID,
		Name:         "Warehouse",
		Status:       "installed",
		Config:       types.ConfiguredConnectionConfig{NamespaceID: parentNs.ID},
		Labels:       map[string]labelTypes.LabelValue{"human/connection-id": {Val: "42"}},
		CreatedAt:    time.Now(),
	}
	require.NoError(t, store.CreateConfiguredConnection(ctx, s, conn))
	require.NoError(t, label.Create(ctx, s, conn))

	agent := &types.Agent{
		ID:        nextID(),
		ProjectID: parent.ID,
		Handle:    "kinds-agent",
		Status:    "active",
		CreatedAt: time.Now(),
	}
	require.NoError(t, store.CreateAgent(ctx, s, agent))

	// A TAQ carrying all three reference shapes a step can hold: a configured
	// connection a connector step calls, a module named by a constant argument,
	// and an agent — which is the reference the copy order cannot serve
	// directly, since agents are copied after TAQs. The connector in the step's
	// ref is global and stays.
	taq := &automationTypes.NgAutomation{
		ID:        nextID(),
		ProjectID: parent.ID,
		Handle:    "kinds-taq",
		Meta:      &automationTypes.NgAutomationMeta{Short: "kinds-taq"},
		Steps: automationTypes.NgAutomationStepSet{
			{ID: nextID(), Ref: fmt.Sprintf("conn_%d_list", connectorID), Arguments: []*automationTypes.Expr{
				{Target: "configurationID", Value: strconv.FormatUint(conn.ID, 10)},
			}},
			{ID: nextID(), Ref: "composeRecordsSearch", Arguments: []*automationTypes.Expr{
				{Target: "module", Value: strconv.FormatUint(orders.ID, 10)},
				{Target: "namespace", Value: strconv.FormatUint(parentNs.ID, 10)},
			}},
			{ID: nextID(), Ref: "agentRun", Arguments: []*automationTypes.Expr{
				{Target: "agentID", Value: strconv.FormatUint(agent.ID, 10)},
			}},
		},
		CreatedAt: time.Now(),
	}
	require.NoError(t, store.CreateAutomationNgAutomation(ctx, s, taq))

	hook := resourceref.KindNgAutomation + "/" + strconv.FormatUint(taq.ID, 10)
	chatbot := &types.Chatbot{
		ID:        nextID(),
		ProjectID: parent.ID,
		Handle:    "kinds-chatbot",
		Name:      "Kinds",
		WidgetKey: "kinds-original-widget-key-" + handle,
		Handoff: types.ChatbotHandoff{
			Automation: types.ChatbotHandoffAutomation{
				OnRequested: types.ChatbotAutomationHook{Automation: hook},
			},
		},
		Scenarios: types.ChatbotScenarios{{
			ID:      "s1",
			Type:    "agent",
			AgentID: agent.ID,
			Automation: types.ChatbotScenarioAutomation{
				After: types.ChatbotAutomationHook{Automation: hook},
			},
		}},
		CreatedAt: time.Now(),
	}
	require.NoError(t, store.CreateChatbot(ctx, s, chatbot))

	aiSystem := &types.ProjectAiSystem{
		ID:        nextID(),
		ProjectID: parent.ID,
		Handle:    "kinds-system",
		RiskClass: "high",
		CreatedAt: time.Now(),
	}
	require.NoError(t, store.CreateProjectAiSystem(ctx, s, aiSystem))
	require.NoError(t, store.CreateProjectAiSystemEntry(ctx, s, &types.ProjectAiSystemEntry{
		ID:                nextID(),
		ProjectAiSystemID: aiSystem.ID,
		ResourceRef:       resourceref.KindAgent + "/" + strconv.FormatUint(agent.ID, 10),
		CreatedAt:         time.Now(),
	}))
	require.NoError(t, store.CreateProjectFriaScenario(ctx, s, &types.ProjectFriaScenario{
		ID:        nextID(),
		ProjectID: parent.ID,
		Title:     "Wrongful refusal",
		Severity:  "high",
		// The second ID is no system of the parent's, so the draft has no copy.
		Meta:      types.ProjectFriaScenarioMeta{Framework: "kinds-framework", Kind: "harm", AiSystemIDs: []uint64{aiSystem.ID, nextID()}},
		CreatedAt: time.Now(),
	}))
	parentScenarios, _, scnErr := store.SearchProjectFriaScenarios(ctx, s, types.ProjectFriaScenarioFilter{ProjectID: parent.ID})
	require.NoError(t, scnErr)
	parentEnforcement := &types.ProjectRuntimeEnforcement{
		ID:             nextID(),
		ProjectID:      parent.ID,
		Title:          "Personal data in agent replies",
		Status:         "active",
		Action:         "block",
		Matching:       "stem",
		AiSystemID:     aiSystem.ID,
		RiskScenarioID: parentScenarios[0].ID,
		ResourceRef:    resourceref.KindAgent + "/" + strconv.FormatUint(agent.ID, 10),
		Meta:           types.ProjectRuntimeEnforcementMeta{Terms: []string{"date of birth"}},
		CreatedAt:      time.Now(),
	}
	require.NoError(t, store.CreateProjectRuntimeEnforcement(ctx, s, parentEnforcement))
	require.NoError(t, store.CreateProjectMonitoringRule(ctx, s, &types.ProjectMonitoringRule{
		ID:             nextID(),
		ProjectID:      parent.ID,
		Name:           "Repeated disclosure attempts",
		Status:         "active",
		Pattern:        "strict-seq",
		RiskScenarioID: parentScenarios[0].ID,
		Meta: types.ProjectMonitoringRuleMeta{WindowN: 1, WindowUnit: "hours", Steps: []types.ProjectMonitoringRuleStep{
			{Event: "system:project-runtime-enforcement.trigger", Target: types.ProjectRuntimeEnforcementResourceType + "/" + strconv.FormatUint(parentEnforcement.ID, 10)},
			{Event: "compose:record.update", Target: resourceref.KindComposeModule + "/" + strconv.FormatUint(orders.ID, 10), Scope: "orders edited"},
			{Event: "compose:record.lookup", Target: resourceref.KindComposeModule + "/" + strconv.FormatUint(nextID(), 10)},
		}, Actions: []types.ProjectMonitoringRuleAction{{ID: "7", Type: types.ProjectRequestIncident}}},
		CreatedAt: time.Now(),
	}))
	require.NoError(t, store.CreateProjectRiskFramework(ctx, s, &types.ProjectRiskFramework{
		ID:        nextID(),
		ProjectID: parent.ID,
		Handle:    "kinds-framework",
		Name:      "Kinds framework",
		Meta:      types.ProjectRiskFrameworkMeta{Chapters: []string{"Safety"}},
		CreatedAt: time.Now(),
	}))
	require.NoError(t, store.CreateLabelDefinition(ctx, s, &types.LabelDefinition{
		ID:        nextID(),
		ProjectID: parent.ID,
		Key:       "onboarding",
		Name:      "Onboarding",
		Color:     "teal",
		Icon:      "pi pi-flag",
		CreatedAt: time.Now(),
	}))
	require.NoError(t, store.CreateProjectPolicy(ctx, s, &types.ProjectPolicy{
		ID:        nextID(),
		ProjectID: parent.ID,
		Title:     "Acceptable use",
		Category:  "use-conduct",
		Meta:      types.ProjectPolicyMeta{Clauses: []string{"Be kind"}},
		CreatedAt: time.Now(),
	}))
	require.NoError(t, store.CreateProjectSensitiveData(ctx, s, &types.ProjectSensitiveData{
		ID:        nextID(),
		ProjectID: parent.ID,
		Name:      "Customer email",
		Level:     "confidential",
		Meta: types.ProjectSensitiveDataMeta{
			Countries: []string{"SI"},
			Locations: []types.ProjectSensitiveDataLocation{
				{ID: "l1", Kind: "database-field", Place: "Orders", ModuleID: strconv.FormatUint(orders.ID, 10), Field: "email"},
			},
		},
		CreatedAt: time.Now(),
	}))
	require.NoError(t, store.CreateProjectDpia(ctx, s, &types.ProjectDpia{
		ID:        nextID(),
		ProjectID: parent.ID,
		Name:      "Order fulfilment",
		Basis:     "b",
		Result:    types.DpiaRequired,
		Meta: types.ProjectDpiaMeta{
			Purpose: "Ship orders",
			Resources: []string{
				resourceref.KindComposeModule + "/" + strconv.FormatUint(orders.ID, 10),
				resourceref.KindAgent + "/" + strconv.FormatUint(agent.ID, 10),
			},
			Classification: &types.ProjectDpiaClassification{PdCats: []string{"identity"}, Mand: []string{"a"}},
		},
		CreatedAt: time.Now(),
	}))
	formClient := nextID()
	require.NoError(t, store.CreateProjectExternalForm(ctx, s, &types.ProjectExternalForm{
		ID:        nextID(),
		ProjectID: parent.ID,
		Name:      "Supplier registration",
		Access:    types.ExternalAccessPublic,
		ClientID:  formClient,
		Meta: types.ProjectExternalFormMeta{
			Controls: []string{"https", "bot"},
			Source:   types.ProjectExternalSource{Version: "v1", Repo: "https://git.example.com/f", Ref: "v1"},
		},
		CreatedAt: time.Now(),
	}))
	require.NoError(t, store.CreateProjectPwa(ctx, s, &types.ProjectPwa{
		ID:        nextID(),
		ProjectID: parent.ID,
		Name:      "Field inspections",
		Access:    types.ExternalAccessSignIn,
		ClientID:  formClient,
		Meta: types.ProjectPwaMeta{
			Stores: []types.ProjectPwaStore{{Name: "inspections", Kind: types.PwaStoreIndexedDB, Encryption: types.PwaEncryptionSession}},
		},
		CreatedAt: time.Now(),
	}))
	require.NoError(t, store.CreateProjectCdn(ctx, s, &types.ProjectCdn{
		ID:         nextID(),
		ProjectID:  parent.ID,
		Name:       "Hugging Face",
		Status:     types.CdnStatusApproved,
		AiSystemID: aiSystem.ID,
		Meta:       types.ProjectCdnMeta{Hosts: []string{"https://cdn-lfs.huggingface.co"}, AI: true, ApproverID: "7"},
		CreatedAt:  time.Now(),
	}))
	parent.Config.CdnjsOff = true
	require.NoError(t, store.UpdateProject(ctx, s, parent))
	require.NoError(t, store.CreateProjectKnowledgeRegister(ctx, s, &types.ProjectKnowledgeRegister{
		ID:        nextID(),
		ProjectID: parent.ID,
		Name:      "Help centre",
		Status:    "approved",
		Meta: types.ProjectKnowledgeRegisterMeta{
			Languages: []string{"English"},
			Reviews:   []types.ProjectKnowledgeRegisterReview{{ID: "r1", Title: "Accuracy", Status: "open"}},
		},
		CreatedAt: time.Now(),
	}))

	role := &types.Role{
		ID:        nextID(),
		ProjectID: parent.ID,
		Handle:    fmt.Sprintf("proj_%d_reviewer", parent.ID),
		Name:      "Reviewer",
		Meta:      &types.RoleMeta{},
		CreatedAt: time.Now(),
	}
	require.NoError(t, store.CreateRole(ctx, s, role))
	require.NoError(t, store.CreateRoleMember(ctx, s, &types.RoleMember{RoleID: role.ID, Resource: "12345"}))
	require.NoError(t, store.CreateRbacRule(ctx, s,
		&rbac.Rule{
			RoleID:    role.ID,
			Resource:  fmt.Sprintf("corteza::compose:module/%d/%d", parentNs.ID, orders.ID),
			Operation: "read",
			Access:    rbac.Allow,
		},
		// Names nothing the revision owns: it must survive untouched.
		&rbac.Rule{RoleID: role.ID, Resource: "corteza::system:user/*", Operation: "read", Access: rbac.Allow},
	))

	return everyKindFixture{parent: parent, orders: orders, conn: conn, agent: agent, taq: taq, chatbot: chatbot, aiSystem: aiSystem, formClient: formClient}
}

func TestCreateRevision_CopiesEveryProjectScopedKind(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()

	fx := seedEveryProjectKind(t, s, "project-revision-clone-kinds")
	parent, orders, conn, agent, taq, chatbot, aiSystem, formClient := fx.parent, fx.orders, fx.conn, fx.agent, fx.taq, fx.chatbot, fx.aiSystem, fx.formClient

	rev, err := svc.CreateRevision(ctx, parent.ID)
	require.NoError(t, err)

	draftNs, err := store.LookupComposeNamespaceByID(ctx, s, rev.Config.NamespaceID)
	require.NoError(t, err)
	draftMods, _, err := store.SearchComposeModules(ctx, s, composeTypes.ModuleFilter{NamespaceID: draftNs.ID})
	require.NoError(t, err)
	require.Len(t, draftMods, 1)
	draftOrders := draftMods[0]

	// Connection: repointed at the draft's namespace, labels carried.
	draftConns, _, err := store.SearchConfiguredConnections(ctx, s, types.ConfiguredConnectionFilter{ProjectID: rev.ID})
	require.NoError(t, err)
	require.Len(t, draftConns, 1)
	draftConn := draftConns[0]
	require.NotEqual(t, conn.ID, draftConn.ID)
	require.Equal(t, draftNs.ID, draftConn.Config.NamespaceID)
	require.NoError(t, label.Load(ctx, s, draftConn))
	require.Equal(t, "42", draftConn.Labels["human/connection-id"].Val)

	// TAQ: every step reference follows the draft, including the agent one,
	// which is only resolvable after the agents pass has run.
	draftTAQs, _, err := store.SearchAutomationNgAutomations(ctx, s, automationTypes.NgAutomationFilter{
		ProjectID: rev.ID,
		Disabled:  filter.StateInclusive,
	})
	require.NoError(t, err)
	require.Len(t, draftTAQs, 1)
	draftTAQ := draftTAQs[0]
	require.Equal(t, taq.Handle, draftTAQ.Handle)

	draftAgent := loadCopiedAgent(t, s, rev.ID)

	require.Equal(t, fmt.Sprintf("conn_%d_list", connectorID), draftTAQ.Steps[0].Ref)
	require.Equal(t, strconv.FormatUint(draftConn.ID, 10), draftTAQ.Steps[0].Arguments[0].Value)
	require.Equal(t, strconv.FormatUint(draftOrders.ID, 10), draftTAQ.Steps[1].Arguments[0].Value)
	require.Equal(t, strconv.FormatUint(draftNs.ID, 10), draftTAQ.Steps[1].Arguments[1].Value)
	require.Equal(t, strconv.FormatUint(draftAgent.ID, 10), draftTAQ.Steps[2].Arguments[0].Value)

	// …and the parent's own TAQ is left exactly as it was. The steps are a slice
	// of POINTERS, so a shallow copy would have rewritten these in place.
	srcTAQ, err := store.LookupAutomationNgAutomationByID(ctx, s, taq.ID)
	require.NoError(t, err)
	require.Equal(t, strconv.FormatUint(conn.ID, 10), srcTAQ.Steps[0].Arguments[0].Value)
	require.Equal(t, strconv.FormatUint(orders.ID, 10), srcTAQ.Steps[1].Arguments[0].Value)
	require.Equal(t, strconv.FormatUint(agent.ID, 10), srcTAQ.Steps[2].Arguments[0].Value)

	// Chatbot: same handle (the publish diff needs it), a FRESH widget key (the
	// live one still holds the canonical one), agent + hooks repointed.
	draftBots, _, err := store.SearchChatbots(ctx, s, types.ChatbotFilter{ProjectID: rev.ID})
	require.NoError(t, err)
	require.Len(t, draftBots, 1)
	draftBot := draftBots[0]
	require.Equal(t, chatbot.Handle, draftBot.Handle)
	require.NotEmpty(t, draftBot.WidgetKey)
	require.NotEqual(t, chatbot.WidgetKey, draftBot.WidgetKey, "the embed id stays with the live chatbot until publish")
	require.Equal(t, draftAgent.ID, draftBot.Scenarios[0].AgentID)

	draftHook := resourceref.KindNgAutomation + "/" + strconv.FormatUint(draftTAQ.ID, 10)
	require.Equal(t, draftHook, draftBot.Handoff.Automation.OnRequested.Automation)
	require.Equal(t, draftHook, draftBot.Scenarios[0].Automation.After.Automation)

	srcBot, err := store.LookupChatbotByID(ctx, s, chatbot.ID)
	require.NoError(t, err)
	require.Equal(t, agent.ID, srcBot.Scenarios[0].AgentID, "the copy must not repoint the live chatbot")

	// AI system, its entries and the FRIA scenarios assessed against it: all
	// per-revision, all rebound to the draft's own rows.
	draftSystems, _, err := store.SearchProjectAiSystems(ctx, s, types.ProjectAiSystemFilter{ProjectID: rev.ID})
	require.NoError(t, err)
	require.Len(t, draftSystems, 1)
	draftSystem := draftSystems[0]
	require.Equal(t, aiSystem.Handle, draftSystem.Handle)

	draftEntries, _, err := store.SearchProjectAiSystemEntrys(ctx, s, types.ProjectAiSystemEntryFilter{
		ProjectAiSystemID: draftSystem.ID,
	})
	require.NoError(t, err)
	require.Len(t, draftEntries, 1)
	require.Equal(t,
		resourceref.KindAgent+"/"+strconv.FormatUint(draftAgent.ID, 10),
		draftEntries[0].ResourceRef,
	)

	draftScenarios, _, err := store.SearchProjectFriaScenarios(ctx, s, types.ProjectFriaScenarioFilter{ProjectID: rev.ID})
	require.NoError(t, err)
	require.Len(t, draftScenarios, 1)
	require.Equal(t, []uint64{draftSystem.ID}, []uint64(draftScenarios[0].Meta.AiSystemIDs))
	require.Equal(t, "kinds-framework", draftScenarios[0].Meta.Framework)

	// Runtime enforcement: per revision, checking the draft's copy of the agent
	// under the draft's AI system and scenario.
	draftEnforcements, _, err := store.SearchProjectRuntimeEnforcements(ctx, s, types.ProjectRuntimeEnforcementFilter{ProjectID: rev.ID})
	require.NoError(t, err)
	require.Len(t, draftEnforcements, 1)
	require.Equal(t, draftSystem.ID, draftEnforcements[0].AiSystemID)
	require.Equal(t, draftScenarios[0].ID, draftEnforcements[0].RiskScenarioID)
	require.Equal(t,
		resourceref.KindAgent+"/"+strconv.FormatUint(draftAgent.ID, 10),
		draftEnforcements[0].ResourceRef,
	)
	require.Equal(t, []string{"date of birth"}, draftEnforcements[0].Meta.Terms)

	// Monitoring rules: per revision, watching the draft's scenario and the
	// draft's copies of what each step names; a target with no copy clears.
	draftMonitoringRules, _, err := store.SearchProjectMonitoringRules(ctx, s, types.ProjectMonitoringRuleFilter{ProjectID: rev.ID})
	require.NoError(t, err)
	require.Len(t, draftMonitoringRules, 1)
	require.Equal(t, draftScenarios[0].ID, draftMonitoringRules[0].RiskScenarioID)
	require.Equal(t, []types.ProjectMonitoringRuleStep{
		{Event: "system:project-runtime-enforcement.trigger", Target: types.ProjectRuntimeEnforcementResourceType + "/" + strconv.FormatUint(draftEnforcements[0].ID, 10)},
		{Event: "compose:record.update", Target: resourceref.KindComposeModule + "/" + strconv.FormatUint(draftOrders.ID, 10), Scope: "orders edited"},
		{Event: "compose:record.lookup"},
	}, draftMonitoringRules[0].Meta.Steps)
	require.Equal(t, "7", draftMonitoringRules[0].Meta.Actions[0].ID, "an action keeps its ID, which its open request is found by")

	// Risk frameworks, policies and the sensitive data register: per revision,
	// copied with their meta; scenarios keep naming the framework by handle.
	draftFrameworks, _, err := store.SearchProjectRiskFrameworks(ctx, s, types.ProjectRiskFrameworkFilter{ProjectID: rev.ID})
	require.NoError(t, err)
	require.Len(t, draftFrameworks, 1)
	require.Equal(t, "kinds-framework", draftFrameworks[0].Handle)
	require.Equal(t, []string{"Safety"}, draftFrameworks[0].Meta.Chapters)

	draftPolicies, _, err := store.SearchProjectPolicys(ctx, s, types.ProjectPolicyFilter{ProjectID: rev.ID})
	require.NoError(t, err)
	require.Len(t, draftPolicies, 1)
	require.Equal(t, []string{"Be kind"}, draftPolicies[0].Meta.Clauses)

	// The project's own labels: per revision, under the same keys.
	draftLabels, _, err := store.SearchLabelDefinitions(ctx, s, types.LabelDefinitionFilter{ProjectID: rev.ID})
	require.NoError(t, err)
	require.Len(t, draftLabels, 1)
	require.Equal(t, "onboarding", draftLabels[0].Key)
	require.Equal(t, "teal", draftLabels[0].Color)

	draftData, _, err := store.SearchProjectSensitiveDatas(ctx, s, types.ProjectSensitiveDataFilter{ProjectID: rev.ID})
	require.NoError(t, err)
	require.Len(t, draftData, 1)
	require.Equal(t, []string{"SI"}, draftData[0].Meta.Countries)
	// A database-field location names the draft's own module.
	require.Equal(t, strconv.FormatUint(draftOrders.ID, 10), draftData[0].Meta.Locations[0].ModuleID)

	// DPIA processes: per revision, their resources repointed at the draft's
	// own copies.
	draftDpias, _, err := store.SearchProjectDpias(ctx, s, types.ProjectDpiaFilter{ProjectID: rev.ID})
	require.NoError(t, err)
	require.Len(t, draftDpias, 1)
	require.Equal(t, types.DpiaRequired, draftDpias[0].Result)
	require.Equal(t, "Ship orders", draftDpias[0].Meta.Purpose)
	require.Equal(t, []string{
		resourceref.KindComposeModule + "/" + strconv.FormatUint(draftOrders.ID, 10),
		resourceref.KindAgent + "/" + strconv.FormatUint(draftAgent.ID, 10),
	}, draftDpias[0].Meta.Resources)

	// External forms: per revision, the chain's auth client kept.
	draftForms, _, err := store.SearchProjectExternalForms(ctx, s, types.ProjectExternalFormFilter{ProjectID: rev.ID})
	require.NoError(t, err)
	require.Len(t, draftForms, 1)
	require.Equal(t, formClient, draftForms[0].ClientID)
	require.Equal(t, []string{"https", "bot"}, draftForms[0].Meta.Controls)
	require.Equal(t, "v1", draftForms[0].Meta.Source.Ref)

	// PWAs: per revision, their stores with them.
	draftPwas, _, err := store.SearchProjectPwas(ctx, s, types.ProjectPwaFilter{ProjectID: rev.ID})
	require.NoError(t, err)
	require.Len(t, draftPwas, 1)
	require.Equal(t, formClient, draftPwas[0].ClientID)
	require.Equal(t, "inspections", draftPwas[0].Meta.Stores[0].Name)

	// CDNs: per revision, pointing at the draft's own AI system; the cdnjs
	// switch goes with the version.
	draftCdns, _, err := store.SearchProjectCdns(ctx, s, types.ProjectCdnFilter{ProjectID: rev.ID})
	require.NoError(t, err)
	require.Len(t, draftCdns, 1)
	require.Equal(t, draftSystem.ID, draftCdns[0].AiSystemID)
	require.Equal(t, []string{"https://cdn-lfs.huggingface.co"}, draftCdns[0].Meta.Hosts)
	require.Equal(t, "7", draftCdns[0].Meta.ApproverID)
	require.True(t, rev.Config.CdnjsOff)

	draftRegister, _, err := store.SearchProjectKnowledgeRegisters(ctx, s, types.ProjectKnowledgeRegisterFilter{ProjectID: rev.ID})
	require.NoError(t, err)
	require.Len(t, draftRegister, 1)
	require.Equal(t, "approved", draftRegister[0].Status)
	require.Equal(t, "Accuracy", draftRegister[0].Meta.Reviews[0].Title)

	// Role: re-minted handle, members carried, rules rewritten onto the draft's
	// module — and the rule naming nothing in the revision left alone.
	draftRoles, _, err := store.SearchRoles(ctx, s, types.RoleFilter{ProjectID: rev.ID})
	require.NoError(t, err)
	require.Len(t, draftRoles, 1)
	draftRole := draftRoles[0]
	require.Equal(t, fmt.Sprintf("proj_%d_reviewer", rev.ID), draftRole.Handle)

	members, _, err := store.SearchRoleMembers(ctx, s, types.RoleMemberFilter{RoleID: draftRole.ID})
	require.NoError(t, err)
	require.Len(t, members, 1)
	require.Equal(t, "12345", members[0].Resource)

	rules, _, err := store.SearchRbacRules(ctx, s, rbac.RuleFilter{})
	require.NoError(t, err)
	draftRules := make(map[string]bool)
	for _, r := range rules {
		if r.RoleID == draftRole.ID {
			draftRules[r.Resource] = true
		}
	}
	require.True(t, draftRules[fmt.Sprintf("corteza::compose:module/%d/%d", draftNs.ID, draftOrders.ID)],
		"a rule on a copied module must follow the copy")
	require.True(t, draftRules["corteza::system:user/*"],
		"a rule naming nothing the revision owns must survive unchanged")
}

// TestSwapChatbotWidgetKeys is the promise a publish makes to every embed
// already pasted into a customer's site: the key keeps working.
//
// A widget key is globally unique, so the revision copy could not be created
// holding it and took a throwaway one. Publishing hands the canonical key over —
// retiring the outgoing chatbot's copy of it FIRST, since otherwise the two
// would collide on the unique index mid-swap.
func TestSwapChatbotWidgetKeys(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()

	parent := seedRevisionProject(t, s, "project-revision-widget-keys")

	live := &types.Chatbot{
		ID:        nextID(),
		ProjectID: parent.ID,
		Handle:    "support",
		WidgetKey: "canonical-embed-key",
		CreatedAt: time.Now(),
	}
	require.NoError(t, store.CreateChatbot(ctx, s, live))

	rev, err := svc.CreateRevision(ctx, parent.ID)
	require.NoError(t, err)

	draftBots, _, err := store.SearchChatbots(ctx, s, types.ChatbotFilter{ProjectID: rev.ID})
	require.NoError(t, err)
	require.Len(t, draftBots, 1)
	require.NotEqual(t, live.WidgetKey, draftBots[0].WidgetKey)

	require.NoError(t, svc.swapChatbotWidgetKeys(ctx, s, parent, rev))

	promoted, err := store.LookupChatbotByID(ctx, s, draftBots[0].ID)
	require.NoError(t, err)
	require.Equal(t, "canonical-embed-key", promoted.WidgetKey,
		"the embed the customer pasted must resolve to the revision going live")

	retired, err := store.LookupChatbotByID(ctx, s, live.ID)
	require.NoError(t, err)
	require.NotEqual(t, "canonical-embed-key", retired.WidgetKey)
	require.Contains(t, retired.WidgetKey, "canonical-embed-key-deprecated-")

	// The key really did move: looking it up finds exactly the new chatbot.
	byKey, err := store.LookupChatbotByWidgetKey(ctx, s, "canonical-embed-key")
	require.NoError(t, err)
	require.Equal(t, promoted.ID, byKey.ID)
}

// TestDiffSources_ProjectRolesMatchOnTheirSuffix pins the publish plan against a
// false alarm. A project role's handle embeds the revision id, so a copy can
// never keep the original — and comparing raw handles reported every role as
// removed and re-added on a branch that had not touched one of them, which is
// exactly the kind of noise that trains a reviewer to skim the plan.
func TestDiffSources_ProjectRolesMatchOnTheirSuffix(t *testing.T) {
	old := []*GraphSource{{Kind: "role", Handle: "proj_100_reviewer", Name: "Reviewer"}}
	new := []*GraphSource{{Kind: "role", Handle: "proj_200_reviewer", Name: "Reviewer"}}

	require.Empty(t, diffSources(old, new), "the same role under two revisions is not a change")

	// A role that really was added still reads as one.
	added := []*GraphSource{
		{Kind: "role", Handle: "proj_200_reviewer", Name: "Reviewer"},
		{Kind: "role", Handle: "proj_200_approver", Name: "Approver"},
	}
	changes := diffSources(old, added)
	require.Len(t, changes, 1)
	require.Equal(t, types.ProjectChangeOpAdded, changes[0].Op)
	require.Equal(t, "Approver", changes[0].Name)
}

// TL;DR: a branch copies the parent's knowledge bases, repoints their compose
// context at the draft, and the copied agents name the copies.
func TestCreateRevision_KnowledgeBasesFollowTheDraft(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()

	parent := seedRevisionProject(t, s, "project-revision-clone-kb")
	parentNs, err := store.LookupComposeNamespaceByID(ctx, s, parent.Config.NamespaceID)
	require.NoError(t, err)

	customers := seedCloneModule(t, s, parent.ID, parentNs.ID, "kb-customers", "Customers")
	invoices := seedCloneModule(t, s, parent.ID, parentNs.ID, "kb-invoices", "Invoices")

	// A namespace outside the revision: shared, so carried over untouched.
	const otherNsID, otherModID = uint64(5550001), uint64(5550002)

	owned := &types.KnowledgeBase{
		ID:        nextID(),
		ProjectID: parent.ID,
		Handle:    "handbook",
		Title:     "Handbook",
		Context: &types.KnowledgeBaseContext{Namespaces: []types.KnowledgeBaseNamespaceContext{
			{
				NamespaceID: parentNs.ID,
				ModuleIDs:   types.KnowledgeBaseIDList{customers.ID, invoices.ID},
				Fields:      []types.KnowledgeBaseModuleFields{{ModuleID: invoices.ID, Fields: []string{"Notes"}}},
			},
			{NamespaceID: otherNsID, ModuleIDs: types.KnowledgeBaseIDList{otherModID}},
		}},
		Labels:    map[string]labelTypes.LabelValue{"gdpr": {Val: ""}},
		CreatedAt: time.Now(),
	}
	shared := &types.KnowledgeBase{ID: nextID(), Handle: "shared-kb", Title: "Shared", CreatedAt: time.Now()}
	require.NoError(t, store.CreateKnowledgeBase(ctx, s, owned, shared))
	require.NoError(t, label.Create(ctx, s, owned))

	file := &types.KnowledgeSource{
		ID: nextID(), ProjectID: parent.ID, KnowledgeBaseID: owned.ID, Kind: types.KnowledgeSourceKindFile,
		Title: "Refunds", AttachmentID: 4242, Status: types.KnowledgeSourceStatusReady, Passages: 1, CreatedAt: time.Now(),
	}
	require.NoError(t, store.CreateKnowledgeSource(ctx, s, file))
	require.NoError(t, store.CreateKnowledgePassage(ctx, s, &types.KnowledgePassage{
		ID: nextID(), KnowledgeBaseID: owned.ID, SourceID: file.ID, Ref: "Refunds", Text: "Refunds take 14 days.",
	}))

	require.NoError(t, store.CreateAgent(ctx, s, &types.Agent{
		ID:        nextID(),
		ProjectID: parent.ID,
		Handle:    "clone-kb-agent",
		Meta:      types.AgentMeta{Short: "Reader"},
		Behavior:  types.AgentBehavior{KnowledgeBases: types.KnowledgeBaseIDList{owned.ID, shared.ID}},
		CreatedAt: time.Now(),
	}))

	rev, err := svc.CreateRevision(ctx, parent.ID)
	require.NoError(t, err)

	draftMods, _, err := store.SearchComposeModules(ctx, s, composeTypes.ModuleFilter{NamespaceID: rev.Config.NamespaceID})
	require.NoError(t, err)
	draftModByHandle := make(map[string]uint64, len(draftMods))
	for _, m := range draftMods {
		draftModByHandle[m.Handle] = m.ID
	}

	copies, _, err := store.SearchKnowledgeBases(ctx, s, types.KnowledgeBaseFilter{ProjectID: rev.ID})
	require.NoError(t, err)
	require.Len(t, copies, 1, "only the parent's own knowledge base is copied")
	cp := copies[0]

	require.NotEqual(t, owned.ID, cp.ID)
	require.Equal(t, owned.Handle, cp.Handle, "the publish diff matches on kind + handle")
	require.Equal(t, []types.KnowledgeBaseNamespaceContext{
		{
			NamespaceID: rev.Config.NamespaceID,
			ModuleIDs:   types.KnowledgeBaseIDList{draftModByHandle["kb-customers"], draftModByHandle["kb-invoices"]},
			Fields:      []types.KnowledgeBaseModuleFields{{ModuleID: draftModByHandle["kb-invoices"], Fields: []string{"Notes"}}},
		},
		{NamespaceID: otherNsID, ModuleIDs: types.KnowledgeBaseIDList{otherModID}},
	}, cp.Context.Namespaces)

	sources, _, err := store.SearchKnowledgeSources(ctx, s, types.KnowledgeSourceFilter{KnowledgeBaseID: []uint64{cp.ID}})
	require.NoError(t, err)
	require.Len(t, sources, 1, "the copy has the parent's files")
	require.NotEqual(t, file.ID, sources[0].ID)
	require.Equal(t, rev.ID, sources[0].ProjectID)
	require.Equal(t, file.AttachmentID, sources[0].AttachmentID, "the copy reads the same stored file")
	passages, _, err := store.SearchKnowledgePassages(ctx, s, types.KnowledgePassageFilter{SourceID: []uint64{sources[0].ID}})
	require.NoError(t, err)
	require.Len(t, passages, 1)
	require.Equal(t, cp.ID, passages[0].KnowledgeBaseID)
	require.Equal(t, "Refunds take 14 days.", passages[0].Text)

	require.NoError(t, label.Load(ctx, s, cp))
	require.Equal(t, map[string]labelTypes.LabelValue{"gdpr": {Val: ""}}, cp.Labels, "the copy keeps its labels")

	// The parent's row is untouched by the remap.
	src, err := store.LookupKnowledgeBaseByID(ctx, s, owned.ID)
	require.NoError(t, err)
	require.Equal(t, owned.Context.Namespaces, src.Context.Namespaces)

	agent := loadCopiedAgent(t, s, rev.ID)
	require.Equal(t, types.KnowledgeBaseIDList{cp.ID, shared.ID}, agent.Behavior.KnowledgeBases)
}

func TestCreateRevision_ComposeLabelsFollowTheDraft(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()

	parent := seedRevisionProject(t, s, "project-revision-clone-compose-labels")
	parentNs, err := store.LookupComposeNamespaceByID(ctx, s, parent.Config.NamespaceID)
	require.NoError(t, err)

	tickets := seedCloneModule(t, s, parent.ID, parentNs.ID, "lbl-tickets", "Tickets")
	tickets.Labels = map[string]labelTypes.LabelValue{"gdpr": {Val: ""}}
	require.NoError(t, label.Create(ctx, s, tickets))
	parentNs.Labels = map[string]labelTypes.LabelValue{"tier": {Val: ""}}
	require.NoError(t, label.Create(ctx, s, parentNs))

	rev, err := svc.CreateRevision(ctx, parent.ID)
	require.NoError(t, err)

	draftNs, err := store.LookupComposeNamespaceByID(ctx, s, rev.Config.NamespaceID)
	require.NoError(t, err)
	require.NoError(t, label.Load(ctx, s, draftNs))
	require.Equal(t, map[string]labelTypes.LabelValue{"tier": {Val: ""}}, draftNs.Labels)

	draftMods, _, err := store.SearchComposeModules(ctx, s, composeTypes.ModuleFilter{NamespaceID: rev.Config.NamespaceID, Handle: "lbl-tickets"})
	require.NoError(t, err)
	require.Len(t, draftMods, 1)
	require.NoError(t, label.Load(ctx, s, draftMods[0]))
	require.Equal(t, map[string]labelTypes.LabelValue{"gdpr": {Val: ""}}, draftMods[0].Labels)
}

// TL;DR: an agent's own access scope follows the draft, and a scope an earlier
// branch left on an older version's namespace heals onto the draft's.
// Example: the triage agent of a branched support desk answered that the
// draft's tickets were outside its scope: its access.allow still named the
// namespace of the version it was first built in.
func TestCreateRevision_AgentScopeFollowsTheDraft(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()

	parent := seedRevisionProject(t, s, "project-revision-agent-scope")
	parentNs := parent.Config.NamespaceID
	customers := seedCloneModule(t, s, parent.ID, parentNs, "customers", "Customers")

	retiredNs := nextID()
	require.NoError(t, store.CreateComposeNamespace(ctx, s, &composeTypes.Namespace{ID: retiredNs, Slug: "ns-" + strconv.FormatUint(retiredNs, 10), Name: "retired"}))
	retired := &types.Project{ID: nextID(), ProjectID: parent.ID, Handle: "project-revision-agent-scope-old",
		Status: types.ProjectStatusDeprecated, Config: types.ProjectConfig{NamespaceID: retiredNs}}
	require.NoError(t, store.CreateProject(ctx, s, retired))
	oldCustomers := seedCloneModule(t, s, retired.ID, retiredNs, "customers", "Customers")
	oldGone := seedCloneModule(t, s, retired.ID, retiredNs, "gone", "Gone")

	foreignNs := nextID()

	require.NoError(t, store.CreateAgent(ctx, s, &types.Agent{
		ID: nextID(), ProjectID: parent.ID, Handle: "clone-scope-agent", Status: "active",
		Access: types.AgentAccess{
			Allow: []types.AgentAccessAllow{
				{NamespaceID: parentNs, ModuleIDs: types.AgentAccessIDList{customers.ID}},
				{NamespaceID: retiredNs},
				{NamespaceID: retiredNs, ModuleIDs: types.AgentAccessIDList{oldCustomers.ID, oldGone.ID}},
				{NamespaceID: foreignNs},
			},
			Tools: []types.AgentAccessTool{{Name: "compose_record_search", Allow: []types.AgentAccessAllow{{NamespaceID: retiredNs}}}},
		},
		CreatedAt: time.Now(),
	}))

	rev, err := svc.CreateRevision(ctx, parent.ID)
	require.NoError(t, err)
	draftNs := rev.Config.NamespaceID
	draftCustomers, err := store.LookupComposeModuleByNamespaceIDHandle(ctx, s, draftNs, "customers")
	require.NoError(t, err)

	cp := loadCopiedAgent(t, s, rev.ID)
	require.Equal(t, []types.AgentAccessAllow{
		{NamespaceID: draftNs, ModuleIDs: types.AgentAccessIDList{draftCustomers.ID}},
		{NamespaceID: draftNs, ModuleIDs: types.AgentAccessIDList{}},
		{NamespaceID: draftNs, ModuleIDs: types.AgentAccessIDList{draftCustomers.ID}},
		{NamespaceID: foreignNs, ModuleIDs: types.AgentAccessIDList{}},
	}, cp.Access.Allow, "the parent's and older versions' namespaces move to the draft; a module with no counterpart drops; a foreign namespace stays")
	require.Equal(t, draftNs, cp.Access.Tools[0].Allow[0].NamespaceID, "a tool's scope heals the same way")
}
