import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import ConfirmationService from 'primevue/confirmationservice'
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
    createTestPinia({ $SystemAPI: api })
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
    expect(router.currentRoute.value.query.record).toBe('5')
    expect(w.find('[data-test-id="eur-register"]').exists()).toBe(false)
    expect(w.find('[data-test-id="record-title"]').text()).toBe('Teacher')
    expect(w.find('[data-test-id="eur-record-submit"]').attributes('disabled')).toBeDefined()

    await w.find('[data-test-id="eur-record-name"]').setValue('Head teacher')
    expect(w.find('[data-test-id="eur-record-submit"]').attributes('disabled')).toBeUndefined()
    await w.find('[data-test-id="eur-record-submit"]').trigger('click')
    await flushPromises()
    expect(api.roleUpdate).toHaveBeenCalledWith(expect.objectContaining({ name: 'Head teacher' }))
    expect(router.currentRoute.value.query.record).toBe('5')
    expect(w.find('[data-test-id="record-title"]').text()).toBe('Head teacher')
    expect(w.find('[data-test-id="record-status"]').attributes('data-status')).toBe('saved')
  })

  it('makes a new role in the pane and moves the URL onto it', async () => {
    const w = mountRegister(api)
    await flushPromises()
    const router = w.vm.$router

    await w.find('[data-test-id="eur-new"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.record).toBe('new')
    expect(w.find('[data-test-id="eur-record"]').exists()).toBe(true)

    await w.find('[data-test-id="eur-record-name"]').setValue('Parent')
    await w.find('[data-test-id="eur-record-submit"]').trigger('click')
    await flushPromises()
    expect(api.roleCreate).toHaveBeenCalled()
    expect(router.currentRoute.value.query.record).toBe('9')
    expect(w.find('[data-test-id="record-title"]').text()).toBe('Parent')
  })
})
