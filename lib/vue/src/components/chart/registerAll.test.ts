import { describe, expect, it } from 'vitest'
import { init, setPlatformAPI, use } from 'echarts/core'
import { SVGRenderer } from 'echarts/renderers'
import { getCustomSeries } from 'echarts/lib/chart/custom/customSeriesRegister.js'
import { registerAllEchartsModules } from './registerAll'

use([SVGRenderer])

// jsdom has no canvas to measure text with.
setPlatformAPI({ measureText: (text = '') => ({ width: text.length * 7 }) as TextMetrics })

function seriesTypesDrawn(option: object) {
  const chart = init(null, null, { renderer: 'svg', ssr: true, width: 400, height: 300 })
  chart.setOption(option)
  const types: Array<string> = []
  chart.getModel().eachSeries((s: any) => types.push(s.type))
  chart.dispose()
  return types
}

describe('registerAllEchartsModules', () => {
  it('loads once, however often it is asked', () => {
    expect(registerAllEchartsModules()).toBe(registerAllEchartsModules())
  })

  it('makes series types beyond the built-in seven drawable', async () => {
    await registerAllEchartsModules()

    const types = seriesTypesDrawn({
      series: [
        {
          type: 'sankey',
          data: [{ name: 'a' }, { name: 'b' }],
          links: [{ source: 'a', target: 'b', value: 1 }],
        },
        { type: 'treemap', data: [{ name: 'a', value: 1 }] },
      ],
      visualMap: { min: 0, max: 1 },
    })

    expect(types).toEqual(['series.sankey', 'series.treemap'])
  })

  it('registers every @echarts-x custom series by name', async () => {
    await registerAllEchartsModules()

    const names = ['barRange', 'liquidFill', 'segmentedDoughnut', 'stage', 'violin', 'wordCloud']
    expect(names.filter(n => !getCustomSeries(n))).toEqual([])
  })

  // Each add-on's series alone, as the chart's SVG: an unregistered renderItem
  // draws nothing. A word cloud lays its words out on a canvas, which jsdom
  // lacks.
  const addOns: Array<[string, object]> = [
    [
      'barRange',
      {
        xAxis: { type: 'category' },
        yAxis: {},
        data: [
          ['a', 1, 3],
          ['b', 2, 5],
        ],
      },
    ],
    [
      'violin',
      {
        xAxis: { type: 'category' },
        yAxis: {},
        data: [
          ['a', 1],
          ['a', 3],
          ['a', 2],
          ['b', 4],
          ['b', 6],
        ],
      },
    ],
    [
      'stage',
      {
        xAxis: { type: 'time' },
        yAxis: { type: 'category' },
        data: [
          [0, 3600000, 'Run'],
          [3600000, 7200000, 'Idle'],
        ],
      },
    ],
    ['liquidFill', { data: [0.6] }],
    ['segmentedDoughnut', { data: [3], itemPayload: { segmentCount: 5 } }],
  ]

  it.each(addOns)('draws the %s custom series', async (renderItem, { data, ...axes }: any) => {
    await registerAllEchartsModules()

    const chart = init(null, null, { renderer: 'svg', ssr: true, width: 400, height: 300 })
    const { itemPayload, ...coords } = axes
    chart.setOption({
      animation: false,
      ...coords,
      // A series that draws without axes says so, or echarts looks for a grid.
      series: [
        coords.xAxis
          ? { type: 'custom', renderItem, itemPayload, data, encode: { x: 0, y: 1 } }
          : { type: 'custom', renderItem, itemPayload, data, coordinateSystem: 'none' },
      ],
    })
    const svg = chart.renderToSVGString()
    chart.dispose()

    expect(svg).toMatch(/<path /)
  })
})
