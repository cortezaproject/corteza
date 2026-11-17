package tests

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//

import (
	"testing"

	"github.com/crusttech/human/server/store"
)

func testAllGenerated(t *testing.T, s store.Storer) {

	t.Run("actionlog", func(t *testing.T) {
		testActionlogs(t, s)
	})
	t.Run("agent", func(t *testing.T) {
		testAgents(t, s)
	})
	t.Run("aiConversation", func(t *testing.T) {
		testAiConversations(t, s)
	})
	t.Run("apigwFilter", func(t *testing.T) {
		testApigwFilters(t, s)
	})
	t.Run("apigwRoute", func(t *testing.T) {
		testApigwRoutes(t, s)
	})
	t.Run("application", func(t *testing.T) {
		testApplications(t, s)
	})
	t.Run("attachment", func(t *testing.T) {
		testAttachments(t, s)
	})
	t.Run("authClient", func(t *testing.T) {
		testAuthClients(t, s)
	})
	t.Run("authConfirmedClient", func(t *testing.T) {
		testAuthConfirmedClients(t, s)
	})
	t.Run("authOa2token", func(t *testing.T) {
		testAuthOa2tokens(t, s)
	})
	t.Run("authSession", func(t *testing.T) {
		testAuthSessions(t, s)
	})
	t.Run("automationNgAutomation", func(t *testing.T) {
		testAutomationNgAutomations(t, s)
	})
	t.Run("automationNgExecution", func(t *testing.T) {
		testAutomationNgExecutions(t, s)
	})
	t.Run("automationScriptRun", func(t *testing.T) {
		testAutomationScriptRuns(t, s)
	})
	t.Run("automationSession", func(t *testing.T) {
		testAutomationSessions(t, s)
	})
	t.Run("automationTrigger", func(t *testing.T) {
		testAutomationTriggers(t, s)
	})
	t.Run("automationWorkflow", func(t *testing.T) {
		testAutomationWorkflows(t, s)
	})
	t.Run("chatMember", func(t *testing.T) {
		testChatMembers(t, s)
	})
	t.Run("chatMessage", func(t *testing.T) {
		testChatMessages(t, s)
	})
	t.Run("chatReaction", func(t *testing.T) {
		testChatReactions(t, s)
	})
	t.Run("chatRoom", func(t *testing.T) {
		testChatRooms(t, s)
	})
	t.Run("chatbot", func(t *testing.T) {
		testChatbots(t, s)
	})
	t.Run("chatbotSession", func(t *testing.T) {
		testChatbotSessions(t, s)
	})
	t.Run("chatbotSessionHandoff", func(t *testing.T) {
		testChatbotSessionHandoffs(t, s)
	})
	t.Run("chatbotSessionStep", func(t *testing.T) {
		testChatbotSessionSteps(t, s)
	})
	t.Run("composeAttachment", func(t *testing.T) {
		testComposeAttachments(t, s)
	})
	t.Run("composeChart", func(t *testing.T) {
		testComposeCharts(t, s)
	})
	t.Run("composeModule", func(t *testing.T) {
		testComposeModules(t, s)
	})
	t.Run("composeModuleField", func(t *testing.T) {
		testComposeModuleFields(t, s)
	})
	t.Run("composeNamespace", func(t *testing.T) {
		testComposeNamespaces(t, s)
	})
	t.Run("composePage", func(t *testing.T) {
		testComposePages(t, s)
	})
	t.Run("composePageLayout", func(t *testing.T) {
		testComposePageLayouts(t, s)
	})
	t.Run("configuredConnection", func(t *testing.T) {
		testConfiguredConnections(t, s)
	})
	t.Run("connection", func(t *testing.T) {
		testConnections(t, s)
	})
	t.Run("credential", func(t *testing.T) {
		testCredentials(t, s)
	})
	t.Run("dalConnection", func(t *testing.T) {
		testDalConnections(t, s)
	})
	t.Run("dalSchemaAlteration", func(t *testing.T) {
		testDalSchemaAlterations(t, s)
	})
	t.Run("dmlConnection", func(t *testing.T) {
		testDmlConnections(t, s)
	})
	t.Run("dmlImportRun", func(t *testing.T) {
		testDmlImportRuns(t, s)
	})
	t.Run("dmlMapping", func(t *testing.T) {
		testDmlMappings(t, s)
	})
	t.Run("federationExposedModule", func(t *testing.T) {
		testFederationExposedModules(t, s)
	})
	t.Run("federationModuleMapping", func(t *testing.T) {
		testFederationModuleMappings(t, s)
	})
	t.Run("federationNode", func(t *testing.T) {
		testFederationNodes(t, s)
	})
	t.Run("federationNodeSync", func(t *testing.T) {
		testFederationNodeSyncs(t, s)
	})
	t.Run("federationSharedModule", func(t *testing.T) {
		testFederationSharedModules(t, s)
	})
	t.Run("flag", func(t *testing.T) {
		testFlags(t, s)
	})
	t.Run("knowledgeBase", func(t *testing.T) {
		testKnowledgeBases(t, s)
	})
	t.Run("knowledgePassage", func(t *testing.T) {
		testKnowledgePassages(t, s)
	})
	t.Run("knowledgeSource", func(t *testing.T) {
		testKnowledgeSources(t, s)
	})
	t.Run("label", func(t *testing.T) {
		testLabels(t, s)
	})
	t.Run("labelDefinition", func(t *testing.T) {
		testLabelDefinitions(t, s)
	})
	t.Run("llmProvider", func(t *testing.T) {
		testLlmProviders(t, s)
	})
	t.Run("llmUsage", func(t *testing.T) {
		testLlmUsages(t, s)
	})
	t.Run("mcpSession", func(t *testing.T) {
		testMcpSessions(t, s)
	})
	t.Run("mcpToolCall", func(t *testing.T) {
		testMcpToolCalls(t, s)
	})
	t.Run("notification", func(t *testing.T) {
		testNotifications(t, s)
	})
	t.Run("project", func(t *testing.T) {
		testProjects(t, s)
	})
	t.Run("projectAiSystem", func(t *testing.T) {
		testProjectAiSystems(t, s)
	})
	t.Run("projectAiSystemEntry", func(t *testing.T) {
		testProjectAiSystemEntrys(t, s)
	})
	t.Run("projectCdn", func(t *testing.T) {
		testProjectCdns(t, s)
	})
	t.Run("projectDpia", func(t *testing.T) {
		testProjectDpias(t, s)
	})
	t.Run("projectEndUser", func(t *testing.T) {
		testProjectEndUsers(t, s)
	})
	t.Run("projectExternalForm", func(t *testing.T) {
		testProjectExternalForms(t, s)
	})
	t.Run("projectFriaScenario", func(t *testing.T) {
		testProjectFriaScenarios(t, s)
	})
	t.Run("projectKnowledgeRegister", func(t *testing.T) {
		testProjectKnowledgeRegisters(t, s)
	})
	t.Run("projectMember", func(t *testing.T) {
		testProjectMembers(t, s)
	})
	t.Run("projectMonitoringRule", func(t *testing.T) {
		testProjectMonitoringRules(t, s)
	})
	t.Run("projectMonitoringRuleFiring", func(t *testing.T) {
		testProjectMonitoringRuleFirings(t, s)
	})
	t.Run("projectMonitoringRuleMatch", func(t *testing.T) {
		testProjectMonitoringRuleMatches(t, s)
	})
	t.Run("projectPolicy", func(t *testing.T) {
		testProjectPolicys(t, s)
	})
	t.Run("projectPrivacyNotice", func(t *testing.T) {
		testProjectPrivacyNotices(t, s)
	})
	t.Run("projectPrivacyNoticeVersion", func(t *testing.T) {
		testProjectPrivacyNoticeVersions(t, s)
	})
	t.Run("projectPwa", func(t *testing.T) {
		testProjectPwas(t, s)
	})
	t.Run("projectRequest", func(t *testing.T) {
		testProjectRequests(t, s)
	})
	t.Run("projectRequestMessage", func(t *testing.T) {
		testProjectRequestMessages(t, s)
	})
	t.Run("projectRequestPerson", func(t *testing.T) {
		testProjectRequestPersons(t, s)
	})
	t.Run("projectRiskFramework", func(t *testing.T) {
		testProjectRiskFrameworks(t, s)
	})
	t.Run("projectRuntimeEnforcement", func(t *testing.T) {
		testProjectRuntimeEnforcements(t, s)
	})
	t.Run("projectSensitiveData", func(t *testing.T) {
		testProjectSensitiveDatas(t, s)
	})
	t.Run("projectSubmission", func(t *testing.T) {
		testProjectSubmissions(t, s)
	})
	t.Run("queue", func(t *testing.T) {
		testQueues(t, s)
	})
	t.Run("queueMessage", func(t *testing.T) {
		testQueueMessages(t, s)
	})
	t.Run("rbacRule", func(t *testing.T) {
		testRbacRules(t, s)
	})
	t.Run("reminder", func(t *testing.T) {
		testReminders(t, s)
	})
	t.Run("report", func(t *testing.T) {
		testReports(t, s)
	})
	t.Run("resourceActivity", func(t *testing.T) {
		testResourceActivitys(t, s)
	})
	t.Run("resourceTranslation", func(t *testing.T) {
		testResourceTranslations(t, s)
	})
	t.Run("role", func(t *testing.T) {
		testRoles(t, s)
	})
	t.Run("roleMember", func(t *testing.T) {
		testRoleMembers(t, s)
	})
	t.Run("settingValue", func(t *testing.T) {
		testSettingValues(t, s)
	})
	t.Run("template", func(t *testing.T) {
		testTemplates(t, s)
	})
	t.Run("tenant", func(t *testing.T) {
		testTenants(t, s)
	})
	t.Run("tenantMembership", func(t *testing.T) {
		testTenantMemberships(t, s)
	})
	t.Run("user", func(t *testing.T) {
		testUsers(t, s)
	})
	t.Run("userGroup", func(t *testing.T) {
		testUserGroups(t, s)
	})
}
