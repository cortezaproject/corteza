import { defineAsyncComponent } from 'vue'

const riskScenarios = defineAsyncComponent(
  () => import('../components/risk/RiskScenarioRegister.vue'),
)

// Built section bodies, by stage and section key. A section missing here
// renders its placeholder. Govern › Risk Scenarios is the same register as
// Policies and Risk › Risk Scenarios.
const BODIES = {
  setup: {
    members: defineAsyncComponent(() => import('../components/roles/RoleRegister.vue')),
  },
  context: {
    policies: defineAsyncComponent(() => import('../components/policies/PolicyRegister.vue')),
    sensitiveData: defineAsyncComponent(
      () => import('../components/sensitiveData/SensitiveDataRegister.vue'),
    ),
    riskScenarios,
  },
  build: {
    dataLayer: defineAsyncComponent(() => import('../components/dataLayer/DataLayerRegister.vue')),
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
    riskScenarios,
  },
}

export const sectionBody = (stage, section) => BODIES[stage]?.[section] || null

// Registers that show as cards or as a list.
const VIEWS = {
  context: ['policies', 'sensitiveData', 'riskScenarios'],
  build: ['dataLayer', 'automations', 'agents', 'chatbots', 'roles', 'users'],
  govern: ['riskScenarios'],
}

export const sectionHasViews = (stage, section) => !!VIEWS[stage]?.includes(section)

// Sections whose content every version shares, editable on any version.
const CHAIN_WIDE = {
  build: ['users'],
}

export const sectionIsChainWide = (stage, section) => !!CHAIN_WIDE[stage]?.includes(section)
