import { describe, it, expect, beforeAll, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import CAgentChat from './CAgentChat.vue'
import { makeAgentChatTranslations } from './translations'
import { toChatMessages } from './chatRun'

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
  URL.createObjectURL = () => 'blob:x'
  URL.revokeObjectURL = () => {}
})

const realFetch = globalThis.fetch
afterEach(() => {
  globalThis.fetch = realFetch
})

const translations = makeAgentChatTranslations((k: string) => k, 'x.')

function streamOf(events: [string, unknown][]) {
  const enc = new TextEncoder()
  return new Response(
    new ReadableStream({
      start(c) {
        for (const [event, data] of events) {
          c.enqueue(enc.encode(`event: ${event}\ndata: ${JSON.stringify(data)}\n\n`))
        }
        c.close()
      },
    }),
    { status: 200 },
  )
}

// A chat with one agent, which takes files when acceptFiles is set; post is
// what an upload gets back.
function mountChat(
  acceptFiles: boolean | undefined,
  post = vi.fn(),
  meta: Record<string, unknown> = {},
) {
  setActivePinia(createPinia())
  const api = {
    agentExec: vi.fn(),
    agentExecStreamEndpoint: ({ agentID }: { agentID: string }) => `/agents/${agentID}/exec-stream`,
    agentFileUploadEndpoint: ({ agentID }: { agentID: string }) => `/agents/${agentID}/files`,
    agentFileDiscard: vi.fn(async () => ({})),
    api: () => ({
      defaults: { baseURL: 'http://api.test/api/system', headers: { Authorization: 'Bearer t' } },
      post,
    }),
    agentRead: async ({ agentID }: { agentID: string }) => ({
      agentID,
      meta: { short: 'A', ...(acceptFiles === undefined ? {} : { acceptFiles }), ...meta },
    }),
    aiConversationList: async () => ({ set: [] }),
  }
  const w = mount(CAgentChat, {
    props: { translations, allowedAgentIDs: ['1'], defaultAgentID: '1', autoResume: false },
    global: { provide: { $SystemAPI: api } },
  })
  return { w, api }
}

function pick(w: any, ...files: File[]) {
  const input = w.find('[data-testid="chat-composer-file-input"]')
  Object.defineProperty(input.element, 'files', { value: files, configurable: true })
  return input.trigger('change')
}

describe('CAgentChat files', () => {
  // The paperclip is offered only for an agent switched on for files.
  it('offers files only to an agent that takes them', async () => {
    for (const [accept, shown] of [
      [true, true],
      [false, false],
      [undefined, false],
    ] as const) {
      const { w } = mountChat(accept)
      await flushPromises()
      expect(w.find('[data-testid="chat-composer-attach"]').exists(), String(accept)).toBe(shown)
      w.unmount()
    }
  })

  // A file the server refuses shows why on its chip, and the message cannot go.
  it('shows why a file was refused on its chip', async () => {
    const post = vi.fn(async () => {
      throw {
        response: {
          data: {
            error: { message: 'An agent reads PDF, Word, CSV, HTML, Markdown and text files.' },
          },
        },
      }
    })
    const { w } = mountChat(true, post)
    await flushPromises()

    await pick(w, new File(['PK'], 'budget.xlsx'))
    await flushPromises()

    const chip = w.find('[data-testid="chat-composer-file"]')
    expect(chip.text()).toContain('budget.xlsx')
    expect(chip.text()).toContain('An agent reads PDF')
    expect(post).toHaveBeenCalledWith('/agents/1/files', expect.any(FormData), expect.anything())
  })

  // For an agent that reads scans, a PDF sent up shows it is being read
  // until the server answers, then how far a long one was read; for one that
  // does not, it shows nothing while it waits.
  it('shows a scan being read, then how far', async () => {
    for (const readScans of [true, false]) {
      let answer: (_v: unknown) => void = () => {}
      const post = vi.fn((_url: string, _body: unknown, opts: any) => {
        opts.onUploadProgress({ loaded: 10, total: 10 })
        return new Promise(resolve => (answer = resolve))
      })
      const { w } = mountChat(true, post, { readScans })
      await flushPromises()

      await pick(w, new File(['%PDF'], 'minutes.pdf'))
      await flushPromises()
      const note = () => w.find('[data-testid="chat-composer-file-note"]')
      expect(note().exists(), String(readScans)).toBe(readScans)
      if (readScans) {
        expect(note().text()).toBe('x.files.readingScan')
        expect(note().attributes('role')).toBe('status')
        expect(w.find('[data-testid="chat-composer-file"] .pi-spinner').exists()).toBe(true)
      }

      answer({
        data: { response: { attachmentID: '77', name: 'minutes.pdf', pages: 34, pagesRead: 20 } },
      })
      await flushPromises()
      expect(note().exists()).toBe(true)
      expect(note().text()).toBe('x.files.readPages')
      expect(w.find('[data-testid="chat-composer-file"] .pi-spinner').exists()).toBe(false)
      w.unmount()
    }
  })

  // A picture is read as a picture.
  it('says a picture is being read', async () => {
    const post = vi.fn((_url: string, _body: unknown, opts: any) => {
      opts.onUploadProgress({ loaded: 1, total: 1 })
      return new Promise(() => {})
    })
    const { w } = mountChat(true, post, { readScans: true })
    await flushPromises()
    await pick(w, new File(['x'], 'whiteboard.JPG', { type: 'image/jpeg' }))
    await flushPromises()
    expect(w.find('[data-testid="chat-composer-file-note"]').text()).toBe('x.files.readingPicture')
  })

  // An uploaded file goes with the question as its ID, shows on the
  // question, and is picked no more.
  it('sends uploaded files with the question', async () => {
    const post = vi.fn(async () => ({
      data: { response: { attachmentID: '77', name: 'msa.pdf', size: 3 } },
    }))
    let body: any
    globalThis.fetch = vi.fn(async (_url: any, init: any) => {
      body = JSON.parse(init.body)
      return streamOf([['done', { output: 'Ninety days.', conversationID: '9' }]])
    }) as any
    const { w } = mountChat(true, post)
    await flushPromises()

    await pick(w, new File(['pdf'], 'msa.pdf', { type: 'application/pdf' }))
    await flushPromises()
    const vm = w.vm as any
    await vm.$.setupState.onSend('What notice?')
    await flushPromises()

    expect(body.files).toEqual(['77'])
    expect(body.input).toBe('What notice?')
    const convs = vm.$.setupState.agentStore.conversations['1'] || []
    const asked = convs.flatMap((c: any) => c.messages).find((m: any) => m.role === 'user')
    expect(asked.files).toEqual([{ attachmentID: '77', name: 'msa.pdf' }])
    expect(w.find('[data-testid="chat-composer-file"]').exists()).toBe(false)
  })
})

describe('toChatMessages files', () => {
  // A stored question keeps its files, and a question of files alone stays.
  it('keeps the files a question was sent with', () => {
    const out = toChatMessages([
      { role: 'user', content: '', files: [{ attachmentID: '7', name: 'notes.md', text: '…' }] },
      { role: 'assistant', content: 'Launch moves to May.' },
    ])
    expect(out[0]).toMatchObject({
      role: 'user',
      content: '',
      files: [{ attachmentID: '7', name: 'notes.md' }],
    })
    expect(out[0].files![0]).not.toHaveProperty('text')
  })
})
