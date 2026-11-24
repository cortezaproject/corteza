package service

import (
	"strings"

	"github.com/crusttech/human/server/system/types"
)

// mcpToolFamilies are, by tool-name prefix, the console section an MCP tool
// works in: a section key ("setup.cdn"), or a stage alone where the tool spans
// that stage's sections. The longest prefix that matches a tool decides.
var mcpToolFamilies = map[string]string{
	"system_project_agent":                 types.AgentSections[0],
	"system_project_ai_system":             types.ProjectAiSystemSections[0],
	"system_project_approval":              "manage.approvals",
	"system_project_application":           "build.customApp",
	"system_project_auth_client":           types.AuthClientSections[0],
	"system_project_cdn":                   types.ProjectCdnSections[0],
	"system_project_cdnjs":                 types.ProjectCdnSections[0],
	"system_project_chart":                 "build.pages",
	"system_project_chart_color_scheme":    "build.pages",
	"system_project_chatbot":               types.ChatbotSections[0],
	"system_project_configured_connection": types.ConfiguredConnectionSections[0],
	"system_project_connection":            types.ConfiguredConnectionSections[1],
	"system_project_dpia":                  types.ProjectDpiaSections[0],
	"system_project_end_user":              "build.users",
	"system_project_end_user_notice":       "context.privacyNotice",
	"system_project_external_form":         types.ExternalFormSections[0],
	"system_project_gate":                  "setup.gates",
	"system_project_knowledge_base":        types.AgentSections[0],
	"system_project_knowledge_source":      types.AgentSections[0],
	"system_project_knowledge_register":    types.ProjectKnowledgeRegisterSections[0],
	"system_project_label":                 "setup.labels",
	"system_project_member":                "setup.members",
	"system_project_module":                "build.dataLayer",
	"system_project_monitoring_rule":       types.ProjectMonitoringRuleSections[0],
	"system_project_page":                  "build.pages",
	"system_project_permission":            "build.permissions",
	"system_project_policy":                types.ProjectPolicySections[0],
	"system_project_pwa":                   types.PwaSections[0],
	"system_project_record":                "build.dataLayer",
	"system_project_request":               types.ProjectStageManage,
	"system_project_risk_framework":        types.ProjectRiskSections[0],
	"system_project_risk_scenario":         types.ProjectRiskSections[0],
	"system_project_role":                  "build.roles",
	"system_project_runtime_enforcement":   types.ProjectRuntimeEnforcementSections[0],
	"system_project_sensitive_data":        types.ProjectSensitiveDataSections[0],
	"system_project_submission":            types.ProjectStageComply,
	"system_project_taq":                   types.AutomationSections[0],
	"system_project_trigger":               types.AutomationSections[0],
	"system_project_user":                  "build.users",
	"system_project_workflow":              types.AutomationSections[0],
	"system_project_mcp_session":           "setup.history",
	"compose_module":                       "build.dataLayer",
	"compose_record":                       "build.dataLayer",
	"compose_page":                         "build.pages",
	"compose_chart":                        "build.pages",
}

// McpToolsWithoutSection are the project tools that work on the project as a
// whole rather than in one of its sections.
var McpToolsWithoutSection = []string{
	"system_project_lookup",
	"system_project_create",
	"system_project_update",
	"system_project_status",
	"system_project_create_revision",
	"system_project_approve",
	"system_project_governance_lookup",
	"system_project_governance_update",
	"system_project_event_lookup",
	"system_project_publish",
}

// McpToolSection is the section tool works in, or "" when it has none.
func McpToolSection(tool string) string {
	best := ""
	for prefix := range mcpToolFamilies {
		if (tool == prefix || strings.HasPrefix(tool, prefix+"_")) && len(prefix) > len(best) {
			best = prefix
		}
	}
	return mcpToolFamilies[best]
}
