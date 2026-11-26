import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { linksInNewTab } from './chatLinks'
import CChatTrail from './CChatTrail.vue'

describe('linksInNewTab', () => {
  // TL;DR: a link in the chat opens beside it, never in its place.
  // Example: "Open it" under a reply replaced the Assistant page with the
  // namespace it had just made.
  it('gives every link a new tab with no opener', () => {
    const out = linksInNewTab(
      '<p><a href="/compose/ns/crm">Open it</a> or <a href="https://x.test">x</a></p>',
    )
    const box = document.createElement('div')
    box.innerHTML = out
    const links = [...box.querySelectorAll('a')]
    expect(links).toHaveLength(2)
    links.forEach(a => {
      expect(a.getAttribute('target')).toBe('_blank')
      expect(a.getAttribute('rel')).toBe('noopener noreferrer')
    })
    expect(box.textContent).toBe('Open it or x')
  })

  it('leaves text without links as it is', () => {
    expect(linksInNewTab('<p>No <b>links</b></p>')).toBe('<p>No <b>links</b></p>')
    expect(linksInNewTab('')).toBe('')
  })

  it('opens a link in a thought of the trail in a new tab', () => {
    const w = mount(CChatTrail, {
      props: {
        entries: [{ kind: 'thought', text: 'See <a href="/compose/ns/crm">the page</a>.' }],
        describe: () => '',
      },
    })
    expect(w.find('[data-test-id="chat-trail-thought"] a').attributes('target')).toBe('_blank')
  })
})
