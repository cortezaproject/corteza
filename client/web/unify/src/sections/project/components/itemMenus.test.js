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
import AutomationRegister from './automations/AutomationRegister.vue'
import CustomAppRegister from './customApps/CustomAppRegister.vue'
import MonitoringRuleRegister from './monitoringRules/MonitoringRuleRegister.vue'
import RuleList from './monitoringRules/RuleList.vue'
import RuntimeEnforcementRegister from './runtimeEnforcement/RuntimeEnforcementRegister.vue'

// A confirm accepts at once, so a menu's Delete reaches its API call.
vi.mock('primevue/useconfirm', () => ({ useConfirm: () => ({ require: o => o.accept() }) }))

// Each register item's ⋮: the register's own actions on an editable version,
// then Permissions on the item's own resource and Delete.

const router = () =>
  createRouter({
    history: createMemoryHistory(),
    routes: [
      '/',
      'taq.builder',
      'taq.builder-edit/:id',
      'workflow.create',
      'workflow.edit/:workflowID',
      'app/:slug?',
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

let system, compose, automation, openPermissions
beforeEach(() => {
  system = anyCall(createMockSystemAPI())
  compose = anyCall(createMockComposeAPI())
  automation = anyCall(createMockAutomationAPI())
  openPermissions = vi.fn()
})

const STUBS = {
  RuleEditor: true,
  EventLogReference: true,
  RegisterToolbar: true,
  RegisterPager: true,
  SectionLead: true,
}

const mountWith = async (component, { stage, edits = true, grants = true, shallow = true }) => {
  system.projectListRoles = vi.fn(async () => ({
    set: rolesWith({ [stage]: edits ? ['read', 'edit'] : ['read'] }),
  }))
  const pinia = createTestPinia({
    $SystemAPI: system,
    $ComposeAPI: compose,
    $AutomationAPI: automation,
    $Auth: auth,
  })
  vi.spyOn(useRBACStore(pinia), 'can').mockImplementation((_, op) => op === 'grant' && grants)
  const w = mount(component, {
    props: { project: { projectID: '11', handle: 'p', meta: {} }, editable: true },
    shallow,
    global: {
      plugins: [
        pinia,
        router(),
        createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false }),
        [PrimeVue, { unstyled: true }],
        ConfirmationService,
      ],
      provide: {
        $SystemAPI: system,
        $ComposeAPI: compose,
        $AutomationAPI: automation,
        $Auth: auth,
        $auth: auth,
        $toast: { add: () => {}, remove: () => {}, toastErrorHandler: () => () => {} },
        $eventBus: { emit: () => {}, on: () => () => {}, off: () => {} },
        [PermissionsKey]: { open: openPermissions },
      },
      directives: { tooltip: {} },
      stubs: shallow ? {} : STUBS,
    },
  })
  await flushPromises()
  return w
}

const keys = items => items.map(i => i.key)
const run = async (items, key) => {
  items.find(i => i.key === key).command()
  await flushPromises()
}

describe('Monitoring rule ⋮', () => {
  const rule = { id: '5', name: 'Bulk ticket deletion', canDelete: true }
  const menuOf = async opts => {
    const w = await mountWith(MonitoringRuleRegister, { stage: 'govern', shallow: false, ...opts })
    return w.findComponent(RuleList).vm.$.setupState.menuOf
  }

  it('offers Duplicate, Permissions and Delete on an editable version', async () => {
    expect(keys((await menuOf())(rule))).toEqual(['duplicate', 'permissions', 'delete'])
  })

  it('keeps only Permissions for a member who may only read', async () => {
    expect(keys((await menuOf({ edits: false }))(rule))).toEqual(['permissions'])
  })

  it('leaves Permissions out for whoever may not grant', async () => {
    expect(keys((await menuOf({ grants: false }))(rule))).toEqual(['duplicate', 'delete'])
  })

  it('leaves Delete out of a rule the server says the person may not delete', async () => {
    expect(keys((await menuOf())({ ...rule, canDelete: false }))).toEqual([
      'duplicate',
      'permissions',
    ])
  })

  it("opens the rule's own permissions and deletes it once confirmed", async () => {
    system.projectMonitoringRuleDelete = vi.fn(async () => ({}))
    const items = (await menuOf())(rule)
    await run(items, 'permissions')
    expect(openPermissions).toHaveBeenCalledWith(
      expect.objectContaining({ resource: 'corteza::system:project-monitoring-rule/5' }),
    )
    await run(items, 'delete')
    expect(system.projectMonitoringRuleDelete).toHaveBeenCalledWith({
      projectID: '11',
      projectMonitoringRuleID: '5',
    })
  })
})

describe('Runtime enforcement ⋮', () => {
  const enforcement = { id: '7', title: 'No refund promises', canDelete: true }
  const menuOf = async opts =>
    (await mountWith(RuntimeEnforcementRegister, { stage: 'govern', ...opts })).vm.$.setupState
      .menuOf

  it('offers Duplicate, Permissions and Delete on an editable version', async () => {
    expect(keys((await menuOf())(enforcement))).toEqual(['duplicate', 'permissions', 'delete'])
  })

  it('keeps only Permissions for a member who may only read', async () => {
    expect(keys((await menuOf({ edits: false }))(enforcement))).toEqual(['permissions'])
  })

  it("opens the enforcement's own permissions and deletes it once confirmed", async () => {
    system.projectRuntimeEnforcementDelete = vi.fn(async () => ({}))
    const items = (await menuOf())(enforcement)
    await run(items, 'permissions')
    expect(openPermissions).toHaveBeenCalledWith(
      expect.objectContaining({ resource: 'corteza::system:project-runtime-enforcement/7' }),
    )
    await run(items, 'delete')
    expect(system.projectRuntimeEnforcementDelete).toHaveBeenCalledWith({
      projectID: '11',
      projectRuntimeEnforcementID: '7',
    })
  })
})

describe('Custom app ⋮', () => {
  const app = (over = {}) => ({
    applicationID: '9',
    facts: { name: 'Clinic board', enabled: true, modules: [] },
    canGrant: true,
    canDelete: true,
    ...over,
  })
  const menuOf = async opts =>
    (await mountWith(CustomAppRegister, { stage: 'build', ...opts })).vm.$.setupState.menuOf

  it('offers Disable, Open app, Permissions and Delete on an editable version', async () => {
    const items = (await menuOf())(app())
    expect(keys(items)).toEqual(['toggle', 'open', 'permissions', 'delete'])
    expect(items[0].label).toBe('project.console.customApps.disable')
  })

  it('offers Enable for a disabled app', async () => {
    const items = (await menuOf())(app({ facts: { name: 'x', enabled: false, modules: [] } }))
    expect(items[0].label).toBe('project.console.customApps.enable')
  })

  it("follows the app's own rights, and keeps Open app on a read-only version", async () => {
    const m = await menuOf({ edits: false })
    expect(keys(m(app()))).toEqual(['open', 'permissions'])
    expect(keys(m(app({ canGrant: false })))).toEqual(['open'])
    expect(keys((await menuOf())(app({ canDelete: false })))).toEqual([
      'toggle',
      'open',
      'permissions',
    ])
  })

  it("opens the app's own permissions and deletes it once confirmed", async () => {
    system.applicationDelete = vi.fn(async () => ({}))
    const items = (await menuOf())(app())
    await run(items, 'permissions')
    expect(openPermissions).toHaveBeenCalledWith(
      expect.objectContaining({ resource: 'corteza::system:application/9' }),
    )
    await run(items, 'delete')
    expect(system.applicationDelete).toHaveBeenCalledWith({ applicationID: '9' })
  })
})

describe('Automation ⋮', () => {
  const item = (kind, over = {}) => ({
    id: `${kind}-3`,
    kind,
    rawID: '3',
    facts: { name: 'Alert supervisor' },
    canGrant: true,
    canDelete: true,
    ...over,
  })
  const menuOf = async opts =>
    (await mountWith(AutomationRegister, { stage: 'build', ...opts })).vm.$.setupState.menuOf

  it('offers Permissions and Delete, and nothing that repeats the card click', async () => {
    expect(keys((await menuOf())(item('taq')))).toEqual(['permissions', 'delete'])
  })

  it('keeps only Permissions on a read-only version or without the delete right', async () => {
    expect(keys((await menuOf({ edits: false }))(item('taq')))).toEqual(['permissions'])
    expect(keys((await menuOf())(item('taq', { canDelete: false })))).toEqual(['permissions'])
  })

  it('deletes a TAQ and a workflow through their own APIs, on their own resources', async () => {
    automation.ngAutomationDelete = vi.fn(async () => ({}))
    automation.workflowDelete = vi.fn(async () => ({}))
    const m = await menuOf()
    const taq = m(item('taq'))
    await run(taq, 'permissions')
    expect(openPermissions).toHaveBeenCalledWith(
      expect.objectContaining({ resource: 'corteza::automation:ng-automation/3' }),
    )
    await run(taq, 'delete')
    expect(automation.ngAutomationDelete).toHaveBeenCalledWith({ automationID: '3' })
    const wf = m(item('workflow'))
    await run(wf, 'permissions')
    expect(openPermissions).toHaveBeenLastCalledWith(
      expect.objectContaining({ resource: 'corteza::automation:workflow/3' }),
    )
    await run(wf, 'delete')
    expect(automation.workflowDelete).toHaveBeenCalledWith({ workflowID: '3' })
  })
})
