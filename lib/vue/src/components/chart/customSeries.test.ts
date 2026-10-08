import { describe, expect, it } from 'vitest'
import { init, setPlatformAPI, use } from 'echarts/core'
import { CustomChart } from 'echarts/charts'
import { GridComponent } from 'echarts/components'
import { SVGRenderer } from 'echarts/renderers'
import { barRangeSeries, violinSeries } from './customSeries'

use([SVGRenderer, CustomChart, GridComponent, barRangeSeries, violinSeries])

// jsdom has no canvas to measure text with.
setPlatformAPI({ measureText: (text = '') => ({ width: text.length * 7 }) as TextMetrics })

function svgOf(series: object) {
  const chart = init(null, null, { renderer: 'svg', ssr: true, width: 400, height: 300 })
  chart.setOption({
    animation: false,
    xAxis: { type: 'category' },
    yAxis: { type: 'value', scale: true },
    series: [{ type: 'custom', ...series }],
  })
  const svg = chart.renderToSVGString()
  chart.dispose()
  return svg
}

describe('custom series', () => {
  it('labels a bar range with both ends as the chart prints numbers', () => {
    const svg = svgOf({
      renderItem: 'barRange',
      encode: { x: 0, y: [1, 2] },
      itemPayload: { label: { color: '#abcdef' } },
      data: [
        ['Sales', 39000, 118000.456],
        ['Ops', 32000, 61000],
      ],
    })

    expect(svg).toContain('118,000.46')
    expect(svg).toContain('39,000')
    expect(svg).toContain('#abcdef')
    expect(svg).not.toContain('℃')
  })

  it('leaves a bar range unlabelled when its label is off', () => {
    const svg = svgOf({
      renderItem: 'barRange',
      encode: { x: 0, y: [1, 2] },
      itemPayload: { label: { show: false } },
      data: [['Sales', 39000, 118000]],
    })
    expect(svg).not.toContain('118,000')
  })

  // Salaries are far outside any fixed range a density could be drawn over:
  // each violin spans the grid's height around its group's values.
  it('draws a violin per group over values of any size', () => {
    const data = ['Sales', 'Ops', 'Finance'].flatMap((group, g) =>
      Array.from({ length: 20 }, (_, i) => [group, 40000 + g * 15000 + ((i * 37) % 23) * 900]),
    )
    const chart = init(null, null, { renderer: 'svg', ssr: true, width: 400, height: 300 })
    chart.setOption({
      animation: false,
      xAxis: { type: 'category' },
      yAxis: { type: 'value', scale: true },
      series: [{ type: 'custom', renderItem: 'violin', encode: { x: 0, y: 1 }, data }],
    })
    const heights = chart
      .getZr()
      .storage.getDisplayList()
      .filter((el: any) => el.type === 'polygon')
      .map((el: any) => el.getBoundingRect().height)
    chart.dispose()

    expect(heights).toHaveLength(3)
    for (const h of heights) expect(h).toBeGreaterThan(60)
  })

  it('draws a violin whose values are all the same', () => {
    const svg = svgOf({
      renderItem: 'violin',
      encode: { x: 0, y: 1 },
      data: [
        ['a', 5],
        ['a', 5],
      ],
    })
    expect(svg).toMatch(/<path /)
  })
})
