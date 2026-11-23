---
title: Glossary
description: Every term @Human uses, what it means, where it appears in the web app, and the name the API and MCP tools use for it.
---

# Glossary

One name per thing. The first column is the word the docs and the web app use;
the last is the prefix of the MCP tools and REST routes that act on it, so a
term read on screen can be found in the API without guessing.

## Apps and data

| Term            | Meaning                                                                                                                                                                                                           | In the web app                          | API / MCP prefix                                  |
| --------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------- | ------------------------------------------------- |
| **Namespace**   | The container one app is built in: its modules, records, pages and charts. Its slug is the app's address. The docs sometimes say "app" for what a namespace holds; the resource is always the namespace.          | Namespaces                              | `compose_namespace`                               |
| **Native app**  | What a project calls the namespace it is built in: its modules, records, pages and charts. A project-only name; the namespace stays the resource behind it, and admin screens call it that.                       | Projects: Build menu, View menu         | `compose_namespace`                               |
| **Module**      | One kind of thing the app keeps, defined by its fields: a contact, a case, an invoice.                                                                                                                            | Namespace → Admin → Modules             | `compose_module`                                  |
| **Field**       | One piece of information on a module, of a kind: String, Number, Bool, DateTime, Select, Email, Url, File, User, Record, Geometry. The web app shows friendlier labels (Text, Checkbox, Date and Time, Location). | Module editor                           | part of the module                                |
| **Record**      | One entry in a module.                                                                                                                                                                                            | Record list and record pages            | `compose_record`                                  |
| **Page**        | A screen in a namespace, made of blocks. A **record page** shows one record of a module; every other page is free-form.                                                                                           | Namespace → Admin → Pages, page builder | `compose_page`                                    |
| **Page layout** | One arrangement of a page's blocks. A page has at least one; further layouts show when their visibility expression passes.                                                                                        | Page builder → Layouts                  | `compose_page_layout`                             |
| **Block**       | One piece of a page: Record, RecordList, Chart, Metric, Calendar, Content, Tabs, Comment, AgentChat and the rest. A block's options are what it shows; its position belongs to the layout.                        | Page builder                            | `compose_page_block_schema` describes the options |
| **Chart**       | A visualisation over module data, placed on a page with a Chart block.                                                                                                                                            | Namespace → Admin → Charts              | `compose_chart`                                   |
| **Application** | An entry in the home-screen menu, pointing at a URL. It is not a namespace: a namespace is where an app is built, an application is how it is listed.                                                             | Admin Area → System → Applications      | `system_application`                              |

## Automation

| Term                | Meaning                                                                                                                                                                                             | In the web app                             | API / MCP prefix                                                                     |
| ------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------ | ------------------------------------------------------------------------------------ |
| **TAQ**             | Trigger Action Query: an automation built from triggers, function steps, gateways and iterators. The word "automation" alone means a TAQ in these docs. Internally the resource is `ng-automation`. | Automation (TAQ)                           | `automation_taq`, `automation_taq_construct` for the step and trigger catalogue      |
| **Trigger**         | What starts a TAQ: a record event, a schedule, or an explicit call. Triggers are part of the TAQ definition and can also be managed on their own.                                                   | TAQ canvas                                 | `automation_trigger`, `automation_event_type` for the events a trigger can listen to |
| **Workflow**        | The separate, older automation designer, switched off on new instances. Not a TAQ.                                                                                                                  | Workflows (when enabled)                   | `automation_workflow`                                                                |
| **Corredor script** | A JavaScript file an administrator deploys to Corredor, the script runner. It runs on a record or system event, from a page button, or from a TAQ step. Not a TAQ.                                  | Admin Area → Automation → Corredor Scripts | `system_script`                                                                      |

## AI

| Term             | Meaning                                                                                                                                             | In the web app              | API / MCP prefix                          |
| ---------------- | --------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------- | ----------------------------------------- |
| **LLM provider** | A connection to a model vendor, added once by an administrator and picked by agents.                                                                | Admin Area → LLM providers  | `system_llm_provider`                     |
| **Agent**        | A model with instructions, rules, the tools it may call and the topics it answers from. People chat with agents; automations and chatbots run them. | Agents, the Assistant       | `system_agent`                            |
| **Conversation** | What a person asked an agent and everything the agent did to answer: its tool calls, their results and its replies.                                 | Agents → an agent → History | `system_ai_conversation`                  |
| **Messaging**    | Rooms and private conversations between people, where a room's assistant can be asked to answer.                                                    | Messaging                   | `system_chat_room`, `system_chat_message` |
| **Skill**        | Working rules the MCP server hands an assistant before it uses a tool family.                                                                       | not shown                   | `system_skill`                            |
| **Chatbot**      | A chat widget embedded on a website, following a journey of steps that can hand over to an agent or a person. Not an agent.                         | Chatbots                    | `system_chatbot`                          |
| **Assistant**    | The chat column on the home page, offering the agents your roles may see.                                                                           | Home                        | uses `system_agent`                       |
| **Discovery**    | Search across records and documents the caller may read.                                                                                            | Search                      | `discovery_search`                        |

