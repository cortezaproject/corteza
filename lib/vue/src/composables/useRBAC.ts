import { defineStore } from 'pinia'
import { computed, inject, ref } from 'vue'

const resourcePrefix = 'corteza::'

interface Rule {
  resource: string
  operation: string
  allow: boolean
}

interface APIClient {
  permissionsEffective: (_a?: Record<string, unknown>) => Promise<Rule[]>
}

export const useRBACStore = defineStore('rbac', () => {
  const $SystemAPI = inject<APIClient>('$SystemAPI')
  const $AutomationAPI = inject<APIClient | null>('$AutomationAPI', null)
  const $ComposeAPI = inject<APIClient | null>('$ComposeAPI', null)
  const $FederationAPI = inject<APIClient | null>('$FederationAPI', null)

  const loaded = ref(false)
  const rules = ref<Rule[]>([])

  // Each resource and operation's answer, the first rule for the pair winning.
  const allowed = computed(() => {
    const index = new Map<string, boolean>()
    rules.value.forEach(({ resource, operation, allow }) => {
      const key = `${resource}\n${operation}`
      if (!index.has(key)) index.set(key, allow)
    })
    return index
  })

  function can(resource: string, operation: string): boolean {
    return allowed.value.get(`${resourcePrefix}${resource}\n${operation}`) ?? false
  }

  async function load() {
    const apis = [$SystemAPI, $AutomationAPI, $ComposeAPI, $FederationAPI].filter(
      Boolean,
    ) as APIClient[]
    loaded.value = false
    const results = await Promise.all(
      apis.map(api => api.permissionsEffective({}).catch(() => [] as Rule[])),
    )
    rules.value = results.flat().filter(({ resource }) => resource.startsWith(resourcePrefix))
    loaded.value = true
  }

  function clear() {
    rules.value = []
    loaded.value = false
  }

  return {
    loaded: computed(() => loaded.value),
    rules: computed(() => rules.value),
    can,
    load,
    clear,
  }
})
