import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { load } from 'js-yaml'
import { createI18n } from 'vue-i18n'
import CKnowledgeSources from './CKnowledgeSources.vue'

// The webapp's own agent texts, so a test reads what people see.
const agent = load(
  readFileSync(resolve(__dirname, '../../../../../locale/en/human-webapp/agent.yaml'), 'utf8'),
) as Record<string, any>
const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { agent } } })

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

const mountWith = ($SystemAPI: any, props: Record<string, any> = {}) =>
  mount(CKnowledgeSources, {
    props: { knowledgeBaseID: '7', ...props },
    global: { plugins: [i18n], provide: { $SystemAPI } },
  })

const scans = [
  {
    knowledgeSourceID: '11',
    kind: 'file',
    title: 'service-sheet.pdf',
    status: 'pending',
    scan: { pages: 6, agentID: '5' },
  },
  {
    knowledgeSourceID: '12',
    kind: 'file',
    title: 'whiteboard.jpg',
    status: 'waiting',
    scan: { pages: 1 },
  },
  {
    knowledgeSourceID: '13',
    kind: 'file',
    title: 'manual-1998.pdf',
    status: 'ready',
    passages: 310,
    scan: { pages: 240, pagesRead: 100, readBy: 'Claude' },
  },
  {
    knowledgeSourceID: '14',
    kind: 'file',
    title: 'carbon.pdf',
    status: 'ready',
    passages: 4,
    scan: { pages: 6, pagesRead: 6, readBy: 'Claude' },
  },
]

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

  // Scanned pages and pictures say whose provider reads them, and each source
  // says whether its scans wait, are being read, or how many were read.
  describe('scans', () => {
    it('names the provider that reads scans, by what the agent is saved with', async () => {
      const read = (scanReader: any) => {
        const w = mountWith(api(), { scanReader })
        const line = w.find('[data-test-id="knowledge-sources-reader"]')
        return line.exists() ? line.text() : ''
      }
      expect(read({ agentID: '5', name: 'Claude' })).toBe(
        "Scanned pages and pictures are read by Claude, this agent's provider.",
      )
      expect(read({ agentID: '5', name: 'Claude', changed: true })).toBe(
        'Scanned pages and pictures are read by Claude, the provider this agent is saved with.',
      )
      expect(read({ agentID: 'new' })).toBe(
        "Scanned pages and pictures are read by this agent's provider once the agent is saved.",
      )
      expect(read(null)).toBe('')
      expect(read({ agentID: '5', name: '' })).toBe('')
    })

    it('shows a scan waiting, being read, cut and read', async () => {
      const w = mountWith(api({ knowledgeBaseSources: vi.fn().mockResolvedValue({ set: scans }) }))
      await flushPromises()
      const rows = w.findAll('[data-test-id="knowledge-source"]')
      const line = (i: number) => rows[i].find('[data-test-id="knowledge-source-scan"]').text()
      const pill = (i: number) => rows[i].find('[data-test-id="knowledge-source-status"]').text()

      expect(line(0)).toBe('Reading 6 scanned pages…')
      expect(pill(0)).toBe('Reading')
      expect(line(1)).toBe('Read when the agent is saved.')
      expect(pill(1)).toBe('Waiting')
      expect(rows[1].text()).toContain('Picture')
      expect(line(2)).toBe('Read the first 100 of 240 scanned pages.')
      expect(rows[2].find('[data-test-id="knowledge-source-scan"]').attributes('data-tone')).toBe(
        'attention',
      )
      expect(line(3)).toBe('6 scanned pages read by Claude.')
    })

    it('sends the agent with an upload, a page and a second reading', async () => {
      const $SystemAPI = api({
        knowledgeBaseSourceRefresh: vi.fn().mockResolvedValue({}),
      })
      const w = mountWith($SystemAPI, { scanReader: { agentID: 'new' } })
      await flushPromises()
      await w.find('[data-test-id="knowledge-sources-add-page"]').trigger('click')
      await w.find('[data-test-id="knowledge-sources-page-address"]').setValue('http://intranet/')
      await w.find('[data-test-id="knowledge-sources-page-add"]').trigger('click')
      await flushPromises()
      expect($SystemAPI.knowledgeBaseSourceAddUrl).toHaveBeenCalledWith({
        knowledgeBaseID: '7',
        url: 'http://intranet/',
        agentID: 'new',
      })
    })

    it('reads the list again while a scan is being read, and stops once it is not', async () => {
      vi.useFakeTimers()
      try {
        const list = vi
          .fn()
          .mockResolvedValueOnce({ set: [scans[0]] })
          .mockResolvedValue({ set: [{ ...scans[0], status: 'ready', passages: 3 }] })
        mountWith(api({ knowledgeBaseSources: list }))
        await flushPromises()
        expect(list).toHaveBeenCalledTimes(1)
        await vi.advanceTimersByTimeAsync(3000)
        expect(list).toHaveBeenCalledTimes(2)
        await vi.advanceTimersByTimeAsync(9000)
        expect(list).toHaveBeenCalledTimes(2)
      } finally {
        vi.useRealTimers()
      }
    })
  })
})
