import { describe, it, expect, beforeAll } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import CInputModel from './CInputModel.vue'

beforeAll(() => {
  // PrimeVue overlays bind a matchMedia listener on mount; jsdom has none.
  // @ts-expect-error assigning a stub over a property jsdom does not define
  window.matchMedia = (q: string) => ({
    matches: false,
    media: q,
    onchange: null,
    addEventListener() {},
    removeEventListener() {},
    addListener() {},
    removeListener() {},
    dispatchEvent: () => false,
  })
})

// The models endpoint lists one entry per model, its other ids as aliases.
const api = {
  llmProviderModelsCancellable: () => ({
    response: async () => [
      {
        id: 'codestral-2508',
        description: 'Coding model.',
        contextWindow: 256000,
        aliases: ['codestral-latest', 'mistral-code-latest'],
      },
      { id: 'mistral-large-2411', contextWindow: 131072 },
      { id: 'mistral-embed', contextWindow: 8192, notForAgents: true },
      { id: 'mistral-huge', contextWindow: 1500000 },
      {
        id: 'claude-opus-4-5-20251101',
        label: 'Claude Opus 4.5',
        tier: 'opus',
        contextWindow: 200000,
        maxOutput: 64000,
        capabilities: ['vision', 'reasoning'],
        deprecated: true,
      },
    ],
    cancel: () => {},
  }),
}

function mountModel(props: Record<string, unknown>) {
  return mount(CInputModel, {
    props,
    attachTo: document.body,
    global: { provide: { $SystemAPI: api } },
  })
}

async function open(w: ReturnType<typeof mountModel>) {
  await flushPromises()
  await w.find('[data-pc-section="dropdown"]').trigger('click')
  await flushPromises()
}

const option = (id: string) =>
  document.body.querySelector(`[data-test-id="model-option-${id}"]`)?.textContent ?? ''

describe('CInputModel listing', () => {
  it('offers each listed model by its id', async () => {
    const w = mountModel({ modelValue: 'mistral-large-2411', llmProviderID: '4965' })
    await flushPromises()

    expect(w.text()).toContain('mistral-large-2411')
    expect(w.emitted('update:modelValue')).toBeUndefined()
  })

  // An agent saved on an alias keeps showing it, and the editor opens clean.
  it('keeps a saved alias in view', async () => {
    const w = mountModel({ modelValue: 'codestral-latest', llmProviderID: '4965' })
    await flushPromises()

    expect(w.text()).toContain('codestral-latest')
    expect(w.find('[data-test-id="model-value-context"]').text()).toBe('256K')
    expect(w.emitted('update:modelValue')).toBeUndefined()
    w.unmount()
  })

  // The closed field names the model and how much it reads at once.
  it('shows the picked model with its context size', async () => {
    const w = mountModel({ modelValue: 'codestral-2508', llmProviderID: '4965' })
    await flushPromises()

    expect(w.find('[data-test-id="model-value-context"]').text()).toBe('256K')
    w.unmount()
  })

  // Each row says what the model is for and how big it is.
  it('lists each model with its hint line, tier, capabilities and context', async () => {
    const w = mountModel({ modelValue: 'mistral-large-2411', llmProviderID: '4965' })
    await open(w)

    expect(option('codestral-2508')).toContain('Coding model.')
    expect(option('codestral-2508')).toContain('256K')
    expect(option('mistral-large-2411')).toContain('128K')
    expect(option('mistral-large-2411')).not.toContain('Coding model.')

    const opus = option('claude-opus-4-5-20251101')
    expect(opus).toContain('Claude Opus 4.5')
    expect(opus).toContain('Opus')
    expect(opus).toContain('claude-opus-4-5-20251101')
    expect(opus).toContain('general.llmModel.output')
    expect(opus).toContain('general.llmModel.deprecated')
    expect(opus).toContain('general.llmModel.capability.vision')
    expect(opus).toContain('200K')
    w.unmount()
  })

  // An empty field keeps its height: an empty label collapses it to a line.
  it('keeps the empty field one line tall', async () => {
    const w = mountModel({ modelValue: null, llmProviderID: '4965' })
    await flushPromises()

    expect(w.find('[data-pc-section="label"]').element.textContent).toBe('\u00a0')
    w.unmount()
  })

  // Largest context first, and models of one size in the provider's order.
  it('orders the models by context size, largest first', async () => {
    const w = mountModel({ modelValue: 'codestral-2508', llmProviderID: '4965' })
    await open(w)

    const ids = [...document.body.querySelectorAll('[data-test-id^="model-option-"]')].map(e =>
      e.getAttribute('data-test-id')!.replace('model-option-', ''),
    )
    expect(ids).toEqual([
      'mistral-huge',
      'codestral-2508',
      'claude-opus-4-5-20251101',
      'mistral-large-2411',
    ])
    expect(option('mistral-huge')).toContain('1.5M')
    w.unmount()
  })

  // A model the provider says cannot chat or call tools is not offered, but an
  // agent already on one still sees it.
  it('leaves out models not for agents unless one is picked', async () => {
    const w = mountModel({ modelValue: 'codestral-2508', llmProviderID: '4965' })
    await open(w)
    expect(option('mistral-embed')).toBe('')
    w.unmount()

    const on = mountModel({ modelValue: 'mistral-embed', llmProviderID: '4965' })
    await flushPromises()
    expect(on.find('[data-test-id="model-value-context"]').text()).toBe('8K')
    on.unmount()
  })
})
