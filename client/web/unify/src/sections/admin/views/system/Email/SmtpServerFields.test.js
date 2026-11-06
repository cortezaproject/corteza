import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import SmtpServerFields from './SmtpServerFields.vue'

const stub = { template: '<div><slot /></div>' }
const mountFields = (server, props = {}) =>
  mount(SmtpServerFields, {
    props: { modelValue: server, ...props },
    global: {
      stubs: {
        CFormGroup: { props: ['label'], template: '<div :data-label="label"><slot /></div>' },
        CFormSection: stub,
        CInputToggleCard: { props: ['label'], template: '<div :data-label="label" />' },
        InputGroup: stub,
        InputGroupAddon: stub,
        InputText: { template: '<input />' },
        InputNumber: { template: '<input />' },
        Divider: { template: '<hr />' },
      },
      mocks: { $t: k => k },
    },
  })

const tls = 'system.email.editor.server.tlsServerName.label'
const hasTls = w => w.find(`[data-label="${tls}"]`).exists()
const more = w => w.find('[data-test-id="smtp-more-options"]')

describe('SmtpServerFields', () => {
  it('shows the TLS fields with no toggle on the settings screen', () => {
    const w = mountFields({ host: '' })
    expect(hasTls(w)).toBe(true)
    expect(more(w).exists()).toBe(false)
  })

  it('folds the TLS fields behind More options until it is pressed', async () => {
    const w = mountFields({ host: '' }, { foldTls: true })
    expect(hasTls(w)).toBe(false)
    await more(w).trigger('click')
    expect(hasTls(w)).toBe(true)
    expect(more(w).attributes('aria-expanded')).toBe('true')
  })

  it('opens folded TLS fields that already hold a value', () => {
    expect(hasTls(mountFields({ tlsServerName: 'mail.example.com' }, { foldTls: true }))).toBe(true)
    expect(hasTls(mountFields({ tlsInsecure: true }, { foldTls: true }))).toBe(true)
  })
})
