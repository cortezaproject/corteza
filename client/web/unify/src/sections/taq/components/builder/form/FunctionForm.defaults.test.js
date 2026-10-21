import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

// An editor for a saved step opens clean: an input the step does not store
// shows its default, and nothing is written until somebody changes it.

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

describe('function form — inputs with a default', () => {
  it('shows the default of an input the step does not store, without writing it', async () => {
    const wrapper = mount(FunctionForm, {
      props: {
        functionDef: {
          parameters: [
            { argumentName: 'title', types: ['String'] },
            { argumentName: 'openMode', types: ['String'] },
          ],
          segments: [
            {
              sections: [
                {
                  elements: [
                    { input: { argument: 'title', type: 'String', label: 'Title' } },
                    {
                      input: {
                        argument: 'openMode',
                        type: 'Select',
                        label: 'Open in',
                        default: 'sameTab',
                      },
                    },
                  ],
                },
              ],
            },
          ],
        },
        arguments: [{ argumentName: 'title', value: 'Hello', type: 'String' }],
        upstreamResults: [],
        nodes: [],
      },
    })
    await flushPromises()

    const inputs = wrapper.findComponent({ name: 'DynamicForm' }).props('processedSegments')[0]
      .sections[0].inputs
    expect(inputs.find(i => i.argument === 'openMode').value).toBe('sameTab')
    expect(wrapper.emitted('update:arguments')).toBeUndefined()
  })
})
