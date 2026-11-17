package types

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//

type (
	AttachmentSet                  []*Attachment
	ApplicationSet                 []*Application
	ApigwRouteSet                  []*ApigwRoute
	ApigwFilterSet                 []*ApigwFilter
	AuthClientSet                  []*AuthClient
	AuthConfirmedClientSet         []*AuthConfirmedClient
	AuthSessionSet                 []*AuthSession
	AuthOa2tokenSet                []*AuthOa2token
	CredentialSet                  []*Credential
	QueueSet                       []*Queue
	QueueMessageSet                []*QueueMessage
	ReminderSet                    []*Reminder
	NotificationSet                []*Notification
	ReportSet                      []*Report
	ResourceTranslationSet         []*ResourceTranslation
	RoleSet                        []*Role
	RoleMemberSet                  []*RoleMember
	UserGroupSet                   []*UserGroup
	SettingValueSet                []*SettingValue
	TemplateSet                    []*Template
	UserSet                        []*User
	DalConnectionSet               []*DalConnection
	DalSchemaAlterationSet         []*DalSchemaAlteration
	ConnectionSet                  []*Connection
	ConfiguredConnectionSet        []*ConfiguredConnection
	LlmProviderSet                 []*LlmProvider
	LlmUsageSet                    []*LlmUsage
	McpSessionSet                  []*McpSession
	McpToolCallSet                 []*McpToolCall
	AgentSet                       []*Agent
	AiConversationSet              []*AiConversation
	KnowledgeBaseSet               []*KnowledgeBase
	KnowledgeSourceSet             []*KnowledgeSource
	KnowledgePassageSet            []*KnowledgePassage
	LabelDefinitionSet             []*LabelDefinition
	ChatbotSet                     []*Chatbot
	ChatbotSessionSet              []*ChatbotSession
	ChatbotSessionStepSet          []*ChatbotSessionStep
	ChatbotSessionHandoffSet       []*ChatbotSessionHandoff
	TenantSet                      []*Tenant
	TenantMembershipSet            []*TenantMembership
	ProjectSet                     []*Project
	ProjectMemberSet               []*ProjectMember
	ProjectAiSystemSet             []*ProjectAiSystem
	ProjectAiSystemEntrySet        []*ProjectAiSystemEntry
	ProjectFriaScenarioSet         []*ProjectFriaScenario
	ProjectPolicySet               []*ProjectPolicy
	ProjectSensitiveDataSet        []*ProjectSensitiveData
	ProjectDpiaSet                 []*ProjectDpia
	ProjectExternalFormSet         []*ProjectExternalForm
	ProjectPwaSet                  []*ProjectPwa
	ProjectCdnSet                  []*ProjectCdn
	ProjectKnowledgeRegisterSet    []*ProjectKnowledgeRegister
	ProjectRuntimeEnforcementSet   []*ProjectRuntimeEnforcement
	ProjectMonitoringRuleSet       []*ProjectMonitoringRule
	ProjectMonitoringRuleMatchSet  []*ProjectMonitoringRuleMatch
	ProjectMonitoringRuleFiringSet []*ProjectMonitoringRuleFiring
	ProjectRiskFrameworkSet        []*ProjectRiskFramework
	ProjectRequestSet              []*ProjectRequest
	ProjectRequestPersonSet        []*ProjectRequestPerson
	ProjectRequestMessageSet       []*ProjectRequestMessage
	ChatRoomSet                    []*ChatRoom
	ChatMemberSet                  []*ChatMember
	ChatMessageSet                 []*ChatMessage
	ChatReactionSet                []*ChatReaction
	ProjectSubmissionSet           []*ProjectSubmission
	ProjectPrivacyNoticeSet        []*ProjectPrivacyNotice
	ProjectEndUserSet              []*ProjectEndUser
	ProjectPrivacyNoticeVersionSet []*ProjectPrivacyNoticeVersion
	DmlConnectionSet               []*DmlConnection
	DmlMappingSet                  []*DmlMapping
	DmlImportRunSet                []*DmlImportRun
	ApigwProfilerHitSet            []*ApigwProfilerHit
	ApigwProfilerAggregationSet    []*ApigwProfilerAggregation
	DmlColumnMapSet                []*DmlColumnMap
)

