import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

// Clearing an optional field, typed or referenced, removes its argument from
// the step, so the step runs as if it was never set: a cleared argument kept
// with a null value fails the run ("cannot cast <nil> to Reader"). Arguments
// the input names under `clears` go with it. A required field stays, emptied.

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

vi.mock('./DynamicForm.vue', () => ({
  default: { name: 'DynamicForm', template: '<div />' },
}))

import FunctionForm from './FunctionForm.vue'

const functionDef = {
  parameters: [
    { argumentName: 'to', types: ['String'], required: true },
    { argumentName: 'attach', types: ['RenderedDocument', 'Reader', 'String'] },
    { argumentName: 'attachName', types: ['String'] },
  ],
  segments: [
    {
      sections: [
        {
          elements: [
            { input: { argument: 'to', type: 'Expression' } },
            {
              input: {
                argument: 'attach',
                type: 'DocumentReference',
                context: { referenceReadonly: true, clears: ['attachName'] },
              },
            },
          ],
        },
      ],
    },
  ],
}

const to = { argumentName: 'to', type: 'String', value: 'ada@example.com' }
const attachName = { argumentName: 'attachName', type: 'String', value: 'note.txt' }

async function mountForm(args) {
  const wrapper = mount(FunctionForm, {
    props: { functionDef, arguments: args, upstreamResults: [], nodes: [] },
  })
  await flushPromises()
  return wrapper
}

const names = wrapper =>
  wrapper
    .emitted('update:arguments')
    .at(-1)[0]
    .map(a => a.argumentName)

describe('FunctionForm clearing a field', () => {
  it('removes typed Attachment Content, and its name, from the step', async () => {
    const wrapper = await mountForm([
      to,
      { argumentName: 'attach', type: 'String', value: 'hello' },
      attachName,
    ])
    wrapper.vm.handleValueUpdate('attach', null)
    expect(names(wrapper)).toEqual(['to'])
  })

  it('removes a referenced document, and its name, when the reference is cleared', async () => {
    const wrapper = await mountForm([
      to,
      { argumentName: 'attach', type: 'RenderedDocument', scope: 'step_2', expr: 'document' },
      attachName,
    ])
    wrapper.vm.handleClearReference('attach')
    expect(names(wrapper)).toEqual(['to'])
  })

  it('keeps a cleared required field, emptied, so it is still flagged', async () => {
    const wrapper = await mountForm([to])
    wrapper.vm.handleValueUpdate('to', null)
    const args = wrapper.emitted('update:arguments').at(-1)[0]
    expect(args).toEqual([expect.objectContaining({ argumentName: 'to', value: null })])
  })

  it('drops a typed Attachment Name when a document is picked instead', async () => {
    const wrapper = await mountForm([
      to,
      { argumentName: 'attach', type: 'String', value: 'hello' },
      attachName,
    ])
    wrapper.vm.onReferenceSelect('attach', {
      scope: 'step_2',
      source: 'document',
      types: ['RenderedDocument'],
    })
    const args = wrapper.emitted('update:arguments').at(-1)[0]
    expect(args.map(a => a.argumentName)).toEqual(['to', 'attach'])
    expect(args.find(a => a.argumentName === 'attach')).toMatchObject({
      scope: 'step_2',
      expr: 'document',
      type: 'RenderedDocument',
    })
  })
})
