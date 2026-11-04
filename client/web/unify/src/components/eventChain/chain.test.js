import { describe, expect, it } from 'vitest'
import { buildChain, buildTimeline, formatOffset } from './chain'

const at = (ms, id, parent, severity = 5) => ({
  actionID: id,
  parentActionID: parent,
  severity,
  timestamp: new Date(Date.UTC(2026, 9, 9, 10, 43, 17) + ms).toISOString(),
})

// The 9 Oct chain: a record create runs a TAQ, which runs an agent whose
// tool calls read; the TAQ then updates the record.
const chain = [
  at(0, '10', '0'), // record create
  at(10, '20', '10'), // TAQ run
  at(20, '30', '20'), // agent run
  at(2900, '40', '30'), // tool call
  at(2910, '41', '40', 6), // its lookups
  at(2920, '42', '40', 6),
  at(2930, '43', '30', 6), // a lookup of the run itself
  at(5000, '50', '30'), // conversation update
  at(5200, '60', '20'), // record update
]

const shape = rows =>
  rows.map(
    r =>
      '  '.repeat(r.depth) + (r.kind === 'entry' ? r.entry.actionID : `${r.entries.length} folded`),
  )

describe('buildChain', () => {
  it('nests each entry under its cause, in the order they happened', () => {
    expect(shape(buildChain(chain, '60'))).toEqual([
      '10',
      '  20',
      '    30',
      '      40',
      '        2 folded',
      '      1 folded',
      '      50',
      '    60',
    ])
  })

  it('marks the entry being looked at and times the rest from the first', () => {
    const rows = buildChain(chain, '60')
    const focus = rows.find(r => r.focus)
    expect(focus.entry.actionID).toBe('60')
    expect(focus.offsetMs).toBe(5200)
    expect(rows.filter(r => r.focus)).toHaveLength(1)
  })

  it('never folds away the entry being looked at', () => {
    expect(shape(buildChain(chain, '42'))).toContain('        42')
  })

  it('shows an entry whose cause is outside the trace as a root', () => {
    const rows = buildChain([at(0, '2', '1'), at(5, '3', '2')], '3')
    expect(shape(rows)).toEqual(['2', '  3'])
  })

  it('keeps a routine read that caused something', () => {
    const rows = buildChain([at(0, '1', '0', 6), at(5, '2', '1')], '2')
    expect(shape(rows)).toEqual(['1', '  2'])
  })
})

describe('buildTimeline', () => {
  const line = rows =>
    rows.map(r => {
      const what = r.kind === 'entry' ? r.entry.actionID : `${r.entries.length} folded`
      return `${what} <- ${r.cause?.actionID ?? '-'} @${r.depth}`
    })

  it('lists the chain in the order it happened, each row with its cause', () => {
    expect(line(buildTimeline(chain, '60'))).toEqual([
      '10 <- - @0',
      '20 <- 10 @1',
      '30 <- 20 @2',
      '40 <- 30 @3',
      '2 folded <- 40 @4',
      '1 folded <- 30 @3',
      '50 <- 30 @3',
      '60 <- 20 @2',
    ])
  })

  it('spells out a folded group in time order once it is unfolded', () => {
    const rows = buildTimeline(chain, '60', new Set(['40:folded']))
    expect(line(rows).slice(4, 7)).toEqual(['41 <- 40 @4', '42 <- 40 @4', '1 folded <- 30 @3'])
    expect(rows[4].offsetMs).toBe(2910)
  })

  it('puts a later effect of an earlier branch after what happened in between', () => {
    // depth first reads 1, 2, 3, 4; in time 4 comes before 3
    const rows = buildTimeline(
      [at(0, '1', '0'), at(10, '2', '1'), at(50, '3', '2'), at(20, '4', '1')],
      '3',
    )
    expect(line(rows)).toEqual(['1 <- - @0', '2 <- 1 @1', '4 <- 1 @1', '3 <- 2 @2'])
  })

  it('shows events the reader cannot see that follow one another as one row', () => {
    const hidden = (ms, id, parent) => ({
      ...at(ms, id, parent),
      severity: undefined,
      hidden: true,
    })
    const rows = buildTimeline(
      [
        at(0, '1', '0'),
        hidden(10, '2', '1'),
        hidden(20, '3', '1'),
        hidden(30, '4', '0'),
        at(40, '5', '1'),
        hidden(50, '6', '1'),
      ],
      '1',
    )
    expect(rows.map(r => `${r.kind} ${(r.entries || [r.entry]).map(e => e.actionID)}`)).toEqual([
      'entry 1',
      'hidden 2,3,4',
      'entry 5',
      'hidden 6',
    ])
    expect(rows[1].offsetMs).toBe(10)
  })

  it('keeps a cause ahead of what it caused in the same millisecond', () => {
    expect(line(buildTimeline([at(0, '2', '1'), at(0, '1', '0')], '2'))).toEqual([
      '1 <- - @0',
      '2 <- 1 @1',
    ])
  })
})

describe('formatOffset', () => {
  it('reads like a stopwatch', () => {
    expect(formatOffset(20)).toBe('+0.02s')
    expect(formatOffset(3100)).toBe('+3.1s')
    expect(formatOffset(125000)).toBe('+2m 05s')
  })
})
