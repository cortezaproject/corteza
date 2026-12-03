import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import ConfirmationService from 'primevue/confirmationservice'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { auth, rolesWith } from '../connections/fixtures'
import EndUserRegister from './EndUserRegister.vue'

const ButtonStub = {
  props: ['label'],
  emits: ['click'],
  template: '<button @click="$emit(\'click\', $event)">{{ label }}</button>',
}

const mountRegister = api =>
  mountWithContext(
    EndUserRegister,
    { systemAPI: api, auth },
    {
      props: { project: { projectID: '11', rootProjectID: '10' } },
      global: {
        plugins: [ConfirmationService],
        stubs: { Button: ButtonStub, EndUserPanel: true, Menu: true },
      },
    },
  )

const BASE = 'project.console.endUsers'
const READ_ONLY = `${BASE}.readOnly`

describe('EndUserRegister', () => {
  let api

  const useRoles = builder => {
    api.projectListRoles = vi.fn().mockResolvedValue({ set: rolesWith(builder) })
  }

  const useEndUsers = (...ids) => {
    api.projectListEndUsers = vi.fn().mockResolvedValue({ set: ids.map(userID => ({ userID })) })
    api.userList = vi.fn().mockResolvedValue({
      set: ids.map(userID => ({ userID, name: `Person ${userID}`, email: `p${userID}@x.test` })),
    })
  }

  beforeEach(() => {
    api = createMockSystemAPI()
    createTestPinia({ $SystemAPI: api, $Auth: auth })
    api.projectListPrivacyNotices = vi.fn().mockResolvedValue({ set: [] })
    api.projectPrivacyNotice = vi.fn().mockResolvedValue({})
    api.userGroupList = vi.fn().mockResolvedValue({ set: [] })
    useEndUsers()
  })

  it('tells an editor of End users to add someone, with no read-only line', async () => {
    useRoles({ build: ['read', 'edit'] })
    const w = mountRegister(api)
    await flushPromises()

    expect(w.find('[data-test-id="eu-new"]').exists()).toBe(true)
    expect(w.find('[data-test-id="eu-read-only"]').exists()).toBe(false)
    expect(w.find('[data-test-id="eu-empty"]').text()).toBe(`${BASE}.empty`)
  })

  it('tells a read-only viewer why they cannot add, and never to add', async () => {
    useRoles({ build: ['read', 'edit'], 'build.users': ['read'] })
    const w = mountRegister(api)
    await flushPromises()

    expect(w.find('[data-test-id="eu-new"]').exists()).toBe(false)
    expect(w.find('[data-test-id="eu-read-only"]').text()).toBe(READ_ONLY)
    expect(w.find('[data-test-id="eu-empty"]').text()).toBe(`${BASE}.emptyReadOnly`)
  })

  it('keeps the read-only line over a register with people in it', async () => {
    useRoles({ build: ['read'] })
    useEndUsers('7')
    const w = mountRegister(api)
    await flushPromises()

    expect(w.find('[data-test-id="eu-card-7"]').exists()).toBe(true)
    expect(w.find('[data-test-id="eu-read-only"]').text()).toBe(READ_ONLY)
  })

  it('shows no read-only line before the roles arrive', async () => {
    api.projectListRoles = vi.fn(() => new Promise(() => {}))
    const w = mountRegister(api)
    await flushPromises()

    expect(w.find('[data-test-id="eu-read-only"]').exists()).toBe(false)
    expect(w.find('[data-test-id="eu-empty"]').text()).toBe(`${BASE}.empty`)
  })
})
