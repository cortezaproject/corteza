import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import CInputKnowledgeBase from './CInputKnowledgeBase.vue'

const mountWith = ($SystemAPI: any) =>
  mount(CInputKnowledgeBase, {
    props: { modelValue: ['7'] },
    global: {
      provide: { $SystemAPI, $ComposeAPI: {} },
      stubs: { CDialog: true, CInputDelete: true },
    },
  })

describe('CInputKnowledgeBase topics', () => {
  // The list was asked for sorted by title, which the server refuses; the
  // list then came back empty and an agent's topics never showed.
  it('asks for the list unsorted and orders it by title', async () => {
    const list = vi.fn(() => ({
      response: () =>
        Promise.resolve({
          set: [
            { knowledgeBaseID: '8', title: 'Shipping' },
            { knowledgeBaseID: '7', title: 'Returns' },
            { knowledgeBaseID: '9', title: 'Billing' },
          ],
        }),
      cancel: () => {},
    }))
    const w = mountWith({ knowledgeBaseListCancellable: list, knowledgeBaseRead: vi.fn() })
    await flushPromises()

    expect(list).toHaveBeenCalledWith({ limit: 100 })
    expect(w.text()).toContain('Returns')
  })

  it("shows the agent's topics when the list cannot be read", async () => {
    const read = vi.fn().mockResolvedValue({ knowledgeBaseID: '7', title: 'Returns' })
    const w = mountWith({
      knowledgeBaseListCancellable: () => ({
        response: () => Promise.reject(new Error('could not generate order expression')),
        cancel: () => {},
      }),
      knowledgeBaseRead: read,
    })
    await flushPromises()

    expect(read).toHaveBeenCalledWith({ knowledgeBaseID: '7' })
    expect(w.text()).toContain('Returns')
  })
})
