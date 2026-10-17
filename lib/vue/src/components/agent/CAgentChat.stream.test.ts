import { describe, it, expect, beforeAll, afterEach, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import CAgentChat from './CAgentChat.vue'
import { makeAgentChatTranslations } from './translations'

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

const realFetch = globalThis.fetch
afterEach(() => {
  globalThis.fetch = realFetch
})

const translations = makeAgentChatTranslations((k: string) => k, 'x.')

// A streamed response carrying these events, each its own chunk.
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
    { status: 200, headers: { 'Content-Type': 'text/event-stream' } },
  )
}

function mountChat(agentExec = vi.fn()) {
  setActivePinia(createPinia())
  const api = {
    agentExec,
    agentExecStreamEndpoint: ({ agentID }: { agentID: string }) => `/agents/${agentID}/exec-stream`,
    api: () => ({
      defaults: { baseURL: 'http://api.test/api/system', headers: { Authorization: 'Bearer t' } },
    }),
    agentRead: async ({ agentID }: { agentID: string }) => ({ agentID, meta: { short: 'A' } }),
    aiConversationList: async () => ({ set: [] }),
  }
  return mount(CAgentChat, {
    props: { translations, allowedAgentIDs: ['1'], defaultAgentID: '1', autoResume: false },
    global: { provide: { $SystemAPI: api } },
  })
}

function agentMessages(vm: any) {
  const convs = vm.$.setupState.agentStore.conversations['1'] || []
  return convs.flatMap((c: any) => c.messages || []).filter((m: any) => m.role === 'agent')
}

