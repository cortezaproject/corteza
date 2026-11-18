import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import CInputKnowledgeBase from './CInputKnowledgeBase.vue'

const KB = {
  knowledgeBaseID: '7',
  title: 'Support',
  description: 'Refunds',
  autoRetrieve: true,
  updatedAt: '2026-11-18T10:00:00Z',
  context: {
    namespaces: [
      {
        namespaceID: '1',
        moduleIDs: ['2'],
        fields: [{ moduleID: '2', fields: ['Notes', 'Status'] }],
      },
    ],
  },
}

function api() {
  return {
    knowledgeBaseListCancellable: () => ({
      response: () => Promise.resolve({ set: [KB] }),
      cancel: () => {},
    }),
    knowledgeBaseUpdate: vi.fn().mockImplementation(a => Promise.resolve({ ...KB, ...a })),
    knowledgeBaseCreate: vi.fn().mockResolvedValue({ ...KB, knowledgeBaseID: '8', title: 'New' }),
    knowledgeBaseSources: vi.fn().mockResolvedValue({ set: [] }),
  }
}

const compose = {
  moduleList: vi.fn().mockResolvedValue({
    set: [{ moduleID: '2', name: 'Orders', fields: [{ name: 'Notes', kind: 'String' }] }],
  }),
}

const mountWith = ($SystemAPI: any) =>
  mount(CInputKnowledgeBase, {
    props: { modelValue: ['7'], saveLabel: 'Save' },
    global: {
      provide: { $SystemAPI, $ComposeAPI: compose },
      stubs: {
        CDialog: { template: '<div><slot /><slot name="footer" /></div>' },
        CInputNamespace: true,
        CMarkdownEditor: true,
        CInputDelete: true,
      },
    },
  })

const saveButton = (w: any) => w.findAll('button').find((b: any) => b.text() === 'Save')

describe('CInputKnowledgeBase saving', () => {
  // Saving a topic keeps the fields chosen per module and auto-retrieve: a
  // dialog that rebuilt the context from modules alone dropped them, and the
  // records stopped being searched.
  it('keeps the chosen fields and auto-retrieve', async () => {
    const $SystemAPI = api()
    const w = mountWith($SystemAPI)
    await flushPromises()
    await w.find('button .pi-pencil').element.parentElement!.click()
    await flushPromises()
    await saveButton(w).trigger('click')
    await flushPromises()

    const sent = $SystemAPI.knowledgeBaseUpdate.mock.calls[0][0]
    expect(sent.autoRetrieve).toBe(true)
    expect(sent.context.namespaces[0].fields).toEqual([
      { moduleID: '2', fields: ['Notes', 'Status'] },
    ])
  })

  // A new topic stays open once saved, as an edit of it, so its files and
  // pages can be added straight away.
  it('keeps a new topic open to add its sources', async () => {
    const $SystemAPI = api()
    const w = mountWith($SystemAPI)
    await flushPromises()
    await w.find('button .pi-plus').element.parentElement!.click()
    await flushPromises()
    expect(w.find('[data-test-id="knowledge-sources"]').exists()).toBe(false)
    await saveButton(w).trigger('click')
    await flushPromises()

    expect($SystemAPI.knowledgeBaseCreate).toHaveBeenCalled()
    expect(w.find('[data-test-id="knowledge-sources"]').exists()).toBe(true)
    expect($SystemAPI.knowledgeBaseSources).toHaveBeenCalledWith({ knowledgeBaseID: '8' })
  })
})
