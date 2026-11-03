import { describe, expect, it } from 'vitest'
import { buildSchedule, cronShape, parseSchedule } from './schedule'

// The interval presets the TAQ builder offers (automation/service/legacy_triggers.go).
const TAQ_PRESETS = [
  '*/30 * * * *',
  '0 * * * *',
  '0 */2 * * *',
  '0 */6 * * *',
  '0 */12 * * *',
  '0 0 * * *',
  '0 0 */2 * *',
  '0 0 * * 1',
  '0 0 1 * *',
  '0 0 1 1 *',
]

describe('schedule', () => {
  it.each([
    ['* * * * *', { mode: 'minutes', every: 1 }],
    ['*/15 * * * *', { mode: 'minutes', every: 15 }],
    ['5 * * * *', { mode: 'hours', every: 1, minute: 5 }],
    ['0 */6 * * *', { mode: 'hours', every: 6, minute: 0 }],
    ['30 7 * * *', { mode: 'daily', every: 1, hour: 7, minute: 30 }],
    ['0 0 */2 * *', { mode: 'daily', every: 2, hour: 0, minute: 0 }],
    ['30 7 * * 1-5', { mode: 'weekly', days: [1, 2, 3, 4, 5], hour: 7, minute: 30 }],
    ['0 9 * * 1,3,5', { mode: 'weekly', days: [1, 3, 5], hour: 9 }],
    ['0 9 * * 7', { mode: 'weekly', days: [0] }],
    ['0 6 15 * *', { mode: 'monthly', day: 15, hour: 6 }],
  ])('reads %s', (expr, want) => {
    expect(parseSchedule(expr)).toMatchObject(want)
  })

  it.each([
    '',
    '0 0 1 1 *',
    '0 9-17 * * *',
    '0 9 1 * 1',
    '*/5 9 * * *',
    '@daily',
    '0 0 * *',
    'x * * * *',
  ])('leaves %s as an expression', expr => {
    expect(parseSchedule(expr)).toBeNull()
  })

  it('writes back every expression it reads, unchanged', () => {
    for (const expr of TAQ_PRESETS) {
      const s = parseSchedule(expr)
      if (s) expect(buildSchedule(s)).toBe(expr)
    }
    for (const expr of ['*/15 * * * *', '30 7 * * 1-5', '0 9 * * 1,3,5', '0 6 15 * *']) {
      expect(buildSchedule(parseSchedule(expr)!)).toBe(expr)
    }
  })

  it('shows all TAQ presets in the builder but yearly', () => {
    expect(TAQ_PRESETS.filter(p => !parseSchedule(p))).toEqual(['0 0 1 1 *'])
  })

  it('writes a run of three days as a range and shorter runs as a list', () => {
    const base = parseSchedule('0 9 * * 1')!
    expect(buildSchedule({ ...base, days: [6, 0] })).toBe('0 9 * * 0,6')
    expect(buildSchedule({ ...base, days: [1, 2, 3, 5] })).toBe('0 9 * * 1-3,5')
    expect(buildSchedule({ ...base, days: [] })).toBe('0 9 * * 1')
  })

  it('knows the shapes the server takes', () => {
    expect(cronShape('0 0 1 1 *')).toBe(true)
    expect(cronShape('@daily')).toBe(true)
    expect(cronShape('0 0 1 1')).toBe(false)
  })
})
