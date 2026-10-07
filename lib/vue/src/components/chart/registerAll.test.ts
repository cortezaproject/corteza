import { describe, expect, it } from 'vitest'
import { init, setPlatformAPI, use } from 'echarts/core'
import { SVGRenderer } from 'echarts/renderers'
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
})