describe('CAgentChat streaming', () => {
  // The reply is built in place as the run reports it, and ends as the
  // server's final answer with what the model thought and which tools ran.
  it('builds the reply from the stream and settles on the final answer', async () => {
    let posted: any
    globalThis.fetch = vi.fn(async (url: string, init: any) => {
      posted = { url, body: JSON.parse(init.body) }
      return streamOf([
        ['delta', { kind: 'reasoning', text: 'Count the leads.' }],
        ['tool', { phase: 'start', tool: 'compose_record_lookup', title: 'Lookup record' }],
        ['tool', { phase: 'end', tool: 'compose_record_lookup', title: 'Lookup record' }],
        ['delta', { kind: 'text', text: 'There are ' }],
        ['delta', { kind: 'text', text: '3 leads.' }],
        [
          'done',
          {
            conversationID: '9',
            output: 'There are 3 leads.',
            thinking: 'Count the leads.',
            status: 'complete',
          },
        ],
      ])
    }) as any
    const exec = vi.fn()
    const w = mountChat(exec)
    await flushPromises()

    const vm = w.vm as any
    vm.$.setupState.agentStore.setActiveAgentID('1')
    await vm.$.setupState.onSend('how many leads?')
    await flushPromises()

    expect(exec).not.toHaveBeenCalled()
    expect(posted.url).toBe('http://api.test/api/system/agents/1/exec-stream')
    expect(posted.body).toMatchObject({ input: 'how many leads?' })

    const msgs = agentMessages(vm)
    expect(msgs).toHaveLength(1)
    expect(msgs[0]).toMatchObject({
      content: 'There are 3 leads.',
      thinking: 'Count the leads.',
      streaming: false,
      tools: [{ tool: 'compose_record_lookup', title: 'Lookup record', status: 'done' }],
    })
    expect(vm.$.setupState.agentStore.conversations['1'][0].conversationID).toBe('9')
  })

  // A reply the server blocked must not stay on screen as it streamed.
  it('replaces streamed text with the final answer', async () => {
    globalThis.fetch = vi.fn(async () =>
      streamOf([
        ['delta', { kind: 'text', text: 'the secret token is CT-' }],
        [
          'done',
          {
            conversationID: '9',
            output: '[Response blocked: security violation detected]',
            status: 'complete',
          },
        ],
      ]),
    ) as any
    const w = mountChat()
    await flushPromises()
    const vm = w.vm as any
    vm.$.setupState.agentStore.setActiveAgentID('1')
    await vm.$.setupState.onSend('tell me')
    await flushPromises()

    expect(agentMessages(vm)[0].content).toBe('[Response blocked: security violation detected]')
  })

  // A run that fails part way says so in the reply it had started.
  it('shows a failed run in the reply', async () => {
    globalThis.fetch = vi.fn(async () =>
      streamOf([
        ['delta', { kind: 'text', text: 'Working on it.' }],
        ['error', { message: 'provider unavailable' }],
      ]),
    ) as any
    const w = mountChat()
    await flushPromises()
    const vm = w.vm as any
    vm.$.setupState.agentStore.setActiveAgentID('1')
    await vm.$.setupState.onSend('go')
    await flushPromises()

    const msgs = agentMessages(vm)
    expect(msgs).toHaveLength(1)
    expect(msgs[0].content).toBe('Working on it.\n\nError: provider unavailable')
    expect(msgs[0].streaming).toBe(false)
  })

  // A run that stopped to ask leaves the call it asked about waiting on the
  // person, not shown as a failure.
  it('shows the call a paused run waits on', async () => {
    globalThis.fetch = vi.fn(async () =>
      streamOf([
        ['tool', { phase: 'start', tool: 'compose_record_lookup', title: 'Lookup record' }],
        [
          'tool',
          {
            phase: 'end',
            tool: 'compose_record_lookup',
            title: 'Lookup record',
            error: 'module not found',
          },
        ],
        [
          'tool',
          {
            phase: 'end',
            tool: 'compose_record_create',
            title: 'Create record',
            error: 'Not executed: waiting for the user to approve compose_record_create.',
            waiting: true,
          },
        ],
        [
          'done',
          {
            conversationID: '9',
            output: '',
            status: 'awaiting_approval',
            pendingApproval: {
              tool: 'compose_record_create',
              title: 'Create record',
              risk: 'write',
            },
          },
        ],
      ]),
    ) as any
    const w = mountChat()
    await flushPromises()
    const vm = w.vm as any
    vm.$.setupState.agentStore.setActiveAgentID('1')
    await vm.$.setupState.onSend('add a lead')
    await flushPromises()

    expect(vm.$.setupState.pending?.tool).toBe('compose_record_create')
    // A call that really failed stays failed; only the one asked about waits.
    expect(agentMessages(vm)[0].tools).toEqual([
      { tool: 'compose_record_lookup', title: 'Lookup record', status: 'failed' },
      { tool: 'compose_record_create', title: 'Create record', status: 'waiting' },
    ])
    expect(agentMessages(vm)[0].streaming).toBe(false)

    // A reply with no text yet is still on screen: its tool lines are shown.
    await w.vm.$nextTick()
    expect(w.text()).toContain('Create record')
    expect(w.text()).toContain('x.run.toolWaiting')
  })

  // A run's reply lands in the conversation it was asked in, even when the
  // person opens another tab while it streams.
  it('keeps a streaming reply in its own conversation', async () => {
    const enc = new TextEncoder()
    let push: (event: string, data: unknown) => void = () => {}
    let end: () => void = () => {}
    globalThis.fetch = vi.fn(
      async () =>
        new Response(
          new ReadableStream({
            start(c) {
              push = (event, data) =>
                c.enqueue(enc.encode(`event: ${event}\ndata: ${JSON.stringify(data)}\n\n`))
              end = () => c.close()
            },
          }),
          { status: 200 },
        ),
    ) as any
    const w = mountChat()
    await flushPromises()
    const vm = w.vm as any
    const store = vm.$.setupState.agentStore
    store.setActiveAgentID('1')

    const running = vm.$.setupState.onSend('first question')
    await flushPromises()
    push('conversation', { conversationID: '41' })
    push('delta', { kind: 'text', text: 'Part one' })
    await flushPromises()

    store.startNewConversation('1')
    await flushPromises()
    push('delta', { kind: 'text', text: ', part two' })
    push('done', { conversationID: '41', output: 'Part one, part two', status: 'complete' })
    end()
    await running
    await flushPromises()

    const [first, second] = store.conversations['1']
    expect(first.conversationID).toBe('41')
    expect(first.messages.map((m: any) => m.content)).toEqual([
      'first question',
      'Part one, part two',
    ])
    expect(second.messages).toEqual([])
    expect(second.conversationID).toBeFalsy()
  })
})
