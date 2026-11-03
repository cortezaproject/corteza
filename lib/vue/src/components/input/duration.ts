// Durations as the server reads them: Go's time.ParseDuration syntax, one or
// more number-and-unit pairs such as "90s", "5m" or "1h30m". Go has no day
// unit, so a day is written as 24h.

export type DurationUnit = 's' | 'm' | 'h' | 'd'

export const DURATION_UNITS: DurationUnit[] = ['s', 'm', 'h', 'd']

const GO = /^(\d+(\.\d+)?(ns|us|µs|ms|s|m|h))+$/
const PAIR = /(\d+(?:\.\d+)?)(ns|us|µs|ms|s|m|h)/g
const MS: Record<string, number> = {
  ns: 1e-6,
  us: 1e-3,
  µs: 1e-3,
  ms: 1,
  s: 1e3,
  m: 6e4,
  h: 3.6e6,
  d: 8.64e7,
}

// durationMs is the length of a Go duration in milliseconds, or null when the
// value is not one.
export function durationMs(value: string | null | undefined): number | null {
  const v = (value || '').trim()
  if (!GO.test(v)) return null
  let total = 0
  for (const [, n, unit] of v.matchAll(PAIR)) total += Number(n) * MS[unit]
  return total
}

// isPositiveDuration is whether value is a Go duration above zero.
export function isPositiveDuration(value: string | null | undefined): boolean {
  const ms = durationMs(value)
  return ms !== null && ms > 0
}

// durationParts is a duration as an amount of its largest whole unit: 90s is
// 90 seconds, 1h30m 90 minutes, 48h 2 days. Below a second it is a fraction of
// a second. Null when the value is not a positive duration.
export function durationParts(
  value: string | null | undefined,
): { amount: number; unit: DurationUnit } | null {
  const ms = durationMs(value)
  if (ms === null || ms <= 0) return null
  for (const unit of ['d', 'h', 'm'] as DurationUnit[]) {
    if (ms % MS[unit] === 0) return { amount: ms / MS[unit], unit }
  }
  return { amount: ms / MS.s, unit: 's' }
}

// toDuration writes an amount of a unit as a Go duration; empty when the
// amount is not above zero.
export function toDuration(amount: number | null | undefined, unit: DurationUnit): string {
  if (!amount || amount <= 0 || !Number.isFinite(amount)) return ''
  return unit === 'd' ? `${amount * 24}h` : `${amount}${unit}`
}

const UNIT_NAME: Record<DurationUnit, string> = {
  s: 'second',
  m: 'minute',
  h: 'hour',
  d: 'day',
}

// durationLabel is a duration in words in the given locale, e.g. "2 minutes";
// the raw value when it is not a positive duration.
export function durationLabel(value: string, locale?: string): string {
  const parts = durationParts(value)
  if (!parts) return value
  return new Intl.NumberFormat(locale, {
    style: 'unit',
    unit: UNIT_NAME[parts.unit],
    unitDisplay: 'long',
    maximumFractionDigits: 3,
  }).format(parts.amount)
}

// sameDuration is whether two values are the same length of time, so a
// stored "60s" is recognised as the preset "1m".
export function sameDuration(a: string, b: string): boolean {
  const x = durationMs(a)
  return x !== null && x === durationMs(b)
}
