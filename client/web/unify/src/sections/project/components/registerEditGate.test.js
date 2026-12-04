import {
  createMockAutomationAPI,
  createMockComposeAPI,
  createMockSystemAPI,
  createTestPinia,
} from '@planetcrust/human-test-utils'
import { PermissionsKey, useRBACStore } from '@planetcrust/human-vue'
import { flushPromises, mount } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import ConfirmationService from 'primevue/confirmationservice'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createI18n } from 'vue-i18n'
import { createMemoryHistory, createRouter } from 'vue-router'
import { auth, rolesWith } from './connections/fixtures'
import AgentRegister from './agents/AgentRegister.vue'
import AuthClientRegister from './authClients/AuthClientRegister.vue'
import AutomationRegister from './automations/AutomationRegister.vue'
import CdnRegister from './cdns/CdnRegister.vue'
import ChatbotRegister from './chatbots/ChatbotRegister.vue'
import CustomAppRegister from './customApps/CustomAppRegister.vue'
import DataLayerRegister from './dataLayer/DataLayerRegister.vue'
import EndUserRoleRegister from './endUserRoles/EndUserRoleRegister.vue'
import ExternalFormRegister from './externalForms/ExternalFormRegister.vue'
import GateRegister from './gates/GateRegister.vue'
import LabelRegister from './labels/LabelRegister.vue'
import MonitoringRuleRegister from './monitoringRules/MonitoringRuleRegister.vue'
import PagesSection from './pages/PagesSection.vue'
import PrivacyNoticeSection from './privacyNotice/PrivacyNoticeSection.vue'
import PwaRegister from './pwa/PwaRegister.vue'
import RoleRegister from './roles/RoleRegister.vue'
import UserGroupRegister from './userGroups/UserGroupRegister.vue'

// Each register offers its changes on a draft only to a member whose role may
// edit the register's area.
const REGISTERS = [
  ['AgentRegister', AgentRegister, 'build.agents'],
  ['AutomationRegister', AutomationRegister, 'build.automations'],
  ['CdnRegister', CdnRegister, 'setup.cdn'],
  ['ChatbotRegister', ChatbotRegister, 'build.chatbots'],
  ['CustomAppRegister', CustomAppRegister, 'build.customApp'],
  ['DataLayerRegister', DataLayerRegister, 'build.dataLayer'],
  ['ExternalFormRegister', ExternalFormRegister, 'build.externalForms'],
  ['LabelRegister', LabelRegister, 'setup.labels'],
  ['PagesSection', PagesSection, 'build.pages'],
  ['PwaRegister', PwaRegister, 'build.pwa'],
]

