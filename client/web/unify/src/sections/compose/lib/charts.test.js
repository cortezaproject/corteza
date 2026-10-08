import { compose } from '@planetcrust/human-js'
import { describe, it, expect } from 'vitest'
import { wrapLabel, missingChartInputs } from './charts'

// One unit per character keeps the widths readable.
const measure = text => text.length

describe('wrapLabel', () => {
  it('leaves a label that fits on one line', () => {
    expect(wrapLabel('Closed Won', 10, measure)).toBe('Closed Won')
  })

  it('breaks between words once a line would run past the width', () => {
    expect(wrapLabel('Europe, Middle East & Africa', 14, measure)).toBe(
      'Europe, Middle\nEast & Africa',
    )
  })

  it('never splits a word wider than the width', () => {
    expect(wrapLabel('Qualification', 5, measure)).toBe('Qualification')
    expect(wrapLabel('2026-01-01', 4, measure)).toBe('2026-01-01')
  })

  it('takes numbers', () => {
    expect(wrapLabel(2026, 2, measure)).toBe('2026')
  })
})

const missingReport = (dimensions, metrics, moduleID = 'M1') => ({ moduleID, dimensions, metrics })

describe('missingChartInputs', () => {
  it('marks the module and every input a generic chart still needs', () => {
    const chart = new compose.Chart({})
    const r = missingReport(
      [
        { field: '', modifier: '(no grouping / buckets)' },
        { field: 'stage', modifier: '' },
      ],
      [
        { field: '' },
        { field: 'amount', type: 'bar' },
        { field: 'count' },
        { field: 'count', type: 'bar' },
      ],
      '',
    )

    expect(missingChartInputs(chart, r)).toEqual({
      moduleID: true,
      dimensions: [{ field: true }, { modifier: true }],
      metrics: [{ field: true }, { aggregate: true }, { type: true }, {}],
    })
  })

  it('asks a funnel for no metric type, its own rule', () => {
    const chart = new compose.FunnelChart({})
    const out = missingChartInputs(chart, missingReport([], [{ field: 'count' }]))
    expect(out).toEqual({ moduleID: false, dimensions: [], metrics: [{}] })
  })
})
