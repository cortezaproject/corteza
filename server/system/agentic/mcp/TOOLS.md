# MCP tool coverage

Generated. Do not edit by hand — run:

```sh
cd server && go test ./tests/mcp/ -run TestToolsMatrix -update
```

Resource-to-tool naming is fixed by `RESOURCES.md`; the rules these
tools are held to are in `CONVENTIONS.md`.

This is the registry. Two more tools answer over HTTP and are deliberately
not here — `human_tool_search` and `human_tool_load` belong to the transport
rather than to @Human, and are added to the MCP server directly
(`pkg/mcpkit/server.go`, `registerMetaTools`). A `tools/list` returns them
too, so a live listing is two longer than this table.

## Registered tools (400)

| Tool | Group | Risk | Surface |
|---|---|---|---|
| `automation_event_type_lookup` | configuring, project | read | both |
| `automation_taq_construct_lookup` | configuring, project | read | both |
| `automation_taq_create` | configuring | write | both |
| `automation_taq_delete` | configuring | destructive | both |
| `automation_taq_exec` | usage | write | both |
| `automation_taq_execution_trace` | usage | read | both |
| `automation_taq_executions` | usage | read | both |
| `automation_taq_lookup` | configuring | read | both |
| `automation_taq_script_test` | configuring | read | both |
| `automation_taq_undelete` | configuring | write | both |
| `automation_taq_update` | configuring | write | both |
| `automation_trigger_create` | configuring | write | both |
| `automation_trigger_delete` | configuring | destructive | both |
| `automation_trigger_lookup` | configuring | read | both |
| `automation_trigger_undelete` | configuring | write | both |
| `automation_trigger_update` | configuring | write | both |
| `automation_workflow_create` | configuring | write | both |
| `automation_workflow_delete` | configuring | destructive | both |
| `automation_workflow_exec` | usage | write | both |
| `automation_workflow_execution_trace` | usage | read | both |
| `automation_workflow_executions` | usage | read | both |
| `automation_workflow_function_lookup` | configuring, project | read | both |
| `automation_workflow_lookup` | configuring | read | both |
| `automation_workflow_undelete` | configuring | write | both |
| `automation_workflow_update` | configuring | write | both |
| `compose_chart_color_scheme_create` | configuring | write | both |
| `compose_chart_color_scheme_delete` | configuring | destructive | both |
| `compose_chart_color_scheme_lookup` | configuring, usage | read | both |
| `compose_chart_color_scheme_update` | configuring | write | both |
| `compose_chart_create` | configuring | write | both |
| `compose_chart_delete` | configuring | destructive | both |
| `compose_chart_lookup` | configuring, usage | read | both |
| `compose_chart_undelete` | configuring | write | both |
| `compose_chart_update` | configuring | write | both |
| `compose_module_create` | configuring | write | both |
| `compose_module_delete` | configuring | destructive | both |
| `compose_module_lookup` | configuring, usage | read | both |
| `compose_module_undelete` | configuring | write | both |
| `compose_module_update` | configuring | write | both |
| `compose_namespace_create` | configuring | write | both |
| `compose_namespace_delete` | configuring | destructive | both |
| `compose_namespace_lookup` | configuring, usage | read | both |
| `compose_namespace_undelete` | configuring | write | both |
| `compose_namespace_update` | configuring | write | both |
| `compose_page_block_schema` | configuring, project | read | both |
| `compose_page_create` | configuring | write | both |
| `compose_page_delete` | configuring | destructive | both |
| `compose_page_layout_create` | configuring | write | both |
| `compose_page_layout_delete` | configuring | destructive | both |
| `compose_page_layout_lookup` | configuring | read | both |
| `compose_page_layout_update` | configuring | write | both |
| `compose_page_lookup` | configuring | read | both |
| `compose_page_remove_blocks` | configuring | write | both |
| `compose_page_reorder` | configuring | write | both |
| `compose_page_undelete` | configuring | write | both |
| `compose_page_update` | configuring | write | both |
| `compose_record_create` | usage | write | both |
| `compose_record_delete` | usage | destructive | both |
| `compose_record_draft` | usage | read | both |
| `compose_record_lookup` | usage | read | both |
| `compose_record_report` | usage | read | both |
| `compose_record_undelete` | usage | write | both |
| `compose_record_update` | usage | write | both |
| `discovery_search` | usage | read | both, conditional |
| `system_agent_create` | configuring | write | both |
| `system_agent_delete` | configuring | destructive | both |
| `system_agent_exec` | usage | write | both |
| `system_agent_lookup` | configuring | read | both |
| `system_agent_undelete` | configuring | write | both |
| `system_agent_update` | configuring | write | both |
| `system_ai_conversation_lookup` | configuring | read | both |
| `system_application_create` | configuring | write | both |
| `system_application_delete` | configuring | destructive | both |
| `system_application_flag` | configuring | write | both |
| `system_application_lookup` | configuring | read | both |
| `system_application_public_check` | configuring | read | both |
| `system_application_public_set` | configuring | write | both |
| `system_application_reorder` | configuring | write | both |
| `system_application_source_get` | configuring | read | both |
| `system_application_source_set` | configuring | write | both |
| `system_application_undelete` | configuring | write | both |
| `system_application_unflag` | configuring | write | both |
| `system_application_update` | configuring | write | both |
| `system_auth_client_create` | configuring | write | both |
| `system_auth_client_delete` | configuring | destructive | both |
| `system_auth_client_lookup` | configuring | read | both |
| `system_auth_client_undelete` | configuring | write | both |
| `system_auth_client_update` | configuring | write | both |
| `system_chat_message_create` | usage | write | both |
| `system_chat_message_delete` | usage | destructive | both |
| `system_chat_message_lookup` | usage | read | both |
| `system_chat_message_react` | usage | write | both |
| `system_chat_message_update` | usage | write | both |
| `system_chat_room_create` | usage | write | both |
| `system_chat_room_lookup` | usage | read | both |
| `system_chat_room_member_add` | usage | write | both |
| `system_chatbot_create` | configuring | write | both |
| `system_chatbot_delete` | configuring | destructive | both |
| `system_chatbot_lookup` | configuring | read | both |
| `system_chatbot_regenerate_key` | configuring | write | both |
| `system_chatbot_undelete` | configuring | write | both |
| `system_chatbot_update` | configuring | write | both |
| `system_configured_connection_check` | configuring | read | both |
| `system_configured_connection_create` | configuring | write | both |
| `system_configured_connection_delete` | configuring | destructive | both |
| `system_configured_connection_enable` | configuring | write | both |
| `system_configured_connection_lookup` | configuring | read | both |
| `system_configured_connection_update` | configuring | write | both |
| `system_connection_install` | configuring | write | both |
| `system_connection_lookup` | configuring | read | both |
| `system_connection_resync` | configuring | write | both |
| `system_email_server_lookup` | configuring | read | both |
| `system_export_link` | site-promotion | write | both |
| `system_federation_exposed_module_create` | configuring | write | both, conditional |
| `system_federation_exposed_module_delete` | configuring | destructive | both, conditional |
| `system_federation_exposed_module_lookup` | configuring | read | both, conditional |
| `system_federation_exposed_module_update` | configuring | write | both, conditional |
| `system_federation_module_mapping_create` | configuring | write | both, conditional |
| `system_federation_module_mapping_lookup` | configuring | read | both, conditional |
| `system_federation_module_mapping_update` | configuring | write | both, conditional |
| `system_federation_node_confirm` | configuring | write | both, conditional |
| `system_federation_node_create` | configuring | write | both, conditional |
| `system_federation_node_delete` | configuring | destructive | both, conditional |
| `system_federation_node_lookup` | configuring | read | both, conditional |
| `system_federation_node_pair` | configuring | write | both, conditional |
| `system_federation_node_pair_uri` | configuring | write | both, conditional |
| `system_federation_node_undelete` | configuring | write | both, conditional |
| `system_federation_node_update` | configuring | write | both, conditional |
| `system_federation_shared_module_lookup` | configuring | read | both, conditional |
| `system_import_apply` | site-promotion | write | both |
| `system_import_discard` | site-promotion | write | both |
| `system_import_fetch` | site-promotion | write | both |
| `system_import_plan` | site-promotion | read | both |
| `system_import_prune` | site-promotion | destructive | both |
| `system_label_create` | configuring | write | both |
| `system_label_delete` | configuring | destructive | both |
| `system_label_lookup` | configuring | read | both |
| `system_label_update` | configuring | write | both |
| `system_link_resolve` | usage | read | both |
| `system_llm_provider_lookup` | configuring, project, site-promotion | read | both |
| `system_llm_provider_update` | configuring | write | both |
| `system_permission_grant` | configuring | write | both |
| `system_permission_lookup` | configuring | read | both |
| `system_permission_revoke` | configuring | destructive | both |
| `system_permission_schema` | configuring | read | both |
| `system_project_agent_create` | project | write | both |
| `system_project_agent_delete` | project | destructive | both |
| `system_project_agent_exec` | project | write | both |
| `system_project_agent_lookup` | project | read | both |
| `system_project_agent_undelete` | project | write | both |
| `system_project_agent_update` | project | write | both |
| `system_project_ai_system_create` | project | write | both |
| `system_project_ai_system_delete` | project | destructive | both |
| `system_project_ai_system_lookup` | project | read | both |
| `system_project_ai_system_update` | project | write | both |
| `system_project_application_create` | project | write | both |
| `system_project_application_delete` | project | destructive | both |
| `system_project_application_link` | project | write | both |
| `system_project_application_lookup` | project | read | both |
| `system_project_application_public_check` | project | read | both |
| `system_project_application_public_set` | project | write | both |
| `system_project_application_source_get` | project | read | both |
| `system_project_application_source_set` | project | write | both |
| `system_project_application_undelete` | project | write | both |
| `system_project_application_unlink` | project | destructive | both |
| `system_project_application_update` | project | write | both |
| `system_project_approval_lookup` | project | read | both |
| `system_project_auth_client_create` | project | write | both |
| `system_project_auth_client_delete` | project | destructive | both |
| `system_project_auth_client_lookup` | project | read | both |
| `system_project_auth_client_update` | project | write | both |
| `system_project_cdn_create` | project | write | both |
| `system_project_cdn_delete` | project | destructive | both |
| `system_project_cdn_lookup` | project | read | both |
| `system_project_cdn_update` | project | write | both |
| `system_project_cdnjs_set` | project | write | both |
| `system_project_chart_color_scheme_create` | project | write | both |
| `system_project_chart_color_scheme_delete` | project | destructive | both |
| `system_project_chart_color_scheme_lookup` | project | read | both |
| `system_project_chart_color_scheme_update` | project | write | both |
| `system_project_chart_create` | project | write | both |
| `system_project_chart_delete` | project | destructive | both |
| `system_project_chart_lookup` | project | read | both |
| `system_project_chart_undelete` | project | write | both |
| `system_project_chart_update` | project | write | both |
| `system_project_chatbot_create` | project | write | both |
| `system_project_chatbot_delete` | project | destructive | both |
| `system_project_chatbot_lookup` | project | read | both |
| `system_project_chatbot_regenerate_key` | project | write | both |
| `system_project_chatbot_undelete` | project | write | both |
| `system_project_chatbot_update` | project | write | both |
| `system_project_configured_connection_check` | project | read | both |
| `system_project_configured_connection_create` | project | write | both |
| `system_project_configured_connection_delete` | project | destructive | both |
| `system_project_configured_connection_enable` | project | write | both |
| `system_project_configured_connection_lookup` | project | read | both |
| `system_project_configured_connection_update` | project | write | both |
| `system_project_connection_lookup` | project | read | both |
| `system_project_connection_permit` | project | write | both |
| `system_project_connection_unpermit` | project | destructive | both |
| `system_project_create` | project | write | both |
| `system_project_dpia_create` | project | write | both |
| `system_project_dpia_delete` | project | destructive | both |
| `system_project_dpia_lookup` | project | read | both |
| `system_project_dpia_update` | project | write | both |
| `system_project_end_user_add` | project | write | both |
| `system_project_end_user_create` | project | write | both |
| `system_project_end_user_lookup` | project | read | both |
| `system_project_end_user_notice_lookup` | project | read | both |
| `system_project_end_user_notice_publish` | project | write | both |
| `system_project_end_user_notice_update` | project | write | both |
| `system_project_end_user_remove` | project | destructive | both |
| `system_project_end_user_update` | project | write | both |
| `system_project_event_lookup` | project | read | both |
| `system_project_external_form_create` | project | write | both |
| `system_project_external_form_delete` | project | destructive | both |
| `system_project_external_form_lookup` | project | read | both |
| `system_project_external_form_update` | project | write | both |
| `system_project_gate_lookup` | project, site-promotion | read | both |
| `system_project_governance_lookup` | project | read | both |
| `system_project_governance_update` | project | write | both |
| `system_project_knowledge_base_create` | project | write | both |
| `system_project_knowledge_base_delete` | project | destructive | both |
| `system_project_knowledge_base_lookup` | project | read | both |
| `system_project_knowledge_base_search` | project | read | both |
| `system_project_knowledge_base_undelete` | project | write | both |
| `system_project_knowledge_base_update` | project | write | both |
| `system_project_knowledge_register_create` | project | write | both |
| `system_project_knowledge_register_delete` | project | destructive | both |
| `system_project_knowledge_register_lookup` | project | read | both |
| `system_project_knowledge_register_update` | project | write | both |
| `system_project_knowledge_source_create` | project | write | both |
| `system_project_knowledge_source_delete` | project | destructive | both |
| `system_project_knowledge_source_lookup` | project | read | both |
| `system_project_knowledge_source_refresh` | project | write | both |
| `system_project_label_create` | project | write | both |
| `system_project_label_delete` | project | destructive | both |
| `system_project_label_lookup` | project | read | both |
| `system_project_label_update` | project | write | both |
| `system_project_lookup` | project, site-promotion | read | both |
| `system_project_mcp_session_lookup` | project | read | both |
| `system_project_member_add` | project | write | both |
| `system_project_member_lookup` | project | read | both |
| `system_project_member_remove` | project | destructive | both |
| `system_project_member_role_lookup` | project | read | both |
| `system_project_member_role_reset` | project | destructive | both |
| `system_project_member_role_update` | project | destructive | both |
| `system_project_module_create` | project | write | both |
| `system_project_module_delete` | project | destructive | both |
| `system_project_module_lookup` | project | read | both |
| `system_project_module_undelete` | project | write | both |
| `system_project_module_update` | project | write | both |
| `system_project_monitoring_rule_create` | project | write | both |
| `system_project_monitoring_rule_delete` | project | destructive | both |
| `system_project_monitoring_rule_event_lookup` | project | read | both |
| `system_project_monitoring_rule_lookup` | project | read | both |
| `system_project_monitoring_rule_update` | project | write | both |
| `system_project_page_create` | project | write | both |
| `system_project_page_delete` | project | destructive | both |
| `system_project_page_layout_create` | project | write | both |
| `system_project_page_layout_delete` | project | destructive | both |
| `system_project_page_layout_lookup` | project | read | both |
| `system_project_page_layout_update` | project | write | both |
| `system_project_page_lookup` | project | read | both |
| `system_project_page_remove_blocks` | project | write | both |
| `system_project_page_reorder` | project | write | both |
| `system_project_page_undelete` | project | write | both |
| `system_project_page_update` | project | write | both |
| `system_project_permission_allow` | project | write | both |
| `system_project_permission_lookup` | project | read | both |
| `system_project_permission_revoke` | project | destructive | both |
| `system_project_policy_create` | project | write | both |
| `system_project_policy_delete` | project | destructive | both |
| `system_project_policy_lookup` | project | read | both |
| `system_project_policy_update` | project | write | both |
| `system_project_publish` | project, site-promotion | write | both |
| `system_project_pwa_create` | project | write | both |
| `system_project_pwa_delete` | project | destructive | both |
| `system_project_pwa_lookup` | project | read | both |
| `system_project_pwa_update` | project | write | both |
| `system_project_record_create` | project | write | both |
| `system_project_record_delete` | project | destructive | both |
| `system_project_record_draft` | project | read | both |
| `system_project_record_lookup` | project | read | both |
| `system_project_record_report` | project | read | both |
| `system_project_record_undelete` | project | write | both |
| `system_project_record_update` | project | write | both |
| `system_project_request_assign` | project | write | both |
| `system_project_request_create` | project | write | both |
| `system_project_request_lookup` | project | read | both |
| `system_project_request_message_create` | project | write | both |
| `system_project_request_message_update` | project | write | both |
| `system_project_request_person_add` | project | write | both |
| `system_project_request_person_remove` | project | write | both |
| `system_project_request_update` | project | write | both |
| `system_project_risk_framework_create` | project | write | both |
| `system_project_risk_framework_delete` | project | destructive | both |
| `system_project_risk_framework_lookup` | project | read | both |
| `system_project_risk_framework_update` | project | write | both |
| `system_project_risk_scenario_create` | project | write | both |
| `system_project_risk_scenario_delete` | project | destructive | both |
| `system_project_risk_scenario_lookup` | project | read | both |
| `system_project_risk_scenario_update` | project | write | both |
| `system_project_role_archive` | project | write | both |
| `system_project_role_clone_rules` | project | destructive | both |
| `system_project_role_create` | project | write | both |
| `system_project_role_delete` | project | destructive | both |
| `system_project_role_lookup` | project | read | both |
| `system_project_role_member_add` | project | write | both |
| `system_project_role_member_list` | project | read | both |
| `system_project_role_member_remove` | project | write | both |
| `system_project_role_unarchive` | project | write | both |
| `system_project_role_undelete` | project | write | both |
| `system_project_role_update` | project | write | both |
| `system_project_runtime_enforcement_create` | project | write | both |
| `system_project_runtime_enforcement_delete` | project | destructive | both |
| `system_project_runtime_enforcement_lookup` | project | read | both |
| `system_project_runtime_enforcement_update` | project | write | both |
| `system_project_sensitive_data_create` | project | write | both |
| `system_project_sensitive_data_delete` | project | destructive | both |
| `system_project_sensitive_data_lookup` | project | read | both |
| `system_project_sensitive_data_update` | project | write | both |
| `system_project_status` | project | read | both |
| `system_project_submission_create` | project | write | both |
| `system_project_submission_lookup` | project | read | both |
| `system_project_submission_update` | project | write | both |
| `system_project_taq_create` | project | write | both |
| `system_project_taq_delete` | project | destructive | both |
| `system_project_taq_exec` | project | write | both |
| `system_project_taq_execution_trace` | project | read | both |
| `system_project_taq_executions` | project | read | both |
| `system_project_taq_lookup` | project | read | both |
| `system_project_taq_script_test` | project | read | both |
| `system_project_taq_undelete` | project | write | both |
| `system_project_taq_update` | project | write | both |
| `system_project_trigger_create` | project | write | both |
| `system_project_trigger_delete` | project | destructive | both |
| `system_project_trigger_lookup` | project | read | both |
| `system_project_trigger_undelete` | project | write | both |
| `system_project_trigger_update` | project | write | both |
| `system_project_update` | project | write | both |
| `system_project_user_group_create` | project | write | both |
| `system_project_user_group_delete` | project | destructive | both |
| `system_project_user_group_lookup` | project | read | both |
| `system_project_user_group_member_add` | project | write | both |
| `system_project_user_group_member_list` | project | read | both |
| `system_project_user_group_undelete` | project | write | both |
| `system_project_user_group_update` | project | write | both |
| `system_project_user_lookup` | project | read | both |
| `system_project_workflow_create` | project | write | both |
| `system_project_workflow_delete` | project | destructive | both |
| `system_project_workflow_exec` | project | write | both |
| `system_project_workflow_execution_trace` | project | read | both |
| `system_project_workflow_executions` | project | read | both |
| `system_project_workflow_lookup` | project | read | both |
| `system_project_workflow_undelete` | project | write | both |
| `system_project_workflow_update` | project | write | both |
| `system_reminder_create` | usage | write | both |
| `system_reminder_delete` | usage | destructive | both |
| `system_reminder_dismiss` | usage | write | both |
| `system_reminder_lookup` | usage | read | both |
| `system_reminder_snooze` | usage | write | both |
| `system_reminder_undismiss` | usage | write | both |
| `system_reminder_update` | usage | write | both |
| `system_role_archive` | configuring | write | both |
| `system_role_clone_rules` | configuring | destructive | both |
| `system_role_create` | configuring | write | both |
| `system_role_delete` | configuring | destructive | both |
| `system_role_lookup` | configuring | read | both |
| `system_role_member_add` | configuring | write | both |
| `system_role_member_list` | configuring | read | both |
| `system_role_member_remove` | configuring | write | both |
| `system_role_unarchive` | configuring | write | both |
| `system_role_undelete` | configuring | write | both |
| `system_role_update` | configuring | write | both |
| `system_script_exec` | usage | write | both |
| `system_script_lookup` | configuring | read | both |
| `system_signup_lookup` | configuring | read | both |
| `system_signup_update` | configuring | write | both |
| `system_skill_lookup` | configuring, project, site-promotion, usage | read | both |
| `system_theme_lookup` | configuring, project | read | both |
| `system_theme_update` | configuring | write | both |
| `system_topbar_lookup` | configuring | read | both |
| `system_topbar_update` | configuring | write | both |
| `system_user_create` | configuring | write | both |
| `system_user_delete` | configuring | destructive | both |
| `system_user_group_create` | configuring | write | both |
| `system_user_group_delete` | configuring | destructive | both |
| `system_user_group_lookup` | configuring | read | both |
| `system_user_group_member_add` | configuring | write | both |
| `system_user_group_member_list` | configuring | read | both |
| `system_user_group_undelete` | configuring | write | both |
| `system_user_group_update` | configuring | write | both |
| `system_user_lookup` | configuring | read | both |
| `system_user_set_email_confirmed` | configuring | write | both |
| `system_user_suspend` | configuring | write | both |
| `system_user_undelete` | configuring | write | both |
| `system_user_unsuspend` | configuring | write | both |
| `system_user_update` | configuring | write | both |
| `system_view_show` | usage | read | both |

