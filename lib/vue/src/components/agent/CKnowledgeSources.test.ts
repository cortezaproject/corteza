import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import CKnowledgeSources from './CKnowledgeSources.vue'

function api(over: Record<string, any> = {}) {
  return {
    knowledgeBaseSources: vi.fn().mockResolvedValue({
      set: [
        { knowledgeSourceID: '1', kind: 'file', title: 'returns.md', status: 'ready', passages: 2 },
        {
          knowledgeSourceID: '2',
          kind: 'file',
          title: 'scan.pdf',
          status: 'failed',
          error: 'no text was found',
        },
      ],
    }),
    knowledgeBaseSourceAddUrl: vi.fn().mockResolvedValue({
      knowledgeSourceID: '3',
      kind: 'url',
      url: 'http://intranet/',
      status: 'failed',
      error: 'the page could not be fetched',
    }),
    knowledgeBaseSourceDelete: vi.fn().mockResolvedValue({}),
    knowledgeBaseSearch: vi.fn().mockResolvedValue({
      set: [{ kind: 'file', title: 'returns.md', ref: 'Refunds', text: 'Refunds take 14 days.' }],
    }),
    ...over,
  }
}

const mountWith = ($SystemAPI: any) =>
  mount(CKnowledgeSources, {
    props: { knowledgeBaseID: '7' },
    global: { provide: { $SystemAPI } },
  })

describe('CKnowledgeSources', () => {
  // A source whose text could not be read is listed with its reason, so it
  // can be fixed or removed rather than silently searched for nothing.
  it('lists the sources with their status and a failed one with its reason', async () => {
    const w = mountWith(api())
    await flushPromises()
    const rows = w.findAll('[data-test-id="knowledge-source"]')
    expect(rows).toHaveLength(2)
    expect(rows[0].text()).toContain('returns.md')
    expect(rows[1].text()).toContain('no text was found')
    expect(
      rows[1].find('[data-test-id="knowledge-source-status"]').attributes('data-tone'),
    ).toBeTruthy()
  })

  it('adds a page that failed to the list with its reason', async () => {
    const $SystemAPI = api()
    const w = mountWith($SystemAPI)
    await flushPromises()
    await w.find('[data-test-id="knowledge-sources-add-page"]').trigger('click')
    await w.find('[data-test-id="knowledge-sources-page-address"]').setValue('http://intranet/')
    await w.find('[data-test-id="knowledge-sources-page-add"]').trigger('click')
    await flushPromises()
    expect($SystemAPI.knowledgeBaseSourceAddUrl).toHaveBeenCalledWith({
      knowledgeBaseID: '7',
      url: 'http://intranet/',
    })
    expect(w.findAll('[data-test-id="knowledge-source"]')).toHaveLength(3)
    expect(w.text()).toContain('the page could not be fetched')
  })

  it('removes a source', async () => {
    const $SystemAPI = api()
    const w = mountWith($SystemAPI)
    await flushPromises()
    await w.findAll('[data-test-id="knowledge-source-remove"]')[1].trigger('click')
    await flushPromises()
    expect($SystemAPI.knowledgeBaseSourceDelete).toHaveBeenCalledWith({
      knowledgeBaseID: '7',
      knowledgeSourceID: '2',
    })
    expect(w.findAll('[data-test-id="knowledge-source"]')).toHaveLength(1)
  })

  // The search shows what an agent using the topic would be given.
  it('shows the passages a search finds and where they sit', async () => {
    const $SystemAPI = api()
    const w = mountWith($SystemAPI)
    await flushPromises()
    await w.find('[data-test-id="knowledge-search-query"]').setValue('refund time')
    await w.find('[data-test-id="knowledge-search-run"]').trigger('click')
    await flushPromises()
    expect($SystemAPI.knowledgeBaseSearch).toHaveBeenCalledWith({
      knowledgeBaseID: '7',
      query: 'refund time',
    })
    const hit = w.find('[data-test-id="knowledge-search-hit"]')
    expect(hit.text()).toContain('Refunds take 14 days.')
    expect(hit.text()).toContain('returns.md · Refunds')
  })
})
