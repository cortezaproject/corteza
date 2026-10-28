import { describe, it, expect, vi, afterEach } from 'vitest'
import { h } from 'vue'
import { mount } from '@vue/test-utils'
import CCardGrid from './CCardGrid.vue'

const skeletons = (w: ReturnType<typeof mount>) => w.findAll('[data-card-part="skeleton"]')

describe('CCardGrid', () => {
  it('shows its cards in a grid that fits as many columns as it can', () => {
    const w = mount(CCardGrid, {
      attrs: { 'data-test-id': 'policy-grid' },
      slots: { default: () => [h('div', { class: 'card' }), h('div', { class: 'card' })] },
    })
    expect(w.attributes('data-test-id')).toBe('policy-grid')
    expect(w.classes()).toEqual(expect.arrayContaining(['grid', 'c-card-grid']))
    expect(w.attributes('style')).toContain('--c-card-min: 320px')
    expect(w.findAll('.card')).toHaveLength(2)
    expect(skeletons(w)).toHaveLength(0)
  })

  it('takes the narrowest a card may be', () => {
    expect(mount(CCardGrid, { props: { minWidth: 360 } }).attributes('style')).toContain(
      '--c-card-min: 360px',
    )
  })

  it('caps the columns at maxColumns', () => {
    const w = mount(CCardGrid, { props: { minWidth: 380, maxColumns: 4 } })
    expect(w.classes()).toContain('c-card-grid-capped')
    expect(w.attributes('style')).toContain('--c-card-cols: 4')
    expect(mount(CCardGrid).classes()).not.toContain('c-card-grid-capped')
  })

  it('makes every card exactly cardWidth wide when given one', () => {
    const style = mount(CCardGrid, { props: { cardWidth: 391 } }).attributes('style')
    expect(style).toContain('grid-template-columns: repeat(auto-fill, min(100%, 391px))')
    expect(style).not.toContain('--c-card-min')
  })

  it('shows three placeholder cards while loading, or as many as asked', () => {
    const slot = { default: () => h('div', { class: 'card' }) }
    const three = mount(CCardGrid, { props: { loading: true, delay: 0 }, slots: slot })
    expect(skeletons(three)).toHaveLength(3)
    expect(three.find('.card').exists()).toBe(false)
    expect(three.attributes('aria-busy')).toBe('true')

    const six = mount(CCardGrid, { props: { loading: true, skeletons: 6, delay: 0 } })
    expect(skeletons(six)).toHaveLength(6)
  })

  // A placeholder sits on the page's own background, so it is drawn as a card
  // on the surface with bars in the emphasis tone, never in the page's tone.
  it('draws each placeholder as a card on the surface', () => {
    const [card] = skeletons(mount(CCardGrid, { props: { loading: true, delay: 0 } }))
    expect(card.classes()).toEqual(expect.arrayContaining(['bg-surface', 'border', 'rounded-xl']))
    expect(card.classes()).not.toContain('bg-emphasis')
    expect(card.findAll('.bg-emphasis').length).toBeGreaterThan(0)
  })

  it('shows the empty slot in an empty state instead of the grid', () => {
    const w = mount(CCardGrid, {
      props: { empty: true },
      attrs: { 'data-test-id': 'policy-empty' },
      slots: { empty: () => 'Nothing yet', default: () => h('div', { class: 'card' }) },
    })
    // CEmptyState's root carries a leading comment, so find its element
    const empty = w.find('[data-test-id="policy-empty"]')
    expect(empty.text()).toBe('Nothing yet')
    expect(empty.classes()).not.toContain('grid')
    expect(w.find('.card').exists()).toBe(false)
  })

  it('prefers loading over empty', () => {
    const w = mount(CCardGrid, {
      props: { loading: true, empty: true, delay: 0 },
      slots: { empty: () => 'x' },
    })
    expect(skeletons(w)).toHaveLength(3)
    expect(w.text()).toBe('')
  })

  describe('while loading', () => {
    afterEach(() => vi.useRealTimers())

    it('shows its placeholders only once loading has lasted the delay', async () => {
      vi.useFakeTimers()
      const w = mount(CCardGrid, { props: { loading: true } })
      expect(w.attributes('aria-busy')).toBe('true')
      expect(skeletons(w)).toHaveLength(0)
      vi.advanceTimersByTime(149)
      await w.vm.$nextTick()
      expect(skeletons(w)).toHaveLength(0)
      vi.advanceTimersByTime(1)
      await w.vm.$nextTick()
      expect(skeletons(w)).toHaveLength(3)
    })

    it('never shows them for a load that beats the delay', async () => {
      vi.useFakeTimers()
      const w = mount(CCardGrid, { props: { loading: true } })
      vi.advanceTimersByTime(100)
      await w.setProps({ loading: false })
      vi.advanceTimersByTime(500)
      await w.vm.$nextTick()
      expect(skeletons(w)).toHaveLength(0)
    })
  })

  it('fades its cards and its placeholders in', () => {
    expect(mount(CCardGrid).classes()).toContain('motion-safe:animate-fadein')
    const [card] = skeletons(mount(CCardGrid, { props: { loading: true, delay: 0 } }))
    expect(card.classes()).toContain('motion-safe:animate-fadein')
  })
})
