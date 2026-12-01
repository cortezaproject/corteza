// Raw admin route definitions. The section index prefixes paths with /admin,
// renames `root`→`admin`, and tags each with meta.section. The catch-all is
// dropped here — the unified router has a global one.
export const adminRoutes = [
  {
    path: '/',
    name: 'root',
    redirect: { name: 'dashboard' },
  },
  {
    path: '/dashboard',
    name: 'dashboard',
    component: () => import('./views/Dashboard.vue'),
  },

  // Connections
  {
    path: '/system/connections',
    name: 'system.connections',
    component: () => import('./views/system/Connection/List.vue'),
  },
  {
    path: '/system/connections/new',
    name: 'system.connections.create',
    component: () => import('./views/system/Connection/Editor.vue'),
  },
  {
    path: '/system/connections/oauth-apps',
    name: 'system.connections.oauthApps',
    component: () => import('./views/system/Connection/OAuthApps.vue'),
  },
  {
    path: '/system/connections/:connectionID',
    name: 'system.connections.edit',
    component: () => import('./views/system/Connection/Editor.vue'),
  },
  {
    path: '/system/connections/:connectionID/configure',
    name: 'system.connections.configure',
    component: () => import('./views/system/Connection/Configure.vue'),
  },

  // Data Sources (DalConnection)
  {
    path: '/system/data-sources',
    name: 'system.dataSources',
    component: () => import('./views/system/DataSource/List.vue'),
  },
  {
    path: '/system/data-sources/new',
    name: 'system.dataSources.create',
    component: () => import('./views/system/DataSource/Editor.vue'),
  },
  {
    path: '/system/data-sources/:connectionID',
    name: 'system.dataSources.edit',
    component: () => import('./views/system/DataSource/Editor.vue'),
  },

  // Labels
  {
    path: '/system/labels',
    name: 'system.labels',
    component: () => import('./views/system/Label/List.vue'),
  },
  {
    path: '/system/labels/:labelID',
    name: 'system.labels.edit',
    component: () => import('./views/system/Label/Editor.vue'),
  },

  // Users
  {
    path: '/system/users',
    name: 'system.users',
    component: () => import('./views/system/User/List.vue'),
  },
  {
    path: '/system/users/new',
    name: 'system.users.create',
    component: () => import('./views/system/User/Editor.vue'),
  },
  {
    path: '/system/users/:userID',
    name: 'system.users.edit',
    component: () => import('./views/system/User/Editor.vue'),
  },

  // User Groups
  {
    path: '/system/user-groups',
    name: 'system.userGroups',
    component: () => import('./views/system/UserGroup/List.vue'),
  },
  {
    path: '/system/user-groups/new',
    name: 'system.userGroups.create',
    component: () => import('./views/system/UserGroup/Editor.vue'),
  },
  {
    path: '/system/user-groups/:userGroupID',
    name: 'system.userGroups.edit',
    component: () => import('./views/system/UserGroup/Editor.vue'),
  },

  // Roles
  {
    path: '/system/roles',
    name: 'system.roles',
    component: () => import('./views/system/Role/List.vue'),
  },
  {
    path: '/system/roles/new',
    name: 'system.roles.create',
    component: () => import('./views/system/Role/Editor.vue'),
  },
  {
    path: '/system/roles/:roleID',
    name: 'system.roles.edit',
    component: () => import('./views/system/Role/Editor.vue'),
  },

  // Applications
  {
    path: '/system/applications',
    name: 'system.applications',
    component: () => import('./views/system/Application/List.vue'),
  },
  {
    path: '/system/applications/new',
    name: 'system.applications.create',
    component: () => import('./views/system/Application/Editor.vue'),
  },
  {
    path: '/system/applications/:applicationID',
    name: 'system.applications.edit',
    component: () => import('./views/system/Application/Editor.vue'),
  },

  // Auth Clients
  {
    path: '/system/auth-clients',
    name: 'system.authClients',
    component: () => import('./views/system/AuthClient/List.vue'),
  },
  {
    path: '/system/auth-clients/new',
    name: 'system.authClients.create',
    component: () => import('./views/system/AuthClient/Editor.vue'),
  },
  {
    path: '/system/auth-clients/:authClientID',
    name: 'system.authClients.edit',
    component: () => import('./views/system/AuthClient/Editor.vue'),
  },

  // LLM Providers
  {
    path: '/system/llm-providers',
    name: 'system.llmProviders',
    component: () => import('./views/system/LLMProvider/List.vue'),
  },
  {
    path: '/system/llm-providers/new',
    name: 'system.llmProviders.create',
    component: () => import('./views/system/LLMProvider/Editor.vue'),
  },
  {
    path: '/system/llm-providers/:llmProviderID',
    name: 'system.llmProviders.edit',
    component: () => import('./views/system/LLMProvider/Editor.vue'),
  },

  // Templates
  {
    path: '/system/templates',
    name: 'system.templates',
    component: () => import('./views/system/Template/List.vue'),
  },
  {
    path: '/system/templates/new',
    name: 'system.templates.create',
    component: () => import('./views/system/Template/Editor.vue'),
  },
  {
    path: '/system/templates/:templateID',
    name: 'system.templates.edit',
    component: () => import('./views/system/Template/Editor.vue'),
  },

  // Queues
  {
    path: '/system/queues',
    name: 'system.queues',
    component: () => import('./views/system/Queue/List.vue'),
  },
  {
    path: '/system/queues/new',
    name: 'system.queues.create',
    component: () => import('./views/system/Queue/Editor.vue'),
  },
  {
    path: '/system/queues/:queueID',
    name: 'system.queues.edit',
    component: () => import('./views/system/Queue/Editor.vue'),
  },

  // API Gateway
  {
    path: '/system/api-gateway',
    name: 'system.apiGateway',
    component: () => import('./views/system/ApiGateway/List.vue'),
  },
  {
    path: '/system/api-gateway/new',
    name: 'system.apiGateway.create',
    component: () => import('./views/system/ApiGateway/Editor.vue'),
  },
  {
    path: '/system/api-gateway/profiler',
    name: 'system.apiGateway.profiler',
    component: () => import('./views/system/ApiGateway/Profiler/Index.vue'),
  },
  {
    path: '/system/api-gateway/profiler/:routeID',
    name: 'system.apiGateway.profiler.route',
    component: () => import('./views/system/ApiGateway/Profiler/Route.vue'),
  },
  {
    path: '/system/api-gateway/profiler/:routeID/hit/:hitID',
    name: 'system.apiGateway.profiler.hit',
    component: () => import('./views/system/ApiGateway/Profiler/Hit.vue'),
  },
  {
    path: '/system/api-gateway/:routeID',
    name: 'system.apiGateway.edit',
    component: () => import('./views/system/ApiGateway/Editor.vue'),
  },

  // MCP History
  {
    path: '/system/mcp-history',
    name: 'system.mcpHistory',
    component: () => import('./views/system/McpHistory/List.vue'),
  },
  {
    path: '/system/mcp-history/:sessionID',
    name: 'system.mcpHistory.session',
    component: () => import('./views/system/McpHistory/Session.vue'),
  },

  // Event log
  {
    path: '/system/event-log',
    name: 'system.actionLog',
    component: () => import('./views/system/ActionLog/List.vue'),
  },
  { path: '/system/action-log', redirect: { name: 'system.actionLog' } },

  // Settings
  {
    path: '/system/settings',
    name: 'system.settings',
    component: () => import('./views/system/Settings/Index.vue'),
  },

  // Email
  {
    path: '/system/email',
    name: 'system.email',
    component: () => import('./views/system/Email/Index.vue'),
  },

  // Assistant
  {
    path: '/system/assistant',
    name: 'system.assistant',
    component: () => import('./views/system/Assistant/Index.vue'),
  },

  // Messaging: the bare address opens the first part the viewer may open
  {
    path: '/system/messaging',
    name: 'system.messaging',
    component: () => import('./views/system/Messaging/Landing.vue'),
  },
  {
    path: '/system/messaging/overview',
    name: 'system.messaging.overview',
    component: () => import('./views/system/Messaging/Overview.vue'),
  },
  {
    path: '/system/messaging/rooms',
    name: 'system.messaging.rooms',
    component: () => import('./views/system/Messaging/Rooms.vue'),
  },
  {
    path: '/system/messaging/files',
    name: 'system.messaging.files',
    component: () => import('./views/system/Messaging/Files.vue'),
  },
  {
    path: '/system/messaging/settings',
    name: 'system.messaging.settings',
    component: () => import('./views/system/Messaging/Index.vue'),
  },

  // Code Snippets
  {
    path: '/system/code-snippets',
    name: 'system.codeSnippets',
    component: () => import('./views/system/CodeSnippets/List.vue'),
  },
  {
    path: '/system/code-snippets/new',
    name: 'system.codeSnippets.create',
    component: () => import('./views/system/CodeSnippets/Editor.vue'),
  },
  {
    path: '/system/code-snippets/:snippetID',
    name: 'system.codeSnippets.edit',
    component: () => import('./views/system/CodeSnippets/Editor.vue'),
  },

  // Permissions
  {
    path: '/system/permissions',
    name: 'system.permissions',
    redirect: { name: 'admin.permissions', params: { component: 'system' } },
  },
  // One grid per component, picked by the switch above it.
  {
    path: '/permissions/:component(system|compose|automation|federation)?',
    name: 'admin.permissions',
    component: () => import('./views/permissions/Index.vue'),
  },

  // ── Compose ──────────────────────────────────────────────
  {
    path: '/compose/settings',
    name: 'compose.settings',
    component: () => import('./views/compose/Settings/Index.vue'),
  },
  {
    path: '/compose/projects',
    name: 'compose.projects',
    component: () => import('./views/compose/Projects/Index.vue'),
  },
  {
    path: '/compose/permissions',
    name: 'compose.permissions',
    redirect: { name: 'admin.permissions', params: { component: 'compose' } },
  },

  // ── Automation ───────────────────────────────────────────
  // Workflows
  {
    path: '/automation/workflows',
    name: 'automation.workflows',
    component: () => import('./views/automation/Workflow/List.vue'),
  },
  {
    path: '/automation/workflows/new',
    name: 'automation.workflows.create',
    component: () => import('./views/automation/Workflow/Editor.vue'),
  },
  {
    path: '/automation/workflows/:workflowID',
    name: 'automation.workflows.edit',
    component: () => import('./views/automation/Workflow/Editor.vue'),
  },

  // Sessions
  {
    path: '/automation/sessions',
    name: 'automation.sessions',
    component: () => import('./views/automation/Session/List.vue'),
  },
  {
    path: '/automation/sessions/taq/:runID',
    name: 'automation.sessions.taq',
    component: () => import('./views/automation/Session/TaqRun.vue'),
  },
  {
    path: '/automation/sessions/:sessionID',
    name: 'automation.sessions.view',
    component: () => import('./views/automation/Session/View.vue'),
  },

  // TAQ
  {
    path: '/automation/taq',
    name: 'automation.taq',
    component: () => import('./views/automation/Taq/List.vue'),
  },
  {
    path: '/automation/taq/new',
    name: 'automation.taq.create',
    component: () => import('./views/automation/Taq/Editor.vue'),
  },
  {
    path: '/automation/taq/:automationID',
    name: 'automation.taq.edit',
    component: () => import('./views/automation/Taq/Editor.vue'),
  },

  // Scripts
  {
    path: '/automation/scripts',
    name: 'automation.scripts',
    component: () => import('./views/automation/Script/Index.vue'),
  },
  {
    // A script is named by its path in Corredor, slashes and all, so the name
    // is one encoded segment
    path: '/automation/scripts/:script',
    name: 'automation.scripts.detail',
    component: () => import('./views/automation/Script/View.vue'),
  },

  // ── Federation ────────────────────────────────────────────────
  {
    path: '/federation/nodes',
    name: 'federation.nodes',
    component: () => import('./views/federation/Node/List.vue'),
  },
  {
    path: '/federation/nodes/new',
    name: 'federation.nodes.create',
    component: () => import('./views/federation/Node/Editor.vue'),
  },
  {
    path: '/federation/nodes/:nodeID',
    name: 'federation.nodes.edit',
    component: () => import('./views/federation/Node/Editor.vue'),
  },
  {
    path: '/federation/permissions',
    name: 'federation.permissions',
    redirect: { name: 'admin.permissions', params: { component: 'federation' } },
  },
  {
    path: '/automation/permissions',
    name: 'automation.permissions',
    redirect: { name: 'admin.permissions', params: { component: 'automation' } },
  },

  // ── UI ─────────────────────────────────────────────────────
  // Theme, top bar and map search on one page with one Save.
  {
    path: '/ui/appearance',
    name: 'ui.appearance',
    component: () => import('./views/ui/Appearance/Index.vue'),
  },
  { path: '/ui/theming', name: 'ui.theming', redirect: { name: 'ui.appearance', hash: '#theme' } },
  {
    path: '/ui/navigation',
    name: 'ui.navigation',
    redirect: { name: 'ui.appearance', hash: '#top-bar' },
  },
  {
    path: '/ui/location',
    name: 'ui.location',
    redirect: { name: 'ui.appearance', hash: '#map-search' },
  },
]
