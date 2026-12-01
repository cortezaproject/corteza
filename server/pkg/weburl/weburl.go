// Package weburl builds links into the @Human webapp.
//
// It exists because a tool result that says what changed, and cannot say where
// to go and look at it, leaves the caller guessing at a path. The guesses were
// already visible in the codebase: the discovery indexer emitted
// /compose/ns/{slug}/pages/{id}, a prefix the unified webapp does not route.
//
// The paths here mirror client/web/unify/src/sections/*/routes; routes_test.go
// reads those files and fails when one stops matching, because a link table
// nobody checks is a link table that rots.
package weburl

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/crusttech/human/server/pkg/options"
)

// Base is where the webapp is served from, computed the way app/boot_levels.go
// computes `webapp.base-url`: the API host when the server serves the webapp
// itself, the separately configured webapp host when it does not.
func Base() string {
	base := options.EnvString("HTTP_BASE_URL", "")
	webapp := options.EnvString("HTTP_WEBAPP_BASE_URL", "/")

	if options.EnvBool("HTTP_WEBAPP_ENABLED", true) {
		return options.FullURL(base, webapp)
	}

	return options.FullWebappURL(base, webapp)
}

// abs turns a webapp path into a link. An empty path means the resource has no
// screen, and stays empty rather than becoming a link to the root.
func abs(path string) string {
	if path == "" {
		return ""
	}
	return strings.TrimRight(Base(), "/") + path
}

// Resources with no screen of their own return "" from every builder here:
// reminders, themes, skills, event types and triggers are edited elsewhere or
// not at all, and inventing a link for them would be worse than none.

// ComposeNamespace is a namespace's page list — where opening it lands.
func ComposeNamespace(slug string) string {
	if slug == "" {
		return ""
	}
	return abs("/compose/namespace/" + slug)
}

// ComposeNamespaceEdit is the namespace's own settings form.
func ComposeNamespaceEdit(slug string) string {
	if slug == "" {
		return ""
	}
	return abs("/compose/namespaces/edit/" + slug)
}

// ComposePage is the page as a user sees it.
func ComposePage(slug string, pageID uint64) string {
	return composePath(slug, pageID, "/compose/namespace/%s/pages/%d")
}

// ComposePageBuilder is the block builder — where a layout is arranged. Page
// layouts have no screen of their own; they are edited here.
func ComposePageBuilder(slug string, pageID uint64) string {
	return composePath(slug, pageID, "/compose/namespace/%s/admin/pages/%d/builder")
}

// ComposeModuleEdit is the module's field editor.
func ComposeModuleEdit(slug string, moduleID uint64) string {
	return composePath(slug, moduleID, "/compose/namespace/%s/admin/modules/%d/edit")
}

// ComposeModuleRecords is the module's record list as the module admin shows it.
func ComposeModuleRecords(slug string, moduleID uint64) string {
	return composePath(slug, moduleID, "/compose/namespace/%s/admin/modules/%d/records")
}

// ComposeChartEdit is the chart configurator.
func ComposeChartEdit(slug string, chartID uint64) string {
	return composePath(slug, chartID, "/compose/namespace/%s/admin/charts/%d/edit")
}

// ComposeRecord is the record as the module admin shows it, which is the one
// view that exists for every record. A record also opens on any page bound to
// its module, and that link needs the pageID the caller chose.
func ComposeRecord(slug string, moduleID, recordID uint64) string {
	if slug == "" || moduleID == 0 || recordID == 0 {
		return ""
	}
	return abs(fmt.Sprintf("/compose/namespace/%s/admin/modules/%d/records/%d", slug, moduleID, recordID))
}

// ComposeRecordOnPage is the record opened on a specific page.
func ComposeRecordOnPage(slug string, pageID, recordID uint64) string {
	if slug == "" || pageID == 0 || recordID == 0 {
		return ""
	}
	return abs(fmt.Sprintf("/compose/namespace/%s/pages/%d/records/%d", slug, pageID, recordID))
}

// TAQ is the Trigger Action Query builder.
func TAQ(taqID uint64) string {
	return idPath(taqID, "/taq/builder/%d")
}

// Workflow is the workflow editor. A trigger has no screen of its own — it is
// edited inside the workflow it fires, so a trigger links here.
func Workflow(workflowID uint64) string {
	return idPath(workflowID, "/workflow/%d/edit")
}

