# MCP tool coverage

Generated. Do not edit by hand — run:

```sh
cd server && go test ./tests/mcp/ -run TestToolsMatrix -update
```

Resource-to-tool naming is fixed by `RESOURCES.md`; the rules these
tools are held to are in `CONVENTIONS.md`.

This is the registry. Two more tools answer over HTTP and are deliberately
not here — `human_tool_search` and `human_tool_load` belong to the transport
rather than to Human, and are added to the MCP server directly
(`pkg/mcpkit/server.go`, `registerMetaTools`). A `tools/list` returns them
too, so a live listing is two longer than this table.

## Registered tools (260)

| Tool                                       | Group                       | Risk        | Surface           |
| ------------------------------------------ | --------------------------- | ----------- | ----------------- |
| `automation_event_type_lookup`             | configuring, project        | read        | both              |
| `automation_taq_construct_lookup`          | configuring, project        | read        | both              |
| `automation_taq_create`                    | configuring                 | write       | both              |
| `automation_taq_delete`                    | configuring                 | destructive | both              |
| `automation_taq_exec`                      | usage                       | write       | both              |
| `automation_taq_execution_trace`           | usage                       | read        | both              |
| `automation_taq_executions`                | usage                       | read        | both              |
| `automation_taq_lookup`                    | configuring                 | read        | both              |
| `automation_taq_undelete`                  | configuring                 | write       | both              |
| `automation_taq_update`                    | configuring                 | write       | both              |
| `automation_trigger_create`                | configuring                 | write       | both              |
| `automation_trigger_delete`                | configuring                 | destructive | both              |
| `automation_trigger_lookup`                | configuring                 | read        | both              |
| `automation_trigger_undelete`              | configuring                 | write       | both              |
| `automation_trigger_update`                | configuring                 | write       | both              |
| `automation_workflow_create`               | configuring                 | write       | both              |
| `automation_workflow_delete`               | configuring                 | destructive | both              |
| `automation_workflow_exec`                 | usage                       | write       | both              |
| `automation_workflow_execution_trace`      | usage                       | read        | both              |
| `automation_workflow_executions`           | usage                       | read        | both              |
| `automation_workflow_function_lookup`      | configuring, project        | read        | both              |
| `automation_workflow_lookup`               | configuring                 | read        | both              |
| `automation_workflow_undelete`             | configuring                 | write       | both              |
| `automation_workflow_update`               | configuring                 | write       | both              |
| `compose_chart_color_scheme_create`        | configuring                 | write       | both              |
| `compose_chart_color_scheme_delete`        | configuring                 | destructive | both              |
| `compose_chart_color_scheme_lookup`        | configuring, usage          | read        | both              |
| `compose_chart_color_scheme_update`        | configuring                 | write       | both              |
| `compose_chart_create`                     | configuring                 | write       | both              |
| `compose_chart_delete`                     | configuring                 | destructive | both              |
| `compose_chart_lookup`                     | configuring, usage          | read        | both              |
| `compose_chart_undelete`                   | configuring                 | write       | both              |
| `compose_chart_update`                     | configuring                 | write       | both              |
| `compose_module_create`                    | configuring                 | write       | both              |
| `compose_module_delete`                    | configuring                 | destructive | both              |
| `compose_module_lookup`                    | configuring, usage          | read        | both              |
| `compose_module_undelete`                  | configuring                 | write       | both              |
| `compose_module_update`                    | configuring                 | write       | both              |
| `compose_namespace_create`                 | configuring                 | write       | both              |
| `compose_namespace_delete`                 | configuring                 | destructive | both              |
| `compose_namespace_lookup`                 | configuring, usage          | read        | both              |
| `compose_namespace_undelete`               | configuring                 | write       | both              |
| `compose_namespace_update`                 | configuring                 | write       | both              |
| `compose_page_block_schema`                | configuring, project        | read        | both              |
| `compose_page_create`                      | configuring                 | write       | both              |
| `compose_page_delete`                      | configuring                 | destructive | both              |
| `compose_page_layout_create`               | configuring                 | write       | both              |
| `compose_page_layout_delete`               | configuring                 | destructive | both              |
| `compose_page_layout_lookup`               | configuring                 | read        | both              |
| `compose_page_layout_update`               | configuring                 | write       | both              |
| `compose_page_lookup`                      | configuring                 | read        | both              |
| `compose_page_remove_blocks`               | configuring                 | write       | both              |
| `compose_page_reorder`                     | configuring                 | write       | both              |
| `compose_page_undelete`                    | configuring                 | write       | both              |
| `compose_page_update`                      | configuring                 | write       | both              |
| `compose_record_create`                    | usage                       | write       | both              |
| `compose_record_delete`                    | usage                       | destructive | both              |
| `compose_record_draft`                     | usage                       | read        | both              |
| `compose_record_lookup`                    | usage                       | read        | both              |
| `compose_record_report`                    | usage                       | read        | both              |
| `compose_record_undelete`                  | usage                       | write       | both              |
| `compose_record_update`                    | usage                       | write       | both              |
| `discovery_search`                         | usage                       | read        | both, conditional |
| `system_agent_create`                      | configuring                 | write       | both              |
| `system_agent_delete`                      | configuring                 | destructive | both              |
| `system_agent_exec`                        | usage                       | write       | both              |
| `system_agent_lookup`                      | configuring                 | read        | both              |
| `system_agent_undelete`                    | configuring                 | write       | both              |
| `system_agent_update`                      | configuring                 | write       | both              |
| `system_application_create`                | configuring                 | write       | both              |
| `system_application_delete`                | configuring                 | destructive | both              |
| `system_application_flag`                  | configuring                 | write       | both              |
| `system_application_lookup`                | configuring                 | read        | both              |
| `system_application_reorder`               | configuring                 | write       | both              |
| `system_application_source_get`            | configuring                 | read        | both              |
| `system_application_source_set`            | configuring                 | write       | both              |
| `system_application_undelete`              | configuring                 | write       | both              |
| `system_application_unflag`                | configuring                 | write       | both              |
| `system_application_update`                | configuring                 | write       | both              |
| `system_auth_client_create`                | configuring                 | write       | both              |
| `system_auth_client_delete`                | configuring                 | destructive | both              |
| `system_auth_client_lookup`                | configuring                 | read        | both              |
| `system_auth_client_undelete`              | configuring                 | write       | both              |
| `system_auth_client_update`                | configuring                 | write       | both              |
| `system_chatbot_create`                    | configuring                 | write       | both              |
| `system_chatbot_delete`                    | configuring                 | destructive | both              |
| `system_chatbot_lookup`                    | configuring                 | read        | both              |
| `system_chatbot_regenerate_key`            | configuring                 | write       | both              |
| `system_chatbot_undelete`                  | configuring                 | write       | both              |
| `system_chatbot_update`                    | configuring                 | write       | both              |
| `system_llm_provider_lookup`               | configuring, project        | read        | both              |
| `system_permission_grant`                  | configuring                 | write       | both              |
| `system_permission_lookup`                 | configuring                 | read        | both              |
| `system_permission_revoke`                 | configuring                 | destructive | both              |
| `system_permission_schema`                 | configuring                 | read        | both              |
| `system_project_agent_create`              | project                     | write       | both              |
| `system_project_agent_delete`              | project                     | destructive | both              |
| `system_project_agent_exec`                | project                     | write       | both              |
| `system_project_agent_lookup`              | project                     | read        | both              |
| `system_project_agent_undelete`            | project                     | write       | both              |
| `system_project_agent_update`              | project                     | write       | both              |
| `system_project_application_create`        | project                     | write       | both              |
| `system_project_application_delete`        | project                     | destructive | both              |
| `system_project_application_link`          | project                     | write       | both              |
| `system_project_application_lookup`        | project                     | read        | both              |
| `system_project_application_source_get`    | project                     | read        | both              |
| `system_project_application_source_set`    | project                     | write       | both              |
| `system_project_application_undelete`      | project                     | write       | both              |
| `system_project_application_unlink`        | project                     | destructive | both              |
| `system_project_application_update`        | project                     | write       | both              |
| `system_project_chart_color_scheme_create` | project                     | write       | both              |
| `system_project_chart_color_scheme_delete` | project                     | destructive | both              |
| `system_project_chart_color_scheme_lookup` | project                     | read        | both              |
| `system_project_chart_color_scheme_update` | project                     | write       | both              |
| `system_project_chart_create`              | project                     | write       | both              |
| `system_project_chart_delete`              | project                     | destructive | both              |
| `system_project_chart_lookup`              | project                     | read        | both              |
| `system_project_chart_undelete`            | project                     | write       | both              |
| `system_project_chart_update`              | project                     | write       | both              |
| `system_project_chatbot_create`            | project                     | write       | both              |
| `system_project_chatbot_delete`            | project                     | destructive | both              |
| `system_project_chatbot_lookup`            | project                     | read        | both              |
| `system_project_chatbot_regenerate_key`    | project                     | write       | both              |
| `system_project_chatbot_undelete`          | project                     | write       | both              |
| `system_project_chatbot_update`            | project                     | write       | both              |
| `system_project_create`                    | project                     | write       | both              |
| `system_project_end_user_create`           | project                     | write       | both              |
| `system_project_end_user_lookup`           | project                     | read        | both              |
| `system_project_end_user_notice_lookup`    | project                     | read        | both              |
| `system_project_end_user_notice_publish`   | project                     | write       | both              |
| `system_project_end_user_notice_update`    | project                     | write       | both              |
| `system_project_end_user_remove`           | project                     | destructive | both              |
| `system_project_end_user_update`           | project                     | write       | both              |
| `system_project_governance_lookup`         | project                     | read        | both              |
| `system_project_governance_update`         | project                     | write       | both              |
| `system_project_knowledge_base_create`     | project                     | write       | both              |
| `system_project_knowledge_base_delete`     | project                     | destructive | both              |
| `system_project_knowledge_base_lookup`     | project                     | read        | both              |
| `system_project_knowledge_base_undelete`   | project                     | write       | both              |
| `system_project_knowledge_base_update`     | project                     | write       | both              |
| `system_project_lookup`                    | project                     | read        | both              |
| `system_project_member_add`                | project                     | write       | both              |
| `system_project_member_lookup`             | project                     | read        | both              |
| `system_project_member_remove`             | project                     | destructive | both              |
| `system_project_member_role_lookup`        | project                     | read        | both              |
| `system_project_member_role_reset`         | project                     | destructive | both              |
| `system_project_member_role_update`        | project                     | destructive | both              |
| `system_project_module_create`             | project                     | write       | both              |
| `system_project_module_delete`             | project                     | destructive | both              |
| `system_project_module_lookup`             | project                     | read        | both              |
| `system_project_module_undelete`           | project                     | write       | both              |
| `system_project_module_update`             | project                     | write       | both              |
| `system_project_page_create`               | project                     | write       | both              |
| `system_project_page_delete`               | project                     | destructive | both              |
| `system_project_page_layout_create`        | project                     | write       | both              |
| `system_project_page_layout_delete`        | project                     | destructive | both              |
| `system_project_page_layout_lookup`        | project                     | read        | both              |
| `system_project_page_layout_update`        | project                     | write       | both              |
| `system_project_page_lookup`               | project                     | read        | both              |
| `system_project_page_remove_blocks`        | project                     | write       | both              |
| `system_project_page_reorder`              | project                     | write       | both              |
| `system_project_page_undelete`             | project                     | write       | both              |
| `system_project_page_update`               | project                     | write       | both              |
| `system_project_permission_allow`          | project                     | write       | both              |
| `system_project_permission_lookup`         | project                     | read        | both              |
| `system_project_permission_revoke`         | project                     | destructive | both              |
| `system_project_policy_create`             | project                     | write       | both              |
| `system_project_policy_delete`             | project                     | destructive | both              |
| `system_project_policy_lookup`             | project                     | read        | both              |
| `system_project_policy_update`             | project                     | write       | both              |
| `system_project_record_create`             | project                     | write       | both              |
| `system_project_record_delete`             | project                     | destructive | both              |
| `system_project_record_draft`              | project                     | read        | both              |
| `system_project_record_lookup`             | project                     | read        | both              |
| `system_project_record_report`             | project                     | read        | both              |
| `system_project_record_undelete`           | project                     | write       | both              |
| `system_project_record_update`             | project                     | write       | both              |
| `system_project_risk_framework_create`     | project                     | write       | both              |
| `system_project_risk_framework_delete`     | project                     | destructive | both              |
| `system_project_risk_framework_lookup`     | project                     | read        | both              |
| `system_project_risk_framework_update`     | project                     | write       | both              |
| `system_project_risk_scenario_create`      | project                     | write       | both              |
| `system_project_risk_scenario_delete`      | project                     | destructive | both              |
| `system_project_risk_scenario_lookup`      | project                     | read        | both              |
| `system_project_risk_scenario_update`      | project                     | write       | both              |
| `system_project_role_archive`              | project                     | write       | both              |
| `system_project_role_clone_rules`          | project                     | destructive | both              |
| `system_project_role_create`               | project                     | write       | both              |
| `system_project_role_delete`               | project                     | destructive | both              |
| `system_project_role_lookup`               | project                     | read        | both              |
| `system_project_role_member_add`           | project                     | write       | both              |
| `system_project_role_member_list`          | project                     | read        | both              |
| `system_project_role_member_remove`        | project                     | write       | both              |
| `system_project_role_unarchive`            | project                     | write       | both              |
| `system_project_role_undelete`             | project                     | write       | both              |
| `system_project_role_update`               | project                     | write       | both              |
| `system_project_sensitive_data_create`     | project                     | write       | both              |
| `system_project_sensitive_data_delete`     | project                     | destructive | both              |
| `system_project_sensitive_data_lookup`     | project                     | read        | both              |
| `system_project_sensitive_data_update`     | project                     | write       | both              |
| `system_project_status`                    | project                     | read        | both              |
| `system_project_taq_create`                | project                     | write       | both              |
| `system_project_taq_delete`                | project                     | destructive | both              |
| `system_project_taq_exec`                  | project                     | write       | both              |
| `system_project_taq_execution_trace`       | project                     | read        | both              |
| `system_project_taq_executions`            | project                     | read        | both              |
| `system_project_taq_lookup`                | project                     | read        | both              |
| `system_project_taq_undelete`              | project                     | write       | both              |
| `system_project_taq_update`                | project                     | write       | both              |
| `system_project_trigger_create`            | project                     | write       | both              |
| `system_project_trigger_delete`            | project                     | destructive | both              |
| `system_project_trigger_lookup`            | project                     | read        | both              |
| `system_project_trigger_undelete`          | project                     | write       | both              |
| `system_project_trigger_update`            | project                     | write       | both              |
| `system_project_update`                    | project                     | write       | both              |
| `system_project_user_lookup`               | project                     | read        | both              |
| `system_project_workflow_create`           | project                     | write       | both              |
| `system_project_workflow_delete`           | project                     | destructive | both              |
| `system_project_workflow_exec`             | project                     | write       | both              |
| `system_project_workflow_execution_trace`  | project                     | read        | both              |
| `system_project_workflow_executions`       | project                     | read        | both              |
| `system_project_workflow_lookup`           | project                     | read        | both              |
| `system_project_workflow_undelete`         | project                     | write       | both              |
| `system_project_workflow_update`           | project                     | write       | both              |
| `system_reminder_create`                   | usage                       | write       | both              |
| `system_reminder_delete`                   | usage                       | destructive | both              |
| `system_reminder_dismiss`                  | usage                       | write       | both              |
| `system_reminder_lookup`                   | usage                       | read        | both              |
| `system_reminder_snooze`                   | usage                       | write       | both              |
| `system_reminder_undismiss`                | usage                       | write       | both              |
| `system_reminder_update`                   | usage                       | write       | both              |
| `system_role_archive`                      | configuring                 | write       | both              |
| `system_role_clone_rules`                  | configuring                 | destructive | both              |
| `system_role_create`                       | configuring                 | write       | both              |
| `system_role_delete`                       | configuring                 | destructive | both              |
| `system_role_lookup`                       | configuring                 | read        | both              |
| `system_role_member_add`                   | configuring                 | write       | both              |
| `system_role_member_list`                  | configuring                 | read        | both              |
| `system_role_member_remove`                | configuring                 | write       | both              |
| `system_role_unarchive`                    | configuring                 | write       | both              |
| `system_role_undelete`                     | configuring                 | write       | both              |
| `system_role_update`                       | configuring                 | write       | both              |
| `system_skill_lookup`                      | configuring, project, usage | read        | both              |
| `system_theme_lookup`                      | configuring, project        | read        | both              |
| `system_theme_update`                      | configuring                 | write       | both              |
| `system_user_create`                       | configuring                 | write       | both              |
| `system_user_delete`                       | configuring                 | destructive | both              |
| `system_user_group_create`                 | configuring                 | write       | both              |
| `system_user_group_delete`                 | configuring                 | destructive | both              |
| `system_user_group_lookup`                 | configuring                 | read        | both              |
| `system_user_group_member_add`             | configuring                 | write       | both              |
| `system_user_group_member_list`            | configuring                 | read        | both              |
| `system_user_group_undelete`               | configuring                 | write       | both              |
| `system_user_group_update`                 | configuring                 | write       | both              |
| `system_user_lookup`                       | configuring                 | read        | both              |
| `system_user_set_email_confirmed`          | configuring                 | write       | both              |
| `system_user_suspend`                      | configuring                 | write       | both              |
| `system_user_undelete`                     | configuring                 | write       | both              |
| `system_user_unsuspend`                    | configuring                 | write       | both              |
| `system_user_update`                       | configuring                 | write       | both              |

### Conditionally registered

Present in the table above, but not on every instance.

| Tool               | Registered when                                                                  |
| ------------------ | -------------------------------------------------------------------------------- |
| `discovery_search` | `DISCOVERY_ENABLED`, `DISCOVERY_BASE_URL` and `DISCOVERY_JWT_SECRET` are all set |

## Totals

| Dimension | Value                       | Tools |
| --------- | --------------------------- | ----- |
| group     | configuring                 | 98    |
| group     | configuring, project        | 6     |
| group     | configuring, project, usage | 1     |
| group     | configuring, usage          | 4     |
| group     | project                     | 129   |
| group     | usage                       | 22    |
| risk      | destructive                 | 45    |
| risk      | read                        | 72    |
| risk      | write                       | 143   |
