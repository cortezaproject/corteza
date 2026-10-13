import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

// The Email page also holds the delay before an unread comment mention is
// emailed: it shows the server default when nothing is set, and Save writes it
// beside the SMTP server.

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

vi.mock('@planetcrust/human-vue', () => ({
  components: {
    CEditorSection: { template: '<section><slot /></section>' },
    CEditorSections: { template: '<div><slot name="toolbar" /><slot /></div>' },
    CEditorToolbar: { template: '<div><slot /></div>' },
    CViewContainer: { template: '<div><slot /></div>' },
  },
}))

import Index from './Index.vue'

const InputNumber = {
  props: { modelValue: Number, inputId: String },
  emits: ['update:modelValue'],
  template:
    '<input :id="inputId" :value="modelValue" @input="$emit(\'update:modelValue\', Number($event.target.value))" />',
}
const Button = {
  props: { label: String },
  emits: ['click'],
  template: '<button :data-label="label" @click="$emit(\'click\')" />',
}

function setup(settings) {
  const api = {
    settingsList: vi.fn(() => Promise.resolve(settings)),
    settingsUpdate: vi.fn(() => Promise.resolve(true)),
  }
  const toast = { toastSuccess: vi.fn(), toastErrorHandler: () => vi.fn(), toastWarning: vi.fn() }
  const wrapper = mount(Index, {
    global: {
      provide: { $SystemAPI: api, $toast: toast },
      stubs: { Teleport: true },
      components: { InputNumber, Button },
      mocks: { $t: k => k },
    },
  })
  return { wrapper, api }
}

const delayInput = wrapper => wrapper.find('#mention-email-delay')
const save = wrapper => wrapper.find('[data-label="general.label.save"]')

describe('Email settings › mention emails', () => {
  it('shows the server default when no delay is set', async () => {
    const { wrapper } = setup([])
    await flushPromises()
    expect(delayInput(wrapper).element.value).toBe('10')
  })

  it('shows the saved delay', async () => {
    const { wrapper } = setup([{ name: 'notification.mention-email-delay', value: 3 }])
    await flushPromises()
    expect(delayInput(wrapper).element.value).toBe('3')
  })

  it('saves the delay beside the SMTP server', async () => {
    const { wrapper, api } = setup([{ name: 'notification.mention-email-delay', value: 3 }])
    await flushPromises()

    await delayInput(wrapper).setValue('25')
    await save(wrapper).trigger('click')
    await flushPromises()

    const { values } = api.settingsUpdate.mock.calls[0][0]
    expect(values.map(v => v.name)).toEqual(['smtp.servers', 'notification.mention-email-delay'])
    expect(values[1].value).toBe(25)
    expect(values[0].value[0].port).toBe('25')
  })
})
