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

function mountChat(agentExec = vi.fn(), extra: Record<string, any> = {}, keepPinia = false) {
  if (!keepPinia) setActivePinia(createPinia())
  const api = {
    agentExec,
    agentExecStreamEndpoint: ({ agentID }: { agentID: string }) => `/agents/${agentID}/exec-stream`,
    api: () => ({
      defaults: { baseURL: 'http://api.test/api/system', headers: { Authorization: 'Bearer t' } },
    }),
    agentRead: async ({ agentID }: { agentID: string }) => ({ agentID, meta: { short: 'A' } }),
    aiConversationList: async () => ({ set: [] }),
    ...extra,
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
  // While a run is in flight its steps, reasoning and reply show as they
  // happen. Once it ends the stored conversation replaces them: each message
  // with its time, the reply with its steps folded into its activity.
  it('shows the run as it happens, then the stored reply with its times', async () => {
    const s = controlledStream()
    const exec = vi.fn()
    const stored = [
      { role: 'context', content: 'now' },
      { role: 'user', content: 'how many leads?', createdAt: '2026-11-06T14:02:00Z' },
      {
        role: 'assistant',
        content: '',
        thinking: 'Count the leads.',
        toolCalls: [{ callID: 'c1', name: 'compose_record_lookup' }],
        createdAt: '2026-11-06T14:02:01Z',
      },
      {
        role: 'tool',
        toolResults: [{ callID: 'c1', data: '3' }],
        createdAt: '2026-11-06T14:02:02Z',
      },
      { role: 'assistant', content: 'There are 3 leads.', createdAt: '2026-11-06T14:02:38Z' },
    ]
    const w = mountChat(exec, { aiConversationRead: async () => ({ messages: stored }) })
    await flushPromises()
    const vm = w.vm as any
    vm.$.setupState.agentStore.setActiveAgentID('1')

    const running = vm.$.setupState.onSend('how many leads?')
    await flushPromises()
    s.push('conversation', { conversationID: '9' })
    s.push('delta', { kind: 'reasoning', text: 'Count the leads.' })
    s.push('tool', { phase: 'start', tool: 'compose_record_lookup', title: 'Lookup record' })
    s.push('tool', { phase: 'end', tool: 'compose_record_lookup', title: 'Lookup record' })
    s.push('delta', { kind: 'text', text: 'There are ' })
    await flushPromises()

    const live = w.find('[data-test-id="chat-activity-live"]')
    expect(live.exists()).toBe(true)
    expect(live.text()).toContain('x.run.working')
    expect(live.text()).toContain('Lookup record')
    expect(live.text()).toContain('Count the leads.')
    expect(w.find('[data-test-id="chat-live"]').text()).toContain('There are')
    expect(w.text()).not.toContain('x.thinking')
    expect(agentMessages(vm)).toHaveLength(0)

    s.push('done', { conversationID: '9', output: 'There are 3 leads.', status: 'complete' })
    s.end()
    await running
    await flushPromises()

    expect(exec).not.toHaveBeenCalled()
    expect(w.find('[data-test-id="chat-live"]').exists()).toBe(false)
    const [reply] = agentMessages(vm)
    expect(reply.content).toBe('There are 3 leads.')
    expect(reply.thinking).toBe('Count the leads.')
    expect(reply.activity).toEqual({
      steps: [{ tool: 'compose_record_lookup', status: 'done', callID: 'c1' }],
      durationMs: 38000,
    })
    const times = w.findAll('[data-test-id="chat-time"]')
    expect(times).toHaveLength(2)
    expect(times[1].text()).toContain('38s')
    expect(times[1].attributes('title')).toBe(new Date('2026-11-06T14:02:38Z').toLocaleString())
    expect(w.find('[data-test-id="chat-activity"]').text()).toContain('x.run.workedFor')
  })

  // An agent set to hide its reasoning shows one line: the step it is on and
  // the time, and no reasoning.
  it('shows only the current step for an agent that hides its reasoning', async () => {
    const s = controlledStream()
    const w = mountChat(vi.fn(), {
      agentRead: async ({ agentID }: { agentID: string }) => ({
        agentID,
        meta: { short: 'A', hideReasoning: true },
      }),
    })
    await flushPromises()
    const vm = w.vm as any
    vm.$.setupState.agentStore.setActiveAgentID('1')

    const running = vm.$.setupState.onSend('how many leads?')
    await flushPromises()
    s.push('delta', { kind: 'reasoning', text: 'Count the leads.' })
    s.push('tool', { phase: 'start', tool: 'compose_record_lookup', title: 'Lookup record' })
    await flushPromises()

    expect(w.find('[data-test-id="chat-activity-live"]').exists()).toBe(false)
    expect(w.find('[data-test-id="chat-status"]').text()).toContain('Lookup record')
    expect(w.text()).not.toContain('Count the leads.')

    s.push('done', { conversationID: '9', output: 'ok', status: 'complete' })
    s.end()
    await running
  })

  // The run lives in the store: a chat closed and opened again mid-run shows
  // it still going, with Stop, and Stop goes to the server.
  it('keeps the run across the drawer closing, and stops it on the server', async () => {
    const s = controlledStream()
    const stop = vi.fn(async () => ({}))
    const first = mountChat(vi.fn(), { aiConversationStop: stop })
    await flushPromises()
    const store = (first.vm as any).$.setupState.agentStore
    store.setActiveAgentID('1')

    const running = (first.vm as any).$.setupState.onSend('long task')
    await flushPromises()
    s.push('conversation', { conversationID: '9' })
    await flushPromises()
    first.unmount()

    const again = mountChat(vi.fn(), { aiConversationStop: stop }, true)
    await flushPromises()
    expect(again.find('[data-test-id="chat-live"]').exists()).toBe(true)
    expect(again.find('button[aria-label="x.run.stop"]').exists()).toBe(true)

    await again.find('button[aria-label="x.run.stop"]').trigger('click')
    expect(stop).toHaveBeenCalledWith({ aiConversationID: '9' })

    s.push('stopped', {})
    s.end()
    await running
    await flushPromises()
    expect(again.find('[data-test-id="chat-live"]').exists()).toBe(false)
    expect(agentMessages(again.vm).map((m: any) => m.content)).toEqual(['_x.run.stopped_'])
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