## Governance

| Term        | Meaning                                                                                                                                                                                                                                                                                    | In the web app | API / MCP prefix |
| ----------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | -------------- | ---------------- |
| **Project** | A governed system: its versions (one draft, the published ones before it), the people who answer for it and their roles, its policies, sensitive data and risk scenarios, and the namespace, agents and chatbots it is built from. Changes are made on the draft and published from there. | Projects       | `system_project` |

## People and access

| Term            | Meaning                                                                                              | In the web app            | API / MCP prefix     |
| --------------- | ---------------------------------------------------------------------------------------------------- | ------------------------- | -------------------- |
| **User**        | A person who signs in. System accounts (`kind: sys`) are built-in users.                             | Admin Area → Users        | `system_user`        |
| **User group**  | A node in the organisation tree that can carry roles. Membership is inherited down the tree.         | Admin Area → User groups  | `system_user_group`  |
| **Role**        | What permissions are granted to. Users and user groups are members of roles.                         | Admin Area → Roles        | `system_role`        |
| **Permission**  | One operation on one kind of resource, allowed or denied for a role. Anything not allowed is denied. | Permissions dialogs       | `system_permission`  |
| **Auth client** | An OAuth2 client an external application or script uses to obtain tokens.                            | Admin Area → Auth clients | `system_auth_client` |

## Everything else

| Term                | Meaning                                                                                                                                                                                                                                                               | In the web app                                               | API / MCP prefix               |
| ------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------ | ------------------------------ |
| **Project**         | A governed bundle of related resources that moves from Draft to Published. A **revision** is a new draft copy of a published project.                                                                                                                                 | Projects                                                     | project tools                  |
| **Reminder**        | A dated note to one user, shown in the web app and dismissable or snoozable.                                                                                                                                                                                          | Reminders                                                    | `system_reminder`              |
| **Theme**           | The light and dark colour and logo settings of the instance.                                                                                                                                                                                                          | Admin Area → Theming                                         | `system_theme`                 |
| **Sign-up**         | Whether people may create an account on the instance themselves, and how they sign in.                                                                                                                                                                                | Admin Area → Settings                                        | `system_signup`                |
| **Mail server**     | The outgoing SMTP server the instance sends its email through.                                                                                                                                                                                                        | Admin Area → Email                                           | `system_email_server`          |
| **Top bar**         | The bar across the top of the webapp: which of its controls are shown, the extra links in the profile menu and its page buttons.                                                                                                                                      | Admin Area → Appearance                                      | `system_topbar`                |
| **Link**            | The address of a screen in @Human. An AI client that is handed one can ask what it points at, as the person may see it.                                                                                                                                               | The browser's address bar                                    | `system_link`                  |
| **Label**           | A catalogue entry with a name, a colour and an icon that resources carry to be grouped and filtered. Global labels go on any resource; a project's own only on its resources.                                                                                         | Admin Area → System → Labels, project Setup → Labels         | `system_label`                 |
| **Connector**       | A third-party service @Human can talk to, such as Google Sheets: how it signs in, the operations automations can call and the events they can start on. Installed from the app store or written on the instance.                                                      | Admin Area → Connections, project Setup → Connections        | `system_connection`            |
| **Connection**      | One configured use of a connector, with its own settings and sign-in. Automations name an active one to call the service; a project's connections are its own.                                                                                                        | Admin Area → Connections, project Build → Connections        | `system_configured_connection` |
| **Record revision** | The history of one record's values, when the module keeps it. Unrelated to a project revision.                                                                                                                                                                        | Record page → Revisions block                                | part of the record             |
| **Event log**       | The read-only audit trail of who did what, through which agent and client, and what each event caused.                                                                                                                                                                | Admin Area → Event log                                       | `actionlog` (API)              |
| **Federation**      | Sharing records between two @Human servers: a **node** is one server's record of the other, an **exposed** module is what this server sends a node, a **shared** module what a node sends this server, and a **mapping** says which local module its records land in. | Admin Area → Federation, module editor → Federation Settings | `system_federation`            |

## Names that mean something else

- **Automation** on its own is a TAQ. "Automation (Workflows)" named the old designer in an earlier version; the docs now say **Workflows**.
- **App** is informal for what a namespace holds. **Application** is the menu entry.
- **Action log** is the event log's earlier name; the API, the `action-log.read` permission and the `ACTIONLOG_*` environment variables keep it.
- **Corteza** is the project @Human grew from; a `corteza::` prefix in a resource name is that history, not a separate product.
