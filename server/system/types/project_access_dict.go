package types

import "github.com/crusttech/human/server/pkg/projectaccess"

// The Dict of every kind that belongs to a project: who works on it, for the
// contextual project-member and project-builder roles (pkg/projectaccess).

func (r ProjectPolicy) Dict() map[string]interface{} {
	return projectaccess.DictOfSections(r.ProjectID, map[string]interface{}{"ID": r.ID}, ProjectPolicySections...)
}

func (r ProjectSensitiveData) Dict() map[string]interface{} {
	return projectaccess.DictOfSections(r.ProjectID, map[string]interface{}{"ID": r.ID}, ProjectSensitiveDataSections...)
}

func (r ProjectRiskFramework) Dict() map[string]interface{} {
	return projectaccess.DictOfSections(r.ProjectID, map[string]interface{}{"ID": r.ID}, ProjectRiskSections...)
}

func (r ProjectFriaScenario) Dict() map[string]interface{} {
	return projectaccess.DictOfSections(r.ProjectID, map[string]interface{}{"ID": r.ID}, ProjectRiskSections...)
}

// The console sections each governance kind is edited in; edit on any of
// them lets a project role write it. Risk scenarios and the sensitive data
// register are one register each, shown under Policies and Risk and under
// Govern.
var (
	ProjectPolicySections             = []string{"context.policies"}
	ProjectSensitiveDataSections      = []string{"context.sensitiveData", "govern.sensitiveData"}
	ProjectRiskSections               = []string{"context.riskScenarios", "govern.riskScenarios"}
	ProjectAiSystemSections           = []string{"govern.aiSystems"}
	ProjectDpiaSections               = []string{"govern.dpia"}
	ProjectKnowledgeRegisterSections  = []string{"govern.knowledgeBases"}
	ProjectRuntimeEnforcementSections = []string{"govern.runtimeEnforcement"}
	ProjectCdnSections                = []string{"setup.cdn"}
	ProjectMonitoringRuleSections     = []string{"govern.monitoringRules"}
	ProjectPrivacyNoticeSections      = []string{"context.privacyNotice", "govern.privacyNotice"}
)

// The Build sections each kind is shown in; read on one of them lets a project
// role see it. Knowledge bases are an agent's sources and a Govern register,
// connections are configured in Build and permitted in Setup, and end-user
// roles carry the end users and the permission matrix.
var (
	AgentSections                = []string{"build.agents"}
	ChatbotSections              = []string{"build.chatbots"}
	KnowledgeBaseSections        = []string{"build.agents", "govern.knowledgeBases"}
	ConfiguredConnectionSections = []string{"build.connections", "setup.connections"}
	RoleSections                 = []string{"build.roles", "build.users", "build.permissions"}
	AutomationSections           = []string{"build.automations"}
	AuthClientSections           = []string{"build.clients"}
	UserGroupSections            = []string{"build.userGroups", "build.roles", "build.users"}
	ExternalFormSections         = []string{"build.externalForms"}
	PwaSections                  = []string{"build.pwa"}
)

// UserGroupEditSections are the sections whose editors manage a project's user
// groups, on every version; the groups are read wherever roles and end users
// are shown.
var UserGroupEditSections = []string{"build.userGroups"}

// EndUserEditSections are the sections whose editors manage a project's
// end-users and record privacy notice acceptances for them, on every version.
var EndUserEditSections = []string{"build.users"}

// ProjectResourceSections are, by RBAC resource type, the console sections a
// project kind is shown in; read on one of them lets a project role see it.
var ProjectResourceSections = map[string][]string{
	AgentResourceType:                     AgentSections,
	ChatbotResourceType:                   ChatbotSections,
	KnowledgeBaseResourceType:             KnowledgeBaseSections,
	ConfiguredConnectionResourceType:      ConfiguredConnectionSections,
	RoleResourceType:                      RoleSections,
	"corteza::automation:workflow":        AutomationSections,
	"corteza::automation:ng-automation":   AutomationSections,
	ProjectPolicyResourceType:             ProjectPolicySections,
	ProjectSensitiveDataResourceType:      ProjectSensitiveDataSections,
	ProjectRiskFrameworkResourceType:      ProjectRiskSections,
	ProjectFriaScenarioResourceType:       ProjectRiskSections,
	ProjectAiSystemResourceType:           ProjectAiSystemSections,
	ProjectDpiaResourceType:               ProjectDpiaSections,
	ProjectKnowledgeRegisterResourceType:  ProjectKnowledgeRegisterSections,
	ProjectRuntimeEnforcementResourceType: ProjectRuntimeEnforcementSections,
	ProjectMonitoringRuleResourceType:     ProjectMonitoringRuleSections,
	ProjectRequestResourceType:            ProjectRequestSections,
	ProjectSubmissionResourceType:         ProjectSubmissionSections,
	AuthClientResourceType:                AuthClientSections,
	UserGroupResourceType:                 UserGroupSections,
	ProjectExternalFormResourceType:       ExternalFormSections,
	ProjectPwaResourceType:                PwaSections,
	ProjectCdnResourceType:                ProjectCdnSections,
}

