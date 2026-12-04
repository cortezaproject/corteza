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
    CInputSelect: {
      props: { modelValue: [String, null], options: Array, inputId: String },
      emits: ['update:modelValue'],
      template:
        '<select :id="inputId" :value="modelValue" @change="$emit(\'update:modelValue\', $event.target.value)"><option v-for="o in options" :key="o.value" :value="o.value">{{ o.label }}</option></select>',
    },
    CViewContainer: { template: '<div><slot /></div>' },
    CPageHeader: { template: '<div><slot name="actions" /></div>' },
    CSavedAt: { template: '<span />' },
  },
  // Always changed, so Save stays offered: these tests are about what it writes.
  useDraftGuard: () => ({ capture: () => {}, isDirty: () => true }),
}))

import Index from './Index.vue'

const InputNumber = {
  props: { modelValue: Number, inputId: String },
  emits: ['update:modelValue'],
  template:
    '<input :id="inputId" :value="modelValue" @input="$emit(\'update:modelValue\', Number($event.target.value))" />',
}
const CInputToggleCard = {
  props: { modelValue: Boolean, label: String },
  emits: ['update:modelValue'],
  template:
    '<input type="checkbox" :data-label="label" :checked="modelValue" @change="$emit(\'update:modelValue\', $event.target.checked)" />',
}
const Button = {
  props: { label: String, to: Object },
  emits: ['click'],
  template:
    '<button :data-label="label" :data-to="to && JSON.stringify(to)" v-bind="$attrs" @click="$emit(\'click\')" />',
}

function setup(settings) {
  const api = {
    settingsList: vi.fn(() => Promise.resolve(settings)),
    settingsUpdate: vi.fn(() => Promise.resolve(true)),
    templateList: vi.fn(() =>
      Promise.resolve({
        set: [
          { templateID: '7', handle: 'notification_mention_content', meta: { short: 'Built in' } },
          { templateID: '8', handle: 'our_mention', meta: { short: 'Our mention' } },
        ],
      }),
    ),
  }
  const toast = { toastSuccess: vi.fn(), toastErrorHandler: () => vi.fn(), toastWarning: vi.fn() }
  const wrapper = mount(Index, {
    global: {
      provide: { $SystemAPI: api, $toast: toast },
      stubs: { Teleport: true },
      components: { InputNumber, Button, CInputToggleCard, Divider: true },
      mocks: { $t: k => k },
      directives: { tooltip: {} },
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
    expect(values.map(v => v.name)).toEqual([
      'smtp.servers',
      'notification.mention-email-delay',
      'notification.mention-emails-disabled',
      'notification.mention-email-template-id',
    ])
    expect(values[1].value).toBe(25)
    expect(values[0].value[0].port).toBe('25')
  })
})

describe('Email settings › mention emails switch and template', () => {
  const enabledSwitch = wrapper =>
    wrapper.find('[data-label="system.email.editor.mentions.enabled.label"]')
  const templateSelect = wrapper => wrapper.find('#mention-email-template')
  const saved = async (api, name) => {
    await vi.waitFor(() => expect(api.settingsUpdate).toHaveBeenCalled())
    return api.settingsUpdate.mock.calls[0][0].values.find(v => v.name === name).value
  }

  it('offers every HTML template and shows the built-in one when none is picked', async () => {
    const { wrapper, api } = setup([])
    await flushPromises()
    expect(api.templateList).toHaveBeenCalledWith(
      expect.objectContaining({ type: 'text/html', partial: false }),
    )
    const labels = templateSelect(wrapper)
      .findAll('option')
      .map(o => o.text())
    expect(labels).toEqual(['system.email.editor.mentions.template.builtIn', 'Our mention'])
    expect(templateSelect(wrapper).element.value).toBe('7')
  })

  it('opens the template shown, built-in or picked', async () => {
    const { wrapper } = setup([])
    await flushPromises()
    const open = () =>
      JSON.parse(wrapper.find('[data-testid="open-mention-template"]').attributes('data-to'))
    expect(open()).toEqual({ name: 'system.templates.edit', params: { templateID: '7' } })

    await templateSelect(wrapper).setValue('8')
    expect(open().params.templateID).toBe('8')
  })

  it('saves picking the built-in template as no pick', async () => {
    const { wrapper, api } = setup([{ name: 'notification.mention-email-template-id', value: '8' }])
    await flushPromises()
    await templateSelect(wrapper).setValue('7')
    await save(wrapper).trigger('click')
    expect(await saved(api, 'notification.mention-email-template-id')).toBe('')
  })

  it('saves the picked template', async () => {
    const { wrapper, api } = setup([])
    await flushPromises()
    await templateSelect(wrapper).setValue('8')
    await save(wrapper).trigger('click')
    await flushPromises()
    expect(await saved(api, 'notification.mention-email-template-id')).toBe('8')
    expect(await saved(api, 'notification.mention-emails-disabled')).toBe(false)
  })

  it('turns mention emails off and hides their options', async () => {
    const { wrapper, api } = setup([{ name: 'notification.mention-email-template-id', value: '8' }])
    await flushPromises()
    expect(enabledSwitch(wrapper).element.checked).toBe(true)

    await enabledSwitch(wrapper).setValue(false)
    expect(delayInput(wrapper).exists()).toBe(false)
    expect(templateSelect(wrapper).exists()).toBe(false)

    await save(wrapper).trigger('click')
    await flushPromises()
    expect(await saved(api, 'notification.mention-emails-disabled')).toBe(true)
  })

  it('shows emails as off when the instance has them off', async () => {
    const { wrapper } = setup([{ name: 'notification.mention-emails-disabled', value: true }])
    await flushPromises()
    expect(enabledSwitch(wrapper).element.checked).toBe(false)
  })
})
