package service

import (
	"fmt"
	"testing"

	automationTypes "github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// A project's agents and chatbots reference their own project's resources or
// global ones, never another project's.
func TestProjectResourcesRefuseAnotherProjectsReferences(t *testing.T) {
	ctx, s := newScenarioTestStore(t)

	const projectA, projectB = 1001, 1002

	nsA := &composeTypes.Namespace{ID: nextID(), ProjectID: projectA, Slug: "ns_a", Name: "A", CreatedAt: *now()}
	nsGlobal := &composeTypes.Namespace{ID: nextID(), Slug: "ns_global", Name: "Global", CreatedAt: *now()}
	require.NoError(t, store.CreateComposeNamespace(ctx, s, nsA))
	require.NoError(t, store.CreateComposeNamespace(ctx, s, nsGlobal))

	agentA := &types.Agent{ID: nextID(), ProjectID: projectA, Handle: "agent_a", CreatedAt: *now()}
	require.NoError(t, store.CreateAgent(ctx, s, agentA))

	t.Run("an agent's scope may not name another project's namespace", func(t *testing.T) {
		b := &types.Agent{ProjectID: projectB, Access: types.AgentAccess{Allow: []types.AgentAccessAllow{{NamespaceID: nsA.ID}}}}
		require.ErrorContains(t, ValidateAgentNamespaces(ctx, s, b), "access.allow[0]: namespace")

		b.Access = types.AgentAccess{Tools: []types.AgentAccessTool{{Name: "compose_record_lookup", Allow: []types.AgentAccessAllow{{NamespaceID: nsA.ID}}}}}
		require.ErrorContains(t, ValidateAgentNamespaces(ctx, s, b), "access.tools[0].allow[0]")

		b.Access = types.AgentAccess{Allow: []types.AgentAccessAllow{{NamespaceID: nsGlobal.ID}}}
		require.NoError(t, ValidateAgentNamespaces(ctx, s, b), "a global namespace is shared")

		a := &types.Agent{ProjectID: projectA, Access: types.AgentAccess{Allow: []types.AgentAccessAllow{{NamespaceID: nsA.ID}}}}
		require.NoError(t, ValidateAgentNamespaces(ctx, s, a), "its own project's namespace")
	})

	t.Run("a chatbot may not hand visitors to another project's agent", func(t *testing.T) {
		c := &types.Chatbot{ProjectID: projectB, Scenarios: types.ChatbotScenarios{{ID: "qa", Type: "conversation", AgentID: agentA.ID}}}
		require.ErrorContains(t, validateChatbotScenarioProject(ctx, s, c), "belongs to project 1001, not to this chatbot's project 1002")

		c.ProjectID = projectA
		require.NoError(t, validateChatbotScenarioProject(ctx, s, c))

		c.ProjectID = 0
		require.NoError(t, validateChatbotScenarioProject(ctx, s, c), "a global chatbot is not checked")
	})

	t.Run("a chatbot's hooks may not run another project's TAQ", func(t *testing.T) {
		taqA := &automationTypes.NgAutomation{ID: nextID(), ProjectID: projectA, Handle: "taq_a", CreatedAt: *now()}
		taqGlobal := &automationTypes.NgAutomation{ID: nextID(), Handle: "taq_global", CreatedAt: *now()}
		require.NoError(t, store.CreateAutomationNgAutomation(ctx, s, taqA, taqGlobal))
		ref := func(id uint64) string { return fmt.Sprintf("%s/%d", automationTypes.NgAutomationResourceType, id) }

		step := &types.Chatbot{ProjectID: projectB, Scenarios: types.ChatbotScenarios{{ID: "intro", Type: "form"}}}
		step.Scenarios[0].Automation.Before.Automation = ref(taqA.ID)
		require.ErrorContains(t, validateChatbotScenarioProject(ctx, s, step), `scenarios[0] "intro" automation.before: TAQ`)

		handoff := &types.Chatbot{ProjectID: projectB}
		handoff.Handoff.Automation.OnAccepted.Automation = ref(taqA.ID)
		require.ErrorContains(t, validateChatbotScenarioProject(ctx, s, handoff), "handoff.automation.onAccepted: TAQ")

		handoff.Handoff.Automation.OnAccepted.Automation = ref(taqGlobal.ID)
		require.NoError(t, validateChatbotScenarioProject(ctx, s, handoff), "a global TAQ is shared")

		step.ProjectID = projectA
		require.NoError(t, validateChatbotScenarioProject(ctx, s, step), "its own project's TAQ")

		require.Error(t, checkChatbotHookProject(ctx, s, projectB, "automation hook", taqA.ID), "a stored hook is checked again when it runs")
	})
}

// An access entry's modules are its namespace's: the runtime matches the
// namespace first, so a module from elsewhere would grant nothing.
func TestAgentAccessModulesBelongToTheirNamespace(t *testing.T) {
	ctx, s := newScenarioTestStore(t)

	nsA := &composeTypes.Namespace{ID: nextID(), Slug: "mods_a", Name: "A", CreatedAt: *now()}
	nsB := &composeTypes.Namespace{ID: nextID(), Slug: "mods_b", Name: "B", CreatedAt: *now()}
	require.NoError(t, store.CreateComposeNamespace(ctx, s, nsA, nsB))
	modA := &composeTypes.Module{ID: nextID(), NamespaceID: nsA.ID, Handle: "ticket", Name: "Ticket", CreatedAt: *now()}
	modB := &composeTypes.Module{ID: nextID(), NamespaceID: nsB.ID, Handle: "case", Name: "Case", CreatedAt: *now()}
	require.NoError(t, store.CreateComposeModule(ctx, s, modA, modB))

	allow := func(ns uint64, mods ...uint64) types.AgentAccessAllow {
		return types.AgentAccessAllow{NamespaceID: ns, ModuleIDs: mods}
	}

	a := &types.Agent{Access: types.AgentAccess{Allow: []types.AgentAccessAllow{allow(nsA.ID, modA.ID)}}}
	require.NoError(t, ValidateAgentModules(ctx, s, a))

	a.Access.Allow = []types.AgentAccessAllow{allow(nsA.ID, modB.ID)}
	require.ErrorContains(t, ValidateAgentModules(ctx, s, a), `access.allow[0]: module`)
	require.ErrorContains(t, ValidateAgentModules(ctx, s, a), `("case") is in namespace`)

	a.Access.Allow = nil
	a.Access.Tools = []types.AgentAccessTool{{Name: "compose_record_lookup", Allow: []types.AgentAccessAllow{allow(nsA.ID, 424242)}}}
	require.ErrorContains(t, ValidateAgentModules(ctx, s, a), "access.tools[0].allow[0]: module 424242 does not exist")
}
