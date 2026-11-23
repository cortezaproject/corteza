import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

// An input can narrow which earlier-step results the reference panel offers:
// "Attach a document from an earlier step" accepts a reader or text as well,
// but offers only rendered documents, which carry a filename and type.

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

vi.mock('./DynamicForm.vue', () => ({
  default: { name: 'DynamicForm', template: '<div />' },
}))

import FunctionForm from './FunctionForm.vue'

const functionDef = {
  parameters: [{ argumentName: 'attach', types: ['RenderedDocument', 'Reader', 'String'] }],
  segments: [
    { sections: [{ elements: [{ input: { argument: 'attach', type: 'DocumentReference' } }] }] },
  ],
}

async function openPanel(payload) {
  const wrapper = mount(FunctionForm, {
    props: { functionDef, arguments: [], upstreamResults: [], nodes: [] },
  })
  await flushPromises()
  wrapper.vm.onToggleReference(payload)
  return wrapper.emitted('toggleReference').at(-1)[0]
}

describe('FunctionForm reference types', () => {
  it("offers only the input's narrowed types for a whole argument", async () => {
    const opened = await openPanel({ argument: 'attach', types: ['RenderedDocument'] })
    expect(opened).toEqual({ name: 'attach', types: ['RenderedDocument'], target: undefined })
  })

  it('offers every type the parameter accepts when the input does not narrow them', async () => {
    const opened = await openPanel('attach')
    expect(opened.types).toEqual(['RenderedDocument', 'Reader', 'String'])
  })
})