func (r ProjectKnowledgeRegister) Dict() map[string]interface{} {
	return projectaccess.DictOfSections(r.ProjectID, map[string]interface{}{"ID": r.ID}, ProjectKnowledgeRegisterSections...)
}

func (r ProjectRuntimeEnforcement) Dict() map[string]interface{} {
	return projectaccess.DictOfSections(r.ProjectID, map[string]interface{}{"ID": r.ID}, ProjectRuntimeEnforcementSections...)
}

func (r ProjectMonitoringRule) Dict() map[string]interface{} {
	return projectaccess.DictOfSections(r.ProjectID, map[string]interface{}{"ID": r.ID}, ProjectMonitoringRuleSections...)
}

func (r ProjectAiSystem) Dict() map[string]interface{} {
	return projectaccess.DictOfSections(r.ProjectID, map[string]interface{}{"ID": r.ID}, ProjectAiSystemSections...)
}

func (r ProjectDpia) Dict() map[string]interface{} {
	return projectaccess.DictOfSections(r.ProjectID, map[string]interface{}{"ID": r.ID}, ProjectDpiaSections...)
}

// ProjectRequestSections are the Manage sections requests are shown in, one
// per type.
var ProjectRequestSections = []string{
	"manage.incidents", "manage.features", "manage.privacy",
	"manage.tasks", "manage.reviews", "manage.backlog",
}

// Dict is the request's by the section of its type.
func (r ProjectRequest) Dict() map[string]interface{} {
	return projectaccess.DictOfChainSections(r.ProjectID, map[string]interface{}{"ID": r.ID}, r.Section())
}

// ProjectSubmissionSections are the Comply sections submissions are worked
// in, one per regime built.
var ProjectSubmissionSections = []string{"comply.euAiAct", "comply.iso42001", "comply.gdpr", "comply.nistAiRmf"}

// Dict is the submission's by the section of its regime.
func (r ProjectSubmission) Dict() map[string]interface{} {
	return projectaccess.DictOfChainSections(r.ProjectID, map[string]interface{}{"ID": r.ID}, r.Section())
}

func (r ProjectExternalForm) Dict() map[string]interface{} {
	return projectaccess.DictOfBuildSections(r.ProjectID, map[string]interface{}{"ID": r.ID}, ExternalFormSections...)
}

func (r ProjectPwa) Dict() map[string]interface{} {
	return projectaccess.DictOfBuildSections(r.ProjectID, map[string]interface{}{"ID": r.ID}, PwaSections...)
}

func (r ProjectCdn) Dict() map[string]interface{} {
	return projectaccess.DictOfSections(r.ProjectID, map[string]interface{}{"ID": r.ID}, ProjectCdnSections...)
}

func (r Agent) Dict() map[string]interface{} {
	return projectaccess.DictOfBuildSections(r.ProjectID, map[string]interface{}{"ID": r.ID}, AgentSections...)
}

func (r Chatbot) Dict() map[string]interface{} {
	return projectaccess.DictOfBuildSections(r.ProjectID, map[string]interface{}{"ID": r.ID}, ChatbotSections...)
}

func (r ConfiguredConnection) Dict() map[string]interface{} {
	return projectaccess.DictOfBuildSections(r.ProjectID, map[string]interface{}{"ID": r.ID}, ConfiguredConnectionSections...)
}

func (r KnowledgeBase) Dict() map[string]interface{} {
	return projectaccess.DictOfBuildSections(r.ProjectID, map[string]interface{}{"ID": r.ID}, KnowledgeBaseSections...)
}

// Dict is a project group's by its chain: read wherever roles and end users are
// shown, managed by the editors of Build › User groups.
func (r UserGroup) Dict() map[string]interface{} {
	return projectaccess.DictOfChainSections(r.ProjectID, map[string]interface{}{"ID": r.ID}, UserGroupSections...)
}

func (r Role) Dict() map[string]interface{} {
	return projectaccess.DictOfBuildSections(r.ProjectID, map[string]interface{}{"ID": r.ID}, RoleSections...)
}

// Dict exposes a user's co-workers: whoever works on a project the user is a
// member or end-user of reads them.
func (u User) Dict() map[string]interface{} {
	return projectaccess.DictOfUser(u.ID, map[string]interface{}{"ID": u.ID})
}
