import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

// A reference is saved with the type of the output it points at when the
// parameter accepts that type; the server casts the value to the saved type, so
// a rendered document saved as ID fails the step.

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

vi.mock('./DynamicForm.vue', () => ({
  default: { name: 'DynamicForm', template: '<div />' },
}))

import FunctionForm from './FunctionForm.vue'

const functionDef = {
  parameters: [{ argumentName: 'template', types: ['ID', 'Handle', 'RenderedDocument'] }],
  segments: [
    {
      sections: [{ elements: [{ input: { argument: 'template', type: 'TemplateSelector' } }] }],
    },
  ],
}

async function selectReference(ref) {
  const wrapper = mount(FunctionForm, {
    props: {
      functionDef,
      arguments: [{ argumentName: 'template', type: 'ID', value: '517864293228347393' }],
      upstreamResults: [],
      nodes: [],
    },
  })
  await flushPromises()
  wrapper.vm.onReferenceSelect('template', ref)
  const [args] = wrapper.emitted('update:arguments').at(-1)
  return args.find(a => a.argumentName === 'template')
}

describe('FunctionForm reference type', () => {
  it('saves the picked output type when the parameter accepts it', async () => {
    const arg = await selectReference({
      scope: 'step_4',
      source: 'document',
      types: ['RenderedDocument'],
    })
    expect(arg).toMatchObject({ scope: 'step_4', expr: 'document', type: 'RenderedDocument' })
    expect(arg.value).toBeUndefined()
  })

  it("falls back to the parameter's first type without output types", async () => {
    const arg = await selectReference({ scope: 'step_4', source: 'template.templateID' })
    expect(arg.type).toBe('ID')
  })
})
