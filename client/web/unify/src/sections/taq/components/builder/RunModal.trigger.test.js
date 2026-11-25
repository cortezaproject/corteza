import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

// The run's trigger is a labelled line above the inputs, plain text with no
// tile: a namespace and module
// it fixes are named there and still sent, and each of the trigger's own
// values says whether a step reads it.

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (k, p) => (p ? `${k}:${JSON.stringify(p)}` : k) }),
}))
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
    props: ['label', 'required', 'description'],
    template:
      '<div class="group" :data-required="required ? \'yes\' : \'no\'"><b>{{ label }}</b><small>{{ description }}</small><slot /></div>',
  },
  Button: {
    props: ['label', 'disabled', 'loading'],
    emits: ['click'],
    template:
      '<button :disabled="disabled" v-bind="$attrs" @click="$emit(\'click\')">{{ label }}</button>',
  },
  InputText: { template: '<input />' },
}

const ComposeAPI = {
  namespaceRead: vi.fn(async () => ({ name: 'Support Desk demo' })),
  moduleRead: vi.fn(async () => ({ name: 'Ticket' })),
}

const properties = [
  {
    name: 'namespace',
    type: 'ComposeNamespace',
    defaultValue: '11',
    meta: { short: 'Namespace' },
    readBy: [],
  },
  {
    name: 'module',
    type: 'ComposeModule',
    defaultValue: '22',
    meta: { short: 'Module' },
    readBy: [],
  },
  {
    name: 'record',
    type: 'ComposeRecord',
    required: true,
    readBy: ['Mark as triaged'],
    meta: { short: 'Created record', description: 'The record that was just created' },
  },
]

async function mountModal(runTrigger) {
  const wrapper = mount(RunModal, {
    props: { visible: false, properties, runTrigger },
    global: {
      components: { CDialog, CCheckbox, CInputChoices },
      stubs,
      mocks: { $t: (k, p) => (p ? `${k}:${JSON.stringify(p)}` : k) },
      provide: { $ComposeAPI: ComposeAPI, $SystemAPI: {}, $toast: null },
    },
  })
  await wrapper.setProps({ visible: true })
  await flushPromises()
  return wrapper
}

const fixing = {
  label: 'Ticket created',
  event: 'After Record Create',
  namespaceID: '11',
  moduleID: '22',
}

describe('run modal — the trigger line', () => {
  it('names the trigger and the module and namespace it fixes', async () => {
    const wrapper = await mountModal(fixing)
    const line = wrapper.find('[data-test-id="taq-run-trigger"]')
    expect(line.find('b').text()).toBe('builder.runModal.trigger')
    expect(line.text()).toContain('Ticket created · After Record Create')
    expect(line.find('[data-taq-tile]').exists()).toBe(false)
    expect(wrapper.find('[data-test-id="taq-run-trigger-scope"]').text()).toBe(
      'builder.runModal.triggerScope:{"module":"Ticket","namespace":"Support Desk demo"}',
    )
  })

  it('asks only for the record, which a step reads, and keeps Run off until it is picked', async () => {
    const wrapper = await mountModal(fixing)
    const groups = wrapper.findAll('.group:not([data-test-id="taq-run-trigger"])')
    expect(groups.map(g => g.find('b').text())).toEqual(['Created record'])
    expect(groups[0].attributes('data-required')).toBe('yes')
    expect(groups[0].find('small').text()).toBe(
      'The record that was just created. builder.runModal.readBy:{"steps":"Mark as triaged"}',
    )
    expect(wrapper.find('[data-test-id="taq-run-confirm"]').attributes('disabled')).toBeDefined()
  })

  it('still sends the namespace and module the line shows', async () => {
    const wrapper = await mountModal(fixing)
    await wrapper.setProps({
      properties: properties.map(p => (p.name === 'record' ? { ...p, required: false } : p)),
    })
    await flushPromises()
    await wrapper.find('[data-test-id="taq-run-confirm"]').trigger('click')
    await flushPromises()
    const [scope] = wrapper.emitted('run')[0]
    expect(Object.keys(scope).sort()).toEqual(['module', 'namespace'])
    expect(scope.module['@type']).toBe('ComposeModule')
  })

  it('keeps the pickers when the trigger leaves the module open', async () => {
    const wrapper = await mountModal({ ...fixing, moduleID: null })
    expect(wrapper.find('[data-test-id="taq-run-trigger-scope"]').exists()).toBe(false)
    expect(
      wrapper.findAll('.group:not([data-test-id="taq-run-trigger"])').map(g => g.find('b').text()),
    ).toEqual(['Namespace', 'Module', 'Created record'])
    expect(
      wrapper.findAll('.group:not([data-test-id="taq-run-trigger"])')[0].find('small').text(),
    ).toBe('builder.runModal.notRead')
  })
})
