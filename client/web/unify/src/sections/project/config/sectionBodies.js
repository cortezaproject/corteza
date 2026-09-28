import { defineAsyncComponent } from 'vue'

const riskScenarios = defineAsyncComponent(
  () => import('../components/risk/RiskScenarioRegister.vue'),
)

// Built section bodies, by stage and section key. A section missing here
// renders its placeholder. Govern › Risk Scenarios is the same register as
// Policies and Risk › Risk Scenarios.
const BODIES = {
  context: {
    policies: defineAsyncComponent(() => import('../components/policies/PolicyRegister.vue')),
    sensitiveData: defineAsyncComponent(
      () => import('../components/sensitiveData/SensitiveDataRegister.vue'),
    ),
    riskScenarios,
  },
  govern: {
    riskScenarios,
  },
}

export const sectionBody = (stage, section) => BODIES[stage]?.[section] || null
