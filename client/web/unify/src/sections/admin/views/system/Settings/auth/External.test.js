import { mountWithContext } from '@planetcrust/human-test-utils'
import { describe, expect, it } from 'vitest'
import PrimeVue from 'primevue/config'
import InputText from 'primevue/inputtext'
import ExternalOIDC from './ExternalOIDC.vue'
import ExternalStd from './ExternalStd.vue'

describe.each([
  ['standard', ExternalStd],
  ['OIDC', ExternalOIDC],
])('%s sign-in provider editor', (_, component) => {
  it('keeps the browser from filling client key and secret as a saved login', () => {
    const w = mountWithContext(
      component,
      {},
      {
        props: {
          modelValue: { enabled: true, key: 'the-key', secret: 'the-secret', security: {} },
        },
        global: {
          plugins: [[PrimeVue, { unstyled: true }]],
          components: { InputText },
          stubs: { ExternalSecurity: true, CInputToggleCard: true },
        },
      },
    )
    const byValue = v => w.findAll('input').find(i => i.element.value === v)

    expect(byValue('the-key').attributes('autocomplete')).toBe('off')
    expect(byValue('the-secret').attributes('autocomplete')).toBe('off')
  })
})
