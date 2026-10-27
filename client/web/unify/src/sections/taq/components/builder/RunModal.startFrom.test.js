import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

// A TAQ with several triggers runs from the one picked under "Start from";
// with one trigger there is nothing to pick.

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))
vi.mock('@planetcrust/human-vue/src/components/input', () => ({
  CInputRecord: { template: '<div />' },
  CInputModule: { template: '<div />' },
  CInputNamespace: { template: '<div />' },
  CInputUser: { template: '<div />' },
}))

import RunModal from './RunModal.vue'
import CDialog from '@planetcrust/human-vue/src/components/dialog/CDialog.vue'
import CCheckbox from '@planetcrust/human-vue/src/components/input/CCheckbox.vue'
import CInputChoices from '@planetcrust/human-vue/src/components/input/CInputChoices.vue'

const stubs = {
  Dialog: { template: '<div><slot /><slot name="footer" /></div>' },
  CFormGroup: { template: '<div v-bind="$attrs"><slot /></div>' },
  Button: {
    props: ['label', 'disabled', 'loading'],
    template: '<button :disabled="disabled" v-bind="$attrs">{{ label }}</button>',
  },
  RadioButton: {
    props: ['modelValue', 'value'],
    emits: ['update:modelValue'],
    template:
      '<input type="radio" :checked="modelValue === value" @change="$emit(\'update:modelValue\', value)" />',
  },
  InputText: {
    props: ['modelValue'],
    emits: ['update:modelValue'],
    template:
      '<input :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" />',
  },
  ToggleSwitch: { template: '<input type="checkbox" />' },
}

const triggers = [
  { handle: 'trigger_1', label: 'From the list' },
  { handle: 'trigger_4', label: 'From the record' },
]

async function mountModal(props) {
  const wrapper = mount(RunModal, {
    props: { visible: false, properties: [], entryPoint: 'trigger_1', ...props },
    global: {
      components: { CDialog, CCheckbox, CInputChoices },
      stubs,
      mocks: { $t: k => k },
      provide: { $ComposeAPI: {}, $SystemAPI: {}, $toast: null },
    },
  })
  await wrapper.setProps({ visible: true })
  await flushPromises()
  return wrapper
}

const startFrom = w => w.find('[data-test-id="taq-run-start-from"]')

describe('run modal — start from', () => {
  it('offers every trigger and reports the one picked', async () => {
    const wrapper = await mountModal({ triggers })

    expect(startFrom(wrapper).exists()).toBe(true)
    expect(startFrom(wrapper).text()).toContain('From the list')
    expect(startFrom(wrapper).text()).toContain('From the record')

    await wrapper.find('[data-test-id="taq-run-start-trigger_4"] input').trigger('change')
    expect(wrapper.emitted('update:entryPoint')).toEqual([['trigger_4']])
  })

  it('has nothing to pick with one trigger', async () => {
    const wrapper = await mountModal({ triggers: triggers.slice(0, 1) })
    expect(startFrom(wrapper).exists()).toBe(false)
  })

  it('starts the inputs over when the trigger, and with it the inputs, changes', async () => {
    const wrapper = await mountModal({
      triggers,
      properties: [{ name: 'ticket', type: 'String', meta: { short: 'ticket' } }],
    })
    await wrapper.find('input:not([type])').setValue('T-1')

    await wrapper.setProps({
      entryPoint: 'trigger_4',
      properties: [{ name: 'ticket', type: 'String', meta: { short: 'ticket' } }],
    })
    await flushPromises()
    expect(wrapper.find('input:not([type])').element.value).toBe('')
  })
})
