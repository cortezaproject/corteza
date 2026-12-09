import { describe, it, expect, beforeAll } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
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

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: {
    en: {
      general: {
        llmModel: {
          context: '{size} context',
          output: '{size} output',
          deprecated: 'Deprecated',
        },
      },
    },
  },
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
      { id: 'gpt-5.4' },
    ],
    cancel: () => {},
  }),
}

function mountModel(props: Record<string, unknown>) {
  return mount(CInputModel, {
    props,
    attachTo: document.body,
    global: { plugins: [i18n], provide: { $SystemAPI: api } },
  })
}

async function open(w: ReturnType<typeof mountModel>) {
  await flushPromises()
  await w.find('[data-pc-section="dropdown"]').trigger('click')
  await flushPromises()
}

const option = (id: string) =>
  document.body.querySelector(`[data-test-id="model-option-${id}"]`)?.textContent ?? ''

const closed = (w: ReturnType<typeof mountModel>) =>
  w.find('[data-pc-section="label"]').element.textContent?.trim()

describe('CInputModel listing', () => {
  // The closed field shows the model's title and nothing else.
  it('shows the picked model by its title', async () => {
    const w = mountModel({ modelValue: 'claude-opus-4-5-20251101', llmProviderID: '4965' })
    await flushPromises()

    expect(closed(w)).toBe('Claude Opus 4.5')
    expect(w.emitted('update:modelValue')).toBeUndefined()
    w.unmount()
  })

  // An agent saved on an alias keeps showing it, and the editor opens clean.
  it('keeps a saved alias in view', async () => {
    const w = mountModel({ modelValue: 'codestral-latest', llmProviderID: '4965' })
    await open(w)

    expect(closed(w)).toBe('codestral-latest')
    expect(option('codestral-latest')).toContain('256K context')
    expect(w.emitted('update:modelValue')).toBeUndefined()
    w.unmount()
  })

  // A row is the title, then one line of context and output sizes, and a Deprecated
  // pill when it is: no tier, description, id or capabilities.
  it('lists each model with its title and a size line', async () => {
    const w = mountModel({ modelValue: 'mistral-large-2411', llmProviderID: '4965' })
    await open(w)

    expect(option('codestral-2508')).toContain('codestral-2508')
    expect(option('codestral-2508')).toContain('256K context')
    expect(option('codestral-2508')).not.toContain('Coding model.')
    expect(option('mistral-large-2411')).toContain('128K context')

    const opus = option('claude-opus-4-5-20251101')
    expect(opus).toContain('Claude Opus 4.5')
    expect(opus).toContain('200K context · 64K output')
    expect(opus).toContain('Deprecated')
    expect(opus).not.toContain('claude-opus-4-5-20251101')
    expect(opus).not.toContain('Opus 4.5Opus')

    expect(option('gpt-5.4').trim()).toBe('gpt-5.4')
    w.unmount()
  })

  // An empty field keeps its height: an empty label collapses it to a line.
  it('keeps the empty field one line tall', async () => {
    const w = mountModel({ modelValue: null, llmProviderID: '4965' })
    await flushPromises()

    expect(w.find('[data-pc-section="label"]').element.textContent).toBe(' ')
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
      'gpt-5.4',
    ])
    expect(option('mistral-huge')).toContain('1.5M context')
    w.unmount()
  })

  // A model the provider says cannot chat is not offered, but an agent already
  // on one still sees it.
  it('leaves out models not for agents unless one is picked', async () => {
    const w = mountModel({ modelValue: 'codestral-2508', llmProviderID: '4965' })
    await open(w)
    expect(option('mistral-embed')).toBe('')
    w.unmount()

    const on = mountModel({ modelValue: 'mistral-embed', llmProviderID: '4965' })
    await open(on)
    expect(closed(on)).toBe('mistral-embed')
    expect(option('mistral-embed')).toContain('8K context')
    on.unmount()
  })
})
