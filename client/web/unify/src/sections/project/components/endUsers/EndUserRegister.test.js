import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import Column from 'primevue/column'
import ConfirmationService from 'primevue/confirmationservice'
import DataTable from 'primevue/datatable'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { auth, rolesWith } from '../connections/fixtures'
import EndUserRegister from './EndUserRegister.vue'

const ButtonStub = {
  props: ['label'],
  emits: ['click'],
  template: '<button @click="$emit(\'click\', $event)">{{ label }}</button>',
}

const mountRegister = (api, props = {}) =>
  mountWithContext(
    EndUserRegister,
    { systemAPI: api, auth },
    {
      props: { project: { projectID: '11', rootProjectID: '10' }, ...props },
      global: {
        plugins: [ConfirmationService],
        components: { Column, DataTable },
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

  describe("an acknowledgement recorded on a person's behalf", () => {
    const NOTICE = {
      current: { projectPrivacyNoticeVersionID: '50', number: 1, publishedAt: '2026-12-03' },
      versions: [{ projectPrivacyNoticeVersionID: '50', number: 1, publishedAt: '2026-12-03' }],
    }

    const recordedBy = async (recorder, readable) => {
      useRoles({ build: ['read', 'edit'] })
      api.projectPrivacyNotice = vi.fn().mockResolvedValue(NOTICE)
      api.projectListPrivacyNotices = vi.fn().mockResolvedValue({
        set: [{ userID: '7', versionID: '50', acceptedAt: '2026-12-03', recordedBy: recorder }],
      })
      api.projectListEndUsers = vi.fn().mockResolvedValue({ set: [{ userID: '7' }] })
      const known = { 7: 'Erin User', ...readable }
      api.userList = vi.fn(({ userID }) =>
        Promise.resolve({
          set: (userID || [])
            .filter(id => known[id])
            .map(id => ({ userID: id, name: known[id], email: `${id}@x.test` })),
        }),
      )
      api.userRead = vi.fn().mockRejectedValue(new Error('not allowed to read this user'))
      const w = mountRegister(api, { view: 'list' })
      await flushPromises()
      return w.find('[data-test-id="eu-row-privacy-detail"]')
    }

    it('names the recorder the viewer can see', async () => {
      const detail = await recordedBy('9', { 9: 'Ada Admin' })
      expect(detail.text()).toBe(`${BASE}.privacyRecordedBy`)
    })

    it('leaves out a recorder the viewer cannot see, never showing their ID', async () => {
      const detail = await recordedBy('525288946919014401')
      expect(detail.text()).toBe(`${BASE}.privacyRecorded`)
      expect(detail.text()).not.toContain('525288946919014401')
    })
  })
})
