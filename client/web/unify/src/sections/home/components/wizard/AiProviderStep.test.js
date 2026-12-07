import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

vi.mock('@planetcrust/human-vue', () => ({
  components: {
    CNotice: { name: 'CNotice', props: ['tone'], template: '<div class="notice"><slot /></div>' },
    CInputSelect: { name: 'CInputSelect', props: ['options'], template: '<div />' },
  },
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (k, p) => (p ? `${k}:${JSON.stringify(p)}` : k) }),
}))

import AiProviderStep from './AiProviderStep.vue'

const Button = {
  name: 'Button',
  props: ['label', 'disabled', 'loading'],
  emits: ['click'],
  template: '<button :disabled="disabled" @click="$emit(\'click\')">{{ label }}</button>',
}
const InputText = {
  props: ['modelValue'],
  emits: ['update:modelValue'],
  template:
    '<input :value="modelValue" @input="$emit(\'update:modelValue\', $event.target.value)" />',
}

const rejected = (id, provider = 'mistral') => ({
  llmProviderID: id,
  provider,
  status: 'unauthorized',
  statusReason: 'provider returned status 401',
  config: { promptURL: 'https://api.mistral.ai/v1', default: true },
})

function mountStep(api, props = {}) {
  return mount(AiProviderStep, {
    props,
    global: {
      provide: { $SystemAPI: api },
      stubs: { Button, InputText, CFormGroup: { template: '<div><slot /></div>' } },
      mocks: { $t: k => k },
    },
  })
}

// Types the key and runs the action the wizard's footer offers.
async function connect(w, key) {
  await w.find('input').setValue(key)
  expect(w.vm.action.ready).toBe(true)
  const ok = await w.vm.action.run()
  await flushPromises()
  return ok
}

describe('AiProviderStep', () => {
  it('keeps a rejected key open with its reason, and connecting again updates that provider', async () => {
    const api = {
      llmProviderList: vi.fn().mockResolvedValue({ set: [] }),
      llmProviderCreate: vi.fn().mockResolvedValue(rejected('11')),
      llmProviderUpdate: vi.fn().mockResolvedValue({ ...rejected('11'), status: 'active' }),
    }
    const w = mountStep(api)
    await flushPromises()

    expect(await connect(w, 'wrong')).toBe(false)
    expect(api.llmProviderCreate).toHaveBeenCalledTimes(1)
    expect(w.text()).toContain('home.wizard.aiProvider.notActive')
    expect(w.text()).toContain('provider returned status 401')
    expect(w.find('input').exists()).toBe(true)

    expect(await connect(w, 'right')).toBe(true)
    expect(api.llmProviderCreate).toHaveBeenCalledTimes(1)
    expect(api.llmProviderUpdate).toHaveBeenCalledWith(
      expect.objectContaining({ llmProviderID: '11', apiKey: 'right' }),
    )
    expect(w.text()).not.toContain('home.wizard.aiProvider.notActive')
  })

  it('picks up the inactive default an earlier try left instead of adding another', async () => {
    const api = {
      llmProviderList: vi.fn().mockResolvedValue({ set: [rejected('22')] }),
      llmProviderCreate: vi.fn(),
      llmProviderUpdate: vi.fn().mockResolvedValue({ ...rejected('22'), status: 'active' }),
    }
    const w = mountStep(api)
    await flushPromises()

    await connect(w, 'right')
    expect(api.llmProviderCreate).not.toHaveBeenCalled()
    expect(api.llmProviderUpdate).toHaveBeenCalledWith(
      expect.objectContaining({ llmProviderID: '22', provider: 'mistral' }),
    )
  })

  it('offers its action only while the step is open', () => {
    const list = { llmProviderList: vi.fn().mockResolvedValue({ set: [] }) }
    expect(mountStep(list).vm.action).toMatchObject({
      offered: true,
      ready: false,
      label: 'home.wizard.aiProvider.continue',
      lastLabel: 'home.wizard.aiProvider.finish',
    })
    expect(mountStep(list, { done: true }).vm.action.offered).toBe(false)
  })

  it('offers the browser no saved password for the key', () => {
    const w = mountStep({ llmProviderList: vi.fn().mockResolvedValue({ set: [] }) })
    expect(w.find('#wizard-api-key').attributes('autocomplete')).toBe('new-password')
  })
})