func (set AttachmentSet) Walk(w func(*Attachment) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set AttachmentSet) Filter(f func(*Attachment) (bool, error)) (out AttachmentSet, err error) {
	var ok bool
	out = AttachmentSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set AttachmentSet) FindByID(ID uint64) *Attachment {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set AttachmentSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ApplicationSet) Walk(w func(*Application) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ApplicationSet) Filter(f func(*Application) (bool, error)) (out ApplicationSet, err error) {
	var ok bool
	out = ApplicationSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ApplicationSet) FindByID(ID uint64) *Application {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ApplicationSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ApigwRouteSet) Walk(w func(*ApigwRoute) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ApigwRouteSet) Filter(f func(*ApigwRoute) (bool, error)) (out ApigwRouteSet, err error) {
	var ok bool
	out = ApigwRouteSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ApigwRouteSet) FindByID(ID uint64) *ApigwRoute {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ApigwRouteSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ApigwFilterSet) Walk(w func(*ApigwFilter) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ApigwFilterSet) Filter(f func(*ApigwFilter) (bool, error)) (out ApigwFilterSet, err error) {
	var ok bool
	out = ApigwFilterSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ApigwFilterSet) FindByID(ID uint64) *ApigwFilter {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ApigwFilterSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set AuthClientSet) Walk(w func(*AuthClient) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set AuthClientSet) Filter(f func(*AuthClient) (bool, error)) (out AuthClientSet, err error) {
	var ok bool
	out = AuthClientSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set AuthClientSet) FindByID(ID uint64) *AuthClient {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set AuthClientSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set AuthConfirmedClientSet) Walk(w func(*AuthConfirmedClient) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set AuthConfirmedClientSet) Filter(f func(*AuthConfirmedClient) (bool, error)) (out AuthConfirmedClientSet, err error) {
	var ok bool
	out = AuthConfirmedClientSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set AuthSessionSet) Walk(w func(*AuthSession) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set AuthSessionSet) Filter(f func(*AuthSession) (bool, error)) (out AuthSessionSet, err error) {
	var ok bool
	out = AuthSessionSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set AuthOa2tokenSet) Walk(w func(*AuthOa2token) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set AuthOa2tokenSet) Filter(f func(*AuthOa2token) (bool, error)) (out AuthOa2tokenSet, err error) {
	var ok bool
	out = AuthOa2tokenSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set AuthOa2tokenSet) FindByID(ID uint64) *AuthOa2token {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set AuthOa2tokenSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set CredentialSet) Walk(w func(*Credential) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set CredentialSet) Filter(f func(*Credential) (bool, error)) (out CredentialSet, err error) {
	var ok bool
	out = CredentialSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set CredentialSet) FindByID(ID uint64) *Credential {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set CredentialSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set QueueSet) Walk(w func(*Queue) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set QueueSet) Filter(f func(*Queue) (bool, error)) (out QueueSet, err error) {
	var ok bool
	out = QueueSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set QueueSet) FindByID(ID uint64) *Queue {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set QueueSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set QueueMessageSet) Walk(w func(*QueueMessage) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set QueueMessageSet) Filter(f func(*QueueMessage) (bool, error)) (out QueueMessageSet, err error) {
	var ok bool
	out = QueueMessageSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ReminderSet) Walk(w func(*Reminder) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ReminderSet) Filter(f func(*Reminder) (bool, error)) (out ReminderSet, err error) {
	var ok bool
	out = ReminderSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ReminderSet) FindByID(ID uint64) *Reminder {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ReminderSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set NotificationSet) Walk(w func(*Notification) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set NotificationSet) Filter(f func(*Notification) (bool, error)) (out NotificationSet, err error) {
	var ok bool
	out = NotificationSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set NotificationSet) FindByID(ID uint64) *Notification {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set NotificationSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ReportSet) Walk(w func(*Report) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ReportSet) Filter(f func(*Report) (bool, error)) (out ReportSet, err error) {
	var ok bool
	out = ReportSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ReportSet) FindByID(ID uint64) *Report {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ReportSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ResourceTranslationSet) Walk(w func(*ResourceTranslation) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ResourceTranslationSet) Filter(f func(*ResourceTranslation) (bool, error)) (out ResourceTranslationSet, err error) {
	var ok bool
	out = ResourceTranslationSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ResourceTranslationSet) FindByID(ID uint64) *ResourceTranslation {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ResourceTranslationSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set RoleSet) Walk(w func(*Role) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set RoleSet) Filter(f func(*Role) (bool, error)) (out RoleSet, err error) {
	var ok bool
	out = RoleSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set RoleSet) FindByID(ID uint64) *Role {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set RoleSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set RoleMemberSet) Walk(w func(*RoleMember) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set RoleMemberSet) Filter(f func(*RoleMember) (bool, error)) (out RoleMemberSet, err error) {
	var ok bool
	out = RoleMemberSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set UserGroupSet) Walk(w func(*UserGroup) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set UserGroupSet) Filter(f func(*UserGroup) (bool, error)) (out UserGroupSet, err error) {
	var ok bool
	out = UserGroupSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set UserGroupSet) FindByID(ID uint64) *UserGroup {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set UserGroupSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set SettingValueSet) Walk(w func(*SettingValue) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set SettingValueSet) Filter(f func(*SettingValue) (bool, error)) (out SettingValueSet, err error) {
	var ok bool
	out = SettingValueSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set TemplateSet) Walk(w func(*Template) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set TemplateSet) Filter(f func(*Template) (bool, error)) (out TemplateSet, err error) {
	var ok bool
	out = TemplateSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set TemplateSet) FindByID(ID uint64) *Template {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set TemplateSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set UserSet) Walk(w func(*User) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set UserSet) Filter(f func(*User) (bool, error)) (out UserSet, err error) {
	var ok bool
	out = UserSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set UserSet) FindByID(ID uint64) *User {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set UserSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set DalConnectionSet) Walk(w func(*DalConnection) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set DalConnectionSet) Filter(f func(*DalConnection) (bool, error)) (out DalConnectionSet, err error) {
	var ok bool
	out = DalConnectionSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set DalConnectionSet) FindByID(ID uint64) *DalConnection {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set DalConnectionSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set DalSchemaAlterationSet) Walk(w func(*DalSchemaAlteration) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set DalSchemaAlterationSet) Filter(f func(*DalSchemaAlteration) (bool, error)) (out DalSchemaAlterationSet, err error) {
	var ok bool
	out = DalSchemaAlterationSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set DalSchemaAlterationSet) FindByID(ID uint64) *DalSchemaAlteration {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set DalSchemaAlterationSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ConnectionSet) Walk(w func(*Connection) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ConnectionSet) Filter(f func(*Connection) (bool, error)) (out ConnectionSet, err error) {
	var ok bool
	out = ConnectionSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ConnectionSet) FindByID(ID uint64) *Connection {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ConnectionSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ConfiguredConnectionSet) Walk(w func(*ConfiguredConnection) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ConfiguredConnectionSet) Filter(f func(*ConfiguredConnection) (bool, error)) (out ConfiguredConnectionSet, err error) {
	var ok bool
	out = ConfiguredConnectionSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ConfiguredConnectionSet) FindByID(ID uint64) *ConfiguredConnection {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ConfiguredConnectionSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set LlmProviderSet) Walk(w func(*LlmProvider) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set LlmProviderSet) Filter(f func(*LlmProvider) (bool, error)) (out LlmProviderSet, err error) {
	var ok bool
	out = LlmProviderSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set LlmProviderSet) FindByID(ID uint64) *LlmProvider {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set LlmProviderSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set LlmUsageSet) Walk(w func(*LlmUsage) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set LlmUsageSet) Filter(f func(*LlmUsage) (bool, error)) (out LlmUsageSet, err error) {
	var ok bool
	out = LlmUsageSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set LlmUsageSet) FindByID(ID uint64) *LlmUsage {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set LlmUsageSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set McpSessionSet) Walk(w func(*McpSession) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set McpSessionSet) Filter(f func(*McpSession) (bool, error)) (out McpSessionSet, err error) {
	var ok bool
	out = McpSessionSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set McpSessionSet) FindByID(ID uint64) *McpSession {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set McpSessionSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set McpToolCallSet) Walk(w func(*McpToolCall) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set McpToolCallSet) Filter(f func(*McpToolCall) (bool, error)) (out McpToolCallSet, err error) {
	var ok bool
	out = McpToolCallSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set McpToolCallSet) FindByID(ID uint64) *McpToolCall {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set McpToolCallSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set AgentSet) Walk(w func(*Agent) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set AgentSet) Filter(f func(*Agent) (bool, error)) (out AgentSet, err error) {
	var ok bool
	out = AgentSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set AgentSet) FindByID(ID uint64) *Agent {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set AgentSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set AiConversationSet) Walk(w func(*AiConversation) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set AiConversationSet) Filter(f func(*AiConversation) (bool, error)) (out AiConversationSet, err error) {
	var ok bool
	out = AiConversationSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set AiConversationSet) FindByID(ID uint64) *AiConversation {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set AiConversationSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set KnowledgeBaseSet) Walk(w func(*KnowledgeBase) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set KnowledgeBaseSet) Filter(f func(*KnowledgeBase) (bool, error)) (out KnowledgeBaseSet, err error) {
	var ok bool
	out = KnowledgeBaseSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set KnowledgeBaseSet) FindByID(ID uint64) *KnowledgeBase {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set KnowledgeBaseSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set KnowledgeSourceSet) Walk(w func(*KnowledgeSource) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set KnowledgeSourceSet) Filter(f func(*KnowledgeSource) (bool, error)) (out KnowledgeSourceSet, err error) {
	var ok bool
	out = KnowledgeSourceSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set KnowledgeSourceSet) FindByID(ID uint64) *KnowledgeSource {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set KnowledgeSourceSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set KnowledgePassageSet) Walk(w func(*KnowledgePassage) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set KnowledgePassageSet) Filter(f func(*KnowledgePassage) (bool, error)) (out KnowledgePassageSet, err error) {
	var ok bool
	out = KnowledgePassageSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set KnowledgePassageSet) FindByID(ID uint64) *KnowledgePassage {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set KnowledgePassageSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set LabelDefinitionSet) Walk(w func(*LabelDefinition) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set LabelDefinitionSet) Filter(f func(*LabelDefinition) (bool, error)) (out LabelDefinitionSet, err error) {
	var ok bool
	out = LabelDefinitionSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set LabelDefinitionSet) FindByID(ID uint64) *LabelDefinition {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set LabelDefinitionSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ChatbotSet) Walk(w func(*Chatbot) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ChatbotSet) Filter(f func(*Chatbot) (bool, error)) (out ChatbotSet, err error) {
	var ok bool
	out = ChatbotSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ChatbotSet) FindByID(ID uint64) *Chatbot {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ChatbotSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ChatbotSessionSet) Walk(w func(*ChatbotSession) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ChatbotSessionSet) Filter(f func(*ChatbotSession) (bool, error)) (out ChatbotSessionSet, err error) {
	var ok bool
	out = ChatbotSessionSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ChatbotSessionSet) FindByID(ID uint64) *ChatbotSession {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ChatbotSessionSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ChatbotSessionStepSet) Walk(w func(*ChatbotSessionStep) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ChatbotSessionStepSet) Filter(f func(*ChatbotSessionStep) (bool, error)) (out ChatbotSessionStepSet, err error) {
	var ok bool
	out = ChatbotSessionStepSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ChatbotSessionStepSet) FindByID(ID uint64) *ChatbotSessionStep {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ChatbotSessionStepSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ChatbotSessionHandoffSet) Walk(w func(*ChatbotSessionHandoff) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ChatbotSessionHandoffSet) Filter(f func(*ChatbotSessionHandoff) (bool, error)) (out ChatbotSessionHandoffSet, err error) {
	var ok bool
	out = ChatbotSessionHandoffSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ChatbotSessionHandoffSet) FindByID(ID uint64) *ChatbotSessionHandoff {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ChatbotSessionHandoffSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set TenantSet) Walk(w func(*Tenant) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set TenantSet) Filter(f func(*Tenant) (bool, error)) (out TenantSet, err error) {
	var ok bool
	out = TenantSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set TenantSet) FindByID(ID uint64) *Tenant {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set TenantSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set TenantMembershipSet) Walk(w func(*TenantMembership) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set TenantMembershipSet) Filter(f func(*TenantMembership) (bool, error)) (out TenantMembershipSet, err error) {
	var ok bool
	out = TenantMembershipSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set TenantMembershipSet) FindByID(ID uint64) *TenantMembership {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set TenantMembershipSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ProjectSet) Walk(w func(*Project) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ProjectSet) Filter(f func(*Project) (bool, error)) (out ProjectSet, err error) {
	var ok bool
	out = ProjectSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ProjectSet) FindByID(ID uint64) *Project {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ProjectSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ProjectMemberSet) Walk(w func(*ProjectMember) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ProjectMemberSet) Filter(f func(*ProjectMember) (bool, error)) (out ProjectMemberSet, err error) {
	var ok bool
	out = ProjectMemberSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ProjectMemberSet) FindByID(ID uint64) *ProjectMember {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ProjectMemberSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ProjectAiSystemSet) Walk(w func(*ProjectAiSystem) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ProjectAiSystemSet) Filter(f func(*ProjectAiSystem) (bool, error)) (out ProjectAiSystemSet, err error) {
	var ok bool
	out = ProjectAiSystemSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ProjectAiSystemSet) FindByID(ID uint64) *ProjectAiSystem {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ProjectAiSystemSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ProjectAiSystemEntrySet) Walk(w func(*ProjectAiSystemEntry) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ProjectAiSystemEntrySet) Filter(f func(*ProjectAiSystemEntry) (bool, error)) (out ProjectAiSystemEntrySet, err error) {
	var ok bool
	out = ProjectAiSystemEntrySet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ProjectAiSystemEntrySet) FindByID(ID uint64) *ProjectAiSystemEntry {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ProjectAiSystemEntrySet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ProjectFriaScenarioSet) Walk(w func(*ProjectFriaScenario) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ProjectFriaScenarioSet) Filter(f func(*ProjectFriaScenario) (bool, error)) (out ProjectFriaScenarioSet, err error) {
	var ok bool
	out = ProjectFriaScenarioSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ProjectFriaScenarioSet) FindByID(ID uint64) *ProjectFriaScenario {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ProjectFriaScenarioSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ProjectPolicySet) Walk(w func(*ProjectPolicy) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ProjectPolicySet) Filter(f func(*ProjectPolicy) (bool, error)) (out ProjectPolicySet, err error) {
	var ok bool
	out = ProjectPolicySet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ProjectPolicySet) FindByID(ID uint64) *ProjectPolicy {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ProjectPolicySet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ProjectSensitiveDataSet) Walk(w func(*ProjectSensitiveData) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ProjectSensitiveDataSet) Filter(f func(*ProjectSensitiveData) (bool, error)) (out ProjectSensitiveDataSet, err error) {
	var ok bool
	out = ProjectSensitiveDataSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ProjectSensitiveDataSet) FindByID(ID uint64) *ProjectSensitiveData {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ProjectSensitiveDataSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ProjectDpiaSet) Walk(w func(*ProjectDpia) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ProjectDpiaSet) Filter(f func(*ProjectDpia) (bool, error)) (out ProjectDpiaSet, err error) {
	var ok bool
	out = ProjectDpiaSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ProjectDpiaSet) FindByID(ID uint64) *ProjectDpia {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ProjectDpiaSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ProjectExternalFormSet) Walk(w func(*ProjectExternalForm) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ProjectExternalFormSet) Filter(f func(*ProjectExternalForm) (bool, error)) (out ProjectExternalFormSet, err error) {
	var ok bool
	out = ProjectExternalFormSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ProjectExternalFormSet) FindByID(ID uint64) *ProjectExternalForm {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ProjectExternalFormSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ProjectPwaSet) Walk(w func(*ProjectPwa) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ProjectPwaSet) Filter(f func(*ProjectPwa) (bool, error)) (out ProjectPwaSet, err error) {
	var ok bool
	out = ProjectPwaSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ProjectPwaSet) FindByID(ID uint64) *ProjectPwa {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ProjectPwaSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ProjectCdnSet) Walk(w func(*ProjectCdn) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ProjectCdnSet) Filter(f func(*ProjectCdn) (bool, error)) (out ProjectCdnSet, err error) {
	var ok bool
	out = ProjectCdnSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ProjectCdnSet) FindByID(ID uint64) *ProjectCdn {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ProjectCdnSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ProjectKnowledgeRegisterSet) Walk(w func(*ProjectKnowledgeRegister) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ProjectKnowledgeRegisterSet) Filter(f func(*ProjectKnowledgeRegister) (bool, error)) (out ProjectKnowledgeRegisterSet, err error) {
	var ok bool
	out = ProjectKnowledgeRegisterSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ProjectKnowledgeRegisterSet) FindByID(ID uint64) *ProjectKnowledgeRegister {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ProjectKnowledgeRegisterSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ProjectRuntimeEnforcementSet) Walk(w func(*ProjectRuntimeEnforcement) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ProjectRuntimeEnforcementSet) Filter(f func(*ProjectRuntimeEnforcement) (bool, error)) (out ProjectRuntimeEnforcementSet, err error) {
	var ok bool
	out = ProjectRuntimeEnforcementSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ProjectRuntimeEnforcementSet) FindByID(ID uint64) *ProjectRuntimeEnforcement {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ProjectRuntimeEnforcementSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ProjectMonitoringRuleSet) Walk(w func(*ProjectMonitoringRule) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ProjectMonitoringRuleSet) Filter(f func(*ProjectMonitoringRule) (bool, error)) (out ProjectMonitoringRuleSet, err error) {
	var ok bool
	out = ProjectMonitoringRuleSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ProjectMonitoringRuleSet) FindByID(ID uint64) *ProjectMonitoringRule {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ProjectMonitoringRuleSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ProjectMonitoringRuleMatchSet) Walk(w func(*ProjectMonitoringRuleMatch) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ProjectMonitoringRuleMatchSet) Filter(f func(*ProjectMonitoringRuleMatch) (bool, error)) (out ProjectMonitoringRuleMatchSet, err error) {
	var ok bool
	out = ProjectMonitoringRuleMatchSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ProjectMonitoringRuleMatchSet) FindByID(ID uint64) *ProjectMonitoringRuleMatch {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ProjectMonitoringRuleMatchSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ProjectMonitoringRuleFiringSet) Walk(w func(*ProjectMonitoringRuleFiring) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ProjectMonitoringRuleFiringSet) Filter(f func(*ProjectMonitoringRuleFiring) (bool, error)) (out ProjectMonitoringRuleFiringSet, err error) {
	var ok bool
	out = ProjectMonitoringRuleFiringSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ProjectMonitoringRuleFiringSet) FindByID(ID uint64) *ProjectMonitoringRuleFiring {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ProjectMonitoringRuleFiringSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ProjectRiskFrameworkSet) Walk(w func(*ProjectRiskFramework) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ProjectRiskFrameworkSet) Filter(f func(*ProjectRiskFramework) (bool, error)) (out ProjectRiskFrameworkSet, err error) {
	var ok bool
	out = ProjectRiskFrameworkSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ProjectRiskFrameworkSet) FindByID(ID uint64) *ProjectRiskFramework {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ProjectRiskFrameworkSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ProjectRequestSet) Walk(w func(*ProjectRequest) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ProjectRequestSet) Filter(f func(*ProjectRequest) (bool, error)) (out ProjectRequestSet, err error) {
	var ok bool
	out = ProjectRequestSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ProjectRequestSet) FindByID(ID uint64) *ProjectRequest {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ProjectRequestSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ProjectRequestPersonSet) Walk(w func(*ProjectRequestPerson) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ProjectRequestPersonSet) Filter(f func(*ProjectRequestPerson) (bool, error)) (out ProjectRequestPersonSet, err error) {
	var ok bool
	out = ProjectRequestPersonSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ProjectRequestMessageSet) Walk(w func(*ProjectRequestMessage) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ProjectRequestMessageSet) Filter(f func(*ProjectRequestMessage) (bool, error)) (out ProjectRequestMessageSet, err error) {
	var ok bool
	out = ProjectRequestMessageSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ProjectRequestMessageSet) FindByID(ID uint64) *ProjectRequestMessage {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ProjectRequestMessageSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ChatRoomSet) Walk(w func(*ChatRoom) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ChatRoomSet) Filter(f func(*ChatRoom) (bool, error)) (out ChatRoomSet, err error) {
	var ok bool
	out = ChatRoomSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ChatRoomSet) FindByID(ID uint64) *ChatRoom {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ChatRoomSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ChatMemberSet) Walk(w func(*ChatMember) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ChatMemberSet) Filter(f func(*ChatMember) (bool, error)) (out ChatMemberSet, err error) {
	var ok bool
	out = ChatMemberSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ChatMessageSet) Walk(w func(*ChatMessage) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ChatMessageSet) Filter(f func(*ChatMessage) (bool, error)) (out ChatMessageSet, err error) {
	var ok bool
	out = ChatMessageSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ChatMessageSet) FindByID(ID uint64) *ChatMessage {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ChatMessageSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ChatReactionSet) Walk(w func(*ChatReaction) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ChatReactionSet) Filter(f func(*ChatReaction) (bool, error)) (out ChatReactionSet, err error) {
	var ok bool
	out = ChatReactionSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ProjectSubmissionSet) Walk(w func(*ProjectSubmission) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ProjectSubmissionSet) Filter(f func(*ProjectSubmission) (bool, error)) (out ProjectSubmissionSet, err error) {
	var ok bool
	out = ProjectSubmissionSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ProjectSubmissionSet) FindByID(ID uint64) *ProjectSubmission {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ProjectSubmissionSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ProjectPrivacyNoticeSet) Walk(w func(*ProjectPrivacyNotice) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ProjectPrivacyNoticeSet) Filter(f func(*ProjectPrivacyNotice) (bool, error)) (out ProjectPrivacyNoticeSet, err error) {
	var ok bool
	out = ProjectPrivacyNoticeSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ProjectPrivacyNoticeSet) FindByID(ID uint64) *ProjectPrivacyNotice {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ProjectPrivacyNoticeSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ProjectEndUserSet) Walk(w func(*ProjectEndUser) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ProjectEndUserSet) Filter(f func(*ProjectEndUser) (bool, error)) (out ProjectEndUserSet, err error) {
	var ok bool
	out = ProjectEndUserSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ProjectEndUserSet) FindByID(ID uint64) *ProjectEndUser {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ProjectEndUserSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ProjectPrivacyNoticeVersionSet) Walk(w func(*ProjectPrivacyNoticeVersion) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ProjectPrivacyNoticeVersionSet) Filter(f func(*ProjectPrivacyNoticeVersion) (bool, error)) (out ProjectPrivacyNoticeVersionSet, err error) {
	var ok bool
	out = ProjectPrivacyNoticeVersionSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ProjectPrivacyNoticeVersionSet) FindByID(ID uint64) *ProjectPrivacyNoticeVersion {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set ProjectPrivacyNoticeVersionSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set DmlConnectionSet) Walk(w func(*DmlConnection) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set DmlConnectionSet) Filter(f func(*DmlConnection) (bool, error)) (out DmlConnectionSet, err error) {
	var ok bool
	out = DmlConnectionSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set DmlConnectionSet) FindByID(ID uint64) *DmlConnection {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set DmlConnectionSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set DmlMappingSet) Walk(w func(*DmlMapping) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set DmlMappingSet) Filter(f func(*DmlMapping) (bool, error)) (out DmlMappingSet, err error) {
	var ok bool
	out = DmlMappingSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set DmlMappingSet) FindByID(ID uint64) *DmlMapping {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set DmlMappingSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set DmlImportRunSet) Walk(w func(*DmlImportRun) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set DmlImportRunSet) Filter(f func(*DmlImportRun) (bool, error)) (out DmlImportRunSet, err error) {
	var ok bool
	out = DmlImportRunSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set DmlImportRunSet) FindByID(ID uint64) *DmlImportRun {
	for i := range set {
		if set[i].ID == ID {
			return set[i]
		}
	}

	return nil
}

