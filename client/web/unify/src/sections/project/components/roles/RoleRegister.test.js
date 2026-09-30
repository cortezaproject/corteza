import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ROLE_KEYS } from '../../config/projectRoles'
import RoleRegister from './RoleRegister.vue'

const Button = {
  props: ['label', 'disabled', 'loading'],
  emits: ['click'],
  template:
    '<button v-bind="$attrs" :disabled="disabled" @click="$emit(\'click\', $event)">{{ label }}</button>',
}
const Dialog = {
  props: ['visible', 'header'],
  template: '<div v-if="visible" v-bind="$attrs"><slot /><slot name="footer" /></div>',
}
const passthrough = { template: '<div><slot /></div>' }
const InputText = {
  props: ['modelValue'],
  emits: ['update:modelValue'],
  template:
    '<input v-bind="$attrs" :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" />',
}

const BUILDER = {
  setup: ['read'],
  context: ['read', 'edit', 'request'],
  build: ['read', 'edit', 'request'],
  govern: ['read'],
  manage: ['read'],
  comply: ['read'],
}

const roleRow = (role, extra = {}) => ({
  role,
  capabilities: role === 'builder' ? BUILDER : { setup: ['read'] },
  defaults: {},
  customised: false,
  implicit: role === 'organisation-owner',
  userIDs: [],
  ...extra,
})

const mountRegister = (api, project) =>
  mountWithContext(
    RoleRegister,
    { systemAPI: api },
    {
      props: { project },
      global: {
        stubs: { Button, Dialog, IconField: passthrough, InputIcon: true, InputText },
        directives: { tooltip: {} },
      },
    },
  )

describe('RoleRegister', () => {
  let api

  beforeEach(() => {
    api = createMockSystemAPI()
    createTestPinia({ $SystemAPI: api })
    api.projectListRoles = vi.fn().mockResolvedValue({
      set: [...ROLE_KEYS].reverse().map(k => roleRow(k, k === 'builder' ? { userIDs: ['7'] } : {})),
    })
    api.userList = vi.fn().mockResolvedValue({ set: [{ userID: '7', name: 'Kai Tan' }] })
    api.projectUpdateRole = vi.fn().mockResolvedValue({})
    api.projectListMembers = vi.fn().mockResolvedValue({ set: [] })
  })

  const project = (extra = {}) => ({ projectID: '11', rootProjectID: '10', name: 'P', ...extra })

  it('lists the roles in order with chips, holders and counts', async () => {
    const w = mountRegister(api, project({ canManageMembers: true }))
    await flushPromises()

    const rows = w.findAll('[data-test-id^="role-row-"]').map(r => r.attributes('data-test-id'))
    expect(rows).toEqual(ROLE_KEYS.map(k => `role-row-${k}`))
    expect(w.find('[data-test-id="role-chip-builder-context"]').text()).toMatch(/R E RA/)
    expect(w.find('[data-test-id="role-holders-builder"]').text()).toContain('Kai Tan')
    expect(w.find('[data-test-id="role-edit-organisation-owner"]').exists()).toBe(false)
    expect(w.find('[data-test-id="role-implicit-organisation-owner"]').exists()).toBe(true)
    expect(w.findAll('[data-test-id^="role-edit-"]')).toHaveLength(5)
  })

  it('hides every edit affordance without canManageMembers', async () => {
    const w = mountRegister(api, project({ canManageMembers: false }))
    await flushPromises()
    expect(w.find('[data-test-id="roles-card"]').exists()).toBe(true)
    expect(w.findAll('[data-test-id^="role-edit-"]')).toHaveLength(0)
  })

  it('saves the full map with a stage toggle and a section rule', async () => {
    const w = mountRegister(api, project({ canManageMembers: true }))
    await flushPromises()
    await w.find('[data-test-id="role-edit-builder"]').trigger('click')

    const save = w.find('[data-test-id="role-save"]')
    expect(save.attributes('disabled')).toBeDefined()
    await w.find('[data-test-id="role-cell-build-grant"]').trigger('click')
    await w.find('[data-test-id="role-expand-build"]').trigger('click')
    await w.find('[data-test-id="role-cell-build.dataLayer-edit"]').trigger('click')
    expect(save.attributes('disabled')).toBeUndefined()
    await save.trigger('click')
    await flushPromises()

    expect(api.projectUpdateRole).toHaveBeenCalledWith({
      projectID: '10',
      role: 'builder',
      capabilities: {
        ...BUILDER,
        build: ['read', 'edit', 'request', 'grant'],
        'build.dataLayer': ['read', 'request', 'grant'],
      },
    })
  })
})
