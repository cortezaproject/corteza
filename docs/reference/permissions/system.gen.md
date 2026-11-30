---
title: System permissions
outline: [2, 2]
---

<!-- This file is auto-generated from server/app and the component definitions. -->

# System permissions

Every operation is denied unless a role is granted it.

## Component

| Operation | Description |
| --- | --- |
| `grant` | Manage system permissions |
| `action-log.read` | Access to the event log |
| `settings.read` | Read system settings |
| `settings.manage` | Manage system settings |
| `auth-client.create` | Create auth clients |
| `auth-clients.search` | List, search or filter auth clients |
| `role.create` | Create roles |
| `roles.search` | List, search or filter roles |
| `user-group.create` | Create user groups |
| `user-groups.search` | List, search or filter user groups |
| `user.create` | Create users |
| `users.search` | List, search or filter users |
| `dal-connection.create` | Create DAL connections |
| `dal-connections.search` | List, search or filter DAL connections |
| `labels.search` | List, search or filter labels |
| `label-definition.create` | Create labels |
| `label-definitions.search` | List, search or filter the label catalogue |
| `corredor-scripts.search` | List, search or filter Corredor scripts |
| `corredor-scripts.test` | Run any Corredor server script once outside its trigger, without applying its result |
| `application.create` | Create applications |
| `applications.search` | List, search or filter auth clients |
| `application.flag.self` | Manage private flags for applications |
| `application.flag.global` | Manage global flags for applications |
| `template.create` | Create template |
| `templates.search` | List, search or filter templates |
| `reminder.assign` |  Assign reminders |
| `queue.create` | Create messagebus queues |
| `queues.search` | List, search or filter messagebus queues |
| `apigw-route.create` | Create API gateway route |
| `apigw-routes.search` | List search or filter API gateway routes |
| `resource-translations.manage` | List, search, create, or update resource translations |
| `dal-schema-alterations.manage` | List, search, apply, or dismiss DAL alterations |
| `connection.create` | Create connections |
| `connections.search` | List, search or filter connections |
| `configured-connection.create` | Install connection connections |
| `configured-connections.search` | List, search or filter connection connections |
| `notification.assign` | Assign notifications to other users |
| `llm-provider.create` | Create LLM providers |
| `llm-providers.search` | List, search or filter LLM providers |
| `agent.create` | Create agents |
| `agents.search` | List, search or filter agents |
| `project-request.create` | Create Manage requests |
| `project-requests.search` | List, search or filter Manage requests |
| `project-submission.create` | Generate compliance submissions |
| `project-submissions.search` | List, search or filter compliance submissions |
| `ai-conversation.create` | Create AI conversations |
| `ai-conversations.search` | List, search or filter AI conversations |
| `knowledge-base.create` | Create knowledge bases |
| `knowledge-bases.search` | List, search or filter knowledge bases |
| `chatbot.create` | Create chatbots |
| `chatbots.search` | List, search or filter chatbots |
| `messaging-messages.read` | Read messages |
| `messaging-message.create` | Send messages and reactions |
| `messaging-message.update` | Edit own messages |
| `messaging-message.delete` | Delete own messages |
| `messaging-room.create` | Create rooms |
| `messaging-room.update` | Manage rooms you can moderate |
| `messaging-direct.create` | Start private conversations |
| `messaging-rooms.manage` | Manage every room and private conversation |
| `chatbot-session.create` | Create chatbot sessions |
| `chatbot-sessions.search` | List, search or filter chatbot sessions |
| `chatbot-session-step.create` | Create chatbot session steps |
| `chatbot-session-steps.search` | List, search or filter chatbot session steps |
| `chatbot-session-handoff.create` | Create chatbot session handoffs |
| `chatbot-session-handoffs.search` | List, search or filter chatbot session handoffs |
| `tenant.create` | Create tenants |
| `tenants.search` | List, search or filter tenants |
| `project.create` | Create projects |
| `projects.search` | List, search or filter projects |
| `project-ai-system.create` | Create AI systems |
| `project-ai-systems.search` | List, search or filter AI systems |
| `project-fria-scenario.create` | Create FRIA risk scenarios |
| `project-fria-scenarios.search` | List, search or filter FRIA risk scenarios |
| `project-policy.create` | Create policies |
| `project-policys.search` | List, search or filter policies |
| `project-sensitive-data.create` | Create sensitive data register entries |
| `project-sensitive-datas.search` | List, search or filter sensitive data register entries |
| `project-dpia.create` | Create DPIA processes |
| `project-dpias.search` | List, search or filter DPIA processes |
| `project-external-form.create` | Create external forms |
| `project-external-forms.search` | List, search or filter external forms |
| `project-pwa.create` | Create progressive web apps |
| `project-pwas.search` | List, search or filter progressive web apps |
| `project-cdn.create` | Create content delivery networks |
| `project-cdns.search` | List, search or filter content delivery networks |
| `project-knowledge-register.create` | Create knowledge register entries |
| `project-knowledge-registers.search` | List, search or filter knowledge register entries |
| `project-runtime-enforcement.create` | Create runtime enforcements |
| `project-runtime-enforcements.search` | List, search or filter runtime enforcements |
| `project-monitoring-rule.create` | Create monitoring rules |
| `project-monitoring-rules.search` | List, search or filter monitoring rules |
| `project-risk-framework.create` | Create risk frameworks |
| `project-risk-frameworks.search` | List, search or filter risk frameworks |

