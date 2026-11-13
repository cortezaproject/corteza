import { describe, expect, it } from 'vitest'
import {
  chartBins,
  chartTop,
  dayGroups,
  described,
  eventQuery,
  phraseOf,
  rangeStart,
  slaWords,
} from './eventLog'

const NOW = new Date('2026-10-30T15:00:00Z')

describe('rangeStart', () => {
  it('counts a range back from the start of today, a year from January', () => {
    expect(rangeStart('1D', NOW).toISOString()).toBe('2026-10-30T00:00:00.000Z')
    expect(rangeStart('5D', NOW).toISOString()).toBe('2026-10-26T00:00:00.000Z')
    expect(rangeStart('YTD', NOW).toISOString()).toBe('2026-01-01T00:00:00.000Z')
    expect(rangeStart('', NOW)).toBeNull()
  })
})

describe('eventQuery', () => {
  it('sends only what is picked', () => {
    expect(eventQuery({ range: '', stage: '', outcome: '', actor: '' }, NOW)).toEqual({})
    expect(eventQuery({ range: '1D', stage: 'build', outcome: 'failed', actor: '7' }, NOW)).toEqual(
      { from: '2026-10-30T00:00:00.000Z', stage: 'build', outcome: 'failed', actorID: '7' },
    )
  })

  it("narrows to an MCP session's trace", () => {
    expect(eventQuery({ trace: '5193' }, NOW)).toEqual({ traceID: '5193' })
  })
})

describe('chartBins', () => {
  const days = [
    { day: '2026-10-22', events: 90, errors: 1 },
    { day: '2026-10-23', events: 4, errors: 0 },
    { day: '2026-10-29', events: 4, errors: 0 },
  ]

  it('draws a bar a day over a month, the counted days in theirs', () => {
    const bins = chartBins(days, '1M', NOW)
    expect(bins).toHaveLength(31)
    expect(bins[0].key).toBe('2026-09-30')
    expect(bins.at(-1).key).toBe('2026-10-30')
    expect(bins.find(b => b.key === '2026-10-22')).toMatchObject({
      unit: 'day',
      events: 90,
      errors: 1,
    })
    expect(bins.reduce((n, b) => n + b.events, 0)).toBe(98)
  })

  it('leaves out what falls before the range', () => {
    expect(chartBins(days, '5D', NOW).map(b => b.events)).toEqual([0, 0, 0, 4, 0])
  })

  it('spans everything from the first counted day, by week past a month', () => {
    const bins = chartBins([{ day: '2026-08-01', events: 3, errors: 0 }, ...days], '', NOW)
    expect(bins[0]).toMatchObject({ key: '2026-08-01', unit: 'week', events: 3 })
    expect(bins.reduce((n, b) => n + b.events, 0)).toBe(101)
  })

  it('goes by month past half a year', () => {
    const bins = chartBins(days, '1Y', NOW)
    expect(bins[0]).toMatchObject({ key: '2025-10-01', unit: 'month' })
    expect(bins.at(-1)).toMatchObject({ key: '2026-10-01', events: 98 })
    expect(bins).toHaveLength(13)
  })

  it('shows the last month at least when no range is picked', () => {
    expect(chartBins([], '', NOW)).toHaveLength(31)
    expect(chartBins(days, '', NOW)).toHaveLength(31)
  })

  it('scales to at least seven', () => {
    expect(chartTop(chartBins([], '', NOW))).toBe(7)
    expect(chartTop(chartBins(days, '1M', NOW))).toBe(90)
  })
})

describe('dayGroups', () => {
  it('puts the entries of one day under one heading, in their order', () => {
    const at = (h, d = 22) => new Date(2026, 9, d, h).toISOString()
    const groups = dayGroups([
      { actionID: '3', timestamp: at(15, 23) },
      { actionID: '2', timestamp: at(12) },
      { actionID: '1', timestamp: at(9) },
    ])
    expect(groups.map(g => g.entries.map(e => e.actionID))).toEqual([['3'], ['2', '1']])
  })
})

describe('phraseOf', () => {
  it('words the namespace a draft is copied into, nothing else', () => {
    expect(phraseOf({ resource: 'corteza::compose:namespace/9', action: 'clone' })).toBe('branched')
    expect(phraseOf({ resource: 'corteza::compose:namespace/9', action: 'update' })).toBe('')
    expect(phraseOf({ resource: 'corteza::compose:module/9', action: 'clone' })).toBe('')
    expect(phraseOf({ resource: 'corteza::system:notification/9', action: 'create' })).toBe(
      'notificationSent',
    )
  })
})

describe('described', () => {
  it('drops a description whose template was left unfilled', () => {
    expect(described({ description: 'cloned {namespace}' })).toBe('')
    expect(described({ description: 'updated module Candidate' })).toBe('updated module Candidate')
    expect(described({})).toBe('')
  })
})

describe('slaWords', () => {
  const sla = (action, notifiedIDs, clock = 'resolve') => ({
    action,
    sla: { clock, notifiedIDs, request: 'Login slow' },
  })

  it('names who a breach or warning told', () => {
    expect(slaWords(sla('slaBreached', ['11']))).toEqual({
      key: 'breached',
      clock: 'resolve',
      userIDs: ['11'],
      request: 'Login slow',
    })
    expect(slaWords(sla('slaWarned', ['11', '12'], 'respond'))).toMatchObject({
      key: 'warned',
      clock: 'respond',
      userIDs: ['11', '12'],
    })
  })

  it('says nobody when no one was told', () => {
    expect(slaWords(sla('slaBreached', []))).toMatchObject({ key: 'breachedNobody', userIDs: [] })
    expect(slaWords(sla('slaWarned', ['']))).toMatchObject({ key: 'warnedNobody', userIDs: [] })
  })

  it('leaves every other entry to the log', () => {
    expect(slaWords({ action: 'update', resource: 'corteza::system:project-request/9' })).toBeNull()
  })
})