// Agent is the agent editor.
func Agent(agentID uint64) string {
	return idPath(agentID, "/agentic/%d/edit")
}

// Chatbot is the chatbot editor.
func Chatbot(chatbotID uint64) string {
	return idPath(chatbotID, "/chatbot/%d/edit")
}

// User is the user's admin record.
func User(userID uint64) string {
	return idPath(userID, "/admin/system/users/%d")
}

// UserGroup is the group's admin record.
func UserGroup(userGroupID uint64) string {
	return idPath(userGroupID, "/admin/system/user-groups/%d")
}

// Role is the role's admin record.
func Role(roleID uint64) string {
	return idPath(roleID, "/admin/system/roles/%d")
}

// Application is the application's admin record.
func Application(applicationID uint64) string {
	return idPath(applicationID, "/admin/system/applications/%d")
}

// CustomApplication is a custom application as the app view shows it.
func CustomApplication(applicationID uint64) string {
	return idPath(applicationID, "/app/%d")
}

// PublicApplication is a custom application's public link: the webapp's
// second entry, public.html, rather than a route of the app itself.
func PublicApplication(key string) string {
	if key == "" {
		return ""
	}
	return abs("/p/" + key)
}

// Project is the project's governance console, which opens on its first stage.
func Project(projectID uint64) string {
	return idPath(projectID, "/projects/%d")
}

// ProjectStage is one stage of the project's governance console — setup,
// context, build, govern, manage or comply — opened on its first section.
func ProjectStage(projectID uint64, stage string) string {
	if stage == "" {
		return ""
	}
	return idPath(projectID, "/projects/%d/"+stage)
}

// ProjectPolicies is the project's policies, in its Policies and Risk stage.
func ProjectPolicies(projectID uint64) string {
	return idPath(projectID, "/projects/%d/context/policies")
}

// ProjectPolicy is one policy, opened in the policies' panel.
func ProjectPolicy(projectID, policyID uint64) string {
	list := ProjectPolicies(projectID)
	if list == "" || policyID == 0 {
		return ""
	}
	return fmt.Sprintf("%s?panel=%d", list, policyID)
}

// ProjectSensitiveData is the project's sensitive data register, in its
// Policies and Risk stage.
func ProjectSensitiveData(projectID uint64) string {
	return idPath(projectID, "/projects/%d/context/sensitiveData")
}

// ProjectKnowledgeBases is the project's knowledge register, in its Govern
// stage.
func ProjectKnowledgeBases(projectID uint64) string {
	return idPath(projectID, "/projects/%d/govern/knowledgeBases")
}

// ProjectAiSystems is the project's AI systems, in its Govern stage.
func ProjectAiSystems(projectID uint64) string {
	return idPath(projectID, "/projects/%d/govern/aiSystems")
}

// ProjectAiSystem is one AI system, opened in the AI systems' panel.
func ProjectAiSystem(projectID, aiSystemID uint64) string {
	list := ProjectAiSystems(projectID)
	if list == "" || aiSystemID == 0 {
		return ""
	}
	return fmt.Sprintf("%s?panel=%d", list, aiSystemID)
}

// ProjectRuntimeEnforcement is the project's runtime enforcements, in its
// Govern stage.
func ProjectRuntimeEnforcement(projectID uint64) string {
	return idPath(projectID, "/projects/%d/govern/runtimeEnforcement")
}

// ProjectMonitoringRules is the project's monitoring rules, in its Govern
// stage.
func ProjectMonitoringRules(projectID uint64) string {
	return idPath(projectID, "/projects/%d/govern/monitoringRules")
}

// ProjectRequests is a Manage section of the project's console, listing the
// requests of one type; section is the type's, e.g. "manage.incidents".
func ProjectRequests(projectID uint64, section string) string {
	stage, name, ok := strings.Cut(section, ".")
	if !ok {
		return ""
	}
	return idPath(projectID, "/projects/%d/"+stage+"/"+name)
}

// ProjectRequest is one Manage request, opened in its section's panel.
func ProjectRequest(projectID uint64, section string, requestID uint64) string {
	list := ProjectRequests(projectID, section)
	if list == "" || requestID == 0 {
		return ""
	}
	return fmt.Sprintf("%s?panel=%d", list, requestID)
}

// DeskRequest is one live request, opened in the Service Desk's list of its
// category, scoped to its project's chain; section is the type's, e.g.
// "manage.incidents".
func DeskRequest(rootID uint64, section string, requestID uint64) string {
	_, name, ok := strings.Cut(section, ".")
	if !ok || rootID == 0 || requestID == 0 {
		return ""
	}
	return abs(fmt.Sprintf("/desk/%s?project=%d&panel=%d", name, rootID, requestID))
}

