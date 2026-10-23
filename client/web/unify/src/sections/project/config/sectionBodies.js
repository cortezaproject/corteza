import { defineAsyncComponent, h } from 'vue'
import { SECTION_TYPES } from './requests'

const approvals = defineAsyncComponent(() => import('../components/approvals/ApprovalsInbox.vue'))

const riskScenarios = defineAsyncComponent(
  () => import('../components/risk/RiskScenarioRegister.vue'),
)

const sensitiveData = defineAsyncComponent(
  () => import('../components/sensitiveData/SensitiveDataRegister.vue'),
)

const DeskRequests = defineAsyncComponent(() => import('../components/desk/DeskRequests.vue'))

// A desk view's requests: a work view's across categories, a category's of
// its type. Who works them is the desk's to say, on any version, so the
// pane's draft-only `editable` stays out.
const requests = section => {
  const body = (_, { attrs: { editable: _editable, ...attrs } }) =>
    h(DeskRequests, { ...attrs, section, type: SECTION_TYPES[section] || '' })
  body.__asyncLoader = DeskRequests.__asyncLoader
  return body
}

const DESK = {
  my: requests('my'),
  approvals,
  incidents: requests('incidents'),
  features: requests('features'),
  privacy: requests('privacy'),
  tasks: requests('tasks'),
  reviews: requests('reviews'),
  backlog: requests('backlog'),
}

// Built section bodies, by stage and section key. A section missing here
// renders its placeholder. Govern's Risk Scenarios and Sensitive Data
// Registry are the same registers as Policies and Risk's.
const BODIES = {
  setup: {
    members: defineAsyncComponent(() => import('../components/roles/RoleRegister.vue')),
    gates: defineAsyncComponent(() => import('../components/gates/GateRegister.vue')),
    aiProviders: defineAsyncComponent(
      () => import('../components/aiProviders/AiProviderPermits.vue'),
    ),
    infraProviders: defineAsyncComponent(
      () => import('../components/infrastructure/InfraProviders.vue'),
    ),
    connections: defineAsyncComponent(
      () => import('../components/connections/ConnectionPermits.vue'),
    ),
  },
  context: {
    policies: defineAsyncComponent(() => import('../components/policies/PolicyRegister.vue')),
    sensitiveData,
    riskScenarios,
  },
  build: {
    dataLayer: defineAsyncComponent(() => import('../components/dataLayer/DataLayerRegister.vue')),
    connections: defineAsyncComponent(
      () => import('../components/connections/ConnectionCatalogue.vue'),
    ),
    automations: defineAsyncComponent(
      () => import('../components/automations/AutomationRegister.vue'),
    ),
    agents: defineAsyncComponent(() => import('../components/agents/AgentRegister.vue')),
    chatbots: defineAsyncComponent(() => import('../components/chatbots/ChatbotRegister.vue')),
    pages: defineAsyncComponent(() => import('../components/pages/PagesSection.vue')),
    roles: defineAsyncComponent(() => import('../components/endUserRoles/EndUserRoleRegister.vue')),
    permissions: defineAsyncComponent(
      () => import('../components/permissions/PermissionMatrix.vue'),
    ),
    users: defineAsyncComponent(() => import('../components/endUsers/EndUserRegister.vue')),
    customApp: defineAsyncComponent(() => import('../components/customApps/CustomAppRegister.vue')),
  },
  govern: {
    sensitiveData,
    knowledgeBases: defineAsyncComponent(
      () => import('../components/knowledgeBases/KnowledgeBaseRegister.vue'),
    ),
    dpia: defineAsyncComponent(() => import('../components/dpia/DpiaRegister.vue')),
    aiSystems: defineAsyncComponent(() => import('../components/aiSystems/AiSystemRegister.vue')),
    riskScenarios,
    runtimeEnforcement: defineAsyncComponent(
      () => import('../components/runtimeEnforcement/RuntimeEnforcementRegister.vue'),
    ),
    monitoringRules: defineAsyncComponent(
      () => import('../components/monitoringRules/MonitoringRuleRegister.vue'),
    ),
  },
  manage: DESK,
  publish: {
    publish: defineAsyncComponent(() => import('../components/publish/PublishPage.vue')),
  },
  changelog: {
    changelog: defineAsyncComponent(() => import('../components/changelog/ChangelogPage.vue')),
  },
  operations: DESK,
}

