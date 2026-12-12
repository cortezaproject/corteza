import { mountWithContext } from '@planetcrust/human-test-utils'
import { describe, expect, it } from 'vitest'
import { nextTick, reactive } from 'vue'
import PrimeVue from 'primevue/config'
import InputText from 'primevue/inputtext'
import ExternalOIDC from './ExternalOIDC.vue'
import ExternalSAML from './ExternalSAML.vue'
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

describe('SAML sign-in provider editor', () => {
  const RSA_SHA256 = 'http://www.w3.org/2001/04/xmldsig-more#rsa-sha256'
  const RSA_SHA512 = 'http://www.w3.org/2001/04/xmldsig-more#rsa-sha512'
  const signRequests = 'system.settings.editor.external.saml.requests.sign-requests'
  const signMethod = 'system.settings.editor.external.saml.requests.sign-method'

  const mountSAML = saml => {
    const model = reactive({
      enabled: true,
      name: '',
      cert: '',
      key: '',
      'sign-method': '',
      'sign-requests': false,
      binding: '',
      idp: {},
      security: {},
      ...saml,
    })
    const w = mountWithContext(
      ExternalSAML,
      {},
      {
        props: { modelValue: model },
        global: {
          plugins: [[PrimeVue, { unstyled: true }]],
          components: { InputText },
          stubs: {
            ExternalSecurity: true,
            CFormGroup: { props: ['label'], template: '<div :data-label="label"><slot /></div>' },
            CInputToggleCard: {
              props: ['modelValue', 'label'],
              emits: ['update:modelValue'],
              template:
                '<button :data-label="label" @click="$emit(\'update:modelValue\', !modelValue)" />',
            },
          },
        },
      },
    )
    return { w, model }
  }

  const hasMethodSelect = w => w.find(`[data-label="${signMethod}"]`).exists()
  const toggleSigning = async w => {
    await w.find(`button[data-label="${signRequests}"]`).trigger('click')
    await nextTick()
  }

  it('opens clean and hides the signature method while signing is off', () => {
    const { w, model } = mountSAML()

    expect(hasMethodSelect(w)).toBe(false)
    expect(model['sign-method']).toBe('')
    expect(w.emitted('update:modelValue')).toBeUndefined()
  })

  it('opens clean with signing on and no method stored', () => {
    const { w, model } = mountSAML({ 'sign-requests': true })

    expect(hasMethodSelect(w)).toBe(true)
    expect(model['sign-method']).toBe('')
  })

  it('starts the signature method at RSA-SHA256 when signing is switched on', async () => {
    const { w, model } = mountSAML()

    await toggleSigning(w)

    expect(model['sign-requests']).toBe(true)
    expect(model['sign-method']).toBe(RSA_SHA256)
    expect(hasMethodSelect(w)).toBe(true)
  })

  it('keeps a chosen method when signing is switched on and off', async () => {
    const { w, model } = mountSAML({ 'sign-method': RSA_SHA512 })

    await toggleSigning(w)
    expect(model['sign-method']).toBe(RSA_SHA512)

    await toggleSigning(w)
    expect(model['sign-requests']).toBe(false)
    expect(model['sign-method']).toBe(RSA_SHA512)
    expect(hasMethodSelect(w)).toBe(false)
  })
})
