import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import PrimeVue from 'primevue/config'
import InputText from 'primevue/inputtext'
import Password from 'primevue/password'
import ConnectionAuthSetup from './ConnectionAuthSetup.vue'

describe('Connection auth setup', () => {
  it('keeps the browser from filling client ID and secret as a saved login', async () => {
    const api = createMockSystemAPI()
    createTestPinia({ $SystemAPI: api })
    api.api = vi.fn().mockReturnValue({ get: vi.fn().mockResolvedValue({ data: [] }) })
    api.settingsCurrent = vi.fn().mockResolvedValue({})

    const w = mountWithContext(
      ConnectionAuthSetup,
      {
        systemAPI: api,
        additionalProvides: { $toast: {}, $Auth: {} },
      },
      {
        props: { provider: 'google', visible: true },
        global: {
          plugins: [[PrimeVue, { unstyled: true }]],
          components: { InputText, Password },
          stubs: {
            CDialog: { template: '<div><slot /><slot name="footer" /></div>' },
            CFormGroup: { template: '<div><slot /></div>' },
          },
          directives: { tooltip: {} },
        },
      },
    )
    await flushPromises()

    const inputs = w.findAll('input')
    const secretAt = inputs.findIndex(i => i.attributes('type') === 'password')
    expect(inputs[secretAt - 1].attributes('autocomplete')).toBe('off')
    expect(inputs[secretAt].attributes('autocomplete')).toBe('new-password')
  })
})
