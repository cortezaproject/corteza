package service

import (
	"context"
	"sort"

	automationTypes "github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// packageKinds lists what a package carries, in the order it is loaded.
//
// A kind found through another (a trigger through its workflow, a rule
// through its role) comes after the kind it is found through.
var packageKinds = []packageKind{
	kindOf("modules", readPackageModules, loadPackageModule),
	kindOf("pages", func(ctx context.Context, s store.Storer, x *packageRead) ([]*composeTypes.Page, error) {
		set, _, err := store.SearchComposePages(ctx, s, composeTypes.PageFilter{NamespaceID: x.ns.ID})
		return set, err
	}, func(ctx context.Context, s store.Storer, res *composeTypes.Page) error {
		return store.CreateComposePage(ctx, s, res)
	}),
	kindOf("pageLayouts", func(ctx context.Context, s store.Storer, x *packageRead) ([]*composeTypes.PageLayout, error) {
		set, _, err := store.SearchComposePageLayouts(ctx, s, composeTypes.PageLayoutFilter{NamespaceID: x.ns.ID})
		return set, err
	}, func(ctx context.Context, s store.Storer, res *composeTypes.PageLayout) error {
		return store.CreateComposePageLayout(ctx, s, res)
	}),
	kindOf("charts", func(ctx context.Context, s store.Storer, x *packageRead) ([]*composeTypes.Chart, error) {
		set, _, err := store.SearchComposeCharts(ctx, s, composeTypes.ChartFilter{NamespaceID: x.ns.ID})
		return set, err
	}, func(ctx context.Context, s store.Storer, res *composeTypes.Chart) error {
		return store.CreateComposeChart(ctx, s, res)
	}),
	kindOf("connections", readPackageConnections, func(ctx context.Context, s store.Storer, res *types.ConfiguredConnection) error {
		connectionWithoutSignIn(res)
		// The ID enabling stamped is the source's
		delete(res.Labels, configuredConnectionIDLabel)
		return store.CreateConfiguredConnection(ctx, s, res)
	}),
	kindOf("workflows", func(ctx context.Context, s store.Storer, x *packageRead) ([]*automationTypes.Workflow, error) {
		set, _, err := store.SearchAutomationWorkflows(ctx, s, automationTypes.WorkflowFilter{
			ProjectID:   x.project.ID,
			Deleted:     filter.StateExcluded,
			Disabled:    filter.StateInclusive,
			SubWorkflow: filter.StateInclusive,
		})
		x.workflowIDs = set.IDs()
		// a credential a step holds stays on this instance
		for _, wf := range set {
			wf.WithoutSecrets()
		}
		return set, err
	}, func(ctx context.Context, s store.Storer, res *automationTypes.Workflow) error {
		return store.CreateAutomationWorkflow(ctx, s, res)
	}),
	kindOf("triggers", func(ctx context.Context, s store.Storer, x *packageRead) ([]*automationTypes.Trigger, error) {
		if len(x.workflowIDs) == 0 {
			return nil, nil
		}
		set, _, err := store.SearchAutomationTriggers(ctx, s, automationTypes.TriggerFilter{
			WorkflowID: id.Strings(x.workflowIDs...),
			Deleted:    filter.StateExcluded,
			Disabled:   filter.StateInclusive,
		})
		return set, err
	}, func(ctx context.Context, s store.Storer, res *automationTypes.Trigger) error {
		return store.CreateAutomationTrigger(ctx, s, res)
	}),
	kindOf("automations", func(ctx context.Context, s store.Storer, x *packageRead) ([]*automationTypes.NgAutomation, error) {
		set, _, err := store.SearchAutomationNgAutomations(ctx, s, automationTypes.NgAutomationFilter{
			ProjectID: x.project.ID,
			Deleted:   filter.StateExcluded,
			Disabled:  filter.StateInclusive,
		})
		for _, a := range set {
			a.WithoutSecrets()
		}
		return set, err
	}, func(ctx context.Context, s store.Storer, res *automationTypes.NgAutomation) error {
		return store.CreateAutomationNgAutomation(ctx, s, res)
	}),
	kindOf("knowledgeBases", func(ctx context.Context, s store.Storer, x *packageRead) ([]*types.KnowledgeBase, error) {
		set, _, err := store.SearchKnowledgeBases(ctx, s, types.KnowledgeBaseFilter{ProjectID: x.project.ID, Deleted: filter.StateExcluded})
		for _, kb := range set {
			x.knowledgeBaseIDs = append(x.knowledgeBaseIDs, kb.ID)
		}
		return set, err
	}, func(ctx context.Context, s store.Storer, res *types.KnowledgeBase) error {
		return store.CreateKnowledgeBase(ctx, s, res)
	}),
	kindOf("knowledgeSources", func(ctx context.Context, s store.Storer, x *packageRead) ([]*types.KnowledgeSource, error) {
		if len(x.knowledgeBaseIDs) == 0 {
			return nil, nil
		}
		set, _, err := store.SearchKnowledgeSources(ctx, s, types.KnowledgeSourceFilter{KnowledgeBaseID: x.knowledgeBaseIDs})
		for _, src := range set {
			x.knowledgeSourceIDs = append(x.knowledgeSourceIDs, src.ID)
			if src.AttachmentID != 0 {
				x.attachmentIDs = append(x.attachmentIDs, src.AttachmentID)
			}
		}
		return set, err
	}, func(ctx context.Context, s store.Storer, res *types.KnowledgeSource) error {
		return store.CreateKnowledgeSource(ctx, s, res)
	}),
	// The passages are a source's text as it was indexed, so a knowledge
	// base answers on arrival without reading its sources again
	kindOf("knowledgePassages", func(ctx context.Context, s store.Storer, x *packageRead) ([]*types.KnowledgePassage, error) {
		if len(x.knowledgeSourceIDs) == 0 {
			return nil, nil
		}
		set, _, err := store.SearchKnowledgePassages(ctx, s, types.KnowledgePassageFilter{SourceID: x.knowledgeSourceIDs})
		return set, err
	}, func(ctx context.Context, s store.Storer, res *types.KnowledgePassage) error {
		return store.CreateKnowledgePassage(ctx, s, res)
	}),
	kindOf("agents", func(ctx context.Context, s store.Storer, x *packageRead) ([]*types.Agent, error) {
		set, _, err := store.SearchAgents(ctx, s, types.AgentFilter{ProjectID: x.project.ID, Deleted: filter.StateExcluded})
		return set, err
	}, func(ctx context.Context, s store.Storer, res *types.Agent) error {
		return store.CreateAgent(ctx, s, res)
	}),
	kindOf("chatbots", func(ctx context.Context, s store.Storer, x *packageRead) ([]*types.Chatbot, error) {
		set, _, err := store.SearchChatbots(ctx, s, types.ChatbotFilter{ProjectID: x.project.ID, Deleted: filter.StateExcluded})
		for _, c := range set {
			// A widget key opens the chatbot it was issued for
			c.WidgetKey = ""
		}
		return set, err
	}, func(ctx context.Context, s store.Storer, res *types.Chatbot) error {
		return store.CreateChatbot(ctx, s, res)
	}),
	kindOf("riskFrameworks", func(ctx context.Context, s store.Storer, x *packageRead) ([]*types.ProjectRiskFramework, error) {
		set, _, err := store.SearchProjectRiskFrameworks(ctx, s, types.ProjectRiskFrameworkFilter{ProjectID: x.project.ID, Deleted: filter.StateExcluded})
		return set, err
	}, func(ctx context.Context, s store.Storer, res *types.ProjectRiskFramework) error {
		return store.CreateProjectRiskFramework(ctx, s, res)
	}),
	kindOf("aiSystems", func(ctx context.Context, s store.Storer, x *packageRead) ([]*types.ProjectAiSystem, error) {
		set, _, err := store.SearchProjectAiSystems(ctx, s, types.ProjectAiSystemFilter{ProjectID: x.project.ID, Deleted: filter.StateExcluded})
		for _, sys := range set {
			x.aiSystemIDs = append(x.aiSystemIDs, sys.ID)
		}
		return set, err
	}, func(ctx context.Context, s store.Storer, res *types.ProjectAiSystem) error {
		return store.CreateProjectAiSystem(ctx, s, res)
	}),
	kindOf("aiSystemEntries", func(ctx context.Context, s store.Storer, x *packageRead) (out []*types.ProjectAiSystemEntry, err error) {
		for _, sysID := range x.aiSystemIDs {
			set, _, err := store.SearchProjectAiSystemEntrys(ctx, s, types.ProjectAiSystemEntryFilter{ProjectAiSystemID: sysID})
			if err != nil {
				return nil, err
			}
			out = append(out, set...)
		}
		return
	}, func(ctx context.Context, s store.Storer, res *types.ProjectAiSystemEntry) error {
		// The document does not carry an entry's own ID
		res.ID = nextID()
		return store.CreateProjectAiSystemEntry(ctx, s, res)
	}),
	kindOf("riskScenarios", func(ctx context.Context, s store.Storer, x *packageRead) ([]*types.ProjectFriaScenario, error) {
		set, _, err := store.SearchProjectFriaScenarios(ctx, s, types.ProjectFriaScenarioFilter{ProjectID: x.project.ID, Deleted: filter.StateExcluded})
		return set, err
	}, func(ctx context.Context, s store.Storer, res *types.ProjectFriaScenario) error {
		return store.CreateProjectFriaScenario(ctx, s, res)
	}),
	kindOf("runtimeEnforcements", func(ctx context.Context, s store.Storer, x *packageRead) ([]*types.ProjectRuntimeEnforcement, error) {
		set, _, err := store.SearchProjectRuntimeEnforcements(ctx, s, types.ProjectRuntimeEnforcementFilter{ProjectID: x.project.ID, Deleted: filter.StateExcluded})
		return set, err
	}, func(ctx context.Context, s store.Storer, res *types.ProjectRuntimeEnforcement) error {
		return store.CreateProjectRuntimeEnforcement(ctx, s, res)
	}),
	kindOf("monitoringRules", func(ctx context.Context, s store.Storer, x *packageRead) ([]*types.ProjectMonitoringRule, error) {
		set, _, err := store.SearchProjectMonitoringRules(ctx, s, types.ProjectMonitoringRuleFilter{ProjectID: x.project.ID, Deleted: filter.StateExcluded})
		return set, err
	}, func(ctx context.Context, s store.Storer, res *types.ProjectMonitoringRule) error {
		return store.CreateProjectMonitoringRule(ctx, s, res)
	}),
	kindOf("policies", func(ctx context.Context, s store.Storer, x *packageRead) ([]*types.ProjectPolicy, error) {
		set, _, err := store.SearchProjectPolicys(ctx, s, types.ProjectPolicyFilter{ProjectID: x.project.ID, Deleted: filter.StateExcluded})
		return set, err
	}, func(ctx context.Context, s store.Storer, res *types.ProjectPolicy) error {
		return store.CreateProjectPolicy(ctx, s, res)
	}),
	kindOf("sensitiveData", func(ctx context.Context, s store.Storer, x *packageRead) ([]*types.ProjectSensitiveData, error) {
		set, _, err := store.SearchProjectSensitiveDatas(ctx, s, types.ProjectSensitiveDataFilter{ProjectID: x.project.ID, Deleted: filter.StateExcluded})
		return set, err
	}, func(ctx context.Context, s store.Storer, res *types.ProjectSensitiveData) error {
		return store.CreateProjectSensitiveData(ctx, s, res)
	}),
	kindOf("dpias", func(ctx context.Context, s store.Storer, x *packageRead) ([]*types.ProjectDpia, error) {
		set, _, err := store.SearchProjectDpias(ctx, s, types.ProjectDpiaFilter{ProjectID: x.project.ID, Deleted: filter.StateExcluded})
		return set, err
	}, func(ctx context.Context, s store.Storer, res *types.ProjectDpia) error {
		return store.CreateProjectDpia(ctx, s, res)
	}),
	kindOf("externalForms", func(ctx context.Context, s store.Storer, x *packageRead) ([]*types.ProjectExternalForm, error) {
		set, _, err := store.SearchProjectExternalForms(ctx, s, types.ProjectExternalFormFilter{ProjectID: x.project.ID, Deleted: filter.StateExcluded})
		return set, err
	}, func(ctx context.Context, s store.Storer, res *types.ProjectExternalForm) error {
		return store.CreateProjectExternalForm(ctx, s, res)
	}),
	kindOf("pwas", func(ctx context.Context, s store.Storer, x *packageRead) ([]*types.ProjectPwa, error) {
		set, _, err := store.SearchProjectPwas(ctx, s, types.ProjectPwaFilter{ProjectID: x.project.ID, Deleted: filter.StateExcluded})
		return set, err
	}, func(ctx context.Context, s store.Storer, res *types.ProjectPwa) error {
		return store.CreateProjectPwa(ctx, s, res)
	}),
	kindOf("cdns", func(ctx context.Context, s store.Storer, x *packageRead) ([]*types.ProjectCdn, error) {
		set, _, err := store.SearchProjectCdns(ctx, s, types.ProjectCdnFilter{ProjectID: x.project.ID, Deleted: filter.StateExcluded})
		return set, err
	}, func(ctx context.Context, s store.Storer, res *types.ProjectCdn) error {
		return store.CreateProjectCdn(ctx, s, res)
	}),
	kindOf("knowledgeRegister", func(ctx context.Context, s store.Storer, x *packageRead) ([]*types.ProjectKnowledgeRegister, error) {
		set, _, err := store.SearchProjectKnowledgeRegisters(ctx, s, types.ProjectKnowledgeRegisterFilter{ProjectID: x.project.ID, Deleted: filter.StateExcluded})
		return set, err
	}, func(ctx context.Context, s store.Storer, res *types.ProjectKnowledgeRegister) error {
		return store.CreateProjectKnowledgeRegister(ctx, s, res)
	}),
	kindOf("applications", func(ctx context.Context, s store.Storer, x *packageRead) ([]*types.Application, error) {
		set, _, err := store.SearchApplications(ctx, s, types.ApplicationFilter{ProjectID: x.project.ID, Deleted: filter.StateExcluded})
		for _, app := range set {
			app.PublicKey = ""
		}
		return set, err
	}, func(ctx context.Context, s store.Storer, res *types.Application) error {
		return store.CreateApplication(ctx, s, res)
	}),
	kindOf("roles", func(ctx context.Context, s store.Storer, x *packageRead) ([]*types.Role, error) {
		set, _, err := store.SearchRoles(ctx, s, types.RoleFilter{ProjectID: x.project.ID, Deleted: filter.StateExcluded, Archived: filter.StateInclusive})
		for _, r := range set {
			x.roleIDs = append(x.roleIDs, r.ID)
		}
		return set, err
	}, func(ctx context.Context, s store.Storer, res *types.Role) error {
		return store.CreateRole(ctx, s, res)
	}),
	kindOf("rules", func(ctx context.Context, s store.Storer, x *packageRead) (out []*rbac.Rule, err error) {
		if len(x.roleIDs) == 0 {
			return
		}
		roles := make(map[uint64]bool, len(x.roleIDs))
		for _, roleID := range x.roleIDs {
			roles[roleID] = true
		}
		// Rules carry no project scope and the store filter cannot narrow by role
		rules, _, err := store.SearchRbacRules(ctx, s, rbac.RuleFilter{})
		for _, r := range rules {
			if roles[r.RoleID] {
				out = append(out, r)
			}
		}
		return
	}, func(ctx context.Context, s store.Storer, res *rbac.Rule) error {
		return store.CreateRbacRule(ctx, s, res)
	}),
	kindOf("userGroups", readPackageUserGroups, func(ctx context.Context, s store.Storer, res *types.UserGroup) error {
		return store.CreateUserGroup(ctx, s, res)
	}),
	// Loaded as a role's membership, so the copy of the role carries it
	kindOf("roleGrants", readPackageRoleGrants, func(ctx context.Context, s store.Storer, res *packageRoleGrant) error {
		return store.CreateRoleMember(ctx, s, &types.RoleMember{RoleID: res.RoleID, Resource: userGroupResource(res.UserGroupID)})
	}),
	kindOf("translations", func(ctx context.Context, s store.Storer, x *packageRead) ([]*types.ResourceTranslation, error) {
		return namespaceTranslations(ctx, s, x.project.Config.NamespaceID)
	}, func(ctx context.Context, s store.Storer, res *types.ResourceTranslation) error {
		return store.CreateResourceTranslation(ctx, s, res)
	}),
	kindOf("labels", func(ctx context.Context, s store.Storer, x *packageRead) ([]*types.LabelDefinition, error) {
		set, _, err := store.SearchLabelDefinitions(ctx, s, types.LabelDefinitionFilter{ProjectID: x.project.ID, Deleted: filter.StateExcluded})
		return set, err
	}, func(ctx context.Context, s store.Storer, res *types.LabelDefinition) error {
		return store.CreateLabelDefinition(ctx, s, res)
	}),
}

// readPackageModules reads the namespace's modules, each with its fields in
// their order.
func readPackageModules(ctx context.Context, s store.Storer, x *packageRead) ([]*composeTypes.Module, error) {
	set, _, err := store.SearchComposeModules(ctx, s, composeTypes.ModuleFilter{NamespaceID: x.ns.ID})
	if err != nil || len(set) == 0 {
		return set, err
	}

	ff, _, err := store.SearchComposeModuleFields(ctx, s, composeTypes.ModuleFieldFilter{ModuleID: set.IDs()})
	if err != nil {
		return nil, err
	}
	for _, m := range set {
		m.Fields = nil
	}
	for _, f := range ff {
		if m := set.FindByID(f.ModuleID); m != nil {
			m.Fields = append(m.Fields, f)
		}
	}

	for _, m := range set {
		sort.Sort(m.Fields)
		// Where a module's records are kept is the instance's own matter
		m.Config.DAL.ConnectionID = 0
	}

	return set, nil
}

func loadPackageModule(ctx context.Context, s store.Storer, res *composeTypes.Module) error {
	if err := store.CreateComposeModule(ctx, s, res); err != nil {
		return err
	}
	for place, f := range res.Fields {
		// The document carries a module's fields in order, not their place
		f.ModuleID, f.NamespaceID, f.Place = res.ID, res.NamespaceID, place
		if err := store.CreateComposeModuleField(ctx, s, f); err != nil {
			return err
		}
	}
	return nil
}

// connectionWithoutSignIn is the connection as it stands before it is signed
// in and enabled: a draft with no credential, data connection or discovered
// resources, which belong to the instance it was enabled on.
func connectionWithoutSignIn(c *types.ConfiguredConnection) {
	c.Status = "draft"
	keepServerOwnedConfig(&c.Config, types.ConfiguredConnectionConfig{})
}

// readPackageConnections reads the project's connections without their
// credentials, and notes which each one needs.
func readPackageConnections(ctx context.Context, s store.Storer, x *packageRead) (out []*types.ConfiguredConnection, err error) {
	set, _, err := store.SearchConfiguredConnections(ctx, s, types.ConfiguredConnectionFilter{ProjectID: x.project.ID, Deleted: filter.StateExcluded})
	if err != nil {
		return nil, err
	}
	seen := map[uint64]bool{}
	for _, c := range set {
		masked, credentials := c.WithCredentialsMasked()
		if len(c.CredentialParams()) == 0 {
			// Nothing says which params are credentials: none is carried
			credentials = nil
			for i, p := range masked.Config.Params {
				if p.Value != "" {
					credentials = append(credentials, p.Name)
				}
				masked.Config.Params[i].Value = ""
			}
		}
		connectionWithoutSignIn(masked)
		out = append(out, masked)
		x.connections = append(x.connections, ProjectPackageConnection{Name: c.Name, Credentials: credentials})

		if !seen[c.ConnectionID] {
			seen[c.ConnectionID] = true
			x.connectors = append(x.connectors, ProjectPackageConnector{Ref: c.ConnectionID, Handle: c.Connection.Handle, Name: c.Connection.Meta.Short})
		}
	}
	return
}