## Application

| Operation | Description |
| --- | --- |
| `read` | Read application |
| `access` | Access application |
| `update` | Update application |
| `delete` | Delete application |
| `source.manage` | Replace the HTML source of a custom application |
| `public.manage` | Open a custom application to anyone with its link, and choose who it runs as |

## Apigw Route

| Operation | Description |
| --- | --- |
| `read` | Read API Gateway route |
| `update` | Update API Gateway route |
| `delete` | Delete API Gateway route |

## Auth Client

| Operation | Description |
| --- | --- |
| `read` | Read authorization client |
| `update` | Update authorization client |
| `delete` | Delete authorization client |
| `authorize` | Authorize authorization client |

## Queue

| Operation | Description |
| --- | --- |
| `read` | Read queue |
| `update` | Update queue |
| `delete` | Delete queue |
| `queue.read` | Read from queue |
| `queue.write` | Write to queue |

## Role

| Operation | Description |
| --- | --- |
| `read` | Read role |
| `update` | Update role |
| `delete` | Delete role |
| `members.manage` | Manage members |

## User Group

| Operation | Description |
| --- | --- |
| `read` | Read user group |
| `update` | Update user group |
| `delete` | Delete user group |
| `members.manage` | Manage members |

## Template

| Operation | Description |
| --- | --- |
| `read` | Read template |
| `update` | Update template |
| `delete` | Delete template |
| `render` | Render template |

## User

| Operation | Description |
| --- | --- |
| `read` | Read user |
| `update` | Update user |
| `delete` | Delete user |
| `suspend` | Suspend user |
| `unsuspend` | Unsuspend user |
| `email.unmask` | Unmask email |
| `name.unmask` | Unmask name |
| `impersonate` | Impersonate user |
| `credentials.manage` | Manage user's credentials |

## Dal Connection

| Operation | Description |
| --- | --- |
| `read` | Read connection |
| `update` | Update connection |
| `delete` | Delete connection |
| `dal-config.manage` | Manage DAL configuration |

## Connection

| Operation | Description |
| --- | --- |
| `read` | Read connection |
| `update` | Update connection |
| `delete` | Delete connection |
| `install` | Install connection |

## Configured Connection

| Operation | Description |
| --- | --- |
| `read` | Read connection |
| `delete` | Delete connection |
| `update` | Update connection |

## Llm Provider

| Operation | Description |
| --- | --- |
| `read` | Read LLM provider |
| `update` | Update LLM provider |
| `delete` | Delete LLM provider |

## Agent

| Operation | Description |
| --- | --- |
| `read` | Read agent |
| `run` | Run agent |
| `update` | Update agent |
| `delete` | Delete agent |

## Ai Conversation

| Operation | Description |
| --- | --- |
| `read` | Read AI conversation |
| `update` | Update AI conversation |
| `delete` | Delete AI conversation |

## Knowledge Base

