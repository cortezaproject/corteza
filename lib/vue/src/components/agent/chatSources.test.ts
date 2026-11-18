import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import CChatMessages from './CChatMessages.vue'
import { citeMarkers, sourcePlace, type ChatSource } from './chatSources'
import { toChatMessages } from './chatRun'

const SOURCES: ChatSource[] = [
  {
    n: 1,
    kind: 'file',
    title: 'returns.md',
    ref: 'Refunds',
    text: 'Refunds take 14 days.',
    cited: true,
  },
  { n: 2, kind: 'record', title: 'Order 10423', ref: 'Orders', text: 'Notes: refund approved' },
]

describe('citeMarkers', () => {
  // A marker naming a source becomes a button that opens it; a number the
  // run gave no source for is the reply's own text, as is anything in code.
  it('marks only numbers a source has, outside code', () => {
    const html = citeMarkers(
      '<p>Within 14 days [1], see [1, 2]. Section [12].</p><pre><code>arr[1]</code></pre>',
      SOURCES,
    )
    expect(html).toContain('days <button type="button" class="chat-cite" data-cite="1">1</button>,')
    expect(html).toContain(
      'data-cite="1">1</button><button type="button" class="chat-cite" data-cite="2">2</button>',
    )
    expect(html).toContain('Section [12].')
    expect(html).toContain('<code>arr[1]</code>')
  })

  it('names where a passage sits once when its page and heading agree', () => {
    expect(
      sourcePlace({ n: 1, kind: 'file', title: 'r', text: '', ref: 'Refunds', heading: 'Refunds' }),
    ).toBe('Refunds')
  })

  it('leaves a reply without sources as it is', () => {
    expect(citeMarkers('<p>See [1].</p>', [])).toBe('<p>See [1].</p>')
  })
})

describe('a reply with sources', () => {
  // A stored reply keeps its sources, so a conversation opened from history
  // shows them as the live reply did.
  it('keeps them when the conversation is reopened', () => {
    const [, reply] = toChatMessages([
      { role: 'user', content: 'refunds?' },
      { role: 'assistant', content: 'Within 14 days [1].', sources: SOURCES },
    ])
    expect(reply.sources).toEqual(SOURCES)
  })

  it('shows the cited sources under the text, and its markers as buttons', () => {
    const w = mount(CChatMessages, {
      props: {
        messages: [{ role: 'agent', content: 'Within 14 days [1].', sources: SOURCES }],
        readonly: true,
      },
      global: { stubs: { CChatComposer: true, Popover: true } },
    })
    expect(w.findAll('button.chat-cite').map(b => b.text())).toEqual(['1'])
    const chips = w.findAll('[data-test-id="chat-source"]')
    expect(chips).toHaveLength(1)
    expect(chips[0].text()).toContain('returns.md · Refunds')
  })

  // A reply that cites nothing lists what it was searched with, unnumbered.
  it('lists what was searched when nothing is cited', () => {
    const uncited = SOURCES.map(s => ({ ...s, cited: false }))
    const w = mount(CChatMessages, {
      props: {
        messages: [{ role: 'agent', content: 'Within 14 days.', sources: uncited }],
        readonly: true,
      },
      global: { stubs: { CChatComposer: true, Popover: true } },
    })
    expect(w.findAll('[data-test-id="chat-source"]')).toHaveLength(2)
    expect(w.find('[data-test-id="chat-sources"]').text()).toContain('agent.sources.searched')
    expect(w.find('button.chat-cite').exists()).toBe(false)
  })
})
