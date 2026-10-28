import { describe, it, expect, vi, afterEach } from 'vitest'
import { h } from 'vue'
import { mount } from '@vue/test-utils'
import CTableSkeleton from './CTableSkeleton.vue'

const rect = (left: number, width: number) =>
  ({ left, width, right: left + width, top: 0, bottom: 0, height: 0, x: left, y: 0 }) as DOMRect

// A table whose header cells sit at the given [left, width], the skeleton in its body
function inTable(cells: [number, number][], props = {}) {
  const w = mount(
    {
      render: () =>
        h('table', [
          h(
            'thead',
            h(
              'tr',
              cells.map((_, i) => h('th', { 'data-i': i }, `C${i}`)),
            ),
          ),
          h('tbody', h('tr', h('td', h(CTableSkeleton, { delay: 0, ...props })))),
        ]),
    },
    { attachTo: document.body },
  )
  return w
}

const bars = (w: ReturnType<typeof mount>) => w.findAll('[data-table-part="skeleton-bar"]')

describe('CTableSkeleton', () => {
  afterEach(() => {
    vi.restoreAllMocks()
    vi.useRealTimers()
    document.body.innerHTML = ''
  })

  it('draws one bar per column in each row, starting under its header cell', async () => {
    const cells: [number, number][] = [
      [0, 400],
      [400, 200],
      [600, 160],
    ]
    vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (
      this: HTMLElement,
    ) {
      const i = this.dataset.i
      return i === undefined ? rect(0, 760) : rect(...cells[Number(i)])
    })
    const w = inTable(cells, { rows: 3 })
    await w.vm.$nextTick()

    expect(w.findAll('[data-table-part="skeleton-row"]')).toHaveLength(3)
    expect(bars(w)).toHaveLength(9)
    const lefts = bars(w)
      .slice(0, 3)
      .map(b => (b.element as HTMLElement).style.left)
    expect(lefts).toEqual(['0px', '400px', '600px'])
  })

  it('leaves a column too narrow for a bar without one', async () => {
    const cells: [number, number][] = [
      [0, 400],
      [400, 32],
    ]
    vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (
      this: HTMLElement,
    ) {
      const i = this.dataset.i
      return i === undefined ? rect(0, 432) : rect(...cells[Number(i)])
    })
    const w = inTable(cells, { rows: 1 })
    await w.vm.$nextTick()
    expect(bars(w)).toHaveLength(1)
  })

  it('shows nothing until loading has lasted its delay', async () => {
    vi.useFakeTimers()
    const w = inTable([[0, 400]], { delay: 150 })
    expect(w.find('[data-table-part="skeleton"]').exists()).toBe(true)
    expect(w.findAll('[data-table-part="skeleton-row"]')).toHaveLength(0)
    vi.advanceTimersByTime(149)
    await w.vm.$nextTick()
    expect(w.findAll('[data-table-part="skeleton-row"]')).toHaveLength(0)
    vi.advanceTimersByTime(1)
    await w.vm.$nextTick()
    expect(w.findAll('[data-table-part="skeleton-row"]')).toHaveLength(5)
  })
})
