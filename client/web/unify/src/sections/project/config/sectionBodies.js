import { defineAsyncComponent, h } from 'vue'
import { sectionFilter } from './desk'
import { SECTION_TYPES } from './requests'
import { SIGNOFF, stageIndex } from './stages'

const approvals = defineAsyncComponent(() => import('../components/approvals/ApprovalsInbox.vue'))

const riskScenarios = defineAsyncComponent(
  () => import('../components/risk/RiskScenarioRegister.vue'),
)

const sensitiveData = defineAsyncComponent(
  () => import('../components/sensitiveData/SensitiveDataRegister.vue'),
)

const privacyNotice = defineAsyncComponent(
  () => import('../components/privacyNotice/PrivacyNoticeSection.vue'),
)

const DeskRequests = defineAsyncComponent(() => import('../components/desk/DeskRequests.vue'))

// A desk view's requests: a work view's across categories, a category's of
// its type, a slice's of its type and priority. Who works them is the desk's
// to say, so the pane's draft-only `editable` stays out.
const requests = section => {
  const body = (_, { attrs: { editable: _editable, ...attrs } }) =>
    h(DeskRequests, { ...attrs, section, ...sectionFilter(section) })
  body.__asyncLoader = DeskRequests.__asyncLoader
  return body
}

export const DESK_BODIES = {
  my: requests('my'),
  watching: requests('watching'),
  triage: requests('triage'),
  nearBreach: requests('nearBreach'),
  major: requests('major'),
  board: requests('board'),
  approvals,
  incidents: requests('incidents'),
  features: requests('features'),
  privacy: requests('privacy'),
  tasks: requests('tasks'),
  reviews: requests('reviews'),
  backlog: requests('backlog'),
  eventLog: defineAsyncComponent(() => import('../components/eventLog/EventLogPage.vue')),
}

// Built section bodies, by stage and section key. A section missing here
// renders its placeholder. Govern's Risk Scenarios, Sensitive Data Registry
// and Privacy Notice are the same as Policies and Risk's.
const BODIES = {
  setup: {
    summary: defineAsyncComponent(() => import('../components/summary/ProjectSummary.vue')),
    members: defineAsyncComponent(() => import('../components/roles/RoleRegister.vue')),
    gates: defineAsyncComponent(() => import('../components/gates/GateRegister.vue')),
    auth: defineAsyncComponent(() => import('../components/auth/AuthPolicy.vue')),
    encryption: defineAsyncComponent(() => import('../components/encryption/EncryptionReport.vue')),
    aiProviders: defineAsyncComponent(
      () => import('../components/aiProviders/AiProviderPermits.vue'),
    ),
    infraProviders: defineAsyncComponent(
      () => import('../components/infrastructure/InfraProviders.vue'),
    ),
    connections: defineAsyncComponent(
      () => import('../components/connections/ConnectionPermits.vue'),
    ),
    cdn: defineAsyncComponent(() => import('../components/cdns/CdnRegister.vue')),
    labels: defineAsyncComponent(() => import('../components/labels/LabelRegister.vue')),
    history: defineAsyncComponent(() => import('../components/mcpHistory/McpHistory.vue')),
  },
  context: {
    policies: defineAsyncComponent(() => import('../components/policies/PolicyRegister.vue')),
    sensitiveData,
    privacyNotice,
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
    clients: defineAsyncComponent(() => import('../components/authClients/AuthClientRegister.vue')),
    customApp: defineAsyncComponent(() => import('../components/customApps/CustomAppRegister.vue')),
    externalForms: defineAsyncComponent(
      () => import('../components/externalForms/ExternalFormRegister.vue'),
    ),
    pwa: defineAsyncComponent(() => import('../components/pwa/PwaRegister.vue')),
  },
  govern: {
    sensitiveData,
    privacyNotice,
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
  manage: DESK_BODIES,
  comply: {
    euAiAct: defineAsyncComponent(() => import('../components/comply/ComplyRegimePage.vue')),
    iso42001: defineAsyncComponent(() => import('../components/comply/ComplyRegimePage.vue')),
    gdpr: defineAsyncComponent(() => import('../components/comply/ComplyRegimePage.vue')),
    uk: defineAsyncComponent(() => import('../components/comply/ComplyRegimePage.vue')),
  },
  publish: {
    publish: defineAsyncComponent(() => import('../components/publish/PublishPage.vue')),
  },
  changelog: {
    changelog: defineAsyncComponent(() => import('../components/changelog/ChangelogPage.vue')),
  },
}

// Every stage's Sign-off; see SIGNOFF.
const signoff = defineAsyncComponent(() => import('../components/gates/StageSignoff.vue'))

export const sectionBody = (stage, section) =>
  BODIES[stage]?.[section] || (section === SIGNOFF.key && stageIndex(stage) >= 0 ? signoff : null)

// Loads every section body's code ahead of use; a body whose code is in
// renders in the same frame its section is picked.
export const prefetchSectionBodies = () =>
  Promise.allSettled(
    [...new Set([...Object.values(BODIES).flatMap(Object.values), signoff])].map(c =>
      c.__asyncLoader?.(),
    ),
  )

// Registers that show as cards or as a list.
const VIEWS = {
  setup: ['members', 'gates', 'connections', 'cdn', 'history'],
  context: ['policies', 'sensitiveData', 'riskScenarios'],
  build: [
    'dataLayer',
    'connections',
    'automations',
    'agents',
    'chatbots',
    'roles',
    'users',
    'clients',
    'customApp',
    'externalForms',
    'pwa',
  ],
  govern: [
    'sensitiveData',
    'knowledgeBases',
    'dpia',
    'aiSystems',
    'riskScenarios',
    'runtimeEnforcement',
    'monitoringRules',
  ],
  comply: ['euAiAct', 'iso42001', 'gdpr', 'uk'],
  manage: [
    'my',
    'watching',
    'triage',
    'nearBreach',
    'major',
    'approvals',
    'incidents',
    'features',
    'privacy',
    'tasks',
    'reviews',
    'backlog',
  ],
}

// Every stage and section that offers the toggle.
export const viewSections = () =>
  Object.entries(VIEWS).flatMap(([stage, sections]) =>
    sections.map(section => ({ stage, section })),
  )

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

// Sections whose content every version shares, editable on any version. Who
// holds a project role and the privacy notice are chain-wide; what a role may
// do stays draft-only. Manage requests and the auth clients belong to the
// chain and are worked on any version, as are compliance submissions.
const CHAIN_WIDE = {
  setup: ['members'],
  context: ['privacyNotice'],
  build: ['users', 'clients'],
  govern: ['privacyNotice'],
  comply: ['euAiAct', 'iso42001', 'gdpr', 'uk'],
  manage: [
    'my',
    'watching',
    'triage',
    'nearBreach',
    'major',
    'board',
    ...Object.keys(SECTION_TYPES),
  ],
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
