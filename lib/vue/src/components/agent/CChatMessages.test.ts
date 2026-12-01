import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { routerKey } from 'vue-router'
import CChatMessages from './CChatMessages.vue'
import { applyRunEvent, newRun } from './chatRun'

const mountWith = (content: string) =>
  mount(CChatMessages, {
    props: { messages: [{ role: 'user', content }], readonly: true },
    global: { stubs: { CChatComposer: true } },
  })

describe('CChatMessages', () => {
  // TL;DR: what you type into an agent chat shows formatted, like the replies.
  // Example: a question written with **bold** and a list showed its asterisks
  // and dashes, while the agent's answer under it was formatted.
  it('shows your own message as Markdown', () => {
    const own = mountWith('Check **these**:\n\n- one\n- two').find(
      '[data-test-id="chat-own-message"]',
    )
    expect(own.find('strong').text()).toBe('these')
    expect(own.findAll('li')).toHaveLength(2)
  })

  // TL;DR: a link in a reply or in your own message opens in a new tab.
  // Example: "Open it" under a reply replaced the Assistant page with the
  // namespace it had just made.
  describe('links', () => {
    const router = {
      resolve: (to: string) => ({ path: to.split('?')[0], matched: [{ path: '/compose/:ns' }] }),
      push: vi.fn(),
    }
    const chat = (content: string) =>
      mount(CChatMessages, {
        props: {
          messages: [
            { role: 'user', content: 'Like [this one](/compose/a)?' },
            { role: 'assistant', content },
          ],
        },
        global: { stubs: { CChatComposer: true }, provide: { [routerKey as symbol]: router } },
        attachTo: document.body,
      })

    it('leaves a click on a link of this app to the browser, in a new tab', () => {
      const w = chat('Done. [Open it](/compose/crm).')
      const cancelled: boolean[] = []
      // What the chat did with the click, read once it has bubbled past it.
      const spy = (e: Event) => {
        cancelled.push(e.defaultPrevented)
        e.preventDefault()
      }
      document.addEventListener('click', spy)
      for (const a of w.findAll('a')) {
        expect(a.attributes('target')).toBe('_blank')
        a.element.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true }))
      }
      document.removeEventListener('click', spy)
      expect(cancelled).toEqual([false, false])
      expect(router.push).not.toHaveBeenCalled()
      w.unmount()
    })

    it('opens a link written as HTML in a new tab too', () => {
      const a = chat('Done. <a href="/compose/crm">Open it</a>.').findAll('a')[1]
      expect(a.attributes('target')).toBe('_blank')
      expect(a.attributes('rel')).toBe('noopener noreferrer')
    })
  })

  it('shows tags you typed as text', () => {
    const own = mountWith('What does <b>bold</b> do? <img src=x onerror="alert(1)">').find(
      '[data-test-id="chat-own-message"]',
    )
    expect(own.find('b').exists()).toBe(false)
    expect(own.find('img').exists()).toBe(false)
    expect(own.text()).toContain('What does <b>bold</b> do?')
  })

  // The live block opens on a click and the next run starts folded again.
  it('starts each run folded', async () => {
    const run = newRun()
    applyRunEvent(run, 'delta', { kind: 'reasoning', text: 'Count the leads.' })
    const w = mount(CChatMessages, {
      props: { messages: [{ role: 'user', content: 'how many?' }], run, executing: true },
      global: { stubs: { CChatComposer: true } },
    })
    const live = () => w.find('[data-test-id="chat-activity-live"]')
    expect(live().text()).not.toContain('Count the leads.')

    await w.find('[data-test-id="chat-activity-toggle"]').trigger('click')
    expect(live().text()).toContain('Count the leads.')

    const next = newRun()
    applyRunEvent(next, 'delta', { kind: 'reasoning', text: 'Count again.' })
    await w.setProps({ run: next })
    expect(live().text()).not.toContain('Count again.')
    expect(w.find('[data-test-id="chat-activity-toggle"]').attributes('aria-expanded')).toBe(
      'false',
    )
  })

  // TL;DR: while the Assistant works, what it says before a tool call stays in
  // the bubble where it was written; tool calls stay in the Working block.
  // Example: "I am about to check the namespaces" showed for a moment and
  // vanished into the folded block when the lookup started.
  describe('what a run says before its tool calls', () => {
    const SAID = 'I will check your namespaces.'
    const TOOL = 'compose namespace lookup'
    const saidRun = () => {
      const run = newRun(Date.now())
      applyRunEvent(run, 'delta', { kind: 'reasoning', text: 'Need the list.' })
      applyRunEvent(run, 'delta', { kind: 'text', text: SAID })
      applyRunEvent(run, 'tool', { phase: 'start', tool: 'compose_namespace_lookup' })
      applyRunEvent(run, 'delta', { kind: 'text', text: 'There are 42' })
      return run
    }
    const live = (props = {}) =>
      mount(CChatMessages, {
        props: {
          messages: [{ role: 'user', content: 'q' }],
          run: saidRun(),
          executing: true,
          ...props,
        },
        global: { stubs: { CChatComposer: true } },
      })

    it('stays in the bubble above the text being written, folded or not', async () => {
      const w = live()
      const said = w.findAll('[data-test-id="chat-live-said"]')
      expect(said.map(s => s.text())).toEqual([SAID])
      const block = () => w.find('[data-test-id="chat-activity-live"]')
      expect(block().text()).not.toContain(SAID)
      expect(w.find('[data-test-id="chat-live"]').text()).toMatch(/I will check.*There are 42/s)

      await w.find('[data-test-id="chat-activity-toggle"]').trigger('click')
      expect(block().text()).toContain('Need the list.')
      expect(block().text()).toContain(TOOL)
      expect(block().text()).not.toContain(SAID)
    })

    it('never puts a tool call in the bubble outside the Working block', async () => {
      const w = live()
      await w.find('[data-test-id="chat-activity-toggle"]').trigger('click')
      const outside = w
        .find('[data-test-id="chat-live"]')
        .text()
        .replace(w.find('[data-test-id="chat-activity-live"]').text(), '')
      expect(outside).not.toContain(TOOL)
    })

    it('is left out with the thinking', () => {
      const w = live({ hideThinking: true })
      expect(w.find('[data-test-id="chat-live-said"]').exists()).toBe(false)
      expect(w.text()).not.toContain(SAID)
    })
  })

  // Thinking and tool usage are separate switches: each leaves out its own
  // kind of entry, tool names included, live and once finished.
  describe('thinking and tool usage', () => {
    const THOUGHT = 'Find the namespaces.'
    const TOOL = 'compose namespace lookup'
    const finished = [
      { role: 'user', content: 'q' },
      {
        role: 'assistant',
        content: 'answer',
        thinking: THOUGHT,
        activity: {
          steps: [{ tool: 'compose_namespace_lookup', status: 'done' }],
          durationMs: 10000,
        },
        trail: [
          { kind: 'thought', text: THOUGHT },
          { kind: 'step', step: { tool: 'compose_namespace_lookup', status: 'done' } },
        ],
      },
    ]
    const liveRun = () => {
      const run = newRun(Date.now())
      applyRunEvent(run, 'delta', { kind: 'reasoning', text: THOUGHT })
      applyRunEvent(run, 'tool', { phase: 'start', tool: 'compose_namespace_lookup' })
      return run
    }
    const combos = [
      { hideThinking: false, hideToolUsage: false, thought: true, tool: true },
      { hideThinking: false, hideToolUsage: true, thought: true, tool: false },
      { hideThinking: true, hideToolUsage: false, thought: false, tool: true },
      { hideThinking: true, hideToolUsage: true, thought: false, tool: false },
    ]

    it.each(combos)('finished reply: %o', c => {
      const w = mount(CChatMessages, {
        props: { messages: finished, hideThinking: c.hideThinking, hideToolUsage: c.hideToolUsage },
        global: { stubs: { CChatComposer: true } },
      })
      const block = w.find('[data-test-id="chat-activity"]')
      expect(block.exists()).toBe(c.thought || c.tool)
      expect(w.text().includes(THOUGHT)).toBe(c.thought)
      expect(w.text().includes(TOOL)).toBe(c.tool)
      if (block.exists()) expect(block.text().includes('1 step')).toBe(c.tool)
    })

    it.each(combos)('run going on, opened: %o', async c => {
      const w = mount(CChatMessages, {
        props: {
          messages: [{ role: 'user', content: 'q' }],
          run: liveRun(),
          executing: true,
          hideThinking: c.hideThinking,
          hideToolUsage: c.hideToolUsage,
        },
        global: { stubs: { CChatComposer: true } },
      })
      const toggle = w.find('[data-test-id="chat-activity-toggle"]')
      expect(toggle.exists()).toBe(c.thought || c.tool)
      expect(w.text().includes(TOOL)).toBe(c.tool)
      if (toggle.exists()) await toggle.trigger('click')
      expect(w.text().includes(THOUGHT)).toBe(c.thought)
      expect(w.text().includes(TOOL)).toBe(c.tool)
      if (!c.thought && !c.tool)
        expect(w.find('[data-test-id="chat-status"]').text()).toMatch(/^Working · \d+:\d\d$/)
    })

    it('puts each call under the thought that led to it', () => {
      const w = mount(CChatMessages, {
        props: { messages: finished },
        global: { stubs: { CChatComposer: true } },
      })
      const kinds = w
        .findAll('[data-test-id="chat-trail"] > li')
        .map(li => li.attributes('data-test-id'))
      expect(kinds).toEqual(['chat-trail-thought', 'chat-trail-step'])
    })
  })

  // Each reply has a menu: Copy, Copy as plain text, and on the last reply of
  // a chat that allows it, Ask again with the question it answered.
  describe('reply menu', () => {
    const MenuStub = { template: '<div />', methods: { toggle() {} } }
    const messages = [
      { role: 'user', content: 'first?' },
      { role: 'assistant', content: 'One **bold** answer.\n\n- a\n- b' },
      { role: 'user', content: 'second?' },
      { role: 'assistant', content: 'Second answer.' },
    ]
    const mountReplies = (props: any = {}) =>
      mount(CChatMessages, {
        props: { messages, retryable: true, ...props },
        global: { stubs: { CChatComposer: true, Menu: MenuStub } },
      })
    const itemsFor = async (w: any, reply: number) => {
      await w.findAll('[data-test-id="chat-reply-menu"]')[reply].trigger('click')
      return (w.vm as any).$.setupState.replyMenuItems as any[]
    }

    it('has Copy on every reply and Ask again on the last only', async () => {
      const w = mountReplies()
      expect(w.findAll('[data-test-id="chat-reply-menu"]')).toHaveLength(2)
      expect((await itemsFor(w, 0)).map(i => i.label)).toEqual(['Copy', 'Copy as plain text'])
      expect((await itemsFor(w, 1)).map(i => i.label)).toEqual([
        'Copy',
        'Copy as plain text',
        'Ask again',
      ])
    })

    it('has no Ask again while running or where the chat does not allow it', async () => {
      expect(
        (await itemsFor(mountReplies({ executing: true }), 1)).map(i => i.label),
      ).not.toContain('Ask again')
      expect(
        (await itemsFor(mountReplies({ retryable: false }), 1)).map(i => i.label),
      ).not.toContain('Ask again')
    })

    it('asks the question the reply answered again', async () => {
      const w = mountReplies()
      ;(await itemsFor(w, 1))[2].command()
      expect(w.emitted('retry')).toEqual([['second?']])
    })

    it('copies the Markdown, or the text without it', async () => {
      const writeText = vi.fn().mockResolvedValue(undefined)
      Object.assign(navigator, { clipboard: { writeText } })
      const w = mountReplies()
      const items = await itemsFor(w, 0)
      await items[0].command()
      expect(writeText).toHaveBeenLastCalledWith('One **bold** answer.\n\n- a\n- b')
      await items[1].command()
      const plain = writeText.mock.calls[1][0]
      expect(plain).toContain('One bold answer.')
      expect(plain).toContain('• a')
      expect(plain).not.toMatch(/[*<]/)
      await w.vm.$nextTick()
      expect(w.find('[data-test-id="chat-copied"]').text()).toBe('Copied')
    })
  })

  // A failed run is a card that says what happened and offers what helps:
  // its fix in settings for someone allowed, another try, or a new chat.
  describe('failure card', () => {
    const failure = {
      say: (code: string, detail: Record<string, string>) => `${code}:${JSON.stringify(detail)}`,
      fix: (code: string) => (code === 'timeout' ? 'Change the time limit' : ''),
      tryAgain: 'Try again',
      newChat: 'New chat',
      details: 'Details',
    }
    const mountFailure = (notice: any, props: any = {}) =>
      mount(CChatMessages, {
        props: {
          messages: [
            { role: 'user', content: 'how many leads?' },
            { role: 'notice', ...notice },
          ],
          retryable: true,
          failure,
          ...props,
        },
        global: { stubs: { CChatComposer: true } },
      })
    const actions = (w: any) =>
      w.findAll('[data-test-id^="chat-failure-"]').map((b: any) => b.attributes('data-test-id'))

    it('says what happened, with the raw reason under Details', () => {
      const w = mountFailure({
        code: 'timeout',
        detail: { limit: '1s' },
        content: 'agent execution timed out',
      })
      const card = w.find('[data-test-id="chat-failure"]')
      expect(card.text()).toContain('timeout:{"limit":"1s"}')
      expect(card.find('details').text()).toContain('agent execution timed out')
    })

    it('asks again with the question it failed on', async () => {
      const w = mountFailure({ code: 'provider_busy', content: 'slow down' })
      expect(actions(w)).toEqual(['chat-failure-retry'])
      await w.find('[data-test-id="chat-failure-retry"]').trigger('click')
      expect(w.emitted('retry')).toEqual([['how many leads?']])
    })

    it('offers the fix only where there is a link for it', () => {
      const notice = { code: 'timeout', content: 'x' }
      expect(actions(mountFailure(notice))).toEqual(['chat-failure-retry'])
      expect(actions(mountFailure(notice, { fixLinks: { timeout: '/agentic/1/edit' } }))).toEqual([
        'chat-failure-fix',
        'chat-failure-retry',
      ])
    })

    it('opens the fix in a new tab', async () => {
      const open = vi.spyOn(window, 'open').mockReturnValue(null)
      const w = mountFailure(
        { code: 'timeout', content: 'x' },
        { fixLinks: { timeout: '/agentic/1/edit' } },
      )
      await w.find('[data-test-id="chat-failure-fix"]').trigger('click')
      expect(open).toHaveBeenCalledWith('/agentic/1/edit', '_blank', 'noopener')
      open.mockRestore()
    })

    it('offers a new chat when another try cannot help', async () => {
      const w = mountFailure({ code: 'budget', content: 'x' })
      expect(actions(w)).toEqual(['chat-failure-new'])
      await w.find('[data-test-id="chat-failure-new"]').trigger('click')
      expect(w.emitted('new-chat')).toHaveLength(1)
      expect(actions(mountFailure({ code: 'model_unavailable', content: 'x' }))).toEqual([])
    })

    it('shows a stopped run as a quiet line', () => {
      const w = mountFailure({ code: 'stopped', content: '' })
      expect(w.find('[data-test-id="chat-failure"]').exists()).toBe(false)
      expect(w.find('[data-test-id="chat-stopped"]').text()).toBe('Stopped before finishing.')
    })
  })

  // TL;DR: a conversation opens on its newest message, read from its start.
  // Example: opened from Home's Continue list, a long conversation showed its
  // first question, and the latest reply was a scroll away.
  describe('where a conversation opens', () => {
    const scrolled = new WeakMap<Element, number>()
    const entryTop = (el: Element) =>
      [...(el.parentElement?.querySelectorAll('[data-chat-entry]') || [])].indexOf(el) * 100
    beforeEach(() => {
      vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (
        this: HTMLElement,
      ) {
        const top = this.hasAttribute('data-chat-entry') ? entryTop(this) : 0
        return { top, bottom: top, left: 0, right: 0, width: 0, height: 0, x: 0, y: top } as DOMRect
      })
      Object.defineProperty(HTMLElement.prototype, 'scrollHeight', {
        configurable: true,
        get: () => 1000,
      })
      Object.defineProperty(HTMLElement.prototype, 'scrollTop', {
        configurable: true,
        get(this: Element) {
          return scrolled.get(this) || 0
        },
        set(this: Element, v: number) {
          scrolled.set(this, v)
        },
      })
    })
    afterEach(() => {
      vi.restoreAllMocks()
      delete (HTMLElement.prototype as any).scrollHeight
      delete (HTMLElement.prototype as any).scrollTop
    })

    const talk = (n: number) =>
      Array.from({ length: n }, (_, i) => ({
        role: i % 2 ? 'assistant' : 'user',
        content: `message ${i}`,
      }))
    const open = (messages: any[], conversationKey = 'agent:1') =>
      mount(CChatMessages, {
        props: { messages, conversationKey },
        global: { stubs: { CChatComposer: true } },
        attachTo: document.body,
      })
    const box = (w: ReturnType<typeof open>) => w.find('.overflow-y-auto').element

    it('opens with the newest message at the top', async () => {
      const w = open(talk(4))
      await flushPromises()
      expect(box(w).scrollTop).toBe(300)
      w.unmount()
    })

    it('follows a new message to the bottom', async () => {
      const w = open(talk(4))
      await flushPromises()
      await w.setProps({ messages: talk(5) })
      await flushPromises()
      expect(box(w).scrollTop).toBe(1000)
      w.unmount()
    })

    it('stays put when the open conversation is read again', async () => {
      const w = open(talk(4))
      await flushPromises()
      box(w).scrollTop = 120
      await w.setProps({ messages: talk(4) })
      await flushPromises()
      expect(box(w).scrollTop).toBe(120)
      w.unmount()
    })

    it('opens another conversation on its newest message', async () => {
      const w = open(talk(4))
      await flushPromises()
      box(w).scrollTop = 0
      await w.setProps({ messages: talk(3), conversationKey: 'agent:2' })
      await flushPromises()
      expect(box(w).scrollTop).toBe(200)
      w.unmount()
    })
  })
})