func (set DmlImportRunSet) IDs() (IDs []uint64) {
	IDs = make([]uint64, len(set))

	for i := range set {
		IDs[i] = set[i].ID
	}

	return
}

func (set ApigwProfilerHitSet) Walk(w func(*ApigwProfilerHit) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ApigwProfilerHitSet) Filter(f func(*ApigwProfilerHit) (bool, error)) (out ApigwProfilerHitSet, err error) {
	var ok bool
	out = ApigwProfilerHitSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set ApigwProfilerAggregationSet) Walk(w func(*ApigwProfilerAggregation) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set ApigwProfilerAggregationSet) Filter(f func(*ApigwProfilerAggregation) (bool, error)) (out ApigwProfilerAggregationSet, err error) {
	var ok bool
	out = ApigwProfilerAggregationSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}

func (set DmlColumnMapSet) Walk(w func(*DmlColumnMap) error) (err error) {
	for i := range set {
		if err = w(set[i]); err != nil {
			return
		}
	}

	return
}

func (set DmlColumnMapSet) Filter(f func(*DmlColumnMap) (bool, error)) (out DmlColumnMapSet, err error) {
	var ok bool
	out = DmlColumnMapSet{}
	for i := range set {
		if ok, err = f(set[i]); err != nil {
			return
		} else if ok {
			out = append(out, set[i])
		}
	}

	return
}
