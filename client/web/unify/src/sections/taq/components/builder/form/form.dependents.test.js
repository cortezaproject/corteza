import { describe, it, expect, vi, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

// Changing an input clears the inputs that depend on it. The clear and the new
// value are one edit: the props do not update between two emits, so a second
// emit built from them would bring the cleared value back.

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

vi.mock('./DynamicForm.vue', () => ({
  default: {
    name: 'DynamicForm',
    props: { processedSegments: { type: Array, default: () => [] } },
    emits: ['update:value'],
    template: '<div />',
  },
}))

import FunctionForm from './FunctionForm.vue'
import TriggerForm from './TriggerForm.vue'

const segments = [
  {
    sections: [
      {
        elements: [
          { input: { argument: 'namespace', type: 'Namespace', label: 'Namespace' } },
          {
            input: {
              argument: 'module',
              type: 'Module',
              label: 'Module',
              context: { dependsOn: { namespaceID: 'namespace' } },
            },
          },
        ],
      },
    ],
  },
]

let wrapper

afterEach(() => {
  wrapper?.unmount()
  wrapper = null
})

function changeNamespace(value) {
  wrapper.findComponent({ name: 'DynamicForm' }).vm.$emit('update:value', 'namespace', value)
}

describe('a change to an input others depend on', () => {
  it('drops the dependent function argument in the one emit it makes', async () => {
    wrapper = mount(FunctionForm, {
      props: {
        functionDef: {
          parameters: [
            { argumentName: 'namespace', types: ['ID'] },
            { argumentName: 'module', types: ['ID'] },
          ],
          segments,
        },
        arguments: [
          { argumentName: 'namespace', target: '', value: '100', type: 'ID' },
          { argumentName: 'module', target: '', value: '200', type: 'ID' },
        ],
        upstreamResults: [],
        nodes: [],
      },
    })
    await flushPromises()
    const before = wrapper.emitted('update:arguments')?.length || 0

    changeNamespace('101')

    // The cleared module is optional, so it leaves the step rather than staying
    // behind with a null value.
    const emitted = wrapper.emitted('update:arguments').slice(before)
    expect(emitted).toHaveLength(1)
    expect(emitted[0][0].map(a => [a.argumentName, a.value])).toEqual([['namespace', '101']])
  })

  it('drops the dependent trigger constraint in the one emit it makes', async () => {
    wrapper = mount(TriggerForm, {
      props: {
        triggerDef: {
          constraints: [
            { name: 'namespace', types: ['ID'] },
            { name: 'module', types: ['ID'] },
          ],
          segments,
        },
        constraints: [
          { name: 'namespace', op: '=', values: [{ '@type': 'ID', '@value': '100' }] },
          { name: 'module', op: '=', values: [{ '@type': 'ID', '@value': '200' }] },
        ],
      },
    })
    await flushPromises()

    changeNamespace('101')

    const emitted = wrapper.emitted('update:constraints')
    expect(emitted).toHaveLength(1)
    expect(emitted[0][0].map(c => [c.name, c.values[0]['@value']])).toEqual([['namespace', '101']])
  })
})
