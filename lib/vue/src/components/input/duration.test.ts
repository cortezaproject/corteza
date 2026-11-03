import { describe, expect, it } from 'vitest'
import {
  durationLabel,
  durationMs,
  durationParts,
  isPositiveDuration,
  sameDuration,
  toDuration,
} from './duration'

describe('duration', () => {
  it.each([
    ['90s', 90_000],
    ['5m', 300_000],
    ['1h30m', 5_400_000],
    ['1h90s', 3_690_000],
    ['1.5h', 5_400_000],
    ['500ms', 500],
    [' 2m ', 120_000],
  ])('reads %s as %d ms', (v, ms) => {
    expect(durationMs(v)).toBe(ms)
  })

  it.each(['', '30', 'abc', '5 m', '5min', '-1m', '1d'])('refuses %s', v => {
    expect(durationMs(v)).toBeNull()
  })

  it('needs a length above zero to count as positive', () => {
    expect(isPositiveDuration('0s')).toBe(false)
    expect(isPositiveDuration('1s')).toBe(true)
  })

  it.each([
    ['90s', 90, 's'],
    ['1m30s', 90, 's'],
    ['1h30m', 90, 'm'],
    ['2h', 2, 'h'],
    ['48h', 2, 'd'],
    ['1h90s', 3690, 's'],
    ['500ms', 0.5, 's'],
  ])('splits %s into %d %s', (v, amount, unit) => {
    expect(durationParts(v)).toEqual({ amount, unit })
  })

  it('writes an amount back as a Go duration, days as hours', () => {
    expect(toDuration(90, 's')).toBe('90s')
    expect(toDuration(2, 'd')).toBe('48h')
    expect(toDuration(0, 'm')).toBe('')
    expect(toDuration(null, 'm')).toBe('')
  })

  it('round-trips every split', () => {
    for (const v of ['90s', '1m30s', '1h30m', '48h', '1h90s', '7m']) {
      const p = durationParts(v)!
      expect(sameDuration(toDuration(p.amount, p.unit), v)).toBe(true)
    }
  })

  it('names a duration in words in the locale', () => {
    expect(durationLabel('2m', 'en')).toBe('2 minutes')
    expect(durationLabel('1m', 'en')).toBe('1 minute')
    expect(durationLabel('168h', 'en')).toBe('7 days')
    expect(durationLabel('30s', 'de')).toBe('30 Sekunden')
    expect(durationLabel('abc', 'en')).toBe('abc')
  })

  it('matches equal lengths written differently', () => {
    expect(sameDuration('60s', '1m')).toBe(true)
    expect(sameDuration('90s', '1m')).toBe(false)
    expect(sameDuration('abc', 'abc')).toBe(false)
  })
})
