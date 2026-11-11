import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (k, p) =>
      k.endsWith('moreFields')
        ? `+${p.count} more`
        : k.endsWith('relationLinks')
          ? `${p.field} links to ${p.target}`
          : k,
  }),
}))

import FieldChips from './FieldChips.vue'
import { fitChips } from '../../utils/fitChips'

// Geometry jsdom does not lay out: every chip is 10px a character, the "+N
// more" chip 60px, the line `avail` wide; the ResizeObserver is driven by hand.
let avail = 0
let resize = () => {}

beforeEach(() => {
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function () {
    const m = this.dataset.measure
    const width = m === 'more' ? 60 : m === 'chip' ? this.textContent.trim().length * 10 : 0
    return { width, height: 20, top: 0, left: 0, right: width, bottom: 20 }
  })
  vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockImplementation(function () {
    return this.dataset.testId?.endsWith('-fields') ? avail : 0
  })
  vi.stubGlobal(
    'ResizeObserver',
    class {
      constructor(cb) {
        resize = cb
      }

      observe() {}
      disconnect() {}
    },
  )
})

afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

const field = (name, extra = {}) => ({ name, label: name, kind: 'String', ...extra })
const FIELDS = [field('aaaa'), field('bbbb'), field('cccc', { isRequired: true }), field('dddd')]

const mountChips = props =>
  mount(FieldChips, {
    props: { testId: 't', fields: FIELDS, ...props },
    global: {
      mocks: { $t: k => k },
      directives: {
        tooltip: {
          mounted: (el, b) => (el.dataset.tip = b.value),
          updated: (el, b) => (el.dataset.tip = b.value),
        },
      },
    },
  })

const shown = w => w.findAll('[data-test-id="t-field"]').map(c => c.text())
const more = w => w.find('[data-test-id="t-more-fields"]')

describe('fitChips', () => {
  it('takes every chip when they all fit', () => {
    expect(fitChips([40, 40, 40], { gap: 5, more: 60, avail: 130 })).toBe(3)
  })

  it('leaves room for the more chip when they do not', () => {
    expect(fitChips([40, 40, 40], { gap: 5, more: 30, avail: 129 })).toBe(2)
  })

  it('keeps at least one chip', () => {
    expect(fitChips([400, 40], { more: 60, avail: 100 })).toBe(1)
  })
})

describe('FieldChips', () => {
  it('wraps every field by default, with no more chip', () => {
    avail = 50
    const w = mountChips()
    expect(shown(w)).toEqual(['aaaa', 'bbbb', 'cccc *', 'dddd'])
    expect(more(w).exists()).toBe(false)
  })

  it('caps a wrapping row at max and lists the rest in the tooltip', () => {
    const w = mountChips({ max: 2 })
    expect(shown(w)).toEqual(['aaaa', 'bbbb'])
    expect(more(w).text()).toBe('+2 more')
    expect(more(w).element.dataset.tip).toBe('cccc *\ndddd')
  })

  it('keeps one line to the chips that fit, then counts and lists the rest', async () => {
    avail = 150
    const w = mountChips({ oneLine: true })
    await nextTick()
    expect(shown(w)).toEqual(['aaaa', 'bbbb'])
    expect(more(w).text()).toBe('+2 more')
    expect(more(w).element.dataset.tip).toBe('cccc *\ndddd')
    expect(more(w).attributes('aria-label')).toBe('+2 more: cccc *, dddd')
    expect(more(w).attributes('tabindex')).toBe('0')
  })

  it('shows every chip on one line when there is room', async () => {
    avail = 400
    const w = mountChips({ oneLine: true })
    await nextTick()
    expect(shown(w)).toHaveLength(4)
    expect(more(w).exists()).toBe(false)
  })

  it('refits when the line is resized', async () => {
    avail = 400
    const w = mountChips({ oneLine: true })
    await nextTick()
    avail = 100
    resize()
    await nextTick()
    expect(shown(w)).toEqual(['aaaa'])
    expect(more(w).text()).toBe('+3 more')
  })

  it('draws a relation field in place, blue, with its target in the tooltip', () => {
    const w = mountChips({ targets: { bbbb: { id: '7', name: 'Patients' } } })
    const chips = w.findAll('[data-test-id="t-field"]')
    expect(chips.map(c => c.text())).toEqual(['aaaa', 'bbbb', 'cccc *', 'dddd'])
    const link = chips[1]
    expect(link.classes()).toEqual(
      expect.arrayContaining(['bg-blue-50', 'border-blue-200', 'font-semibold']),
    )
    expect(link.attributes('data-target')).toBe('Patients')
    expect(link.element.dataset.tip).toBe('bbbb links to Patients')
    expect(link.attributes('title')).toBeUndefined()
    expect(chips[0].classes()).toContain('border-surface')
    expect(chips[0].attributes('data-target')).toBeUndefined()
    expect(chips[0].element.dataset.tip).toBe('')
  })

  it('points at the target while a relation chip is hovered or focused', async () => {
    const w = mountChips({ targets: { bbbb: { id: '7', name: 'Patients' } } })
    const [plain, link] = w.findAll('[data-test-id="t-field"]')
    expect(link.attributes('tabindex')).toBe('0')
    expect(plain.attributes('tabindex')).toBeUndefined()
    await link.trigger('mouseenter')
    await link.trigger('mouseleave')
    await link.trigger('focus')
    await link.trigger('blur')
    await plain.trigger('mouseenter')
    expect(w.emitted('link-hover')).toEqual([['7'], [''], ['7'], ['']])
  })
})
