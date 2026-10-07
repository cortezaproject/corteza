import { describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { getInstanceByDom, init, setPlatformAPI, use } from 'echarts/core'
import { SVGRenderer } from 'echarts/renderers'
import { MapChart } from 'echarts/charts'
import { GeoComponent } from 'echarts/components'
import { INIT_OPTIONS_KEY } from 'vue-echarts'
import CChart from './CChart.vue'

use([SVGRenderer, MapChart, GeoComponent])

// jsdom has no canvas to measure text with.
setPlatformAPI({ measureText: (text = '') => ({ width: text.length * 7 }) as TextMetrics })

// A map series names a map nobody registered: echarts warns, then throws.
const mapOption = { series: [{ type: 'map', map: 'world', data: [{ name: 'a', value: 1 }] }] }

const barOption = (data: Array<number>) => ({
  xAxis: { type: 'category', data: data.map((_, i) => `c${i}`) },
  yAxis: {},
  series: [{ type: 'bar', data }],
})

function render(chart: object, replace = false) {
  return mount(CChart, {
    props: { chart, replace },
    attachTo: document.body,
    global: {
      provide: { [INIT_OPTIONS_KEY as symbol]: { renderer: 'svg', width: 400, height: 300 } },
    },
  })
}

const instanceOf = (wrapper: ReturnType<typeof render>) =>
  getInstanceByDom(wrapper.element as HTMLElement)

const barData = (wrapper: ReturnType<typeof render>) =>
  (instanceOf(wrapper)?.getOption() as any)?.series?.[0]?.data

describe('echarts on an option it cannot draw', () => {
  it('throws from inside setOption, and the instance refuses every option after it', () => {
    const chart = init(null, null, { renderer: 'svg', ssr: true, width: 400, height: 300 })

    expect(() => chart.setOption(mapOption)).toThrow("reading 'regions'")

    chart.setOption(barOption([1, 2]), { notMerge: true })
    expect((chart.getOption() as any)?.series?.[0]?.type).not.toBe('bar')
    chart.dispose()
  })
})

describe('CChart', () => {
  it('draws an option and redraws it when it changes, replacing the series', async () => {
    const wrapper = render(barOption([1, 2, 3]))
    await flushPromises()
    expect(barData(wrapper)).toEqual([1, 2, 3])

    await wrapper.setProps({ chart: barOption([4]) })
    await flushPromises()
    expect(barData(wrapper)).toEqual([4])
    expect(wrapper.emitted('error')).toBeUndefined()
    wrapper.unmount()
  })

  it('emits what echarts threw on the first draw instead of letting it escape', async () => {
    vi.mocked(console.error).mockClear()
    vi.mocked(console.warn).mockClear()
    const wrapper = render(mapOption, true)
    await flushPromises()

    const [[error]] = wrapper.emitted('error') as Array<[Error]>
    expect(error.message).toContain("reading 'regions'")

    // The instance that threw is gone, so nothing asks it to resize mid-process.
    const said = [vi.mocked(console.error), vi.mocked(console.warn)].flatMap(m =>
      m.mock.calls.map(c => String(c[0])),
    )
    expect(said.filter(m => m.includes('main process'))).toEqual([])
    wrapper.unmount()
  })

  it('emits what echarts threw on an update, then draws the next option on a fresh instance', async () => {
    const wrapper = render(barOption([1]), true)
    await flushPromises()
    const first = instanceOf(wrapper)

    await wrapper.setProps({ chart: mapOption })
    await flushPromises()
    expect(wrapper.emitted('error')).toHaveLength(1)

    await wrapper.setProps({ chart: barOption([7, 8]) })
    await flushPromises()
    expect(instanceOf(wrapper)).not.toBe(first)
    expect(barData(wrapper)).toEqual([7, 8])
    expect(wrapper.emitted('error')).toHaveLength(1)
    wrapper.unmount()
  })

  it('leaves no unhandled error behind', async () => {
    const unhandled = vi.fn()
    process.on('unhandledRejection', unhandled)

    const wrapper = render(mapOption, true)
    await flushPromises()
    await wrapper.setProps({ chart: { ...mapOption } })
    await flushPromises()
    await new Promise(r => setTimeout(r, 0))

    process.off('unhandledRejection', unhandled)
    expect(unhandled).not.toHaveBeenCalled()
    wrapper.unmount()
  })
})