### Conditionally registered

Present in the table above, but not on every instance.

| Tool | Registered when |
|---|---|
| `discovery_search` | `DISCOVERY_ENABLED`, `DISCOVERY_BASE_URL` and `DISCOVERY_JWT_SECRET` are all set |
| `system_federation_exposed_module_create` | `FEDERATION_ENABLED` is set |
| `system_federation_exposed_module_delete` | `FEDERATION_ENABLED` is set |
| `system_federation_exposed_module_lookup` | `FEDERATION_ENABLED` is set |
| `system_federation_exposed_module_update` | `FEDERATION_ENABLED` is set |
| `system_federation_module_mapping_create` | `FEDERATION_ENABLED` is set |
| `system_federation_module_mapping_lookup` | `FEDERATION_ENABLED` is set |
| `system_federation_module_mapping_update` | `FEDERATION_ENABLED` is set |
| `system_federation_node_confirm` | `FEDERATION_ENABLED` is set |
| `system_federation_node_create` | `FEDERATION_ENABLED` is set |
| `system_federation_node_delete` | `FEDERATION_ENABLED` is set |
| `system_federation_node_lookup` | `FEDERATION_ENABLED` is set |
| `system_federation_node_pair` | `FEDERATION_ENABLED` is set |
| `system_federation_node_pair_uri` | `FEDERATION_ENABLED` is set |
| `system_federation_node_undelete` | `FEDERATION_ENABLED` is set |
| `system_federation_node_update` | `FEDERATION_ENABLED` is set |
| `system_federation_shared_module_lookup` | `FEDERATION_ENABLED` is set |

## Totals

| Dimension | Value | Tools |
|---|---|---|
| group | configuring | 138 |
| group | configuring, project | 5 |
| group | configuring, project, site-promotion | 1 |
| group | configuring, project, site-promotion, usage | 1 |
| group | configuring, usage | 4 |
| group | project | 209 |
| group | project, site-promotion | 3 |
| group | site-promotion | 6 |
| group | usage | 33 |
| risk | destructive | 65 |
| risk | read | 118 |
| risk | write | 217 |
