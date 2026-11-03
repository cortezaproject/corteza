import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const init = vi.hoisted(() => vi.fn())

// A stand-in grid that answers every call, so only the options matter.
vi.mock('gridstack', () => {
  const grid = new Proxy(
    {},
    {
      get: (_, key) =>
        key === 'then'
          ? undefined
          : key === 'engine'
            ? { nodes: [] }
            : key === 'getColumn'
              ? () => 48
              : () => grid,
    },
  )
  init.mockImplementation(() => grid)
  return { GridStack: { init } }
})
vi.mock('gridstack/dist/gridstack.min.css', () => ({}))
vi.mock('@planetcrust/human-vue', () => ({
  components: { CEmptyState: { template: '<div />' }, CLoadingState: { template: '<div />' } },
}))
vi.mock('./registry', () => ({ resolveBlock: () => ({ template: '<div />' }) }))

import Grid from './Grid.vue'

const blocks = [
  { blockID: '1', kind: 'Content', xywh: [0, 0, 24, 10], meta: {} },
  { blockID: '2', kind: 'Content', xywh: [24, 0, 24, 10], meta: {} },
]

async function optionsFor(editable) {
  mount(Grid, {
    props: { blocks, editable, namespace: {}, page: {} },
    global: { mocks: { $t: k => k } },
  })
  await flushPromises()
  return init.mock.calls.at(-1)[0]
}

describe('Grid columns', () => {
  beforeEach(() => init.mockClear())

  it("puts one block per row once the grid is under 996px, Corteza's rule", async () => {
    const { column, columnOpts } = await optionsFor(false)
    expect(column).toBe(48)
    expect(columnOpts.breakpointForWindow).toBe(false)
    expect(columnOpts.breakpoints).toEqual([{ w: 995, c: 1, layout: 'list' }])
  })

  it('keeps the builder at 48 columns at any width', async () => {
    const { columnOpts } = await optionsFor(true)
    expect(columnOpts).toBeUndefined()
  })
})
