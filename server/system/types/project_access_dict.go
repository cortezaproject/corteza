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
// Govern; personal data groups and field classifications are edited where
// the sensitive data register is.
var (
	ProjectPolicySections              = []string{"context.policies"}
	ProjectSensitiveDataSections       = []string{"context.sensitiveData", "govern.sensitiveData"}
	ProjectRiskSections                = []string{"context.riskScenarios", "govern.riskScenarios"}
	ProjectAiSystemSections            = []string{"govern.aiSystems"}
	ProjectKnowledgeRegisterSections   = []string{"govern.knowledgeBases"}
	ProjectPersonalDataGroupSections   = []string{"context.sensitiveData", "govern.sensitiveData"}
	ProjectFieldClassificationSections = []string{"context.sensitiveData", "govern.sensitiveData"}
)

func (r ProjectFieldClassification) Dict() map[string]interface{} {
	return projectaccess.DictOfSections(r.ProjectID, map[string]interface{}{"ID": r.ID}, ProjectFieldClassificationSections...)
}

func (r ProjectPersonalDataGroup) Dict() map[string]interface{} {
	return projectaccess.DictOfSections(r.ProjectID, map[string]interface{}{"ID": r.ID}, ProjectPersonalDataGroupSections...)
}

func (r ProjectKnowledgeRegister) Dict() map[string]interface{} {
	return projectaccess.DictOfSections(r.ProjectID, map[string]interface{}{"ID": r.ID}, ProjectKnowledgeRegisterSections...)
}

func (r ProjectAiSystem) Dict() map[string]interface{} {
	return projectaccess.DictOfSections(r.ProjectID, map[string]interface{}{"ID": r.ID}, ProjectAiSystemSections...)
}

func (r ProjectIncident) Dict() map[string]interface{} {
	return projectaccess.Dict(r.ProjectID, map[string]interface{}{"ID": r.ID})
}

func (r ProjectFeature) Dict() map[string]interface{} {
	return projectaccess.Dict(r.ProjectID, map[string]interface{}{"ID": r.ID})
}

func (r ProjectPrivacy) Dict() map[string]interface{} {
	return projectaccess.Dict(r.ProjectID, map[string]interface{}{"ID": r.ID})
}

func (r ProjectTask) Dict() map[string]interface{} {
	return projectaccess.Dict(r.ProjectID, map[string]interface{}{"ID": r.ID})
}

func (r ProjectReview) Dict() map[string]interface{} {
	return projectaccess.Dict(r.ProjectID, map[string]interface{}{"ID": r.ID})
}

func (r ProjectBacklogItem) Dict() map[string]interface{} {
	return projectaccess.Dict(r.ProjectID, map[string]interface{}{"ID": r.ID})
}

func (r Agent) Dict() map[string]interface{} {
	return projectaccess.Dict(r.ProjectID, map[string]interface{}{"ID": r.ID})
}

func (r Chatbot) Dict() map[string]interface{} {
	return projectaccess.Dict(r.ProjectID, map[string]interface{}{"ID": r.ID})
}

func (r ConfiguredConnection) Dict() map[string]interface{} {
	return projectaccess.Dict(r.ProjectID, map[string]interface{}{"ID": r.ID})
}

func (r KnowledgeBase) Dict() map[string]interface{} {
	return projectaccess.Dict(r.ProjectID, map[string]interface{}{"ID": r.ID})
}

func (r Role) Dict() map[string]interface{} {
	return projectaccess.Dict(r.ProjectID, map[string]interface{}{"ID": r.ID})
}

// Dict exposes a user's co-workers: whoever works on a project the user is a
// member or end-user of reads them.
func (u User) Dict() map[string]interface{} {
	return projectaccess.DictOfUser(u.ID, map[string]interface{}{"ID": u.ID})
}