// Sections that say why by the same matrix rule, their edit gate kept
// elsewhere (a child, a Companion flow or a platform right). One changed on
// any version (chainWide) says it on any version.
const LINES = [
  ['AuthClientRegister', AuthClientRegister, 'build.clients', { chainWide: true }],
  ['GateRegister', GateRegister, 'setup.gates'],
  [
    'MonitoringRuleRegister',
    MonitoringRuleRegister,
    'govern.monitoringRules',
    {
      stubs: { RuleList: false },
    },
  ],
  ['PrivacyNoticeSection', PrivacyNoticeSection, 'context.privacyNotice', { chainWide: true }],
  ['UserGroupRegister', UserGroupRegister, 'build.userGroups', { chainWide: true }],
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

const mountWith = async (component, matrix, project = {}, editable = true, opts = {}) => {
  system.projectListRoles = vi.fn(async () => ({ set: rolesWith(matrix) }))
  const pinia = createTestPinia({
    $SystemAPI: system,
    $ComposeAPI: compose,
    $AutomationAPI: automation,
    $Auth: auth,
  })
  const ops = opts.ops || []
  vi.spyOn(useRBACStore(pinia), 'can').mockImplementation((_, op) => ops.includes(op))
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
      stubs: opts.stubs || {},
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

describe('UserGroupRegister', () => {
  const reads = { build: ['read'], 'build.userGroups': ['read'] }
  const offersNew = w => w.vm.$.setupState.canCreate

  it('does not invite a member who may only read it to make a group', async () => {
    const w = await mountWith(UserGroupRegister, reads)
    expect(w.vm.$.setupState.emptyState.text).toBe('project.console.userGroups.emptyReadOnly')
  })

  it.each([
    ['a draft', true],
    ['a live version', false],
  ])('on %s, offers a new group to a member who edits it', async (_, draft) => {
    expect(
      offersNew(await mountWith(UserGroupRegister, { build: ['read', 'edit'] }, {}, draft)),
    ).toBe(true)
  })

  it('on a live version, offers none to a member who may only read it', async () => {
    expect(offersNew(await mountWith(UserGroupRegister, reads, {}, false))).toBe(false)
  })

  it('offers a new group, with no line, to whoever holds user-group.create', async () => {
    const w = await mountWith(UserGroupRegister, reads, {}, false, { ops: ['user-group.create'] })
    expect(offersNew(w)).toBe(true)
    expect(w.find('[data-test-id="ug-read-only"]').exists()).toBe(false)
  })
})

describe.each(LINES)('%s on a draft', (_, component, area, { stubs, chainWide } = {}) => {
  const stage = area.split('.')[0]
  const line = w => w.find('[data-test-id$="-read-only"]').exists()
  const mountAs = (matrix, editable = true) => mountWith(component, matrix, {}, editable, { stubs })

  it('has no read-only line for a member who may edit its area', async () => {
    expect(line(await mountAs({ [stage]: ['read', 'edit'] }))).toBe(false)
  })

  it('says why to a member who may only read it', async () => {
    expect(line(await mountAs({ [stage]: ['read'], [area]: ['read'] }))).toBe(true)
  })

  it('on a version that is not a draft, says why only where it is not locked', async () => {
    expect(line(await mountAs({ [stage]: ['read'], [area]: ['read'] }, false))).toBe(!!chainWide)
  })
})

describe('AuthClientRegister on a draft', () => {
  it('has no line for a reader who may create auth clients on the platform', async () => {
    const reads = { build: ['read'], 'build.clients': ['read'] }
    const w = await mountWith(AuthClientRegister, reads, {}, true, { ops: ['auth-client.create'] })
    expect(w.find('[data-test-id="ac-read-only"]').exists()).toBe(false)
  })

  it('does not invite a reader to add an auth client', async () => {
    const reads = { build: ['read'], 'build.clients': ['read'] }
    const w = await mountWith(AuthClientRegister, reads, {}, true, {
      stubs: { CEmptyState: { template: '<div><slot /></div>' } },
    })
    expect(w.find('[data-test-id="ac-empty"]').text()).toBe(
      'project.console.authClients.emptyReadOnly',
    )
  })
})

describe('RoleRegister on a draft', () => {
  const reads = { setup: ['read'] }
  const line = w => w.find('[data-test-id="roles-read-only"]').exists()

  it('has no line for a member who manages the members', async () => {
    expect(line(await mountWith(RoleRegister, reads, { canManageMembers: true }))).toBe(false)
  })

  it('says why to a member who does not', async () => {
    expect(line(await mountWith(RoleRegister, reads, { canManageMembers: false }))).toBe(true)
  })

  it('says why on any version, as holders change on any version', async () => {
    expect(line(await mountWith(RoleRegister, reads, { canManageMembers: false }, false))).toBe(
      true,
    )
  })
})

describe('EndUserRoleRegister on a draft', () => {
  const reads = { build: ['read'], 'build.roles': ['read'] }
  const offersNew = w => w.vm.$.setupState.canCreate
  const line = w => w.find('[data-test-id="eur-read-only"]').exists()

  it('offers a new role, with no line, to whoever holds role.create', async () => {
    const w = await mountWith(EndUserRoleRegister, reads, {}, true, { ops: ['role.create'] })
    expect(offersNew(w)).toBe(true)
    expect(line(w)).toBe(false)
  })

  it('offers a new role, with no line, to a member who edits Build › Roles', async () => {
    const w = await mountWith(EndUserRoleRegister, { build: ['read', 'edit'] })
    expect(offersNew(w)).toBe(true)
    expect(line(w)).toBe(false)
  })

  it('offers none to a reader without role.create, and says why', async () => {
    const w = await mountWith(EndUserRoleRegister, reads)
    expect(offersNew(w)).toBe(false)
    expect(line(w)).toBe(true)
  })

  it('offers none on a version that is not a draft', async () => {
    const w = await mountWith(EndUserRoleRegister, { build: ['read', 'edit'] }, {}, false, {
      ops: ['role.create'],
    })
    expect(offersNew(w)).toBe(false)
  })
})
