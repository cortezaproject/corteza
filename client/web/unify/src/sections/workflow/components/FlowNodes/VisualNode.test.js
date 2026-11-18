import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'

vi.mock('@vue-flow/core', () => ({ useVueFlow: () => ({ findNode: () => null }) }))
vi.mock('@vue-flow/node-resizer', () => ({
  NodeResizer: { name: 'NodeResizer', template: '<div />' },
}))
vi.mock('@vue-flow/node-resizer/dist/style.css', () => ({}))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))
vi.mock('../../lib/eventBus', () => ({ default: { emit: vi.fn() } }))

import VisualNode from './VisualNode.vue'

function render(label) {
  return mount(VisualNode, { props: { id: 'n1', data: { ref: 'content', label } } })
}

describe('VisualNode', () => {
  it('keeps the formatting of a content label', () => {
    const w = render('<p><strong>Approve</strong> first</p>')
    expect(w.find('.visual-node__content strong').text()).toBe('Approve')
  })

  it('drops script from a content label', () => {
    const w = render('<p>hi</p><img src="x" onerror="alert(1)"><script>alert(2)</script>')
    const html = w.find('.visual-node__content').html()
    expect(html).toContain('hi')
    expect(html).not.toContain('onerror')
    expect(html).not.toContain('<script')
  })
})
