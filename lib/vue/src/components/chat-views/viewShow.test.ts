import { describe, expect, it } from 'vitest'
import { viewDataKey } from './toolResult'
import { cellText, specOf } from './viewShow'

const withSpec = (spec: unknown) => ({ structuredContent: {}, _meta: { [viewDataKey]: spec } })

describe('specOf', () => {
  it('reads a table, a chart and metrics', () => {
    const table = { kind: 'table', columns: [{ key: 'a' }], rows: [{ a: 1 }] }
    const chart = { kind: 'chart', labels: ['x'], series: [{ values: [1] }] }
    const metrics = { kind: 'metrics', metrics: [{ label: 'L', value: '1' }] }
    expect(specOf(withSpec(table))).toEqual(table)
    expect(specOf(withSpec(chart))).toEqual(chart)
    expect(specOf(withSpec(metrics))).toEqual(metrics)
  })

  it('draws nothing for an empty or unknown view', () => {
    expect(specOf(withSpec({ kind: 'table', columns: [{ key: 'a' }], rows: [] }))).toBeUndefined()
    expect(specOf(withSpec({ kind: 'chart', labels: [], series: [] }))).toBeUndefined()
    expect(specOf(withSpec({ kind: 'metrics', metrics: [] }))).toBeUndefined()
    expect(specOf(withSpec({ kind: 'map' }))).toBeUndefined()
    expect(specOf(undefined)).toBeUndefined()
  })
})

describe('cellText', () => {
  // TL;DR: numbers read in the locale, true and false as Yes and No.
  it('writes numbers in the locale, true and false as words, and the rest as they are', () => {
    expect(cellText(1234.5, 'en')).toBe('1,234.5')
    expect(cellText(true)).toBe('Yes')
    expect(cellText(false, 'de', { yes: 'Ja', no: 'Nein' })).toBe('Nein')
    expect(cellText('true')).toBe('true')
    expect(cellText(undefined)).toBe('')
  })
})
