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
import RegisterToolbar from '../shared/RegisterToolbar.vue'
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
        .findAll('[data-test-id="role-chip-builder-context"] [data-state="on"]')
        .map(i => i.attributes('data-test-id')),
    ).toEqual(['role-chip-cap-read', 'role-chip-cap-edit', 'role-chip-cap-request'])
    const chip = w.find('[data-test-id="role-chip-builder-context"]')
    expect(chip.findAll('[data-state]').map(c => [c.text(), c.attributes('data-state')])).toEqual([
      ['R', 'on'],
      ['E', 'on'],
      ['RA', 'on'],
      ['GA', 'off'],
    ])
    expect(chip.find('[data-test-id="role-chip-stage-icon"]').classes()).toEqual(
      expect.arrayContaining(['pi-file', 'text-blue-600']),
    )
    expect(
      chip.findAll('i').filter(i => i.attributes('data-test-id') !== 'role-chip-stage-icon'),
    ).toHaveLength(0)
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

  it('lights a legend capability on every stage chip while hovered', async () => {
    const w = mountRegister(api, project(), { editable: true })
    await flushPromises()
    const chip = () => w.find('[data-test-id="role-chip-builder-context"]')
    const tag = cap => chip().find(`[data-test-id="role-chip-cap-${cap}"]`)

    await w.find('[data-test-id="roles-legend-grant"]').trigger('mouseenter')
    expect(chip().classes()).toContain('opacity-45')
    expect(tag('read').classes()).toContain('opacity-15')
    expect(tag('grant').classes()).not.toContain('opacity-15')
    expect(tag('grant').attributes('data-state')).toBe('off')

    await w.find('[data-test-id="roles-legend-read"]').trigger('mouseenter')
    expect(chip().classes()).not.toContain('opacity-45')
    expect(tag('read').classes()).not.toEqual(
      expect.arrayContaining([expect.stringMatching(/^(opacity-|shadow-)/)]),
    )
    expect(tag('edit').classes()).toContain('opacity-15')

    await w.find('[data-test-id="roles-legend-read"]').trigger('mouseleave')
    expect(w.findAll('.opacity-15')).toHaveLength(0)
    expect(w.findAll('.opacity-45')).toHaveLength(0)
  })

  it('rings the stages where a role may do what the filter asks', async () => {
    const w = mountRegister(api, project(), { editable: true })
    await flushPromises()
    const ringed = role =>
      w
        .findAll(`[data-test-id^="role-chip-${role}-"][data-highlighted]`)
        .map(c => c.attributes('data-test-id').replace(`role-chip-${role}-`, ''))
    const pick = async filter => {
      w.findComponent(RegisterToolbar).vm.$emit('update:filter', filter)
      await flushPromises()
    }

    expect(ringed('builder')).toEqual([])

    await pick({ cap: 'edit', stage: '' })
    expect(ringed('builder')).toEqual(['context', 'build'])
    expect(ringed('project-owner')).toEqual([])

    await pick({ cap: 'edit', stage: 'build' })
    expect(ringed('builder')).toEqual(['build'])

    expect(w.find('[data-test-id="roles-chip-cap"]').exists()).toBe(false)
    expect(w.find('[data-test-id="roles-chip-stage"]').exists()).toBe(true)
    await w.find('[data-test-id="roles-reset"]').trigger('click')
    await flushPromises()
    expect(ringed('builder')).toEqual(['context', 'build'])

    await w.find('[data-test-id="roles-filter-cap-all"]').trigger('click')
    await flushPromises()
    expect(ringed('builder')).toEqual([])
    expect(w.findAll('[data-dimmed]')).toHaveLength(0)
  })

  it('narrows the roles to those the search names', async () => {
    const w = mountRegister(api, project(), { editable: true })
    await flushPromises()
    w.findComponent(RegisterToolbar).vm.$emit('update:query', 'roles.builder.blurb')
    await flushPromises()
    expect(w.findAll('[data-test-id^="role-row-"]').map(r => r.attributes('data-test-id'))).toEqual(
      ['role-row-builder'],
    )
    w.findComponent(RegisterToolbar).vm.$emit('update:query', 'no such role')
    await flushPromises()
    expect(w.find('[data-test-id="roles-none"]').exists()).toBe(true)
  })

  it('opens a role in the pane in place of the register, by the URL, and back again', async () => {
    const w = mountRegister(api, project({ canManageMembers: true }), { editable: true })
    await flushPromises()
    const router = w.vm.$router

    await w.find('[data-test-id="role-row-builder"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.panel).toBe('builder')
    expect(w.find('[data-test-id="role-register"]').exists()).toBe(false)
    expect(w.find('[data-test-id="role-panel"]').exists()).toBe(true)
    expect(w.find('[data-test-id="panel-title"]').text()).toBe('project.roles.fallback.label')
    expect(w.find('[data-test-id="panel-subtitle"]').text()).toBe('project.roles.builder.blurb')

    await w.find('[data-test-id="role-panel-close"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.panel).toBeUndefined()
    expect(w.find('[data-test-id="role-register"]').exists()).toBe(true)
  })

  it('keeps the header and its way back for a role that is not there', async () => {
    const w = mountRegister(api, project(), {})
    await w.vm.$router.push({ query: { panel: 'no-such-role' } })
    await flushPromises()
    expect(w.find('[data-test-id="panel-missing"]').exists()).toBe(true)
    expect(w.find('[data-test-id="role-panel-close"]').exists()).toBe(true)
  })
})
