import { describe, expect, it } from 'vitest'
import { buildChain, formatOffset } from './chain'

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

describe('formatOffset', () => {
  it('reads like a stopwatch', () => {
    expect(formatOffset(20)).toBe('+0.02s')
    expect(formatOffset(3100)).toBe('+3.1s')
    expect(formatOffset(125000)).toBe('+2m 05s')
  })
})
