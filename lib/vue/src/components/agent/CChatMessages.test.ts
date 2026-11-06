import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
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
})
