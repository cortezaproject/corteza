package system

import (
	"github.com/crusttech/human/server/codegen/schema"
)

component: schema.#component & {
	handle: "system"

	resources: {
		"attachment":                   attachment
		"application":                  application
		"apigw-route":                  apigw_route
		"apigw-filter":                 apigw_filter
		"auth-client":                  auth_client
		"auth-confirmed-client":        auth_confirmed_client
		"auth-session":                 auth_session
		"auth-oa2token":                auth_oa2token
		"credential":                   credential
		"queue":                        queue
		"queue-message":                queue_message
		"reminder":                     reminder
		"notification":                 notification
		"resource-translation":         resource_translation
		"role":                         role
		"role-member":                  role_member
		"user-group":                   user_group
		"settings":                     settings
		"template":                     template
		"user":                         user
		"dal-connection":               dal_connection
		"dal-schema-alteration":        dal_schema_alteration
		"connection":                   connection
		"configured-connection":        configured_connection
		"llm-provider":                 llm_provider
		"llm-usage":                    llm_usage
		"mcp-session":                  mcp_session
		"mcp-tool-call":                mcp_tool_call
		"agent":                        agent
		"ai-conversation":              ai_conversation
		"knowledge-base":               knowledge_base
		"knowledge-source":             knowledge_source
		"knowledge-passage":            knowledge_passage
		"label-definition":             label_definition
		"chatbot":                      chatbot
		"chatbot-session":              chatbot_session
		"chatbot-session-step":         chatbot_session_step
		"chatbot-session-handoff":      chatbot_session_handoff
		"tenant":                       tenant
		"tenant-membership":            tenant_membership
		"project":                      project
		"project-member":               project_member
		"project-ai-system":            project_ai_system
		"project-ai-system-entry":      project_ai_system_entry
		"project-fria-scenario":        project_fria_scenario
		"project-policy":               project_policy
		"project-sensitive-data":       project_sensitive_data
		"project-dpia":                 project_dpia
		"project-external-form":        project_external_form
		"project-pwa":                  project_pwa
		"project-cdn":                  project_cdn
		"project-knowledge-register":   project_knowledge_register
		"project-runtime-enforcement":  project_runtime_enforcement
		"project-monitoring-rule":      project_monitoring_rule
		"project-monitoring-rule-match": project_monitoring_rule_match
		"project-monitoring-rule-firing": project_monitoring_rule_firing
		"project-risk-framework":       project_risk_framework
		"project-request":              project_request
		"project-request-person":       project_request_person
		"project-request-message":      project_request_message
		"chat-room":                    chat_room
		"chat-member":                  chat_member
		"chat-message":                 chat_message
		"chat-reaction":                chat_reaction
		"project-submission":           project_submission
		"project-privacy-notice":       project_privacy_notice
		"project-end-user":             project_end_user
		"project-privacy-notice-version": project_privacy_notice_version
		"dml-connection":               dml_connection
		"dml-mapping":                  dml_mapping
		"dml-import-run":               dml_import_run
	}

	types: {
		"apigw-profiler-hit": {noIdField: true}
		"apigw-profiler-aggregation": {noIdField: true}
		"dml-column-map": {noIdField: true}
	}

	rbac: operations: {
		"action-log.read": description: "Access to the event log"

		"settings.read": description:       "Read system settings"
		"settings.manage": description:     "Manage system settings"
		"auth-client.create": description:  "Create auth clients"
		"auth-clients.search": description: "List, search or filter auth clients"

		"role.create": description:  "Create roles"
		"roles.search": description: "List, search or filter roles"

		"user-group.create": description:  "Create user groups"
		"user-groups.search": description: "List, search or filter user groups"

		"user.create": description:  "Create users"
		"users.search": description: "List, search or filter users"

		"dal-connection.create": description:  "Create DAL connections"
		"dal-connections.search": description: "List, search or filter DAL connections"

		"labels.search": description:           "List, search or filter labels"
		"label-definition.create": description:  "Create labels"
		"label-definitions.search": description: "List, search or filter the label catalogue"
		"corredor-scripts.search": description: "List, search or filter Corredor scripts"
		"corredor-scripts.test": description:   "Run any Corredor server script once outside its trigger, without applying its result"

		"application.create": description:      "Create applications"
		"applications.search": description:     "List, search or filter auth clients"
		"application.flag.self": description:   "Manage private flags for applications"
		"application.flag.global": description: "Manage global flags for applications"

		"template.create": description:  "Create template"
		"templates.search": description: "List, search or filter templates"

		"reminder.assign": description: " Assign reminders"

		"queue.create": description:  "Create messagebus queues"
		"queues.search": description: "List, search or filter messagebus queues"

		"apigw-route.create": description:  "Create API gateway route"
		"apigw-routes.search": description: "List search or filter API gateway routes"

		"resource-translations.manage": description: "List, search, create, or update resource translations"

		"dal-schema-alterations.manage": description: "List, search, apply, or dismiss DAL alterations"

		"connection.create": description:             "Create connections"
		"connections.search": description:            "List, search or filter connections"
		"configured-connection.create": description:  "Install connection connections"
		"configured-connections.search": description: "List, search or filter connection connections"

		"notification.assign": description: "Assign notifications to other users"

		"llm-provider.create": description:  "Create LLM providers"
		"llm-providers.search": description: "List, search or filter LLM providers"

		"agent.create": description:  "Create agents"
		"agents.search": description: "List, search or filter agents"

		"project-request.create": description:  "Create Manage requests"
		"project-requests.search": description: "List, search or filter Manage requests"
		"project-submission.create": description:  "Generate compliance submissions"
		"project-submissions.search": description: "List, search or filter compliance submissions"

		"ai-conversation.create": description:  "Create AI conversations"
		"ai-conversations.search": description: "List, search or filter AI conversations"

		"knowledge-base.create": description:  "Create knowledge bases"
		"knowledge-bases.search": description: "List, search or filter knowledge bases"

		"chatbot.create": description:  "Create chatbots"
		"chatbots.search": description: "List, search or filter chatbots"

		"messaging-messages.read": description:   "Read messages"
		"messaging-message.create": description:  "Send messages and reactions"
		"messaging-message.update": description:  "Edit own messages"
		"messaging-message.delete": description:  "Delete own messages"
		"messaging-room.create": description:     "Create rooms"
		"messaging-room.update": description:     "Manage rooms you can moderate"
		"messaging-direct.create": description:   "Start private conversations"
		"messaging-rooms.manage": description:    "Manage every room and private conversation"

		"chatbot-session.create": description:  "Create chatbot sessions"
		"chatbot-sessions.search": description: "List, search or filter chatbot sessions"

		"chatbot-session-step.create": description:  "Create chatbot session steps"
		"chatbot-session-steps.search": description: "List, search or filter chatbot session steps"

		"chatbot-session-handoff.create": description:  "Create chatbot session handoffs"
		"chatbot-session-handoffs.search": description: "List, search or filter chatbot session handoffs"

		"tenant.create": description:  "Create tenants"
		"tenants.search": description: "List, search or filter tenants"

		"project.create": description:  "Create projects"
		"projects.search": description: "List, search or filter projects"

		"project-ai-system.create": description:  "Create AI systems"
		"project-ai-systems.search": description: "List, search or filter AI systems"

		"project-fria-scenario.create": description:  "Create FRIA risk scenarios"
		"project-fria-scenarios.search": description: "List, search or filter FRIA risk scenarios"

		"project-policy.create": description:   "Create policies"
		"project-policys.search": description:  "List, search or filter policies"

		"project-sensitive-data.create": description: "Create sensitive data register entries"
		"project-sensitive-datas.search": description: "List, search or filter sensitive data register entries"

		"project-dpia.create": description: "Create DPIA processes"
		"project-dpias.search": description: "List, search or filter DPIA processes"
		"project-external-form.create": description: "Create external forms"
		"project-external-forms.search": description: "List, search or filter external forms"
		"project-pwa.create": description: "Create progressive web apps"
		"project-pwas.search": description: "List, search or filter progressive web apps"
		"project-cdn.create": description: "Create content delivery networks"
		"project-cdns.search": description: "List, search or filter content delivery networks"

		"project-knowledge-register.create": description: "Create knowledge register entries"
		"project-knowledge-registers.search": description: "List, search or filter knowledge register entries"

		"project-runtime-enforcement.create": description:  "Create runtime enforcements"
		"project-runtime-enforcements.search": description: "List, search or filter runtime enforcements"
		"project-monitoring-rule.create": description:  "Create monitoring rules"
		"project-monitoring-rules.search": description: "List, search or filter monitoring rules"

		"project-risk-framework.create": description:  "Create risk frameworks"
		"project-risk-frameworks.search": description: "List, search or filter risk frameworks"
	}
}
