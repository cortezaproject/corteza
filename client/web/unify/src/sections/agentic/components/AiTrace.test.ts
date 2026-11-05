import { describe, it, expect, beforeAll } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import Tabs from 'primevue/tabs'
import TabList from 'primevue/tablist'
import Tab from 'primevue/tab'
import AiTrace from './AiTrace.vue'

// The Prompt tab shows the compiled system prompt exactly as the model got
// it: no markdown, no HTML, every line and space kept.

const PROMPT = 'You are **Helper**.\n\n  - indented rule\n<b>not bold</b>\n# not a heading'

beforeAll(() => {
  // PrimeVue's TabList watches its own size; jsdom has no ResizeObserver.
  globalThis.ResizeObserver ??= class {
    observe() {}
    unobserve() {}
    disconnect() {}
  } as unknown as typeof ResizeObserver
})

const agent = { execution: { limits: { budget: 50000 } } }

function mountTrace(conversation: any) {
  return mount(AiTrace, {
    props: { agent, conversation },
    global: {
      plugins: [[PrimeVue, { unstyled: true }]],
      components: { Tabs, TabList, Tab },
      mocks: { $t: (k: string, p?: object) => (p ? `${k}${JSON.stringify(p)}` : k) },
      directives: { tooltip: {} },
      stubs: { Panel: { template: '<div><slot name="header" /><slot /></div>' } },
    },
  })
}

describe('AiTrace prompt tab', () => {
  it('shows the system prompt verbatim', async () => {
    const w = mountTrace({ traceHistory: [], systemPrompt: PROMPT })
    await flushPromises()

    const pre = w.find('[data-testid="trace-prompt"]')
    expect(pre.element.tagName).toBe('PRE')
    expect(pre.element.textContent).toBe(PROMPT)
    expect(pre.find('b').exists()).toBe(false)
    expect(pre.find('strong').exists()).toBe(false)
    expect(pre.classes()).toEqual(expect.arrayContaining(['whitespace-pre-wrap', 'break-words']))
    expect(pre.classes()).not.toContain('truncate')
  })

  it('opens on the exchanges once there are any, and switches to the prompt', async () => {
    const w = mountTrace({
      traceHistory: [{ decisions: [], toolCalls: [], usage: { contextWindow: 1000 } }],
      systemPrompt: PROMPT,
    })
    await flushPromises()
    expect(w.find('[data-testid="trace-prompt"]').exists()).toBe(false)
    expect(w.text()).toContain('agent.editor.inspect.agentResponse')

    await w.find('[data-testid="trace-tab-prompt"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="trace-prompt"]').element.textContent).toBe(PROMPT)
  })

  it('measures budget use against the conversation budget, named as such', async () => {
    const w = mountTrace({
      traceHistory: [{ decisions: [], toolCalls: [], usage: { contextWindow: 10000 } }],
      systemPrompt: '',
    })
    await flushPromises()
    expect(w.text()).toContain('(20%)')
    expect(w.text()).toContain('agent.editor.inspect.budgetUsed')
    expect(w.text()).not.toContain('context tokens')
  })

  it("shows each call's tokens by kind, input without the cached part", async () => {
    const w = mountTrace({
      traceHistory: [
        {
          decisions: [
            {
              iteration: 1,
              decision: 'response',
              usage: {
                inputTokens: 1300,
                cacheReadTokens: 1000,
                cacheWriteTokens: 200,
                outputTokens: 40,
              },
            },
          ],
          toolCalls: [],
          usage: { contextWindow: 465 },
        },
      ],
      systemPrompt: '',
    })
    await flushPromises()
    const call = w.find('[data-testid="trace-call-tokens"]')
    expect(call.text()).toContain('"input":"100"')
    expect(call.text()).toContain('"cached":"1,000"')
    expect(call.text()).toContain('"output":"40"')
    expect(call.attributes('title')).toContain('"write":"200"')
  })
})