export const sectionBody = (stage, section) => BODIES[stage]?.[section] || null

// Loads every section body's code ahead of use; a body whose code is in
// renders in the same frame its section is picked.
export const prefetchSectionBodies = () =>
  Promise.allSettled(
    [...new Set(Object.values(BODIES).flatMap(Object.values))].map(c => c.__asyncLoader?.()),
  )

// Registers that show as cards or as a list.
const VIEWS = {
  setup: ['members', 'gates', 'connections'],
  context: ['policies', 'sensitiveData', 'riskScenarios'],
  build: ['dataLayer', 'automations', 'agents', 'chatbots', 'roles', 'users'],
  govern: [
    'sensitiveData',
    'knowledgeBases',
    'dpia',
    'aiSystems',
    'riskScenarios',
    'runtimeEnforcement',
    'monitoringRules',
  ],
  manage: ['my', 'approvals', 'incidents', 'features', 'privacy', 'tasks', 'reviews', 'backlog'],
  operations: [
    'my',
    'approvals',
    'incidents',
    'features',
    'privacy',
    'tasks',
    'reviews',
    'backlog',
  ],
}

export const sectionHasViews = (stage, section) => !!VIEWS[stage]?.includes(section)

// Sections that open the project's dependency graph from their header.
const GRAPH = {
  build: [
    'dataLayer',
    'connections',
    'automations',
    'agents',
    'roles',
    'permissions',
    'users',
    'pages',
    'chatbots',
  ],
}

export const sectionHasGraph = (stage, section) => !!GRAPH[stage]?.includes(section)

// Sections whose body is its own card, shown without the pane's frame.
const BARE = {
  setup: ['members', 'gates', 'aiProviders', 'infraProviders', 'connections'],
  context: ['policies', 'sensitiveData', 'riskScenarios'],
  build: [
    'dataLayer',
    'connections',
    'automations',
    'agents',
    'chatbots',
    'roles',
    'permissions',
    'users',
    'pages',
    'customApp',
  ],
  govern: [
    'sensitiveData',
    'dpia',
    'knowledgeBases',
    'aiSystems',
    'riskScenarios',
    'runtimeEnforcement',
    'monitoringRules',
  ],
  manage: ['my', 'approvals', 'incidents', 'features', 'privacy', 'tasks', 'reviews', 'backlog'],
  operations: [
    'my',
    'approvals',
    'incidents',
    'features',
    'privacy',
    'tasks',
    'reviews',
    'backlog',
  ],
  publish: ['publish'],
  changelog: ['changelog'],
}

export const sectionIsBare = (stage, section) => !!BARE[stage]?.includes(section)

// Sections whose content every version shares, editable on any version. Who
// holds a project role is chain-wide; what a role may do stays draft-only.
// Manage requests belong to the chain and are worked on any version.
const CHAIN_WIDE = {
  setup: ['members'],
  build: ['users'],
  manage: ['my', 'incidents', 'features', 'tasks'],
}

export const sectionIsChainWide = (stage, section) => !!CHAIN_WIDE[stage]?.includes(section)

// Query keys that name an item open in the section pane: a register's panel,
// a page in the builder, a risk framework, a view of the privacy notice.
export const OPEN_ITEM_KEYS = ['panel', 'page', 'frameworkPanel', 'notice']

export const itemIsOpen = query => OPEN_ITEM_KEYS.some(k => !!query?.[k])

// Whether a navigation from `from` to `to` takes the open item away: another
// path, or another item in the query. A new item moving onto the id it was
// just created with stays.
export const leavesItem = (to, from) =>
  to.path !== from.path ||
  OPEN_ITEM_KEYS.some(k => {
    const was = String(from.query?.[k] || '')
    const now = String(to.query?.[k] || '')
    return was !== now && !(was === 'new' && now)
  })
