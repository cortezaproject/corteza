import { defineAsyncComponent } from 'vue'

// Built section bodies, by stage and section key. A section missing here
// renders its placeholder.
const BODIES = {
  context: {
    policies: defineAsyncComponent(() => import('../components/policies/PolicyRegister.vue')),
    sensitiveData: defineAsyncComponent(
      () => import('../components/sensitiveData/SensitiveDataRegister.vue'),
    ),
  },
}

export const sectionBody = (stage, section) => BODIES[stage]?.[section] || null
