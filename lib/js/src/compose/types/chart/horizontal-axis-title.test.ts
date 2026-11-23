import { expect } from 'chai'

import Chart from './chart'

const rows = [
  { dimension_0: 'Proposal', count: 3 },
  { dimension_0: 'Negotiation', count: 2 },
]

const optionsOf = async (yAxis: Record<string, unknown>) => {
  const chart: any = new Chart({
    config: {
      reports: [
        {
          moduleID: '1',
          dimensions: [{ field: 'stage', modifier: '(no grouping / buckets)' }],
          metrics: [{ field: 'count', type: 'bar' }],
          yAxis,
        },
      ],
    },
  } as any)
  const data = await chart.fetchReports({ reporter: () => Promise.resolve(rows) })
  return chart.makeOptions({ ...data, themeVariables: {} })
}

describe('a value axis title', () => {
  it('sits centred under the axis of a horizontal chart, with room below the plot', async () => {
    const o = await optionsOf({ label: 'Amount (EUR)', horizontal: true })

    expect(o.xAxis[0]).to.include({ name: 'Amount (EUR)', nameLocation: 'middle', nameGap: 30 })
    expect(o.xAxis[0].nameTextStyle.align).to.equal('center')
    expect(o.grid.bottom).to.equal(36)
  })

  it('stays at the end of a vertical chart’s axis', async () => {
    const o = await optionsOf({ label: 'Amount (EUR)' })

    expect(o.yAxis[0].nameLocation).to.equal('end')
    expect(o.grid.bottom).to.equal(20)
  })
})
