import {
  createMockAutomationAPI,
  createMockComposeAPI,
  createMockSystemAPI,
  createTestPinia,
} from '@planetcrust/human-test-utils'
import { PermissionsKey } from '@planetcrust/human-vue'
import { flushPromises, mount } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import ConfirmationService from 'primevue/confirmationservice'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createI18n } from 'vue-i18n'
import { createMemoryHistory, createRouter } from 'vue-router'
import { auth, rolesWith } from './connections/fixtures'
import AgentRegister from './agents/AgentRegister.vue'
import AutomationRegister from './automations/AutomationRegister.vue'
import ChatbotRegister from './chatbots/ChatbotRegister.vue'
import CustomAppRegister from './customApps/CustomAppRegister.vue'
import DataLayerRegister from './dataLayer/DataLayerRegister.vue'
import LabelRegister from './labels/LabelRegister.vue'
import PagesSection from './pages/PagesSection.vue'
import UserGroupRegister from './userGroups/UserGroupRegister.vue'

// Each register offers its changes on a draft only to a member whose role may
// edit the register's area.
const REGISTERS = [
  ['AgentRegister', AgentRegister, 'build.agents'],
  ['AutomationRegister', AutomationRegister, 'build.automations'],
  ['ChatbotRegister', ChatbotRegister, 'build.chatbots'],
  ['CustomAppRegister', CustomAppRegister, 'build.customApp'],
  ['DataLayerRegister', DataLayerRegister, 'build.dataLayer'],
  ['LabelRegister', LabelRegister, 'setup.labels'],
  ['PagesSection', PagesSection, 'build.pages'],
  ['UserGroupRegister', UserGroupRegister, 'build.userGroups'],
]

// The editor routes the registers link to.
const router = () =>
  createRouter({
    history: createMemoryHistory(),
    routes: [
      '/',
      'taq.builder',
      'taq.builder-edit/:id',
      'workflow.create',
      'workflow.edit/:workflowID',
    ].map(p => ({
      path: p.startsWith('/') ? p : `/${p}`,
      name: p.split('/')[0] || 'root',
      component: { template: '<div/>' },
    })),
  })

const empty = () => vi.fn(async () => ({ set: [], filter: {} }))
const anyCall = target =>
  new Proxy(target, {
    get: (t, k) => (k in t ? t[k] : typeof k === 'string' ? empty() : undefined),
  })

let system, compose, automation
beforeEach(() => {
  system = anyCall(createMockSystemAPI())
  compose = anyCall(createMockComposeAPI())
  automation = anyCall(createMockAutomationAPI())
})

const mountWith = async (component, matrix, project = {}, editable = true) => {
  system.projectListRoles = vi.fn(async () => ({ set: rolesWith(matrix) }))
  const pinia = createTestPinia({
    $SystemAPI: system,
    $ComposeAPI: compose,
    $AutomationAPI: automation,
    $Auth: auth,
  })
  const provide = {
    $SystemAPI: system,
    $ComposeAPI: compose,
    $AutomationAPI: automation,
    $Auth: auth,
    $auth: auth,
    $toast: { add: () => {}, remove: () => {}, toastErrorHandler: () => () => {} },
    $eventBus: { emit: () => {}, on: () => () => {}, off: () => {} },
    [PermissionsKey]: { open: () => {} },
  }
  const w = mount(component, {
    props: {
      project: {
        projectID: '11',
        handle: 'p',
        meta: {},
        config: { namespaceID: '12' },
        ...project,
      },
      editable,
    },
    shallow: true,
    global: {
      plugins: [
        pinia,
        router(),
        createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false }),
        [PrimeVue, { unstyled: true }],
        ConfirmationService,
      ],
      provide,
      directives: { tooltip: {} },
    },
  })
  await flushPromises()
  return w
}

describe.each(REGISTERS)('%s on a draft', (_, component, area) => {
  const stage = area.split('.')[0]

  const line = w => w.find('[data-test-id$="-read-only"]').exists()

  it('offers changes to a member who may edit its area, with no read-only line', async () => {
    const w = await mountWith(component, { [stage]: ['read', 'edit'] })
    expect(w.vm.$.setupState.editable).toBe(true)
    expect(line(w)).toBe(false)
  })

  it('offers none to a member who may only read it, and says why', async () => {
    const w = await mountWith(component, { [stage]: ['read'], [area]: ['read'] })
    expect(w.vm.$.setupState.editable).toBe(false)
    expect(line(w)).toBe(true)
  })

  it('leaves the line to the lock band on a version that is not a draft', async () => {
    const w = await mountWith(component, { [stage]: ['read'], [area]: ['read'] }, {}, false)
    expect(line(w)).toBe(false)
  })
})

describe('CustomAppRegister on a draft', () => {
  it('offers changes to a member who only reads it but may update the project', async () => {
    const reads = { build: ['read'], 'build.customApp': ['read'] }
    const w = await mountWith(CustomAppRegister, reads, { canUpdateProject: true })
    expect(w.vm.$.setupState.editable).toBe(true)
    expect(w.find('[data-test-id="ca-read-only"]').exists()).toBe(false)
  })
})

describe('UserGroupRegister on a draft', () => {
  it('does not invite a member who may only read it to make a group', async () => {
    const reads = { build: ['read'], 'build.userGroups': ['read'] }
    const w = await mountWith(UserGroupRegister, reads)
    expect(w.vm.$.setupState.emptyState.text).toBe('project.console.userGroups.emptyReadOnly')
  })
})
