import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'

vi.mock('./PageBlock.vue', () => ({
  default: { template: '<div><slot /></div>' },
}))

import ContentBlock from './ContentBlock.vue'

function render(body, record) {
  const w = mount(ContentBlock, {
    props: { block: { title: 'Content', options: { body } }, record },
    global: { provide: { $Auth: { user: { userID: '1', name: 'Ann' } } } },
  })
  return w.find('.rt-content')
}

const recordWith = values => ({ recordID: '7', ownedBy: '3', values })

describe('ContentBlock substituted values', () => {
  it('drops event handlers from a record value', () => {
    const el = render(
      '<p>Note: ${record.values.note}</p>',
      recordWith({ note: '<img src="x" onerror="window.__xss=1">' }),
    )
    const img = el.find('img')
    expect(img.exists()).toBe(true)
    expect(img.attributes('onerror')).toBeUndefined()
    expect(el.html()).not.toContain('onerror')
  })

  it('drops a script in a record value', () => {
    const el = render(
      '<p>${record.values.site}</p>',
      recordWith({ site: 'https://a.example/<script>window.__xss=1</script>' }),
    )
    expect(el.find('script').exists()).toBe(false)
    expect(el.text()).toBe('https://a.example/')
  })

  it('renders authored rich text with a substituted value as written', () => {
    const el = render(
      '<h2>Heading</h2><p style="text-align: center"><strong>Note:</strong> <em>authored</em> ${record.values.note}</p><ul><li>one</li><li><a href="https://example.org">two</a></li></ul>',
      recordWith({
        note: 'plain <em>emphasised</em> &amp; <a href="https://example.com">a link</a>',
      }),
    )
    expect(el.element.innerHTML).toBe(
      '<h2>Heading</h2><p style="text-align: center"><strong>Note:</strong> <em>authored</em> plain <em>emphasised</em> &amp; <a href="https://example.com">a link</a></p><ul><li>one</li><li><a href="https://example.org">two</a></li></ul>',
    )
  })

  it('fills the record and user variables', () => {
    const el = render('<p>${recordID} ${ownerID} ${userID} ${user.name}</p>', recordWith({}))
    expect(el.text()).toBe('7 3 1 Ann')
  })

  it('sanitizes the body it falls back to when the template fails', () => {
    const el = render('<p onclick="window.__xss=1">${record.values.note}</p>')
    expect(el.find('p').exists()).toBe(true)
    expect(el.html()).not.toContain('onclick')
  })
})
