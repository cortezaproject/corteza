import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import ConfirmationService from 'primevue/confirmationservice'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ROLE_KEYS } from '../../config/projectRoles'
import { useCompanionStore } from '../../stores/companion'
import IconSelect from '../shared/IconSelect.vue'
import RoleRegister from './RoleRegister.vue'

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

const mountRegister = (api, project, extra = {}) =>
  mountWithContext(
    RoleRegister,
    { systemAPI: api },
    {
      props: { project, ...extra },
      global: {
        plugins: [ConfirmationService],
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
      set: [...ROLE_KEYS]
        .reverse()
        .map(k =>
          roleRow(
            k,
            k === 'builder' ? { userIDs: ['7'], updatedAt: new Date().toISOString() } : {},
          ),
        ),
    })
    api.userList = vi.fn().mockResolvedValue({ set: [{ userID: '7', name: 'Kai Tan' }] })
    api.projectUpdateRole = vi.fn().mockResolvedValue({})
    api.projectListMembers = vi.fn().mockResolvedValue({ set: [] })
  })

  const project = (extra = {}) => ({ projectID: '11', rootProjectID: '10', name: 'P', ...extra })

  it('lists the roles in order with chips, holders and counts, read-only', async () => {
    const w = mountRegister(api, project({ canManageMembers: true }), { editable: true })
    await flushPromises()

    const rows = w.findAll('[data-test-id^="role-row-"]').map(r => r.attributes('data-test-id'))
    expect(rows).toEqual(ROLE_KEYS.map(k => `role-row-${k}`))
    expect(
      w
        .findAll('[data-test-id="role-chip-builder-context"] [data-test-id^="role-chip-cap-"]')
        .map(i => i.attributes('data-test-id')),
    ).toEqual(['role-chip-cap-read', 'role-chip-cap-edit', 'role-chip-cap-request'])
    expect(w.find('[data-test-id="role-holders-builder"] [aria-label="Kai Tan"]').exists()).toBe(
      true,
    )
    expect(w.find('[data-test-id="role-holders-builder"]').text()).toContain(
      'project.console.roles.memberCount',
    )
    expect(w.find('[data-test-id="role-updated-builder"]').exists()).toBe(true)
    expect(w.find('[data-test-id="role-updated-project-owner"]').exists()).toBe(false)
    expect(w.find('[data-test-id="role-implicit-organisation-owner"]').exists()).toBe(true)
    expect(w.findAll('[data-test-id^="role-edit-"]')).toHaveLength(0)
    expect(w.find('[data-test-id="companion-open"]').exists()).toBe(true)
  })

  it('offers the companion only to member managers on an editable version', async () => {
    for (const [canManageMembers, editable] of [
      [false, true],
      [true, false],
    ]) {
      const w = mountRegister(api, project({ canManageMembers }), { editable })
      await flushPromises()
      expect(w.find('[data-test-id="roles-card"]').exists()).toBe(true)
      expect(w.find('[data-test-id="companion-open"]').exists()).toBe(false)
    }
  })

  it('shows the banner a finished companion left, until dismissed', async () => {
    const companion = useCompanionStore()
    companion.$patch({ banner: { key: '1.1', root: '10', message: 'Applied to this project.' } })
    const w = mountRegister(api, project({ canManageMembers: true }), { editable: true })
    await flushPromises()
    expect(w.find('[data-test-id="companion-banner"]').text()).toContain('Applied to this project.')
    await w.find('[data-test-id="companion-banner-dismiss"]').trigger('click')
    expect(w.find('[data-test-id="companion-banner"]').exists()).toBe(false)
  })

  it('dims the roles that cannot do what the filter asks, where it asks', async () => {
    const w = mountRegister(api, project(), { editable: true })
    await flushPromises()
    const shown = () =>
      w
        .findAll('[data-test-id^="role-row-"]:not([data-dimmed])')
        .map(r => r.attributes('data-test-id'))
    const pick = async (id, value) => {
      const select = w
        .findAllComponents(IconSelect)
        .find(c => c.vm.$attrs['data-test-id'] === id)
      select.vm.$emit('update:modelValue', value)
      await flushPromises()
    }

    await pick('roles-filter-cap', 'edit')
    expect(shown()).toEqual(['role-row-organisation-owner', 'role-row-builder'])

    await pick('roles-filter-stage', 'setup')
    expect(shown()).toEqual(['role-row-organisation-owner'])
    expect(w.find('[data-test-id="role-chip-builder-setup"]').attributes('data-highlighted')).toBe(
      'true',
    )

    await w.find('[data-test-id="roles-filter-clear"]').trigger('click')
    expect(shown()).toEqual(ROLE_KEYS.map(k => `role-row-${k}`))
  })

  it('opens a role in the pane in place of the register, by the URL, and back again', async () => {
    const w = mountRegister(api, project({ canManageMembers: true }), { editable: true })
    await flushPromises()
    const router = w.vm.$router

    await w.find('[data-test-id="role-row-builder"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.record).toBe('builder')
    expect(w.find('[data-test-id="role-register"]').exists()).toBe(false)
    expect(w.find('[data-test-id="role-panel"]').exists()).toBe(true)
    expect(w.find('[data-test-id="record-title"]').text()).toBe('project.roles.fallback.label')
    expect(w.find('[data-test-id="record-subtitle"]').text()).toBe('project.roles.builder.blurb')

    await w.find('[data-test-id="role-panel-close"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.record).toBeUndefined()
    expect(w.find('[data-test-id="role-register"]').exists()).toBe(true)
  })

  it('keeps the header and its way back for a role that is not there', async () => {
    const w = mountRegister(api, project(), {})
    await w.vm.$router.push({ query: { record: 'no-such-role' } })
    await flushPromises()
    expect(w.find('[data-test-id="record-missing"]').exists()).toBe(true)
    expect(w.find('[data-test-id="role-panel-close"]').exists()).toBe(true)
  })
})