// MessagingRoom is a Messaging room or private conversation, at its latest.
func MessagingRoom(roomID uint64) string {
	if roomID == 0 {
		return ""
	}
	return abs(fmt.Sprintf("/messaging/%d", roomID))
}

// MessagingMessage is a Messaging room opened at one of its messages; without
// a message it is the room at its latest.
func MessagingMessage(roomID, messageID uint64) string {
	if roomID == 0 || messageID == 0 {
		return MessagingRoom(roomID)
	}
	return abs(fmt.Sprintf("/messaging/%d?message=%d", roomID, messageID))
}

// DeskApproval is a gate request in the Service Desk's Approvals, open in
// its panel.
func DeskApproval(versionID uint64, requestID string) string {
	if versionID == 0 || requestID == "" {
		return ""
	}
	return abs(fmt.Sprintf("/desk/approvals?panel=%d-%s", versionID, url.QueryEscape(requestID)))
}

// AdminEmail is Administration › Email, where outgoing mail servers are set.
func AdminEmail() string {
	return abs("/admin/system/email")
}

// AdminSettings is Administration › Settings, where sign-in and sign-up are
// set.
func AdminSettings() string {
	return abs("/admin/system/settings")
}

// AdminAppearance is Administration › Appearance, where the logos, the theme
// and the top bar are set.
func AdminAppearance() string {
	return abs("/admin/ui/appearance")
}

// ProjectExternalForms is the project's external forms, in its Build stage.
func ProjectExternalForms(projectID uint64) string {
	return idPath(projectID, "/projects/%d/build/externalForms")
}

// ProjectPwas is the project's progressive web apps, in its Build stage.
func ProjectPwas(projectID uint64) string {
	return idPath(projectID, "/projects/%d/build/pwa")
}

// ProjectCdns is the project's content delivery networks, in its Setup stage.
func ProjectCdns(projectID uint64) string {
	return idPath(projectID, "/projects/%d/setup/cdn")
}

// ProjectMcpHistory is the MCP sessions held with the project, in its Setup stage.
func ProjectMcpHistory(projectID uint64) string {
	return idPath(projectID, "/projects/%d/setup/history")
}

// ProjectDpia is the project's DPIA processes, in its Govern stage.
func ProjectDpia(projectID uint64) string {
	return idPath(projectID, "/projects/%d/govern/dpia")
}

// ProjectRiskScenarios is the project's risk scenarios and the frameworks they
// sit under, in its Policies and Risk stage.
func ProjectRiskScenarios(projectID uint64) string {
	return idPath(projectID, "/projects/%d/context/riskScenarios")
}

// AuthClient is the auth client's admin record.
func AuthClient(authClientID uint64) string {
	return idPath(authClientID, "/admin/system/auth-clients/%d")
}

func composePath(slug string, id uint64, format string) string {
	if slug == "" || id == 0 {
		return ""
	}
	return abs(fmt.Sprintf(format, slug, id))
}

func idPath(id uint64, format string) string {
	if id == 0 {
		return ""
	}
	return abs(fmt.Sprintf(format, id))
}

// ProjectConnectionPermits is the connectors the project may use, in its
// Setup stage.
func ProjectConnectionPermits(projectID uint64) string {
	return idPath(projectID, "/projects/%d/setup/connections")
}

// ProjectConnector is one connector in the project's Build stage, opened in
// the panel that holds the project's connections of it: where a person
// enters a connection's secret or signs in.
func ProjectConnector(projectID, connectorID uint64) string {
	list := idPath(projectID, "/projects/%d/build/connections")
	if list == "" || connectorID == 0 {
		return ""
	}
	return fmt.Sprintf("%s?panel=%d", list, connectorID)
}

// AdminConnector is one connector in Administration › Connections, with the
// instance's connections of it: where a person enters a connection's secret or
// signs in.
func AdminConnector(connectorID uint64) string {
	return idPath(connectorID, "/admin/system/connections/%d/configure")
}

// AdminConnectionOAuthApps is Administration › Connections › OAuth apps, where
// a provider's sign-in is registered with its client ID and secret.
func AdminConnectionOAuthApps() string {
	return abs("/admin/system/connections/oauth-apps")
}
