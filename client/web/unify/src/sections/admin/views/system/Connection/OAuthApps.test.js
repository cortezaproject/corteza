import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { components } from '@planetcrust/human-vue'
import OAuthApps from './OAuthApps.vue'
import CDialog from '@planetcrust/human-vue/src/components/dialog/CDialog.vue'
import CCheckbox from '@planetcrust/human-vue/src/components/input/CCheckbox.vue'
import CInputChoices from '@planetcrust/human-vue/src/components/input/CInputChoices.vue'

const { CInputDelete } = components

vi.mock('primevue/useconfirm', () => ({ useConfirm: () => ({ require: vi.fn() }) }))

const DialogStub = {
  name: 'Dialog',
  props: ['visible'],
  template: '<div v-if="visible" data-test-id="dialog"><slot /><slot name="footer" /></div>',
}

const mountApps = api =>
  mountWithContext(
    OAuthApps,
    {
      systemAPI: api,
      additionalProvides: {
        $toast: { toastSuccess: vi.fn(), toastErrorHandler: () => () => {} },
      },
    },
    {
      global: {
        components: { CDialog, CCheckbox, CInputChoices },
        stubs: {
          Card: { template: '<div><slot name="header" /><slot name="content" /></div>' },
          Dialog: DialogStub,
          ProgressSpinner: true,
          CFormGroup: { template: '<div><slot /></div>' },
        },
        directives: { tooltip: {} },
      },
    },
  )

describe('Sign-in providers', () => {
  let api

  beforeEach(() => {
    api = createMockSystemAPI()
    createTestPinia({ $SystemAPI: api })
    api.api = vi.fn().mockReturnValue({ get: vi.fn().mockResolvedValue({ data: [] }) })
    api.settingsCurrent = vi
      .fn()
      .mockResolvedValue({ connection: { oauth: { apps: [{ handle: 'google' }] } } })
    api.settingsUpdate = vi.fn().mockResolvedValue({})
  })

  it('opens a provider by clicking it, with delete only inside the dialog', async () => {
    const w = mountApps(api)
    await flushPromises()

    const row = w.find('[data-test-id="oauth-app-google"]')
    expect(w.findAllComponents(CInputDelete)).toHaveLength(0)
    expect(row.findAll('button')).toHaveLength(0)
    expect(w.find('[data-test-id="dialog"]').exists()).toBe(false)

    await row.trigger('click')
    expect(w.find('[data-test-id="dialog"]').exists()).toBe(true)

    w.findComponent(CInputDelete).vm.$emit('confirm')
    await flushPromises()
    expect(api.settingsUpdate).toHaveBeenCalledTimes(1)
    expect(api.settingsUpdate.mock.calls[0][0].values[0].name).toMatch(
      /^connection\.oauth\.apps\.google\./,
    )
    expect(w.find('[data-test-id="dialog"]').exists()).toBe(false)
  })
})
