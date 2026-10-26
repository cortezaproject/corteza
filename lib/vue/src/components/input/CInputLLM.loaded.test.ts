import { describe, it, expect, beforeAll, afterEach, vi } from 'vitest'
import { mount, flushPromises, type VueWrapper } from '@vue/test-utils'
import CInputLLM from './CInputLLM.vue'

beforeAll(() => {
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

let wrapper: VueWrapper | null = null

function apiReturning(result: () => Promise<unknown>) {
  return {
    llmProviderListCancellable: vi.fn(() => ({ response: result, cancel: vi.fn() })),
    llmProviderRead: vi.fn(),
  }
}

async function mountInput(api: ReturnType<typeof apiReturning>) {
  wrapper = mount(CInputLLM, { global: { provide: { $SystemAPI: api } } })
  await flushPromises()
  return wrapper
}

afterEach(() => {
  wrapper?.unmount()
  wrapper = null
})

describe('CInputLLM loaded', () => {
  it('reports how many providers can be chosen, leaving guards out', async () => {
    const w = await mountInput(
      apiReturning(async () => ({
        set: [
          { llmProviderID: '1', handle: 'openai', status: 'active' },
          { llmProviderID: '2', handle: 'guard', status: 'active', isGuard: true },
        ],
      })),
    )
    expect(w.emitted('loaded')).toEqual([[1]])
  })

  it('reports none when no provider is configured', async () => {
    const w = await mountInput(apiReturning(async () => ({ set: [] })))
    expect(w.emitted('loaded')).toEqual([[0]])
  })

  it('reports nothing when the list cannot be read', async () => {
    const w = await mountInput(
      apiReturning(async () => {
        throw new Error('not allowed to list LLM providers')
      }),
    )
    expect(w.emitted('loaded')).toBeUndefined()
  })
})
