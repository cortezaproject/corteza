import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { components } from '@planetcrust/human-vue'
import PrimeVue from 'primevue/config'
import InputText from 'primevue/inputtext'
import Password from 'primevue/password'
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
        plugins: [[PrimeVue, { unstyled: true }]],
        components: { CDialog, CCheckbox, CInputChoices, InputText, Password },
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

  it('keeps the browser from filling client ID and secret as a saved login', async () => {
    const w = mountApps(api)
    await flushPromises()
    await w.find('[data-test-id="oauth-app-google"]').trigger('click')

    const dialog = w.find('[data-test-id="dialog"]')
    const secret = dialog.find('input[type="password"]')
    const inputs = dialog.findAll('input')
    const clientID = inputs[inputs.findIndex(i => i.element === secret.element) - 1]
    expect(clientID.attributes('autocomplete')).toBe('off')
    expect(secret.attributes('autocomplete')).toBe('new-password')
  })
})
