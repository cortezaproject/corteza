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

// A stream that sends what it is told to, when it is told to.
function controlledStream() {
  const enc = new TextEncoder()
  const ctl = { push: (_e: string, _d: unknown) => {}, end: () => {} }
  globalThis.fetch = vi.fn(
    async () =>
      new Response(
        new ReadableStream({
          start(c) {
            ctl.push = (event, data) =>
              c.enqueue(enc.encode(`event: ${event}\ndata: ${JSON.stringify(data)}\n\n`))
            ctl.end = () => c.close()
          },
        }),
        { status: 200 },
      ),
  ) as any
  return ctl
}

describe('CAgentChat streaming', () => {
  // While a run is in flight only the thinking bubble shows: no tool lines and
  // no text as the model writes it. The reply appears whole, as the server's
  // final answer, its reasoning folded away.
  it('shows the thinking bubble until the whole answer arrives', async () => {
    const s = controlledStream()
    const exec = vi.fn()
    const w = mountChat(exec)
    await flushPromises()
    const vm = w.vm as any
    vm.$.setupState.agentStore.setActiveAgentID('1')

    const running = vm.$.setupState.onSend('how many leads?')
    await flushPromises()
    s.push('delta', { kind: 'reasoning', text: 'Count the leads.' })
    s.push('tool', { phase: 'start', tool: 'compose_record_lookup', title: 'Lookup record' })
    s.push('tool', { phase: 'end', tool: 'compose_record_lookup', title: 'Lookup record' })
    s.push('delta', { kind: 'text', text: 'There are ' })
    await flushPromises()

    expect(w.text()).toContain('x.thinking')
    expect(w.text()).not.toContain('Lookup record')
    expect(w.text()).not.toContain('There are')
    expect(agentMessages(vm)).toHaveLength(0)

    s.push('done', {
      conversationID: '9',
      output: 'There are 3 leads.',
      thinking: 'Count the leads.',
      status: 'complete',
    })
    s.end()
    await running
    await flushPromises()

    expect(exec).not.toHaveBeenCalled()
    expect(agentMessages(vm)).toEqual([
      { role: 'agent', content: 'There are 3 leads.', thinking: 'Count the leads.' },
    ])
    expect(w.text()).not.toContain('x.thinking')
    expect(w.text()).not.toContain('Lookup record')
    expect(vm.$.setupState.agentStore.conversations['1'][0].conversationID).toBe('9')
  })

  // A run that fails says so; nothing it had started to write is kept.
  it('shows a failed run', async () => {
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

    expect(agentMessages(vm).map((m: any) => m.content)).toEqual(['Error: provider unavailable'])
  })

  // A run that found no AI provider says what is missing in plain words, and
  // who can fix it: a setup step for someone allowed to, "ask an
  // administrator" for everyone else.
  it('explains a missing AI provider instead of showing the error', async () => {
    const cases: [unknown, string][] = [
      [
        { message: 'no LLM provider', code: 'no_provider', canFix: true },
        'x.setup.noProviderAdmin',
      ],
      [{ message: 'no LLM provider', code: 'no_provider', canFix: false }, 'x.setup.noProvider'],
      [
        { message: 'several', code: 'provider_not_chosen', canFix: false },
        'x.setup.chooseProvider',
      ],
      [
        { message: 'several', code: 'provider_not_chosen', canFix: true },
        'x.setup.chooseProviderAdmin',
      ],
    ]
    for (const [error, shown] of cases) {
      globalThis.fetch = vi.fn(async () => streamOf([['error', error]])) as any
      const w = mountChat()
      await flushPromises()
      const vm = w.vm as any
      vm.$.setupState.agentStore.setActiveAgentID('1')
      await vm.$.setupState.onSend('hi')
      await flushPromises()
      expect(agentMessages(vm).map((m: any) => m.content)).toEqual([shown])
    }
  })

  // A run that stopped to ask shows the question, not the calls behind it.
  it('shows only the approval a paused run waits on', async () => {
    globalThis.fetch = vi.fn(async () =>
      streamOf([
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
    expect(agentMessages(vm)).toHaveLength(0)
    expect(w.text()).not.toContain('waiting')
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
