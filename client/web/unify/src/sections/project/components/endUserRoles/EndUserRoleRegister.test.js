import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { PermissionsKey, useRBACStore } from '@planetcrust/human-vue'
import { flushPromises } from '@vue/test-utils'
import Column from 'primevue/column'
import PrimeVue from 'primevue/config'
import ConfirmationService from 'primevue/confirmationservice'
import DataTable from 'primevue/datatable'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import EndUserRoleRegister from './EndUserRoleRegister.vue'

const Button = {
  props: ['label', 'disabled'],
  emits: ['click'],
  template:
    '<button v-bind="$attrs" :disabled="disabled" @click="$emit(\'click\', $event)">{{ label }}</button>',
}
const InputText = {
  props: ['modelValue'],
  emits: ['update:modelValue'],
  template:
    '<input v-bind="$attrs" :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" />',
}

const rawRole = (roleID, name) => ({
  roleID,
  name,
  meta: { description: '' },
  canUpdateRole: true,
  canDeleteRole: true,
  canManageMembersOnRole: true,
})

const mountRegister = api =>
  mountWithContext(
    EndUserRoleRegister,
    { systemAPI: api },
    {
      props: { project: { projectID: '11', name: 'P' }, editable: true },
      global: {
        plugins: [ConfirmationService],
        provide: { [PermissionsKey]: { open: () => {} } },
        components: { Button, InputText },
        directives: { tooltip: {} },
        stubs: { MarkdownTextarea: true, MarkdownText: true, EndUserRoleHolders: true },
      },
    },
  )

describe('EndUserRoleRegister', () => {
  let api

  beforeEach(() => {
    api = createMockSystemAPI()
    const pinia = createTestPinia({ $SystemAPI: api })
    vi.spyOn(useRBACStore(pinia), 'can').mockImplementation((_, op) => op === 'role.create')
    api.roleList = vi.fn().mockResolvedValue({ set: [rawRole('5', 'Teacher')] })
    api.roleMemberList = vi.fn().mockResolvedValue([])
    api.userList = vi.fn().mockResolvedValue({ set: [] })
    api.roleCreate = vi.fn().mockResolvedValue(rawRole('9', 'Parent'))
    api.roleUpdate = vi.fn().mockResolvedValue(rawRole('5', 'Head teacher'))
  })

  it('opens a role in the pane, saves it there and stays on it', async () => {
    const w = mountRegister(api)
    await flushPromises()
    const router = w.vm.$router

    await w.find('[data-test-id="eur-card-5"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.panel).toBe('5')
    expect(w.find('[data-test-id="eur-register"]').exists()).toBe(false)
    expect(w.find('[data-test-id="panel-title"]').text()).toBe('Teacher')
    expect(w.find('[data-test-id="eur-panel-submit"]').attributes('disabled')).toBeDefined()

    await w.find('[data-test-id="eur-panel-name"]').setValue('Head teacher')
    expect(w.find('[data-test-id="eur-panel-submit"]').attributes('disabled')).toBeUndefined()
    await w.find('[data-test-id="eur-panel-submit"]').trigger('click')
    await flushPromises()
    expect(api.roleUpdate).toHaveBeenCalledWith(expect.objectContaining({ name: 'Head teacher' }))
    expect(router.currentRoute.value.query.panel).toBe('5')
    expect(w.find('[data-test-id="panel-title"]').text()).toBe('Head teacher')
    expect(w.find('[data-test-id="panel-status"]').attributes('data-status')).toBe('saved')
  })

  it('makes a new role in the pane and moves the URL onto it', async () => {
    const w = mountRegister(api)
    await flushPromises()
    const router = w.vm.$router

    await w.find('[data-test-id="eur-new"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.panel).toBe('new')
    expect(w.find('[data-test-id="eur-panel"]').exists()).toBe(true)

    await w.find('[data-test-id="eur-panel-name"]').setValue('Parent')
    await w.find('[data-test-id="eur-panel-submit"]').trigger('click')
    await flushPromises()
    const meta = api.roleCreate.mock.calls[0][0].meta
    expect(meta.icon || '').toBe('')
    expect(meta.color || '').toBe('')
    expect(router.currentRoute.value.query.panel).toBe('9')
    expect(w.find('[data-test-id="panel-title"]').text()).toBe('Parent')
  })

  describe('in the list view', () => {
    const mountList = () =>
      mountWithContext(
        EndUserRoleRegister,
        { systemAPI: api },
        {
          attachTo: document.body,
          props: { project: { projectID: '11', name: 'P' }, editable: true, view: 'list' },
          global: {
            plugins: [[PrimeVue, { unstyled: true }], ConfirmationService],
            provide: { [PermissionsKey]: { open: () => {} } },
            components: { Button, InputText, Column, DataTable },
            directives: { tooltip: {} },
            stubs: { MarkdownTextarea: true, MarkdownText: true, EndUserRoleHolders: true },
          },
        },
      )
    const headers = w => w.findAll('[data-test-id="eur-table"] thead th')

    it('shows the table with its columns and placeholder rows while loading', async () => {
      api.roleList = vi.fn(() => new Promise(() => {}))
      const w = mountList()
      await flushPromises()

      expect(headers(w)).toHaveLength(4)
      expect(w.find('[data-test-id="eur-table"] [data-table-part="skeleton"]').exists()).toBe(true)
      expect(w.find('[data-card-part="skeleton"]').exists()).toBe(false)
    })

    it('keeps the columns when there are no roles, and says so in the table', async () => {
      api.roleList = vi.fn().mockResolvedValue({ set: [] })
      const w = mountList()
      await flushPromises()

      expect(headers(w)).toHaveLength(4)
      expect(w.find('[data-test-id="eur-table"] [data-test-id="eur-empty"]').exists()).toBe(true)
      expect(w.find('[data-table-part="skeleton"]').exists()).toBe(false)
    })
  })
})