| Operation | Description |
| --- | --- |
| `read` | Read knowledge base |
| `update` | Update knowledge base |
| `delete` | Delete knowledge base |

## Label Definition

| Operation | Description |
| --- | --- |
| `read` | Read label |
| `update` | Update label |
| `delete` | Delete label |

## Chatbot

| Operation | Description |
| --- | --- |
| `read` | Read chatbot |
| `update` | Update chatbot |
| `delete` | Delete chatbot |
| `sessions.view` | View chatbot sessions |
| `sessions.manage` | Manage chatbot sessions (advance, close) |
| `sessions.handoff.manage` | Manage chatbot session handoffs |

## Chatbot Session

| Operation | Description |
| --- | --- |
| `read` | Read chatbot session |
| `update` | Update chatbot session |
| `delete` | Delete chatbot session |

## Chatbot Session Step

| Operation | Description |
| --- | --- |
| `read` | Read chatbot session step |
| `update` | Update chatbot session step |
| `delete` | Delete chatbot session step |

## Chatbot Session Handoff

| Operation | Description |
| --- | --- |
| `read` | Read chatbot session handoff |
| `update` | Update chatbot session handoff |
| `delete` | Delete chatbot session handoff |

## Tenant

| Operation | Description |
| --- | --- |
| `read` | Read tenant |
| `update` | Update tenant |
| `delete` | Delete tenant |
| `suspend` | Suspend tenant |
| `members.manage` | Manage tenant members |

## Project

| Operation | Description |
| --- | --- |
| `read` | Read project |
| `update` | Update project |
| `delete` | Delete project |
| `members.manage` | Manage project members |
| `revise` | Create a revision of a project |
| `publish` | Publish a project revision |
| `build` | Build in a project draft |

## Project Ai System

| Operation | Description |
| --- | --- |
| `read` | Read AI system |
| `update` | Update AI system |
| `delete` | Delete AI system |
| `resources.manage` | Manage AI system resources |

## Project Fria Scenario

| Operation | Description |
| --- | --- |
| `read` | Read FRIA risk scenario |
| `update` | Update FRIA risk scenario |
| `delete` | Delete FRIA risk scenario |

## Project Policy

| Operation | Description |
| --- | --- |
| `read` | Read policy |
| `update` | Update policy |
| `delete` | Delete policy |

## Project Sensitive Data

| Operation | Description |
| --- | --- |
| `read` | Read sensitive data register entry |
| `update` | Update sensitive data register entry |
| `delete` | Delete sensitive data register entry |

## Project Dpia

| Operation | Description |
| --- | --- |
| `read` | Read DPIA process |
| `update` | Update DPIA process |
| `delete` | Delete DPIA process |

## Project External Form

| Operation | Description |
| --- | --- |
| `read` | Read external form |
| `update` | Update external form |
| `delete` | Delete external form |

## Project Pwa

| Operation | Description |
| --- | --- |
| `read` | Read progressive web app |
| `update` | Update progressive web app |
| `delete` | Delete progressive web app |

## Project Cdn

| Operation | Description |
| --- | --- |
| `read` | Read content delivery network |
| `update` | Update content delivery network |
| `delete` | Delete content delivery network |

## Project Knowledge Register

| Operation | Description |
| --- | --- |
| `read` | Read knowledge register entry |
| `update` | Update knowledge register entry |
| `delete` | Delete knowledge register entry |

## Project Runtime Enforcement

| Operation | Description |
| --- | --- |
| `read` | Read runtime enforcement |
| `update` | Update runtime enforcement |
| `delete` | Delete runtime enforcement |

## Project Monitoring Rule

| Operation | Description |
| --- | --- |
| `read` | Read monitoring rule |
| `update` | Update monitoring rule |
| `delete` | Delete monitoring rule |

## Project Risk Framework

| Operation | Description |
| --- | --- |
| `read` | Read risk framework |
| `update` | Update risk framework |
| `delete` | Delete risk framework |

## Project Request

| Operation | Description |
| --- | --- |
| `read` | Read request |
| `update` | Update request |
| `delete` | Delete request |

## Project Submission

| Operation | Description |
| --- | --- |
| `read` | Read submission |
| `update` | Update submission |
| `delete` | Delete submission |
