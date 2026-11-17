package store

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//

import (
	"context"
	automationType "github.com/crusttech/human/server/automation/types"
	composeType "github.com/crusttech/human/server/compose/types"
	discoveryType "github.com/crusttech/human/server/discovery/types"
	federationType "github.com/crusttech/human/server/federation/types"
	actionlogType "github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/dal"
	flagType "github.com/crusttech/human/server/pkg/flag/types"
	labelsType "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/locale"
	rbacType "github.com/crusttech/human/server/pkg/rbac"
	systemType "github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
	"golang.org/x/text/language"
)

type (
	// Storer interface combines interfaces of all supported store interfaces
	Storer interface {
		// SetLogger sets new logging facility
		//
		// Store facility should fallback to logger.Default when no logging facility is set
		//
		// Intentionally closely coupled with Zap logger since this is not some public lib
		// and it's highly unlikely we'll support different/multiple logging "backend"
		SetLogger(*zap.Logger)

		// Returns underlying store as DAL connection
		ToDalConn() dal.Connection

		// Tx is a transaction handler
		Tx(context.Context, func(context.Context, Storer) error) error

		// Upgrade store's schema to the latest version
		Upgrade(context.Context) error

		Healthcheck(context.Context) error
		Actionlogs
		Agents
		AiConversations
		ApigwFilters
		ApigwRoutes
		Applications
		Attachments
		AuthClients
		AuthConfirmedClients
		AuthOa2tokens
		AuthSessions
		AutomationNgAutomations
		AutomationNgExecutions
		AutomationScriptRuns
		AutomationSessions
		AutomationTriggers
		AutomationWorkflows
		ChatMembers
		ChatMessages
		ChatReactions
		ChatRooms
		Chatbots
		ChatbotSessions
		ChatbotSessionHandoffs
		ChatbotSessionSteps
		ComposeAttachments
		ComposeCharts
		ComposeModules
		ComposeModuleFields
		ComposeNamespaces
		ComposePages
		ComposePageLayouts
		ConfiguredConnections
		Connections
		Credentials
		DalConnections
		DalSchemaAlterations
		DmlConnections
		DmlImportRuns
		DmlMappings
		FederationExposedModules
		FederationModuleMappings
		FederationNodes
		FederationNodeSyncs
		FederationSharedModules
		Flags
		KnowledgeBases
		KnowledgePassages
		KnowledgeSources
		Labels
		LabelDefinitions
		LlmProviders
		LlmUsages
		McpSessions
		McpToolCalls
		Notifications
		Projects
		ProjectAiSystems
		ProjectAiSystemEntrys
		ProjectCdns
		ProjectDpias
		ProjectEndUsers
		ProjectExternalForms
		ProjectFriaScenarios
		ProjectKnowledgeRegisters
		ProjectMembers
		ProjectMonitoringRules
		ProjectMonitoringRuleFirings
		ProjectMonitoringRuleMatches
		ProjectPolicys
		ProjectPrivacyNotices
		ProjectPrivacyNoticeVersions
		ProjectPwas
		ProjectRequests
		ProjectRequestMessages
		ProjectRequestPersons
		ProjectRiskFrameworks
		ProjectRuntimeEnforcements
		ProjectSensitiveDatas
		ProjectSubmissions
		Queues
		QueueMessages
		RbacRules
		Reminders
		Reports
		ResourceActivitys
		ResourceTranslations
		Roles
		RoleMembers
		SettingValues
		Templates
		Tenants
		TenantMemberships
		Users
		UserGroups
	}

	Actionlogs interface {
		SearchActionlogs(ctx context.Context, f actionlogType.Filter) (actionlogType.ActionSet, actionlogType.Filter, error)
		CreateActionlog(ctx context.Context, rr ...*actionlogType.Action) error
		UpdateActionlog(ctx context.Context, rr ...*actionlogType.Action) error
		UpsertActionlog(ctx context.Context, rr ...*actionlogType.Action) error
		DeleteActionlog(ctx context.Context, rr ...*actionlogType.Action) error

		DeleteActionlogByID(ctx context.Context, id uint64) error
		TruncateActionlogs(ctx context.Context) error
		LookupActionlogByID(ctx context.Context, id uint64) (*actionlogType.Action, error)
		ActionlogReport(ctx context.Context, rr actionlogType.ReportRequest) (actionlogType.ReportRowSet, error)
		ActionlogLastByResourceProject(ctx context.Context, projectIDs []uint64) (actionlogType.LastActions, error)
	}

	Agents interface {
		SearchAgents(ctx context.Context, f systemType.AgentFilter) (systemType.AgentSet, systemType.AgentFilter, error)
		CreateAgent(ctx context.Context, rr ...*systemType.Agent) error
		UpdateAgent(ctx context.Context, rr ...*systemType.Agent) error
		UpsertAgent(ctx context.Context, rr ...*systemType.Agent) error
		DeleteAgent(ctx context.Context, rr ...*systemType.Agent) error

		DeleteAgentByID(ctx context.Context, id uint64) error
		TruncateAgents(ctx context.Context) error
		LookupAgentByID(ctx context.Context, id uint64) (*systemType.Agent, error)
		LookupAgentByProjectIDHandle(ctx context.Context, projectID uint64, handle string) (*systemType.Agent, error)
	}

	AiConversations interface {
		SearchAiConversations(ctx context.Context, f systemType.AiConversationFilter) (systemType.AiConversationSet, systemType.AiConversationFilter, error)
		CreateAiConversation(ctx context.Context, rr ...*systemType.AiConversation) error
		UpdateAiConversation(ctx context.Context, rr ...*systemType.AiConversation) error
		UpsertAiConversation(ctx context.Context, rr ...*systemType.AiConversation) error
		DeleteAiConversation(ctx context.Context, rr ...*systemType.AiConversation) error

		DeleteAiConversationByID(ctx context.Context, id uint64) error
		TruncateAiConversations(ctx context.Context) error
		LookupAiConversationByID(ctx context.Context, id uint64) (*systemType.AiConversation, error)
	}

	ApigwFilters interface {
		SearchApigwFilters(ctx context.Context, f systemType.ApigwFilterFilter) (systemType.ApigwFilterSet, systemType.ApigwFilterFilter, error)
		CreateApigwFilter(ctx context.Context, rr ...*systemType.ApigwFilter) error
		UpdateApigwFilter(ctx context.Context, rr ...*systemType.ApigwFilter) error
		UpsertApigwFilter(ctx context.Context, rr ...*systemType.ApigwFilter) error
		DeleteApigwFilter(ctx context.Context, rr ...*systemType.ApigwFilter) error

		DeleteApigwFilterByID(ctx context.Context, id uint64) error
		TruncateApigwFilters(ctx context.Context) error
		LookupApigwFilterByID(ctx context.Context, id uint64) (*systemType.ApigwFilter, error)
		LookupApigwFilterByRoute(ctx context.Context, route uint64) (*systemType.ApigwFilter, error)
	}

	ApigwRoutes interface {
		SearchApigwRoutes(ctx context.Context, f systemType.ApigwRouteFilter) (systemType.ApigwRouteSet, systemType.ApigwRouteFilter, error)
		CreateApigwRoute(ctx context.Context, rr ...*systemType.ApigwRoute) error
		UpdateApigwRoute(ctx context.Context, rr ...*systemType.ApigwRoute) error
		UpsertApigwRoute(ctx context.Context, rr ...*systemType.ApigwRoute) error
		DeleteApigwRoute(ctx context.Context, rr ...*systemType.ApigwRoute) error

		DeleteApigwRouteByID(ctx context.Context, id uint64) error
		TruncateApigwRoutes(ctx context.Context) error
		LookupApigwRouteByID(ctx context.Context, id uint64) (*systemType.ApigwRoute, error)
		LookupApigwRouteByEndpoint(ctx context.Context, endpoint string) (*systemType.ApigwRoute, error)
	}

	Applications interface {
		SearchApplications(ctx context.Context, f systemType.ApplicationFilter) (systemType.ApplicationSet, systemType.ApplicationFilter, error)
		CreateApplication(ctx context.Context, rr ...*systemType.Application) error
		UpdateApplication(ctx context.Context, rr ...*systemType.Application) error
		UpsertApplication(ctx context.Context, rr ...*systemType.Application) error
		DeleteApplication(ctx context.Context, rr ...*systemType.Application) error

		DeleteApplicationByID(ctx context.Context, id uint64) error
		TruncateApplications(ctx context.Context) error
		LookupApplicationByID(ctx context.Context, id uint64) (*systemType.Application, error)
		LookupApplicationByPublicKey(ctx context.Context, publicKey string) (*systemType.Application, error)
		ReorderApplications(ctx context.Context, order []uint64) error
	}

	Attachments interface {
		SearchAttachments(ctx context.Context, f systemType.AttachmentFilter) (systemType.AttachmentSet, systemType.AttachmentFilter, error)
		CreateAttachment(ctx context.Context, rr ...*systemType.Attachment) error
		UpdateAttachment(ctx context.Context, rr ...*systemType.Attachment) error
		UpsertAttachment(ctx context.Context, rr ...*systemType.Attachment) error
		DeleteAttachment(ctx context.Context, rr ...*systemType.Attachment) error

		DeleteAttachmentByID(ctx context.Context, id uint64) error
		TruncateAttachments(ctx context.Context) error
		LookupAttachmentByID(ctx context.Context, id uint64) (*systemType.Attachment, error)
	}

	AuthClients interface {
		SearchAuthClients(ctx context.Context, f systemType.AuthClientFilter) (systemType.AuthClientSet, systemType.AuthClientFilter, error)
		CreateAuthClient(ctx context.Context, rr ...*systemType.AuthClient) error
		UpdateAuthClient(ctx context.Context, rr ...*systemType.AuthClient) error
		UpsertAuthClient(ctx context.Context, rr ...*systemType.AuthClient) error
		DeleteAuthClient(ctx context.Context, rr ...*systemType.AuthClient) error

		DeleteAuthClientByID(ctx context.Context, id uint64) error
		TruncateAuthClients(ctx context.Context) error
		LookupAuthClientByID(ctx context.Context, id uint64) (*systemType.AuthClient, error)
		LookupAuthClientByHandle(ctx context.Context, handle string) (*systemType.AuthClient, error)
	}

	AuthConfirmedClients interface {
		SearchAuthConfirmedClients(ctx context.Context, f systemType.AuthConfirmedClientFilter) (systemType.AuthConfirmedClientSet, systemType.AuthConfirmedClientFilter, error)
		CreateAuthConfirmedClient(ctx context.Context, rr ...*systemType.AuthConfirmedClient) error
		UpdateAuthConfirmedClient(ctx context.Context, rr ...*systemType.AuthConfirmedClient) error
		UpsertAuthConfirmedClient(ctx context.Context, rr ...*systemType.AuthConfirmedClient) error
		DeleteAuthConfirmedClient(ctx context.Context, rr ...*systemType.AuthConfirmedClient) error

		DeleteAuthConfirmedClientByUserIDClientID(ctx context.Context, userID uint64, clientID uint64) error
		TruncateAuthConfirmedClients(ctx context.Context) error
		LookupAuthConfirmedClientByUserIDClientID(ctx context.Context, userID uint64, clientID uint64) (*systemType.AuthConfirmedClient, error)
	}

	AuthOa2tokens interface {
		SearchAuthOa2tokens(ctx context.Context, f systemType.AuthOa2tokenFilter) (systemType.AuthOa2tokenSet, systemType.AuthOa2tokenFilter, error)
		CreateAuthOa2token(ctx context.Context, rr ...*systemType.AuthOa2token) error
		UpdateAuthOa2token(ctx context.Context, rr ...*systemType.AuthOa2token) error
		UpsertAuthOa2token(ctx context.Context, rr ...*systemType.AuthOa2token) error
		DeleteAuthOa2token(ctx context.Context, rr ...*systemType.AuthOa2token) error

		DeleteAuthOa2tokenByID(ctx context.Context, id uint64) error
		TruncateAuthOa2tokens(ctx context.Context) error
		LookupAuthOa2tokenByID(ctx context.Context, id uint64) (*systemType.AuthOa2token, error)
		LookupAuthOa2tokenByCode(ctx context.Context, code string) (*systemType.AuthOa2token, error)
		LookupAuthOa2tokenByAccess(ctx context.Context, access string) (*systemType.AuthOa2token, error)
		LookupAuthOa2tokenByRefresh(ctx context.Context, refresh string) (*systemType.AuthOa2token, error)
		DeleteExpiredAuthOA2Tokens(ctx context.Context) error
		DeleteAuthOA2TokenByCode(ctx context.Context, code string) error
		DeleteAuthOA2TokenByAccess(ctx context.Context, access string) error
		DeleteAuthOA2TokenByRefresh(ctx context.Context, refresh string) error
		DeleteAuthOA2TokenByUserID(ctx context.Context, userID uint64) error
	}

	AuthSessions interface {
		SearchAuthSessions(ctx context.Context, f systemType.AuthSessionFilter) (systemType.AuthSessionSet, systemType.AuthSessionFilter, error)
		CreateAuthSession(ctx context.Context, rr ...*systemType.AuthSession) error
		UpdateAuthSession(ctx context.Context, rr ...*systemType.AuthSession) error
		UpsertAuthSession(ctx context.Context, rr ...*systemType.AuthSession) error
		DeleteAuthSession(ctx context.Context, rr ...*systemType.AuthSession) error

		DeleteAuthSessionByID(ctx context.Context, id string) error
		TruncateAuthSessions(ctx context.Context) error
		LookupAuthSessionByID(ctx context.Context, id string) (*systemType.AuthSession, error)
		DeleteExpiredAuthSessions(ctx context.Context) error
		DeleteAuthSessionsByUserID(ctx context.Context, userID uint64) error
	}

	AutomationNgAutomations interface {
		SearchAutomationNgAutomations(ctx context.Context, f automationType.NgAutomationFilter) (automationType.NgAutomationSet, automationType.NgAutomationFilter, error)
		CreateAutomationNgAutomation(ctx context.Context, rr ...*automationType.NgAutomation) error
		UpdateAutomationNgAutomation(ctx context.Context, rr ...*automationType.NgAutomation) error
		UpsertAutomationNgAutomation(ctx context.Context, rr ...*automationType.NgAutomation) error
		DeleteAutomationNgAutomation(ctx context.Context, rr ...*automationType.NgAutomation) error

		DeleteAutomationNgAutomationByID(ctx context.Context, id uint64) error
		TruncateAutomationNgAutomations(ctx context.Context) error
		LookupAutomationNgAutomationByID(ctx context.Context, id uint64) (*automationType.NgAutomation, error)
		LookupAutomationNgAutomationByProjectIDHandle(ctx context.Context, projectID uint64, handle string) (*automationType.NgAutomation, error)
	}

	AutomationNgExecutions interface {
		SearchAutomationNgExecutions(ctx context.Context, f automationType.NgExecutionFilter) (automationType.NgExecutionSet, automationType.NgExecutionFilter, error)
		CreateAutomationNgExecution(ctx context.Context, rr ...*automationType.NgExecution) error
		UpdateAutomationNgExecution(ctx context.Context, rr ...*automationType.NgExecution) error
		UpsertAutomationNgExecution(ctx context.Context, rr ...*automationType.NgExecution) error
		DeleteAutomationNgExecution(ctx context.Context, rr ...*automationType.NgExecution) error

		DeleteAutomationNgExecutionByID(ctx context.Context, id uint64) error
		TruncateAutomationNgExecutions(ctx context.Context) error
		LookupAutomationNgExecutionByID(ctx context.Context, id uint64) (*automationType.NgExecution, error)
		DeleteExpiredAutomationNgExecutions(ctx context.Context) error
		SearchAutomationRuns(ctx context.Context, f automationType.RunFilter) (automationType.RunSet, automationType.RunFilter, error)
	}

	AutomationScriptRuns interface {
		SearchAutomationScriptRuns(ctx context.Context, f automationType.ScriptRunFilter) (automationType.ScriptRunSet, automationType.ScriptRunFilter, error)
		CreateAutomationScriptRun(ctx context.Context, rr ...*automationType.ScriptRun) error
		UpdateAutomationScriptRun(ctx context.Context, rr ...*automationType.ScriptRun) error
		UpsertAutomationScriptRun(ctx context.Context, rr ...*automationType.ScriptRun) error
		DeleteAutomationScriptRun(ctx context.Context, rr ...*automationType.ScriptRun) error

		DeleteAutomationScriptRunByID(ctx context.Context, id uint64) error
		TruncateAutomationScriptRuns(ctx context.Context) error
		LookupAutomationScriptRunByID(ctx context.Context, id uint64) (*automationType.ScriptRun, error)
		DeleteExpiredAutomationScriptRuns(ctx context.Context) error
	}

	AutomationSessions interface {
		SearchAutomationSessions(ctx context.Context, f automationType.SessionFilter) (automationType.SessionSet, automationType.SessionFilter, error)
		CreateAutomationSession(ctx context.Context, rr ...*automationType.Session) error
		UpdateAutomationSession(ctx context.Context, rr ...*automationType.Session) error
		UpsertAutomationSession(ctx context.Context, rr ...*automationType.Session) error
		DeleteAutomationSession(ctx context.Context, rr ...*automationType.Session) error

		DeleteAutomationSessionByID(ctx context.Context, id uint64) error
		TruncateAutomationSessions(ctx context.Context) error
		LookupAutomationSessionByID(ctx context.Context, id uint64) (*automationType.Session, error)
		DeleteExpiredAutomationSessions(ctx context.Context) error
	}

	AutomationTriggers interface {
		SearchAutomationTriggers(ctx context.Context, f automationType.TriggerFilter) (automationType.TriggerSet, automationType.TriggerFilter, error)
		CreateAutomationTrigger(ctx context.Context, rr ...*automationType.Trigger) error
		UpdateAutomationTrigger(ctx context.Context, rr ...*automationType.Trigger) error
		UpsertAutomationTrigger(ctx context.Context, rr ...*automationType.Trigger) error
		DeleteAutomationTrigger(ctx context.Context, rr ...*automationType.Trigger) error

		DeleteAutomationTriggerByID(ctx context.Context, id uint64) error
		TruncateAutomationTriggers(ctx context.Context) error
		LookupAutomationTriggerByID(ctx context.Context, id uint64) (*automationType.Trigger, error)
	}

	AutomationWorkflows interface {
		SearchAutomationWorkflows(ctx context.Context, f automationType.WorkflowFilter) (automationType.WorkflowSet, automationType.WorkflowFilter, error)
		CreateAutomationWorkflow(ctx context.Context, rr ...*automationType.Workflow) error
		UpdateAutomationWorkflow(ctx context.Context, rr ...*automationType.Workflow) error
		UpsertAutomationWorkflow(ctx context.Context, rr ...*automationType.Workflow) error
		DeleteAutomationWorkflow(ctx context.Context, rr ...*automationType.Workflow) error

		DeleteAutomationWorkflowByID(ctx context.Context, id uint64) error
		TruncateAutomationWorkflows(ctx context.Context) error
		LookupAutomationWorkflowByID(ctx context.Context, id uint64) (*automationType.Workflow, error)
		LookupAutomationWorkflowByHandle(ctx context.Context, handle string) (*automationType.Workflow, error)
		LookupAutomationWorkflowByProjectIDHandle(ctx context.Context, projectID uint64, handle string) (*automationType.Workflow, error)
	}

	ChatMembers interface {
		SearchChatMembers(ctx context.Context, f systemType.ChatMemberFilter) (systemType.ChatMemberSet, systemType.ChatMemberFilter, error)
		CreateChatMember(ctx context.Context, rr ...*systemType.ChatMember) error
		UpdateChatMember(ctx context.Context, rr ...*systemType.ChatMember) error
		UpsertChatMember(ctx context.Context, rr ...*systemType.ChatMember) error
		DeleteChatMember(ctx context.Context, rr ...*systemType.ChatMember) error

		DeleteChatMemberByRoomIDUserID(ctx context.Context, roomID uint64, userID uint64) error
		TruncateChatMembers(ctx context.Context) error
	}

	ChatMessages interface {
		SearchChatMessages(ctx context.Context, f systemType.ChatMessageFilter) (systemType.ChatMessageSet, systemType.ChatMessageFilter, error)
		CreateChatMessage(ctx context.Context, rr ...*systemType.ChatMessage) error
		UpdateChatMessage(ctx context.Context, rr ...*systemType.ChatMessage) error
		UpsertChatMessage(ctx context.Context, rr ...*systemType.ChatMessage) error
		DeleteChatMessage(ctx context.Context, rr ...*systemType.ChatMessage) error

		DeleteChatMessageByID(ctx context.Context, id uint64) error
		TruncateChatMessages(ctx context.Context) error
		LookupChatMessageByID(ctx context.Context, id uint64) (*systemType.ChatMessage, error)
	}

	ChatReactions interface {
		SearchChatReactions(ctx context.Context, f systemType.ChatReactionFilter) (systemType.ChatReactionSet, systemType.ChatReactionFilter, error)
		CreateChatReaction(ctx context.Context, rr ...*systemType.ChatReaction) error
		UpdateChatReaction(ctx context.Context, rr ...*systemType.ChatReaction) error
		UpsertChatReaction(ctx context.Context, rr ...*systemType.ChatReaction) error
		DeleteChatReaction(ctx context.Context, rr ...*systemType.ChatReaction) error

		DeleteChatReactionByMessageIDUserIDEmoji(ctx context.Context, messageID uint64, userID uint64, emoji string) error
		TruncateChatReactions(ctx context.Context) error
		DeleteChatReactionsByMessageID(ctx context.Context, messageID uint64) error
	}

	ChatRooms interface {
		SearchChatRooms(ctx context.Context, f systemType.ChatRoomFilter) (systemType.ChatRoomSet, systemType.ChatRoomFilter, error)
		CreateChatRoom(ctx context.Context, rr ...*systemType.ChatRoom) error
		UpdateChatRoom(ctx context.Context, rr ...*systemType.ChatRoom) error
		UpsertChatRoom(ctx context.Context, rr ...*systemType.ChatRoom) error
		DeleteChatRoom(ctx context.Context, rr ...*systemType.ChatRoom) error

		DeleteChatRoomByID(ctx context.Context, id uint64) error
		TruncateChatRooms(ctx context.Context) error
		LookupChatRoomByID(ctx context.Context, id uint64) (*systemType.ChatRoom, error)
		AdvanceChatRoom(ctx context.Context, roomID uint64, messageID uint64) (int, error)
	}

	Chatbots interface {
		SearchChatbots(ctx context.Context, f systemType.ChatbotFilter) (systemType.ChatbotSet, systemType.ChatbotFilter, error)
		CreateChatbot(ctx context.Context, rr ...*systemType.Chatbot) error
		UpdateChatbot(ctx context.Context, rr ...*systemType.Chatbot) error
		UpsertChatbot(ctx context.Context, rr ...*systemType.Chatbot) error
		DeleteChatbot(ctx context.Context, rr ...*systemType.Chatbot) error

		DeleteChatbotByID(ctx context.Context, id uint64) error
		TruncateChatbots(ctx context.Context) error
		LookupChatbotByID(ctx context.Context, id uint64) (*systemType.Chatbot, error)
		LookupChatbotByProjectIDHandle(ctx context.Context, projectID uint64, handle string) (*systemType.Chatbot, error)
		LookupChatbotByWidgetKey(ctx context.Context, widgetKey string) (*systemType.Chatbot, error)
	}

	ChatbotSessions interface {
		SearchChatbotSessions(ctx context.Context, f systemType.ChatbotSessionFilter) (systemType.ChatbotSessionSet, systemType.ChatbotSessionFilter, error)
		CreateChatbotSession(ctx context.Context, rr ...*systemType.ChatbotSession) error
		UpdateChatbotSession(ctx context.Context, rr ...*systemType.ChatbotSession) error
		UpsertChatbotSession(ctx context.Context, rr ...*systemType.ChatbotSession) error
		DeleteChatbotSession(ctx context.Context, rr ...*systemType.ChatbotSession) error

		DeleteChatbotSessionByID(ctx context.Context, id uint64) error
		TruncateChatbotSessions(ctx context.Context) error
		LookupChatbotSessionByID(ctx context.Context, id uint64) (*systemType.ChatbotSession, error)
		LookupChatbotSessionByChatbotID(ctx context.Context, chatbotID uint64) (*systemType.ChatbotSession, error)
	}

	ChatbotSessionHandoffs interface {
		SearchChatbotSessionHandoffs(ctx context.Context, f systemType.ChatbotSessionHandoffFilter) (systemType.ChatbotSessionHandoffSet, systemType.ChatbotSessionHandoffFilter, error)
		CreateChatbotSessionHandoff(ctx context.Context, rr ...*systemType.ChatbotSessionHandoff) error
		UpdateChatbotSessionHandoff(ctx context.Context, rr ...*systemType.ChatbotSessionHandoff) error
		UpsertChatbotSessionHandoff(ctx context.Context, rr ...*systemType.ChatbotSessionHandoff) error
		DeleteChatbotSessionHandoff(ctx context.Context, rr ...*systemType.ChatbotSessionHandoff) error

		DeleteChatbotSessionHandoffByID(ctx context.Context, id uint64) error
		TruncateChatbotSessionHandoffs(ctx context.Context) error
		LookupChatbotSessionHandoffByID(ctx context.Context, id uint64) (*systemType.ChatbotSessionHandoff, error)
		LookupChatbotSessionHandoffBySessionID(ctx context.Context, sessionID uint64) (*systemType.ChatbotSessionHandoff, error)
		LookupChatbotSessionHandoffByStatus(ctx context.Context, status string) (*systemType.ChatbotSessionHandoff, error)
	}

	ChatbotSessionSteps interface {
		SearchChatbotSessionSteps(ctx context.Context, f systemType.ChatbotSessionStepFilter) (systemType.ChatbotSessionStepSet, systemType.ChatbotSessionStepFilter, error)
		CreateChatbotSessionStep(ctx context.Context, rr ...*systemType.ChatbotSessionStep) error
		UpdateChatbotSessionStep(ctx context.Context, rr ...*systemType.ChatbotSessionStep) error
		UpsertChatbotSessionStep(ctx context.Context, rr ...*systemType.ChatbotSessionStep) error
		DeleteChatbotSessionStep(ctx context.Context, rr ...*systemType.ChatbotSessionStep) error

		DeleteChatbotSessionStepByID(ctx context.Context, id uint64) error
		TruncateChatbotSessionSteps(ctx context.Context) error
		LookupChatbotSessionStepByID(ctx context.Context, id uint64) (*systemType.ChatbotSessionStep, error)
		LookupChatbotSessionStepBySessionID(ctx context.Context, sessionID uint64) (*systemType.ChatbotSessionStep, error)
		LookupChatbotSessionStepByConversationID(ctx context.Context, conversationID uint64) (*systemType.ChatbotSessionStep, error)
	}

	ComposeAttachments interface {
		SearchComposeAttachments(ctx context.Context, f composeType.AttachmentFilter) (composeType.AttachmentSet, composeType.AttachmentFilter, error)
		CreateComposeAttachment(ctx context.Context, rr ...*composeType.Attachment) error
		UpdateComposeAttachment(ctx context.Context, rr ...*composeType.Attachment) error
		UpsertComposeAttachment(ctx context.Context, rr ...*composeType.Attachment) error
		DeleteComposeAttachment(ctx context.Context, rr ...*composeType.Attachment) error

		DeleteComposeAttachmentByID(ctx context.Context, id uint64) error
		TruncateComposeAttachments(ctx context.Context) error
		LookupComposeAttachmentByID(ctx context.Context, id uint64) (*composeType.Attachment, error)
	}

	ComposeCharts interface {
		SearchComposeCharts(ctx context.Context, f composeType.ChartFilter) (composeType.ChartSet, composeType.ChartFilter, error)
		CreateComposeChart(ctx context.Context, rr ...*composeType.Chart) error
		UpdateComposeChart(ctx context.Context, rr ...*composeType.Chart) error
		UpsertComposeChart(ctx context.Context, rr ...*composeType.Chart) error
		DeleteComposeChart(ctx context.Context, rr ...*composeType.Chart) error

		DeleteComposeChartByID(ctx context.Context, id uint64) error
		TruncateComposeCharts(ctx context.Context) error
		LookupComposeChartByID(ctx context.Context, id uint64) (*composeType.Chart, error)
		LookupComposeChartByNamespaceIDHandle(ctx context.Context, namespaceID uint64, handle string) (*composeType.Chart, error)
	}

	ComposeModules interface {
		SearchComposeModules(ctx context.Context, f composeType.ModuleFilter) (composeType.ModuleSet, composeType.ModuleFilter, error)
		CreateComposeModule(ctx context.Context, rr ...*composeType.Module) error
		UpdateComposeModule(ctx context.Context, rr ...*composeType.Module) error
		UpsertComposeModule(ctx context.Context, rr ...*composeType.Module) error
		DeleteComposeModule(ctx context.Context, rr ...*composeType.Module) error

		DeleteComposeModuleByID(ctx context.Context, id uint64) error
		TruncateComposeModules(ctx context.Context) error
		LookupComposeModuleByNamespaceIDHandle(ctx context.Context, namespaceID uint64, handle string) (*composeType.Module, error)
		LookupComposeModuleByNamespaceIDName(ctx context.Context, namespaceID uint64, name string) (*composeType.Module, error)
		LookupComposeModuleByID(ctx context.Context, id uint64) (*composeType.Module, error)
	}

	ComposeModuleFields interface {
		SearchComposeModuleFields(ctx context.Context, f composeType.ModuleFieldFilter) (composeType.ModuleFieldSet, composeType.ModuleFieldFilter, error)
		CreateComposeModuleField(ctx context.Context, rr ...*composeType.ModuleField) error
		UpdateComposeModuleField(ctx context.Context, rr ...*composeType.ModuleField) error
		UpsertComposeModuleField(ctx context.Context, rr ...*composeType.ModuleField) error
		DeleteComposeModuleField(ctx context.Context, rr ...*composeType.ModuleField) error

		DeleteComposeModuleFieldByID(ctx context.Context, id uint64) error
		TruncateComposeModuleFields(ctx context.Context) error
		LookupComposeModuleFieldByModuleIDName(ctx context.Context, moduleID uint64, name string) (*composeType.ModuleField, error)
		LookupComposeModuleFieldByID(ctx context.Context, id uint64) (*composeType.ModuleField, error)
	}

	ComposeNamespaces interface {
		SearchComposeNamespaces(ctx context.Context, f composeType.NamespaceFilter) (composeType.NamespaceSet, composeType.NamespaceFilter, error)
		CreateComposeNamespace(ctx context.Context, rr ...*composeType.Namespace) error
		UpdateComposeNamespace(ctx context.Context, rr ...*composeType.Namespace) error
		UpsertComposeNamespace(ctx context.Context, rr ...*composeType.Namespace) error
		DeleteComposeNamespace(ctx context.Context, rr ...*composeType.Namespace) error

		DeleteComposeNamespaceByID(ctx context.Context, id uint64) error
		TruncateComposeNamespaces(ctx context.Context) error
		LookupComposeNamespaceBySlug(ctx context.Context, slug string) (*composeType.Namespace, error)
		LookupComposeNamespaceByID(ctx context.Context, id uint64) (*composeType.Namespace, error)
	}

	ComposePages interface {
		SearchComposePages(ctx context.Context, f composeType.PageFilter) (composeType.PageSet, composeType.PageFilter, error)
		CreateComposePage(ctx context.Context, rr ...*composeType.Page) error
		UpdateComposePage(ctx context.Context, rr ...*composeType.Page) error
		UpsertComposePage(ctx context.Context, rr ...*composeType.Page) error
		DeleteComposePage(ctx context.Context, rr ...*composeType.Page) error

		DeleteComposePageByID(ctx context.Context, id uint64) error
		TruncateComposePages(ctx context.Context) error
		LookupComposePageByNamespaceIDHandle(ctx context.Context, namespaceID uint64, handle string) (*composeType.Page, error)
		LookupComposePageByNamespaceIDModuleID(ctx context.Context, namespaceID uint64, moduleID uint64) (*composeType.Page, error)
		LookupComposePageByID(ctx context.Context, id uint64) (*composeType.Page, error)
		ReorderComposePages(ctx context.Context, namespace_id uint64, parent_id uint64, page_ids []uint64) error
	}

	ComposePageLayouts interface {
		SearchComposePageLayouts(ctx context.Context, f composeType.PageLayoutFilter) (composeType.PageLayoutSet, composeType.PageLayoutFilter, error)
		CreateComposePageLayout(ctx context.Context, rr ...*composeType.PageLayout) error
		UpdateComposePageLayout(ctx context.Context, rr ...*composeType.PageLayout) error
		UpsertComposePageLayout(ctx context.Context, rr ...*composeType.PageLayout) error
		DeleteComposePageLayout(ctx context.Context, rr ...*composeType.PageLayout) error

		DeleteComposePageLayoutByID(ctx context.Context, id uint64) error
		TruncateComposePageLayouts(ctx context.Context) error
		LookupComposePageLayoutByNamespaceIDHandle(ctx context.Context, namespaceID uint64, handle string) (*composeType.PageLayout, error)
		LookupComposePageLayoutByNamespaceIDPageIDHandle(ctx context.Context, namespaceID uint64, pageID uint64, handle string) (*composeType.PageLayout, error)
		LookupComposePageLayoutByID(ctx context.Context, id uint64) (*composeType.PageLayout, error)
		ReorderComposePageLayouts(ctx context.Context, namespace_id uint64, page_id uint64, page_layout_ids []uint64) error
	}

	ConfiguredConnections interface {
		SearchConfiguredConnections(ctx context.Context, f systemType.ConfiguredConnectionFilter) (systemType.ConfiguredConnectionSet, systemType.ConfiguredConnectionFilter, error)
		CreateConfiguredConnection(ctx context.Context, rr ...*systemType.ConfiguredConnection) error
		UpdateConfiguredConnection(ctx context.Context, rr ...*systemType.ConfiguredConnection) error
		UpsertConfiguredConnection(ctx context.Context, rr ...*systemType.ConfiguredConnection) error
		DeleteConfiguredConnection(ctx context.Context, rr ...*systemType.ConfiguredConnection) error

		DeleteConfiguredConnectionByID(ctx context.Context, id uint64) error
		TruncateConfiguredConnections(ctx context.Context) error
		LookupConfiguredConnectionByID(ctx context.Context, id uint64) (*systemType.ConfiguredConnection, error)
	}

	Connections interface {
		SearchConnections(ctx context.Context, f systemType.ConnectionFilter) (systemType.ConnectionSet, systemType.ConnectionFilter, error)
		CreateConnection(ctx context.Context, rr ...*systemType.Connection) error
		UpdateConnection(ctx context.Context, rr ...*systemType.Connection) error
		UpsertConnection(ctx context.Context, rr ...*systemType.Connection) error
		DeleteConnection(ctx context.Context, rr ...*systemType.Connection) error

		DeleteConnectionByID(ctx context.Context, id uint64) error
		TruncateConnections(ctx context.Context) error
		LookupConnectionByID(ctx context.Context, id uint64) (*systemType.Connection, error)
		LookupConnectionByHandle(ctx context.Context, handle string) (*systemType.Connection, error)
	}

	Credentials interface {
		SearchCredentials(ctx context.Context, f systemType.CredentialFilter) (systemType.CredentialSet, systemType.CredentialFilter, error)
		CreateCredential(ctx context.Context, rr ...*systemType.Credential) error
		UpdateCredential(ctx context.Context, rr ...*systemType.Credential) error
		UpsertCredential(ctx context.Context, rr ...*systemType.Credential) error
		DeleteCredential(ctx context.Context, rr ...*systemType.Credential) error

		DeleteCredentialByID(ctx context.Context, id uint64) error
		TruncateCredentials(ctx context.Context) error
		LookupCredentialByID(ctx context.Context, id uint64) (*systemType.Credential, error)
		SearchCredentialsRaw(ctx context.Context) (systemType.CredentialRawSet, error)
	}

	DalConnections interface {
		SearchDalConnections(ctx context.Context, f systemType.DalConnectionFilter) (systemType.DalConnectionSet, systemType.DalConnectionFilter, error)
		CreateDalConnection(ctx context.Context, rr ...*systemType.DalConnection) error
		UpdateDalConnection(ctx context.Context, rr ...*systemType.DalConnection) error
		UpsertDalConnection(ctx context.Context, rr ...*systemType.DalConnection) error
		DeleteDalConnection(ctx context.Context, rr ...*systemType.DalConnection) error

		DeleteDalConnectionByID(ctx context.Context, id uint64) error
		TruncateDalConnections(ctx context.Context) error
		LookupDalConnectionByID(ctx context.Context, id uint64) (*systemType.DalConnection, error)
		LookupDalConnectionByHandle(ctx context.Context, handle string) (*systemType.DalConnection, error)
	}

	DalSchemaAlterations interface {
		SearchDalSchemaAlterations(ctx context.Context, f systemType.DalSchemaAlterationFilter) (systemType.DalSchemaAlterationSet, systemType.DalSchemaAlterationFilter, error)
		CreateDalSchemaAlteration(ctx context.Context, rr ...*systemType.DalSchemaAlteration) error
		UpdateDalSchemaAlteration(ctx context.Context, rr ...*systemType.DalSchemaAlteration) error
		UpsertDalSchemaAlteration(ctx context.Context, rr ...*systemType.DalSchemaAlteration) error
		DeleteDalSchemaAlteration(ctx context.Context, rr ...*systemType.DalSchemaAlteration) error

		DeleteDalSchemaAlterationByID(ctx context.Context, id uint64) error
		TruncateDalSchemaAlterations(ctx context.Context) error
		LookupDalSchemaAlterationByID(ctx context.Context, id uint64) (*systemType.DalSchemaAlteration, error)
	}

	DmlConnections interface {
		SearchDmlConnections(ctx context.Context, f systemType.DmlConnectionFilter) (systemType.DmlConnectionSet, systemType.DmlConnectionFilter, error)
		CreateDmlConnection(ctx context.Context, rr ...*systemType.DmlConnection) error
		UpdateDmlConnection(ctx context.Context, rr ...*systemType.DmlConnection) error
		UpsertDmlConnection(ctx context.Context, rr ...*systemType.DmlConnection) error
		DeleteDmlConnection(ctx context.Context, rr ...*systemType.DmlConnection) error

		DeleteDmlConnectionByID(ctx context.Context, id uint64) error
		TruncateDmlConnections(ctx context.Context) error
		LookupDmlConnectionByID(ctx context.Context, id uint64) (*systemType.DmlConnection, error)
		LookupDmlConnectionByHandle(ctx context.Context, handle string) (*systemType.DmlConnection, error)
	}

	DmlImportRuns interface {
		SearchDmlImportRuns(ctx context.Context, f systemType.DmlImportRunFilter) (systemType.DmlImportRunSet, systemType.DmlImportRunFilter, error)
		CreateDmlImportRun(ctx context.Context, rr ...*systemType.DmlImportRun) error
		UpdateDmlImportRun(ctx context.Context, rr ...*systemType.DmlImportRun) error
		UpsertDmlImportRun(ctx context.Context, rr ...*systemType.DmlImportRun) error
		DeleteDmlImportRun(ctx context.Context, rr ...*systemType.DmlImportRun) error

		DeleteDmlImportRunByID(ctx context.Context, id uint64) error
		TruncateDmlImportRuns(ctx context.Context) error
		LookupDmlImportRunByID(ctx context.Context, id uint64) (*systemType.DmlImportRun, error)
		LookupDmlImportRunByMappingID(ctx context.Context, mappingID uint64) (*systemType.DmlImportRun, error)
	}

	DmlMappings interface {
		SearchDmlMappings(ctx context.Context, f systemType.DmlMappingFilter) (systemType.DmlMappingSet, systemType.DmlMappingFilter, error)
		CreateDmlMapping(ctx context.Context, rr ...*systemType.DmlMapping) error
		UpdateDmlMapping(ctx context.Context, rr ...*systemType.DmlMapping) error
		UpsertDmlMapping(ctx context.Context, rr ...*systemType.DmlMapping) error
		DeleteDmlMapping(ctx context.Context, rr ...*systemType.DmlMapping) error

		DeleteDmlMappingByID(ctx context.Context, id uint64) error
		TruncateDmlMappings(ctx context.Context) error
		LookupDmlMappingByID(ctx context.Context, id uint64) (*systemType.DmlMapping, error)
		LookupDmlMappingByConnectionIDSourceIdent(ctx context.Context, connectionID uint64, sourceIdent string) (*systemType.DmlMapping, error)
	}

	FederationExposedModules interface {
		SearchFederationExposedModules(ctx context.Context, f federationType.ExposedModuleFilter) (federationType.ExposedModuleSet, federationType.ExposedModuleFilter, error)
		CreateFederationExposedModule(ctx context.Context, rr ...*federationType.ExposedModule) error
		UpdateFederationExposedModule(ctx context.Context, rr ...*federationType.ExposedModule) error
		UpsertFederationExposedModule(ctx context.Context, rr ...*federationType.ExposedModule) error
		DeleteFederationExposedModule(ctx context.Context, rr ...*federationType.ExposedModule) error

		DeleteFederationExposedModuleByID(ctx context.Context, id uint64) error
		TruncateFederationExposedModules(ctx context.Context) error
		LookupFederationExposedModuleByID(ctx context.Context, id uint64) (*federationType.ExposedModule, error)
	}

	FederationModuleMappings interface {
		SearchFederationModuleMappings(ctx context.Context, f federationType.ModuleMappingFilter) (federationType.ModuleMappingSet, federationType.ModuleMappingFilter, error)
		CreateFederationModuleMapping(ctx context.Context, rr ...*federationType.ModuleMapping) error
		UpdateFederationModuleMapping(ctx context.Context, rr ...*federationType.ModuleMapping) error
		UpsertFederationModuleMapping(ctx context.Context, rr ...*federationType.ModuleMapping) error
		DeleteFederationModuleMapping(ctx context.Context, rr ...*federationType.ModuleMapping) error

		DeleteFederationModuleMappingByFederationModuleID(ctx context.Context, federationModuleID uint64) error
		TruncateFederationModuleMappings(ctx context.Context) error
		LookupFederationModuleMappingByFederationModuleIDComposeModuleIDComposeNamespaceID(ctx context.Context, federationModuleID uint64, composeModuleID uint64, composeNamespaceID uint64) (*federationType.ModuleMapping, error)
		LookupFederationModuleMappingByFederationModuleID(ctx context.Context, federationModuleID uint64) (*federationType.ModuleMapping, error)
	}

	FederationNodes interface {
		SearchFederationNodes(ctx context.Context, f federationType.NodeFilter) (federationType.NodeSet, federationType.NodeFilter, error)
		CreateFederationNode(ctx context.Context, rr ...*federationType.Node) error
		UpdateFederationNode(ctx context.Context, rr ...*federationType.Node) error
		UpsertFederationNode(ctx context.Context, rr ...*federationType.Node) error
		DeleteFederationNode(ctx context.Context, rr ...*federationType.Node) error

		DeleteFederationNodeByID(ctx context.Context, id uint64) error
		TruncateFederationNodes(ctx context.Context) error
		LookupFederationNodeByID(ctx context.Context, id uint64) (*federationType.Node, error)
		LookupFederationNodeByBaseURLSharedNodeID(ctx context.Context, baseURL string, sharedNodeID uint64) (*federationType.Node, error)
		LookupFederationNodeBySharedNodeID(ctx context.Context, sharedNodeID uint64) (*federationType.Node, error)
	}

	FederationNodeSyncs interface {
		SearchFederationNodeSyncs(ctx context.Context, f federationType.NodeSyncFilter) (federationType.NodeSyncSet, federationType.NodeSyncFilter, error)
		CreateFederationNodeSync(ctx context.Context, rr ...*federationType.NodeSync) error
		UpdateFederationNodeSync(ctx context.Context, rr ...*federationType.NodeSync) error
		UpsertFederationNodeSync(ctx context.Context, rr ...*federationType.NodeSync) error
		DeleteFederationNodeSync(ctx context.Context, rr ...*federationType.NodeSync) error

		TruncateFederationNodeSyncs(ctx context.Context) error
		LookupFederationNodeSyncByNodeID(ctx context.Context, nodeID uint64) (*federationType.NodeSync, error)
		LookupFederationNodeSyncByNodeIDModuleIDSyncTypeSyncStatus(ctx context.Context, nodeID uint64, moduleID uint64, syncType string, syncStatus string) (*federationType.NodeSync, error)
	}

	FederationSharedModules interface {
		SearchFederationSharedModules(ctx context.Context, f federationType.SharedModuleFilter) (federationType.SharedModuleSet, federationType.SharedModuleFilter, error)
		CreateFederationSharedModule(ctx context.Context, rr ...*federationType.SharedModule) error
		UpdateFederationSharedModule(ctx context.Context, rr ...*federationType.SharedModule) error
		UpsertFederationSharedModule(ctx context.Context, rr ...*federationType.SharedModule) error
		DeleteFederationSharedModule(ctx context.Context, rr ...*federationType.SharedModule) error

		DeleteFederationSharedModuleByID(ctx context.Context, id uint64) error
		TruncateFederationSharedModules(ctx context.Context) error
		LookupFederationSharedModuleByID(ctx context.Context, id uint64) (*federationType.SharedModule, error)
	}

	Flags interface {
		SearchFlags(ctx context.Context, f flagType.FlagFilter) (flagType.FlagSet, flagType.FlagFilter, error)
		CreateFlag(ctx context.Context, rr ...*flagType.Flag) error
		UpdateFlag(ctx context.Context, rr ...*flagType.Flag) error
		UpsertFlag(ctx context.Context, rr ...*flagType.Flag) error
		DeleteFlag(ctx context.Context, rr ...*flagType.Flag) error

		DeleteFlagByKindResourceIDOwnedByName(ctx context.Context, kind string, resourceID uint64, ownedBy uint64, name string) error
		TruncateFlags(ctx context.Context) error
		LookupFlagByKindResourceIDOwnedByName(ctx context.Context, kind string, resourceID uint64, ownedBy uint64, name string) (*flagType.Flag, error)
	}

	KnowledgeBases interface {
		SearchKnowledgeBases(ctx context.Context, f systemType.KnowledgeBaseFilter) (systemType.KnowledgeBaseSet, systemType.KnowledgeBaseFilter, error)
		CreateKnowledgeBase(ctx context.Context, rr ...*systemType.KnowledgeBase) error
		UpdateKnowledgeBase(ctx context.Context, rr ...*systemType.KnowledgeBase) error
		UpsertKnowledgeBase(ctx context.Context, rr ...*systemType.KnowledgeBase) error
		DeleteKnowledgeBase(ctx context.Context, rr ...*systemType.KnowledgeBase) error

		DeleteKnowledgeBaseByID(ctx context.Context, id uint64) error
		TruncateKnowledgeBases(ctx context.Context) error
		LookupKnowledgeBaseByID(ctx context.Context, id uint64) (*systemType.KnowledgeBase, error)
		LookupKnowledgeBaseByProjectIDHandle(ctx context.Context, projectID uint64, handle string) (*systemType.KnowledgeBase, error)
	}

	KnowledgePassages interface {
		SearchKnowledgePassages(ctx context.Context, f systemType.KnowledgePassageFilter) (systemType.KnowledgePassageSet, systemType.KnowledgePassageFilter, error)
		CreateKnowledgePassage(ctx context.Context, rr ...*systemType.KnowledgePassage) error
		UpdateKnowledgePassage(ctx context.Context, rr ...*systemType.KnowledgePassage) error
		UpsertKnowledgePassage(ctx context.Context, rr ...*systemType.KnowledgePassage) error
		DeleteKnowledgePassage(ctx context.Context, rr ...*systemType.KnowledgePassage) error

		DeleteKnowledgePassageByID(ctx context.Context, id uint64) error
		TruncateKnowledgePassages(ctx context.Context) error
		LookupKnowledgePassageByID(ctx context.Context, id uint64) (*systemType.KnowledgePassage, error)
	}

	KnowledgeSources interface {
		SearchKnowledgeSources(ctx context.Context, f systemType.KnowledgeSourceFilter) (systemType.KnowledgeSourceSet, systemType.KnowledgeSourceFilter, error)
		CreateKnowledgeSource(ctx context.Context, rr ...*systemType.KnowledgeSource) error
		UpdateKnowledgeSource(ctx context.Context, rr ...*systemType.KnowledgeSource) error
		UpsertKnowledgeSource(ctx context.Context, rr ...*systemType.KnowledgeSource) error
		DeleteKnowledgeSource(ctx context.Context, rr ...*systemType.KnowledgeSource) error

		DeleteKnowledgeSourceByID(ctx context.Context, id uint64) error
		TruncateKnowledgeSources(ctx context.Context) error
		LookupKnowledgeSourceByID(ctx context.Context, id uint64) (*systemType.KnowledgeSource, error)
	}

	Labels interface {
		SearchLabels(ctx context.Context, f labelsType.LabelFilter) (labelsType.LabelSet, labelsType.LabelFilter, error)
		CreateLabel(ctx context.Context, rr ...*labelsType.Label) error
		UpdateLabel(ctx context.Context, rr ...*labelsType.Label) error
		UpsertLabel(ctx context.Context, rr ...*labelsType.Label) error
		DeleteLabel(ctx context.Context, rr ...*labelsType.Label) error

		DeleteLabelByKindResourceIDName(ctx context.Context, kind string, resourceID uint64, name string) error
		TruncateLabels(ctx context.Context) error
		LookupLabelByKindResourceIDName(ctx context.Context, kind string, resourceID uint64, name string) (*labelsType.Label, error)
		DeleteExtraLabels(ctx context.Context, kind string, resourceId uint64, name ...string) error
	}

	LabelDefinitions interface {
		SearchLabelDefinitions(ctx context.Context, f systemType.LabelDefinitionFilter) (systemType.LabelDefinitionSet, systemType.LabelDefinitionFilter, error)
		CreateLabelDefinition(ctx context.Context, rr ...*systemType.LabelDefinition) error
		UpdateLabelDefinition(ctx context.Context, rr ...*systemType.LabelDefinition) error
		UpsertLabelDefinition(ctx context.Context, rr ...*systemType.LabelDefinition) error
		DeleteLabelDefinition(ctx context.Context, rr ...*systemType.LabelDefinition) error

		DeleteLabelDefinitionByID(ctx context.Context, id uint64) error
		TruncateLabelDefinitions(ctx context.Context) error
		LookupLabelDefinitionByID(ctx context.Context, id uint64) (*systemType.LabelDefinition, error)
	}

	LlmProviders interface {
		SearchLlmProviders(ctx context.Context, f systemType.LlmProviderFilter) (systemType.LlmProviderSet, systemType.LlmProviderFilter, error)
		CreateLlmProvider(ctx context.Context, rr ...*systemType.LlmProvider) error
		UpdateLlmProvider(ctx context.Context, rr ...*systemType.LlmProvider) error
		UpsertLlmProvider(ctx context.Context, rr ...*systemType.LlmProvider) error
		DeleteLlmProvider(ctx context.Context, rr ...*systemType.LlmProvider) error

		DeleteLlmProviderByID(ctx context.Context, id uint64) error
		TruncateLlmProviders(ctx context.Context) error
		LookupLlmProviderByID(ctx context.Context, id uint64) (*systemType.LlmProvider, error)
		LookupLlmProviderByHandle(ctx context.Context, handle string) (*systemType.LlmProvider, error)
	}

	LlmUsages interface {
		SearchLlmUsages(ctx context.Context, f systemType.LlmUsageFilter) (systemType.LlmUsageSet, systemType.LlmUsageFilter, error)
		CreateLlmUsage(ctx context.Context, rr ...*systemType.LlmUsage) error
		UpdateLlmUsage(ctx context.Context, rr ...*systemType.LlmUsage) error
		UpsertLlmUsage(ctx context.Context, rr ...*systemType.LlmUsage) error
		DeleteLlmUsage(ctx context.Context, rr ...*systemType.LlmUsage) error

		DeleteLlmUsageByID(ctx context.Context, id uint64) error
		TruncateLlmUsages(ctx context.Context) error
		LookupLlmUsageByID(ctx context.Context, id uint64) (*systemType.LlmUsage, error)
		SumLlmUsage(ctx context.Context, f systemType.LlmUsageSumFilter) ([]systemType.LlmUsageSum, error)
	}

	McpSessions interface {
		SearchMcpSessions(ctx context.Context, f systemType.McpSessionFilter) (systemType.McpSessionSet, systemType.McpSessionFilter, error)
		CreateMcpSession(ctx context.Context, rr ...*systemType.McpSession) error
		UpdateMcpSession(ctx context.Context, rr ...*systemType.McpSession) error
		UpsertMcpSession(ctx context.Context, rr ...*systemType.McpSession) error
		DeleteMcpSession(ctx context.Context, rr ...*systemType.McpSession) error

		DeleteMcpSessionByID(ctx context.Context, id uint64) error
		TruncateMcpSessions(ctx context.Context) error
		LookupMcpSessionByID(ctx context.Context, id uint64) (*systemType.McpSession, error)
	}

	McpToolCalls interface {
		SearchMcpToolCalls(ctx context.Context, f systemType.McpToolCallFilter) (systemType.McpToolCallSet, systemType.McpToolCallFilter, error)
		CreateMcpToolCall(ctx context.Context, rr ...*systemType.McpToolCall) error
		UpdateMcpToolCall(ctx context.Context, rr ...*systemType.McpToolCall) error
		UpsertMcpToolCall(ctx context.Context, rr ...*systemType.McpToolCall) error
		DeleteMcpToolCall(ctx context.Context, rr ...*systemType.McpToolCall) error

		DeleteMcpToolCallByID(ctx context.Context, id uint64) error
		TruncateMcpToolCalls(ctx context.Context) error
		LookupMcpToolCallByID(ctx context.Context, id uint64) (*systemType.McpToolCall, error)
		McpSessionIDs(ctx context.Context, q systemType.McpSessionQuery) ([]uint64, error)
		McpSessionFacets(ctx context.Context, q systemType.McpSessionQuery) (*systemType.McpSessionFacets, error)
	}

	Notifications interface {
		SearchNotifications(ctx context.Context, f systemType.NotificationFilter) (systemType.NotificationSet, systemType.NotificationFilter, error)
		CreateNotification(ctx context.Context, rr ...*systemType.Notification) error
		UpdateNotification(ctx context.Context, rr ...*systemType.Notification) error
		UpsertNotification(ctx context.Context, rr ...*systemType.Notification) error
		DeleteNotification(ctx context.Context, rr ...*systemType.Notification) error

		DeleteNotificationByID(ctx context.Context, id uint64) error
		TruncateNotifications(ctx context.Context) error
		LookupNotificationByID(ctx context.Context, id uint64) (*systemType.Notification, error)
	}

	Projects interface {
		SearchProjects(ctx context.Context, f systemType.ProjectFilter) (systemType.ProjectSet, systemType.ProjectFilter, error)
		CreateProject(ctx context.Context, rr ...*systemType.Project) error
		UpdateProject(ctx context.Context, rr ...*systemType.Project) error
		UpsertProject(ctx context.Context, rr ...*systemType.Project) error
		DeleteProject(ctx context.Context, rr ...*systemType.Project) error

		DeleteProjectByID(ctx context.Context, id uint64) error
		TruncateProjects(ctx context.Context) error
		LookupProjectByID(ctx context.Context, id uint64) (*systemType.Project, error)
		LookupProjectByHandle(ctx context.Context, handle string) (*systemType.Project, error)
	}

	ProjectAiSystems interface {
		SearchProjectAiSystems(ctx context.Context, f systemType.ProjectAiSystemFilter) (systemType.ProjectAiSystemSet, systemType.ProjectAiSystemFilter, error)
		CreateProjectAiSystem(ctx context.Context, rr ...*systemType.ProjectAiSystem) error
		UpdateProjectAiSystem(ctx context.Context, rr ...*systemType.ProjectAiSystem) error
		UpsertProjectAiSystem(ctx context.Context, rr ...*systemType.ProjectAiSystem) error
		DeleteProjectAiSystem(ctx context.Context, rr ...*systemType.ProjectAiSystem) error

		DeleteProjectAiSystemByID(ctx context.Context, id uint64) error
		TruncateProjectAiSystems(ctx context.Context) error
		LookupProjectAiSystemByID(ctx context.Context, id uint64) (*systemType.ProjectAiSystem, error)
		LookupProjectAiSystemByProjectIDHandle(ctx context.Context, projectID uint64, handle string) (*systemType.ProjectAiSystem, error)
	}

	ProjectAiSystemEntrys interface {
		SearchProjectAiSystemEntrys(ctx context.Context, f systemType.ProjectAiSystemEntryFilter) (systemType.ProjectAiSystemEntrySet, systemType.ProjectAiSystemEntryFilter, error)
		CreateProjectAiSystemEntry(ctx context.Context, rr ...*systemType.ProjectAiSystemEntry) error
		UpdateProjectAiSystemEntry(ctx context.Context, rr ...*systemType.ProjectAiSystemEntry) error
		UpsertProjectAiSystemEntry(ctx context.Context, rr ...*systemType.ProjectAiSystemEntry) error
		DeleteProjectAiSystemEntry(ctx context.Context, rr ...*systemType.ProjectAiSystemEntry) error

		DeleteProjectAiSystemEntryByProjectAiSystemIDResourceRef(ctx context.Context, projectAiSystemID uint64, resourceRef string) error
		TruncateProjectAiSystemEntrys(ctx context.Context) error
		LookupProjectAiSystemEntryByProjectAiSystemIDResourceRef(ctx context.Context, projectAiSystemID uint64, resourceRef string) (*systemType.ProjectAiSystemEntry, error)
	}

	ProjectCdns interface {
		SearchProjectCdns(ctx context.Context, f systemType.ProjectCdnFilter) (systemType.ProjectCdnSet, systemType.ProjectCdnFilter, error)
		CreateProjectCdn(ctx context.Context, rr ...*systemType.ProjectCdn) error
		UpdateProjectCdn(ctx context.Context, rr ...*systemType.ProjectCdn) error
		UpsertProjectCdn(ctx context.Context, rr ...*systemType.ProjectCdn) error
		DeleteProjectCdn(ctx context.Context, rr ...*systemType.ProjectCdn) error

		DeleteProjectCdnByID(ctx context.Context, id uint64) error
		TruncateProjectCdns(ctx context.Context) error
		LookupProjectCdnByID(ctx context.Context, id uint64) (*systemType.ProjectCdn, error)
	}

	ProjectDpias interface {
		SearchProjectDpias(ctx context.Context, f systemType.ProjectDpiaFilter) (systemType.ProjectDpiaSet, systemType.ProjectDpiaFilter, error)
		CreateProjectDpia(ctx context.Context, rr ...*systemType.ProjectDpia) error
		UpdateProjectDpia(ctx context.Context, rr ...*systemType.ProjectDpia) error
		UpsertProjectDpia(ctx context.Context, rr ...*systemType.ProjectDpia) error
		DeleteProjectDpia(ctx context.Context, rr ...*systemType.ProjectDpia) error

		DeleteProjectDpiaByID(ctx context.Context, id uint64) error
		TruncateProjectDpias(ctx context.Context) error
		LookupProjectDpiaByID(ctx context.Context, id uint64) (*systemType.ProjectDpia, error)
	}

	ProjectEndUsers interface {
		SearchProjectEndUsers(ctx context.Context, f systemType.ProjectEndUserFilter) (systemType.ProjectEndUserSet, systemType.ProjectEndUserFilter, error)
		CreateProjectEndUser(ctx context.Context, rr ...*systemType.ProjectEndUser) error
		UpdateProjectEndUser(ctx context.Context, rr ...*systemType.ProjectEndUser) error
		UpsertProjectEndUser(ctx context.Context, rr ...*systemType.ProjectEndUser) error
		DeleteProjectEndUser(ctx context.Context, rr ...*systemType.ProjectEndUser) error

		DeleteProjectEndUserByID(ctx context.Context, id uint64) error
		TruncateProjectEndUsers(ctx context.Context) error
		LookupProjectEndUserByID(ctx context.Context, id uint64) (*systemType.ProjectEndUser, error)
		LookupProjectEndUserByProjectIDUserID(ctx context.Context, projectID uint64, userID uint64) (*systemType.ProjectEndUser, error)
	}

	ProjectExternalForms interface {
		SearchProjectExternalForms(ctx context.Context, f systemType.ProjectExternalFormFilter) (systemType.ProjectExternalFormSet, systemType.ProjectExternalFormFilter, error)
		CreateProjectExternalForm(ctx context.Context, rr ...*systemType.ProjectExternalForm) error
		UpdateProjectExternalForm(ctx context.Context, rr ...*systemType.ProjectExternalForm) error
		UpsertProjectExternalForm(ctx context.Context, rr ...*systemType.ProjectExternalForm) error
		DeleteProjectExternalForm(ctx context.Context, rr ...*systemType.ProjectExternalForm) error

		DeleteProjectExternalFormByID(ctx context.Context, id uint64) error
		TruncateProjectExternalForms(ctx context.Context) error
		LookupProjectExternalFormByID(ctx context.Context, id uint64) (*systemType.ProjectExternalForm, error)
	}

	ProjectFriaScenarios interface {
		SearchProjectFriaScenarios(ctx context.Context, f systemType.ProjectFriaScenarioFilter) (systemType.ProjectFriaScenarioSet, systemType.ProjectFriaScenarioFilter, error)
		CreateProjectFriaScenario(ctx context.Context, rr ...*systemType.ProjectFriaScenario) error
		UpdateProjectFriaScenario(ctx context.Context, rr ...*systemType.ProjectFriaScenario) error
		UpsertProjectFriaScenario(ctx context.Context, rr ...*systemType.ProjectFriaScenario) error
		DeleteProjectFriaScenario(ctx context.Context, rr ...*systemType.ProjectFriaScenario) error

		DeleteProjectFriaScenarioByID(ctx context.Context, id uint64) error
		TruncateProjectFriaScenarios(ctx context.Context) error
		LookupProjectFriaScenarioByID(ctx context.Context, id uint64) (*systemType.ProjectFriaScenario, error)
	}

	ProjectKnowledgeRegisters interface {
		SearchProjectKnowledgeRegisters(ctx context.Context, f systemType.ProjectKnowledgeRegisterFilter) (systemType.ProjectKnowledgeRegisterSet, systemType.ProjectKnowledgeRegisterFilter, error)
		CreateProjectKnowledgeRegister(ctx context.Context, rr ...*systemType.ProjectKnowledgeRegister) error
		UpdateProjectKnowledgeRegister(ctx context.Context, rr ...*systemType.ProjectKnowledgeRegister) error
		UpsertProjectKnowledgeRegister(ctx context.Context, rr ...*systemType.ProjectKnowledgeRegister) error
		DeleteProjectKnowledgeRegister(ctx context.Context, rr ...*systemType.ProjectKnowledgeRegister) error

		DeleteProjectKnowledgeRegisterByID(ctx context.Context, id uint64) error
		TruncateProjectKnowledgeRegisters(ctx context.Context) error
		LookupProjectKnowledgeRegisterByID(ctx context.Context, id uint64) (*systemType.ProjectKnowledgeRegister, error)
	}

	ProjectMembers interface {
		SearchProjectMembers(ctx context.Context, f systemType.ProjectMemberFilter) (systemType.ProjectMemberSet, systemType.ProjectMemberFilter, error)
		CreateProjectMember(ctx context.Context, rr ...*systemType.ProjectMember) error
		UpdateProjectMember(ctx context.Context, rr ...*systemType.ProjectMember) error
		UpsertProjectMember(ctx context.Context, rr ...*systemType.ProjectMember) error
		DeleteProjectMember(ctx context.Context, rr ...*systemType.ProjectMember) error

		DeleteProjectMemberByID(ctx context.Context, id uint64) error
		TruncateProjectMembers(ctx context.Context) error
		LookupProjectMemberByID(ctx context.Context, id uint64) (*systemType.ProjectMember, error)
		LookupProjectMemberByProjectIDUserIDRole(ctx context.Context, projectID uint64, userID uint64, role systemType.ProjectMemberRole) (*systemType.ProjectMember, error)
	}

	ProjectMonitoringRules interface {
		SearchProjectMonitoringRules(ctx context.Context, f systemType.ProjectMonitoringRuleFilter) (systemType.ProjectMonitoringRuleSet, systemType.ProjectMonitoringRuleFilter, error)
		CreateProjectMonitoringRule(ctx context.Context, rr ...*systemType.ProjectMonitoringRule) error
		UpdateProjectMonitoringRule(ctx context.Context, rr ...*systemType.ProjectMonitoringRule) error
		UpsertProjectMonitoringRule(ctx context.Context, rr ...*systemType.ProjectMonitoringRule) error
		DeleteProjectMonitoringRule(ctx context.Context, rr ...*systemType.ProjectMonitoringRule) error

		DeleteProjectMonitoringRuleByID(ctx context.Context, id uint64) error
		TruncateProjectMonitoringRules(ctx context.Context) error
		LookupProjectMonitoringRuleByID(ctx context.Context, id uint64) (*systemType.ProjectMonitoringRule, error)
	}

	ProjectMonitoringRuleFirings interface {
		SearchProjectMonitoringRuleFirings(ctx context.Context, f systemType.ProjectMonitoringRuleFiringFilter) (systemType.ProjectMonitoringRuleFiringSet, systemType.ProjectMonitoringRuleFiringFilter, error)
		CreateProjectMonitoringRuleFiring(ctx context.Context, rr ...*systemType.ProjectMonitoringRuleFiring) error
		UpdateProjectMonitoringRuleFiring(ctx context.Context, rr ...*systemType.ProjectMonitoringRuleFiring) error
		UpsertProjectMonitoringRuleFiring(ctx context.Context, rr ...*systemType.ProjectMonitoringRuleFiring) error
		DeleteProjectMonitoringRuleFiring(ctx context.Context, rr ...*systemType.ProjectMonitoringRuleFiring) error

		DeleteProjectMonitoringRuleFiringByID(ctx context.Context, id uint64) error
		TruncateProjectMonitoringRuleFirings(ctx context.Context) error
		LookupProjectMonitoringRuleFiringByID(ctx context.Context, id uint64) (*systemType.ProjectMonitoringRuleFiring, error)
	}

	ProjectMonitoringRuleMatches interface {
		SearchProjectMonitoringRuleMatches(ctx context.Context, f systemType.ProjectMonitoringRuleMatchFilter) (systemType.ProjectMonitoringRuleMatchSet, systemType.ProjectMonitoringRuleMatchFilter, error)
		CreateProjectMonitoringRuleMatch(ctx context.Context, rr ...*systemType.ProjectMonitoringRuleMatch) error
		UpdateProjectMonitoringRuleMatch(ctx context.Context, rr ...*systemType.ProjectMonitoringRuleMatch) error
		UpsertProjectMonitoringRuleMatch(ctx context.Context, rr ...*systemType.ProjectMonitoringRuleMatch) error
		DeleteProjectMonitoringRuleMatch(ctx context.Context, rr ...*systemType.ProjectMonitoringRuleMatch) error

		DeleteProjectMonitoringRuleMatchByID(ctx context.Context, id uint64) error
		TruncateProjectMonitoringRuleMatches(ctx context.Context) error
	}

	ProjectPolicys interface {
		SearchProjectPolicys(ctx context.Context, f systemType.ProjectPolicyFilter) (systemType.ProjectPolicySet, systemType.ProjectPolicyFilter, error)
		CreateProjectPolicy(ctx context.Context, rr ...*systemType.ProjectPolicy) error
		UpdateProjectPolicy(ctx context.Context, rr ...*systemType.ProjectPolicy) error
		UpsertProjectPolicy(ctx context.Context, rr ...*systemType.ProjectPolicy) error
		DeleteProjectPolicy(ctx context.Context, rr ...*systemType.ProjectPolicy) error

		DeleteProjectPolicyByID(ctx context.Context, id uint64) error
		TruncateProjectPolicys(ctx context.Context) error
		LookupProjectPolicyByID(ctx context.Context, id uint64) (*systemType.ProjectPolicy, error)
	}

	ProjectPrivacyNotices interface {
		SearchProjectPrivacyNotices(ctx context.Context, f systemType.ProjectPrivacyNoticeFilter) (systemType.ProjectPrivacyNoticeSet, systemType.ProjectPrivacyNoticeFilter, error)
		CreateProjectPrivacyNotice(ctx context.Context, rr ...*systemType.ProjectPrivacyNotice) error
		UpdateProjectPrivacyNotice(ctx context.Context, rr ...*systemType.ProjectPrivacyNotice) error
		UpsertProjectPrivacyNotice(ctx context.Context, rr ...*systemType.ProjectPrivacyNotice) error
		DeleteProjectPrivacyNotice(ctx context.Context, rr ...*systemType.ProjectPrivacyNotice) error

		DeleteProjectPrivacyNoticeByID(ctx context.Context, id uint64) error
		TruncateProjectPrivacyNotices(ctx context.Context) error
		LookupProjectPrivacyNoticeByID(ctx context.Context, id uint64) (*systemType.ProjectPrivacyNotice, error)
		LookupProjectPrivacyNoticeByProjectIDUserIDVersionID(ctx context.Context, projectID uint64, userID uint64, versionID uint64) (*systemType.ProjectPrivacyNotice, error)
	}

	ProjectPrivacyNoticeVersions interface {
		SearchProjectPrivacyNoticeVersions(ctx context.Context, f systemType.ProjectPrivacyNoticeVersionFilter) (systemType.ProjectPrivacyNoticeVersionSet, systemType.ProjectPrivacyNoticeVersionFilter, error)
		CreateProjectPrivacyNoticeVersion(ctx context.Context, rr ...*systemType.ProjectPrivacyNoticeVersion) error
		UpdateProjectPrivacyNoticeVersion(ctx context.Context, rr ...*systemType.ProjectPrivacyNoticeVersion) error
		UpsertProjectPrivacyNoticeVersion(ctx context.Context, rr ...*systemType.ProjectPrivacyNoticeVersion) error
		DeleteProjectPrivacyNoticeVersion(ctx context.Context, rr ...*systemType.ProjectPrivacyNoticeVersion) error

		DeleteProjectPrivacyNoticeVersionByID(ctx context.Context, id uint64) error
		TruncateProjectPrivacyNoticeVersions(ctx context.Context) error
		LookupProjectPrivacyNoticeVersionByID(ctx context.Context, id uint64) (*systemType.ProjectPrivacyNoticeVersion, error)
		LookupProjectPrivacyNoticeVersionByProjectIDNumber(ctx context.Context, projectID uint64, number int) (*systemType.ProjectPrivacyNoticeVersion, error)
	}

	ProjectPwas interface {
		SearchProjectPwas(ctx context.Context, f systemType.ProjectPwaFilter) (systemType.ProjectPwaSet, systemType.ProjectPwaFilter, error)
		CreateProjectPwa(ctx context.Context, rr ...*systemType.ProjectPwa) error
		UpdateProjectPwa(ctx context.Context, rr ...*systemType.ProjectPwa) error
		UpsertProjectPwa(ctx context.Context, rr ...*systemType.ProjectPwa) error
		DeleteProjectPwa(ctx context.Context, rr ...*systemType.ProjectPwa) error

		DeleteProjectPwaByID(ctx context.Context, id uint64) error
		TruncateProjectPwas(ctx context.Context) error
		LookupProjectPwaByID(ctx context.Context, id uint64) (*systemType.ProjectPwa, error)
	}

	ProjectRequests interface {
		SearchProjectRequests(ctx context.Context, f systemType.ProjectRequestFilter) (systemType.ProjectRequestSet, systemType.ProjectRequestFilter, error)
		CreateProjectRequest(ctx context.Context, rr ...*systemType.ProjectRequest) error
		UpdateProjectRequest(ctx context.Context, rr ...*systemType.ProjectRequest) error
		UpsertProjectRequest(ctx context.Context, rr ...*systemType.ProjectRequest) error
		DeleteProjectRequest(ctx context.Context, rr ...*systemType.ProjectRequest) error

		DeleteProjectRequestByID(ctx context.Context, id uint64) error
		TruncateProjectRequests(ctx context.Context) error
		LookupProjectRequestByID(ctx context.Context, id uint64) (*systemType.ProjectRequest, error)
	}

	ProjectRequestMessages interface {
		SearchProjectRequestMessages(ctx context.Context, f systemType.ProjectRequestMessageFilter) (systemType.ProjectRequestMessageSet, systemType.ProjectRequestMessageFilter, error)
		CreateProjectRequestMessage(ctx context.Context, rr ...*systemType.ProjectRequestMessage) error
		UpdateProjectRequestMessage(ctx context.Context, rr ...*systemType.ProjectRequestMessage) error
		UpsertProjectRequestMessage(ctx context.Context, rr ...*systemType.ProjectRequestMessage) error
		DeleteProjectRequestMessage(ctx context.Context, rr ...*systemType.ProjectRequestMessage) error

		DeleteProjectRequestMessageByID(ctx context.Context, id uint64) error
		TruncateProjectRequestMessages(ctx context.Context) error
		LookupProjectRequestMessageByID(ctx context.Context, id uint64) (*systemType.ProjectRequestMessage, error)
	}

	ProjectRequestPersons interface {
		SearchProjectRequestPersons(ctx context.Context, f systemType.ProjectRequestPersonFilter) (systemType.ProjectRequestPersonSet, systemType.ProjectRequestPersonFilter, error)
		CreateProjectRequestPerson(ctx context.Context, rr ...*systemType.ProjectRequestPerson) error
		UpdateProjectRequestPerson(ctx context.Context, rr ...*systemType.ProjectRequestPerson) error
		UpsertProjectRequestPerson(ctx context.Context, rr ...*systemType.ProjectRequestPerson) error
		DeleteProjectRequestPerson(ctx context.Context, rr ...*systemType.ProjectRequestPerson) error

		DeleteProjectRequestPersonByRequestIDUserID(ctx context.Context, requestID uint64, userID uint64) error
		TruncateProjectRequestPersons(ctx context.Context) error
	}

	ProjectRiskFrameworks interface {
		SearchProjectRiskFrameworks(ctx context.Context, f systemType.ProjectRiskFrameworkFilter) (systemType.ProjectRiskFrameworkSet, systemType.ProjectRiskFrameworkFilter, error)
		CreateProjectRiskFramework(ctx context.Context, rr ...*systemType.ProjectRiskFramework) error
		UpdateProjectRiskFramework(ctx context.Context, rr ...*systemType.ProjectRiskFramework) error
		UpsertProjectRiskFramework(ctx context.Context, rr ...*systemType.ProjectRiskFramework) error
		DeleteProjectRiskFramework(ctx context.Context, rr ...*systemType.ProjectRiskFramework) error

		DeleteProjectRiskFrameworkByID(ctx context.Context, id uint64) error
		TruncateProjectRiskFrameworks(ctx context.Context) error
		LookupProjectRiskFrameworkByID(ctx context.Context, id uint64) (*systemType.ProjectRiskFramework, error)
		LookupProjectRiskFrameworkByProjectIDHandle(ctx context.Context, projectID uint64, handle string) (*systemType.ProjectRiskFramework, error)
	}

	ProjectRuntimeEnforcements interface {
		SearchProjectRuntimeEnforcements(ctx context.Context, f systemType.ProjectRuntimeEnforcementFilter) (systemType.ProjectRuntimeEnforcementSet, systemType.ProjectRuntimeEnforcementFilter, error)
		CreateProjectRuntimeEnforcement(ctx context.Context, rr ...*systemType.ProjectRuntimeEnforcement) error
		UpdateProjectRuntimeEnforcement(ctx context.Context, rr ...*systemType.ProjectRuntimeEnforcement) error
		UpsertProjectRuntimeEnforcement(ctx context.Context, rr ...*systemType.ProjectRuntimeEnforcement) error
		DeleteProjectRuntimeEnforcement(ctx context.Context, rr ...*systemType.ProjectRuntimeEnforcement) error

		DeleteProjectRuntimeEnforcementByID(ctx context.Context, id uint64) error
		TruncateProjectRuntimeEnforcements(ctx context.Context) error
		LookupProjectRuntimeEnforcementByID(ctx context.Context, id uint64) (*systemType.ProjectRuntimeEnforcement, error)
	}

	ProjectSensitiveDatas interface {
		SearchProjectSensitiveDatas(ctx context.Context, f systemType.ProjectSensitiveDataFilter) (systemType.ProjectSensitiveDataSet, systemType.ProjectSensitiveDataFilter, error)
		CreateProjectSensitiveData(ctx context.Context, rr ...*systemType.ProjectSensitiveData) error
		UpdateProjectSensitiveData(ctx context.Context, rr ...*systemType.ProjectSensitiveData) error
		UpsertProjectSensitiveData(ctx context.Context, rr ...*systemType.ProjectSensitiveData) error
		DeleteProjectSensitiveData(ctx context.Context, rr ...*systemType.ProjectSensitiveData) error

		DeleteProjectSensitiveDataByID(ctx context.Context, id uint64) error
		TruncateProjectSensitiveDatas(ctx context.Context) error
		LookupProjectSensitiveDataByID(ctx context.Context, id uint64) (*systemType.ProjectSensitiveData, error)
	}

	ProjectSubmissions interface {
		SearchProjectSubmissions(ctx context.Context, f systemType.ProjectSubmissionFilter) (systemType.ProjectSubmissionSet, systemType.ProjectSubmissionFilter, error)
		CreateProjectSubmission(ctx context.Context, rr ...*systemType.ProjectSubmission) error
		UpdateProjectSubmission(ctx context.Context, rr ...*systemType.ProjectSubmission) error
		UpsertProjectSubmission(ctx context.Context, rr ...*systemType.ProjectSubmission) error
		DeleteProjectSubmission(ctx context.Context, rr ...*systemType.ProjectSubmission) error

		DeleteProjectSubmissionByID(ctx context.Context, id uint64) error
		TruncateProjectSubmissions(ctx context.Context) error
		LookupProjectSubmissionByID(ctx context.Context, id uint64) (*systemType.ProjectSubmission, error)
	}

	Queues interface {
		SearchQueues(ctx context.Context, f systemType.QueueFilter) (systemType.QueueSet, systemType.QueueFilter, error)
		CreateQueue(ctx context.Context, rr ...*systemType.Queue) error
		UpdateQueue(ctx context.Context, rr ...*systemType.Queue) error
		UpsertQueue(ctx context.Context, rr ...*systemType.Queue) error
		DeleteQueue(ctx context.Context, rr ...*systemType.Queue) error

		DeleteQueueByID(ctx context.Context, id uint64) error
		TruncateQueues(ctx context.Context) error
		LookupQueueByID(ctx context.Context, id uint64) (*systemType.Queue, error)
		LookupQueueByQueue(ctx context.Context, queue string) (*systemType.Queue, error)
	}

	QueueMessages interface {
		SearchQueueMessages(ctx context.Context, f systemType.QueueMessageFilter) (systemType.QueueMessageSet, systemType.QueueMessageFilter, error)
		CreateQueueMessage(ctx context.Context, rr ...*systemType.QueueMessage) error
		UpdateQueueMessage(ctx context.Context, rr ...*systemType.QueueMessage) error
		UpsertQueueMessage(ctx context.Context, rr ...*systemType.QueueMessage) error
		DeleteQueueMessage(ctx context.Context, rr ...*systemType.QueueMessage) error

		DeleteQueueMessageByID(ctx context.Context, id uint64) error
		TruncateQueueMessages(ctx context.Context) error
	}

	RbacRules interface {
		SearchRbacRules(ctx context.Context, f rbacType.RuleFilter) (rbacType.RuleSet, rbacType.RuleFilter, error)
		CreateRbacRule(ctx context.Context, rr ...*rbacType.Rule) error
		UpdateRbacRule(ctx context.Context, rr ...*rbacType.Rule) error
		UpsertRbacRule(ctx context.Context, rr ...*rbacType.Rule) error
		DeleteRbacRule(ctx context.Context, rr ...*rbacType.Rule) error

		DeleteRbacRuleByRoleIDResourceOperation(ctx context.Context, roleID uint64, resource string, operation string) error
		TruncateRbacRules(ctx context.Context) error
		TransferRbacRules(ctx context.Context, src uint64, dst uint64) error
	}

	Reminders interface {
		SearchReminders(ctx context.Context, f systemType.ReminderFilter) (systemType.ReminderSet, systemType.ReminderFilter, error)
		CreateReminder(ctx context.Context, rr ...*systemType.Reminder) error
		UpdateReminder(ctx context.Context, rr ...*systemType.Reminder) error
		UpsertReminder(ctx context.Context, rr ...*systemType.Reminder) error
		DeleteReminder(ctx context.Context, rr ...*systemType.Reminder) error

		DeleteReminderByID(ctx context.Context, id uint64) error
		TruncateReminders(ctx context.Context) error
		LookupReminderByID(ctx context.Context, id uint64) (*systemType.Reminder, error)
	}

	Reports interface {
		SearchReports(ctx context.Context, f systemType.ReportFilter) (systemType.ReportSet, systemType.ReportFilter, error)
		CreateReport(ctx context.Context, rr ...*systemType.Report) error
		UpdateReport(ctx context.Context, rr ...*systemType.Report) error
		UpsertReport(ctx context.Context, rr ...*systemType.Report) error
		DeleteReport(ctx context.Context, rr ...*systemType.Report) error

		DeleteReportByID(ctx context.Context, id uint64) error
		TruncateReports(ctx context.Context) error
		LookupReportByID(ctx context.Context, id uint64) (*systemType.Report, error)
		LookupReportByHandle(ctx context.Context, handle string) (*systemType.Report, error)
	}

	ResourceActivitys interface {
		SearchResourceActivitys(ctx context.Context, f discoveryType.ResourceActivityFilter) (discoveryType.ResourceActivitySet, discoveryType.ResourceActivityFilter, error)
		CreateResourceActivity(ctx context.Context, rr ...*discoveryType.ResourceActivity) error
		UpdateResourceActivity(ctx context.Context, rr ...*discoveryType.ResourceActivity) error
		UpsertResourceActivity(ctx context.Context, rr ...*discoveryType.ResourceActivity) error
		DeleteResourceActivity(ctx context.Context, rr ...*discoveryType.ResourceActivity) error

		DeleteResourceActivityByID(ctx context.Context, id uint64) error
		TruncateResourceActivitys(ctx context.Context) error
	}

	ResourceTranslations interface {
		SearchResourceTranslations(ctx context.Context, f systemType.ResourceTranslationFilter) (systemType.ResourceTranslationSet, systemType.ResourceTranslationFilter, error)
		CreateResourceTranslation(ctx context.Context, rr ...*systemType.ResourceTranslation) error
		UpdateResourceTranslation(ctx context.Context, rr ...*systemType.ResourceTranslation) error
		UpsertResourceTranslation(ctx context.Context, rr ...*systemType.ResourceTranslation) error
		DeleteResourceTranslation(ctx context.Context, rr ...*systemType.ResourceTranslation) error

		DeleteResourceTranslationByID(ctx context.Context, id uint64) error
		TruncateResourceTranslations(ctx context.Context) error
		LookupResourceTranslationByID(ctx context.Context, id uint64) (*systemType.ResourceTranslation, error)
		TransformResource(ctx context.Context, lang language.Tag) (map[string]map[string]*locale.ResourceTranslation, error)
	}

	Roles interface {
		SearchRoles(ctx context.Context, f systemType.RoleFilter) (systemType.RoleSet, systemType.RoleFilter, error)
		CreateRole(ctx context.Context, rr ...*systemType.Role) error
		UpdateRole(ctx context.Context, rr ...*systemType.Role) error
		UpsertRole(ctx context.Context, rr ...*systemType.Role) error
		DeleteRole(ctx context.Context, rr ...*systemType.Role) error

		DeleteRoleByID(ctx context.Context, id uint64) error
		TruncateRoles(ctx context.Context) error
		LookupRoleByID(ctx context.Context, id uint64) (*systemType.Role, error)
		LookupRoleByHandle(ctx context.Context, handle string) (*systemType.Role, error)
		LookupRoleByName(ctx context.Context, name string) (*systemType.Role, error)
		LookupRoleByProjectIDHandle(ctx context.Context, projectID uint64, handle string) (*systemType.Role, error)
		LookupRoleByProjectIDName(ctx context.Context, projectID uint64, name string) (*systemType.Role, error)
	}

	RoleMembers interface {
		SearchRoleMembers(ctx context.Context, f systemType.RoleMemberFilter) (systemType.RoleMemberSet, systemType.RoleMemberFilter, error)
		CreateRoleMember(ctx context.Context, rr ...*systemType.RoleMember) error
		UpdateRoleMember(ctx context.Context, rr ...*systemType.RoleMember) error
		UpsertRoleMember(ctx context.Context, rr ...*systemType.RoleMember) error
		DeleteRoleMember(ctx context.Context, rr ...*systemType.RoleMember) error

		DeleteRoleMemberByResourceRoleID(ctx context.Context, resource string, roleID uint64) error
		TruncateRoleMembers(ctx context.Context) error
		TransferRoleMembers(ctx context.Context, src uint64, dst uint64) error
		CountRoleMembers(ctx context.Context, roleIDs []uint64) (map[uint64]systemType.RoleMemberCount, error)
	}

	SettingValues interface {
		SearchSettingValues(ctx context.Context, f systemType.SettingsFilter) (systemType.SettingValueSet, systemType.SettingsFilter, error)
		CreateSettingValue(ctx context.Context, rr ...*systemType.SettingValue) error
		UpdateSettingValue(ctx context.Context, rr ...*systemType.SettingValue) error
		UpsertSettingValue(ctx context.Context, rr ...*systemType.SettingValue) error
		DeleteSettingValue(ctx context.Context, rr ...*systemType.SettingValue) error

		DeleteSettingValueByOwnedByName(ctx context.Context, ownedBy uint64, name string) error
		TruncateSettingValues(ctx context.Context) error
		LookupSettingValueByNameOwnedBy(ctx context.Context, name string, ownedBy uint64) (*systemType.SettingValue, error)
	}

	Templates interface {
		SearchTemplates(ctx context.Context, f systemType.TemplateFilter) (systemType.TemplateSet, systemType.TemplateFilter, error)
		CreateTemplate(ctx context.Context, rr ...*systemType.Template) error
		UpdateTemplate(ctx context.Context, rr ...*systemType.Template) error
		UpsertTemplate(ctx context.Context, rr ...*systemType.Template) error
		DeleteTemplate(ctx context.Context, rr ...*systemType.Template) error

		DeleteTemplateByID(ctx context.Context, id uint64) error
		TruncateTemplates(ctx context.Context) error
		LookupTemplateByID(ctx context.Context, id uint64) (*systemType.Template, error)
		LookupTemplateByHandle(ctx context.Context, handle string) (*systemType.Template, error)
	}

	Tenants interface {
		SearchTenants(ctx context.Context, f systemType.TenantFilter) (systemType.TenantSet, systemType.TenantFilter, error)
		CreateTenant(ctx context.Context, rr ...*systemType.Tenant) error
		UpdateTenant(ctx context.Context, rr ...*systemType.Tenant) error
		UpsertTenant(ctx context.Context, rr ...*systemType.Tenant) error
		DeleteTenant(ctx context.Context, rr ...*systemType.Tenant) error

		DeleteTenantByID(ctx context.Context, id uint64) error
		TruncateTenants(ctx context.Context) error
		LookupTenantByID(ctx context.Context, id uint64) (*systemType.Tenant, error)
		LookupTenantByHandle(ctx context.Context, handle string) (*systemType.Tenant, error)
	}

	TenantMemberships interface {
		SearchTenantMemberships(ctx context.Context, f systemType.TenantMembershipFilter) (systemType.TenantMembershipSet, systemType.TenantMembershipFilter, error)
		CreateTenantMembership(ctx context.Context, rr ...*systemType.TenantMembership) error
		UpdateTenantMembership(ctx context.Context, rr ...*systemType.TenantMembership) error
		UpsertTenantMembership(ctx context.Context, rr ...*systemType.TenantMembership) error
		DeleteTenantMembership(ctx context.Context, rr ...*systemType.TenantMembership) error

		DeleteTenantMembershipByID(ctx context.Context, id uint64) error
		TruncateTenantMemberships(ctx context.Context) error
		LookupTenantMembershipByID(ctx context.Context, id uint64) (*systemType.TenantMembership, error)
		LookupTenantMembershipByUserID(ctx context.Context, userID uint64) (*systemType.TenantMembership, error)
		LookupTenantMembershipByTenantIDUserID(ctx context.Context, tenantID uint64, userID uint64) (*systemType.TenantMembership, error)
	}

	Users interface {
		SearchUsers(ctx context.Context, f systemType.UserFilter) (systemType.UserSet, systemType.UserFilter, error)
		CreateUser(ctx context.Context, rr ...*systemType.User) error
		UpdateUser(ctx context.Context, rr ...*systemType.User) error
		UpsertUser(ctx context.Context, rr ...*systemType.User) error
		DeleteUser(ctx context.Context, rr ...*systemType.User) error

		DeleteUserByID(ctx context.Context, id uint64) error
		TruncateUsers(ctx context.Context) error
		LookupUserByID(ctx context.Context, id uint64) (*systemType.User, error)
		LookupUserByEmail(ctx context.Context, email string) (*systemType.User, error)
		LookupUserByHandle(ctx context.Context, handle string) (*systemType.User, error)
		LookupUserByUsername(ctx context.Context, username string) (*systemType.User, error)
		CountUsers(ctx context.Context, u systemType.UserFilter) (uint, error)
		SystemStats(ctx context.Context, r systemType.SystemStatsRange) (*systemType.SystemStatsRaw, error)
		SystemStatsResourceDetail(ctx context.Context, resource string, r systemType.SystemStatsRange) (*systemType.SystemStatsDetailRaw, error)
		SystemStatsEvents(ctx context.Context, kind string, r systemType.SystemStatsRange) (*systemType.SystemStatsEventsRaw, error)
	}

	UserGroups interface {
		SearchUserGroups(ctx context.Context, f systemType.UserGroupFilter) (systemType.UserGroupSet, systemType.UserGroupFilter, error)
		CreateUserGroup(ctx context.Context, rr ...*systemType.UserGroup) error
		UpdateUserGroup(ctx context.Context, rr ...*systemType.UserGroup) error
		UpsertUserGroup(ctx context.Context, rr ...*systemType.UserGroup) error
		DeleteUserGroup(ctx context.Context, rr ...*systemType.UserGroup) error

		DeleteUserGroupByID(ctx context.Context, id uint64) error
		TruncateUserGroups(ctx context.Context) error
		LookupUserGroupByID(ctx context.Context, id uint64) (*systemType.UserGroup, error)
		LookupUserGroupByHandle(ctx context.Context, handle string) (*systemType.UserGroup, error)
		CountUserGroupMembers(ctx context.Context, userGroupIDs []uint64) (map[uint64]uint, error)
	}
)

// SearchActionlogs returns all matching Actionlogs from store
//
// This function is auto-generated
func SearchActionlogs(ctx context.Context, s Actionlogs, f actionlogType.Filter) (actionlogType.ActionSet, actionlogType.Filter, error) {
	return s.SearchActionlogs(ctx, f)
}

// CreateActionlog creates one or more Actionlogs in store
//
// This function is auto-generated
func CreateActionlog(ctx context.Context, s Actionlogs, rr ...*actionlogType.Action) error {
	return s.CreateActionlog(ctx, rr...)
}

// UpdateActionlog updates one or more (existing) Actionlogs in store
//
// This function is auto-generated
func UpdateActionlog(ctx context.Context, s Actionlogs, rr ...*actionlogType.Action) error {
	return s.UpdateActionlog(ctx, rr...)
}

// UpsertActionlog creates new or updates existing one or more Actionlogs in store
//
// This function is auto-generated
func UpsertActionlog(ctx context.Context, s Actionlogs, rr ...*actionlogType.Action) error {
	return s.UpsertActionlog(ctx, rr...)
}

// DeleteActionlog deletes one or more Actionlogs from store
//
// This function is auto-generated
func DeleteActionlog(ctx context.Context, s Actionlogs, rr ...*actionlogType.Action) error {
	return s.DeleteActionlog(ctx, rr...)
}

// DeleteActionlogByID deletes one or more Actionlogs from store
//
// This function is auto-generated
func DeleteActionlogByID(ctx context.Context, s Actionlogs, id uint64) error {
	return s.DeleteActionlogByID(ctx, id)
}

// TruncateActionlogs Deletes all Actionlogs from store
//
// This function is auto-generated
func TruncateActionlogs(ctx context.Context, s Actionlogs) error {
	return s.TruncateActionlogs(ctx)
}

// LookupActionlogByID searches for action log by ID
//
// This function is auto-generated
func LookupActionlogByID(ctx context.Context, s Actionlogs, id uint64) (*actionlogType.Action, error) {
	return s.LookupActionlogByID(ctx, id)
}

// ActionlogReport
//
// This function is auto-generated
func ActionlogReport(ctx context.Context, s Actionlogs, rr actionlogType.ReportRequest) (actionlogType.ReportRowSet, error) {
	return s.ActionlogReport(ctx, rr)
}

// ActionlogLastByResourceProject
//
// This function is auto-generated
func ActionlogLastByResourceProject(ctx context.Context, s Actionlogs, projectIDs []uint64) (actionlogType.LastActions, error) {
	return s.ActionlogLastByResourceProject(ctx, projectIDs)
}

// SearchAgents returns all matching Agents from store
//
// This function is auto-generated
func SearchAgents(ctx context.Context, s Agents, f systemType.AgentFilter) (systemType.AgentSet, systemType.AgentFilter, error) {
	return s.SearchAgents(ctx, f)
}

// CreateAgent creates one or more Agents in store
//
// This function is auto-generated
func CreateAgent(ctx context.Context, s Agents, rr ...*systemType.Agent) error {
	return s.CreateAgent(ctx, rr...)
}

// UpdateAgent updates one or more (existing) Agents in store
//
// This function is auto-generated
func UpdateAgent(ctx context.Context, s Agents, rr ...*systemType.Agent) error {
	return s.UpdateAgent(ctx, rr...)
}

// UpsertAgent creates new or updates existing one or more Agents in store
//
// This function is auto-generated
func UpsertAgent(ctx context.Context, s Agents, rr ...*systemType.Agent) error {
	return s.UpsertAgent(ctx, rr...)
}

// DeleteAgent deletes one or more Agents from store
//
// This function is auto-generated
func DeleteAgent(ctx context.Context, s Agents, rr ...*systemType.Agent) error {
	return s.DeleteAgent(ctx, rr...)
}

// DeleteAgentByID deletes one or more Agents from store
//
// This function is auto-generated
func DeleteAgentByID(ctx context.Context, s Agents, id uint64) error {
	return s.DeleteAgentByID(ctx, id)
}

// TruncateAgents Deletes all Agents from store
//
// This function is auto-generated
func TruncateAgents(ctx context.Context, s Agents) error {
	return s.TruncateAgents(ctx)
}

// LookupAgentByID searches for agent by ID
//
// It also returns deleted agents.
//
// This function is auto-generated
func LookupAgentByID(ctx context.Context, s Agents, id uint64) (*systemType.Agent, error) {
	return s.LookupAgentByID(ctx, id)
}

// LookupAgentByProjectIDHandle searches for agent by project and handle
//
// It returns only valid agents (not deleted)
//
// This function is auto-generated
func LookupAgentByProjectIDHandle(ctx context.Context, s Agents, projectID uint64, handle string) (*systemType.Agent, error) {
	return s.LookupAgentByProjectIDHandle(ctx, projectID, handle)
}

// SearchAiConversations returns all matching AiConversations from store
//
// This function is auto-generated
func SearchAiConversations(ctx context.Context, s AiConversations, f systemType.AiConversationFilter) (systemType.AiConversationSet, systemType.AiConversationFilter, error) {
	return s.SearchAiConversations(ctx, f)
}

// CreateAiConversation creates one or more AiConversations in store
//
// This function is auto-generated
func CreateAiConversation(ctx context.Context, s AiConversations, rr ...*systemType.AiConversation) error {
	return s.CreateAiConversation(ctx, rr...)
}

// UpdateAiConversation updates one or more (existing) AiConversations in store
//
// This function is auto-generated
func UpdateAiConversation(ctx context.Context, s AiConversations, rr ...*systemType.AiConversation) error {
	return s.UpdateAiConversation(ctx, rr...)
}

// UpsertAiConversation creates new or updates existing one or more AiConversations in store
//
// This function is auto-generated
func UpsertAiConversation(ctx context.Context, s AiConversations, rr ...*systemType.AiConversation) error {
	return s.UpsertAiConversation(ctx, rr...)
}

// DeleteAiConversation deletes one or more AiConversations from store
//
// This function is auto-generated
func DeleteAiConversation(ctx context.Context, s AiConversations, rr ...*systemType.AiConversation) error {
	return s.DeleteAiConversation(ctx, rr...)
}

// DeleteAiConversationByID deletes one or more AiConversations from store
//
// This function is auto-generated
func DeleteAiConversationByID(ctx context.Context, s AiConversations, id uint64) error {
	return s.DeleteAiConversationByID(ctx, id)
}

// TruncateAiConversations Deletes all AiConversations from store
//
// This function is auto-generated
func TruncateAiConversations(ctx context.Context, s AiConversations) error {
	return s.TruncateAiConversations(ctx)
}

// LookupAiConversationByID searches for AI conversation by ID
//
// It also returns deleted conversations.
//
// This function is auto-generated
func LookupAiConversationByID(ctx context.Context, s AiConversations, id uint64) (*systemType.AiConversation, error) {
	return s.LookupAiConversationByID(ctx, id)
}

// SearchApigwFilters returns all matching ApigwFilters from store
//
// This function is auto-generated
func SearchApigwFilters(ctx context.Context, s ApigwFilters, f systemType.ApigwFilterFilter) (systemType.ApigwFilterSet, systemType.ApigwFilterFilter, error) {
	return s.SearchApigwFilters(ctx, f)
}

// CreateApigwFilter creates one or more ApigwFilters in store
//
// This function is auto-generated
func CreateApigwFilter(ctx context.Context, s ApigwFilters, rr ...*systemType.ApigwFilter) error {
	return s.CreateApigwFilter(ctx, rr...)
}

// UpdateApigwFilter updates one or more (existing) ApigwFilters in store
//
// This function is auto-generated
func UpdateApigwFilter(ctx context.Context, s ApigwFilters, rr ...*systemType.ApigwFilter) error {
	return s.UpdateApigwFilter(ctx, rr...)
}

// UpsertApigwFilter creates new or updates existing one or more ApigwFilters in store
//
// This function is auto-generated
func UpsertApigwFilter(ctx context.Context, s ApigwFilters, rr ...*systemType.ApigwFilter) error {
	return s.UpsertApigwFilter(ctx, rr...)
}

// DeleteApigwFilter deletes one or more ApigwFilters from store
//
// This function is auto-generated
func DeleteApigwFilter(ctx context.Context, s ApigwFilters, rr ...*systemType.ApigwFilter) error {
	return s.DeleteApigwFilter(ctx, rr...)
}

// DeleteApigwFilterByID deletes one or more ApigwFilters from store
//
// This function is auto-generated
func DeleteApigwFilterByID(ctx context.Context, s ApigwFilters, id uint64) error {
	return s.DeleteApigwFilterByID(ctx, id)
}

// TruncateApigwFilters Deletes all ApigwFilters from store
//
// This function is auto-generated
func TruncateApigwFilters(ctx context.Context, s ApigwFilters) error {
	return s.TruncateApigwFilters(ctx)
}

// LookupApigwFilterByID searches for filter by ID
//
// This function is auto-generated
func LookupApigwFilterByID(ctx context.Context, s ApigwFilters, id uint64) (*systemType.ApigwFilter, error) {
	return s.LookupApigwFilterByID(ctx, id)
}

// LookupApigwFilterByRoute searches for filter by route
//
// This function is auto-generated
func LookupApigwFilterByRoute(ctx context.Context, s ApigwFilters, route uint64) (*systemType.ApigwFilter, error) {
	return s.LookupApigwFilterByRoute(ctx, route)
}

// SearchApigwRoutes returns all matching ApigwRoutes from store
//
// This function is auto-generated
func SearchApigwRoutes(ctx context.Context, s ApigwRoutes, f systemType.ApigwRouteFilter) (systemType.ApigwRouteSet, systemType.ApigwRouteFilter, error) {
	return s.SearchApigwRoutes(ctx, f)
}

// CreateApigwRoute creates one or more ApigwRoutes in store
//
// This function is auto-generated
func CreateApigwRoute(ctx context.Context, s ApigwRoutes, rr ...*systemType.ApigwRoute) error {
	return s.CreateApigwRoute(ctx, rr...)
}

// UpdateApigwRoute updates one or more (existing) ApigwRoutes in store
//
// This function is auto-generated
func UpdateApigwRoute(ctx context.Context, s ApigwRoutes, rr ...*systemType.ApigwRoute) error {
	return s.UpdateApigwRoute(ctx, rr...)
}

// UpsertApigwRoute creates new or updates existing one or more ApigwRoutes in store
//
// This function is auto-generated
func UpsertApigwRoute(ctx context.Context, s ApigwRoutes, rr ...*systemType.ApigwRoute) error {
	return s.UpsertApigwRoute(ctx, rr...)
}

// DeleteApigwRoute deletes one or more ApigwRoutes from store
//
// This function is auto-generated
func DeleteApigwRoute(ctx context.Context, s ApigwRoutes, rr ...*systemType.ApigwRoute) error {
	return s.DeleteApigwRoute(ctx, rr...)
}

// DeleteApigwRouteByID deletes one or more ApigwRoutes from store
//
// This function is auto-generated
func DeleteApigwRouteByID(ctx context.Context, s ApigwRoutes, id uint64) error {
	return s.DeleteApigwRouteByID(ctx, id)
}

// TruncateApigwRoutes Deletes all ApigwRoutes from store
//
// This function is auto-generated
func TruncateApigwRoutes(ctx context.Context, s ApigwRoutes) error {
	return s.TruncateApigwRoutes(ctx)
}

// LookupApigwRouteByID searches for route by ID
//
// It returns route even if deleted or suspended
//
// This function is auto-generated
func LookupApigwRouteByID(ctx context.Context, s ApigwRoutes, id uint64) (*systemType.ApigwRoute, error) {
	return s.LookupApigwRouteByID(ctx, id)
}

// LookupApigwRouteByEndpoint searches for route by endpoint
//
// It returns route even if deleted or suspended
//
// This function is auto-generated
func LookupApigwRouteByEndpoint(ctx context.Context, s ApigwRoutes, endpoint string) (*systemType.ApigwRoute, error) {
	return s.LookupApigwRouteByEndpoint(ctx, endpoint)
}

// SearchApplications returns all matching Applications from store
//
// This function is auto-generated
func SearchApplications(ctx context.Context, s Applications, f systemType.ApplicationFilter) (systemType.ApplicationSet, systemType.ApplicationFilter, error) {
	return s.SearchApplications(ctx, f)
}

// CreateApplication creates one or more Applications in store
//
// This function is auto-generated
func CreateApplication(ctx context.Context, s Applications, rr ...*systemType.Application) error {
	return s.CreateApplication(ctx, rr...)
}

// UpdateApplication updates one or more (existing) Applications in store
//
// This function is auto-generated
func UpdateApplication(ctx context.Context, s Applications, rr ...*systemType.Application) error {
	return s.UpdateApplication(ctx, rr...)
}

// UpsertApplication creates new or updates existing one or more Applications in store
//
// This function is auto-generated
func UpsertApplication(ctx context.Context, s Applications, rr ...*systemType.Application) error {
	return s.UpsertApplication(ctx, rr...)
}

// DeleteApplication deletes one or more Applications from store
//
// This function is auto-generated
func DeleteApplication(ctx context.Context, s Applications, rr ...*systemType.Application) error {
	return s.DeleteApplication(ctx, rr...)
}

// DeleteApplicationByID deletes one or more Applications from store
//
// This function is auto-generated
func DeleteApplicationByID(ctx context.Context, s Applications, id uint64) error {
	return s.DeleteApplicationByID(ctx, id)
}

// TruncateApplications Deletes all Applications from store
//
// This function is auto-generated
func TruncateApplications(ctx context.Context, s Applications) error {
	return s.TruncateApplications(ctx)
}

// LookupApplicationByID searches for role by ID
//
// It returns role even if deleted or suspended
//
// This function is auto-generated
func LookupApplicationByID(ctx context.Context, s Applications, id uint64) (*systemType.Application, error) {
	return s.LookupApplicationByID(ctx, id)
}

// LookupApplicationByPublicKey searches for application by its public link key
//
// It returns only valid applications (not deleted)
//
// This function is auto-generated
func LookupApplicationByPublicKey(ctx context.Context, s Applications, publicKey string) (*systemType.Application, error) {
	return s.LookupApplicationByPublicKey(ctx, publicKey)
}

// ReorderApplications
//
// This function is auto-generated
func ReorderApplications(ctx context.Context, s Applications, order []uint64) error {
	return s.ReorderApplications(ctx, order)
}

// SearchAttachments returns all matching Attachments from store
//
// This function is auto-generated
func SearchAttachments(ctx context.Context, s Attachments, f systemType.AttachmentFilter) (systemType.AttachmentSet, systemType.AttachmentFilter, error) {
	return s.SearchAttachments(ctx, f)
}

// CreateAttachment creates one or more Attachments in store
//
// This function is auto-generated
func CreateAttachment(ctx context.Context, s Attachments, rr ...*systemType.Attachment) error {
	return s.CreateAttachment(ctx, rr...)
}

// UpdateAttachment updates one or more (existing) Attachments in store
//
// This function is auto-generated
func UpdateAttachment(ctx context.Context, s Attachments, rr ...*systemType.Attachment) error {
	return s.UpdateAttachment(ctx, rr...)
}

// UpsertAttachment creates new or updates existing one or more Attachments in store
//
// This function is auto-generated
func UpsertAttachment(ctx context.Context, s Attachments, rr ...*systemType.Attachment) error {
	return s.UpsertAttachment(ctx, rr...)
}

// DeleteAttachment deletes one or more Attachments from store
//
// This function is auto-generated
func DeleteAttachment(ctx context.Context, s Attachments, rr ...*systemType.Attachment) error {
	return s.DeleteAttachment(ctx, rr...)
}

// DeleteAttachmentByID deletes one or more Attachments from store
//
// This function is auto-generated
func DeleteAttachmentByID(ctx context.Context, s Attachments, id uint64) error {
	return s.DeleteAttachmentByID(ctx, id)
}

// TruncateAttachments Deletes all Attachments from store
//
// This function is auto-generated
func TruncateAttachments(ctx context.Context, s Attachments) error {
	return s.TruncateAttachments(ctx)
}

// LookupAttachmentByID
//
// This function is auto-generated
func LookupAttachmentByID(ctx context.Context, s Attachments, id uint64) (*systemType.Attachment, error) {
	return s.LookupAttachmentByID(ctx, id)
}

// SearchAuthClients returns all matching AuthClients from store
//
// This function is auto-generated
func SearchAuthClients(ctx context.Context, s AuthClients, f systemType.AuthClientFilter) (systemType.AuthClientSet, systemType.AuthClientFilter, error) {
	return s.SearchAuthClients(ctx, f)
}

// CreateAuthClient creates one or more AuthClients in store
//
// This function is auto-generated
func CreateAuthClient(ctx context.Context, s AuthClients, rr ...*systemType.AuthClient) error {
	return s.CreateAuthClient(ctx, rr...)
}

// UpdateAuthClient updates one or more (existing) AuthClients in store
//
// This function is auto-generated
func UpdateAuthClient(ctx context.Context, s AuthClients, rr ...*systemType.AuthClient) error {
	return s.UpdateAuthClient(ctx, rr...)
}

// UpsertAuthClient creates new or updates existing one or more AuthClients in store
//
// This function is auto-generated
func UpsertAuthClient(ctx context.Context, s AuthClients, rr ...*systemType.AuthClient) error {
	return s.UpsertAuthClient(ctx, rr...)
}

// DeleteAuthClient deletes one or more AuthClients from store
//
// This function is auto-generated
func DeleteAuthClient(ctx context.Context, s AuthClients, rr ...*systemType.AuthClient) error {
	return s.DeleteAuthClient(ctx, rr...)
}

// DeleteAuthClientByID deletes one or more AuthClients from store
//
// This function is auto-generated
func DeleteAuthClientByID(ctx context.Context, s AuthClients, id uint64) error {
	return s.DeleteAuthClientByID(ctx, id)
}

// TruncateAuthClients Deletes all AuthClients from store
//
// This function is auto-generated
func TruncateAuthClients(ctx context.Context, s AuthClients) error {
	return s.TruncateAuthClients(ctx)
}

// LookupAuthClientByID 	searches for auth client by ID
//
// 	It returns auth clint even if deleted
//
// This function is auto-generated
func LookupAuthClientByID(ctx context.Context, s AuthClients, id uint64) (*systemType.AuthClient, error) {
	return s.LookupAuthClientByID(ctx, id)
}

// LookupAuthClientByHandle searches for auth client by ID
//
// It returns auth clint even if deleted
//
// This function is auto-generated
func LookupAuthClientByHandle(ctx context.Context, s AuthClients, handle string) (*systemType.AuthClient, error) {
	return s.LookupAuthClientByHandle(ctx, handle)
}

// SearchAuthConfirmedClients returns all matching AuthConfirmedClients from store
//
// This function is auto-generated
func SearchAuthConfirmedClients(ctx context.Context, s AuthConfirmedClients, f systemType.AuthConfirmedClientFilter) (systemType.AuthConfirmedClientSet, systemType.AuthConfirmedClientFilter, error) {
	return s.SearchAuthConfirmedClients(ctx, f)
}

// CreateAuthConfirmedClient creates one or more AuthConfirmedClients in store
//
// This function is auto-generated
func CreateAuthConfirmedClient(ctx context.Context, s AuthConfirmedClients, rr ...*systemType.AuthConfirmedClient) error {
	return s.CreateAuthConfirmedClient(ctx, rr...)
}

// UpdateAuthConfirmedClient updates one or more (existing) AuthConfirmedClients in store
//
// This function is auto-generated
func UpdateAuthConfirmedClient(ctx context.Context, s AuthConfirmedClients, rr ...*systemType.AuthConfirmedClient) error {
	return s.UpdateAuthConfirmedClient(ctx, rr...)
}

// UpsertAuthConfirmedClient creates new or updates existing one or more AuthConfirmedClients in store
//
// This function is auto-generated
func UpsertAuthConfirmedClient(ctx context.Context, s AuthConfirmedClients, rr ...*systemType.AuthConfirmedClient) error {
	return s.UpsertAuthConfirmedClient(ctx, rr...)
}

// DeleteAuthConfirmedClient deletes one or more AuthConfirmedClients from store
//
// This function is auto-generated
func DeleteAuthConfirmedClient(ctx context.Context, s AuthConfirmedClients, rr ...*systemType.AuthConfirmedClient) error {
	return s.DeleteAuthConfirmedClient(ctx, rr...)
}

// DeleteAuthConfirmedClientByID deletes one or more AuthConfirmedClients from store
//
// This function is auto-generated
func DeleteAuthConfirmedClientByUserIDClientID(ctx context.Context, s AuthConfirmedClients, userID uint64, clientID uint64) error {
	return s.DeleteAuthConfirmedClientByUserIDClientID(ctx, userID, clientID)
}

// TruncateAuthConfirmedClients Deletes all AuthConfirmedClients from store
//
// This function is auto-generated
func TruncateAuthConfirmedClients(ctx context.Context, s AuthConfirmedClients) error {
	return s.TruncateAuthConfirmedClients(ctx)
}

// LookupAuthConfirmedClientByUserIDClientID
//
// This function is auto-generated
func LookupAuthConfirmedClientByUserIDClientID(ctx context.Context, s AuthConfirmedClients, userID uint64, clientID uint64) (*systemType.AuthConfirmedClient, error) {
	return s.LookupAuthConfirmedClientByUserIDClientID(ctx, userID, clientID)
}

// SearchAuthOa2tokens returns all matching AuthOa2tokens from store
//
// This function is auto-generated
func SearchAuthOa2tokens(ctx context.Context, s AuthOa2tokens, f systemType.AuthOa2tokenFilter) (systemType.AuthOa2tokenSet, systemType.AuthOa2tokenFilter, error) {
	return s.SearchAuthOa2tokens(ctx, f)
}

// CreateAuthOa2token creates one or more AuthOa2tokens in store
//
// This function is auto-generated
func CreateAuthOa2token(ctx context.Context, s AuthOa2tokens, rr ...*systemType.AuthOa2token) error {
	return s.CreateAuthOa2token(ctx, rr...)
}

// UpdateAuthOa2token updates one or more (existing) AuthOa2tokens in store
//
// This function is auto-generated
func UpdateAuthOa2token(ctx context.Context, s AuthOa2tokens, rr ...*systemType.AuthOa2token) error {
	return s.UpdateAuthOa2token(ctx, rr...)
}

// UpsertAuthOa2token creates new or updates existing one or more AuthOa2tokens in store
//
// This function is auto-generated
func UpsertAuthOa2token(ctx context.Context, s AuthOa2tokens, rr ...*systemType.AuthOa2token) error {
	return s.UpsertAuthOa2token(ctx, rr...)
}

// DeleteAuthOa2token deletes one or more AuthOa2tokens from store
//
// This function is auto-generated
func DeleteAuthOa2token(ctx context.Context, s AuthOa2tokens, rr ...*systemType.AuthOa2token) error {
	return s.DeleteAuthOa2token(ctx, rr...)
}

// DeleteAuthOa2tokenByID deletes one or more AuthOa2tokens from store
//
// This function is auto-generated
func DeleteAuthOa2tokenByID(ctx context.Context, s AuthOa2tokens, id uint64) error {
	return s.DeleteAuthOa2tokenByID(ctx, id)
}

// TruncateAuthOa2tokens Deletes all AuthOa2tokens from store
//
// This function is auto-generated
func TruncateAuthOa2tokens(ctx context.Context, s AuthOa2tokens) error {
	return s.TruncateAuthOa2tokens(ctx)
}

// LookupAuthOa2tokenByID
//
// This function is auto-generated
func LookupAuthOa2tokenByID(ctx context.Context, s AuthOa2tokens, id uint64) (*systemType.AuthOa2token, error) {
	return s.LookupAuthOa2tokenByID(ctx, id)
}

// LookupAuthOa2tokenByCode
//
// This function is auto-generated
func LookupAuthOa2tokenByCode(ctx context.Context, s AuthOa2tokens, code string) (*systemType.AuthOa2token, error) {
	return s.LookupAuthOa2tokenByCode(ctx, code)
}

// LookupAuthOa2tokenByAccess
//
// This function is auto-generated
func LookupAuthOa2tokenByAccess(ctx context.Context, s AuthOa2tokens, access string) (*systemType.AuthOa2token, error) {
	return s.LookupAuthOa2tokenByAccess(ctx, access)
}

// LookupAuthOa2tokenByRefresh
//
// This function is auto-generated
func LookupAuthOa2tokenByRefresh(ctx context.Context, s AuthOa2tokens, refresh string) (*systemType.AuthOa2token, error) {
	return s.LookupAuthOa2tokenByRefresh(ctx, refresh)
}

// DeleteExpiredAuthOA2Tokens
//
// This function is auto-generated
func DeleteExpiredAuthOA2Tokens(ctx context.Context, s AuthOa2tokens) error {
	return s.DeleteExpiredAuthOA2Tokens(ctx)
}

// DeleteAuthOA2TokenByCode
//
// This function is auto-generated
func DeleteAuthOA2TokenByCode(ctx context.Context, s AuthOa2tokens, code string) error {
	return s.DeleteAuthOA2TokenByCode(ctx, code)
}

// DeleteAuthOA2TokenByAccess
//
// This function is auto-generated
func DeleteAuthOA2TokenByAccess(ctx context.Context, s AuthOa2tokens, access string) error {
	return s.DeleteAuthOA2TokenByAccess(ctx, access)
}

// DeleteAuthOA2TokenByRefresh
//
// This function is auto-generated
func DeleteAuthOA2TokenByRefresh(ctx context.Context, s AuthOa2tokens, refresh string) error {
	return s.DeleteAuthOA2TokenByRefresh(ctx, refresh)
}

// DeleteAuthOA2TokenByUserID
//
// This function is auto-generated
func DeleteAuthOA2TokenByUserID(ctx context.Context, s AuthOa2tokens, userID uint64) error {
	return s.DeleteAuthOA2TokenByUserID(ctx, userID)
}

// SearchAuthSessions returns all matching AuthSessions from store
//
// This function is auto-generated
func SearchAuthSessions(ctx context.Context, s AuthSessions, f systemType.AuthSessionFilter) (systemType.AuthSessionSet, systemType.AuthSessionFilter, error) {
	return s.SearchAuthSessions(ctx, f)
}

// CreateAuthSession creates one or more AuthSessions in store
//
// This function is auto-generated
func CreateAuthSession(ctx context.Context, s AuthSessions, rr ...*systemType.AuthSession) error {
	return s.CreateAuthSession(ctx, rr...)
}

// UpdateAuthSession updates one or more (existing) AuthSessions in store
//
// This function is auto-generated
func UpdateAuthSession(ctx context.Context, s AuthSessions, rr ...*systemType.AuthSession) error {
	return s.UpdateAuthSession(ctx, rr...)
}

// UpsertAuthSession creates new or updates existing one or more AuthSessions in store
//
// This function is auto-generated
func UpsertAuthSession(ctx context.Context, s AuthSessions, rr ...*systemType.AuthSession) error {
	return s.UpsertAuthSession(ctx, rr...)
}

// DeleteAuthSession deletes one or more AuthSessions from store
//
// This function is auto-generated
func DeleteAuthSession(ctx context.Context, s AuthSessions, rr ...*systemType.AuthSession) error {
	return s.DeleteAuthSession(ctx, rr...)
}

// DeleteAuthSessionByID deletes one or more AuthSessions from store
//
// This function is auto-generated
func DeleteAuthSessionByID(ctx context.Context, s AuthSessions, id string) error {
	return s.DeleteAuthSessionByID(ctx, id)
}

// TruncateAuthSessions Deletes all AuthSessions from store
//
// This function is auto-generated
func TruncateAuthSessions(ctx context.Context, s AuthSessions) error {
	return s.TruncateAuthSessions(ctx)
}

// LookupAuthSessionByID
//
// This function is auto-generated
func LookupAuthSessionByID(ctx context.Context, s AuthSessions, id string) (*systemType.AuthSession, error) {
	return s.LookupAuthSessionByID(ctx, id)
}

// DeleteExpiredAuthSessions
//
// This function is auto-generated
func DeleteExpiredAuthSessions(ctx context.Context, s AuthSessions) error {
	return s.DeleteExpiredAuthSessions(ctx)
}

// DeleteAuthSessionsByUserID
//
// This function is auto-generated
func DeleteAuthSessionsByUserID(ctx context.Context, s AuthSessions, userID uint64) error {
	return s.DeleteAuthSessionsByUserID(ctx, userID)
}

// SearchAutomationNgAutomations returns all matching AutomationNgAutomations from store
//
// This function is auto-generated
func SearchAutomationNgAutomations(ctx context.Context, s AutomationNgAutomations, f automationType.NgAutomationFilter) (automationType.NgAutomationSet, automationType.NgAutomationFilter, error) {
	return s.SearchAutomationNgAutomations(ctx, f)
}

// CreateAutomationNgAutomation creates one or more AutomationNgAutomations in store
//
// This function is auto-generated
func CreateAutomationNgAutomation(ctx context.Context, s AutomationNgAutomations, rr ...*automationType.NgAutomation) error {
	return s.CreateAutomationNgAutomation(ctx, rr...)
}

// UpdateAutomationNgAutomation updates one or more (existing) AutomationNgAutomations in store
//
// This function is auto-generated
func UpdateAutomationNgAutomation(ctx context.Context, s AutomationNgAutomations, rr ...*automationType.NgAutomation) error {
	return s.UpdateAutomationNgAutomation(ctx, rr...)
}

// UpsertAutomationNgAutomation creates new or updates existing one or more AutomationNgAutomations in store
//
// This function is auto-generated
func UpsertAutomationNgAutomation(ctx context.Context, s AutomationNgAutomations, rr ...*automationType.NgAutomation) error {
	return s.UpsertAutomationNgAutomation(ctx, rr...)
}

// DeleteAutomationNgAutomation deletes one or more AutomationNgAutomations from store
//
// This function is auto-generated
func DeleteAutomationNgAutomation(ctx context.Context, s AutomationNgAutomations, rr ...*automationType.NgAutomation) error {
	return s.DeleteAutomationNgAutomation(ctx, rr...)
}

// DeleteAutomationNgAutomationByID deletes one or more AutomationNgAutomations from store
//
// This function is auto-generated
func DeleteAutomationNgAutomationByID(ctx context.Context, s AutomationNgAutomations, id uint64) error {
	return s.DeleteAutomationNgAutomationByID(ctx, id)
}

// TruncateAutomationNgAutomations Deletes all AutomationNgAutomations from store
//
// This function is auto-generated
func TruncateAutomationNgAutomations(ctx context.Context, s AutomationNgAutomations) error {
	return s.TruncateAutomationNgAutomations(ctx)
}

// LookupAutomationNgAutomationByID searches for automation by ID
//
// It returns automation even if deleted
//
// This function is auto-generated
func LookupAutomationNgAutomationByID(ctx context.Context, s AutomationNgAutomations, id uint64) (*automationType.NgAutomation, error) {
	return s.LookupAutomationNgAutomationByID(ctx, id)
}

// LookupAutomationNgAutomationByProjectIDHandle searches for automation by project and handle
//
// It returns only valid automations
//
// This function is auto-generated
func LookupAutomationNgAutomationByProjectIDHandle(ctx context.Context, s AutomationNgAutomations, projectID uint64, handle string) (*automationType.NgAutomation, error) {
	return s.LookupAutomationNgAutomationByProjectIDHandle(ctx, projectID, handle)
}

// SearchAutomationNgExecutions returns all matching AutomationNgExecutions from store
//
// This function is auto-generated
func SearchAutomationNgExecutions(ctx context.Context, s AutomationNgExecutions, f automationType.NgExecutionFilter) (automationType.NgExecutionSet, automationType.NgExecutionFilter, error) {
	return s.SearchAutomationNgExecutions(ctx, f)
}

// CreateAutomationNgExecution creates one or more AutomationNgExecutions in store
//
// This function is auto-generated
func CreateAutomationNgExecution(ctx context.Context, s AutomationNgExecutions, rr ...*automationType.NgExecution) error {
	return s.CreateAutomationNgExecution(ctx, rr...)
}

// UpdateAutomationNgExecution updates one or more (existing) AutomationNgExecutions in store
//
// This function is auto-generated
func UpdateAutomationNgExecution(ctx context.Context, s AutomationNgExecutions, rr ...*automationType.NgExecution) error {
	return s.UpdateAutomationNgExecution(ctx, rr...)
}

// UpsertAutomationNgExecution creates new or updates existing one or more AutomationNgExecutions in store
//
// This function is auto-generated
func UpsertAutomationNgExecution(ctx context.Context, s AutomationNgExecutions, rr ...*automationType.NgExecution) error {
	return s.UpsertAutomationNgExecution(ctx, rr...)
}

// DeleteAutomationNgExecution deletes one or more AutomationNgExecutions from store
//
// This function is auto-generated
func DeleteAutomationNgExecution(ctx context.Context, s AutomationNgExecutions, rr ...*automationType.NgExecution) error {
	return s.DeleteAutomationNgExecution(ctx, rr...)
}

// DeleteAutomationNgExecutionByID deletes one or more AutomationNgExecutions from store
//
// This function is auto-generated
func DeleteAutomationNgExecutionByID(ctx context.Context, s AutomationNgExecutions, id uint64) error {
	return s.DeleteAutomationNgExecutionByID(ctx, id)
}

// TruncateAutomationNgExecutions Deletes all AutomationNgExecutions from store
//
// This function is auto-generated
func TruncateAutomationNgExecutions(ctx context.Context, s AutomationNgExecutions) error {
	return s.TruncateAutomationNgExecutions(ctx)
}

// LookupAutomationNgExecutionByID searches for a TAQ execution by ID
//
// This function is auto-generated
func LookupAutomationNgExecutionByID(ctx context.Context, s AutomationNgExecutions, id uint64) (*automationType.NgExecution, error) {
	return s.LookupAutomationNgExecutionByID(ctx, id)
}

// DeleteExpiredAutomationNgExecutions
//
// This function is auto-generated
func DeleteExpiredAutomationNgExecutions(ctx context.Context, s AutomationNgExecutions) error {
	return s.DeleteExpiredAutomationNgExecutions(ctx)
}

// SearchAutomationRuns
//
// This function is auto-generated
func SearchAutomationRuns(ctx context.Context, s AutomationNgExecutions, f automationType.RunFilter) (automationType.RunSet, automationType.RunFilter, error) {
	return s.SearchAutomationRuns(ctx, f)
}

// SearchAutomationScriptRuns returns all matching AutomationScriptRuns from store
//
// This function is auto-generated
func SearchAutomationScriptRuns(ctx context.Context, s AutomationScriptRuns, f automationType.ScriptRunFilter) (automationType.ScriptRunSet, automationType.ScriptRunFilter, error) {
	return s.SearchAutomationScriptRuns(ctx, f)
}

// CreateAutomationScriptRun creates one or more AutomationScriptRuns in store
//
// This function is auto-generated
func CreateAutomationScriptRun(ctx context.Context, s AutomationScriptRuns, rr ...*automationType.ScriptRun) error {
	return s.CreateAutomationScriptRun(ctx, rr...)
}

// UpdateAutomationScriptRun updates one or more (existing) AutomationScriptRuns in store
//
// This function is auto-generated
func UpdateAutomationScriptRun(ctx context.Context, s AutomationScriptRuns, rr ...*automationType.ScriptRun) error {
	return s.UpdateAutomationScriptRun(ctx, rr...)
}

// UpsertAutomationScriptRun creates new or updates existing one or more AutomationScriptRuns in store
//
// This function is auto-generated
func UpsertAutomationScriptRun(ctx context.Context, s AutomationScriptRuns, rr ...*automationType.ScriptRun) error {
	return s.UpsertAutomationScriptRun(ctx, rr...)
}

// DeleteAutomationScriptRun deletes one or more AutomationScriptRuns from store
//
// This function is auto-generated
func DeleteAutomationScriptRun(ctx context.Context, s AutomationScriptRuns, rr ...*automationType.ScriptRun) error {
	return s.DeleteAutomationScriptRun(ctx, rr...)
}

// DeleteAutomationScriptRunByID deletes one or more AutomationScriptRuns from store
//
// This function is auto-generated
func DeleteAutomationScriptRunByID(ctx context.Context, s AutomationScriptRuns, id uint64) error {
	return s.DeleteAutomationScriptRunByID(ctx, id)
}

// TruncateAutomationScriptRuns Deletes all AutomationScriptRuns from store
//
// This function is auto-generated
func TruncateAutomationScriptRuns(ctx context.Context, s AutomationScriptRuns) error {
	return s.TruncateAutomationScriptRuns(ctx)
}

// LookupAutomationScriptRunByID searches for a script run by ID
//
// This function is auto-generated
func LookupAutomationScriptRunByID(ctx context.Context, s AutomationScriptRuns, id uint64) (*automationType.ScriptRun, error) {
	return s.LookupAutomationScriptRunByID(ctx, id)
}

// DeleteExpiredAutomationScriptRuns
//
// This function is auto-generated
func DeleteExpiredAutomationScriptRuns(ctx context.Context, s AutomationScriptRuns) error {
	return s.DeleteExpiredAutomationScriptRuns(ctx)
}

// SearchAutomationSessions returns all matching AutomationSessions from store
//
// This function is auto-generated
func SearchAutomationSessions(ctx context.Context, s AutomationSessions, f automationType.SessionFilter) (automationType.SessionSet, automationType.SessionFilter, error) {
	return s.SearchAutomationSessions(ctx, f)
}

// CreateAutomationSession creates one or more AutomationSessions in store
//
// This function is auto-generated
func CreateAutomationSession(ctx context.Context, s AutomationSessions, rr ...*automationType.Session) error {
	return s.CreateAutomationSession(ctx, rr...)
}

// UpdateAutomationSession updates one or more (existing) AutomationSessions in store
//
// This function is auto-generated
func UpdateAutomationSession(ctx context.Context, s AutomationSessions, rr ...*automationType.Session) error {
	return s.UpdateAutomationSession(ctx, rr...)
}

// UpsertAutomationSession creates new or updates existing one or more AutomationSessions in store
//
// This function is auto-generated
func UpsertAutomationSession(ctx context.Context, s AutomationSessions, rr ...*automationType.Session) error {
	return s.UpsertAutomationSession(ctx, rr...)
}

// DeleteAutomationSession deletes one or more AutomationSessions from store
//
// This function is auto-generated
func DeleteAutomationSession(ctx context.Context, s AutomationSessions, rr ...*automationType.Session) error {
	return s.DeleteAutomationSession(ctx, rr...)
}

// DeleteAutomationSessionByID deletes one or more AutomationSessions from store
//
// This function is auto-generated
func DeleteAutomationSessionByID(ctx context.Context, s AutomationSessions, id uint64) error {
	return s.DeleteAutomationSessionByID(ctx, id)
}

// TruncateAutomationSessions Deletes all AutomationSessions from store
//
// This function is auto-generated
func TruncateAutomationSessions(ctx context.Context, s AutomationSessions) error {
	return s.TruncateAutomationSessions(ctx)
}

// LookupAutomationSessionByID searches for session by ID
//
// It returns session even if deleted
//
// This function is auto-generated
func LookupAutomationSessionByID(ctx context.Context, s AutomationSessions, id uint64) (*automationType.Session, error) {
	return s.LookupAutomationSessionByID(ctx, id)
}

// DeleteExpiredAutomationSessions
//
// This function is auto-generated
func DeleteExpiredAutomationSessions(ctx context.Context, s AutomationSessions) error {
	return s.DeleteExpiredAutomationSessions(ctx)
}

// SearchAutomationTriggers returns all matching AutomationTriggers from store
//
// This function is auto-generated
func SearchAutomationTriggers(ctx context.Context, s AutomationTriggers, f automationType.TriggerFilter) (automationType.TriggerSet, automationType.TriggerFilter, error) {
	return s.SearchAutomationTriggers(ctx, f)
}

// CreateAutomationTrigger creates one or more AutomationTriggers in store
//
// This function is auto-generated
func CreateAutomationTrigger(ctx context.Context, s AutomationTriggers, rr ...*automationType.Trigger) error {
	return s.CreateAutomationTrigger(ctx, rr...)
}

// UpdateAutomationTrigger updates one or more (existing) AutomationTriggers in store
//
// This function is auto-generated
func UpdateAutomationTrigger(ctx context.Context, s AutomationTriggers, rr ...*automationType.Trigger) error {
	return s.UpdateAutomationTrigger(ctx, rr...)
}

// UpsertAutomationTrigger creates new or updates existing one or more AutomationTriggers in store
//
// This function is auto-generated
func UpsertAutomationTrigger(ctx context.Context, s AutomationTriggers, rr ...*automationType.Trigger) error {
	return s.UpsertAutomationTrigger(ctx, rr...)
}

// DeleteAutomationTrigger deletes one or more AutomationTriggers from store
//
// This function is auto-generated
func DeleteAutomationTrigger(ctx context.Context, s AutomationTriggers, rr ...*automationType.Trigger) error {
	return s.DeleteAutomationTrigger(ctx, rr...)
}

// DeleteAutomationTriggerByID deletes one or more AutomationTriggers from store
//
// This function is auto-generated
func DeleteAutomationTriggerByID(ctx context.Context, s AutomationTriggers, id uint64) error {
	return s.DeleteAutomationTriggerByID(ctx, id)
}

// TruncateAutomationTriggers Deletes all AutomationTriggers from store
//
// This function is auto-generated
func TruncateAutomationTriggers(ctx context.Context, s AutomationTriggers) error {
	return s.TruncateAutomationTriggers(ctx)
}

// LookupAutomationTriggerByID searches for trigger by ID
//
// It returns trigger even if deleted
//
// This function is auto-generated
func LookupAutomationTriggerByID(ctx context.Context, s AutomationTriggers, id uint64) (*automationType.Trigger, error) {
	return s.LookupAutomationTriggerByID(ctx, id)
}

// SearchAutomationWorkflows returns all matching AutomationWorkflows from store
//
// This function is auto-generated
func SearchAutomationWorkflows(ctx context.Context, s AutomationWorkflows, f automationType.WorkflowFilter) (automationType.WorkflowSet, automationType.WorkflowFilter, error) {
	return s.SearchAutomationWorkflows(ctx, f)
}

// CreateAutomationWorkflow creates one or more AutomationWorkflows in store
//
// This function is auto-generated
func CreateAutomationWorkflow(ctx context.Context, s AutomationWorkflows, rr ...*automationType.Workflow) error {
	return s.CreateAutomationWorkflow(ctx, rr...)
}

// UpdateAutomationWorkflow updates one or more (existing) AutomationWorkflows in store
//
// This function is auto-generated
func UpdateAutomationWorkflow(ctx context.Context, s AutomationWorkflows, rr ...*automationType.Workflow) error {
	return s.UpdateAutomationWorkflow(ctx, rr...)
}

// UpsertAutomationWorkflow creates new or updates existing one or more AutomationWorkflows in store
//
// This function is auto-generated
func UpsertAutomationWorkflow(ctx context.Context, s AutomationWorkflows, rr ...*automationType.Workflow) error {
	return s.UpsertAutomationWorkflow(ctx, rr...)
}

// DeleteAutomationWorkflow deletes one or more AutomationWorkflows from store
//
// This function is auto-generated
func DeleteAutomationWorkflow(ctx context.Context, s AutomationWorkflows, rr ...*automationType.Workflow) error {
	return s.DeleteAutomationWorkflow(ctx, rr...)
}

// DeleteAutomationWorkflowByID deletes one or more AutomationWorkflows from store
//
// This function is auto-generated
func DeleteAutomationWorkflowByID(ctx context.Context, s AutomationWorkflows, id uint64) error {
	return s.DeleteAutomationWorkflowByID(ctx, id)
}

// TruncateAutomationWorkflows Deletes all AutomationWorkflows from store
//
// This function is auto-generated
func TruncateAutomationWorkflows(ctx context.Context, s AutomationWorkflows) error {
	return s.TruncateAutomationWorkflows(ctx)
}

// LookupAutomationWorkflowByID searches for workflow by ID
//
// It returns workflow even if deleted
//
// This function is auto-generated
func LookupAutomationWorkflowByID(ctx context.Context, s AutomationWorkflows, id uint64) (*automationType.Workflow, error) {
	return s.LookupAutomationWorkflowByID(ctx, id)
}

// LookupAutomationWorkflowByHandle searches for workflow by their handle
//
// It returns only valid workflows
//
// This function is auto-generated
func LookupAutomationWorkflowByHandle(ctx context.Context, s AutomationWorkflows, handle string) (*automationType.Workflow, error) {
	return s.LookupAutomationWorkflowByHandle(ctx, handle)
}

// LookupAutomationWorkflowByProjectIDHandle searches for workflow by project and handle
//
// It returns only valid workflows
//
// This function is auto-generated
func LookupAutomationWorkflowByProjectIDHandle(ctx context.Context, s AutomationWorkflows, projectID uint64, handle string) (*automationType.Workflow, error) {
	return s.LookupAutomationWorkflowByProjectIDHandle(ctx, projectID, handle)
}

// SearchChatMembers returns all matching ChatMembers from store
//
// This function is auto-generated
func SearchChatMembers(ctx context.Context, s ChatMembers, f systemType.ChatMemberFilter) (systemType.ChatMemberSet, systemType.ChatMemberFilter, error) {
	return s.SearchChatMembers(ctx, f)
}

// CreateChatMember creates one or more ChatMembers in store
//
// This function is auto-generated
func CreateChatMember(ctx context.Context, s ChatMembers, rr ...*systemType.ChatMember) error {
	return s.CreateChatMember(ctx, rr...)
}

// UpdateChatMember updates one or more (existing) ChatMembers in store
//
// This function is auto-generated
func UpdateChatMember(ctx context.Context, s ChatMembers, rr ...*systemType.ChatMember) error {
	return s.UpdateChatMember(ctx, rr...)
}

// UpsertChatMember creates new or updates existing one or more ChatMembers in store
//
// This function is auto-generated
func UpsertChatMember(ctx context.Context, s ChatMembers, rr ...*systemType.ChatMember) error {
	return s.UpsertChatMember(ctx, rr...)
}

// DeleteChatMember deletes one or more ChatMembers from store
//
// This function is auto-generated
func DeleteChatMember(ctx context.Context, s ChatMembers, rr ...*systemType.ChatMember) error {
	return s.DeleteChatMember(ctx, rr...)
}

// DeleteChatMemberByID deletes one or more ChatMembers from store
//
// This function is auto-generated
func DeleteChatMemberByRoomIDUserID(ctx context.Context, s ChatMembers, roomID uint64, userID uint64) error {
	return s.DeleteChatMemberByRoomIDUserID(ctx, roomID, userID)
}

// TruncateChatMembers Deletes all ChatMembers from store
//
// This function is auto-generated
func TruncateChatMembers(ctx context.Context, s ChatMembers) error {
	return s.TruncateChatMembers(ctx)
}

// SearchChatMessages returns all matching ChatMessages from store
//
// This function is auto-generated
func SearchChatMessages(ctx context.Context, s ChatMessages, f systemType.ChatMessageFilter) (systemType.ChatMessageSet, systemType.ChatMessageFilter, error) {
	return s.SearchChatMessages(ctx, f)
}

// CreateChatMessage creates one or more ChatMessages in store
//
// This function is auto-generated
func CreateChatMessage(ctx context.Context, s ChatMessages, rr ...*systemType.ChatMessage) error {
	return s.CreateChatMessage(ctx, rr...)
}

// UpdateChatMessage updates one or more (existing) ChatMessages in store
//
// This function is auto-generated
func UpdateChatMessage(ctx context.Context, s ChatMessages, rr ...*systemType.ChatMessage) error {
	return s.UpdateChatMessage(ctx, rr...)
}

// UpsertChatMessage creates new or updates existing one or more ChatMessages in store
//
// This function is auto-generated
func UpsertChatMessage(ctx context.Context, s ChatMessages, rr ...*systemType.ChatMessage) error {
	return s.UpsertChatMessage(ctx, rr...)
}

// DeleteChatMessage deletes one or more ChatMessages from store
//
// This function is auto-generated
func DeleteChatMessage(ctx context.Context, s ChatMessages, rr ...*systemType.ChatMessage) error {
	return s.DeleteChatMessage(ctx, rr...)
}

// DeleteChatMessageByID deletes one or more ChatMessages from store
//
// This function is auto-generated
func DeleteChatMessageByID(ctx context.Context, s ChatMessages, id uint64) error {
	return s.DeleteChatMessageByID(ctx, id)
}

// TruncateChatMessages Deletes all ChatMessages from store
//
// This function is auto-generated
func TruncateChatMessages(ctx context.Context, s ChatMessages) error {
	return s.TruncateChatMessages(ctx)
}

// LookupChatMessageByID searches for a chat message by ID
//
// This function is auto-generated
func LookupChatMessageByID(ctx context.Context, s ChatMessages, id uint64) (*systemType.ChatMessage, error) {
	return s.LookupChatMessageByID(ctx, id)
}

// SearchChatReactions returns all matching ChatReactions from store
//
// This function is auto-generated
func SearchChatReactions(ctx context.Context, s ChatReactions, f systemType.ChatReactionFilter) (systemType.ChatReactionSet, systemType.ChatReactionFilter, error) {
	return s.SearchChatReactions(ctx, f)
}

// CreateChatReaction creates one or more ChatReactions in store
//
// This function is auto-generated
func CreateChatReaction(ctx context.Context, s ChatReactions, rr ...*systemType.ChatReaction) error {
	return s.CreateChatReaction(ctx, rr...)
}

// UpdateChatReaction updates one or more (existing) ChatReactions in store
//
// This function is auto-generated
func UpdateChatReaction(ctx context.Context, s ChatReactions, rr ...*systemType.ChatReaction) error {
	return s.UpdateChatReaction(ctx, rr...)
}

// UpsertChatReaction creates new or updates existing one or more ChatReactions in store
//
// This function is auto-generated
func UpsertChatReaction(ctx context.Context, s ChatReactions, rr ...*systemType.ChatReaction) error {
	return s.UpsertChatReaction(ctx, rr...)
}

// DeleteChatReaction deletes one or more ChatReactions from store
//
// This function is auto-generated
func DeleteChatReaction(ctx context.Context, s ChatReactions, rr ...*systemType.ChatReaction) error {
	return s.DeleteChatReaction(ctx, rr...)
}

// DeleteChatReactionByID deletes one or more ChatReactions from store
//
// This function is auto-generated
func DeleteChatReactionByMessageIDUserIDEmoji(ctx context.Context, s ChatReactions, messageID uint64, userID uint64, emoji string) error {
	return s.DeleteChatReactionByMessageIDUserIDEmoji(ctx, messageID, userID, emoji)
}

// TruncateChatReactions Deletes all ChatReactions from store
//
// This function is auto-generated
func TruncateChatReactions(ctx context.Context, s ChatReactions) error {
	return s.TruncateChatReactions(ctx)
}

// DeleteChatReactionsByMessageID
//
// This function is auto-generated
func DeleteChatReactionsByMessageID(ctx context.Context, s ChatReactions, messageID uint64) error {
	return s.DeleteChatReactionsByMessageID(ctx, messageID)
}

// SearchChatRooms returns all matching ChatRooms from store
//
// This function is auto-generated
func SearchChatRooms(ctx context.Context, s ChatRooms, f systemType.ChatRoomFilter) (systemType.ChatRoomSet, systemType.ChatRoomFilter, error) {
	return s.SearchChatRooms(ctx, f)
}

// CreateChatRoom creates one or more ChatRooms in store
//
// This function is auto-generated
func CreateChatRoom(ctx context.Context, s ChatRooms, rr ...*systemType.ChatRoom) error {
	return s.CreateChatRoom(ctx, rr...)
}

// UpdateChatRoom updates one or more (existing) ChatRooms in store
//
// This function is auto-generated
func UpdateChatRoom(ctx context.Context, s ChatRooms, rr ...*systemType.ChatRoom) error {
	return s.UpdateChatRoom(ctx, rr...)
}

// UpsertChatRoom creates new or updates existing one or more ChatRooms in store
//
// This function is auto-generated
func UpsertChatRoom(ctx context.Context, s ChatRooms, rr ...*systemType.ChatRoom) error {
	return s.UpsertChatRoom(ctx, rr...)
}

// DeleteChatRoom deletes one or more ChatRooms from store
//
// This function is auto-generated
func DeleteChatRoom(ctx context.Context, s ChatRooms, rr ...*systemType.ChatRoom) error {
	return s.DeleteChatRoom(ctx, rr...)
}

// DeleteChatRoomByID deletes one or more ChatRooms from store
//
// This function is auto-generated
func DeleteChatRoomByID(ctx context.Context, s ChatRooms, id uint64) error {
	return s.DeleteChatRoomByID(ctx, id)
}

// TruncateChatRooms Deletes all ChatRooms from store
//
// This function is auto-generated
func TruncateChatRooms(ctx context.Context, s ChatRooms) error {
	return s.TruncateChatRooms(ctx)
}

// LookupChatRoomByID searches for a chat room by ID
//
// This function is auto-generated
func LookupChatRoomByID(ctx context.Context, s ChatRooms, id uint64) (*systemType.ChatRoom, error) {
	return s.LookupChatRoomByID(ctx, id)
}

// AdvanceChatRoom
//
// This function is auto-generated
func AdvanceChatRoom(ctx context.Context, s ChatRooms, roomID uint64, messageID uint64) (int, error) {
	return s.AdvanceChatRoom(ctx, roomID, messageID)
}

// SearchChatbots returns all matching Chatbots from store
//
// This function is auto-generated
func SearchChatbots(ctx context.Context, s Chatbots, f systemType.ChatbotFilter) (systemType.ChatbotSet, systemType.ChatbotFilter, error) {
	return s.SearchChatbots(ctx, f)
}

// CreateChatbot creates one or more Chatbots in store
//
// This function is auto-generated
func CreateChatbot(ctx context.Context, s Chatbots, rr ...*systemType.Chatbot) error {
	return s.CreateChatbot(ctx, rr...)
}

// UpdateChatbot updates one or more (existing) Chatbots in store
//
// This function is auto-generated
func UpdateChatbot(ctx context.Context, s Chatbots, rr ...*systemType.Chatbot) error {
	return s.UpdateChatbot(ctx, rr...)
}

// UpsertChatbot creates new or updates existing one or more Chatbots in store
//
// This function is auto-generated
func UpsertChatbot(ctx context.Context, s Chatbots, rr ...*systemType.Chatbot) error {
	return s.UpsertChatbot(ctx, rr...)
}

// DeleteChatbot deletes one or more Chatbots from store
//
// This function is auto-generated
func DeleteChatbot(ctx context.Context, s Chatbots, rr ...*systemType.Chatbot) error {
	return s.DeleteChatbot(ctx, rr...)
}

// DeleteChatbotByID deletes one or more Chatbots from store
//
// This function is auto-generated
func DeleteChatbotByID(ctx context.Context, s Chatbots, id uint64) error {
	return s.DeleteChatbotByID(ctx, id)
}

// TruncateChatbots Deletes all Chatbots from store
//
// This function is auto-generated
func TruncateChatbots(ctx context.Context, s Chatbots) error {
	return s.TruncateChatbots(ctx)
}

// LookupChatbotByID searches for chatbot by ID
//
// It also returns deleted chatbots.
//
// This function is auto-generated
func LookupChatbotByID(ctx context.Context, s Chatbots, id uint64) (*systemType.Chatbot, error) {
	return s.LookupChatbotByID(ctx, id)
}

// LookupChatbotByProjectIDHandle searches for chatbot by project and handle
//
// It returns only valid chatbots (not deleted)
//
// This function is auto-generated
func LookupChatbotByProjectIDHandle(ctx context.Context, s Chatbots, projectID uint64, handle string) (*systemType.Chatbot, error) {
	return s.LookupChatbotByProjectIDHandle(ctx, projectID, handle)
}

// LookupChatbotByWidgetKey searches for chatbot by widget key
//
// It returns only valid chatbots (not deleted)
//
// This function is auto-generated
func LookupChatbotByWidgetKey(ctx context.Context, s Chatbots, widgetKey string) (*systemType.Chatbot, error) {
	return s.LookupChatbotByWidgetKey(ctx, widgetKey)
}

// SearchChatbotSessions returns all matching ChatbotSessions from store
//
// This function is auto-generated
func SearchChatbotSessions(ctx context.Context, s ChatbotSessions, f systemType.ChatbotSessionFilter) (systemType.ChatbotSessionSet, systemType.ChatbotSessionFilter, error) {
	return s.SearchChatbotSessions(ctx, f)
}

// CreateChatbotSession creates one or more ChatbotSessions in store
//
// This function is auto-generated
func CreateChatbotSession(ctx context.Context, s ChatbotSessions, rr ...*systemType.ChatbotSession) error {
	return s.CreateChatbotSession(ctx, rr...)
}

// UpdateChatbotSession updates one or more (existing) ChatbotSessions in store
//
// This function is auto-generated
func UpdateChatbotSession(ctx context.Context, s ChatbotSessions, rr ...*systemType.ChatbotSession) error {
	return s.UpdateChatbotSession(ctx, rr...)
}

// UpsertChatbotSession creates new or updates existing one or more ChatbotSessions in store
//
// This function is auto-generated
func UpsertChatbotSession(ctx context.Context, s ChatbotSessions, rr ...*systemType.ChatbotSession) error {
	return s.UpsertChatbotSession(ctx, rr...)
}

// DeleteChatbotSession deletes one or more ChatbotSessions from store
//
// This function is auto-generated
func DeleteChatbotSession(ctx context.Context, s ChatbotSessions, rr ...*systemType.ChatbotSession) error {
	return s.DeleteChatbotSession(ctx, rr...)
}

// DeleteChatbotSessionByID deletes one or more ChatbotSessions from store
//
// This function is auto-generated
func DeleteChatbotSessionByID(ctx context.Context, s ChatbotSessions, id uint64) error {
	return s.DeleteChatbotSessionByID(ctx, id)
}

// TruncateChatbotSessions Deletes all ChatbotSessions from store
//
// This function is auto-generated
func TruncateChatbotSessions(ctx context.Context, s ChatbotSessions) error {
	return s.TruncateChatbotSessions(ctx)
}

// LookupChatbotSessionByID searches for chatbot session by ID
//
// It also returns deleted sessions.
//
// This function is auto-generated
func LookupChatbotSessionByID(ctx context.Context, s ChatbotSessions, id uint64) (*systemType.ChatbotSession, error) {
	return s.LookupChatbotSessionByID(ctx, id)
}

// LookupChatbotSessionByChatbotID searches for chatbot sessions by chatbot ID
//
// This function is auto-generated
func LookupChatbotSessionByChatbotID(ctx context.Context, s ChatbotSessions, chatbotID uint64) (*systemType.ChatbotSession, error) {
	return s.LookupChatbotSessionByChatbotID(ctx, chatbotID)
}

// SearchChatbotSessionHandoffs returns all matching ChatbotSessionHandoffs from store
//
// This function is auto-generated
func SearchChatbotSessionHandoffs(ctx context.Context, s ChatbotSessionHandoffs, f systemType.ChatbotSessionHandoffFilter) (systemType.ChatbotSessionHandoffSet, systemType.ChatbotSessionHandoffFilter, error) {
	return s.SearchChatbotSessionHandoffs(ctx, f)
}

// CreateChatbotSessionHandoff creates one or more ChatbotSessionHandoffs in store
//
// This function is auto-generated
func CreateChatbotSessionHandoff(ctx context.Context, s ChatbotSessionHandoffs, rr ...*systemType.ChatbotSessionHandoff) error {
	return s.CreateChatbotSessionHandoff(ctx, rr...)
}

// UpdateChatbotSessionHandoff updates one or more (existing) ChatbotSessionHandoffs in store
//
// This function is auto-generated
func UpdateChatbotSessionHandoff(ctx context.Context, s ChatbotSessionHandoffs, rr ...*systemType.ChatbotSessionHandoff) error {
	return s.UpdateChatbotSessionHandoff(ctx, rr...)
}

// UpsertChatbotSessionHandoff creates new or updates existing one or more ChatbotSessionHandoffs in store
//
// This function is auto-generated
func UpsertChatbotSessionHandoff(ctx context.Context, s ChatbotSessionHandoffs, rr ...*systemType.ChatbotSessionHandoff) error {
	return s.UpsertChatbotSessionHandoff(ctx, rr...)
}

// DeleteChatbotSessionHandoff deletes one or more ChatbotSessionHandoffs from store
//
// This function is auto-generated
func DeleteChatbotSessionHandoff(ctx context.Context, s ChatbotSessionHandoffs, rr ...*systemType.ChatbotSessionHandoff) error {
	return s.DeleteChatbotSessionHandoff(ctx, rr...)
}

// DeleteChatbotSessionHandoffByID deletes one or more ChatbotSessionHandoffs from store
//
// This function is auto-generated
func DeleteChatbotSessionHandoffByID(ctx context.Context, s ChatbotSessionHandoffs, id uint64) error {
	return s.DeleteChatbotSessionHandoffByID(ctx, id)
}

// TruncateChatbotSessionHandoffs Deletes all ChatbotSessionHandoffs from store
//
// This function is auto-generated
func TruncateChatbotSessionHandoffs(ctx context.Context, s ChatbotSessionHandoffs) error {
	return s.TruncateChatbotSessionHandoffs(ctx)
}

// LookupChatbotSessionHandoffByID searches for chatbot session handoff by ID
//
// It also returns deleted handoffs.
//
// This function is auto-generated
func LookupChatbotSessionHandoffByID(ctx context.Context, s ChatbotSessionHandoffs, id uint64) (*systemType.ChatbotSessionHandoff, error) {
	return s.LookupChatbotSessionHandoffByID(ctx, id)
}

// LookupChatbotSessionHandoffBySessionID searches for chatbot session handoff by session ID
//
// This function is auto-generated
func LookupChatbotSessionHandoffBySessionID(ctx context.Context, s ChatbotSessionHandoffs, sessionID uint64) (*systemType.ChatbotSessionHandoff, error) {
	return s.LookupChatbotSessionHandoffBySessionID(ctx, sessionID)
}

// LookupChatbotSessionHandoffByStatus searches for chatbot session handoffs by status
//
// This function is auto-generated
func LookupChatbotSessionHandoffByStatus(ctx context.Context, s ChatbotSessionHandoffs, status string) (*systemType.ChatbotSessionHandoff, error) {
	return s.LookupChatbotSessionHandoffByStatus(ctx, status)
}

// SearchChatbotSessionSteps returns all matching ChatbotSessionSteps from store
//
// This function is auto-generated
func SearchChatbotSessionSteps(ctx context.Context, s ChatbotSessionSteps, f systemType.ChatbotSessionStepFilter) (systemType.ChatbotSessionStepSet, systemType.ChatbotSessionStepFilter, error) {
	return s.SearchChatbotSessionSteps(ctx, f)
}

// CreateChatbotSessionStep creates one or more ChatbotSessionSteps in store
//
// This function is auto-generated
func CreateChatbotSessionStep(ctx context.Context, s ChatbotSessionSteps, rr ...*systemType.ChatbotSessionStep) error {
	return s.CreateChatbotSessionStep(ctx, rr...)
}

// UpdateChatbotSessionStep updates one or more (existing) ChatbotSessionSteps in store
//
// This function is auto-generated
func UpdateChatbotSessionStep(ctx context.Context, s ChatbotSessionSteps, rr ...*systemType.ChatbotSessionStep) error {
	return s.UpdateChatbotSessionStep(ctx, rr...)
}

// UpsertChatbotSessionStep creates new or updates existing one or more ChatbotSessionSteps in store
//
// This function is auto-generated
func UpsertChatbotSessionStep(ctx context.Context, s ChatbotSessionSteps, rr ...*systemType.ChatbotSessionStep) error {
	return s.UpsertChatbotSessionStep(ctx, rr...)
}

// DeleteChatbotSessionStep deletes one or more ChatbotSessionSteps from store
//
// This function is auto-generated
func DeleteChatbotSessionStep(ctx context.Context, s ChatbotSessionSteps, rr ...*systemType.ChatbotSessionStep) error {
	return s.DeleteChatbotSessionStep(ctx, rr...)
}

// DeleteChatbotSessionStepByID deletes one or more ChatbotSessionSteps from store
//
// This function is auto-generated
func DeleteChatbotSessionStepByID(ctx context.Context, s ChatbotSessionSteps, id uint64) error {
	return s.DeleteChatbotSessionStepByID(ctx, id)
}

// TruncateChatbotSessionSteps Deletes all ChatbotSessionSteps from store
//
// This function is auto-generated
func TruncateChatbotSessionSteps(ctx context.Context, s ChatbotSessionSteps) error {
	return s.TruncateChatbotSessionSteps(ctx)
}

// LookupChatbotSessionStepByID searches for chatbot session step by ID
//
// It also returns deleted steps.
//
// This function is auto-generated
func LookupChatbotSessionStepByID(ctx context.Context, s ChatbotSessionSteps, id uint64) (*systemType.ChatbotSessionStep, error) {
	return s.LookupChatbotSessionStepByID(ctx, id)
}

// LookupChatbotSessionStepBySessionID searches for chatbot session steps by session ID
//
// This function is auto-generated
func LookupChatbotSessionStepBySessionID(ctx context.Context, s ChatbotSessionSteps, sessionID uint64) (*systemType.ChatbotSessionStep, error) {
	return s.LookupChatbotSessionStepBySessionID(ctx, sessionID)
}

// LookupChatbotSessionStepByConversationID searches for chatbot session step by conversation ID
//
// This function is auto-generated
func LookupChatbotSessionStepByConversationID(ctx context.Context, s ChatbotSessionSteps, conversationID uint64) (*systemType.ChatbotSessionStep, error) {
	return s.LookupChatbotSessionStepByConversationID(ctx, conversationID)
}

// SearchComposeAttachments returns all matching ComposeAttachments from store
//
// This function is auto-generated
func SearchComposeAttachments(ctx context.Context, s ComposeAttachments, f composeType.AttachmentFilter) (composeType.AttachmentSet, composeType.AttachmentFilter, error) {
	return s.SearchComposeAttachments(ctx, f)
}

// CreateComposeAttachment creates one or more ComposeAttachments in store
//
// This function is auto-generated
func CreateComposeAttachment(ctx context.Context, s ComposeAttachments, rr ...*composeType.Attachment) error {
	return s.CreateComposeAttachment(ctx, rr...)
}

// UpdateComposeAttachment updates one or more (existing) ComposeAttachments in store
//
// This function is auto-generated
func UpdateComposeAttachment(ctx context.Context, s ComposeAttachments, rr ...*composeType.Attachment) error {
	return s.UpdateComposeAttachment(ctx, rr...)
}

// UpsertComposeAttachment creates new or updates existing one or more ComposeAttachments in store
//
// This function is auto-generated
func UpsertComposeAttachment(ctx context.Context, s ComposeAttachments, rr ...*composeType.Attachment) error {
	return s.UpsertComposeAttachment(ctx, rr...)
}

// DeleteComposeAttachment deletes one or more ComposeAttachments from store
//
// This function is auto-generated
func DeleteComposeAttachment(ctx context.Context, s ComposeAttachments, rr ...*composeType.Attachment) error {
	return s.DeleteComposeAttachment(ctx, rr...)
}

// DeleteComposeAttachmentByID deletes one or more ComposeAttachments from store
//
// This function is auto-generated
func DeleteComposeAttachmentByID(ctx context.Context, s ComposeAttachments, id uint64) error {
	return s.DeleteComposeAttachmentByID(ctx, id)
}

// TruncateComposeAttachments Deletes all ComposeAttachments from store
//
// This function is auto-generated
func TruncateComposeAttachments(ctx context.Context, s ComposeAttachments) error {
	return s.TruncateComposeAttachments(ctx)
}

// LookupComposeAttachmentByID
//
// This function is auto-generated
func LookupComposeAttachmentByID(ctx context.Context, s ComposeAttachments, id uint64) (*composeType.Attachment, error) {
	return s.LookupComposeAttachmentByID(ctx, id)
}

// SearchComposeCharts returns all matching ComposeCharts from store
//
// This function is auto-generated
func SearchComposeCharts(ctx context.Context, s ComposeCharts, f composeType.ChartFilter) (composeType.ChartSet, composeType.ChartFilter, error) {
	return s.SearchComposeCharts(ctx, f)
}

// CreateComposeChart creates one or more ComposeCharts in store
//
// This function is auto-generated
func CreateComposeChart(ctx context.Context, s ComposeCharts, rr ...*composeType.Chart) error {
	return s.CreateComposeChart(ctx, rr...)
}

// UpdateComposeChart updates one or more (existing) ComposeCharts in store
//
// This function is auto-generated
func UpdateComposeChart(ctx context.Context, s ComposeCharts, rr ...*composeType.Chart) error {
	return s.UpdateComposeChart(ctx, rr...)
}

// UpsertComposeChart creates new or updates existing one or more ComposeCharts in store
//
// This function is auto-generated
func UpsertComposeChart(ctx context.Context, s ComposeCharts, rr ...*composeType.Chart) error {
	return s.UpsertComposeChart(ctx, rr...)
}

// DeleteComposeChart deletes one or more ComposeCharts from store
//
// This function is auto-generated
func DeleteComposeChart(ctx context.Context, s ComposeCharts, rr ...*composeType.Chart) error {
	return s.DeleteComposeChart(ctx, rr...)
}

// DeleteComposeChartByID deletes one or more ComposeCharts from store
//
// This function is auto-generated
func DeleteComposeChartByID(ctx context.Context, s ComposeCharts, id uint64) error {
	return s.DeleteComposeChartByID(ctx, id)
}

// TruncateComposeCharts Deletes all ComposeCharts from store
//
// This function is auto-generated
func TruncateComposeCharts(ctx context.Context, s ComposeCharts) error {
	return s.TruncateComposeCharts(ctx)
}

// LookupComposeChartByID searches for compose chart by ID
//
// It returns compose chart even if deleted
//
// This function is auto-generated
func LookupComposeChartByID(ctx context.Context, s ComposeCharts, id uint64) (*composeType.Chart, error) {
	return s.LookupComposeChartByID(ctx, id)
}

// LookupComposeChartByNamespaceIDHandle searches for compose chart by handle (case-insensitive)
//
// This function is auto-generated
func LookupComposeChartByNamespaceIDHandle(ctx context.Context, s ComposeCharts, namespaceID uint64, handle string) (*composeType.Chart, error) {
	return s.LookupComposeChartByNamespaceIDHandle(ctx, namespaceID, handle)
}

// SearchComposeModules returns all matching ComposeModules from store
//
// This function is auto-generated
func SearchComposeModules(ctx context.Context, s ComposeModules, f composeType.ModuleFilter) (composeType.ModuleSet, composeType.ModuleFilter, error) {
	return s.SearchComposeModules(ctx, f)
}

// CreateComposeModule creates one or more ComposeModules in store
//
// This function is auto-generated
func CreateComposeModule(ctx context.Context, s ComposeModules, rr ...*composeType.Module) error {
	return s.CreateComposeModule(ctx, rr...)
}

// UpdateComposeModule updates one or more (existing) ComposeModules in store
//
// This function is auto-generated
func UpdateComposeModule(ctx context.Context, s ComposeModules, rr ...*composeType.Module) error {
	return s.UpdateComposeModule(ctx, rr...)
}

// UpsertComposeModule creates new or updates existing one or more ComposeModules in store
//
// This function is auto-generated
func UpsertComposeModule(ctx context.Context, s ComposeModules, rr ...*composeType.Module) error {
	return s.UpsertComposeModule(ctx, rr...)
}

// DeleteComposeModule deletes one or more ComposeModules from store
//
// This function is auto-generated
func DeleteComposeModule(ctx context.Context, s ComposeModules, rr ...*composeType.Module) error {
	return s.DeleteComposeModule(ctx, rr...)
}

// DeleteComposeModuleByID deletes one or more ComposeModules from store
//
// This function is auto-generated
func DeleteComposeModuleByID(ctx context.Context, s ComposeModules, id uint64) error {
	return s.DeleteComposeModuleByID(ctx, id)
}

// TruncateComposeModules Deletes all ComposeModules from store
//
// This function is auto-generated
func TruncateComposeModules(ctx context.Context, s ComposeModules) error {
	return s.TruncateComposeModules(ctx)
}

// LookupComposeModuleByNamespaceIDHandle searches for compose module by handle (case-insensitive)
//
// This function is auto-generated
func LookupComposeModuleByNamespaceIDHandle(ctx context.Context, s ComposeModules, namespaceID uint64, handle string) (*composeType.Module, error) {
	return s.LookupComposeModuleByNamespaceIDHandle(ctx, namespaceID, handle)
}

// LookupComposeModuleByNamespaceIDName searches for compose module by name (case-insensitive)
//
// This function is auto-generated
func LookupComposeModuleByNamespaceIDName(ctx context.Context, s ComposeModules, namespaceID uint64, name string) (*composeType.Module, error) {
	return s.LookupComposeModuleByNamespaceIDName(ctx, namespaceID, name)
}

// LookupComposeModuleByID searches for compose module by ID
//
// It returns compose module even if deleted
//
// This function is auto-generated
func LookupComposeModuleByID(ctx context.Context, s ComposeModules, id uint64) (*composeType.Module, error) {
	return s.LookupComposeModuleByID(ctx, id)
}

// SearchComposeModuleFields returns all matching ComposeModuleFields from store
//
// This function is auto-generated
func SearchComposeModuleFields(ctx context.Context, s ComposeModuleFields, f composeType.ModuleFieldFilter) (composeType.ModuleFieldSet, composeType.ModuleFieldFilter, error) {
	return s.SearchComposeModuleFields(ctx, f)
}

// CreateComposeModuleField creates one or more ComposeModuleFields in store
//
// This function is auto-generated
func CreateComposeModuleField(ctx context.Context, s ComposeModuleFields, rr ...*composeType.ModuleField) error {
	return s.CreateComposeModuleField(ctx, rr...)
}

// UpdateComposeModuleField updates one or more (existing) ComposeModuleFields in store
//
// This function is auto-generated
func UpdateComposeModuleField(ctx context.Context, s ComposeModuleFields, rr ...*composeType.ModuleField) error {
	return s.UpdateComposeModuleField(ctx, rr...)
}

// UpsertComposeModuleField creates new or updates existing one or more ComposeModuleFields in store
//
// This function is auto-generated
func UpsertComposeModuleField(ctx context.Context, s ComposeModuleFields, rr ...*composeType.ModuleField) error {
	return s.UpsertComposeModuleField(ctx, rr...)
}

// DeleteComposeModuleField deletes one or more ComposeModuleFields from store
//
// This function is auto-generated
func DeleteComposeModuleField(ctx context.Context, s ComposeModuleFields, rr ...*composeType.ModuleField) error {
	return s.DeleteComposeModuleField(ctx, rr...)
}

// DeleteComposeModuleFieldByID deletes one or more ComposeModuleFields from store
//
// This function is auto-generated
func DeleteComposeModuleFieldByID(ctx context.Context, s ComposeModuleFields, id uint64) error {
	return s.DeleteComposeModuleFieldByID(ctx, id)
}

// TruncateComposeModuleFields Deletes all ComposeModuleFields from store
//
// This function is auto-generated
func TruncateComposeModuleFields(ctx context.Context, s ComposeModuleFields) error {
	return s.TruncateComposeModuleFields(ctx)
}

// LookupComposeModuleFieldByModuleIDName searches for compose module field by name (case-insensitive)
//
// This function is auto-generated
func LookupComposeModuleFieldByModuleIDName(ctx context.Context, s ComposeModuleFields, moduleID uint64, name string) (*composeType.ModuleField, error) {
	return s.LookupComposeModuleFieldByModuleIDName(ctx, moduleID, name)
}

// LookupComposeModuleFieldByID searches for compose module field by ID
//
// This function is auto-generated
func LookupComposeModuleFieldByID(ctx context.Context, s ComposeModuleFields, id uint64) (*composeType.ModuleField, error) {
	return s.LookupComposeModuleFieldByID(ctx, id)
}

// SearchComposeNamespaces returns all matching ComposeNamespaces from store
//
// This function is auto-generated
func SearchComposeNamespaces(ctx context.Context, s ComposeNamespaces, f composeType.NamespaceFilter) (composeType.NamespaceSet, composeType.NamespaceFilter, error) {
	return s.SearchComposeNamespaces(ctx, f)
}

// CreateComposeNamespace creates one or more ComposeNamespaces in store
//
// This function is auto-generated
func CreateComposeNamespace(ctx context.Context, s ComposeNamespaces, rr ...*composeType.Namespace) error {
	return s.CreateComposeNamespace(ctx, rr...)
}

// UpdateComposeNamespace updates one or more (existing) ComposeNamespaces in store
//
// This function is auto-generated
func UpdateComposeNamespace(ctx context.Context, s ComposeNamespaces, rr ...*composeType.Namespace) error {
	return s.UpdateComposeNamespace(ctx, rr...)
}

// UpsertComposeNamespace creates new or updates existing one or more ComposeNamespaces in store
//
// This function is auto-generated
func UpsertComposeNamespace(ctx context.Context, s ComposeNamespaces, rr ...*composeType.Namespace) error {
	return s.UpsertComposeNamespace(ctx, rr...)
}

// DeleteComposeNamespace deletes one or more ComposeNamespaces from store
//
// This function is auto-generated
func DeleteComposeNamespace(ctx context.Context, s ComposeNamespaces, rr ...*composeType.Namespace) error {
	return s.DeleteComposeNamespace(ctx, rr...)
}

// DeleteComposeNamespaceByID deletes one or more ComposeNamespaces from store
//
// This function is auto-generated
func DeleteComposeNamespaceByID(ctx context.Context, s ComposeNamespaces, id uint64) error {
	return s.DeleteComposeNamespaceByID(ctx, id)
}

// TruncateComposeNamespaces Deletes all ComposeNamespaces from store
//
// This function is auto-generated
func TruncateComposeNamespaces(ctx context.Context, s ComposeNamespaces) error {
	return s.TruncateComposeNamespaces(ctx)
}

// LookupComposeNamespaceBySlug searches for namespace by slug (case-insensitive)
//
// This function is auto-generated
func LookupComposeNamespaceBySlug(ctx context.Context, s ComposeNamespaces, slug string) (*composeType.Namespace, error) {
	return s.LookupComposeNamespaceBySlug(ctx, slug)
}

// LookupComposeNamespaceByID searches for compose namespace by ID
//
// It returns compose namespace even if deleted
//
// This function is auto-generated
func LookupComposeNamespaceByID(ctx context.Context, s ComposeNamespaces, id uint64) (*composeType.Namespace, error) {
	return s.LookupComposeNamespaceByID(ctx, id)
}

// SearchComposePages returns all matching ComposePages from store
//
// This function is auto-generated
func SearchComposePages(ctx context.Context, s ComposePages, f composeType.PageFilter) (composeType.PageSet, composeType.PageFilter, error) {
	return s.SearchComposePages(ctx, f)
}

// CreateComposePage creates one or more ComposePages in store
//
// This function is auto-generated
func CreateComposePage(ctx context.Context, s ComposePages, rr ...*composeType.Page) error {
	return s.CreateComposePage(ctx, rr...)
}

// UpdateComposePage updates one or more (existing) ComposePages in store
//
// This function is auto-generated
func UpdateComposePage(ctx context.Context, s ComposePages, rr ...*composeType.Page) error {
	return s.UpdateComposePage(ctx, rr...)
}

// UpsertComposePage creates new or updates existing one or more ComposePages in store
//
// This function is auto-generated
func UpsertComposePage(ctx context.Context, s ComposePages, rr ...*composeType.Page) error {
	return s.UpsertComposePage(ctx, rr...)
}

// DeleteComposePage deletes one or more ComposePages from store
//
// This function is auto-generated
func DeleteComposePage(ctx context.Context, s ComposePages, rr ...*composeType.Page) error {
	return s.DeleteComposePage(ctx, rr...)
}

// DeleteComposePageByID deletes one or more ComposePages from store
//
// This function is auto-generated
func DeleteComposePageByID(ctx context.Context, s ComposePages, id uint64) error {
	return s.DeleteComposePageByID(ctx, id)
}

// TruncateComposePages Deletes all ComposePages from store
//
// This function is auto-generated
func TruncateComposePages(ctx context.Context, s ComposePages) error {
	return s.TruncateComposePages(ctx)
}

// LookupComposePageByNamespaceIDHandle searches for page by handle (case-insensitive)
//
// This function is auto-generated
func LookupComposePageByNamespaceIDHandle(ctx context.Context, s ComposePages, namespaceID uint64, handle string) (*composeType.Page, error) {
	return s.LookupComposePageByNamespaceIDHandle(ctx, namespaceID, handle)
}

// LookupComposePageByNamespaceIDModuleID searches for page by moduleID
//
// This function is auto-generated
func LookupComposePageByNamespaceIDModuleID(ctx context.Context, s ComposePages, namespaceID uint64, moduleID uint64) (*composeType.Page, error) {
	return s.LookupComposePageByNamespaceIDModuleID(ctx, namespaceID, moduleID)
}

// LookupComposePageByID searches for compose page by ID
//
// It returns compose page even if deleted
//
// This function is auto-generated
func LookupComposePageByID(ctx context.Context, s ComposePages, id uint64) (*composeType.Page, error) {
	return s.LookupComposePageByID(ctx, id)
}

// ReorderComposePages
//
// This function is auto-generated
func ReorderComposePages(ctx context.Context, s ComposePages, namespace_id uint64, parent_id uint64, page_ids []uint64) error {
	return s.ReorderComposePages(ctx, namespace_id, parent_id, page_ids)
}

// SearchComposePageLayouts returns all matching ComposePageLayouts from store
//
// This function is auto-generated
func SearchComposePageLayouts(ctx context.Context, s ComposePageLayouts, f composeType.PageLayoutFilter) (composeType.PageLayoutSet, composeType.PageLayoutFilter, error) {
	return s.SearchComposePageLayouts(ctx, f)
}

// CreateComposePageLayout creates one or more ComposePageLayouts in store
//
// This function is auto-generated
func CreateComposePageLayout(ctx context.Context, s ComposePageLayouts, rr ...*composeType.PageLayout) error {
	return s.CreateComposePageLayout(ctx, rr...)
}

// UpdateComposePageLayout updates one or more (existing) ComposePageLayouts in store
//
// This function is auto-generated
func UpdateComposePageLayout(ctx context.Context, s ComposePageLayouts, rr ...*composeType.PageLayout) error {
	return s.UpdateComposePageLayout(ctx, rr...)
}

// UpsertComposePageLayout creates new or updates existing one or more ComposePageLayouts in store
//
// This function is auto-generated
func UpsertComposePageLayout(ctx context.Context, s ComposePageLayouts, rr ...*composeType.PageLayout) error {
	return s.UpsertComposePageLayout(ctx, rr...)
}

// DeleteComposePageLayout deletes one or more ComposePageLayouts from store
//
// This function is auto-generated
func DeleteComposePageLayout(ctx context.Context, s ComposePageLayouts, rr ...*composeType.PageLayout) error {
	return s.DeleteComposePageLayout(ctx, rr...)
}

// DeleteComposePageLayoutByID deletes one or more ComposePageLayouts from store
//
// This function is auto-generated
func DeleteComposePageLayoutByID(ctx context.Context, s ComposePageLayouts, id uint64) error {
	return s.DeleteComposePageLayoutByID(ctx, id)
}

// TruncateComposePageLayouts Deletes all ComposePageLayouts from store
//
// This function is auto-generated
func TruncateComposePageLayouts(ctx context.Context, s ComposePageLayouts) error {
	return s.TruncateComposePageLayouts(ctx)
}

// LookupComposePageLayoutByNamespaceIDHandle searches for page layour by handle (case-insensitive)
//
// This function is auto-generated
func LookupComposePageLayoutByNamespaceIDHandle(ctx context.Context, s ComposePageLayouts, namespaceID uint64, handle string) (*composeType.PageLayout, error) {
	return s.LookupComposePageLayoutByNamespaceIDHandle(ctx, namespaceID, handle)
}

// LookupComposePageLayoutByNamespaceIDPageIDHandle searches for page layour by handle (case-insensitive)
//
// This function is auto-generated
func LookupComposePageLayoutByNamespaceIDPageIDHandle(ctx context.Context, s ComposePageLayouts, namespaceID uint64, pageID uint64, handle string) (*composeType.PageLayout, error) {
	return s.LookupComposePageLayoutByNamespaceIDPageIDHandle(ctx, namespaceID, pageID, handle)
}

// LookupComposePageLayoutByID searches for compose page layour by ID
//
// It returns compose page layour even if deleted
//
// This function is auto-generated
func LookupComposePageLayoutByID(ctx context.Context, s ComposePageLayouts, id uint64) (*composeType.PageLayout, error) {
	return s.LookupComposePageLayoutByID(ctx, id)
}

// ReorderComposePageLayouts
//
// This function is auto-generated
func ReorderComposePageLayouts(ctx context.Context, s ComposePageLayouts, namespace_id uint64, page_id uint64, page_layout_ids []uint64) error {
	return s.ReorderComposePageLayouts(ctx, namespace_id, page_id, page_layout_ids)
}

// SearchConfiguredConnections returns all matching ConfiguredConnections from store
//
// This function is auto-generated
func SearchConfiguredConnections(ctx context.Context, s ConfiguredConnections, f systemType.ConfiguredConnectionFilter) (systemType.ConfiguredConnectionSet, systemType.ConfiguredConnectionFilter, error) {
	return s.SearchConfiguredConnections(ctx, f)
}

// CreateConfiguredConnection creates one or more ConfiguredConnections in store
//
// This function is auto-generated
func CreateConfiguredConnection(ctx context.Context, s ConfiguredConnections, rr ...*systemType.ConfiguredConnection) error {
	return s.CreateConfiguredConnection(ctx, rr...)
}

// UpdateConfiguredConnection updates one or more (existing) ConfiguredConnections in store
//
// This function is auto-generated
func UpdateConfiguredConnection(ctx context.Context, s ConfiguredConnections, rr ...*systemType.ConfiguredConnection) error {
	return s.UpdateConfiguredConnection(ctx, rr...)
}

// UpsertConfiguredConnection creates new or updates existing one or more ConfiguredConnections in store
//
// This function is auto-generated
func UpsertConfiguredConnection(ctx context.Context, s ConfiguredConnections, rr ...*systemType.ConfiguredConnection) error {
	return s.UpsertConfiguredConnection(ctx, rr...)
}

// DeleteConfiguredConnection deletes one or more ConfiguredConnections from store
//
// This function is auto-generated
func DeleteConfiguredConnection(ctx context.Context, s ConfiguredConnections, rr ...*systemType.ConfiguredConnection) error {
	return s.DeleteConfiguredConnection(ctx, rr...)
}

// DeleteConfiguredConnectionByID deletes one or more ConfiguredConnections from store
//
// This function is auto-generated
func DeleteConfiguredConnectionByID(ctx context.Context, s ConfiguredConnections, id uint64) error {
	return s.DeleteConfiguredConnectionByID(ctx, id)
}

// TruncateConfiguredConnections Deletes all ConfiguredConnections from store
//
// This function is auto-generated
func TruncateConfiguredConnections(ctx context.Context, s ConfiguredConnections) error {
	return s.TruncateConfiguredConnections(ctx)
}

// LookupConfiguredConnectionByID searches for connection connection by ID
//
// It returns connection connection even if deleted
//
// This function is auto-generated
func LookupConfiguredConnectionByID(ctx context.Context, s ConfiguredConnections, id uint64) (*systemType.ConfiguredConnection, error) {
	return s.LookupConfiguredConnectionByID(ctx, id)
}

// SearchConnections returns all matching Connections from store
//
// This function is auto-generated
func SearchConnections(ctx context.Context, s Connections, f systemType.ConnectionFilter) (systemType.ConnectionSet, systemType.ConnectionFilter, error) {
	return s.SearchConnections(ctx, f)
}

// CreateConnection creates one or more Connections in store
//
// This function is auto-generated
func CreateConnection(ctx context.Context, s Connections, rr ...*systemType.Connection) error {
	return s.CreateConnection(ctx, rr...)
}

// UpdateConnection updates one or more (existing) Connections in store
//
// This function is auto-generated
func UpdateConnection(ctx context.Context, s Connections, rr ...*systemType.Connection) error {
	return s.UpdateConnection(ctx, rr...)
}

// UpsertConnection creates new or updates existing one or more Connections in store
//
// This function is auto-generated
func UpsertConnection(ctx context.Context, s Connections, rr ...*systemType.Connection) error {
	return s.UpsertConnection(ctx, rr...)
}

// DeleteConnection deletes one or more Connections from store
//
// This function is auto-generated
func DeleteConnection(ctx context.Context, s Connections, rr ...*systemType.Connection) error {
	return s.DeleteConnection(ctx, rr...)
}

// DeleteConnectionByID deletes one or more Connections from store
//
// This function is auto-generated
func DeleteConnectionByID(ctx context.Context, s Connections, id uint64) error {
	return s.DeleteConnectionByID(ctx, id)
}

// TruncateConnections Deletes all Connections from store
//
// This function is auto-generated
func TruncateConnections(ctx context.Context, s Connections) error {
	return s.TruncateConnections(ctx)
}

// LookupConnectionByID searches for connection by ID
//
// It returns connection even if deleted
//
// This function is auto-generated
func LookupConnectionByID(ctx context.Context, s Connections, id uint64) (*systemType.Connection, error) {
	return s.LookupConnectionByID(ctx, id)
}

// LookupConnectionByHandle searches for connection by handle
//
// It returns only valid connection (not deleted)
//
// This function is auto-generated
func LookupConnectionByHandle(ctx context.Context, s Connections, handle string) (*systemType.Connection, error) {
	return s.LookupConnectionByHandle(ctx, handle)
}

// SearchCredentials returns all matching Credentials from store
//
// This function is auto-generated
func SearchCredentials(ctx context.Context, s Credentials, f systemType.CredentialFilter) (systemType.CredentialSet, systemType.CredentialFilter, error) {
	return s.SearchCredentials(ctx, f)
}

// CreateCredential creates one or more Credentials in store
//
// This function is auto-generated
func CreateCredential(ctx context.Context, s Credentials, rr ...*systemType.Credential) error {
	return s.CreateCredential(ctx, rr...)
}

// UpdateCredential updates one or more (existing) Credentials in store
//
// This function is auto-generated
func UpdateCredential(ctx context.Context, s Credentials, rr ...*systemType.Credential) error {
	return s.UpdateCredential(ctx, rr...)
}

// UpsertCredential creates new or updates existing one or more Credentials in store
//
// This function is auto-generated
func UpsertCredential(ctx context.Context, s Credentials, rr ...*systemType.Credential) error {
	return s.UpsertCredential(ctx, rr...)
}

// DeleteCredential deletes one or more Credentials from store
//
// This function is auto-generated
func DeleteCredential(ctx context.Context, s Credentials, rr ...*systemType.Credential) error {
	return s.DeleteCredential(ctx, rr...)
}

// DeleteCredentialByID deletes one or more Credentials from store
//
// This function is auto-generated
func DeleteCredentialByID(ctx context.Context, s Credentials, id uint64) error {
	return s.DeleteCredentialByID(ctx, id)
}

// TruncateCredentials Deletes all Credentials from store
//
// This function is auto-generated
func TruncateCredentials(ctx context.Context, s Credentials) error {
	return s.TruncateCredentials(ctx)
}

// LookupCredentialByID searches for credentials by ID
//
// It returns credentials even if deleted
//
// This function is auto-generated
func LookupCredentialByID(ctx context.Context, s Credentials, id uint64) (*systemType.Credential, error) {
	return s.LookupCredentialByID(ctx, id)
}

// SearchCredentialsRaw
//
// This function is auto-generated
func SearchCredentialsRaw(ctx context.Context, s Credentials) (systemType.CredentialRawSet, error) {
	return s.SearchCredentialsRaw(ctx)
}

// SearchDalConnections returns all matching DalConnections from store
//
// This function is auto-generated
func SearchDalConnections(ctx context.Context, s DalConnections, f systemType.DalConnectionFilter) (systemType.DalConnectionSet, systemType.DalConnectionFilter, error) {
	return s.SearchDalConnections(ctx, f)
}

// CreateDalConnection creates one or more DalConnections in store
//
// This function is auto-generated
func CreateDalConnection(ctx context.Context, s DalConnections, rr ...*systemType.DalConnection) error {
	return s.CreateDalConnection(ctx, rr...)
}

// UpdateDalConnection updates one or more (existing) DalConnections in store
//
// This function is auto-generated
func UpdateDalConnection(ctx context.Context, s DalConnections, rr ...*systemType.DalConnection) error {
	return s.UpdateDalConnection(ctx, rr...)
}

// UpsertDalConnection creates new or updates existing one or more DalConnections in store
//
// This function is auto-generated
func UpsertDalConnection(ctx context.Context, s DalConnections, rr ...*systemType.DalConnection) error {
	return s.UpsertDalConnection(ctx, rr...)
}

// DeleteDalConnection deletes one or more DalConnections from store
//
// This function is auto-generated
func DeleteDalConnection(ctx context.Context, s DalConnections, rr ...*systemType.DalConnection) error {
	return s.DeleteDalConnection(ctx, rr...)
}

// DeleteDalConnectionByID deletes one or more DalConnections from store
//
// This function is auto-generated
func DeleteDalConnectionByID(ctx context.Context, s DalConnections, id uint64) error {
	return s.DeleteDalConnectionByID(ctx, id)
}

// TruncateDalConnections Deletes all DalConnections from store
//
// This function is auto-generated
func TruncateDalConnections(ctx context.Context, s DalConnections) error {
	return s.TruncateDalConnections(ctx)
}

// LookupDalConnectionByID searches for connection by ID
//
// It returns connection even if deleted or suspended
//
// This function is auto-generated
func LookupDalConnectionByID(ctx context.Context, s DalConnections, id uint64) (*systemType.DalConnection, error) {
	return s.LookupDalConnectionByID(ctx, id)
}

// LookupDalConnectionByHandle searches for connection by handle
//
// It returns only valid connection (not deleted)
//
// This function is auto-generated
func LookupDalConnectionByHandle(ctx context.Context, s DalConnections, handle string) (*systemType.DalConnection, error) {
	return s.LookupDalConnectionByHandle(ctx, handle)
}

// SearchDalSchemaAlterations returns all matching DalSchemaAlterations from store
//
// This function is auto-generated
func SearchDalSchemaAlterations(ctx context.Context, s DalSchemaAlterations, f systemType.DalSchemaAlterationFilter) (systemType.DalSchemaAlterationSet, systemType.DalSchemaAlterationFilter, error) {
	return s.SearchDalSchemaAlterations(ctx, f)
}

// CreateDalSchemaAlteration creates one or more DalSchemaAlterations in store
//
// This function is auto-generated
func CreateDalSchemaAlteration(ctx context.Context, s DalSchemaAlterations, rr ...*systemType.DalSchemaAlteration) error {
	return s.CreateDalSchemaAlteration(ctx, rr...)
}

// UpdateDalSchemaAlteration updates one or more (existing) DalSchemaAlterations in store
//
// This function is auto-generated
func UpdateDalSchemaAlteration(ctx context.Context, s DalSchemaAlterations, rr ...*systemType.DalSchemaAlteration) error {
	return s.UpdateDalSchemaAlteration(ctx, rr...)
}

// UpsertDalSchemaAlteration creates new or updates existing one or more DalSchemaAlterations in store
//
// This function is auto-generated
func UpsertDalSchemaAlteration(ctx context.Context, s DalSchemaAlterations, rr ...*systemType.DalSchemaAlteration) error {
	return s.UpsertDalSchemaAlteration(ctx, rr...)
}

// DeleteDalSchemaAlteration deletes one or more DalSchemaAlterations from store
//
// This function is auto-generated
func DeleteDalSchemaAlteration(ctx context.Context, s DalSchemaAlterations, rr ...*systemType.DalSchemaAlteration) error {
	return s.DeleteDalSchemaAlteration(ctx, rr...)
}

// DeleteDalSchemaAlterationByID deletes one or more DalSchemaAlterations from store
//
// This function is auto-generated
func DeleteDalSchemaAlterationByID(ctx context.Context, s DalSchemaAlterations, id uint64) error {
	return s.DeleteDalSchemaAlterationByID(ctx, id)
}

// TruncateDalSchemaAlterations Deletes all DalSchemaAlterations from store
//
// This function is auto-generated
func TruncateDalSchemaAlterations(ctx context.Context, s DalSchemaAlterations) error {
	return s.TruncateDalSchemaAlterations(ctx)
}

// LookupDalSchemaAlterationByID searches for resource translation by ID
// It also returns deleted resource translations.
//
// This function is auto-generated
func LookupDalSchemaAlterationByID(ctx context.Context, s DalSchemaAlterations, id uint64) (*systemType.DalSchemaAlteration, error) {
	return s.LookupDalSchemaAlterationByID(ctx, id)
}

// SearchDmlConnections returns all matching DmlConnections from store
//
// This function is auto-generated
func SearchDmlConnections(ctx context.Context, s DmlConnections, f systemType.DmlConnectionFilter) (systemType.DmlConnectionSet, systemType.DmlConnectionFilter, error) {
	return s.SearchDmlConnections(ctx, f)
}

// CreateDmlConnection creates one or more DmlConnections in store
//
// This function is auto-generated
func CreateDmlConnection(ctx context.Context, s DmlConnections, rr ...*systemType.DmlConnection) error {
	return s.CreateDmlConnection(ctx, rr...)
}

// UpdateDmlConnection updates one or more (existing) DmlConnections in store
//
// This function is auto-generated
func UpdateDmlConnection(ctx context.Context, s DmlConnections, rr ...*systemType.DmlConnection) error {
	return s.UpdateDmlConnection(ctx, rr...)
}

// UpsertDmlConnection creates new or updates existing one or more DmlConnections in store
//
// This function is auto-generated
func UpsertDmlConnection(ctx context.Context, s DmlConnections, rr ...*systemType.DmlConnection) error {
	return s.UpsertDmlConnection(ctx, rr...)
}

// DeleteDmlConnection deletes one or more DmlConnections from store
//
// This function is auto-generated
func DeleteDmlConnection(ctx context.Context, s DmlConnections, rr ...*systemType.DmlConnection) error {
	return s.DeleteDmlConnection(ctx, rr...)
}

// DeleteDmlConnectionByID deletes one or more DmlConnections from store
//
// This function is auto-generated
func DeleteDmlConnectionByID(ctx context.Context, s DmlConnections, id uint64) error {
	return s.DeleteDmlConnectionByID(ctx, id)
}

// TruncateDmlConnections Deletes all DmlConnections from store
//
// This function is auto-generated
func TruncateDmlConnections(ctx context.Context, s DmlConnections) error {
	return s.TruncateDmlConnections(ctx)
}

// LookupDmlConnectionByID searches for DML connection by ID
//
// This function is auto-generated
func LookupDmlConnectionByID(ctx context.Context, s DmlConnections, id uint64) (*systemType.DmlConnection, error) {
	return s.LookupDmlConnectionByID(ctx, id)
}

// LookupDmlConnectionByHandle searches for DML connection by handle
//
// This function is auto-generated
func LookupDmlConnectionByHandle(ctx context.Context, s DmlConnections, handle string) (*systemType.DmlConnection, error) {
	return s.LookupDmlConnectionByHandle(ctx, handle)
}

// SearchDmlImportRuns returns all matching DmlImportRuns from store
//
// This function is auto-generated
func SearchDmlImportRuns(ctx context.Context, s DmlImportRuns, f systemType.DmlImportRunFilter) (systemType.DmlImportRunSet, systemType.DmlImportRunFilter, error) {
	return s.SearchDmlImportRuns(ctx, f)
}

// CreateDmlImportRun creates one or more DmlImportRuns in store
//
// This function is auto-generated
func CreateDmlImportRun(ctx context.Context, s DmlImportRuns, rr ...*systemType.DmlImportRun) error {
	return s.CreateDmlImportRun(ctx, rr...)
}

// UpdateDmlImportRun updates one or more (existing) DmlImportRuns in store
//
// This function is auto-generated
func UpdateDmlImportRun(ctx context.Context, s DmlImportRuns, rr ...*systemType.DmlImportRun) error {
	return s.UpdateDmlImportRun(ctx, rr...)
}

// UpsertDmlImportRun creates new or updates existing one or more DmlImportRuns in store
//
// This function is auto-generated
func UpsertDmlImportRun(ctx context.Context, s DmlImportRuns, rr ...*systemType.DmlImportRun) error {
	return s.UpsertDmlImportRun(ctx, rr...)
}

// DeleteDmlImportRun deletes one or more DmlImportRuns from store
//
// This function is auto-generated
func DeleteDmlImportRun(ctx context.Context, s DmlImportRuns, rr ...*systemType.DmlImportRun) error {
	return s.DeleteDmlImportRun(ctx, rr...)
}

// DeleteDmlImportRunByID deletes one or more DmlImportRuns from store
//
// This function is auto-generated
func DeleteDmlImportRunByID(ctx context.Context, s DmlImportRuns, id uint64) error {
	return s.DeleteDmlImportRunByID(ctx, id)
}

// TruncateDmlImportRuns Deletes all DmlImportRuns from store
//
// This function is auto-generated
func TruncateDmlImportRuns(ctx context.Context, s DmlImportRuns) error {
	return s.TruncateDmlImportRuns(ctx)
}

// LookupDmlImportRunByID searches for DML import run by ID
//
// This function is auto-generated
func LookupDmlImportRunByID(ctx context.Context, s DmlImportRuns, id uint64) (*systemType.DmlImportRun, error) {
	return s.LookupDmlImportRunByID(ctx, id)
}

// LookupDmlImportRunByMappingID searches for DML import runs by mapping ID
//
// This function is auto-generated
func LookupDmlImportRunByMappingID(ctx context.Context, s DmlImportRuns, mappingID uint64) (*systemType.DmlImportRun, error) {
	return s.LookupDmlImportRunByMappingID(ctx, mappingID)
}

// SearchDmlMappings returns all matching DmlMappings from store
//
// This function is auto-generated
func SearchDmlMappings(ctx context.Context, s DmlMappings, f systemType.DmlMappingFilter) (systemType.DmlMappingSet, systemType.DmlMappingFilter, error) {
	return s.SearchDmlMappings(ctx, f)
}

// CreateDmlMapping creates one or more DmlMappings in store
//
// This function is auto-generated
func CreateDmlMapping(ctx context.Context, s DmlMappings, rr ...*systemType.DmlMapping) error {
	return s.CreateDmlMapping(ctx, rr...)
}

// UpdateDmlMapping updates one or more (existing) DmlMappings in store
//
// This function is auto-generated
func UpdateDmlMapping(ctx context.Context, s DmlMappings, rr ...*systemType.DmlMapping) error {
	return s.UpdateDmlMapping(ctx, rr...)
}

// UpsertDmlMapping creates new or updates existing one or more DmlMappings in store
//
// This function is auto-generated
func UpsertDmlMapping(ctx context.Context, s DmlMappings, rr ...*systemType.DmlMapping) error {
	return s.UpsertDmlMapping(ctx, rr...)
}

// DeleteDmlMapping deletes one or more DmlMappings from store
//
// This function is auto-generated
func DeleteDmlMapping(ctx context.Context, s DmlMappings, rr ...*systemType.DmlMapping) error {
	return s.DeleteDmlMapping(ctx, rr...)
}

// DeleteDmlMappingByID deletes one or more DmlMappings from store
//
// This function is auto-generated
func DeleteDmlMappingByID(ctx context.Context, s DmlMappings, id uint64) error {
	return s.DeleteDmlMappingByID(ctx, id)
}

// TruncateDmlMappings Deletes all DmlMappings from store
//
// This function is auto-generated
func TruncateDmlMappings(ctx context.Context, s DmlMappings) error {
	return s.TruncateDmlMappings(ctx)
}

// LookupDmlMappingByID searches for DML mapping by ID
//
// This function is auto-generated
func LookupDmlMappingByID(ctx context.Context, s DmlMappings, id uint64) (*systemType.DmlMapping, error) {
	return s.LookupDmlMappingByID(ctx, id)
}

// LookupDmlMappingByConnectionIDSourceIdent searches for DML mapping by connection and source table
//
// This function is auto-generated
func LookupDmlMappingByConnectionIDSourceIdent(ctx context.Context, s DmlMappings, connectionID uint64, sourceIdent string) (*systemType.DmlMapping, error) {
	return s.LookupDmlMappingByConnectionIDSourceIdent(ctx, connectionID, sourceIdent)
}

// SearchFederationExposedModules returns all matching FederationExposedModules from store
//
// This function is auto-generated
func SearchFederationExposedModules(ctx context.Context, s FederationExposedModules, f federationType.ExposedModuleFilter) (federationType.ExposedModuleSet, federationType.ExposedModuleFilter, error) {
	return s.SearchFederationExposedModules(ctx, f)
}

// CreateFederationExposedModule creates one or more FederationExposedModules in store
//
// This function is auto-generated
func CreateFederationExposedModule(ctx context.Context, s FederationExposedModules, rr ...*federationType.ExposedModule) error {
	return s.CreateFederationExposedModule(ctx, rr...)
}

// UpdateFederationExposedModule updates one or more (existing) FederationExposedModules in store
//
// This function is auto-generated
func UpdateFederationExposedModule(ctx context.Context, s FederationExposedModules, rr ...*federationType.ExposedModule) error {
	return s.UpdateFederationExposedModule(ctx, rr...)
}

// UpsertFederationExposedModule creates new or updates existing one or more FederationExposedModules in store
//
// This function is auto-generated
func UpsertFederationExposedModule(ctx context.Context, s FederationExposedModules, rr ...*federationType.ExposedModule) error {
	return s.UpsertFederationExposedModule(ctx, rr...)
}

// DeleteFederationExposedModule deletes one or more FederationExposedModules from store
//
// This function is auto-generated
func DeleteFederationExposedModule(ctx context.Context, s FederationExposedModules, rr ...*federationType.ExposedModule) error {
	return s.DeleteFederationExposedModule(ctx, rr...)
}

// DeleteFederationExposedModuleByID deletes one or more FederationExposedModules from store
//
// This function is auto-generated
func DeleteFederationExposedModuleByID(ctx context.Context, s FederationExposedModules, id uint64) error {
	return s.DeleteFederationExposedModuleByID(ctx, id)
}

// TruncateFederationExposedModules Deletes all FederationExposedModules from store
//
// This function is auto-generated
func TruncateFederationExposedModules(ctx context.Context, s FederationExposedModules) error {
	return s.TruncateFederationExposedModules(ctx)
}

// LookupFederationExposedModuleByID searches for federation module by ID
//
// It returns federation module
//
// This function is auto-generated
func LookupFederationExposedModuleByID(ctx context.Context, s FederationExposedModules, id uint64) (*federationType.ExposedModule, error) {
	return s.LookupFederationExposedModuleByID(ctx, id)
}

// SearchFederationModuleMappings returns all matching FederationModuleMappings from store
//
// This function is auto-generated
func SearchFederationModuleMappings(ctx context.Context, s FederationModuleMappings, f federationType.ModuleMappingFilter) (federationType.ModuleMappingSet, federationType.ModuleMappingFilter, error) {
	return s.SearchFederationModuleMappings(ctx, f)
}

// CreateFederationModuleMapping creates one or more FederationModuleMappings in store
//
// This function is auto-generated
func CreateFederationModuleMapping(ctx context.Context, s FederationModuleMappings, rr ...*federationType.ModuleMapping) error {
	return s.CreateFederationModuleMapping(ctx, rr...)
}

// UpdateFederationModuleMapping updates one or more (existing) FederationModuleMappings in store
//
// This function is auto-generated
func UpdateFederationModuleMapping(ctx context.Context, s FederationModuleMappings, rr ...*federationType.ModuleMapping) error {
	return s.UpdateFederationModuleMapping(ctx, rr...)
}

// UpsertFederationModuleMapping creates new or updates existing one or more FederationModuleMappings in store
//
// This function is auto-generated
func UpsertFederationModuleMapping(ctx context.Context, s FederationModuleMappings, rr ...*federationType.ModuleMapping) error {
	return s.UpsertFederationModuleMapping(ctx, rr...)
}

// DeleteFederationModuleMapping deletes one or more FederationModuleMappings from store
//
// This function is auto-generated
func DeleteFederationModuleMapping(ctx context.Context, s FederationModuleMappings, rr ...*federationType.ModuleMapping) error {
	return s.DeleteFederationModuleMapping(ctx, rr...)
}

// DeleteFederationModuleMappingByID deletes one or more FederationModuleMappings from store
//
// This function is auto-generated
func DeleteFederationModuleMappingByFederationModuleID(ctx context.Context, s FederationModuleMappings, federationModuleID uint64) error {
	return s.DeleteFederationModuleMappingByFederationModuleID(ctx, federationModuleID)
}

// TruncateFederationModuleMappings Deletes all FederationModuleMappings from store
//
// This function is auto-generated
func TruncateFederationModuleMappings(ctx context.Context, s FederationModuleMappings) error {
	return s.TruncateFederationModuleMappings(ctx)
}

// LookupFederationModuleMappingByFederationModuleIDComposeModuleIDComposeNamespaceID searches for module mapping by federation module id and compose module id
//
// It returns module mapping
//
// This function is auto-generated
func LookupFederationModuleMappingByFederationModuleIDComposeModuleIDComposeNamespaceID(ctx context.Context, s FederationModuleMappings, federationModuleID uint64, composeModuleID uint64, composeNamespaceID uint64) (*federationType.ModuleMapping, error) {
	return s.LookupFederationModuleMappingByFederationModuleIDComposeModuleIDComposeNamespaceID(ctx, federationModuleID, composeModuleID, composeNamespaceID)
}

// LookupFederationModuleMappingByFederationModuleID searches for module mapping by federation module id
//
// It returns module mapping
//
// This function is auto-generated
func LookupFederationModuleMappingByFederationModuleID(ctx context.Context, s FederationModuleMappings, federationModuleID uint64) (*federationType.ModuleMapping, error) {
	return s.LookupFederationModuleMappingByFederationModuleID(ctx, federationModuleID)
}

// SearchFederationNodes returns all matching FederationNodes from store
//
// This function is auto-generated
func SearchFederationNodes(ctx context.Context, s FederationNodes, f federationType.NodeFilter) (federationType.NodeSet, federationType.NodeFilter, error) {
	return s.SearchFederationNodes(ctx, f)
}

// CreateFederationNode creates one or more FederationNodes in store
//
// This function is auto-generated
func CreateFederationNode(ctx context.Context, s FederationNodes, rr ...*federationType.Node) error {
	return s.CreateFederationNode(ctx, rr...)
}

// UpdateFederationNode updates one or more (existing) FederationNodes in store
//
// This function is auto-generated
func UpdateFederationNode(ctx context.Context, s FederationNodes, rr ...*federationType.Node) error {
	return s.UpdateFederationNode(ctx, rr...)
}

// UpsertFederationNode creates new or updates existing one or more FederationNodes in store
//
// This function is auto-generated
func UpsertFederationNode(ctx context.Context, s FederationNodes, rr ...*federationType.Node) error {
	return s.UpsertFederationNode(ctx, rr...)
}

// DeleteFederationNode deletes one or more FederationNodes from store
//
// This function is auto-generated
func DeleteFederationNode(ctx context.Context, s FederationNodes, rr ...*federationType.Node) error {
	return s.DeleteFederationNode(ctx, rr...)
}

// DeleteFederationNodeByID deletes one or more FederationNodes from store
//
// This function is auto-generated
func DeleteFederationNodeByID(ctx context.Context, s FederationNodes, id uint64) error {
	return s.DeleteFederationNodeByID(ctx, id)
}

// TruncateFederationNodes Deletes all FederationNodes from store
//
// This function is auto-generated
func TruncateFederationNodes(ctx context.Context, s FederationNodes) error {
	return s.TruncateFederationNodes(ctx)
}

// LookupFederationNodeByID searches for federation node by ID
//
// It returns federation node
//
// This function is auto-generated
func LookupFederationNodeByID(ctx context.Context, s FederationNodes, id uint64) (*federationType.Node, error) {
	return s.LookupFederationNodeByID(ctx, id)
}

// LookupFederationNodeByBaseURLSharedNodeID searches for node by shared-node-id and base-url
//
// This function is auto-generated
func LookupFederationNodeByBaseURLSharedNodeID(ctx context.Context, s FederationNodes, baseURL string, sharedNodeID uint64) (*federationType.Node, error) {
	return s.LookupFederationNodeByBaseURLSharedNodeID(ctx, baseURL, sharedNodeID)
}

// LookupFederationNodeBySharedNodeID searches for node by shared-node-id
//
// This function is auto-generated
func LookupFederationNodeBySharedNodeID(ctx context.Context, s FederationNodes, sharedNodeID uint64) (*federationType.Node, error) {
	return s.LookupFederationNodeBySharedNodeID(ctx, sharedNodeID)
}

// SearchFederationNodeSyncs returns all matching FederationNodeSyncs from store
//
// This function is auto-generated
func SearchFederationNodeSyncs(ctx context.Context, s FederationNodeSyncs, f federationType.NodeSyncFilter) (federationType.NodeSyncSet, federationType.NodeSyncFilter, error) {
	return s.SearchFederationNodeSyncs(ctx, f)
}

// CreateFederationNodeSync creates one or more FederationNodeSyncs in store
//
// This function is auto-generated
func CreateFederationNodeSync(ctx context.Context, s FederationNodeSyncs, rr ...*federationType.NodeSync) error {
	return s.CreateFederationNodeSync(ctx, rr...)
}

// UpdateFederationNodeSync updates one or more (existing) FederationNodeSyncs in store
//
// This function is auto-generated
func UpdateFederationNodeSync(ctx context.Context, s FederationNodeSyncs, rr ...*federationType.NodeSync) error {
	return s.UpdateFederationNodeSync(ctx, rr...)
}

// UpsertFederationNodeSync creates new or updates existing one or more FederationNodeSyncs in store
//
// This function is auto-generated
func UpsertFederationNodeSync(ctx context.Context, s FederationNodeSyncs, rr ...*federationType.NodeSync) error {
	return s.UpsertFederationNodeSync(ctx, rr...)
}

// DeleteFederationNodeSync deletes one or more FederationNodeSyncs from store
//
// This function is auto-generated
func DeleteFederationNodeSync(ctx context.Context, s FederationNodeSyncs, rr ...*federationType.NodeSync) error {
	return s.DeleteFederationNodeSync(ctx, rr...)
}

// TruncateFederationNodeSyncs Deletes all FederationNodeSyncs from store
//
// This function is auto-generated
func TruncateFederationNodeSyncs(ctx context.Context, s FederationNodeSyncs) error {
	return s.TruncateFederationNodeSyncs(ctx)
}

// LookupFederationNodeSyncByNodeID searches for sync activity by node ID
//
// It returns sync activity
//
// This function is auto-generated
func LookupFederationNodeSyncByNodeID(ctx context.Context, s FederationNodeSyncs, nodeID uint64) (*federationType.NodeSync, error) {
	return s.LookupFederationNodeSyncByNodeID(ctx, nodeID)
}

// LookupFederationNodeSyncByNodeIDModuleIDSyncTypeSyncStatus searches for activity by node, type and status
//
// It returns sync activity
//
// This function is auto-generated
func LookupFederationNodeSyncByNodeIDModuleIDSyncTypeSyncStatus(ctx context.Context, s FederationNodeSyncs, nodeID uint64, moduleID uint64, syncType string, syncStatus string) (*federationType.NodeSync, error) {
	return s.LookupFederationNodeSyncByNodeIDModuleIDSyncTypeSyncStatus(ctx, nodeID, moduleID, syncType, syncStatus)
}

// SearchFederationSharedModules returns all matching FederationSharedModules from store
//
// This function is auto-generated
func SearchFederationSharedModules(ctx context.Context, s FederationSharedModules, f federationType.SharedModuleFilter) (federationType.SharedModuleSet, federationType.SharedModuleFilter, error) {
	return s.SearchFederationSharedModules(ctx, f)
}

// CreateFederationSharedModule creates one or more FederationSharedModules in store
//
// This function is auto-generated
func CreateFederationSharedModule(ctx context.Context, s FederationSharedModules, rr ...*federationType.SharedModule) error {
	return s.CreateFederationSharedModule(ctx, rr...)
}

// UpdateFederationSharedModule updates one or more (existing) FederationSharedModules in store
//
// This function is auto-generated
func UpdateFederationSharedModule(ctx context.Context, s FederationSharedModules, rr ...*federationType.SharedModule) error {
	return s.UpdateFederationSharedModule(ctx, rr...)
}

// UpsertFederationSharedModule creates new or updates existing one or more FederationSharedModules in store
//
// This function is auto-generated
func UpsertFederationSharedModule(ctx context.Context, s FederationSharedModules, rr ...*federationType.SharedModule) error {
	return s.UpsertFederationSharedModule(ctx, rr...)
}

// DeleteFederationSharedModule deletes one or more FederationSharedModules from store
//
// This function is auto-generated
func DeleteFederationSharedModule(ctx context.Context, s FederationSharedModules, rr ...*federationType.SharedModule) error {
	return s.DeleteFederationSharedModule(ctx, rr...)
}

// DeleteFederationSharedModuleByID deletes one or more FederationSharedModules from store
//
// This function is auto-generated
func DeleteFederationSharedModuleByID(ctx context.Context, s FederationSharedModules, id uint64) error {
	return s.DeleteFederationSharedModuleByID(ctx, id)
}

// TruncateFederationSharedModules Deletes all FederationSharedModules from store
//
// This function is auto-generated
func TruncateFederationSharedModules(ctx context.Context, s FederationSharedModules) error {
	return s.TruncateFederationSharedModules(ctx)
}

// LookupFederationSharedModuleByID searches for shared federation module by ID
//
// It returns shared federation module
//
// This function is auto-generated
func LookupFederationSharedModuleByID(ctx context.Context, s FederationSharedModules, id uint64) (*federationType.SharedModule, error) {
	return s.LookupFederationSharedModuleByID(ctx, id)
}

// SearchFlags returns all matching Flags from store
//
// This function is auto-generated
func SearchFlags(ctx context.Context, s Flags, f flagType.FlagFilter) (flagType.FlagSet, flagType.FlagFilter, error) {
	return s.SearchFlags(ctx, f)
}

// CreateFlag creates one or more Flags in store
//
// This function is auto-generated
func CreateFlag(ctx context.Context, s Flags, rr ...*flagType.Flag) error {
	return s.CreateFlag(ctx, rr...)
}

// UpdateFlag updates one or more (existing) Flags in store
//
// This function is auto-generated
func UpdateFlag(ctx context.Context, s Flags, rr ...*flagType.Flag) error {
	return s.UpdateFlag(ctx, rr...)
}

// UpsertFlag creates new or updates existing one or more Flags in store
//
// This function is auto-generated
func UpsertFlag(ctx context.Context, s Flags, rr ...*flagType.Flag) error {
	return s.UpsertFlag(ctx, rr...)
}

// DeleteFlag deletes one or more Flags from store
//
// This function is auto-generated
func DeleteFlag(ctx context.Context, s Flags, rr ...*flagType.Flag) error {
	return s.DeleteFlag(ctx, rr...)
}

// DeleteFlagByID deletes one or more Flags from store
//
// This function is auto-generated
func DeleteFlagByKindResourceIDOwnedByName(ctx context.Context, s Flags, kind string, resourceID uint64, ownedBy uint64, name string) error {
	return s.DeleteFlagByKindResourceIDOwnedByName(ctx, kind, resourceID, ownedBy, name)
}

// TruncateFlags Deletes all Flags from store
//
// This function is auto-generated
func TruncateFlags(ctx context.Context, s Flags) error {
	return s.TruncateFlags(ctx)
}

// LookupFlagByKindResourceIDOwnedByName searches for flag by kind, resource ID, owner and name
//
// This function is auto-generated
func LookupFlagByKindResourceIDOwnedByName(ctx context.Context, s Flags, kind string, resourceID uint64, ownedBy uint64, name string) (*flagType.Flag, error) {
	return s.LookupFlagByKindResourceIDOwnedByName(ctx, kind, resourceID, ownedBy, name)
}

// SearchKnowledgeBases returns all matching KnowledgeBases from store
//
// This function is auto-generated
func SearchKnowledgeBases(ctx context.Context, s KnowledgeBases, f systemType.KnowledgeBaseFilter) (systemType.KnowledgeBaseSet, systemType.KnowledgeBaseFilter, error) {
	return s.SearchKnowledgeBases(ctx, f)
}

// CreateKnowledgeBase creates one or more KnowledgeBases in store
//
// This function is auto-generated
func CreateKnowledgeBase(ctx context.Context, s KnowledgeBases, rr ...*systemType.KnowledgeBase) error {
	return s.CreateKnowledgeBase(ctx, rr...)
}

// UpdateKnowledgeBase updates one or more (existing) KnowledgeBases in store
//
// This function is auto-generated
func UpdateKnowledgeBase(ctx context.Context, s KnowledgeBases, rr ...*systemType.KnowledgeBase) error {
	return s.UpdateKnowledgeBase(ctx, rr...)
}

// UpsertKnowledgeBase creates new or updates existing one or more KnowledgeBases in store
//
// This function is auto-generated
func UpsertKnowledgeBase(ctx context.Context, s KnowledgeBases, rr ...*systemType.KnowledgeBase) error {
	return s.UpsertKnowledgeBase(ctx, rr...)
}

// DeleteKnowledgeBase deletes one or more KnowledgeBases from store
//
// This function is auto-generated
func DeleteKnowledgeBase(ctx context.Context, s KnowledgeBases, rr ...*systemType.KnowledgeBase) error {
	return s.DeleteKnowledgeBase(ctx, rr...)
}

// DeleteKnowledgeBaseByID deletes one or more KnowledgeBases from store
//
// This function is auto-generated
func DeleteKnowledgeBaseByID(ctx context.Context, s KnowledgeBases, id uint64) error {
	return s.DeleteKnowledgeBaseByID(ctx, id)
}

// TruncateKnowledgeBases Deletes all KnowledgeBases from store
//
// This function is auto-generated
func TruncateKnowledgeBases(ctx context.Context, s KnowledgeBases) error {
	return s.TruncateKnowledgeBases(ctx)
}

// LookupKnowledgeBaseByID searches for knowledge base by ID
//
// It also returns deleted knowledge bases.
//
// This function is auto-generated
func LookupKnowledgeBaseByID(ctx context.Context, s KnowledgeBases, id uint64) (*systemType.KnowledgeBase, error) {
	return s.LookupKnowledgeBaseByID(ctx, id)
}

// LookupKnowledgeBaseByProjectIDHandle searches for knowledge base by project and handle
//
// It returns only valid knowledge bases (not deleted)
//
// This function is auto-generated
func LookupKnowledgeBaseByProjectIDHandle(ctx context.Context, s KnowledgeBases, projectID uint64, handle string) (*systemType.KnowledgeBase, error) {
	return s.LookupKnowledgeBaseByProjectIDHandle(ctx, projectID, handle)
}

// SearchKnowledgePassages returns all matching KnowledgePassages from store
//
// This function is auto-generated
func SearchKnowledgePassages(ctx context.Context, s KnowledgePassages, f systemType.KnowledgePassageFilter) (systemType.KnowledgePassageSet, systemType.KnowledgePassageFilter, error) {
	return s.SearchKnowledgePassages(ctx, f)
}

// CreateKnowledgePassage creates one or more KnowledgePassages in store
//
// This function is auto-generated
func CreateKnowledgePassage(ctx context.Context, s KnowledgePassages, rr ...*systemType.KnowledgePassage) error {
	return s.CreateKnowledgePassage(ctx, rr...)
}

// UpdateKnowledgePassage updates one or more (existing) KnowledgePassages in store
//
// This function is auto-generated
func UpdateKnowledgePassage(ctx context.Context, s KnowledgePassages, rr ...*systemType.KnowledgePassage) error {
	return s.UpdateKnowledgePassage(ctx, rr...)
}

// UpsertKnowledgePassage creates new or updates existing one or more KnowledgePassages in store
//
// This function is auto-generated
func UpsertKnowledgePassage(ctx context.Context, s KnowledgePassages, rr ...*systemType.KnowledgePassage) error {
	return s.UpsertKnowledgePassage(ctx, rr...)
}

// DeleteKnowledgePassage deletes one or more KnowledgePassages from store
//
// This function is auto-generated
func DeleteKnowledgePassage(ctx context.Context, s KnowledgePassages, rr ...*systemType.KnowledgePassage) error {
	return s.DeleteKnowledgePassage(ctx, rr...)
}

// DeleteKnowledgePassageByID deletes one or more KnowledgePassages from store
//
// This function is auto-generated
func DeleteKnowledgePassageByID(ctx context.Context, s KnowledgePassages, id uint64) error {
	return s.DeleteKnowledgePassageByID(ctx, id)
}

// TruncateKnowledgePassages Deletes all KnowledgePassages from store
//
// This function is auto-generated
func TruncateKnowledgePassages(ctx context.Context, s KnowledgePassages) error {
	return s.TruncateKnowledgePassages(ctx)
}

// LookupKnowledgePassageByID searches for a knowledge passage by ID
//
// This function is auto-generated
func LookupKnowledgePassageByID(ctx context.Context, s KnowledgePassages, id uint64) (*systemType.KnowledgePassage, error) {
	return s.LookupKnowledgePassageByID(ctx, id)
}

// SearchKnowledgeSources returns all matching KnowledgeSources from store
//
// This function is auto-generated
func SearchKnowledgeSources(ctx context.Context, s KnowledgeSources, f systemType.KnowledgeSourceFilter) (systemType.KnowledgeSourceSet, systemType.KnowledgeSourceFilter, error) {
	return s.SearchKnowledgeSources(ctx, f)
}

// CreateKnowledgeSource creates one or more KnowledgeSources in store
//
// This function is auto-generated
func CreateKnowledgeSource(ctx context.Context, s KnowledgeSources, rr ...*systemType.KnowledgeSource) error {
	return s.CreateKnowledgeSource(ctx, rr...)
}

// UpdateKnowledgeSource updates one or more (existing) KnowledgeSources in store
//
// This function is auto-generated
func UpdateKnowledgeSource(ctx context.Context, s KnowledgeSources, rr ...*systemType.KnowledgeSource) error {
	return s.UpdateKnowledgeSource(ctx, rr...)
}

// UpsertKnowledgeSource creates new or updates existing one or more KnowledgeSources in store
//
// This function is auto-generated
func UpsertKnowledgeSource(ctx context.Context, s KnowledgeSources, rr ...*systemType.KnowledgeSource) error {
	return s.UpsertKnowledgeSource(ctx, rr...)
}

// DeleteKnowledgeSource deletes one or more KnowledgeSources from store
//
// This function is auto-generated
func DeleteKnowledgeSource(ctx context.Context, s KnowledgeSources, rr ...*systemType.KnowledgeSource) error {
	return s.DeleteKnowledgeSource(ctx, rr...)
}

// DeleteKnowledgeSourceByID deletes one or more KnowledgeSources from store
//
// This function is auto-generated
func DeleteKnowledgeSourceByID(ctx context.Context, s KnowledgeSources, id uint64) error {
	return s.DeleteKnowledgeSourceByID(ctx, id)
}

// TruncateKnowledgeSources Deletes all KnowledgeSources from store
//
// This function is auto-generated
func TruncateKnowledgeSources(ctx context.Context, s KnowledgeSources) error {
	return s.TruncateKnowledgeSources(ctx)
}

// LookupKnowledgeSourceByID searches for a knowledge source by ID
//
// This function is auto-generated
func LookupKnowledgeSourceByID(ctx context.Context, s KnowledgeSources, id uint64) (*systemType.KnowledgeSource, error) {
	return s.LookupKnowledgeSourceByID(ctx, id)
}

// SearchLabels returns all matching Labels from store
//
// This function is auto-generated
func SearchLabels(ctx context.Context, s Labels, f labelsType.LabelFilter) (labelsType.LabelSet, labelsType.LabelFilter, error) {
	return s.SearchLabels(ctx, f)
}

// CreateLabel creates one or more Labels in store
//
// This function is auto-generated
func CreateLabel(ctx context.Context, s Labels, rr ...*labelsType.Label) error {
	return s.CreateLabel(ctx, rr...)
}

// UpdateLabel updates one or more (existing) Labels in store
//
// This function is auto-generated
func UpdateLabel(ctx context.Context, s Labels, rr ...*labelsType.Label) error {
	return s.UpdateLabel(ctx, rr...)
}

// UpsertLabel creates new or updates existing one or more Labels in store
//
// This function is auto-generated
func UpsertLabel(ctx context.Context, s Labels, rr ...*labelsType.Label) error {
	return s.UpsertLabel(ctx, rr...)
}

// DeleteLabel deletes one or more Labels from store
//
// This function is auto-generated
func DeleteLabel(ctx context.Context, s Labels, rr ...*labelsType.Label) error {
	return s.DeleteLabel(ctx, rr...)
}

// DeleteLabelByID deletes one or more Labels from store
//
// This function is auto-generated
func DeleteLabelByKindResourceIDName(ctx context.Context, s Labels, kind string, resourceID uint64, name string) error {
	return s.DeleteLabelByKindResourceIDName(ctx, kind, resourceID, name)
}

// TruncateLabels Deletes all Labels from store
//
// This function is auto-generated
func TruncateLabels(ctx context.Context, s Labels) error {
	return s.TruncateLabels(ctx)
}

// LookupLabelByKindResourceIDName searches for label by kind, resource ID and name
//
// This function is auto-generated
func LookupLabelByKindResourceIDName(ctx context.Context, s Labels, kind string, resourceID uint64, name string) (*labelsType.Label, error) {
	return s.LookupLabelByKindResourceIDName(ctx, kind, resourceID, name)
}

// DeleteExtraLabels
//
// This function is auto-generated
func DeleteExtraLabels(ctx context.Context, s Labels, kind string, resourceId uint64, name ...string) error {
	return s.DeleteExtraLabels(ctx, kind, resourceId, name...)
}

// SearchLabelDefinitions returns all matching LabelDefinitions from store
//
// This function is auto-generated
func SearchLabelDefinitions(ctx context.Context, s LabelDefinitions, f systemType.LabelDefinitionFilter) (systemType.LabelDefinitionSet, systemType.LabelDefinitionFilter, error) {
	return s.SearchLabelDefinitions(ctx, f)
}

// CreateLabelDefinition creates one or more LabelDefinitions in store
//
// This function is auto-generated
func CreateLabelDefinition(ctx context.Context, s LabelDefinitions, rr ...*systemType.LabelDefinition) error {
	return s.CreateLabelDefinition(ctx, rr...)
}

// UpdateLabelDefinition updates one or more (existing) LabelDefinitions in store
//
// This function is auto-generated
func UpdateLabelDefinition(ctx context.Context, s LabelDefinitions, rr ...*systemType.LabelDefinition) error {
	return s.UpdateLabelDefinition(ctx, rr...)
}

// UpsertLabelDefinition creates new or updates existing one or more LabelDefinitions in store
//
// This function is auto-generated
func UpsertLabelDefinition(ctx context.Context, s LabelDefinitions, rr ...*systemType.LabelDefinition) error {
	return s.UpsertLabelDefinition(ctx, rr...)
}

// DeleteLabelDefinition deletes one or more LabelDefinitions from store
//
// This function is auto-generated
func DeleteLabelDefinition(ctx context.Context, s LabelDefinitions, rr ...*systemType.LabelDefinition) error {
	return s.DeleteLabelDefinition(ctx, rr...)
}

// DeleteLabelDefinitionByID deletes one or more LabelDefinitions from store
//
// This function is auto-generated
func DeleteLabelDefinitionByID(ctx context.Context, s LabelDefinitions, id uint64) error {
	return s.DeleteLabelDefinitionByID(ctx, id)
}

// TruncateLabelDefinitions Deletes all LabelDefinitions from store
//
// This function is auto-generated
func TruncateLabelDefinitions(ctx context.Context, s LabelDefinitions) error {
	return s.TruncateLabelDefinitions(ctx)
}

// LookupLabelDefinitionByID searches for label definition by ID
//
// It also returns deleted label definitions.
//
// This function is auto-generated
func LookupLabelDefinitionByID(ctx context.Context, s LabelDefinitions, id uint64) (*systemType.LabelDefinition, error) {
	return s.LookupLabelDefinitionByID(ctx, id)
}

// SearchLlmProviders returns all matching LlmProviders from store
//
// This function is auto-generated
func SearchLlmProviders(ctx context.Context, s LlmProviders, f systemType.LlmProviderFilter) (systemType.LlmProviderSet, systemType.LlmProviderFilter, error) {
	return s.SearchLlmProviders(ctx, f)
}

// CreateLlmProvider creates one or more LlmProviders in store
//
// This function is auto-generated
func CreateLlmProvider(ctx context.Context, s LlmProviders, rr ...*systemType.LlmProvider) error {
	return s.CreateLlmProvider(ctx, rr...)
}

// UpdateLlmProvider updates one or more (existing) LlmProviders in store
//
// This function is auto-generated
func UpdateLlmProvider(ctx context.Context, s LlmProviders, rr ...*systemType.LlmProvider) error {
	return s.UpdateLlmProvider(ctx, rr...)
}

// UpsertLlmProvider creates new or updates existing one or more LlmProviders in store
//
// This function is auto-generated
func UpsertLlmProvider(ctx context.Context, s LlmProviders, rr ...*systemType.LlmProvider) error {
	return s.UpsertLlmProvider(ctx, rr...)
}

// DeleteLlmProvider deletes one or more LlmProviders from store
//
// This function is auto-generated
func DeleteLlmProvider(ctx context.Context, s LlmProviders, rr ...*systemType.LlmProvider) error {
	return s.DeleteLlmProvider(ctx, rr...)
}

// DeleteLlmProviderByID deletes one or more LlmProviders from store
//
// This function is auto-generated
func DeleteLlmProviderByID(ctx context.Context, s LlmProviders, id uint64) error {
	return s.DeleteLlmProviderByID(ctx, id)
}

// TruncateLlmProviders Deletes all LlmProviders from store
//
// This function is auto-generated
func TruncateLlmProviders(ctx context.Context, s LlmProviders) error {
	return s.TruncateLlmProviders(ctx)
}

// LookupLlmProviderByID searches for LLM provider by ID
//
// It returns LLM provider even if deleted
//
// This function is auto-generated
func LookupLlmProviderByID(ctx context.Context, s LlmProviders, id uint64) (*systemType.LlmProvider, error) {
	return s.LookupLlmProviderByID(ctx, id)
}

// LookupLlmProviderByHandle searches for LLM provider by handle
//
// It returns only valid LLM provider (not deleted)
//
// This function is auto-generated
func LookupLlmProviderByHandle(ctx context.Context, s LlmProviders, handle string) (*systemType.LlmProvider, error) {
	return s.LookupLlmProviderByHandle(ctx, handle)
}

// SearchLlmUsages returns all matching LlmUsages from store
//
// This function is auto-generated
func SearchLlmUsages(ctx context.Context, s LlmUsages, f systemType.LlmUsageFilter) (systemType.LlmUsageSet, systemType.LlmUsageFilter, error) {
	return s.SearchLlmUsages(ctx, f)
}

// CreateLlmUsage creates one or more LlmUsages in store
//
// This function is auto-generated
func CreateLlmUsage(ctx context.Context, s LlmUsages, rr ...*systemType.LlmUsage) error {
	return s.CreateLlmUsage(ctx, rr...)
}

// UpdateLlmUsage updates one or more (existing) LlmUsages in store
//
// This function is auto-generated
func UpdateLlmUsage(ctx context.Context, s LlmUsages, rr ...*systemType.LlmUsage) error {
	return s.UpdateLlmUsage(ctx, rr...)
}

// UpsertLlmUsage creates new or updates existing one or more LlmUsages in store
//
// This function is auto-generated
func UpsertLlmUsage(ctx context.Context, s LlmUsages, rr ...*systemType.LlmUsage) error {
	return s.UpsertLlmUsage(ctx, rr...)
}

// DeleteLlmUsage deletes one or more LlmUsages from store
//
// This function is auto-generated
func DeleteLlmUsage(ctx context.Context, s LlmUsages, rr ...*systemType.LlmUsage) error {
	return s.DeleteLlmUsage(ctx, rr...)
}

// DeleteLlmUsageByID deletes one or more LlmUsages from store
//
// This function is auto-generated
func DeleteLlmUsageByID(ctx context.Context, s LlmUsages, id uint64) error {
	return s.DeleteLlmUsageByID(ctx, id)
}

// TruncateLlmUsages Deletes all LlmUsages from store
//
// This function is auto-generated
func TruncateLlmUsages(ctx context.Context, s LlmUsages) error {
	return s.TruncateLlmUsages(ctx)
}

// LookupLlmUsageByID searches for a model call by ID
//
// This function is auto-generated
func LookupLlmUsageByID(ctx context.Context, s LlmUsages, id uint64) (*systemType.LlmUsage, error) {
	return s.LookupLlmUsageByID(ctx, id)
}

// SumLlmUsage
//
// This function is auto-generated
func SumLlmUsage(ctx context.Context, s LlmUsages, f systemType.LlmUsageSumFilter) ([]systemType.LlmUsageSum, error) {
	return s.SumLlmUsage(ctx, f)
}

// SearchMcpSessions returns all matching McpSessions from store
//
// This function is auto-generated
func SearchMcpSessions(ctx context.Context, s McpSessions, f systemType.McpSessionFilter) (systemType.McpSessionSet, systemType.McpSessionFilter, error) {
	return s.SearchMcpSessions(ctx, f)
}

// CreateMcpSession creates one or more McpSessions in store
//
// This function is auto-generated
func CreateMcpSession(ctx context.Context, s McpSessions, rr ...*systemType.McpSession) error {
	return s.CreateMcpSession(ctx, rr...)
}

// UpdateMcpSession updates one or more (existing) McpSessions in store
//
// This function is auto-generated
func UpdateMcpSession(ctx context.Context, s McpSessions, rr ...*systemType.McpSession) error {
	return s.UpdateMcpSession(ctx, rr...)
}

// UpsertMcpSession creates new or updates existing one or more McpSessions in store
//
// This function is auto-generated
func UpsertMcpSession(ctx context.Context, s McpSessions, rr ...*systemType.McpSession) error {
	return s.UpsertMcpSession(ctx, rr...)
}

// DeleteMcpSession deletes one or more McpSessions from store
//
// This function is auto-generated
func DeleteMcpSession(ctx context.Context, s McpSessions, rr ...*systemType.McpSession) error {
	return s.DeleteMcpSession(ctx, rr...)
}

// DeleteMcpSessionByID deletes one or more McpSessions from store
//
// This function is auto-generated
func DeleteMcpSessionByID(ctx context.Context, s McpSessions, id uint64) error {
	return s.DeleteMcpSessionByID(ctx, id)
}

// TruncateMcpSessions Deletes all McpSessions from store
//
// This function is auto-generated
func TruncateMcpSessions(ctx context.Context, s McpSessions) error {
	return s.TruncateMcpSessions(ctx)
}

// LookupMcpSessionByID searches for an MCP session by ID
//
// This function is auto-generated
func LookupMcpSessionByID(ctx context.Context, s McpSessions, id uint64) (*systemType.McpSession, error) {
	return s.LookupMcpSessionByID(ctx, id)
}

// SearchMcpToolCalls returns all matching McpToolCalls from store
//
// This function is auto-generated
func SearchMcpToolCalls(ctx context.Context, s McpToolCalls, f systemType.McpToolCallFilter) (systemType.McpToolCallSet, systemType.McpToolCallFilter, error) {
	return s.SearchMcpToolCalls(ctx, f)
}

// CreateMcpToolCall creates one or more McpToolCalls in store
//
// This function is auto-generated
func CreateMcpToolCall(ctx context.Context, s McpToolCalls, rr ...*systemType.McpToolCall) error {
	return s.CreateMcpToolCall(ctx, rr...)
}

// UpdateMcpToolCall updates one or more (existing) McpToolCalls in store
//
// This function is auto-generated
func UpdateMcpToolCall(ctx context.Context, s McpToolCalls, rr ...*systemType.McpToolCall) error {
	return s.UpdateMcpToolCall(ctx, rr...)
}

// UpsertMcpToolCall creates new or updates existing one or more McpToolCalls in store
//
// This function is auto-generated
func UpsertMcpToolCall(ctx context.Context, s McpToolCalls, rr ...*systemType.McpToolCall) error {
	return s.UpsertMcpToolCall(ctx, rr...)
}

// DeleteMcpToolCall deletes one or more McpToolCalls from store
//
// This function is auto-generated
func DeleteMcpToolCall(ctx context.Context, s McpToolCalls, rr ...*systemType.McpToolCall) error {
	return s.DeleteMcpToolCall(ctx, rr...)
}

// DeleteMcpToolCallByID deletes one or more McpToolCalls from store
//
// This function is auto-generated
func DeleteMcpToolCallByID(ctx context.Context, s McpToolCalls, id uint64) error {
	return s.DeleteMcpToolCallByID(ctx, id)
}

// TruncateMcpToolCalls Deletes all McpToolCalls from store
//
// This function is auto-generated
func TruncateMcpToolCalls(ctx context.Context, s McpToolCalls) error {
	return s.TruncateMcpToolCalls(ctx)
}

// LookupMcpToolCallByID searches for an MCP tool call by ID
//
// This function is auto-generated
func LookupMcpToolCallByID(ctx context.Context, s McpToolCalls, id uint64) (*systemType.McpToolCall, error) {
	return s.LookupMcpToolCallByID(ctx, id)
}

// McpSessionIDs
//
// This function is auto-generated
func McpSessionIDs(ctx context.Context, s McpToolCalls, q systemType.McpSessionQuery) ([]uint64, error) {
	return s.McpSessionIDs(ctx, q)
}

// McpSessionFacets
//
// This function is auto-generated
func McpSessionFacets(ctx context.Context, s McpToolCalls, q systemType.McpSessionQuery) (*systemType.McpSessionFacets, error) {
	return s.McpSessionFacets(ctx, q)
}

// SearchNotifications returns all matching Notifications from store
//
// This function is auto-generated
func SearchNotifications(ctx context.Context, s Notifications, f systemType.NotificationFilter) (systemType.NotificationSet, systemType.NotificationFilter, error) {
	return s.SearchNotifications(ctx, f)
}

// CreateNotification creates one or more Notifications in store
//
// This function is auto-generated
func CreateNotification(ctx context.Context, s Notifications, rr ...*systemType.Notification) error {
	return s.CreateNotification(ctx, rr...)
}

// UpdateNotification updates one or more (existing) Notifications in store
//
// This function is auto-generated
func UpdateNotification(ctx context.Context, s Notifications, rr ...*systemType.Notification) error {
	return s.UpdateNotification(ctx, rr...)
}

// UpsertNotification creates new or updates existing one or more Notifications in store
//
// This function is auto-generated
func UpsertNotification(ctx context.Context, s Notifications, rr ...*systemType.Notification) error {
	return s.UpsertNotification(ctx, rr...)
}

// DeleteNotification deletes one or more Notifications from store
//
// This function is auto-generated
func DeleteNotification(ctx context.Context, s Notifications, rr ...*systemType.Notification) error {
	return s.DeleteNotification(ctx, rr...)
}

// DeleteNotificationByID deletes one or more Notifications from store
//
// This function is auto-generated
func DeleteNotificationByID(ctx context.Context, s Notifications, id uint64) error {
	return s.DeleteNotificationByID(ctx, id)
}

// TruncateNotifications Deletes all Notifications from store
//
// This function is auto-generated
func TruncateNotifications(ctx context.Context, s Notifications) error {
	return s.TruncateNotifications(ctx)
}

// LookupNotificationByID
//
// This function is auto-generated
func LookupNotificationByID(ctx context.Context, s Notifications, id uint64) (*systemType.Notification, error) {
	return s.LookupNotificationByID(ctx, id)
}

// SearchProjects returns all matching Projects from store
//
// This function is auto-generated
func SearchProjects(ctx context.Context, s Projects, f systemType.ProjectFilter) (systemType.ProjectSet, systemType.ProjectFilter, error) {
	return s.SearchProjects(ctx, f)
}

// CreateProject creates one or more Projects in store
//
// This function is auto-generated
func CreateProject(ctx context.Context, s Projects, rr ...*systemType.Project) error {
	return s.CreateProject(ctx, rr...)
}

// UpdateProject updates one or more (existing) Projects in store
//
// This function is auto-generated
func UpdateProject(ctx context.Context, s Projects, rr ...*systemType.Project) error {
	return s.UpdateProject(ctx, rr...)
}

// UpsertProject creates new or updates existing one or more Projects in store
//
// This function is auto-generated
func UpsertProject(ctx context.Context, s Projects, rr ...*systemType.Project) error {
	return s.UpsertProject(ctx, rr...)
}

// DeleteProject deletes one or more Projects from store
//
// This function is auto-generated
func DeleteProject(ctx context.Context, s Projects, rr ...*systemType.Project) error {
	return s.DeleteProject(ctx, rr...)
}

// DeleteProjectByID deletes one or more Projects from store
//
// This function is auto-generated
func DeleteProjectByID(ctx context.Context, s Projects, id uint64) error {
	return s.DeleteProjectByID(ctx, id)
}

// TruncateProjects Deletes all Projects from store
//
// This function is auto-generated
func TruncateProjects(ctx context.Context, s Projects) error {
	return s.TruncateProjects(ctx)
}

// LookupProjectByID searches for project by ID
//
// It also returns deleted projects.
//
// This function is auto-generated
func LookupProjectByID(ctx context.Context, s Projects, id uint64) (*systemType.Project, error) {
	return s.LookupProjectByID(ctx, id)
}

// LookupProjectByHandle searches for project by handle
//
// It returns only valid projects (not deleted)
//
// This function is auto-generated
func LookupProjectByHandle(ctx context.Context, s Projects, handle string) (*systemType.Project, error) {
	return s.LookupProjectByHandle(ctx, handle)
}

// SearchProjectAiSystems returns all matching ProjectAiSystems from store
//
// This function is auto-generated
func SearchProjectAiSystems(ctx context.Context, s ProjectAiSystems, f systemType.ProjectAiSystemFilter) (systemType.ProjectAiSystemSet, systemType.ProjectAiSystemFilter, error) {
	return s.SearchProjectAiSystems(ctx, f)
}

// CreateProjectAiSystem creates one or more ProjectAiSystems in store
//
// This function is auto-generated
func CreateProjectAiSystem(ctx context.Context, s ProjectAiSystems, rr ...*systemType.ProjectAiSystem) error {
	return s.CreateProjectAiSystem(ctx, rr...)
}

// UpdateProjectAiSystem updates one or more (existing) ProjectAiSystems in store
//
// This function is auto-generated
func UpdateProjectAiSystem(ctx context.Context, s ProjectAiSystems, rr ...*systemType.ProjectAiSystem) error {
	return s.UpdateProjectAiSystem(ctx, rr...)
}

// UpsertProjectAiSystem creates new or updates existing one or more ProjectAiSystems in store
//
// This function is auto-generated
func UpsertProjectAiSystem(ctx context.Context, s ProjectAiSystems, rr ...*systemType.ProjectAiSystem) error {
	return s.UpsertProjectAiSystem(ctx, rr...)
}

// DeleteProjectAiSystem deletes one or more ProjectAiSystems from store
//
// This function is auto-generated
func DeleteProjectAiSystem(ctx context.Context, s ProjectAiSystems, rr ...*systemType.ProjectAiSystem) error {
	return s.DeleteProjectAiSystem(ctx, rr...)
}

// DeleteProjectAiSystemByID deletes one or more ProjectAiSystems from store
//
// This function is auto-generated
func DeleteProjectAiSystemByID(ctx context.Context, s ProjectAiSystems, id uint64) error {
	return s.DeleteProjectAiSystemByID(ctx, id)
}

// TruncateProjectAiSystems Deletes all ProjectAiSystems from store
//
// This function is auto-generated
func TruncateProjectAiSystems(ctx context.Context, s ProjectAiSystems) error {
	return s.TruncateProjectAiSystems(ctx)
}

// LookupProjectAiSystemByID searches for AI system by ID
//
// This function is auto-generated
func LookupProjectAiSystemByID(ctx context.Context, s ProjectAiSystems, id uint64) (*systemType.ProjectAiSystem, error) {
	return s.LookupProjectAiSystemByID(ctx, id)
}

// LookupProjectAiSystemByProjectIDHandle searches for AI system by project and handle; returns only non-deleted
//
// This function is auto-generated
func LookupProjectAiSystemByProjectIDHandle(ctx context.Context, s ProjectAiSystems, projectID uint64, handle string) (*systemType.ProjectAiSystem, error) {
	return s.LookupProjectAiSystemByProjectIDHandle(ctx, projectID, handle)
}

// SearchProjectAiSystemEntrys returns all matching ProjectAiSystemEntrys from store
//
// This function is auto-generated
func SearchProjectAiSystemEntrys(ctx context.Context, s ProjectAiSystemEntrys, f systemType.ProjectAiSystemEntryFilter) (systemType.ProjectAiSystemEntrySet, systemType.ProjectAiSystemEntryFilter, error) {
	return s.SearchProjectAiSystemEntrys(ctx, f)
}

// CreateProjectAiSystemEntry creates one or more ProjectAiSystemEntrys in store
//
// This function is auto-generated
func CreateProjectAiSystemEntry(ctx context.Context, s ProjectAiSystemEntrys, rr ...*systemType.ProjectAiSystemEntry) error {
	return s.CreateProjectAiSystemEntry(ctx, rr...)
}

// UpdateProjectAiSystemEntry updates one or more (existing) ProjectAiSystemEntrys in store
//
// This function is auto-generated
func UpdateProjectAiSystemEntry(ctx context.Context, s ProjectAiSystemEntrys, rr ...*systemType.ProjectAiSystemEntry) error {
	return s.UpdateProjectAiSystemEntry(ctx, rr...)
}

// UpsertProjectAiSystemEntry creates new or updates existing one or more ProjectAiSystemEntrys in store
//
// This function is auto-generated
func UpsertProjectAiSystemEntry(ctx context.Context, s ProjectAiSystemEntrys, rr ...*systemType.ProjectAiSystemEntry) error {
	return s.UpsertProjectAiSystemEntry(ctx, rr...)
}

// DeleteProjectAiSystemEntry deletes one or more ProjectAiSystemEntrys from store
//
// This function is auto-generated
func DeleteProjectAiSystemEntry(ctx context.Context, s ProjectAiSystemEntrys, rr ...*systemType.ProjectAiSystemEntry) error {
	return s.DeleteProjectAiSystemEntry(ctx, rr...)
}

// DeleteProjectAiSystemEntryByID deletes one or more ProjectAiSystemEntrys from store
//
// This function is auto-generated
func DeleteProjectAiSystemEntryByProjectAiSystemIDResourceRef(ctx context.Context, s ProjectAiSystemEntrys, projectAiSystemID uint64, resourceRef string) error {
	return s.DeleteProjectAiSystemEntryByProjectAiSystemIDResourceRef(ctx, projectAiSystemID, resourceRef)
}

// TruncateProjectAiSystemEntrys Deletes all ProjectAiSystemEntrys from store
//
// This function is auto-generated
func TruncateProjectAiSystemEntrys(ctx context.Context, s ProjectAiSystemEntrys) error {
	return s.TruncateProjectAiSystemEntrys(ctx)
}

// LookupProjectAiSystemEntryByProjectAiSystemIDResourceRef searches for AI system entry by AI system and resource ref
//
// This function is auto-generated
func LookupProjectAiSystemEntryByProjectAiSystemIDResourceRef(ctx context.Context, s ProjectAiSystemEntrys, projectAiSystemID uint64, resourceRef string) (*systemType.ProjectAiSystemEntry, error) {
	return s.LookupProjectAiSystemEntryByProjectAiSystemIDResourceRef(ctx, projectAiSystemID, resourceRef)
}

// SearchProjectCdns returns all matching ProjectCdns from store
//
// This function is auto-generated
func SearchProjectCdns(ctx context.Context, s ProjectCdns, f systemType.ProjectCdnFilter) (systemType.ProjectCdnSet, systemType.ProjectCdnFilter, error) {
	return s.SearchProjectCdns(ctx, f)
}

// CreateProjectCdn creates one or more ProjectCdns in store
//
// This function is auto-generated
func CreateProjectCdn(ctx context.Context, s ProjectCdns, rr ...*systemType.ProjectCdn) error {
	return s.CreateProjectCdn(ctx, rr...)
}

// UpdateProjectCdn updates one or more (existing) ProjectCdns in store
//
// This function is auto-generated
func UpdateProjectCdn(ctx context.Context, s ProjectCdns, rr ...*systemType.ProjectCdn) error {
	return s.UpdateProjectCdn(ctx, rr...)
}

// UpsertProjectCdn creates new or updates existing one or more ProjectCdns in store
//
// This function is auto-generated
func UpsertProjectCdn(ctx context.Context, s ProjectCdns, rr ...*systemType.ProjectCdn) error {
	return s.UpsertProjectCdn(ctx, rr...)
}

// DeleteProjectCdn deletes one or more ProjectCdns from store
//
// This function is auto-generated
func DeleteProjectCdn(ctx context.Context, s ProjectCdns, rr ...*systemType.ProjectCdn) error {
	return s.DeleteProjectCdn(ctx, rr...)
}

// DeleteProjectCdnByID deletes one or more ProjectCdns from store
//
// This function is auto-generated
func DeleteProjectCdnByID(ctx context.Context, s ProjectCdns, id uint64) error {
	return s.DeleteProjectCdnByID(ctx, id)
}

// TruncateProjectCdns Deletes all ProjectCdns from store
//
// This function is auto-generated
func TruncateProjectCdns(ctx context.Context, s ProjectCdns) error {
	return s.TruncateProjectCdns(ctx)
}

// LookupProjectCdnByID searches for content delivery network by ID
//
// It also returns deleted content delivery networks.
//
// This function is auto-generated
func LookupProjectCdnByID(ctx context.Context, s ProjectCdns, id uint64) (*systemType.ProjectCdn, error) {
	return s.LookupProjectCdnByID(ctx, id)
}

// SearchProjectDpias returns all matching ProjectDpias from store
//
// This function is auto-generated
func SearchProjectDpias(ctx context.Context, s ProjectDpias, f systemType.ProjectDpiaFilter) (systemType.ProjectDpiaSet, systemType.ProjectDpiaFilter, error) {
	return s.SearchProjectDpias(ctx, f)
}

// CreateProjectDpia creates one or more ProjectDpias in store
//
// This function is auto-generated
func CreateProjectDpia(ctx context.Context, s ProjectDpias, rr ...*systemType.ProjectDpia) error {
	return s.CreateProjectDpia(ctx, rr...)
}

// UpdateProjectDpia updates one or more (existing) ProjectDpias in store
//
// This function is auto-generated
func UpdateProjectDpia(ctx context.Context, s ProjectDpias, rr ...*systemType.ProjectDpia) error {
	return s.UpdateProjectDpia(ctx, rr...)
}

// UpsertProjectDpia creates new or updates existing one or more ProjectDpias in store
//
// This function is auto-generated
func UpsertProjectDpia(ctx context.Context, s ProjectDpias, rr ...*systemType.ProjectDpia) error {
	return s.UpsertProjectDpia(ctx, rr...)
}

// DeleteProjectDpia deletes one or more ProjectDpias from store
//
// This function is auto-generated
func DeleteProjectDpia(ctx context.Context, s ProjectDpias, rr ...*systemType.ProjectDpia) error {
	return s.DeleteProjectDpia(ctx, rr...)
}

// DeleteProjectDpiaByID deletes one or more ProjectDpias from store
//
// This function is auto-generated
func DeleteProjectDpiaByID(ctx context.Context, s ProjectDpias, id uint64) error {
	return s.DeleteProjectDpiaByID(ctx, id)
}

// TruncateProjectDpias Deletes all ProjectDpias from store
//
// This function is auto-generated
func TruncateProjectDpias(ctx context.Context, s ProjectDpias) error {
	return s.TruncateProjectDpias(ctx)
}

// LookupProjectDpiaByID searches for DPIA process by ID
//
// It also returns deleted DPIA processes.
//
// This function is auto-generated
func LookupProjectDpiaByID(ctx context.Context, s ProjectDpias, id uint64) (*systemType.ProjectDpia, error) {
	return s.LookupProjectDpiaByID(ctx, id)
}

// SearchProjectEndUsers returns all matching ProjectEndUsers from store
//
// This function is auto-generated
func SearchProjectEndUsers(ctx context.Context, s ProjectEndUsers, f systemType.ProjectEndUserFilter) (systemType.ProjectEndUserSet, systemType.ProjectEndUserFilter, error) {
	return s.SearchProjectEndUsers(ctx, f)
}

// CreateProjectEndUser creates one or more ProjectEndUsers in store
//
// This function is auto-generated
func CreateProjectEndUser(ctx context.Context, s ProjectEndUsers, rr ...*systemType.ProjectEndUser) error {
	return s.CreateProjectEndUser(ctx, rr...)
}

// UpdateProjectEndUser updates one or more (existing) ProjectEndUsers in store
//
// This function is auto-generated
func UpdateProjectEndUser(ctx context.Context, s ProjectEndUsers, rr ...*systemType.ProjectEndUser) error {
	return s.UpdateProjectEndUser(ctx, rr...)
}

// UpsertProjectEndUser creates new or updates existing one or more ProjectEndUsers in store
//
// This function is auto-generated
func UpsertProjectEndUser(ctx context.Context, s ProjectEndUsers, rr ...*systemType.ProjectEndUser) error {
	return s.UpsertProjectEndUser(ctx, rr...)
}

// DeleteProjectEndUser deletes one or more ProjectEndUsers from store
//
// This function is auto-generated
func DeleteProjectEndUser(ctx context.Context, s ProjectEndUsers, rr ...*systemType.ProjectEndUser) error {
	return s.DeleteProjectEndUser(ctx, rr...)
}

// DeleteProjectEndUserByID deletes one or more ProjectEndUsers from store
//
// This function is auto-generated
func DeleteProjectEndUserByID(ctx context.Context, s ProjectEndUsers, id uint64) error {
	return s.DeleteProjectEndUserByID(ctx, id)
}

// TruncateProjectEndUsers Deletes all ProjectEndUsers from store
//
// This function is auto-generated
func TruncateProjectEndUsers(ctx context.Context, s ProjectEndUsers) error {
	return s.TruncateProjectEndUsers(ctx)
}

// LookupProjectEndUserByID searches for a project end-user by ID
//
// This function is auto-generated
func LookupProjectEndUserByID(ctx context.Context, s ProjectEndUsers, id uint64) (*systemType.ProjectEndUser, error) {
	return s.LookupProjectEndUserByID(ctx, id)
}

// LookupProjectEndUserByProjectIDUserID searches for a person among a project's end-users
//
// This function is auto-generated
func LookupProjectEndUserByProjectIDUserID(ctx context.Context, s ProjectEndUsers, projectID uint64, userID uint64) (*systemType.ProjectEndUser, error) {
	return s.LookupProjectEndUserByProjectIDUserID(ctx, projectID, userID)
}

// SearchProjectExternalForms returns all matching ProjectExternalForms from store
//
// This function is auto-generated
func SearchProjectExternalForms(ctx context.Context, s ProjectExternalForms, f systemType.ProjectExternalFormFilter) (systemType.ProjectExternalFormSet, systemType.ProjectExternalFormFilter, error) {
	return s.SearchProjectExternalForms(ctx, f)
}

// CreateProjectExternalForm creates one or more ProjectExternalForms in store
//
// This function is auto-generated
func CreateProjectExternalForm(ctx context.Context, s ProjectExternalForms, rr ...*systemType.ProjectExternalForm) error {
	return s.CreateProjectExternalForm(ctx, rr...)
}

// UpdateProjectExternalForm updates one or more (existing) ProjectExternalForms in store
//
// This function is auto-generated
func UpdateProjectExternalForm(ctx context.Context, s ProjectExternalForms, rr ...*systemType.ProjectExternalForm) error {
	return s.UpdateProjectExternalForm(ctx, rr...)
}

// UpsertProjectExternalForm creates new or updates existing one or more ProjectExternalForms in store
//
// This function is auto-generated
func UpsertProjectExternalForm(ctx context.Context, s ProjectExternalForms, rr ...*systemType.ProjectExternalForm) error {
	return s.UpsertProjectExternalForm(ctx, rr...)
}

// DeleteProjectExternalForm deletes one or more ProjectExternalForms from store
//
// This function is auto-generated
func DeleteProjectExternalForm(ctx context.Context, s ProjectExternalForms, rr ...*systemType.ProjectExternalForm) error {
	return s.DeleteProjectExternalForm(ctx, rr...)
}

// DeleteProjectExternalFormByID deletes one or more ProjectExternalForms from store
//
// This function is auto-generated
func DeleteProjectExternalFormByID(ctx context.Context, s ProjectExternalForms, id uint64) error {
	return s.DeleteProjectExternalFormByID(ctx, id)
}

// TruncateProjectExternalForms Deletes all ProjectExternalForms from store
//
// This function is auto-generated
func TruncateProjectExternalForms(ctx context.Context, s ProjectExternalForms) error {
	return s.TruncateProjectExternalForms(ctx)
}

// LookupProjectExternalFormByID searches for external form by ID
//
// It also returns deleted external forms.
//
// This function is auto-generated
func LookupProjectExternalFormByID(ctx context.Context, s ProjectExternalForms, id uint64) (*systemType.ProjectExternalForm, error) {
	return s.LookupProjectExternalFormByID(ctx, id)
}

// SearchProjectFriaScenarios returns all matching ProjectFriaScenarios from store
//
// This function is auto-generated
func SearchProjectFriaScenarios(ctx context.Context, s ProjectFriaScenarios, f systemType.ProjectFriaScenarioFilter) (systemType.ProjectFriaScenarioSet, systemType.ProjectFriaScenarioFilter, error) {
	return s.SearchProjectFriaScenarios(ctx, f)
}

// CreateProjectFriaScenario creates one or more ProjectFriaScenarios in store
//
// This function is auto-generated
func CreateProjectFriaScenario(ctx context.Context, s ProjectFriaScenarios, rr ...*systemType.ProjectFriaScenario) error {
	return s.CreateProjectFriaScenario(ctx, rr...)
}

// UpdateProjectFriaScenario updates one or more (existing) ProjectFriaScenarios in store
//
// This function is auto-generated
func UpdateProjectFriaScenario(ctx context.Context, s ProjectFriaScenarios, rr ...*systemType.ProjectFriaScenario) error {
	return s.UpdateProjectFriaScenario(ctx, rr...)
}

// UpsertProjectFriaScenario creates new or updates existing one or more ProjectFriaScenarios in store
//
// This function is auto-generated
func UpsertProjectFriaScenario(ctx context.Context, s ProjectFriaScenarios, rr ...*systemType.ProjectFriaScenario) error {
	return s.UpsertProjectFriaScenario(ctx, rr...)
}

// DeleteProjectFriaScenario deletes one or more ProjectFriaScenarios from store
//
// This function is auto-generated
func DeleteProjectFriaScenario(ctx context.Context, s ProjectFriaScenarios, rr ...*systemType.ProjectFriaScenario) error {
	return s.DeleteProjectFriaScenario(ctx, rr...)
}

// DeleteProjectFriaScenarioByID deletes one or more ProjectFriaScenarios from store
//
// This function is auto-generated
func DeleteProjectFriaScenarioByID(ctx context.Context, s ProjectFriaScenarios, id uint64) error {
	return s.DeleteProjectFriaScenarioByID(ctx, id)
}

// TruncateProjectFriaScenarios Deletes all ProjectFriaScenarios from store
//
// This function is auto-generated
func TruncateProjectFriaScenarios(ctx context.Context, s ProjectFriaScenarios) error {
	return s.TruncateProjectFriaScenarios(ctx)
}

// LookupProjectFriaScenarioByID searches for FRIA risk scenario by ID
//
// It also returns deleted FRIA risk scenarios.
//
// This function is auto-generated
func LookupProjectFriaScenarioByID(ctx context.Context, s ProjectFriaScenarios, id uint64) (*systemType.ProjectFriaScenario, error) {
	return s.LookupProjectFriaScenarioByID(ctx, id)
}

// SearchProjectKnowledgeRegisters returns all matching ProjectKnowledgeRegisters from store
//
// This function is auto-generated
func SearchProjectKnowledgeRegisters(ctx context.Context, s ProjectKnowledgeRegisters, f systemType.ProjectKnowledgeRegisterFilter) (systemType.ProjectKnowledgeRegisterSet, systemType.ProjectKnowledgeRegisterFilter, error) {
	return s.SearchProjectKnowledgeRegisters(ctx, f)
}

// CreateProjectKnowledgeRegister creates one or more ProjectKnowledgeRegisters in store
//
// This function is auto-generated
func CreateProjectKnowledgeRegister(ctx context.Context, s ProjectKnowledgeRegisters, rr ...*systemType.ProjectKnowledgeRegister) error {
	return s.CreateProjectKnowledgeRegister(ctx, rr...)
}

// UpdateProjectKnowledgeRegister updates one or more (existing) ProjectKnowledgeRegisters in store
//
// This function is auto-generated
func UpdateProjectKnowledgeRegister(ctx context.Context, s ProjectKnowledgeRegisters, rr ...*systemType.ProjectKnowledgeRegister) error {
	return s.UpdateProjectKnowledgeRegister(ctx, rr...)
}

// UpsertProjectKnowledgeRegister creates new or updates existing one or more ProjectKnowledgeRegisters in store
//
// This function is auto-generated
func UpsertProjectKnowledgeRegister(ctx context.Context, s ProjectKnowledgeRegisters, rr ...*systemType.ProjectKnowledgeRegister) error {
	return s.UpsertProjectKnowledgeRegister(ctx, rr...)
}

// DeleteProjectKnowledgeRegister deletes one or more ProjectKnowledgeRegisters from store
//
// This function is auto-generated
func DeleteProjectKnowledgeRegister(ctx context.Context, s ProjectKnowledgeRegisters, rr ...*systemType.ProjectKnowledgeRegister) error {
	return s.DeleteProjectKnowledgeRegister(ctx, rr...)
}

// DeleteProjectKnowledgeRegisterByID deletes one or more ProjectKnowledgeRegisters from store
//
// This function is auto-generated
func DeleteProjectKnowledgeRegisterByID(ctx context.Context, s ProjectKnowledgeRegisters, id uint64) error {
	return s.DeleteProjectKnowledgeRegisterByID(ctx, id)
}

// TruncateProjectKnowledgeRegisters Deletes all ProjectKnowledgeRegisters from store
//
// This function is auto-generated
func TruncateProjectKnowledgeRegisters(ctx context.Context, s ProjectKnowledgeRegisters) error {
	return s.TruncateProjectKnowledgeRegisters(ctx)
}

// LookupProjectKnowledgeRegisterByID searches for knowledge register entry by ID
//
// It also returns deleted entries.
//
// This function is auto-generated
func LookupProjectKnowledgeRegisterByID(ctx context.Context, s ProjectKnowledgeRegisters, id uint64) (*systemType.ProjectKnowledgeRegister, error) {
	return s.LookupProjectKnowledgeRegisterByID(ctx, id)
}

// SearchProjectMembers returns all matching ProjectMembers from store
//
// This function is auto-generated
func SearchProjectMembers(ctx context.Context, s ProjectMembers, f systemType.ProjectMemberFilter) (systemType.ProjectMemberSet, systemType.ProjectMemberFilter, error) {
	return s.SearchProjectMembers(ctx, f)
}

// CreateProjectMember creates one or more ProjectMembers in store
//
// This function is auto-generated
func CreateProjectMember(ctx context.Context, s ProjectMembers, rr ...*systemType.ProjectMember) error {
	return s.CreateProjectMember(ctx, rr...)
}

// UpdateProjectMember updates one or more (existing) ProjectMembers in store
//
// This function is auto-generated
func UpdateProjectMember(ctx context.Context, s ProjectMembers, rr ...*systemType.ProjectMember) error {
	return s.UpdateProjectMember(ctx, rr...)
}

// UpsertProjectMember creates new or updates existing one or more ProjectMembers in store
//
// This function is auto-generated
func UpsertProjectMember(ctx context.Context, s ProjectMembers, rr ...*systemType.ProjectMember) error {
	return s.UpsertProjectMember(ctx, rr...)
}

// DeleteProjectMember deletes one or more ProjectMembers from store
//
// This function is auto-generated
func DeleteProjectMember(ctx context.Context, s ProjectMembers, rr ...*systemType.ProjectMember) error {
	return s.DeleteProjectMember(ctx, rr...)
}

// DeleteProjectMemberByID deletes one or more ProjectMembers from store
//
// This function is auto-generated
func DeleteProjectMemberByID(ctx context.Context, s ProjectMembers, id uint64) error {
	return s.DeleteProjectMemberByID(ctx, id)
}

// TruncateProjectMembers Deletes all ProjectMembers from store
//
// This function is auto-generated
func TruncateProjectMembers(ctx context.Context, s ProjectMembers) error {
	return s.TruncateProjectMembers(ctx)
}

// LookupProjectMemberByID searches for project member by ID
//
// This function is auto-generated
func LookupProjectMemberByID(ctx context.Context, s ProjectMembers, id uint64) (*systemType.ProjectMember, error) {
	return s.LookupProjectMemberByID(ctx, id)
}

// LookupProjectMemberByProjectIDUserIDRole searches for project member by project, user and role
//
// It returns only valid (not deleted) membership.
//
// This function is auto-generated
func LookupProjectMemberByProjectIDUserIDRole(ctx context.Context, s ProjectMembers, projectID uint64, userID uint64, role systemType.ProjectMemberRole) (*systemType.ProjectMember, error) {
	return s.LookupProjectMemberByProjectIDUserIDRole(ctx, projectID, userID, role)
}

// SearchProjectMonitoringRules returns all matching ProjectMonitoringRules from store
//
// This function is auto-generated
func SearchProjectMonitoringRules(ctx context.Context, s ProjectMonitoringRules, f systemType.ProjectMonitoringRuleFilter) (systemType.ProjectMonitoringRuleSet, systemType.ProjectMonitoringRuleFilter, error) {
	return s.SearchProjectMonitoringRules(ctx, f)
}

// CreateProjectMonitoringRule creates one or more ProjectMonitoringRules in store
//
// This function is auto-generated
func CreateProjectMonitoringRule(ctx context.Context, s ProjectMonitoringRules, rr ...*systemType.ProjectMonitoringRule) error {
	return s.CreateProjectMonitoringRule(ctx, rr...)
}

// UpdateProjectMonitoringRule updates one or more (existing) ProjectMonitoringRules in store
//
// This function is auto-generated
func UpdateProjectMonitoringRule(ctx context.Context, s ProjectMonitoringRules, rr ...*systemType.ProjectMonitoringRule) error {
	return s.UpdateProjectMonitoringRule(ctx, rr...)
}

// UpsertProjectMonitoringRule creates new or updates existing one or more ProjectMonitoringRules in store
//
// This function is auto-generated
func UpsertProjectMonitoringRule(ctx context.Context, s ProjectMonitoringRules, rr ...*systemType.ProjectMonitoringRule) error {
	return s.UpsertProjectMonitoringRule(ctx, rr...)
}

// DeleteProjectMonitoringRule deletes one or more ProjectMonitoringRules from store
//
// This function is auto-generated
func DeleteProjectMonitoringRule(ctx context.Context, s ProjectMonitoringRules, rr ...*systemType.ProjectMonitoringRule) error {
	return s.DeleteProjectMonitoringRule(ctx, rr...)
}

// DeleteProjectMonitoringRuleByID deletes one or more ProjectMonitoringRules from store
//
// This function is auto-generated
func DeleteProjectMonitoringRuleByID(ctx context.Context, s ProjectMonitoringRules, id uint64) error {
	return s.DeleteProjectMonitoringRuleByID(ctx, id)
}

// TruncateProjectMonitoringRules Deletes all ProjectMonitoringRules from store
//
// This function is auto-generated
func TruncateProjectMonitoringRules(ctx context.Context, s ProjectMonitoringRules) error {
	return s.TruncateProjectMonitoringRules(ctx)
}

// LookupProjectMonitoringRuleByID searches for monitoring rule by ID
//
// It also returns deleted entries.
//
// This function is auto-generated
func LookupProjectMonitoringRuleByID(ctx context.Context, s ProjectMonitoringRules, id uint64) (*systemType.ProjectMonitoringRule, error) {
	return s.LookupProjectMonitoringRuleByID(ctx, id)
}

// SearchProjectMonitoringRuleFirings returns all matching ProjectMonitoringRuleFirings from store
//
// This function is auto-generated
func SearchProjectMonitoringRuleFirings(ctx context.Context, s ProjectMonitoringRuleFirings, f systemType.ProjectMonitoringRuleFiringFilter) (systemType.ProjectMonitoringRuleFiringSet, systemType.ProjectMonitoringRuleFiringFilter, error) {
	return s.SearchProjectMonitoringRuleFirings(ctx, f)
}

// CreateProjectMonitoringRuleFiring creates one or more ProjectMonitoringRuleFirings in store
//
// This function is auto-generated
func CreateProjectMonitoringRuleFiring(ctx context.Context, s ProjectMonitoringRuleFirings, rr ...*systemType.ProjectMonitoringRuleFiring) error {
	return s.CreateProjectMonitoringRuleFiring(ctx, rr...)
}

// UpdateProjectMonitoringRuleFiring updates one or more (existing) ProjectMonitoringRuleFirings in store
//
// This function is auto-generated
func UpdateProjectMonitoringRuleFiring(ctx context.Context, s ProjectMonitoringRuleFirings, rr ...*systemType.ProjectMonitoringRuleFiring) error {
	return s.UpdateProjectMonitoringRuleFiring(ctx, rr...)
}

// UpsertProjectMonitoringRuleFiring creates new or updates existing one or more ProjectMonitoringRuleFirings in store
//
// This function is auto-generated
func UpsertProjectMonitoringRuleFiring(ctx context.Context, s ProjectMonitoringRuleFirings, rr ...*systemType.ProjectMonitoringRuleFiring) error {
	return s.UpsertProjectMonitoringRuleFiring(ctx, rr...)
}

// DeleteProjectMonitoringRuleFiring deletes one or more ProjectMonitoringRuleFirings from store
//
// This function is auto-generated
func DeleteProjectMonitoringRuleFiring(ctx context.Context, s ProjectMonitoringRuleFirings, rr ...*systemType.ProjectMonitoringRuleFiring) error {
	return s.DeleteProjectMonitoringRuleFiring(ctx, rr...)
}

// DeleteProjectMonitoringRuleFiringByID deletes one or more ProjectMonitoringRuleFirings from store
//
// This function is auto-generated
func DeleteProjectMonitoringRuleFiringByID(ctx context.Context, s ProjectMonitoringRuleFirings, id uint64) error {
	return s.DeleteProjectMonitoringRuleFiringByID(ctx, id)
}

// TruncateProjectMonitoringRuleFirings Deletes all ProjectMonitoringRuleFirings from store
//
// This function is auto-generated
func TruncateProjectMonitoringRuleFirings(ctx context.Context, s ProjectMonitoringRuleFirings) error {
	return s.TruncateProjectMonitoringRuleFirings(ctx)
}

// LookupProjectMonitoringRuleFiringByID searches for a firing by ID
//
// This function is auto-generated
func LookupProjectMonitoringRuleFiringByID(ctx context.Context, s ProjectMonitoringRuleFirings, id uint64) (*systemType.ProjectMonitoringRuleFiring, error) {
	return s.LookupProjectMonitoringRuleFiringByID(ctx, id)
}

// SearchProjectMonitoringRuleMatches returns all matching ProjectMonitoringRuleMatches from store
//
// This function is auto-generated
func SearchProjectMonitoringRuleMatches(ctx context.Context, s ProjectMonitoringRuleMatches, f systemType.ProjectMonitoringRuleMatchFilter) (systemType.ProjectMonitoringRuleMatchSet, systemType.ProjectMonitoringRuleMatchFilter, error) {
	return s.SearchProjectMonitoringRuleMatches(ctx, f)
}

// CreateProjectMonitoringRuleMatch creates one or more ProjectMonitoringRuleMatches in store
//
// This function is auto-generated
func CreateProjectMonitoringRuleMatch(ctx context.Context, s ProjectMonitoringRuleMatches, rr ...*systemType.ProjectMonitoringRuleMatch) error {
	return s.CreateProjectMonitoringRuleMatch(ctx, rr...)
}

// UpdateProjectMonitoringRuleMatch updates one or more (existing) ProjectMonitoringRuleMatches in store
//
// This function is auto-generated
func UpdateProjectMonitoringRuleMatch(ctx context.Context, s ProjectMonitoringRuleMatches, rr ...*systemType.ProjectMonitoringRuleMatch) error {
	return s.UpdateProjectMonitoringRuleMatch(ctx, rr...)
}

// UpsertProjectMonitoringRuleMatch creates new or updates existing one or more ProjectMonitoringRuleMatches in store
//
// This function is auto-generated
func UpsertProjectMonitoringRuleMatch(ctx context.Context, s ProjectMonitoringRuleMatches, rr ...*systemType.ProjectMonitoringRuleMatch) error {
	return s.UpsertProjectMonitoringRuleMatch(ctx, rr...)
}

// DeleteProjectMonitoringRuleMatch deletes one or more ProjectMonitoringRuleMatches from store
//
// This function is auto-generated
func DeleteProjectMonitoringRuleMatch(ctx context.Context, s ProjectMonitoringRuleMatches, rr ...*systemType.ProjectMonitoringRuleMatch) error {
	return s.DeleteProjectMonitoringRuleMatch(ctx, rr...)
}

// DeleteProjectMonitoringRuleMatchByID deletes one or more ProjectMonitoringRuleMatches from store
//
// This function is auto-generated
func DeleteProjectMonitoringRuleMatchByID(ctx context.Context, s ProjectMonitoringRuleMatches, id uint64) error {
	return s.DeleteProjectMonitoringRuleMatchByID(ctx, id)
}

// TruncateProjectMonitoringRuleMatches Deletes all ProjectMonitoringRuleMatches from store
//
// This function is auto-generated
func TruncateProjectMonitoringRuleMatches(ctx context.Context, s ProjectMonitoringRuleMatches) error {
	return s.TruncateProjectMonitoringRuleMatches(ctx)
}

// SearchProjectPolicys returns all matching ProjectPolicys from store
//
// This function is auto-generated
func SearchProjectPolicys(ctx context.Context, s ProjectPolicys, f systemType.ProjectPolicyFilter) (systemType.ProjectPolicySet, systemType.ProjectPolicyFilter, error) {
	return s.SearchProjectPolicys(ctx, f)
}

// CreateProjectPolicy creates one or more ProjectPolicys in store
//
// This function is auto-generated
func CreateProjectPolicy(ctx context.Context, s ProjectPolicys, rr ...*systemType.ProjectPolicy) error {
	return s.CreateProjectPolicy(ctx, rr...)
}

// UpdateProjectPolicy updates one or more (existing) ProjectPolicys in store
//
// This function is auto-generated
func UpdateProjectPolicy(ctx context.Context, s ProjectPolicys, rr ...*systemType.ProjectPolicy) error {
	return s.UpdateProjectPolicy(ctx, rr...)
}

// UpsertProjectPolicy creates new or updates existing one or more ProjectPolicys in store
//
// This function is auto-generated
func UpsertProjectPolicy(ctx context.Context, s ProjectPolicys, rr ...*systemType.ProjectPolicy) error {
	return s.UpsertProjectPolicy(ctx, rr...)
}

// DeleteProjectPolicy deletes one or more ProjectPolicys from store
//
// This function is auto-generated
func DeleteProjectPolicy(ctx context.Context, s ProjectPolicys, rr ...*systemType.ProjectPolicy) error {
	return s.DeleteProjectPolicy(ctx, rr...)
}

// DeleteProjectPolicyByID deletes one or more ProjectPolicys from store
//
// This function is auto-generated
func DeleteProjectPolicyByID(ctx context.Context, s ProjectPolicys, id uint64) error {
	return s.DeleteProjectPolicyByID(ctx, id)
}

// TruncateProjectPolicys Deletes all ProjectPolicys from store
//
// This function is auto-generated
func TruncateProjectPolicys(ctx context.Context, s ProjectPolicys) error {
	return s.TruncateProjectPolicys(ctx)
}

// LookupProjectPolicyByID searches for policy by ID
//
// It also returns deleted policies.
//
// This function is auto-generated
func LookupProjectPolicyByID(ctx context.Context, s ProjectPolicys, id uint64) (*systemType.ProjectPolicy, error) {
	return s.LookupProjectPolicyByID(ctx, id)
}

// SearchProjectPrivacyNotices returns all matching ProjectPrivacyNotices from store
//
// This function is auto-generated
func SearchProjectPrivacyNotices(ctx context.Context, s ProjectPrivacyNotices, f systemType.ProjectPrivacyNoticeFilter) (systemType.ProjectPrivacyNoticeSet, systemType.ProjectPrivacyNoticeFilter, error) {
	return s.SearchProjectPrivacyNotices(ctx, f)
}

// CreateProjectPrivacyNotice creates one or more ProjectPrivacyNotices in store
//
// This function is auto-generated
func CreateProjectPrivacyNotice(ctx context.Context, s ProjectPrivacyNotices, rr ...*systemType.ProjectPrivacyNotice) error {
	return s.CreateProjectPrivacyNotice(ctx, rr...)
}

// UpdateProjectPrivacyNotice updates one or more (existing) ProjectPrivacyNotices in store
//
// This function is auto-generated
func UpdateProjectPrivacyNotice(ctx context.Context, s ProjectPrivacyNotices, rr ...*systemType.ProjectPrivacyNotice) error {
	return s.UpdateProjectPrivacyNotice(ctx, rr...)
}

// UpsertProjectPrivacyNotice creates new or updates existing one or more ProjectPrivacyNotices in store
//
// This function is auto-generated
func UpsertProjectPrivacyNotice(ctx context.Context, s ProjectPrivacyNotices, rr ...*systemType.ProjectPrivacyNotice) error {
	return s.UpsertProjectPrivacyNotice(ctx, rr...)
}

// DeleteProjectPrivacyNotice deletes one or more ProjectPrivacyNotices from store
//
// This function is auto-generated
func DeleteProjectPrivacyNotice(ctx context.Context, s ProjectPrivacyNotices, rr ...*systemType.ProjectPrivacyNotice) error {
	return s.DeleteProjectPrivacyNotice(ctx, rr...)
}

// DeleteProjectPrivacyNoticeByID deletes one or more ProjectPrivacyNotices from store
//
// This function is auto-generated
func DeleteProjectPrivacyNoticeByID(ctx context.Context, s ProjectPrivacyNotices, id uint64) error {
	return s.DeleteProjectPrivacyNoticeByID(ctx, id)
}

// TruncateProjectPrivacyNotices Deletes all ProjectPrivacyNotices from store
//
// This function is auto-generated
func TruncateProjectPrivacyNotices(ctx context.Context, s ProjectPrivacyNotices) error {
	return s.TruncateProjectPrivacyNotices(ctx)
}

// LookupProjectPrivacyNoticeByID searches for a privacy notice record by ID
//
// This function is auto-generated
func LookupProjectPrivacyNoticeByID(ctx context.Context, s ProjectPrivacyNotices, id uint64) (*systemType.ProjectPrivacyNotice, error) {
	return s.LookupProjectPrivacyNoticeByID(ctx, id)
}

// LookupProjectPrivacyNoticeByProjectIDUserIDVersionID searches for a user's acceptance of a privacy notice version
//
// This function is auto-generated
func LookupProjectPrivacyNoticeByProjectIDUserIDVersionID(ctx context.Context, s ProjectPrivacyNotices, projectID uint64, userID uint64, versionID uint64) (*systemType.ProjectPrivacyNotice, error) {
	return s.LookupProjectPrivacyNoticeByProjectIDUserIDVersionID(ctx, projectID, userID, versionID)
}

// SearchProjectPrivacyNoticeVersions returns all matching ProjectPrivacyNoticeVersions from store
//
// This function is auto-generated
func SearchProjectPrivacyNoticeVersions(ctx context.Context, s ProjectPrivacyNoticeVersions, f systemType.ProjectPrivacyNoticeVersionFilter) (systemType.ProjectPrivacyNoticeVersionSet, systemType.ProjectPrivacyNoticeVersionFilter, error) {
	return s.SearchProjectPrivacyNoticeVersions(ctx, f)
}

// CreateProjectPrivacyNoticeVersion creates one or more ProjectPrivacyNoticeVersions in store
//
// This function is auto-generated
func CreateProjectPrivacyNoticeVersion(ctx context.Context, s ProjectPrivacyNoticeVersions, rr ...*systemType.ProjectPrivacyNoticeVersion) error {
	return s.CreateProjectPrivacyNoticeVersion(ctx, rr...)
}

// UpdateProjectPrivacyNoticeVersion updates one or more (existing) ProjectPrivacyNoticeVersions in store
//
// This function is auto-generated
func UpdateProjectPrivacyNoticeVersion(ctx context.Context, s ProjectPrivacyNoticeVersions, rr ...*systemType.ProjectPrivacyNoticeVersion) error {
	return s.UpdateProjectPrivacyNoticeVersion(ctx, rr...)
}

// UpsertProjectPrivacyNoticeVersion creates new or updates existing one or more ProjectPrivacyNoticeVersions in store
//
// This function is auto-generated
func UpsertProjectPrivacyNoticeVersion(ctx context.Context, s ProjectPrivacyNoticeVersions, rr ...*systemType.ProjectPrivacyNoticeVersion) error {
	return s.UpsertProjectPrivacyNoticeVersion(ctx, rr...)
}

// DeleteProjectPrivacyNoticeVersion deletes one or more ProjectPrivacyNoticeVersions from store
//
// This function is auto-generated
func DeleteProjectPrivacyNoticeVersion(ctx context.Context, s ProjectPrivacyNoticeVersions, rr ...*systemType.ProjectPrivacyNoticeVersion) error {
	return s.DeleteProjectPrivacyNoticeVersion(ctx, rr...)
}

// DeleteProjectPrivacyNoticeVersionByID deletes one or more ProjectPrivacyNoticeVersions from store
//
// This function is auto-generated
func DeleteProjectPrivacyNoticeVersionByID(ctx context.Context, s ProjectPrivacyNoticeVersions, id uint64) error {
	return s.DeleteProjectPrivacyNoticeVersionByID(ctx, id)
}

// TruncateProjectPrivacyNoticeVersions Deletes all ProjectPrivacyNoticeVersions from store
//
// This function is auto-generated
func TruncateProjectPrivacyNoticeVersions(ctx context.Context, s ProjectPrivacyNoticeVersions) error {
	return s.TruncateProjectPrivacyNoticeVersions(ctx)
}

// LookupProjectPrivacyNoticeVersionByID searches for a privacy notice version by ID
//
// This function is auto-generated
func LookupProjectPrivacyNoticeVersionByID(ctx context.Context, s ProjectPrivacyNoticeVersions, id uint64) (*systemType.ProjectPrivacyNoticeVersion, error) {
	return s.LookupProjectPrivacyNoticeVersionByID(ctx, id)
}

// LookupProjectPrivacyNoticeVersionByProjectIDNumber searches for a privacy notice version of a project by its number
//
// This function is auto-generated
func LookupProjectPrivacyNoticeVersionByProjectIDNumber(ctx context.Context, s ProjectPrivacyNoticeVersions, projectID uint64, number int) (*systemType.ProjectPrivacyNoticeVersion, error) {
	return s.LookupProjectPrivacyNoticeVersionByProjectIDNumber(ctx, projectID, number)
}

// SearchProjectPwas returns all matching ProjectPwas from store
//
// This function is auto-generated
func SearchProjectPwas(ctx context.Context, s ProjectPwas, f systemType.ProjectPwaFilter) (systemType.ProjectPwaSet, systemType.ProjectPwaFilter, error) {
	return s.SearchProjectPwas(ctx, f)
}

// CreateProjectPwa creates one or more ProjectPwas in store
//
// This function is auto-generated
func CreateProjectPwa(ctx context.Context, s ProjectPwas, rr ...*systemType.ProjectPwa) error {
	return s.CreateProjectPwa(ctx, rr...)
}

// UpdateProjectPwa updates one or more (existing) ProjectPwas in store
//
// This function is auto-generated
func UpdateProjectPwa(ctx context.Context, s ProjectPwas, rr ...*systemType.ProjectPwa) error {
	return s.UpdateProjectPwa(ctx, rr...)
}

// UpsertProjectPwa creates new or updates existing one or more ProjectPwas in store
//
// This function is auto-generated
func UpsertProjectPwa(ctx context.Context, s ProjectPwas, rr ...*systemType.ProjectPwa) error {
	return s.UpsertProjectPwa(ctx, rr...)
}

// DeleteProjectPwa deletes one or more ProjectPwas from store
//
// This function is auto-generated
func DeleteProjectPwa(ctx context.Context, s ProjectPwas, rr ...*systemType.ProjectPwa) error {
	return s.DeleteProjectPwa(ctx, rr...)
}

// DeleteProjectPwaByID deletes one or more ProjectPwas from store
//
// This function is auto-generated
func DeleteProjectPwaByID(ctx context.Context, s ProjectPwas, id uint64) error {
	return s.DeleteProjectPwaByID(ctx, id)
}

// TruncateProjectPwas Deletes all ProjectPwas from store
//
// This function is auto-generated
func TruncateProjectPwas(ctx context.Context, s ProjectPwas) error {
	return s.TruncateProjectPwas(ctx)
}

// LookupProjectPwaByID searches for progressive web app by ID
//
// It also returns deleted progressive web apps.
//
// This function is auto-generated
func LookupProjectPwaByID(ctx context.Context, s ProjectPwas, id uint64) (*systemType.ProjectPwa, error) {
	return s.LookupProjectPwaByID(ctx, id)
}

// SearchProjectRequests returns all matching ProjectRequests from store
//
// This function is auto-generated
func SearchProjectRequests(ctx context.Context, s ProjectRequests, f systemType.ProjectRequestFilter) (systemType.ProjectRequestSet, systemType.ProjectRequestFilter, error) {
	return s.SearchProjectRequests(ctx, f)
}

// CreateProjectRequest creates one or more ProjectRequests in store
//
// This function is auto-generated
func CreateProjectRequest(ctx context.Context, s ProjectRequests, rr ...*systemType.ProjectRequest) error {
	return s.CreateProjectRequest(ctx, rr...)
}

// UpdateProjectRequest updates one or more (existing) ProjectRequests in store
//
// This function is auto-generated
func UpdateProjectRequest(ctx context.Context, s ProjectRequests, rr ...*systemType.ProjectRequest) error {
	return s.UpdateProjectRequest(ctx, rr...)
}

// UpsertProjectRequest creates new or updates existing one or more ProjectRequests in store
//
// This function is auto-generated
func UpsertProjectRequest(ctx context.Context, s ProjectRequests, rr ...*systemType.ProjectRequest) error {
	return s.UpsertProjectRequest(ctx, rr...)
}

// DeleteProjectRequest deletes one or more ProjectRequests from store
//
// This function is auto-generated
func DeleteProjectRequest(ctx context.Context, s ProjectRequests, rr ...*systemType.ProjectRequest) error {
	return s.DeleteProjectRequest(ctx, rr...)
}

// DeleteProjectRequestByID deletes one or more ProjectRequests from store
//
// This function is auto-generated
func DeleteProjectRequestByID(ctx context.Context, s ProjectRequests, id uint64) error {
	return s.DeleteProjectRequestByID(ctx, id)
}

// TruncateProjectRequests Deletes all ProjectRequests from store
//
// This function is auto-generated
func TruncateProjectRequests(ctx context.Context, s ProjectRequests) error {
	return s.TruncateProjectRequests(ctx)
}

// LookupProjectRequestByID searches for request by ID
//
// It also returns deleted entries.
//
// This function is auto-generated
func LookupProjectRequestByID(ctx context.Context, s ProjectRequests, id uint64) (*systemType.ProjectRequest, error) {
	return s.LookupProjectRequestByID(ctx, id)
}

// SearchProjectRequestMessages returns all matching ProjectRequestMessages from store
//
// This function is auto-generated
func SearchProjectRequestMessages(ctx context.Context, s ProjectRequestMessages, f systemType.ProjectRequestMessageFilter) (systemType.ProjectRequestMessageSet, systemType.ProjectRequestMessageFilter, error) {
	return s.SearchProjectRequestMessages(ctx, f)
}

// CreateProjectRequestMessage creates one or more ProjectRequestMessages in store
//
// This function is auto-generated
func CreateProjectRequestMessage(ctx context.Context, s ProjectRequestMessages, rr ...*systemType.ProjectRequestMessage) error {
	return s.CreateProjectRequestMessage(ctx, rr...)
}

// UpdateProjectRequestMessage updates one or more (existing) ProjectRequestMessages in store
//
// This function is auto-generated
func UpdateProjectRequestMessage(ctx context.Context, s ProjectRequestMessages, rr ...*systemType.ProjectRequestMessage) error {
	return s.UpdateProjectRequestMessage(ctx, rr...)
}

// UpsertProjectRequestMessage creates new or updates existing one or more ProjectRequestMessages in store
//
// This function is auto-generated
func UpsertProjectRequestMessage(ctx context.Context, s ProjectRequestMessages, rr ...*systemType.ProjectRequestMessage) error {
	return s.UpsertProjectRequestMessage(ctx, rr...)
}

// DeleteProjectRequestMessage deletes one or more ProjectRequestMessages from store
//
// This function is auto-generated
func DeleteProjectRequestMessage(ctx context.Context, s ProjectRequestMessages, rr ...*systemType.ProjectRequestMessage) error {
	return s.DeleteProjectRequestMessage(ctx, rr...)
}

// DeleteProjectRequestMessageByID deletes one or more ProjectRequestMessages from store
//
// This function is auto-generated
func DeleteProjectRequestMessageByID(ctx context.Context, s ProjectRequestMessages, id uint64) error {
	return s.DeleteProjectRequestMessageByID(ctx, id)
}

// TruncateProjectRequestMessages Deletes all ProjectRequestMessages from store
//
// This function is auto-generated
func TruncateProjectRequestMessages(ctx context.Context, s ProjectRequestMessages) error {
	return s.TruncateProjectRequestMessages(ctx)
}

// LookupProjectRequestMessageByID searches for a discussion message by ID
//
// This function is auto-generated
func LookupProjectRequestMessageByID(ctx context.Context, s ProjectRequestMessages, id uint64) (*systemType.ProjectRequestMessage, error) {
	return s.LookupProjectRequestMessageByID(ctx, id)
}

// SearchProjectRequestPersons returns all matching ProjectRequestPersons from store
//
// This function is auto-generated
func SearchProjectRequestPersons(ctx context.Context, s ProjectRequestPersons, f systemType.ProjectRequestPersonFilter) (systemType.ProjectRequestPersonSet, systemType.ProjectRequestPersonFilter, error) {
	return s.SearchProjectRequestPersons(ctx, f)
}

// CreateProjectRequestPerson creates one or more ProjectRequestPersons in store
//
// This function is auto-generated
func CreateProjectRequestPerson(ctx context.Context, s ProjectRequestPersons, rr ...*systemType.ProjectRequestPerson) error {
	return s.CreateProjectRequestPerson(ctx, rr...)
}

// UpdateProjectRequestPerson updates one or more (existing) ProjectRequestPersons in store
//
// This function is auto-generated
func UpdateProjectRequestPerson(ctx context.Context, s ProjectRequestPersons, rr ...*systemType.ProjectRequestPerson) error {
	return s.UpdateProjectRequestPerson(ctx, rr...)
}

// UpsertProjectRequestPerson creates new or updates existing one or more ProjectRequestPersons in store
//
// This function is auto-generated
func UpsertProjectRequestPerson(ctx context.Context, s ProjectRequestPersons, rr ...*systemType.ProjectRequestPerson) error {
	return s.UpsertProjectRequestPerson(ctx, rr...)
}

// DeleteProjectRequestPerson deletes one or more ProjectRequestPersons from store
//
// This function is auto-generated
func DeleteProjectRequestPerson(ctx context.Context, s ProjectRequestPersons, rr ...*systemType.ProjectRequestPerson) error {
	return s.DeleteProjectRequestPerson(ctx, rr...)
}

// DeleteProjectRequestPersonByID deletes one or more ProjectRequestPersons from store
//
// This function is auto-generated
func DeleteProjectRequestPersonByRequestIDUserID(ctx context.Context, s ProjectRequestPersons, requestID uint64, userID uint64) error {
	return s.DeleteProjectRequestPersonByRequestIDUserID(ctx, requestID, userID)
}

// TruncateProjectRequestPersons Deletes all ProjectRequestPersons from store
//
// This function is auto-generated
func TruncateProjectRequestPersons(ctx context.Context, s ProjectRequestPersons) error {
	return s.TruncateProjectRequestPersons(ctx)
}

// SearchProjectRiskFrameworks returns all matching ProjectRiskFrameworks from store
//
// This function is auto-generated
func SearchProjectRiskFrameworks(ctx context.Context, s ProjectRiskFrameworks, f systemType.ProjectRiskFrameworkFilter) (systemType.ProjectRiskFrameworkSet, systemType.ProjectRiskFrameworkFilter, error) {
	return s.SearchProjectRiskFrameworks(ctx, f)
}

// CreateProjectRiskFramework creates one or more ProjectRiskFrameworks in store
//
// This function is auto-generated
func CreateProjectRiskFramework(ctx context.Context, s ProjectRiskFrameworks, rr ...*systemType.ProjectRiskFramework) error {
	return s.CreateProjectRiskFramework(ctx, rr...)
}

// UpdateProjectRiskFramework updates one or more (existing) ProjectRiskFrameworks in store
//
// This function is auto-generated
func UpdateProjectRiskFramework(ctx context.Context, s ProjectRiskFrameworks, rr ...*systemType.ProjectRiskFramework) error {
	return s.UpdateProjectRiskFramework(ctx, rr...)
}

// UpsertProjectRiskFramework creates new or updates existing one or more ProjectRiskFrameworks in store
//
// This function is auto-generated
func UpsertProjectRiskFramework(ctx context.Context, s ProjectRiskFrameworks, rr ...*systemType.ProjectRiskFramework) error {
	return s.UpsertProjectRiskFramework(ctx, rr...)
}

// DeleteProjectRiskFramework deletes one or more ProjectRiskFrameworks from store
//
// This function is auto-generated
func DeleteProjectRiskFramework(ctx context.Context, s ProjectRiskFrameworks, rr ...*systemType.ProjectRiskFramework) error {
	return s.DeleteProjectRiskFramework(ctx, rr...)
}

// DeleteProjectRiskFrameworkByID deletes one or more ProjectRiskFrameworks from store
//
// This function is auto-generated
func DeleteProjectRiskFrameworkByID(ctx context.Context, s ProjectRiskFrameworks, id uint64) error {
	return s.DeleteProjectRiskFrameworkByID(ctx, id)
}

// TruncateProjectRiskFrameworks Deletes all ProjectRiskFrameworks from store
//
// This function is auto-generated
func TruncateProjectRiskFrameworks(ctx context.Context, s ProjectRiskFrameworks) error {
	return s.TruncateProjectRiskFrameworks(ctx)
}

// LookupProjectRiskFrameworkByID searches for risk framework by ID
//
// It also returns deleted risk frameworks.
//
// This function is auto-generated
func LookupProjectRiskFrameworkByID(ctx context.Context, s ProjectRiskFrameworks, id uint64) (*systemType.ProjectRiskFramework, error) {
	return s.LookupProjectRiskFrameworkByID(ctx, id)
}

// LookupProjectRiskFrameworkByProjectIDHandle searches for risk framework by project and handle; returns only non-deleted
//
// This function is auto-generated
func LookupProjectRiskFrameworkByProjectIDHandle(ctx context.Context, s ProjectRiskFrameworks, projectID uint64, handle string) (*systemType.ProjectRiskFramework, error) {
	return s.LookupProjectRiskFrameworkByProjectIDHandle(ctx, projectID, handle)
}

// SearchProjectRuntimeEnforcements returns all matching ProjectRuntimeEnforcements from store
//
// This function is auto-generated
func SearchProjectRuntimeEnforcements(ctx context.Context, s ProjectRuntimeEnforcements, f systemType.ProjectRuntimeEnforcementFilter) (systemType.ProjectRuntimeEnforcementSet, systemType.ProjectRuntimeEnforcementFilter, error) {
	return s.SearchProjectRuntimeEnforcements(ctx, f)
}

// CreateProjectRuntimeEnforcement creates one or more ProjectRuntimeEnforcements in store
//
// This function is auto-generated
func CreateProjectRuntimeEnforcement(ctx context.Context, s ProjectRuntimeEnforcements, rr ...*systemType.ProjectRuntimeEnforcement) error {
	return s.CreateProjectRuntimeEnforcement(ctx, rr...)
}

// UpdateProjectRuntimeEnforcement updates one or more (existing) ProjectRuntimeEnforcements in store
//
// This function is auto-generated
func UpdateProjectRuntimeEnforcement(ctx context.Context, s ProjectRuntimeEnforcements, rr ...*systemType.ProjectRuntimeEnforcement) error {
	return s.UpdateProjectRuntimeEnforcement(ctx, rr...)
}

// UpsertProjectRuntimeEnforcement creates new or updates existing one or more ProjectRuntimeEnforcements in store
//
// This function is auto-generated
func UpsertProjectRuntimeEnforcement(ctx context.Context, s ProjectRuntimeEnforcements, rr ...*systemType.ProjectRuntimeEnforcement) error {
	return s.UpsertProjectRuntimeEnforcement(ctx, rr...)
}

// DeleteProjectRuntimeEnforcement deletes one or more ProjectRuntimeEnforcements from store
//
// This function is auto-generated
func DeleteProjectRuntimeEnforcement(ctx context.Context, s ProjectRuntimeEnforcements, rr ...*systemType.ProjectRuntimeEnforcement) error {
	return s.DeleteProjectRuntimeEnforcement(ctx, rr...)
}

// DeleteProjectRuntimeEnforcementByID deletes one or more ProjectRuntimeEnforcements from store
//
// This function is auto-generated
func DeleteProjectRuntimeEnforcementByID(ctx context.Context, s ProjectRuntimeEnforcements, id uint64) error {
	return s.DeleteProjectRuntimeEnforcementByID(ctx, id)
}

// TruncateProjectRuntimeEnforcements Deletes all ProjectRuntimeEnforcements from store
//
// This function is auto-generated
func TruncateProjectRuntimeEnforcements(ctx context.Context, s ProjectRuntimeEnforcements) error {
	return s.TruncateProjectRuntimeEnforcements(ctx)
}

// LookupProjectRuntimeEnforcementByID searches for runtime enforcement by ID
//
// It also returns deleted entries.
//
// This function is auto-generated
func LookupProjectRuntimeEnforcementByID(ctx context.Context, s ProjectRuntimeEnforcements, id uint64) (*systemType.ProjectRuntimeEnforcement, error) {
	return s.LookupProjectRuntimeEnforcementByID(ctx, id)
}

// SearchProjectSensitiveDatas returns all matching ProjectSensitiveDatas from store
//
// This function is auto-generated
func SearchProjectSensitiveDatas(ctx context.Context, s ProjectSensitiveDatas, f systemType.ProjectSensitiveDataFilter) (systemType.ProjectSensitiveDataSet, systemType.ProjectSensitiveDataFilter, error) {
	return s.SearchProjectSensitiveDatas(ctx, f)
}

// CreateProjectSensitiveData creates one or more ProjectSensitiveDatas in store
//
// This function is auto-generated
func CreateProjectSensitiveData(ctx context.Context, s ProjectSensitiveDatas, rr ...*systemType.ProjectSensitiveData) error {
	return s.CreateProjectSensitiveData(ctx, rr...)
}

// UpdateProjectSensitiveData updates one or more (existing) ProjectSensitiveDatas in store
//
// This function is auto-generated
func UpdateProjectSensitiveData(ctx context.Context, s ProjectSensitiveDatas, rr ...*systemType.ProjectSensitiveData) error {
	return s.UpdateProjectSensitiveData(ctx, rr...)
}

// UpsertProjectSensitiveData creates new or updates existing one or more ProjectSensitiveDatas in store
//
// This function is auto-generated
func UpsertProjectSensitiveData(ctx context.Context, s ProjectSensitiveDatas, rr ...*systemType.ProjectSensitiveData) error {
	return s.UpsertProjectSensitiveData(ctx, rr...)
}

// DeleteProjectSensitiveData deletes one or more ProjectSensitiveDatas from store
//
// This function is auto-generated
func DeleteProjectSensitiveData(ctx context.Context, s ProjectSensitiveDatas, rr ...*systemType.ProjectSensitiveData) error {
	return s.DeleteProjectSensitiveData(ctx, rr...)
}

// DeleteProjectSensitiveDataByID deletes one or more ProjectSensitiveDatas from store
//
// This function is auto-generated
func DeleteProjectSensitiveDataByID(ctx context.Context, s ProjectSensitiveDatas, id uint64) error {
	return s.DeleteProjectSensitiveDataByID(ctx, id)
}

// TruncateProjectSensitiveDatas Deletes all ProjectSensitiveDatas from store
//
// This function is auto-generated
func TruncateProjectSensitiveDatas(ctx context.Context, s ProjectSensitiveDatas) error {
	return s.TruncateProjectSensitiveDatas(ctx)
}

// LookupProjectSensitiveDataByID searches for sensitive data register entry by ID
//
// It also returns deleted entries.
//
// This function is auto-generated
func LookupProjectSensitiveDataByID(ctx context.Context, s ProjectSensitiveDatas, id uint64) (*systemType.ProjectSensitiveData, error) {
	return s.LookupProjectSensitiveDataByID(ctx, id)
}

// SearchProjectSubmissions returns all matching ProjectSubmissions from store
//
// This function is auto-generated
func SearchProjectSubmissions(ctx context.Context, s ProjectSubmissions, f systemType.ProjectSubmissionFilter) (systemType.ProjectSubmissionSet, systemType.ProjectSubmissionFilter, error) {
	return s.SearchProjectSubmissions(ctx, f)
}

// CreateProjectSubmission creates one or more ProjectSubmissions in store
//
// This function is auto-generated
func CreateProjectSubmission(ctx context.Context, s ProjectSubmissions, rr ...*systemType.ProjectSubmission) error {
	return s.CreateProjectSubmission(ctx, rr...)
}

// UpdateProjectSubmission updates one or more (existing) ProjectSubmissions in store
//
// This function is auto-generated
func UpdateProjectSubmission(ctx context.Context, s ProjectSubmissions, rr ...*systemType.ProjectSubmission) error {
	return s.UpdateProjectSubmission(ctx, rr...)
}

// UpsertProjectSubmission creates new or updates existing one or more ProjectSubmissions in store
//
// This function is auto-generated
func UpsertProjectSubmission(ctx context.Context, s ProjectSubmissions, rr ...*systemType.ProjectSubmission) error {
	return s.UpsertProjectSubmission(ctx, rr...)
}

// DeleteProjectSubmission deletes one or more ProjectSubmissions from store
//
// This function is auto-generated
func DeleteProjectSubmission(ctx context.Context, s ProjectSubmissions, rr ...*systemType.ProjectSubmission) error {
	return s.DeleteProjectSubmission(ctx, rr...)
}

// DeleteProjectSubmissionByID deletes one or more ProjectSubmissions from store
//
// This function is auto-generated
func DeleteProjectSubmissionByID(ctx context.Context, s ProjectSubmissions, id uint64) error {
	return s.DeleteProjectSubmissionByID(ctx, id)
}

// TruncateProjectSubmissions Deletes all ProjectSubmissions from store
//
// This function is auto-generated
func TruncateProjectSubmissions(ctx context.Context, s ProjectSubmissions) error {
	return s.TruncateProjectSubmissions(ctx)
}

// LookupProjectSubmissionByID searches for a submission by ID
//
// It also returns deleted entries.
//
// This function is auto-generated
func LookupProjectSubmissionByID(ctx context.Context, s ProjectSubmissions, id uint64) (*systemType.ProjectSubmission, error) {
	return s.LookupProjectSubmissionByID(ctx, id)
}

// SearchQueues returns all matching Queues from store
//
// This function is auto-generated
func SearchQueues(ctx context.Context, s Queues, f systemType.QueueFilter) (systemType.QueueSet, systemType.QueueFilter, error) {
	return s.SearchQueues(ctx, f)
}

// CreateQueue creates one or more Queues in store
//
// This function is auto-generated
func CreateQueue(ctx context.Context, s Queues, rr ...*systemType.Queue) error {
	return s.CreateQueue(ctx, rr...)
}

// UpdateQueue updates one or more (existing) Queues in store
//
// This function is auto-generated
func UpdateQueue(ctx context.Context, s Queues, rr ...*systemType.Queue) error {
	return s.UpdateQueue(ctx, rr...)
}

// UpsertQueue creates new or updates existing one or more Queues in store
//
// This function is auto-generated
func UpsertQueue(ctx context.Context, s Queues, rr ...*systemType.Queue) error {
	return s.UpsertQueue(ctx, rr...)
}

// DeleteQueue deletes one or more Queues from store
//
// This function is auto-generated
func DeleteQueue(ctx context.Context, s Queues, rr ...*systemType.Queue) error {
	return s.DeleteQueue(ctx, rr...)
}

// DeleteQueueByID deletes one or more Queues from store
//
// This function is auto-generated
func DeleteQueueByID(ctx context.Context, s Queues, id uint64) error {
	return s.DeleteQueueByID(ctx, id)
}

// TruncateQueues Deletes all Queues from store
//
// This function is auto-generated
func TruncateQueues(ctx context.Context, s Queues) error {
	return s.TruncateQueues(ctx)
}

// LookupQueueByID searches for queue by ID
//
// This function is auto-generated
func LookupQueueByID(ctx context.Context, s Queues, id uint64) (*systemType.Queue, error) {
	return s.LookupQueueByID(ctx, id)
}

// LookupQueueByQueue searches for queue by queue name
//
// This function is auto-generated
func LookupQueueByQueue(ctx context.Context, s Queues, queue string) (*systemType.Queue, error) {
	return s.LookupQueueByQueue(ctx, queue)
}

// SearchQueueMessages returns all matching QueueMessages from store
//
// This function is auto-generated
func SearchQueueMessages(ctx context.Context, s QueueMessages, f systemType.QueueMessageFilter) (systemType.QueueMessageSet, systemType.QueueMessageFilter, error) {
	return s.SearchQueueMessages(ctx, f)
}

// CreateQueueMessage creates one or more QueueMessages in store
//
// This function is auto-generated
func CreateQueueMessage(ctx context.Context, s QueueMessages, rr ...*systemType.QueueMessage) error {
	return s.CreateQueueMessage(ctx, rr...)
}

// UpdateQueueMessage updates one or more (existing) QueueMessages in store
//
// This function is auto-generated
func UpdateQueueMessage(ctx context.Context, s QueueMessages, rr ...*systemType.QueueMessage) error {
	return s.UpdateQueueMessage(ctx, rr...)
}

// UpsertQueueMessage creates new or updates existing one or more QueueMessages in store
//
// This function is auto-generated
func UpsertQueueMessage(ctx context.Context, s QueueMessages, rr ...*systemType.QueueMessage) error {
	return s.UpsertQueueMessage(ctx, rr...)
}

// DeleteQueueMessage deletes one or more QueueMessages from store
//
// This function is auto-generated
func DeleteQueueMessage(ctx context.Context, s QueueMessages, rr ...*systemType.QueueMessage) error {
	return s.DeleteQueueMessage(ctx, rr...)
}

// DeleteQueueMessageByID deletes one or more QueueMessages from store
//
// This function is auto-generated
func DeleteQueueMessageByID(ctx context.Context, s QueueMessages, id uint64) error {
	return s.DeleteQueueMessageByID(ctx, id)
}

// TruncateQueueMessages Deletes all QueueMessages from store
//
// This function is auto-generated
func TruncateQueueMessages(ctx context.Context, s QueueMessages) error {
	return s.TruncateQueueMessages(ctx)
}

// SearchRbacRules returns all matching RbacRules from store
//
// This function is auto-generated
func SearchRbacRules(ctx context.Context, s RbacRules, f rbacType.RuleFilter) (rbacType.RuleSet, rbacType.RuleFilter, error) {
	return s.SearchRbacRules(ctx, f)
}

// CreateRbacRule creates one or more RbacRules in store
//
// This function is auto-generated
func CreateRbacRule(ctx context.Context, s RbacRules, rr ...*rbacType.Rule) error {
	return s.CreateRbacRule(ctx, rr...)
}

// UpdateRbacRule updates one or more (existing) RbacRules in store
//
// This function is auto-generated
func UpdateRbacRule(ctx context.Context, s RbacRules, rr ...*rbacType.Rule) error {
	return s.UpdateRbacRule(ctx, rr...)
}

// UpsertRbacRule creates new or updates existing one or more RbacRules in store
//
// This function is auto-generated
func UpsertRbacRule(ctx context.Context, s RbacRules, rr ...*rbacType.Rule) error {
	return s.UpsertRbacRule(ctx, rr...)
}

// DeleteRbacRule deletes one or more RbacRules from store
//
// This function is auto-generated
func DeleteRbacRule(ctx context.Context, s RbacRules, rr ...*rbacType.Rule) error {
	return s.DeleteRbacRule(ctx, rr...)
}

// DeleteRbacRuleByID deletes one or more RbacRules from store
//
// This function is auto-generated
func DeleteRbacRuleByRoleIDResourceOperation(ctx context.Context, s RbacRules, roleID uint64, resource string, operation string) error {
	return s.DeleteRbacRuleByRoleIDResourceOperation(ctx, roleID, resource, operation)
}

// TruncateRbacRules Deletes all RbacRules from store
//
// This function is auto-generated
func TruncateRbacRules(ctx context.Context, s RbacRules) error {
	return s.TruncateRbacRules(ctx)
}

// TransferRbacRules
//
// This function is auto-generated
func TransferRbacRules(ctx context.Context, s RbacRules, src uint64, dst uint64) error {
	return s.TransferRbacRules(ctx, src, dst)
}

// SearchReminders returns all matching Reminders from store
//
// This function is auto-generated
func SearchReminders(ctx context.Context, s Reminders, f systemType.ReminderFilter) (systemType.ReminderSet, systemType.ReminderFilter, error) {
	return s.SearchReminders(ctx, f)
}

// CreateReminder creates one or more Reminders in store
//
// This function is auto-generated
func CreateReminder(ctx context.Context, s Reminders, rr ...*systemType.Reminder) error {
	return s.CreateReminder(ctx, rr...)
}

// UpdateReminder updates one or more (existing) Reminders in store
//
// This function is auto-generated
func UpdateReminder(ctx context.Context, s Reminders, rr ...*systemType.Reminder) error {
	return s.UpdateReminder(ctx, rr...)
}

// UpsertReminder creates new or updates existing one or more Reminders in store
//
// This function is auto-generated
func UpsertReminder(ctx context.Context, s Reminders, rr ...*systemType.Reminder) error {
	return s.UpsertReminder(ctx, rr...)
}

// DeleteReminder deletes one or more Reminders from store
//
// This function is auto-generated
func DeleteReminder(ctx context.Context, s Reminders, rr ...*systemType.Reminder) error {
	return s.DeleteReminder(ctx, rr...)
}

// DeleteReminderByID deletes one or more Reminders from store
//
// This function is auto-generated
func DeleteReminderByID(ctx context.Context, s Reminders, id uint64) error {
	return s.DeleteReminderByID(ctx, id)
}

// TruncateReminders Deletes all Reminders from store
//
// This function is auto-generated
func TruncateReminders(ctx context.Context, s Reminders) error {
	return s.TruncateReminders(ctx)
}

// LookupReminderByID
//
// This function is auto-generated
func LookupReminderByID(ctx context.Context, s Reminders, id uint64) (*systemType.Reminder, error) {
	return s.LookupReminderByID(ctx, id)
}

// SearchReports returns all matching Reports from store
//
// This function is auto-generated
func SearchReports(ctx context.Context, s Reports, f systemType.ReportFilter) (systemType.ReportSet, systemType.ReportFilter, error) {
	return s.SearchReports(ctx, f)
}

// CreateReport creates one or more Reports in store
//
// This function is auto-generated
func CreateReport(ctx context.Context, s Reports, rr ...*systemType.Report) error {
	return s.CreateReport(ctx, rr...)
}

// UpdateReport updates one or more (existing) Reports in store
//
// This function is auto-generated
func UpdateReport(ctx context.Context, s Reports, rr ...*systemType.Report) error {
	return s.UpdateReport(ctx, rr...)
}

// UpsertReport creates new or updates existing one or more Reports in store
//
// This function is auto-generated
func UpsertReport(ctx context.Context, s Reports, rr ...*systemType.Report) error {
	return s.UpsertReport(ctx, rr...)
}

// DeleteReport deletes one or more Reports from store
//
// This function is auto-generated
func DeleteReport(ctx context.Context, s Reports, rr ...*systemType.Report) error {
	return s.DeleteReport(ctx, rr...)
}

// DeleteReportByID deletes one or more Reports from store
//
// This function is auto-generated
func DeleteReportByID(ctx context.Context, s Reports, id uint64) error {
	return s.DeleteReportByID(ctx, id)
}

// TruncateReports Deletes all Reports from store
//
// This function is auto-generated
func TruncateReports(ctx context.Context, s Reports) error {
	return s.TruncateReports(ctx)
}

// LookupReportByID searches for report by ID
//
// It returns report even if deleted
//
// This function is auto-generated
func LookupReportByID(ctx context.Context, s Reports, id uint64) (*systemType.Report, error) {
	return s.LookupReportByID(ctx, id)
}

// LookupReportByHandle searches for report by handle
//
// It returns report if deleted
//
// This function is auto-generated
func LookupReportByHandle(ctx context.Context, s Reports, handle string) (*systemType.Report, error) {
	return s.LookupReportByHandle(ctx, handle)
}

// SearchResourceActivitys returns all matching ResourceActivitys from store
//
// This function is auto-generated
func SearchResourceActivitys(ctx context.Context, s ResourceActivitys, f discoveryType.ResourceActivityFilter) (discoveryType.ResourceActivitySet, discoveryType.ResourceActivityFilter, error) {
	return s.SearchResourceActivitys(ctx, f)
}

// CreateResourceActivity creates one or more ResourceActivitys in store
//
// This function is auto-generated
func CreateResourceActivity(ctx context.Context, s ResourceActivitys, rr ...*discoveryType.ResourceActivity) error {
	return s.CreateResourceActivity(ctx, rr...)
}

// UpdateResourceActivity updates one or more (existing) ResourceActivitys in store
//
// This function is auto-generated
func UpdateResourceActivity(ctx context.Context, s ResourceActivitys, rr ...*discoveryType.ResourceActivity) error {
	return s.UpdateResourceActivity(ctx, rr...)
}

// UpsertResourceActivity creates new or updates existing one or more ResourceActivitys in store
//
// This function is auto-generated
func UpsertResourceActivity(ctx context.Context, s ResourceActivitys, rr ...*discoveryType.ResourceActivity) error {
	return s.UpsertResourceActivity(ctx, rr...)
}

// DeleteResourceActivity deletes one or more ResourceActivitys from store
//
// This function is auto-generated
func DeleteResourceActivity(ctx context.Context, s ResourceActivitys, rr ...*discoveryType.ResourceActivity) error {
	return s.DeleteResourceActivity(ctx, rr...)
}

// DeleteResourceActivityByID deletes one or more ResourceActivitys from store
//
// This function is auto-generated
func DeleteResourceActivityByID(ctx context.Context, s ResourceActivitys, id uint64) error {
	return s.DeleteResourceActivityByID(ctx, id)
}

// TruncateResourceActivitys Deletes all ResourceActivitys from store
//
// This function is auto-generated
func TruncateResourceActivitys(ctx context.Context, s ResourceActivitys) error {
	return s.TruncateResourceActivitys(ctx)
}

// SearchResourceTranslations returns all matching ResourceTranslations from store
//
// This function is auto-generated
func SearchResourceTranslations(ctx context.Context, s ResourceTranslations, f systemType.ResourceTranslationFilter) (systemType.ResourceTranslationSet, systemType.ResourceTranslationFilter, error) {
	return s.SearchResourceTranslations(ctx, f)
}

// CreateResourceTranslation creates one or more ResourceTranslations in store
//
// This function is auto-generated
func CreateResourceTranslation(ctx context.Context, s ResourceTranslations, rr ...*systemType.ResourceTranslation) error {
	return s.CreateResourceTranslation(ctx, rr...)
}

// UpdateResourceTranslation updates one or more (existing) ResourceTranslations in store
//
// This function is auto-generated
func UpdateResourceTranslation(ctx context.Context, s ResourceTranslations, rr ...*systemType.ResourceTranslation) error {
	return s.UpdateResourceTranslation(ctx, rr...)
}

// UpsertResourceTranslation creates new or updates existing one or more ResourceTranslations in store
//
// This function is auto-generated
func UpsertResourceTranslation(ctx context.Context, s ResourceTranslations, rr ...*systemType.ResourceTranslation) error {
	return s.UpsertResourceTranslation(ctx, rr...)
}

// DeleteResourceTranslation deletes one or more ResourceTranslations from store
//
// This function is auto-generated
func DeleteResourceTranslation(ctx context.Context, s ResourceTranslations, rr ...*systemType.ResourceTranslation) error {
	return s.DeleteResourceTranslation(ctx, rr...)
}

// DeleteResourceTranslationByID deletes one or more ResourceTranslations from store
//
// This function is auto-generated
func DeleteResourceTranslationByID(ctx context.Context, s ResourceTranslations, id uint64) error {
	return s.DeleteResourceTranslationByID(ctx, id)
}

// TruncateResourceTranslations Deletes all ResourceTranslations from store
//
// This function is auto-generated
func TruncateResourceTranslations(ctx context.Context, s ResourceTranslations) error {
	return s.TruncateResourceTranslations(ctx)
}

// LookupResourceTranslationByID searches for resource translation by ID
// It also returns deleted resource translations.
//
// This function is auto-generated
func LookupResourceTranslationByID(ctx context.Context, s ResourceTranslations, id uint64) (*systemType.ResourceTranslation, error) {
	return s.LookupResourceTranslationByID(ctx, id)
}

// TransformResource
//
// This function is auto-generated
func TransformResource(ctx context.Context, s ResourceTranslations, lang language.Tag) (map[string]map[string]*locale.ResourceTranslation, error) {
	return s.TransformResource(ctx, lang)
}

// SearchRoles returns all matching Roles from store
//
// This function is auto-generated
func SearchRoles(ctx context.Context, s Roles, f systemType.RoleFilter) (systemType.RoleSet, systemType.RoleFilter, error) {
	return s.SearchRoles(ctx, f)
}

// CreateRole creates one or more Roles in store
//
// This function is auto-generated
func CreateRole(ctx context.Context, s Roles, rr ...*systemType.Role) error {
	return s.CreateRole(ctx, rr...)
}

// UpdateRole updates one or more (existing) Roles in store
//
// This function is auto-generated
func UpdateRole(ctx context.Context, s Roles, rr ...*systemType.Role) error {
	return s.UpdateRole(ctx, rr...)
}

// UpsertRole creates new or updates existing one or more Roles in store
//
// This function is auto-generated
func UpsertRole(ctx context.Context, s Roles, rr ...*systemType.Role) error {
	return s.UpsertRole(ctx, rr...)
}

// DeleteRole deletes one or more Roles from store
//
// This function is auto-generated
func DeleteRole(ctx context.Context, s Roles, rr ...*systemType.Role) error {
	return s.DeleteRole(ctx, rr...)
}

// DeleteRoleByID deletes one or more Roles from store
//
// This function is auto-generated
func DeleteRoleByID(ctx context.Context, s Roles, id uint64) error {
	return s.DeleteRoleByID(ctx, id)
}

// TruncateRoles Deletes all Roles from store
//
// This function is auto-generated
func TruncateRoles(ctx context.Context, s Roles) error {
	return s.TruncateRoles(ctx)
}

// LookupRoleByID searches for role by ID
//
// It returns role even if deleted or suspended
//
// This function is auto-generated
func LookupRoleByID(ctx context.Context, s Roles, id uint64) (*systemType.Role, error) {
	return s.LookupRoleByID(ctx, id)
}

// LookupRoleByHandle searches for role by handle
//
// It returns only valid role (not deleted, not suspended)
//
// This function is auto-generated
func LookupRoleByHandle(ctx context.Context, s Roles, handle string) (*systemType.Role, error) {
	return s.LookupRoleByHandle(ctx, handle)
}

// LookupRoleByName searches for role by name
//
// It returns only valid role (not deleted, not suspended)
//
// This function is auto-generated
func LookupRoleByName(ctx context.Context, s Roles, name string) (*systemType.Role, error) {
	return s.LookupRoleByName(ctx, name)
}

// LookupRoleByProjectIDHandle searches for role by project and handle
//
// It returns only valid role (not deleted, not suspended)
//
// This function is auto-generated
func LookupRoleByProjectIDHandle(ctx context.Context, s Roles, projectID uint64, handle string) (*systemType.Role, error) {
	return s.LookupRoleByProjectIDHandle(ctx, projectID, handle)
}

// LookupRoleByProjectIDName searches for role by project and name
//
// It returns only valid role (not deleted, not suspended)
//
// This function is auto-generated
func LookupRoleByProjectIDName(ctx context.Context, s Roles, projectID uint64, name string) (*systemType.Role, error) {
	return s.LookupRoleByProjectIDName(ctx, projectID, name)
}

// SearchRoleMembers returns all matching RoleMembers from store
//
// This function is auto-generated
func SearchRoleMembers(ctx context.Context, s RoleMembers, f systemType.RoleMemberFilter) (systemType.RoleMemberSet, systemType.RoleMemberFilter, error) {
	return s.SearchRoleMembers(ctx, f)
}

// CreateRoleMember creates one or more RoleMembers in store
//
// This function is auto-generated
func CreateRoleMember(ctx context.Context, s RoleMembers, rr ...*systemType.RoleMember) error {
	return s.CreateRoleMember(ctx, rr...)
}

// UpdateRoleMember updates one or more (existing) RoleMembers in store
//
// This function is auto-generated
func UpdateRoleMember(ctx context.Context, s RoleMembers, rr ...*systemType.RoleMember) error {
	return s.UpdateRoleMember(ctx, rr...)
}

// UpsertRoleMember creates new or updates existing one or more RoleMembers in store
//
// This function is auto-generated
func UpsertRoleMember(ctx context.Context, s RoleMembers, rr ...*systemType.RoleMember) error {
	return s.UpsertRoleMember(ctx, rr...)
}

// DeleteRoleMember deletes one or more RoleMembers from store
//
// This function is auto-generated
func DeleteRoleMember(ctx context.Context, s RoleMembers, rr ...*systemType.RoleMember) error {
	return s.DeleteRoleMember(ctx, rr...)
}

// DeleteRoleMemberByID deletes one or more RoleMembers from store
//
// This function is auto-generated
func DeleteRoleMemberByResourceRoleID(ctx context.Context, s RoleMembers, resource string, roleID uint64) error {
	return s.DeleteRoleMemberByResourceRoleID(ctx, resource, roleID)
}

// TruncateRoleMembers Deletes all RoleMembers from store
//
// This function is auto-generated
func TruncateRoleMembers(ctx context.Context, s RoleMembers) error {
	return s.TruncateRoleMembers(ctx)
}

// TransferRoleMembers
//
// This function is auto-generated
func TransferRoleMembers(ctx context.Context, s RoleMembers, src uint64, dst uint64) error {
	return s.TransferRoleMembers(ctx, src, dst)
}

// CountRoleMembers
//
// This function is auto-generated
func CountRoleMembers(ctx context.Context, s RoleMembers, roleIDs []uint64) (map[uint64]systemType.RoleMemberCount, error) {
	return s.CountRoleMembers(ctx, roleIDs)
}

// SearchSettingValues returns all matching SettingValues from store
//
// This function is auto-generated
func SearchSettingValues(ctx context.Context, s SettingValues, f systemType.SettingsFilter) (systemType.SettingValueSet, systemType.SettingsFilter, error) {
	return s.SearchSettingValues(ctx, f)
}

// CreateSettingValue creates one or more SettingValues in store
//
// This function is auto-generated
func CreateSettingValue(ctx context.Context, s SettingValues, rr ...*systemType.SettingValue) error {
	return s.CreateSettingValue(ctx, rr...)
}

// UpdateSettingValue updates one or more (existing) SettingValues in store
//
// This function is auto-generated
func UpdateSettingValue(ctx context.Context, s SettingValues, rr ...*systemType.SettingValue) error {
	return s.UpdateSettingValue(ctx, rr...)
}

// UpsertSettingValue creates new or updates existing one or more SettingValues in store
//
// This function is auto-generated
func UpsertSettingValue(ctx context.Context, s SettingValues, rr ...*systemType.SettingValue) error {
	return s.UpsertSettingValue(ctx, rr...)
}

// DeleteSettingValue deletes one or more SettingValues from store
//
// This function is auto-generated
func DeleteSettingValue(ctx context.Context, s SettingValues, rr ...*systemType.SettingValue) error {
	return s.DeleteSettingValue(ctx, rr...)
}

// DeleteSettingValueByID deletes one or more SettingValues from store
//
// This function is auto-generated
func DeleteSettingValueByOwnedByName(ctx context.Context, s SettingValues, ownedBy uint64, name string) error {
	return s.DeleteSettingValueByOwnedByName(ctx, ownedBy, name)
}

// TruncateSettingValues Deletes all SettingValues from store
//
// This function is auto-generated
func TruncateSettingValues(ctx context.Context, s SettingValues) error {
	return s.TruncateSettingValues(ctx)
}

// LookupSettingValueByNameOwnedBy searches for settings by name and owner
//
// This function is auto-generated
func LookupSettingValueByNameOwnedBy(ctx context.Context, s SettingValues, name string, ownedBy uint64) (*systemType.SettingValue, error) {
	return s.LookupSettingValueByNameOwnedBy(ctx, name, ownedBy)
}

// SearchTemplates returns all matching Templates from store
//
// This function is auto-generated
func SearchTemplates(ctx context.Context, s Templates, f systemType.TemplateFilter) (systemType.TemplateSet, systemType.TemplateFilter, error) {
	return s.SearchTemplates(ctx, f)
}

// CreateTemplate creates one or more Templates in store
//
// This function is auto-generated
func CreateTemplate(ctx context.Context, s Templates, rr ...*systemType.Template) error {
	return s.CreateTemplate(ctx, rr...)
}

// UpdateTemplate updates one or more (existing) Templates in store
//
// This function is auto-generated
func UpdateTemplate(ctx context.Context, s Templates, rr ...*systemType.Template) error {
	return s.UpdateTemplate(ctx, rr...)
}

// UpsertTemplate creates new or updates existing one or more Templates in store
//
// This function is auto-generated
func UpsertTemplate(ctx context.Context, s Templates, rr ...*systemType.Template) error {
	return s.UpsertTemplate(ctx, rr...)
}

// DeleteTemplate deletes one or more Templates from store
//
// This function is auto-generated
func DeleteTemplate(ctx context.Context, s Templates, rr ...*systemType.Template) error {
	return s.DeleteTemplate(ctx, rr...)
}

// DeleteTemplateByID deletes one or more Templates from store
//
// This function is auto-generated
func DeleteTemplateByID(ctx context.Context, s Templates, id uint64) error {
	return s.DeleteTemplateByID(ctx, id)
}

// TruncateTemplates Deletes all Templates from store
//
// This function is auto-generated
func TruncateTemplates(ctx context.Context, s Templates) error {
	return s.TruncateTemplates(ctx)
}

// LookupTemplateByID searches for template by ID
//
// It also returns deleted templates.
//
// This function is auto-generated
func LookupTemplateByID(ctx context.Context, s Templates, id uint64) (*systemType.Template, error) {
	return s.LookupTemplateByID(ctx, id)
}

// LookupTemplateByHandle searches for template by handle
//
// It returns only valid templates (not deleted)
//
// This function is auto-generated
func LookupTemplateByHandle(ctx context.Context, s Templates, handle string) (*systemType.Template, error) {
	return s.LookupTemplateByHandle(ctx, handle)
}

// SearchTenants returns all matching Tenants from store
//
// This function is auto-generated
func SearchTenants(ctx context.Context, s Tenants, f systemType.TenantFilter) (systemType.TenantSet, systemType.TenantFilter, error) {
	return s.SearchTenants(ctx, f)
}

// CreateTenant creates one or more Tenants in store
//
// This function is auto-generated
func CreateTenant(ctx context.Context, s Tenants, rr ...*systemType.Tenant) error {
	return s.CreateTenant(ctx, rr...)
}

// UpdateTenant updates one or more (existing) Tenants in store
//
// This function is auto-generated
func UpdateTenant(ctx context.Context, s Tenants, rr ...*systemType.Tenant) error {
	return s.UpdateTenant(ctx, rr...)
}

// UpsertTenant creates new or updates existing one or more Tenants in store
//
// This function is auto-generated
func UpsertTenant(ctx context.Context, s Tenants, rr ...*systemType.Tenant) error {
	return s.UpsertTenant(ctx, rr...)
}

// DeleteTenant deletes one or more Tenants from store
//
// This function is auto-generated
func DeleteTenant(ctx context.Context, s Tenants, rr ...*systemType.Tenant) error {
	return s.DeleteTenant(ctx, rr...)
}

// DeleteTenantByID deletes one or more Tenants from store
//
// This function is auto-generated
func DeleteTenantByID(ctx context.Context, s Tenants, id uint64) error {
	return s.DeleteTenantByID(ctx, id)
}

// TruncateTenants Deletes all Tenants from store
//
// This function is auto-generated
func TruncateTenants(ctx context.Context, s Tenants) error {
	return s.TruncateTenants(ctx)
}

// LookupTenantByID searches for tenant by ID
//
// It also returns deleted tenants.
//
// This function is auto-generated
func LookupTenantByID(ctx context.Context, s Tenants, id uint64) (*systemType.Tenant, error) {
	return s.LookupTenantByID(ctx, id)
}

// LookupTenantByHandle searches for tenant by handle
//
// It returns only valid tenants (not deleted)
//
// This function is auto-generated
func LookupTenantByHandle(ctx context.Context, s Tenants, handle string) (*systemType.Tenant, error) {
	return s.LookupTenantByHandle(ctx, handle)
}

// SearchTenantMemberships returns all matching TenantMemberships from store
//
// This function is auto-generated
func SearchTenantMemberships(ctx context.Context, s TenantMemberships, f systemType.TenantMembershipFilter) (systemType.TenantMembershipSet, systemType.TenantMembershipFilter, error) {
	return s.SearchTenantMemberships(ctx, f)
}

// CreateTenantMembership creates one or more TenantMemberships in store
//
// This function is auto-generated
func CreateTenantMembership(ctx context.Context, s TenantMemberships, rr ...*systemType.TenantMembership) error {
	return s.CreateTenantMembership(ctx, rr...)
}

// UpdateTenantMembership updates one or more (existing) TenantMemberships in store
//
// This function is auto-generated
func UpdateTenantMembership(ctx context.Context, s TenantMemberships, rr ...*systemType.TenantMembership) error {
	return s.UpdateTenantMembership(ctx, rr...)
}

// UpsertTenantMembership creates new or updates existing one or more TenantMemberships in store
//
// This function is auto-generated
func UpsertTenantMembership(ctx context.Context, s TenantMemberships, rr ...*systemType.TenantMembership) error {
	return s.UpsertTenantMembership(ctx, rr...)
}

// DeleteTenantMembership deletes one or more TenantMemberships from store
//
// This function is auto-generated
func DeleteTenantMembership(ctx context.Context, s TenantMemberships, rr ...*systemType.TenantMembership) error {
	return s.DeleteTenantMembership(ctx, rr...)
}

// DeleteTenantMembershipByID deletes one or more TenantMemberships from store
//
// This function is auto-generated
func DeleteTenantMembershipByID(ctx context.Context, s TenantMemberships, id uint64) error {
	return s.DeleteTenantMembershipByID(ctx, id)
}

// TruncateTenantMemberships Deletes all TenantMemberships from store
//
// This function is auto-generated
func TruncateTenantMemberships(ctx context.Context, s TenantMemberships) error {
	return s.TruncateTenantMemberships(ctx)
}

// LookupTenantMembershipByID searches for tenant membership by ID
//
// This function is auto-generated
func LookupTenantMembershipByID(ctx context.Context, s TenantMemberships, id uint64) (*systemType.TenantMembership, error) {
	return s.LookupTenantMembershipByID(ctx, id)
}

// LookupTenantMembershipByUserID searches for tenant membership by user
//
// Hot path: called at token issuance to resolve tenantID.
//
// This function is auto-generated
func LookupTenantMembershipByUserID(ctx context.Context, s TenantMemberships, userID uint64) (*systemType.TenantMembership, error) {
	return s.LookupTenantMembershipByUserID(ctx, userID)
}

// LookupTenantMembershipByTenantIDUserID searches for tenant membership by tenant and user
//
// This function is auto-generated
func LookupTenantMembershipByTenantIDUserID(ctx context.Context, s TenantMemberships, tenantID uint64, userID uint64) (*systemType.TenantMembership, error) {
	return s.LookupTenantMembershipByTenantIDUserID(ctx, tenantID, userID)
}

// SearchUsers returns all matching Users from store
//
// This function is auto-generated
func SearchUsers(ctx context.Context, s Users, f systemType.UserFilter) (systemType.UserSet, systemType.UserFilter, error) {
	return s.SearchUsers(ctx, f)
}

// CreateUser creates one or more Users in store
//
// This function is auto-generated
func CreateUser(ctx context.Context, s Users, rr ...*systemType.User) error {
	return s.CreateUser(ctx, rr...)
}

// UpdateUser updates one or more (existing) Users in store
//
// This function is auto-generated
func UpdateUser(ctx context.Context, s Users, rr ...*systemType.User) error {
	return s.UpdateUser(ctx, rr...)
}

// UpsertUser creates new or updates existing one or more Users in store
//
// This function is auto-generated
func UpsertUser(ctx context.Context, s Users, rr ...*systemType.User) error {
	return s.UpsertUser(ctx, rr...)
}

// DeleteUser deletes one or more Users from store
//
// This function is auto-generated
func DeleteUser(ctx context.Context, s Users, rr ...*systemType.User) error {
	return s.DeleteUser(ctx, rr...)
}

// DeleteUserByID deletes one or more Users from store
//
// This function is auto-generated
func DeleteUserByID(ctx context.Context, s Users, id uint64) error {
	return s.DeleteUserByID(ctx, id)
}

// TruncateUsers Deletes all Users from store
//
// This function is auto-generated
func TruncateUsers(ctx context.Context, s Users) error {
	return s.TruncateUsers(ctx)
}

// LookupUserByID searches for user by ID
//
// It returns user even if deleted or suspended
//
// This function is auto-generated
func LookupUserByID(ctx context.Context, s Users, id uint64) (*systemType.User, error) {
	return s.LookupUserByID(ctx, id)
}

// LookupUserByEmail searches for user by email
//
// It returns only valid user (not deleted, not suspended)
//
// This function is auto-generated
func LookupUserByEmail(ctx context.Context, s Users, email string) (*systemType.User, error) {
	return s.LookupUserByEmail(ctx, email)
}

// LookupUserByHandle searches for user by handle
//
// It returns only valid user (not deleted, not suspended)
//
// This function is auto-generated
func LookupUserByHandle(ctx context.Context, s Users, handle string) (*systemType.User, error) {
	return s.LookupUserByHandle(ctx, handle)
}

// LookupUserByUsername searches for user by username
//
// It returns only valid user (not deleted, not suspended)
//
// This function is auto-generated
func LookupUserByUsername(ctx context.Context, s Users, username string) (*systemType.User, error) {
	return s.LookupUserByUsername(ctx, username)
}

// CountUsers
//
// This function is auto-generated
func CountUsers(ctx context.Context, s Users, u systemType.UserFilter) (uint, error) {
	return s.CountUsers(ctx, u)
}

// SystemStats
//
// This function is auto-generated
func SystemStats(ctx context.Context, s Users, r systemType.SystemStatsRange) (*systemType.SystemStatsRaw, error) {
	return s.SystemStats(ctx, r)
}

// SystemStatsResourceDetail
//
// This function is auto-generated
func SystemStatsResourceDetail(ctx context.Context, s Users, resource string, r systemType.SystemStatsRange) (*systemType.SystemStatsDetailRaw, error) {
	return s.SystemStatsResourceDetail(ctx, resource, r)
}

// SystemStatsEvents
//
// This function is auto-generated
func SystemStatsEvents(ctx context.Context, s Users, kind string, r systemType.SystemStatsRange) (*systemType.SystemStatsEventsRaw, error) {
	return s.SystemStatsEvents(ctx, kind, r)
}

// SearchUserGroups returns all matching UserGroups from store
//
// This function is auto-generated
func SearchUserGroups(ctx context.Context, s UserGroups, f systemType.UserGroupFilter) (systemType.UserGroupSet, systemType.UserGroupFilter, error) {
	return s.SearchUserGroups(ctx, f)
}

// CreateUserGroup creates one or more UserGroups in store
//
// This function is auto-generated
func CreateUserGroup(ctx context.Context, s UserGroups, rr ...*systemType.UserGroup) error {
	return s.CreateUserGroup(ctx, rr...)
}

// UpdateUserGroup updates one or more (existing) UserGroups in store
//
// This function is auto-generated
func UpdateUserGroup(ctx context.Context, s UserGroups, rr ...*systemType.UserGroup) error {
	return s.UpdateUserGroup(ctx, rr...)
}

// UpsertUserGroup creates new or updates existing one or more UserGroups in store
//
// This function is auto-generated
func UpsertUserGroup(ctx context.Context, s UserGroups, rr ...*systemType.UserGroup) error {
	return s.UpsertUserGroup(ctx, rr...)
}

// DeleteUserGroup deletes one or more UserGroups from store
//
// This function is auto-generated
func DeleteUserGroup(ctx context.Context, s UserGroups, rr ...*systemType.UserGroup) error {
	return s.DeleteUserGroup(ctx, rr...)
}

// DeleteUserGroupByID deletes one or more UserGroups from store
//
// This function is auto-generated
func DeleteUserGroupByID(ctx context.Context, s UserGroups, id uint64) error {
	return s.DeleteUserGroupByID(ctx, id)
}

// TruncateUserGroups Deletes all UserGroups from store
//
// This function is auto-generated
func TruncateUserGroups(ctx context.Context, s UserGroups) error {
	return s.TruncateUserGroups(ctx)
}

// LookupUserGroupByID searches for user group by ID
//
// It returns user group even if deleted or suspended
//
// This function is auto-generated
func LookupUserGroupByID(ctx context.Context, s UserGroups, id uint64) (*systemType.UserGroup, error) {
	return s.LookupUserGroupByID(ctx, id)
}

// LookupUserGroupByHandle searches for user group by handle
//
// It returns only valid user group (not deleted, not suspended)
//
// This function is auto-generated
func LookupUserGroupByHandle(ctx context.Context, s UserGroups, handle string) (*systemType.UserGroup, error) {
	return s.LookupUserGroupByHandle(ctx, handle)
}

// CountUserGroupMembers
//
// This function is auto-generated
func CountUserGroupMembers(ctx context.Context, s UserGroups, userGroupIDs []uint64) (map[uint64]uint, error) {
	return s.CountUserGroupMembers(ctx, userGroupIDs)
}
