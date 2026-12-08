// Package systemagents is the catalogue of agents that ship with @Human, and the
// provisioning that keeps each instance's copies in step with it.
package systemagents

import (
	_ "embed"

	"github.com/crusttech/human/server/system/types"
)

// Definition is one shipped agent as the release describes it.
type Definition struct {
	Handle      string
	Name        string
	Description string
	Prompt      string
	Tools       []types.AgentAccessTool
}

//go:embed assistant.md
var assistantPrompt string

// AssistantHandle is the handle of the @Human Assistant.
const AssistantHandle = "human_assistant"

// Catalogue is every agent @Human ships.
var Catalogue = []Definition{
	{
		Handle:      AssistantHandle,
		Name:        "@Human Assistant",
		Description: "Helps with whatever is open on screen: explains it, finds things, changes them and builds what comes next. Anything that changes data asks first.",
		Prompt:      assistantPrompt,
		// Every tool the person could use themselves but the ones in
		// AssistantDenied. Reads run without asking; anything that writes or
		// deletes asks every time.
		Tools: append([]types.AgentAccessTool{
			{Group: "usage", MaxRisk: "destructive"},
			{Group: "configuring", MaxRisk: "destructive"},
			{Group: "project", MaxRisk: "destructive"},
		}, denied(AssistantDenied)...),
	},
}

// AssistantDenied are the tools the @Human Assistant never calls: those that
// grant access, manage people and roles, hand out secrets, change sign-in or
// sign-up, edit the instance's agents, or run scripts. They are done in the
// console. Looking any of it up stays allowed.
var AssistantDenied = []string{
	"system_permission_grant",
	"system_permission_revoke",
	"system_project_permission_allow",
	"system_project_permission_revoke",

	"system_role_create",
	"system_role_update",
	"system_role_delete",
	"system_role_undelete",
	"system_role_archive",
	"system_role_unarchive",
	"system_role_clone_rules",
	"system_role_member_add",
	"system_role_member_remove",

	"system_project_role_member_add",
	"system_project_role_member_remove",
	"system_project_role_clone_rules",
	"system_project_member_role_update",
	"system_project_member_role_reset",

	"system_user_create",
	"system_user_update",
	"system_user_delete",
	"system_user_undelete",
	"system_user_suspend",
	"system_user_unsuspend",
	"system_user_set_email_confirmed",

	"system_auth_client_create",
	"system_auth_client_update",
	"system_auth_client_delete",
	"system_auth_client_undelete",
	"system_project_auth_client_create",
	"system_project_auth_client_update",
	"system_project_auth_client_delete",
	"system_llm_provider_update",
	"system_signup_update",
	"system_chatbot_regenerate_key",
	"system_project_chatbot_regenerate_key",

	"system_agent_create",
	"system_agent_update",
	"system_agent_delete",
	"system_agent_undelete",
	"system_script_exec",
}

// denied is a deny entry for each named tool.
func denied(names []string) []types.AgentAccessTool {
	out := make([]types.AgentAccessTool, len(names))
	for i, n := range names {
		out[i] = types.AgentAccessTool{Name: n, Permission: "deny"}
	}
	return out
}
