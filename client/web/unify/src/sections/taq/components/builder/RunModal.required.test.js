import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

// A run waits for the inputs its trigger requires: they are marked, and Run
// stays off until each has a value.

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
  CFormGroup: {
    props: ['label', 'required'],
    template: "<div :data-required=\"required ? 'yes' : 'no'\"><slot /></div>",
  },
  Button: {
    props: ['label', 'disabled', 'loading'],
    template: '<button :disabled="disabled" v-bind="$attrs">{{ label }}</button>',
  },
  InputText: {
    props: ['modelValue'],
    emits: ['update:modelValue'],
    template:
      '<input :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" />',
  },
  ToggleSwitch: { template: '<input type="checkbox" />' },
}

async function mountModal(properties) {
  const wrapper = mount(RunModal, {
    props: { visible: false, properties },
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

const runButton = w => w.find('[data-test-id="taq-run-confirm"]')

describe('run modal — required inputs', () => {
  it('marks a required input and keeps Run off until it is filled', async () => {
    const wrapper = await mountModal([
      { name: 'ticket', type: 'String', required: true, meta: { short: 'ticket' } },
      { name: 'note', type: 'String', meta: { short: 'note' } },
    ])

    expect(wrapper.findAll('[data-required]').map(g => g.attributes('data-required'))).toEqual([
      'yes',
      'no',
    ])
    expect(runButton(wrapper).attributes('disabled')).toBeDefined()

    await wrapper.findAll('input')[0].setValue('T-1')
    expect(runButton(wrapper).attributes('disabled')).toBeUndefined()
  })

  it('runs straight away when nothing is required', async () => {
    const wrapper = await mountModal([{ name: 'note', type: 'String', meta: { short: 'note' } }])
    expect(runButton(wrapper).attributes('disabled')).toBeUndefined()
  })
})
