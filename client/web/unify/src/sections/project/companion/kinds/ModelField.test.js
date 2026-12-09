import { describe, it, expect } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import ModelField from './ModelField.vue'

// The provider lists every model it has; the field offers those that can chat.
const api = {
  llmProviderModels: async () => [
    { id: 'mistral-large-4', contextWindow: 1048576 },
    { id: 'mistral-embed', contextWindow: 8192, notForAgents: true },
    { id: 'mistral-ocr-latest', notForAgents: true },
  ],
}

function mountField(props) {
  return mount(ModelField, {
    props: { providerId: '4965', ...props },
    global: {
      provide: { $SystemAPI: api },
      stubs: { CInputSelect: { name: 'CInputSelect', props: ['options'], template: '<div />' } },
    },
  })
}

describe('ModelField', () => {
  it('offers only the models that can chat', async () => {
    const w = mountField({ modelValue: '' })
    await flushPromises()

    expect(w.findComponent({ name: 'CInputSelect' }).props('options')).toEqual(['mistral-large-4'])
  })

  // A model already picked stays in view, whatever the provider says of it.
  it('keeps a picked model that cannot chat in view', async () => {
    const w = mountField({ modelValue: 'mistral-embed' })
    await flushPromises()

    expect(w.findComponent({ name: 'CInputSelect' }).props('options')).toEqual([
      'mistral-embed',
      'mistral-large-4',
    ])
  })
})
